package empi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/iam"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
)

var (
	ErrInvalidEMPIInput         = errors.New("input data identitas EMPI tidak lengkap atau tidak sah")
	ErrDeterministicDuplicate   = errors.New("hard-stop: identitas deterministik pasien sudah terdaftar aktif")
	ErrHighProbabilityDuplicate = errors.New("terdeteksi kandidat duplikat probabilistik skor tinggi (>=85)")
	ErrEMPIForbidden            = errors.New("aksi EMPI ini hanya diizinkan untuk peran EMPI_STEWARD")
	ErrPatientNotFound          = errors.New("profil pasien tidak ditemukan pada fasilitas aktif")
	ErrConcurrentEncounters     = errors.New("kedua pasien sama-sama memiliki kunjungan aktif; selesaikan atau tautkan kunjungan terlebih dahulu")
	ErrInvalidMergeState        = errors.New("status merge/unmerge pasien tidak valid")
)

var searchRawNIKRegex = regexp.MustCompile(`(?:\b\d{16}\b|\b\d{4}[-\s]\d{4}[-\s]\d{4}[-\s]\d{4}\b)`)

// ConflictDuplicateError wraps duplicate match candidates so HTTP/UI layers can render side-by-side comparison.
type ConflictDuplicateError struct {
	BaseErr    error
	Outcome    MatchOutcome
	Candidates []CandidateProfile
}

func (e *ConflictDuplicateError) Error() string {
	return e.BaseErr.Error()
}

func (e *ConflictDuplicateError) Unwrap() error {
	return e.BaseErr
}

type MatchRequest struct {
	NIK        string    `json:"nik"`
	IHSNumber  string    `json:"ihs_number"`
	BPJSCardNo string    `json:"bpjs_card_no"`
	NoRM       string    `json:"no_rm"`
	FullName   string    `json:"full_name"`
	BirthDate  string    `json:"birth_date"`
	Sex        string    `json:"sex"`
	MotherName string    `json:"mother_name"`
	PhoneLast4 string    `json:"phone_last4"`
	SearchText string    `json:"search_text"`
	BirthTime  time.Time `json:"-"`
}

type MatchResponse struct {
	Outcome    MatchOutcome       `json:"outcome"`
	Candidates []CandidateProfile `json:"candidates"`
}

type RegisterPatientRequest struct {
	NIK                     string              `json:"nik"`
	IHSNumber               string              `json:"ihs_number"`
	BPJSCardNo              string              `json:"bpjs_card_no"`
	FullName                string              `json:"full_name"`
	BirthDate               string              `json:"birth_date"`
	Sex                     string              `json:"sex"`
	IsNewborn               bool                `json:"is_newborn"`
	MotherName              string              `json:"mother_name"`
	MotherPatientID         uuid.UUID           `json:"mother_patient_id"`
	PhoneLast4              string              `json:"phone_last4"`
	PassportOrKITAS         string              `json:"passport_or_kitas"`
	DinsosLetterRef         string              `json:"dinsos_letter_ref"`
	AirbornePrecaution      bool                `json:"airborne_precaution"`
	TBROActive              bool                `json:"tb_ro_active"`
	TBBTAPositif            bool                `json:"tb_bta_positif"`
	ConfirmedAllergies      []string            `json:"confirmed_allergies"`
	FallRiskHigh            bool                `json:"fall_risk_high"`
	IsDNR                   bool                `json:"is_dnr"`
	CoughScreening          CoughScreeningInput `json:"cough_screening"`
	ConfirmDistinctOverride bool                `json:"confirm_distinct_override"`
}

type QuickMrXRequest struct {
	EstimatedSex       string `json:"estimated_sex"`
	DistinguishingMarks string `json:"distinguishing_marks"`
	TempPhotoRef       string `json:"temp_photo_ref"`
	ApproximateBirthYr int    `json:"approximate_birth_year,omitempty"`
}

type PatientRecord struct {
	PatientID          uuid.UUID            `json:"patient_id"`
	FacilityID         uuid.UUID            `json:"facility_id"`
	NoRM               string               `json:"no_rm"`
	DisplayNoRM        string               `json:"display_no_rm"`
	IHSNumber          string               `json:"ihs_number,omitempty"`
	BPJSCardNo         string               `json:"bpjs_card_no,omitempty"`
	FullName           string               `json:"full_name"`
	BirthDate          string               `json:"birth_date"`
	Sex                string               `json:"sex"`
	MergedIntoID       *uuid.UUID           `json:"merged_into_id,omitempty"`
	IsMrX              bool                 `json:"is_mr_x"`
	IsUnknownIdentity  bool                 `json:"is_unknown_identity"`
	MotherName         string               `json:"mother_name,omitempty"`
	MotherPatientID    *uuid.UUID           `json:"mother_patient_id,omitempty"`
	AirbornePrecaution bool                 `json:"airborne_precaution"`
	TBROActive         bool                 `json:"tb_ro_active"`
	TBBTAPositif       bool                 `json:"tb_bta_positif"`
	ConfirmedAllergies []string             `json:"confirmed_allergies"`
	FallRiskHigh       bool                 `json:"fall_risk_high"`
	IsDNR              bool                 `json:"is_dnr"`
	ReviewQueueID      *uuid.UUID           `json:"review_queue_id,omitempty"`
	Screening          *CoughScreeningResult `json:"screening,omitempty"`
}

type MergeResult struct {
	LineageID              uuid.UUID   `json:"lineage_id"`
	Action                 string      `json:"action"`
	SourcePatientID        uuid.UUID   `json:"source_patient_id"`
	TargetPatientID        uuid.UUID   `json:"target_patient_id"`
	ReassignedEncounterIDs []uuid.UUID `json:"reassigned_encounter_ids"`
}

// Service implements EMPI Layer 1/2 matching, AES-GCM/HMAC NIK storage, Mr. X registration, Merge/Unmerge, and SKP 1/6 ZPL.
type Service struct {
	pool   *pgxpool.Pool
	cipher *NIKCipher
	search PatientSearchIndex
	nowFn  func() time.Time
}

func NewService(pool *pgxpool.Pool, cipher *NIKCipher, search PatientSearchIndex) *Service {
	return &Service{
		pool:   pool,
		cipher: cipher,
		search: search,
		nowFn:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) MatchPatient(ctx context.Context, facilityID uuid.UUID, req MatchRequest) (MatchResponse, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil {
		return MatchResponse{}, ErrInvalidEMPIInput
	}

	var out MatchResponse
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		det, found, dErr := s.findDeterministicMatchTx(ctx, q, facilityID, req.NIK, req.IHSNumber, req.BPJSCardNo)
		if dErr != nil {
			return dErr
		}
		if found {
			out = MatchResponse{Outcome: OutcomeHardStopDeterministic, Candidates: []CandidateProfile{det}}
			return nil
		}

		if strings.TrimSpace(req.NoRM) != "" {
			normRM := NormalizeNoRM(req.NoRM)
			if !ValidateNoRM(normRM) {
				return fmt.Errorf("%w: check-digit Damm NoRM tidak sah", ErrInvalidEMPIInput)
			}
			row, rErr := q.GetActivePatientByNoRM(ctx, sqlcgen.GetActivePatientByNoRMParams{
				FacilityID: facilityID,
				NoRm:       normRM,
			})
			if rErr == nil {
				out = MatchResponse{
					Outcome: OutcomeHardStopDeterministic,
					Candidates: []CandidateProfile{{
						PatientID:   row.PatientID,
						NoRM:        row.NoRm,
						FullName:    row.FullName,
						BirthDate:   row.BirthDate.Time,
						Sex:         row.Sex,
						MotherName:  row.MotherName.String,
						PhoneLast4:  row.PhoneLast4.String,
						MatchedRule: "NORM_DAMM",
						Score:       100,
						Outcome:     OutcomeHardStopDeterministic,
					}},
				}
				return nil
			}
			if !errors.Is(rErr, pgx.ErrNoRows) {
				return rErr
			}
		}

		dob, err := parseOptionalDate(req.BirthDate, req.BirthTime)
		if err != nil {
			return err
		}
		candidates, topOutcome, cErr := s.scoreProbabilisticTx(ctx, q, facilityID, CandidateProfile{
			FullName:   req.FullName,
			BirthDate:  dob,
			Sex:        req.Sex,
			MotherName: req.MotherName,
			PhoneLast4: req.PhoneLast4,
		})
		if cErr != nil {
			return cErr
		}
		out = MatchResponse{Outcome: topOutcome, Candidates: candidates}
		return nil
	})
	if err != nil {
		return MatchResponse{}, err
	}

	if len(out.Candidates) == 0 && s.search != nil && strings.TrimSpace(req.SearchText) != "" && !searchRawNIKRegex.MatchString(req.SearchText) {
		hits, sErr := s.search.SearchPatients(ctx, facilityID, req.SearchText)
		if sErr == nil && len(hits) > 0 {
			for _, h := range hits {
				pid, pErr := uuid.Parse(h.ID)
				if pErr != nil {
					continue
				}
				dob, _ := time.Parse("2006-01-02", h.BirthDate)
				out.Candidates = append(out.Candidates, CandidateProfile{
					PatientID:   pid,
					NoRM:        h.NoRM,
					FullName:    h.FullName,
					BirthDate:   dob,
					Sex:         h.Sex,
					MotherName:  h.MotherName,
					PhoneLast4:  h.PhoneLast4,
					MatchedRule: "TYPESENSE_TEXT",
					Score:       70,
					Outcome:     OutcomeStewardReviewQueue,
				})
			}
			if len(out.Candidates) > 0 {
				out.Outcome = OutcomeStewardReviewQueue
			}
		}
	}
	return out, nil
}

func (s *Service) RegisterPatient(ctx context.Context, facilityID, actorID uuid.UUID, req RegisterPatientRequest) (PatientRecord, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil {
		return PatientRecord{}, ErrInvalidEMPIInput
	}

	sex := strings.ToUpper(strings.TrimSpace(req.Sex))
	if sex != "L" && sex != "P" && sex != "U" {
		return PatientRecord{}, fmt.Errorf("%w: jenis kelamin harus L, P, atau U", ErrInvalidEMPIInput)
	}
	dob, err := parseRequiredDate(req.BirthDate)
	if err != nil {
		return PatientRecord{}, err
	}

	hasIdentityAnchor := strings.TrimSpace(req.NIK) != "" ||
		req.IsNewborn ||
		strings.TrimSpace(req.PassportOrKITAS) != "" ||
		strings.TrimSpace(req.DinsosLetterRef) != ""
	if !hasIdentityAnchor {
		return PatientRecord{}, fmt.Errorf("%w: wajib mengisi NIK, identitas bayi baru lahir, Paspor/KITAS, atau surat pengantar Dinsos", ErrInvalidEMPIInput)
	}
	if req.IsNewborn && req.MotherPatientID == uuid.Nil && strings.TrimSpace(req.MotherName) == "" {
		return PatientRecord{}, fmt.Errorf("%w: bayi baru lahir wajib mencantumkan mother_patient_id atau mother_name", ErrInvalidEMPIInput)
	}

	var nikCiphertext, nikBlindIdx []byte
	if strings.TrimSpace(req.NIK) != "" {
		if s.cipher == nil {
			return PatientRecord{}, ErrInvalidEMPIKeys
		}
		nikCiphertext, nikBlindIdx, err = s.cipher.EncryptAndIndex(req.NIK)
		if err != nil {
			return PatientRecord{}, err
		}
	}

	screening := EvaluateFrontDoorScreening(req.CoughScreening)
	airborne := req.AirbornePrecaution || screening.AirbornePrecaution || req.TBROActive || req.TBBTAPositif

	var out PatientRecord
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)

		// Layer 1 Deterministic Hard-Stop
		det, found, dErr := s.findDeterministicMatchTx(ctx, q, facilityID, req.NIK, req.IHSNumber, req.BPJSCardNo)
		if dErr != nil {
			return dErr
		}
		if found {
			return &ConflictDuplicateError{
				BaseErr:    ErrDeterministicDuplicate,
				Outcome:    OutcomeHardStopDeterministic,
				Candidates: []CandidateProfile{det},
			}
		}

		motherName := strings.TrimSpace(req.MotherName)
		fullName := strings.TrimSpace(req.FullName)
		if req.IsNewborn && req.MotherPatientID != uuid.Nil {
			motherRow, mErr := q.GetPatientByID(ctx, sqlcgen.GetPatientByIDParams{
				FacilityID: facilityID,
				PatientID:  req.MotherPatientID,
			})
			if mErr != nil {
				return fmt.Errorf("%w: profil ibu tidak ditemukan di fasilitas aktif", ErrInvalidEMPIInput)
			}
			if motherName == "" {
				motherName = motherRow.FullName
			}
		}
		if req.IsNewborn && fullName == "" && motherName != "" {
			cleanMother := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(motherName, "Ny. "), "ny. "))
			fullName = "By. Ny. " + cleanMother
		}
		if fullName == "" {
			return fmt.Errorf("%w: nama lengkap pasien wajib diisi", ErrInvalidEMPIInput)
		}

		// Layer 2 Probabilistic Scoring
		cands, topOutcome, cErr := s.scoreProbabilisticTx(ctx, q, facilityID, CandidateProfile{
			FullName:   fullName,
			BirthDate:  dob,
			Sex:        sex,
			MotherName: motherName,
			PhoneLast4: req.PhoneLast4,
		})
		if cErr != nil {
			return cErr
		}
		if topOutcome == OutcomeHighMatchSideBySide && !req.ConfirmDistinctOverride {
			return &ConflictDuplicateError{
				BaseErr:    ErrHighProbabilityDuplicate,
				Outcome:    OutcomeHighMatchSideBySide,
				Candidates: cands,
			}
		}

		seqVal, sErr := q.NextNoRMSeq(ctx)
		if sErr != nil {
			return sErr
		}
		noRM, rmErr := FormatNoRM(uint64(seqVal)) // #nosec G115 -- PostgreSQL sequence starts at 100001 (>0)
		if rmErr != nil {
			return rmErr
		}

		allergies := req.ConfirmedAllergies
		if allergies == nil {
			allergies = []string{}
		}
		row, insErr := q.InsertEMPIPatient(ctx, sqlcgen.InsertEMPIPatientParams{
			FacilityID:         facilityID,
			NoRm:               noRM,
			NikCiphertext:      nikCiphertext,
			NikBlindIdx:        nikBlindIdx,
			IhsNumber:          optionalText(req.IHSNumber),
			BpjsCardNo:         optionalText(req.BPJSCardNo),
			FullName:           fullName,
			BirthDate:          pgtype.Date{Time: dob, Valid: true},
			Sex:                sex,
			IsMrX:              false,
			IsUnknownIdentity:  false,
			MotherName:         optionalText(motherName),
			MotherPatientID:    optionalUUID(req.MotherPatientID),
			PhoneLast4:         optionalText(trimPhoneLast4(req.PhoneLast4)),
			PassportOrKitas:    optionalText(req.PassportOrKITAS),
			DinsosLetterRef:    optionalText(req.DinsosLetterRef),
			AirbornePrecaution: airborne,
			TbRoActive:         req.TBROActive,
			TbBtaPositif:       req.TBBTAPositif,
			ConfirmedAllergies: allergies,
			FallRiskHigh:       req.FallRiskHigh,
			IsDnr:              req.IsDNR,
		})
		if insErr != nil {
			var pgErr *pgconn.PgError
			if errors.As(insErr, &pgErr) && pgErr.Code == "23505" {
				return &ConflictDuplicateError{
					BaseErr: ErrDeterministicDuplicate,
					Outcome: OutcomeHardStopDeterministic,
				}
			}
			return insErr
		}

		var reviewID *uuid.UUID
		if (topOutcome == OutcomeStewardReviewQueue || (topOutcome == OutcomeHighMatchSideBySide && req.ConfirmDistinctOverride)) && len(cands) > 0 {
			status := "PENDING"
			notes := "Skor probabilistik 65-84 memerlukan tinjauan EMPI Data Steward"
			if req.ConfirmDistinctOverride {
				status = "CONFIRMED_DISTINCT"
				notes = "Operator mengonfirmasi pasien berbeda di luar kemiripan probabilistik"
			}
			rq, rqErr := q.InsertEMPIReviewQueue(ctx, sqlcgen.InsertEMPIReviewQueueParams{
				FacilityID:         facilityID,
				CandidatePatientID: row.PatientID,
				MatchedPatientID:   cands[0].PatientID,
				MatchScore:         cands[0].Score,
				Status:             status,
				Notes:              pgtype.Text{String: notes, Valid: true},
			})
			if rqErr != nil {
				return rqErr
			}
			idCopy := rq.ReviewID
			reviewID = &idCopy
		}

		out = PatientRecord{
			PatientID:          row.PatientID,
			FacilityID:         row.FacilityID,
			NoRM:               row.NoRm,
			DisplayNoRM:        DisplayNoRM(row.NoRm),
			IHSNumber:          row.IhsNumber.String,
			BPJSCardNo:         row.BpjsCardNo.String,
			FullName:           row.FullName,
			BirthDate:          row.BirthDate.Time.Format("2006-01-02"),
			Sex:                row.Sex,
			MotherName:         row.MotherName.String,
			AirbornePrecaution: row.AirbornePrecaution,
			TBROActive:         row.TbRoActive,
			TBBTAPositif:       row.TbBtaPositif,
			ConfirmedAllergies: row.ConfirmedAllergies,
			FallRiskHigh:       row.FallRiskHigh,
			IsDNR:              row.IsDnr,
			ReviewQueueID:      reviewID,
			Screening:          &screening,
		}
		if row.MotherPatientID.Valid {
			mID := row.MotherPatientID.UUID
			out.MotherPatientID = &mID
		}
		return nil
	})
	if txErr != nil {
		return PatientRecord{}, txErr
	}

	s.syncSearchBestEffort(ctx, out, motherNameOrEmpty(req.MotherName), trimPhoneLast4(req.PhoneLast4), "")
	return out, nil
}

func (s *Service) QuickRegisterMrX(ctx context.Context, facilityID, actorID uuid.UUID, req QuickMrXRequest) (PatientRecord, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil {
		return PatientRecord{}, ErrInvalidEMPIInput
	}
	sex := strings.ToUpper(strings.TrimSpace(req.EstimatedSex))
	if sex != "L" && sex != "P" && sex != "U" {
		return PatientRecord{}, fmt.Errorf("%w: estimasi jenis kelamin Mr.X/Mrs.X wajib L, P, atau U", ErrInvalidEMPIInput)
	}
	marks := strings.TrimSpace(req.DistinguishingMarks)
	photo := strings.TrimSpace(req.TempPhotoRef)
	if marks == "" && photo == "" {
		return PatientRecord{}, fmt.Errorf("%w: registrasi cepat Mr.X wajib mengisi ciri khusus atau foto sementara", ErrInvalidEMPIInput)
	}

	birthYear := req.ApproximateBirthYr
	if birthYear < 1900 || birthYear > s.nowFn().Year() {
		birthYear = s.nowFn().Year() - 35
	}
	dob := time.Date(birthYear, 1, 1, 0, 0, 0, 0, time.UTC)

	var out PatientRecord
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		seqVal, sErr := q.NextNoRMSeq(ctx)
		if sErr != nil {
			return sErr
		}
		noRM, rmErr := FormatNoRM(uint64(seqVal)) // #nosec G115 -- PostgreSQL sequence starts at 100001 (>0)
		if rmErr != nil {
			return rmErr
		}
		prefix := "Tn. X"
		if sex == "P" {
			prefix = "Ny. X"
		}
		fullName := fmt.Sprintf("%s Tanpa Identitas (%s)", prefix, DisplayNoRM(noRM))
		row, insErr := q.InsertEMPIPatient(ctx, sqlcgen.InsertEMPIPatientParams{
			FacilityID:          facilityID,
			NoRm:                noRM,
			FullName:            fullName,
			BirthDate:           pgtype.Date{Time: dob, Valid: true},
			Sex:                 sex,
			IsMrX:               true,
			IsUnknownIdentity:   true,
			DistinguishingMarks: optionalText(marks),
			TempPhotoRef:        optionalText(photo),
			ConfirmedAllergies:  []string{},
		})
		if insErr != nil {
			return insErr
		}
		out = PatientRecord{
			PatientID:          row.PatientID,
			FacilityID:         row.FacilityID,
			NoRM:               row.NoRm,
			DisplayNoRM:        DisplayNoRM(row.NoRm),
			FullName:           row.FullName,
			BirthDate:          row.BirthDate.Time.Format("2006-01-02"),
			Sex:                row.Sex,
			IsMrX:              true,
			IsUnknownIdentity:  true,
			ConfirmedAllergies: row.ConfirmedAllergies,
		}
		return nil
	})
	if txErr != nil {
		return PatientRecord{}, txErr
	}
	s.syncSearchBestEffort(ctx, out, "", "", "")
	return out, nil
}

func (s *Service) MergePatients(ctx context.Context, principal *iam.Principal, sourcePatientID, targetPatientID uuid.UUID, reason string) (MergeResult, error) {
	if s == nil || s.pool == nil || principal == nil || principal.ActiveFacilityID == uuid.Nil || principal.ActorID == uuid.Nil {
		return MergeResult{}, ErrEMPIForbidden
	}
	if !principal.HasRole("EMPI_STEWARD") {
		return MergeResult{}, ErrEMPIForbidden
	}
	if sourcePatientID == uuid.Nil || targetPatientID == uuid.Nil || sourcePatientID == targetPatientID {
		return MergeResult{}, fmt.Errorf("%w: source dan target patient_id harus berbeda dan valid", ErrInvalidEMPIInput)
	}
	cleanReason := strings.TrimSpace(reason)
	if utf8.RuneCountInString(cleanReason) < 10 {
		return MergeResult{}, fmt.Errorf("%w: alasan penggabungan EMPI wajib minimal 10 karakter bermakna", ErrInvalidEMPIInput)
	}

	facilityID := principal.ActiveFacilityID
	var out MergeResult
	var updatedSource PatientRecord
	var updatedPhone4 string

	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: principal.ActorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		src, tgt, lErr := lockPatientPairForUpdate(ctx, q, facilityID, sourcePatientID, targetPatientID)
		if lErr != nil {
			return lErr
		}
		if src.MergedIntoID.Valid || tgt.MergedIntoID.Valid {
			return fmt.Errorf("%w: pasien sumber atau target sudah berstatus merged", ErrInvalidMergeState)
		}

		srcActive, saErr := q.ListActiveEncountersByPatient(ctx, sqlcgen.ListActiveEncountersByPatientParams{FacilityID: facilityID, PatientID: sourcePatientID})
		if saErr != nil {
			return saErr
		}
		tgtActive, taErr := q.ListActiveEncountersByPatient(ctx, sqlcgen.ListActiveEncountersByPatientParams{FacilityID: facilityID, PatientID: targetPatientID})
		if taErr != nil {
			return taErr
		}
		if len(srcActive) > 0 && len(tgtActive) > 0 {
			return ErrConcurrentEncounters
		}

		allSourceEncIDs, aeErr := q.ListAllEncounterIDsByPatient(ctx, sqlcgen.ListAllEncounterIDsByPatientParams{FacilityID: facilityID, PatientID: sourcePatientID})
		if aeErr != nil {
			return aeErr
		}
		var reassigned []uuid.UUID
		if len(allSourceEncIDs) > 0 {
			if _, cfgErr := q.SetEMPILineageReassignContext(ctx); cfgErr != nil {
				return cfgErr
			}
			reassigned, aeErr = q.ReassignEncountersByIDs(ctx, sqlcgen.ReassignEncountersByIDsParams{
				FacilityID:  facilityID,
				PatientID:   sourcePatientID,
				PatientID_2: targetPatientID,
				Column4:     allSourceEncIDs,
			})
			if aeErr != nil {
				return aeErr
			}
			if _, bErr := q.ReassignBedsPatientByEncounterIDs(ctx, sqlcgen.ReassignBedsPatientByEncounterIDsParams{
				FacilityID:       facilityID,
				CurrentPatientID: uuid.NullUUID{UUID: sourcePatientID, Valid: true},
				CurrentPatientID_2: uuid.NullUUID{UUID: targetPatientID, Valid: true},
				Column4:          allSourceEncIDs,
			}); bErr != nil {
				return bErr
			}
			if _, abErr := q.ReassignAntrolBookingsPatientByEncounterIDs(ctx, sqlcgen.ReassignAntrolBookingsPatientByEncounterIDsParams{
				FacilityID:  facilityID,
				PatientID:   sourcePatientID,
				PatientID_2: targetPatientID,
				Column4:     allSourceEncIDs,
			}); abErr != nil {
				return abErr
			}
			if _, gcErr := q.ReassignGeneralConsentsPatientByEncounterIDs(ctx, sqlcgen.ReassignGeneralConsentsPatientByEncounterIDsParams{
				FacilityID:  facilityID,
				PatientID:   sourcePatientID,
				PatientID_2: targetPatientID,
				Column4:     allSourceEncIDs,
			}); gcErr != nil {
				return gcErr
			}
		}
		if reassigned == nil {
			reassigned = []uuid.UUID{}
		}
		reassignedRaw, mErr := json.Marshal(reassigned)
		if mErr != nil {
			return mErr
		}

		if _, uErr := q.SetPatientMergedInto(ctx, sqlcgen.SetPatientMergedIntoParams{
			FacilityID:   facilityID,
			PatientID:    sourcePatientID,
			MergedIntoID: uuid.NullUUID{UUID: targetPatientID, Valid: true},
		}); uErr != nil {
			return uErr
		}

		lin, lErr := q.InsertEMPILineage(ctx, sqlcgen.InsertEMPILineageParams{
			FacilityID:             facilityID,
			Action:                 "MERGE",
			SourcePatientID:        sourcePatientID,
			TargetPatientID:        targetPatientID,
			ActorID:                principal.ActorID,
			Reason:                 cleanReason,
			ReassignedEncounterIds: reassignedRaw,
		})
		if lErr != nil {
			return lErr
		}

		out = MergeResult{
			LineageID:              lin.LineageID,
			Action:                 "MERGE",
			SourcePatientID:        sourcePatientID,
			TargetPatientID:        targetPatientID,
			ReassignedEncounterIDs: reassigned,
		}
		updatedSource = patientFromGetRow(sqlcgen.GetPatientByIDRow(src))
		updatedPhone4 = src.PhoneLast4.String
		return nil
	})
	if txErr != nil {
		return MergeResult{}, txErr
	}

	s.syncSearchBestEffort(ctx, updatedSource, updatedSource.MotherName, updatedPhone4, targetPatientID.String())
	return out, nil
}

func (s *Service) UnmergePatients(ctx context.Context, principal *iam.Principal, sourcePatientID, targetPatientID uuid.UUID, reason string) (MergeResult, error) {
	if s == nil || s.pool == nil || principal == nil || principal.ActiveFacilityID == uuid.Nil || principal.ActorID == uuid.Nil {
		return MergeResult{}, ErrEMPIForbidden
	}
	if !principal.HasRole("EMPI_STEWARD") {
		return MergeResult{}, ErrEMPIForbidden
	}
	if sourcePatientID == uuid.Nil || targetPatientID == uuid.Nil || sourcePatientID == targetPatientID {
		return MergeResult{}, fmt.Errorf("%w: source dan target patient_id harus berbeda dan valid", ErrInvalidEMPIInput)
	}
	cleanReason := strings.TrimSpace(reason)
	if utf8.RuneCountInString(cleanReason) < 10 {
		return MergeResult{}, fmt.Errorf("%w: alasan unmerge EMPI wajib minimal 10 karakter bermakna", ErrInvalidEMPIInput)
	}

	facilityID := principal.ActiveFacilityID
	var out MergeResult
	var restoredSource PatientRecord
	var restoredPhone4 string

	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: principal.ActorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		src, _, lockErr := lockPatientPairForUpdate(ctx, q, facilityID, sourcePatientID, targetPatientID)
		if lockErr != nil {
			return lockErr
		}
		if !src.MergedIntoID.Valid || src.MergedIntoID.UUID != targetPatientID {
			return fmt.Errorf("%w: pasien sumber tidak sedang ter-merge ke target tersebut", ErrInvalidMergeState)
		}

		latestMerge, lErr := q.GetLatestMergeLineageForSource(ctx, sqlcgen.GetLatestMergeLineageForSourceParams{
			FacilityID:      facilityID,
			SourcePatientID: sourcePatientID,
		})
		if lErr != nil {
			return fmt.Errorf("%w: riwayat merge asal tidak ditemukan", ErrInvalidMergeState)
		}

		var encIDs []uuid.UUID
		if err := json.Unmarshal(latestMerge.ReassignedEncounterIds, &encIDs); err != nil {
			return err
		}

		var restoredIDs []uuid.UUID
		if len(encIDs) > 0 {
			if _, cfgErr := q.SetEMPILineageReassignContext(ctx); cfgErr != nil {
				return cfgErr
			}
			restoredIDs, lErr = q.ReassignEncountersByIDs(ctx, sqlcgen.ReassignEncountersByIDsParams{
				FacilityID:  facilityID,
				PatientID:   targetPatientID,
				PatientID_2: sourcePatientID,
				Column4:     encIDs,
			})
			if lErr != nil {
				return lErr
			}
			if _, bErr := q.ReassignBedsPatientByEncounterIDs(ctx, sqlcgen.ReassignBedsPatientByEncounterIDsParams{
				FacilityID:         facilityID,
				CurrentPatientID:   uuid.NullUUID{UUID: targetPatientID, Valid: true},
				CurrentPatientID_2: uuid.NullUUID{UUID: sourcePatientID, Valid: true},
				Column4:            encIDs,
			}); bErr != nil {
				return bErr
			}
			if _, abErr := q.ReassignAntrolBookingsPatientByEncounterIDs(ctx, sqlcgen.ReassignAntrolBookingsPatientByEncounterIDsParams{
				FacilityID:  facilityID,
				PatientID:   targetPatientID,
				PatientID_2: sourcePatientID,
				Column4:     encIDs,
			}); abErr != nil {
				return abErr
			}
			if _, gcErr := q.ReassignGeneralConsentsPatientByEncounterIDs(ctx, sqlcgen.ReassignGeneralConsentsPatientByEncounterIDsParams{
				FacilityID:  facilityID,
				PatientID:   targetPatientID,
				PatientID_2: sourcePatientID,
				Column4:     encIDs,
			}); gcErr != nil {
				return gcErr
			}
		}
		if restoredIDs == nil {
			restoredIDs = []uuid.UUID{}
		}
		restoredRaw, mErr := json.Marshal(restoredIDs)
		if mErr != nil {
			return mErr
		}

		if _, uErr := q.SetPatientMergedInto(ctx, sqlcgen.SetPatientMergedIntoParams{
			FacilityID:   facilityID,
			PatientID:    sourcePatientID,
			MergedIntoID: uuid.NullUUID{Valid: false},
		}); uErr != nil {
			return uErr
		}

		lin, insErr := q.InsertEMPILineage(ctx, sqlcgen.InsertEMPILineageParams{
			FacilityID:             facilityID,
			Action:                 "UNMERGE",
			SourcePatientID:        sourcePatientID,
			TargetPatientID:        targetPatientID,
			ActorID:                principal.ActorID,
			Reason:                 cleanReason,
			ReassignedEncounterIds: restoredRaw,
		})
		if insErr != nil {
			return insErr
		}

		out = MergeResult{
			LineageID:              lin.LineageID,
			Action:                 "UNMERGE",
			SourcePatientID:        sourcePatientID,
			TargetPatientID:        targetPatientID,
			ReassignedEncounterIDs: restoredIDs,
		}
		restoredSource = patientFromGetRow(sqlcgen.GetPatientByIDRow(src))
		restoredPhone4 = src.PhoneLast4.String
		return nil
	})
	if txErr != nil {
		return MergeResult{}, txErr
	}

	s.syncSearchBestEffort(ctx, restoredSource, restoredSource.MotherName, restoredPhone4, "")
	return out, nil
}

func (s *Service) BuildPatientWristbandZPL(ctx context.Context, facilityID, patientID uuid.UUID) (WristbandOutput, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || patientID == uuid.Nil {
		return WristbandOutput{}, ErrInvalidEMPIInput
	}
	var out WristbandOutput
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID}, func(ctx context.Context, tx pgx.Tx) error {
		row, rErr := sqlcgen.New(tx).GetPatientByID(ctx, sqlcgen.GetPatientByIDParams{
			FacilityID: facilityID,
			PatientID:  patientID,
		})
		if rErr != nil {
			if errors.Is(rErr, pgx.ErrNoRows) {
				return ErrPatientNotFound
			}
			return rErr
		}
		var motherID uuid.UUID
		if row.MotherPatientID.Valid {
			motherID = row.MotherPatientID.UUID
		}
		zpl, zErr := GenerateWristbandZPL(WristbandInput{
			PatientID:          row.PatientID,
			NoRM:               row.NoRm,
			FullName:           row.FullName,
			BirthDate:          row.BirthDate.Time,
			Sex:                row.Sex,
			IsNewborn:          row.MotherPatientID.Valid,
			MotherName:         row.MotherName.String,
			MotherPatientID:    motherID,
			ConfirmedAllergies: row.ConfirmedAllergies,
			FallRiskHigh:       row.FallRiskHigh,
			IsDNR:              row.IsDnr,
			TBROActive:         row.TbRoActive,
			AirbornePrecaution: row.AirbornePrecaution,
		})
		if zErr != nil {
			return zErr
		}
		out = zpl
		return nil
	})
	return out, err
}

func (s *Service) findDeterministicMatchTx(ctx context.Context, q *sqlcgen.Queries, facilityID uuid.UUID, nikRaw, ihsRaw, bpjsRaw string) (CandidateProfile, bool, error) {
	if strings.TrimSpace(nikRaw) != "" {
		if s.cipher == nil {
			return CandidateProfile{}, false, ErrInvalidEMPIKeys
		}
		blindIdx, err := s.cipher.BlindIndex(nikRaw)
		if err != nil {
			return CandidateProfile{}, false, err
		}
		row, err := q.GetActivePatientByNIKBlindIdx(ctx, sqlcgen.GetActivePatientByNIKBlindIdxParams{
			FacilityID:  facilityID,
			NikBlindIdx: blindIdx,
		})
		if err == nil {
			return CandidateProfile{
				PatientID:   row.PatientID,
				NoRM:        row.NoRm,
				FullName:    row.FullName,
				BirthDate:   row.BirthDate.Time,
				Sex:         row.Sex,
				MotherName:  row.MotherName.String,
				PhoneLast4:  row.PhoneLast4.String,
				MatchedRule: "NIK_BLIND_INDEX",
				Score:       100,
				Outcome:     OutcomeHardStopDeterministic,
			}, true, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return CandidateProfile{}, false, err
		}
	}

	if ihs := strings.TrimSpace(ihsRaw); ihs != "" {
		row, err := q.GetActivePatientByIHS(ctx, sqlcgen.GetActivePatientByIHSParams{
			FacilityID: facilityID,
			IhsNumber:  pgtype.Text{String: ihs, Valid: true},
		})
		if err == nil {
			return CandidateProfile{
				PatientID:   row.PatientID,
				NoRM:        row.NoRm,
				FullName:    row.FullName,
				BirthDate:   row.BirthDate.Time,
				Sex:         row.Sex,
				MotherName:  row.MotherName.String,
				PhoneLast4:  row.PhoneLast4.String,
				MatchedRule: "IHS_NUMBER",
				Score:       100,
				Outcome:     OutcomeHardStopDeterministic,
			}, true, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return CandidateProfile{}, false, err
		}
	}

	if bpjs := strings.TrimSpace(bpjsRaw); bpjs != "" {
		row, err := q.GetActivePatientByBPJS(ctx, sqlcgen.GetActivePatientByBPJSParams{
			FacilityID: facilityID,
			BpjsCardNo: pgtype.Text{String: bpjs, Valid: true},
		})
		if err == nil {
			return CandidateProfile{
				PatientID:   row.PatientID,
				NoRM:        row.NoRm,
				FullName:    row.FullName,
				BirthDate:   row.BirthDate.Time,
				Sex:         row.Sex,
				MotherName:  row.MotherName.String,
				PhoneLast4:  row.PhoneLast4.String,
				MatchedRule: "BPJS_CARD_NO",
				Score:       100,
				Outcome:     OutcomeHardStopDeterministic,
			}, true, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return CandidateProfile{}, false, err
		}
	}
	return CandidateProfile{}, false, nil
}

func lockPatientPairForUpdate(ctx context.Context, q *sqlcgen.Queries, facilityID, sourceID, targetID uuid.UUID) (sqlcgen.GetPatientByIDForUpdateRow, sqlcgen.GetPatientByIDForUpdateRow, error) {
	firstID, secondID := sourceID, targetID
	swapped := false
	if secondID.String() < firstID.String() {
		firstID, secondID = secondID, firstID
		swapped = true
	}
	firstRow, err := q.GetPatientByIDForUpdate(ctx, sqlcgen.GetPatientByIDForUpdateParams{FacilityID: facilityID, PatientID: firstID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.GetPatientByIDForUpdateRow{}, sqlcgen.GetPatientByIDForUpdateRow{}, ErrPatientNotFound
		}
		return sqlcgen.GetPatientByIDForUpdateRow{}, sqlcgen.GetPatientByIDForUpdateRow{}, err
	}
	secondRow, err := q.GetPatientByIDForUpdate(ctx, sqlcgen.GetPatientByIDForUpdateParams{FacilityID: facilityID, PatientID: secondID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.GetPatientByIDForUpdateRow{}, sqlcgen.GetPatientByIDForUpdateRow{}, ErrPatientNotFound
		}
		return sqlcgen.GetPatientByIDForUpdateRow{}, sqlcgen.GetPatientByIDForUpdateRow{}, err
	}
	if swapped {
		return secondRow, firstRow, nil
	}
	return firstRow, secondRow, nil
}

func (s *Service) scoreProbabilisticTx(ctx context.Context, q *sqlcgen.Queries, facilityID uuid.UUID, probe CandidateProfile) ([]CandidateProfile, MatchOutcome, error) {
	if strings.TrimSpace(probe.FullName) == "" {
		return nil, OutcomeNoMatch, nil
	}
	cleanedName := cleanPersonName(probe.FullName)
	var namePrefix2 string
	runes := []rune(cleanedName)
	if len(runes) >= 2 {
		namePrefix2 = string(runes[:2])
	}
	rows, err := q.ListProbabilisticCandidates(ctx, sqlcgen.ListProbabilisticCandidatesParams{
		FacilityID:   facilityID,
		HasBirthDate: !probe.BirthDate.IsZero(),
		BirthDate:    pgtype.Date{Time: probe.BirthDate, Valid: !probe.BirthDate.IsZero()},
		PhoneLast4:   strings.TrimSpace(probe.PhoneLast4),
		NamePrefix2:  namePrefix2,
	})
	if err != nil {
		return nil, OutcomeNoMatch, err
	}
	matches := make([]CandidateProfile, 0)
	for _, r := range rows {
		existing := CandidateProfile{
			PatientID:  r.PatientID,
			NoRM:       r.NoRm,
			FullName:   r.FullName,
			BirthDate:  r.BirthDate.Time,
			Sex:        r.Sex,
			MotherName: r.MotherName.String,
			PhoneLast4: r.PhoneLast4.String,
		}
		score, outcome := ScoreProbabilistic(probe, existing)
		if outcome != OutcomeNoMatch {
			existing.Score = score
			existing.Outcome = outcome
			existing.MatchedRule = "PROBABILISTIC_JW_SOUNDEX"
			matches = append(matches, existing)
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Score > matches[j].Score
	})
	if len(matches) == 0 {
		return matches, OutcomeNoMatch, nil
	}
	return matches, matches[0].Outcome, nil
}

func (s *Service) syncSearchBestEffort(ctx context.Context, rec PatientRecord, motherName, phoneLast4, mergedInto string) {
	if s.search == nil {
		return
	}
	if err := s.search.UpsertPatient(ctx, TypesensePatientDoc{
		ID:                 rec.PatientID.String(),
		FacilityID:         rec.FacilityID.String(),
		NoRM:               rec.NoRM,
		FullName:           rec.FullName,
		BirthDate:          rec.BirthDate,
		Sex:                rec.Sex,
		MotherName:         strings.TrimSpace(motherName),
		PhoneLast4:         strings.TrimSpace(phoneLast4),
		AirbornePrecaution: rec.AirbornePrecaution,
		TBROActive:         rec.TBROActive,
		IsMrX:              rec.IsMrX,
		IsMerged:           mergedInto != "",
		MergedIntoID:       mergedInto,
		CreatedAt:          s.nowFn().Unix(),
	}); err != nil {
		slog.WarnContext(ctx, "gagal menyinkronkan indeks Typesense EMPI",
			"facility_id", rec.FacilityID.String(),
			"patient_id", rec.PatientID.String(),
			"error", httpplatform.ScrubPII(err.Error()),
		)
	}
}

func patientFromGetRow(row sqlcgen.GetPatientByIDRow) PatientRecord {
	return PatientRecord{
		PatientID:          row.PatientID,
		FacilityID:         row.FacilityID,
		NoRM:               row.NoRm,
		DisplayNoRM:        DisplayNoRM(row.NoRm),
		IHSNumber:          row.IhsNumber.String,
		BPJSCardNo:         row.BpjsCardNo.String,
		FullName:           row.FullName,
		BirthDate:          row.BirthDate.Time.Format("2006-01-02"),
		Sex:                row.Sex,
		IsMrX:              row.IsMrX,
		IsUnknownIdentity:  row.IsUnknownIdentity,
		MotherName:         row.MotherName.String,
		AirbornePrecaution: row.AirbornePrecaution,
		TBROActive:         row.TbRoActive,
		TBBTAPositif:       row.TbBtaPositif,
		ConfirmedAllergies: row.ConfirmedAllergies,
		FallRiskHigh:       row.FallRiskHigh,
		IsDNR:              row.IsDnr,
	}
}

func parseRequiredDate(raw string) (time.Time, error) {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return time.Time{}, fmt.Errorf("%w: birth_date (YYYY-MM-DD) wajib diisi", ErrInvalidEMPIInput)
	}
	parsed, err := time.Parse("2006-01-02", clean)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: format birth_date harus YYYY-MM-DD", ErrInvalidEMPIInput)
	}
	return parsed.UTC(), nil
}

func parseOptionalDate(raw string, fallback time.Time) (time.Time, error) {
	if !fallback.IsZero() {
		return fallback.UTC(), nil
	}
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse("2006-01-02", clean)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: format birth_date harus YYYY-MM-DD", ErrInvalidEMPIInput)
	}
	return parsed.UTC(), nil
}

func optionalText(raw string) pgtype.Text {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: clean, Valid: true}
}

func optionalUUID(id uuid.UUID) uuid.NullUUID {
	if id == uuid.Nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: id, Valid: true}
}

func trimPhoneLast4(raw string) string {
	clean := strings.TrimSpace(raw)
	if len(clean) >= 4 {
		return clean[len(clean)-4:]
	}
	return ""
}

func motherNameOrEmpty(raw string) string {
	return strings.TrimSpace(raw)
}
