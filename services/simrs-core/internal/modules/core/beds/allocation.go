package beds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

const defaultUVCDecontaminationDuration = 45 * time.Minute

var (
	ErrInvalidBedInput      = errors.New("parameter manajemen kamar/bed KRIS tidak valid")
	ErrBedNotFound          = errors.New("kamar atau tempat tidur tidak ditemukan di fasilitas aktif")
	ErrBedNotAvailable      = errors.New("tempat tidur tidak dalam status AVAILABLE untuk penempatan")
	ErrDecontaminationActive = errors.New("timer dekontaminasi terminal UV-C/HEPA masih berjalan; bed terkunci hingga selesai")
	ErrCohortViolation      = errors.New("pelanggaran kunci kohort PPI TB-RO atau pemisahan gender/usia KRIS")
	ErrInvalidSurgeOverride = errors.New("surge override hanya diizinkan untuk diagnosis kohort sejenis dengan persetujuan ganda Komite PPI & Kabid Yanmed")
)

type SafeAlternativeBed struct {
	BedID            uuid.UUID `json:"bed_id"`
	WardCode         string    `json:"ward_code"`
	BedCode          string    `json:"bed_code"`
	RoomCode         string    `json:"room_code"`
	CohortPolicy     string    `json:"cohort_policy"`
	IsNegPressureIso bool      `json:"is_neg_pressure_iso"`
}

// CohortViolationError communicates FR-009 PPI / KRIS cohort blocks along with safe alternative beds.
type CohortViolationError struct {
	Code         string
	Detail       string
	Alternatives []SafeAlternativeBed
}

func (e *CohortViolationError) Error() string {
	return fmt.Sprintf("%s (%s): %s", ErrCohortViolation.Error(), e.Code, e.Detail)
}

func (e *CohortViolationError) Unwrap() error {
	return ErrCohortViolation
}

type CreateRoomRequest struct {
	WardCode             string  `json:"ward_code"`
	RoomCode             string  `json:"room_code"`
	MaxBeds              int32   `json:"max_beds"`
	IsKRISExempt         bool    `json:"is_kris_exempt"`
	KRISExemptReason     string  `json:"kris_exempt_reason,omitempty"`
	IsNegPressureIso     bool    `json:"is_neg_pressure_iso"`
	CohortPolicy         string  `json:"cohort_policy"`
	NegPressurePa        float64 `json:"neg_pressure_pa,omitempty"`
	KRISO2OutletBroken   bool    `json:"kris_o2_outlet_broken,omitempty"`
	KRISVentilationFalse bool    `json:"kris_ventilation_false,omitempty"`
}

type CreateBedRequest struct {
	RoomID   uuid.UUID `json:"room_id"`
	WardCode string    `json:"ward_code"`
	BedCode  string    `json:"bed_code"`
}

type SurgeOverrideApproval struct {
	DiagnosisCohort       string    `json:"diagnosis_cohort"`
	RequestedBy           uuid.UUID `json:"requested_by"`
	PPIApproverID         uuid.UUID `json:"ppi_approver_id"`
	KabidYanmedApproverID uuid.UUID `json:"kabid_yanmed_approver_id"`
	Reason                string    `json:"reason"`
}

type AllocateBedRequest struct {
	PatientID     uuid.UUID              `json:"patient_id"`
	EncounterID   uuid.UUID              `json:"encounter_id"`
	BedID         uuid.UUID              `json:"bed_id"`
	ConsentID     uuid.UUID              `json:"consent_id,omitempty"`
	SurgeOverride *SurgeOverrideApproval `json:"surge_override,omitempty"`
}

type AllocationResult struct {
	BedID             uuid.UUID `json:"bed_id"`
	RoomID            uuid.UUID `json:"room_id"`
	EncounterID       uuid.UUID `json:"encounter_id"`
	PatientID         uuid.UUID `json:"patient_id"`
	WardCode          string    `json:"ward_code"`
	BedCode           string    `json:"bed_code"`
	Status            string    `json:"status"`
	AplicaresOutboxID uuid.UUID `json:"aplicares_outbox_id"`
}

type ReleaseBedResult struct {
	BedID                uuid.UUID  `json:"bed_id"`
	Status               string     `json:"status"`
	DecontaminationUntil *time.Time `json:"decontamination_until,omitempty"`
	AplicaresOutboxID    uuid.UUID  `json:"aplicares_outbox_id"`
}

type HVACFailureResult struct {
	RoomID             uuid.UUID   `json:"room_id"`
	PressurePa         float64     `json:"pressure_pa"`
	OutOfServiceBeds   []uuid.UUID `json:"out_of_service_beds"`
	RelocationRequired []uuid.UUID `json:"relocation_required_bed_ids"`
	IPSRSTicketOutbox  *uuid.UUID  `json:"ipsrs_ticket_outbox_id,omitempty"`
	AplicaresOutboxIDs []uuid.UUID `json:"aplicares_outbox_ids"`
}

// BedService enforces 12-criteria KRIS readiness, TB-RO/gender/age cohort locks, UV-C/HVAC states, ADT, and General Consent gates.
type BedService struct {
	pool  *pgxpool.Pool
	nowFn func() time.Time
}

func NewBedService(pool *pgxpool.Pool) *BedService {
	return &BedService{
		pool:  pool,
		nowFn: func() time.Time { return time.Now().UTC() },
	}
}

func (s *BedService) WithClock(fn func() time.Time) *BedService {
	if fn != nil {
		s.nowFn = fn
	}
	return s
}

func (s *BedService) CreateRoom(ctx context.Context, facilityID, actorID uuid.UUID, req CreateRoomRequest) (sqlcgen.CoreBedRoom, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || req.MaxBeds <= 0 {
		return sqlcgen.CoreBedRoom{}, ErrInvalidBedInput
	}
	ward := strings.ToUpper(strings.TrimSpace(req.WardCode))
	room := strings.ToUpper(strings.TrimSpace(req.RoomCode))
	if ward == "" || room == "" {
		return sqlcgen.CoreBedRoom{}, ErrInvalidBedInput
	}
	if !req.IsKRISExempt && req.MaxBeds > 4 {
		return sqlcgen.CoreBedRoom{}, fmt.Errorf("%w: kamar KRIS standar dibatasi maksimal 4 tempat tidur", ErrInvalidBedInput)
	}
	policy := strings.ToUpper(strings.TrimSpace(req.CohortPolicy))
	if policy == "" {
		if req.IsNegPressureIso {
			policy = "ISOLATION_SINGLE"
		} else {
			policy = "GENERAL"
		}
	}

	var pa pgtype.Float8
	if req.IsNegPressureIso || req.NegPressurePa != 0 {
		pVal := req.NegPressurePa
		if req.IsNegPressureIso && pVal == 0 {
			pVal = -8.0
		}
		pa = pgtype.Float8{Float64: pVal, Valid: true}
	}
	var exemptReason pgtype.Text
	if req.IsKRISExempt {
		r := strings.ToUpper(strings.TrimSpace(req.KRISExemptReason))
		if r == "" {
			if req.IsNegPressureIso {
				r = "NEG_PRESSURE_ISOLATION"
			} else {
				return sqlcgen.CoreBedRoom{}, fmt.Errorf("%w: kamar exempt KRIS wajib mencantumkan kris_exempt_reason", ErrInvalidBedInput)
			}
		}
		exemptReason = pgtype.Text{String: r, Valid: true}
	}

	var out sqlcgen.CoreBedRoom
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		var cErr error
		out, cErr = sqlcgen.New(tx).CreateBedRoom(ctx, sqlcgen.CreateBedRoomParams{
			FacilityID:                 facilityID,
			WardCode:                   ward,
			RoomCode:                   room,
			MaxBeds:                    req.MaxBeds,
			IsKrisExempt:               req.IsKRISExempt,
			KrisExemptReason:           exemptReason,
			IsNegPressureIso:           req.IsNegPressureIso,
			CohortPolicy:               policy,
			KrisBuildingPorosity:       true,
			KrisVentilation6ach:        !req.KRISVentilationFalse,
			KrisLightingOk:             true,
			KrisBedAdjustable:          true,
			KrisBedsideCabinet:         true,
			KrisTemp2026c:              true,
			KrisSeparationGenderAgeInf: true,
			KrisMax4Beds:               req.IsKRISExempt || req.MaxBeds <= 4,
			KrisCurtainPartition:       true,
			KrisEnsuiteBathroom:        true,
			KrisAccessibleBathroom:     true,
			KrisO2Outlet:               !req.KRISO2OutletBroken,
			NegPressurePa:              pa,
		})
		return cErr
	})
	return out, err
}

func (s *BedService) CreateBed(ctx context.Context, facilityID, actorID uuid.UUID, req CreateBedRequest) (sqlcgen.CoreLocationsBed, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || req.RoomID == uuid.Nil {
		return sqlcgen.CoreLocationsBed{}, ErrInvalidBedInput
	}
	bedCode := strings.ToUpper(strings.TrimSpace(req.BedCode))
	if bedCode == "" {
		return sqlcgen.CoreLocationsBed{}, ErrInvalidBedInput
	}

	var out sqlcgen.CoreLocationsBed
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		room, gErr := q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: req.RoomID})
		if gErr != nil {
			if errors.Is(gErr, pgx.ErrNoRows) {
				return ErrBedNotFound
			}
			return gErr
		}
		existingBeds, lErr := q.ListBedsInRoomForUpdate(ctx, sqlcgen.ListBedsInRoomForUpdateParams{FacilityID: facilityID, RoomID: room.RoomID})
		if lErr != nil {
			return lErr
		}
		if len(existingBeds) >= int(room.MaxBeds) {
			return fmt.Errorf("%w: kapasitas maksimal kamar %d bed terlampaui", ErrInvalidBedInput, room.MaxBeds)
		}
		ward := room.WardCode
		if w := strings.ToUpper(strings.TrimSpace(req.WardCode)); w != "" {
			ward = w
		}
		var cErr error
		out, cErr = q.CreateLocationBed(ctx, sqlcgen.CreateLocationBedParams{
			FacilityID: facilityID,
			RoomID:     room.RoomID,
			WardCode:   ward,
			BedCode:    bedCode,
			Status:     "AVAILABLE",
		})
		return cErr
	})
	return out, err
}

func (s *BedService) UpdateRoomKRISO2Status(ctx context.Context, facilityID, actorID, roomID uuid.UUID, o2OK bool) error {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || roomID == uuid.Nil {
		return ErrInvalidBedInput
	}
	return db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		room, gErr := q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: roomID})
		if gErr != nil {
			if errors.Is(gErr, pgx.ErrNoRows) {
				return ErrBedNotFound
			}
			return gErr
		}
		_, uErr := q.UpdateBedRoomKRISO2AndPressure(ctx, sqlcgen.UpdateBedRoomKRISO2AndPressureParams{
			FacilityID:    facilityID,
			RoomID:        room.RoomID,
			KrisO2Outlet:  o2OK,
			NegPressurePa: room.NegPressurePa,
		})
		return uErr
	})
}

func (s *BedService) GetKRISDashboard(ctx context.Context, facilityID uuid.UUID) (KRISDashboard, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil {
		return KRISDashboard{}, ErrInvalidBedInput
	}
	var dash KRISDashboard
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID}, func(ctx context.Context, tx pgx.Tx) error {
		rooms, lErr := sqlcgen.New(tx).ListBedRoomsByFacility(ctx, facilityID)
		if lErr != nil {
			return lErr
		}
		dash = BuildKRISDashboard(facilityID, rooms)
		return nil
	})
	return dash, err
}

func (s *BedService) AllocateBedForAdmission(ctx context.Context, facilityID, actorID uuid.UUID, req AllocateBedRequest) (AllocationResult, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || req.PatientID == uuid.Nil || req.BedID == uuid.Nil || req.EncounterID == uuid.Nil {
		return AllocationResult{}, ErrInvalidBedInput
	}
	now := s.nowFn().UTC()

	var targetRoomID uuid.UUID
	var allRooms []sqlcgen.CoreBedRoom
	var allBeds []sqlcgen.CoreLocationsBed

	if preErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		var lErr error
		allRooms, lErr = q.ListBedRoomsByFacility(ctx, facilityID)
		if lErr != nil {
			return lErr
		}
		allBeds, lErr = q.ListBedsByFacility(ctx, facilityID)
		if lErr != nil {
			return lErr
		}
		for _, b := range allBeds {
			if b.BedID == req.BedID {
				targetRoomID = b.RoomID
				break
			}
		}
		return nil
	}); preErr != nil {
		return AllocationResult{}, preErr
	}
	if targetRoomID == uuid.Nil {
		return AllocationResult{}, ErrBedNotFound
	}

	var out AllocationResult
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		// Lock room BEFORE bed row (deterministic deadlock-free hierarchy).
		room, rErr := q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: targetRoomID})
		if rErr != nil {
			return rErr
		}
		bed, bErr := q.GetBedByIDForUpdate(ctx, sqlcgen.GetBedByIDForUpdateParams{FacilityID: facilityID, BedID: req.BedID})
		if bErr != nil {
			return bErr
		}
		pat, pErr := q.GetPatientByID(ctx, sqlcgen.GetPatientByIDParams{FacilityID: facilityID, PatientID: req.PatientID})
		if pErr != nil {
			return pErr
		}
		enc, eErr := q.GetEncounterByID(ctx, sqlcgen.GetEncounterByIDParams{FacilityID: facilityID, EncounterID: req.EncounterID})
		if eErr != nil {
			return eErr
		}
		if enc.PatientID != pat.PatientID {
			return ErrInvalidBedInput
		}

		// 1. General Consent FR-012 gate
		isEmergency := enc.EncounterClass == "IGD" && enc.EsiLevel.Valid && (enc.EsiLevel.Int16 == 1 || enc.EsiLevel.Int16 == 2)
		consentID := enc.ConsentID
		if req.ConsentID != uuid.Nil {
			consentID = uuid.NullUUID{UUID: req.ConsentID, Valid: true}
		}
		if cErr := assertConsentTx(ctx, q, facilityID, pat.PatientID, consentID, isEmergency, now); cErr != nil {
			return cErr
		}

		// 2. Enforce availability, UV-C timer, HVAC pressure, TB-RO cohort, & KRIS gender/age lock
		isTBRO := pat.TbRoActive || pat.TbBtaPositif || enc.TbRoActive
		ageGroup := classifyAgeGroup(pat.BirthDate.Time, now)
		if vErr := s.validateAndLockRoomPlacementTx(ctx, q, facilityID, room, bed, pat, ageGroup, isTBRO, req.SurgeOverride, now, allRooms, allBeds); vErr != nil {
			return vErr
		}

		if _, uErr := q.UpdateBedAllocationState(ctx, sqlcgen.UpdateBedAllocationStateParams{
			FacilityID:          facilityID,
			BedID:               bed.BedID,
			Status:              "OCCUPIED",
			CurrentEncounterID:  uuid.NullUUID{UUID: enc.EncounterID, Valid: true},
			CurrentPatientID:    uuid.NullUUID{UUID: pat.PatientID, Valid: true},
			LastOccupantWasTbro: isTBRO,
		}); uErr != nil {
			return uErr
		}

		if _, euErr := q.UpdateEncounterBed(ctx, sqlcgen.UpdateEncounterBedParams{
			FacilityID:        facilityID,
			EncounterID:       enc.EncounterID,
			BedID:             uuid.NullUUID{UUID: bed.BedID, Valid: true},
			InDischargeLounge: false,
			Status:            "ACTIVE",
		}); euErr != nil {
			return euErr
		}

		obID, oErr := insertAplicaresSyncOutbox(ctx, q, facilityID, bed.BedID, room.RoomID, bed.WardCode, bed.BedCode, "OCCUPIED", room.IsKrisExempt, room.IsNegPressureIso)
		if oErr != nil {
			return oErr
		}

		out = AllocationResult{
			BedID:             bed.BedID,
			RoomID:            room.RoomID,
			EncounterID:       enc.EncounterID,
			PatientID:         pat.PatientID,
			WardCode:          bed.WardCode,
			BedCode:           bed.BedCode,
			Status:            "OCCUPIED",
			AplicaresOutboxID: obID,
		}
		return nil
	})
	return out, txErr
}

func (s *BedService) TransferBed(ctx context.Context, facilityID, actorID, encounterID, targetBedID uuid.UUID, surge *SurgeOverrideApproval) (AllocationResult, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || encounterID == uuid.Nil || targetBedID == uuid.Nil {
		return AllocationResult{}, ErrInvalidBedInput
	}
	now := s.nowFn().UTC()

	var allRooms []sqlcgen.CoreBedRoom
	var allBeds []sqlcgen.CoreLocationsBed
	var oldBedID, oldRoomID, newRoomID uuid.UUID

	if preErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		enc, eErr := q.GetEncounterByID(ctx, sqlcgen.GetEncounterByIDParams{FacilityID: facilityID, EncounterID: encounterID})
		if eErr != nil {
			return eErr
		}
		if !enc.BedID.Valid || enc.BedID.UUID == uuid.Nil {
			return fmt.Errorf("%w: encounter belum memiliki bed asal untuk ditransfer", ErrInvalidBedInput)
		}
		oldBedID = enc.BedID.UUID
		var lErr error
		allRooms, lErr = q.ListBedRoomsByFacility(ctx, facilityID)
		if lErr != nil {
			return lErr
		}
		allBeds, lErr = q.ListBedsByFacility(ctx, facilityID)
		if lErr != nil {
			return lErr
		}
		for _, b := range allBeds {
			if b.BedID == oldBedID {
				oldRoomID = b.RoomID
			}
			if b.BedID == targetBedID {
				newRoomID = b.RoomID
			}
		}
		return nil
	}); preErr != nil {
		return AllocationResult{}, preErr
	}
	if oldBedID == targetBedID || newRoomID == uuid.Nil || oldRoomID == uuid.Nil {
		return AllocationResult{}, ErrBedNotFound
	}

	var out AllocationResult
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		// Lock distinct rooms in canonical UUID order to prevent deadlocks.
		var oldRoom, newRoom sqlcgen.CoreBedRoom
		var err error
		if oldRoomID == newRoomID {
			oldRoom, err = q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: oldRoomID})
			if err != nil {
				return err
			}
			newRoom = oldRoom
		} else if oldRoomID.String() < newRoomID.String() {
			oldRoom, err = q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: oldRoomID})
			if err != nil {
				return err
			}
			newRoom, err = q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: newRoomID})
			if err != nil {
				return err
			}
		} else {
			newRoom, err = q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: newRoomID})
			if err != nil {
				return err
			}
			oldRoom, err = q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: oldRoomID})
			if err != nil {
				return err
			}
		}

		// Lock beds in sorted UUID order too.
		var oldBed, newBed sqlcgen.CoreLocationsBed
		if oldBedID.String() < targetBedID.String() {
			oldBed, err = q.GetBedByIDForUpdate(ctx, sqlcgen.GetBedByIDForUpdateParams{FacilityID: facilityID, BedID: oldBedID})
			if err != nil {
				return err
			}
			newBed, err = q.GetBedByIDForUpdate(ctx, sqlcgen.GetBedByIDForUpdateParams{FacilityID: facilityID, BedID: targetBedID})
			if err != nil {
				return err
			}
		} else {
			newBed, err = q.GetBedByIDForUpdate(ctx, sqlcgen.GetBedByIDForUpdateParams{FacilityID: facilityID, BedID: targetBedID})
			if err != nil {
				return err
			}
			oldBed, err = q.GetBedByIDForUpdate(ctx, sqlcgen.GetBedByIDForUpdateParams{FacilityID: facilityID, BedID: oldBedID})
			if err != nil {
				return err
			}
		}

		enc, eErr := q.GetEncounterByID(ctx, sqlcgen.GetEncounterByIDParams{FacilityID: facilityID, EncounterID: encounterID})
		if eErr != nil {
			return eErr
		}
		pat, pErr := q.GetPatientByID(ctx, sqlcgen.GetPatientByIDParams{FacilityID: facilityID, PatientID: enc.PatientID})
		if pErr != nil {
			return pErr
		}

		isTBRO := pat.TbRoActive || pat.TbBtaPositif || enc.TbRoActive
		ageGroup := classifyAgeGroup(pat.BirthDate.Time, now)
		if vErr := s.validateAndLockRoomPlacementTx(ctx, q, facilityID, newRoom, newBed, pat, ageGroup, isTBRO, surge, now, allRooms, allBeds); vErr != nil {
			return vErr
		}

		// Release old bed into CLEANING or DECONTAMINATING_UVC
		relStatus := "CLEANING"
		var decontamUntil pgtype.Timestamptz
		if oldRoom.IsNegPressureIso || oldBed.LastOccupantWasTbro {
			relStatus = "DECONTAMINATING_UVC"
			decontamUntil = pgtype.Timestamptz{Time: now.Add(defaultUVCDecontaminationDuration), Valid: true}
		}
		if _, rErr := q.UpdateBedAllocationState(ctx, sqlcgen.UpdateBedAllocationStateParams{
			FacilityID:           facilityID,
			BedID:                oldBed.BedID,
			Status:               relStatus,
			DecontaminationUntil: decontamUntil,
			LastOccupantWasTbro:  oldBed.LastOccupantWasTbro,
		}); rErr != nil {
			return rErr
		}
		if _, clErr := clearRoomLockIfEmptyTx(ctx, q, facilityID, oldRoom.RoomID); clErr != nil {
			return clErr
		}
		if _, oaErr := insertAplicaresSyncOutbox(ctx, q, facilityID, oldBed.BedID, oldRoom.RoomID, oldBed.WardCode, oldBed.BedCode, relStatus, oldRoom.IsKrisExempt, oldRoom.IsNegPressureIso); oaErr != nil {
			return oaErr
		}

		// Occupy new bed while preserving the exact encounter_id
		if _, nErr := q.UpdateBedAllocationState(ctx, sqlcgen.UpdateBedAllocationStateParams{
			FacilityID:          facilityID,
			BedID:               newBed.BedID,
			Status:              "OCCUPIED",
			CurrentEncounterID:  uuid.NullUUID{UUID: enc.EncounterID, Valid: true},
			CurrentPatientID:    uuid.NullUUID{UUID: pat.PatientID, Valid: true},
			LastOccupantWasTbro: isTBRO,
		}); nErr != nil {
			return nErr
		}
		if _, euErr := q.UpdateEncounterBed(ctx, sqlcgen.UpdateEncounterBedParams{
			FacilityID:        facilityID,
			EncounterID:       enc.EncounterID,
			BedID:             uuid.NullUUID{UUID: newBed.BedID, Valid: true},
			InDischargeLounge: false,
			Status:            "ACTIVE",
		}); euErr != nil {
			return euErr
		}

		obID, oErr := insertAplicaresSyncOutbox(ctx, q, facilityID, newBed.BedID, newRoom.RoomID, newBed.WardCode, newBed.BedCode, "OCCUPIED", newRoom.IsKrisExempt, newRoom.IsNegPressureIso)
		if oErr != nil {
			return oErr
		}
		out = AllocationResult{
			BedID:             newBed.BedID,
			RoomID:            newRoom.RoomID,
			EncounterID:       enc.EncounterID,
			PatientID:         pat.PatientID,
			WardCode:          newBed.WardCode,
			BedCode:           newBed.BedCode,
			Status:            "OCCUPIED",
			AplicaresOutboxID: obID,
		}
		return nil
	})
	return out, txErr
}

func (s *BedService) MoveToDischargeLounge(ctx context.Context, facilityID, actorID, bedID uuid.UUID) (ReleaseBedResult, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || bedID == uuid.Nil {
		return ReleaseBedResult{}, ErrInvalidBedInput
	}
	now := s.nowFn().UTC()

	var roomID uuid.UUID
	if preErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		beds, lErr := sqlcgen.New(tx).ListBedsByFacility(ctx, facilityID)
		if lErr != nil {
			return lErr
		}
		for _, b := range beds {
			if b.BedID == bedID {
				roomID = b.RoomID
				break
			}
		}
		return nil
	}); preErr != nil {
		return ReleaseBedResult{}, preErr
	}
	if roomID == uuid.Nil {
		return ReleaseBedResult{}, ErrBedNotFound
	}

	var out ReleaseBedResult
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		room, rErr := q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: roomID})
		if rErr != nil {
			return rErr
		}
		bed, bErr := q.GetBedByIDForUpdate(ctx, sqlcgen.GetBedByIDForUpdateParams{FacilityID: facilityID, BedID: bedID})
		if bErr != nil {
			return bErr
		}
		if bed.Status != "OCCUPIED" || !bed.CurrentEncounterID.Valid {
			return fmt.Errorf("%w: tempat tidur tidak sedang terisi pasien", ErrBedNotAvailable)
		}

		encID := bed.CurrentEncounterID.UUID
		if _, euErr := q.UpdateEncounterBed(ctx, sqlcgen.UpdateEncounterBedParams{
			FacilityID:        facilityID,
			EncounterID:       encID,
			BedID:             uuid.NullUUID{Valid: false},
			InDischargeLounge: true,
			Status:            "DISCHARGE_LOUNGE",
		}); euErr != nil {
			return euErr
		}

		nextStatus := "CLEANING"
		var decontamUntil pgtype.Timestamptz
		var decontamPtr *time.Time
		if room.IsNegPressureIso || bed.LastOccupantWasTbro {
			nextStatus = "DECONTAMINATING_UVC"
			t := now.Add(defaultUVCDecontaminationDuration)
			decontamUntil = pgtype.Timestamptz{Time: t, Valid: true}
			decontamPtr = &t
		}
		if _, ubErr := q.UpdateBedAllocationState(ctx, sqlcgen.UpdateBedAllocationStateParams{
			FacilityID:           facilityID,
			BedID:                bed.BedID,
			Status:               nextStatus,
			DecontaminationUntil: decontamUntil,
			LastOccupantWasTbro:  bed.LastOccupantWasTbro,
		}); ubErr != nil {
			return ubErr
		}
		if _, clErr := clearRoomLockIfEmptyTx(ctx, q, facilityID, room.RoomID); clErr != nil {
			return clErr
		}

		obID, oErr := insertAplicaresSyncOutbox(ctx, q, facilityID, bed.BedID, room.RoomID, bed.WardCode, bed.BedCode, nextStatus, room.IsKrisExempt, room.IsNegPressureIso)
		if oErr != nil {
			return oErr
		}
		out = ReleaseBedResult{
			BedID:                bed.BedID,
			Status:               nextStatus,
			DecontaminationUntil: decontamPtr,
			AplicaresOutboxID:    obID,
		}
		return nil
	})
	return out, txErr
}

func (s *BedService) CompleteCleaningOrDecontamination(ctx context.Context, facilityID, actorID, bedID uuid.UUID) (ReleaseBedResult, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || bedID == uuid.Nil {
		return ReleaseBedResult{}, ErrInvalidBedInput
	}
	now := s.nowFn().UTC()

	var roomID uuid.UUID
	if preErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		beds, lErr := sqlcgen.New(tx).ListBedsByFacility(ctx, facilityID)
		if lErr != nil {
			return lErr
		}
		for _, b := range beds {
			if b.BedID == bedID {
				roomID = b.RoomID
				break
			}
		}
		return nil
	}); preErr != nil {
		return ReleaseBedResult{}, preErr
	}
	if roomID == uuid.Nil {
		return ReleaseBedResult{}, ErrBedNotFound
	}

	var out ReleaseBedResult
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		room, rErr := q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: roomID})
		if rErr != nil {
			return rErr
		}
		bed, bErr := q.GetBedByIDForUpdate(ctx, sqlcgen.GetBedByIDForUpdateParams{FacilityID: facilityID, BedID: bedID})
		if bErr != nil {
			return bErr
		}
		if bed.Status == "DECONTAMINATING_UVC" && bed.DecontaminationUntil.Valid && now.Before(bed.DecontaminationUntil.Time.UTC()) {
			return fmt.Errorf("%w: selesai pada %s", ErrDecontaminationActive, bed.DecontaminationUntil.Time.UTC().Format(time.RFC3339))
		}
		if bed.Status != "CLEANING" && bed.Status != "DECONTAMINATING_UVC" && bed.Status != "OUT_OF_SERVICE_HVAC" {
			return fmt.Errorf("%w: hanya bed CLEANING/UVC/OUT_OF_SERVICE_HVAC yang dapat disiapkan", ErrBedNotAvailable)
		}
		if room.IsNegPressureIso && room.NegPressurePa.Valid && room.NegPressurePa.Float64 > -2.5 {
			return fmt.Errorf("%w: tekanan negatif ruang isolasi belum memenuhi <= -2.5 Pa", ErrBedNotAvailable)
		}

		if _, uErr := q.UpdateBedAllocationState(ctx, sqlcgen.UpdateBedAllocationStateParams{
			FacilityID:          facilityID,
			BedID:               bed.BedID,
			Status:              "AVAILABLE",
			LastOccupantWasTbro: false,
		}); uErr != nil {
			return uErr
		}
		obID, oErr := insertAplicaresSyncOutbox(ctx, q, facilityID, bed.BedID, room.RoomID, bed.WardCode, bed.BedCode, "AVAILABLE", room.IsKrisExempt, room.IsNegPressureIso)
		if oErr != nil {
			return oErr
		}
		out = ReleaseBedResult{
			BedID:             bed.BedID,
			Status:            "AVAILABLE",
			AplicaresOutboxID: obID,
		}
		return nil
	})
	return out, txErr
}

func (s *BedService) ReportHVACPressureTelemetry(ctx context.Context, facilityID, actorID, roomID uuid.UUID, pressurePa float64, breachDurationSec int) (HVACFailureResult, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || roomID == uuid.Nil {
		return HVACFailureResult{}, ErrInvalidBedInput
	}

	var out HVACFailureResult
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		room, rErr := q.GetBedRoomForUpdate(ctx, sqlcgen.GetBedRoomForUpdateParams{FacilityID: facilityID, RoomID: roomID})
		if rErr != nil {
			if errors.Is(rErr, pgx.ErrNoRows) {
				return ErrBedNotFound
			}
			return rErr
		}
		if _, uErr := q.UpdateBedRoomKRISO2AndPressure(ctx, sqlcgen.UpdateBedRoomKRISO2AndPressureParams{
			FacilityID:    facilityID,
			RoomID:        room.RoomID,
			KrisO2Outlet:  room.KrisO2Outlet,
			NegPressurePa: pgtype.Float8{Float64: pressurePa, Valid: true},
		}); uErr != nil {
			return uErr
		}

		out = HVACFailureResult{RoomID: room.RoomID, PressurePa: pressurePa}
		if !room.IsNegPressureIso || pressurePa <= -2.5 || breachDurationSec <= 60 {
			return nil
		}

		beds, lErr := q.ListBedsInRoomForUpdate(ctx, sqlcgen.ListBedsInRoomForUpdateParams{FacilityID: facilityID, RoomID: room.RoomID})
		if lErr != nil {
			return lErr
		}
		for _, b := range beds {
			if b.CurrentPatientID.Valid {
				out.RelocationRequired = append(out.RelocationRequired, b.BedID)
			}
			if _, ubErr := q.UpdateBedAllocationState(ctx, sqlcgen.UpdateBedAllocationStateParams{
				FacilityID:           facilityID,
				BedID:                b.BedID,
				Status:               "OUT_OF_SERVICE_HVAC",
				DecontaminationUntil: b.DecontaminationUntil,
				CurrentEncounterID:   b.CurrentEncounterID,
				CurrentPatientID:     b.CurrentPatientID,
				LastOccupantWasTbro:  b.LastOccupantWasTbro,
			}); ubErr != nil {
				return ubErr
			}
			out.OutOfServiceBeds = append(out.OutOfServiceBeds, b.BedID)
			obID, oErr := insertAplicaresSyncOutbox(ctx, q, facilityID, b.BedID, room.RoomID, b.WardCode, b.BedCode, "OUT_OF_SERVICE_HVAC", room.IsKrisExempt, room.IsNegPressureIso)
			if oErr != nil {
				return oErr
			}
			out.AplicaresOutboxIDs = append(out.AplicaresOutboxIDs, obID)
		}

		payload, mErr := json.Marshal(map[string]any{
			"room_id":             room.RoomID.String(),
			"ward_code":           room.WardCode,
			"room_code":           room.RoomCode,
			"pressure_pa":         pressurePa,
			"breach_duration_sec": breachDurationSec,
			"relocation_beds":     out.RelocationRequired,
		})
		if mErr != nil {
			return mErr
		}
		ob, tErr := q.InsertOutboxEvent(ctx, sqlcgen.InsertOutboxEventParams{
			FacilityID:    facilityID,
			AggregateType: "hvac_isolation_room",
			AggregateID:   room.RoomID,
			EventType:     "ops.ipsrs.hvac_failure.v1",
			PayloadJsonb:  payload,
		})
		if tErr != nil {
			return tErr
		}
		out.IPSRSTicketOutbox = &ob.EventID
		return nil
	})
	return out, txErr
}

func (s *BedService) validateAndLockRoomPlacementTx(
	ctx context.Context,
	q *sqlcgen.Queries,
	facilityID uuid.UUID,
	room sqlcgen.CoreBedRoom,
	bed sqlcgen.CoreLocationsBed,
	pat sqlcgen.GetPatientByIDRow,
	ageGroup string,
	isTBRO bool,
	surge *SurgeOverrideApproval,
	now time.Time,
	allRooms []sqlcgen.CoreBedRoom,
	allBeds []sqlcgen.CoreLocationsBed,
) error {
	if bed.Status == "DECONTAMINATING_UVC" {
		if bed.DecontaminationUntil.Valid && now.Before(bed.DecontaminationUntil.Time.UTC()) {
			return ErrDecontaminationActive
		}
		return ErrDecontaminationActive
	}
	if bed.Status != "AVAILABLE" {
		return ErrBedNotAvailable
	}
	if room.IsNegPressureIso && room.NegPressurePa.Valid && room.NegPressurePa.Float64 > -2.5 {
		return fmt.Errorf("%w: tekanan negatif ruang isolasi tidak memenuhi ambang <= -2.5 Pa", ErrBedNotAvailable)
	}

	occupants, lErr := q.ListOccupiedPatientsInRoom(ctx, sqlcgen.ListOccupiedPatientsInRoomParams{
		FacilityID: facilityID,
		RoomID:     room.RoomID,
	})
	if lErr != nil {
		return lErr
	}

	// Hard Constraint #1: TB-RO isolation/cohort isolation
	if isTBRO {
		if !room.IsNegPressureIso && room.CohortPolicy != "TB_RO_COHORT" {
			return &CohortViolationError{
				Code:         "TBRO_REQUIRES_ISOLATION_OR_COHORT",
				Detail:       "Pasien tb_ro_active/tb_bta_positif wajib ditempatkan pada Isolasi Tekanan Negatif atau kamar kohort TB-RO sejenis.",
				Alternatives: findSafeAlternatives(allRooms, allBeds, bed.BedID, true, pat.Sex),
			}
		}
		for _, occ := range occupants {
			if !occ.TbRoActive && !occ.TbBtaPositif {
				return &CohortViolationError{
					Code:         "TBRO_CANNOT_MIX_WITH_NONTBRO",
					Detail:       "Kamar tujuan sedang dihuni pasien non-TB-RO; pencampuran lintas kohort ditolak keras.",
					Alternatives: findSafeAlternatives(allRooms, allBeds, bed.BedID, true, pat.Sex),
				}
			}
		}
	} else {
		if room.CohortPolicy == "TB_RO_COHORT" || bed.LastOccupantWasTbro {
			return &CohortViolationError{
				Code:         "NONTB_CANNOT_ENTER_TBRO_COHORT",
				Detail:       "Pasien non-TB dilarang menempati kamar kohort TB-RO.",
				Alternatives: findSafeAlternatives(allRooms, allBeds, bed.BedID, false, pat.Sex),
			}
		}
		for _, occ := range occupants {
			if occ.TbRoActive || occ.TbBtaPositif {
				return &CohortViolationError{
					Code:         "NONTB_CANNOT_MIX_WITH_TBRO",
					Detail:       "Kamar sedang dihuni pasien TB-RO aktif; pasien non-TB ditolak demi PPI.",
					Alternatives: findSafeAlternatives(allRooms, allBeds, bed.BedID, false, pat.Sex),
				}
			}
		}
	}

	// Hard Constraint #2: Multi-bed KRIS Gender (L/P) & Age-Group lock
	genderConflict := len(occupants) > 0 && room.ActiveSexLock.Valid && room.ActiveSexLock.String != pat.Sex
	ageConflict := len(occupants) > 0 && room.ActiveAgeGroupLock.Valid && room.ActiveAgeGroupLock.String != ageGroup
	if genderConflict || ageConflict {
		if surge == nil {
			return &CohortViolationError{
				Code:         "KRIS_GENDER_OR_AGE_LOCK_VIOLATION",
				Detail:       fmt.Sprintf("Kamar multi-bed terkunci untuk gender=%s / usia=%s; pasien %s / %s ditolak.", room.ActiveSexLock.String, room.ActiveAgeGroupLock.String, pat.Sex, ageGroup),
				Alternatives: findSafeAlternatives(allRooms, allBeds, bed.BedID, isTBRO, pat.Sex),
			}
		}
		// Surge override requires identical diagnosis cohort & dual PPI + Kabid Yanmed approval.
		if strings.TrimSpace(surge.DiagnosisCohort) == "" ||
			surge.RequestedBy == uuid.Nil || surge.PPIApproverID == uuid.Nil || surge.KabidYanmedApproverID == uuid.Nil ||
			surge.PPIApproverID == surge.KabidYanmedApproverID || surge.PPIApproverID == surge.RequestedBy || surge.KabidYanmedApproverID == surge.RequestedBy ||
			utf8.RuneCountInString(strings.TrimSpace(surge.Reason)) < 10 {
			return ErrInvalidSurgeOverride
		}
		// Never permit surge override between TB-RO and non-TB (already enforced above!).
		if _, oErr := q.InsertBedSurgeOverride(ctx, sqlcgen.InsertBedSurgeOverrideParams{
			FacilityID:           facilityID,
			RoomID:               room.RoomID,
			BedID:                bed.BedID,
			PatientID:            pat.PatientID,
			DiagnosisCohort:      strings.ToUpper(strings.TrimSpace(surge.DiagnosisCohort)),
			RequestedBy:          surge.RequestedBy,
			PpiApproverID:        surge.PPIApproverID,
			KabidYanmedApproverID: surge.KabidYanmedApproverID,
			Reason:               strings.TrimSpace(surge.Reason),
		}); oErr != nil {
			return oErr
		}
	}

	// Establish room sex/age lock on first occupant placement
	if len(occupants) == 0 && (pat.Sex == "L" || pat.Sex == "P") {
		if _, lErr := q.UpdateBedRoomLocks(ctx, sqlcgen.UpdateBedRoomLocksParams{
			FacilityID:         facilityID,
			RoomID:             room.RoomID,
			ActiveSexLock:      pgtype.Text{String: pat.Sex, Valid: true},
			ActiveAgeGroupLock: pgtype.Text{String: ageGroup, Valid: true},
		}); lErr != nil {
			return lErr
		}
	}
	return nil
}

func clearRoomLockIfEmptyTx(ctx context.Context, q *sqlcgen.Queries, facilityID, roomID uuid.UUID) (bool, error) {
	occupants, err := q.ListOccupiedPatientsInRoom(ctx, sqlcgen.ListOccupiedPatientsInRoomParams{
		FacilityID: facilityID,
		RoomID:     roomID,
	})
	if err != nil {
		return false, err
	}
	if len(occupants) > 0 {
		return false, nil
	}
	_, uErr := q.UpdateBedRoomLocks(ctx, sqlcgen.UpdateBedRoomLocksParams{
		FacilityID: facilityID,
		RoomID:     roomID,
	})
	return true, uErr
}

func findSafeAlternatives(rooms []sqlcgen.CoreBedRoom, beds []sqlcgen.CoreLocationsBed, excludeBed uuid.UUID, isTBRO bool, sex string) []SafeAlternativeBed {
	roomByID := make(map[uuid.UUID]sqlcgen.CoreBedRoom, len(rooms))
	for _, r := range rooms {
		roomByID[r.RoomID] = r
	}
	var out []SafeAlternativeBed
	for _, b := range beds {
		if b.BedID == excludeBed || b.Status != "AVAILABLE" {
			continue
		}
		rm, ok := roomByID[b.RoomID]
		if !ok {
			continue
		}
		if rm.IsNegPressureIso && rm.NegPressurePa.Valid && rm.NegPressurePa.Float64 > -2.5 {
			continue
		}
		if isTBRO {
			if !rm.IsNegPressureIso && rm.CohortPolicy != "TB_RO_COHORT" {
				continue
			}
		} else {
			if rm.CohortPolicy == "TB_RO_COHORT" || b.LastOccupantWasTbro {
				continue
			}
		}
		if rm.ActiveSexLock.Valid && sex != "" && rm.ActiveSexLock.String != sex {
			continue
		}
		out = append(out, SafeAlternativeBed{
			BedID:            b.BedID,
			WardCode:         b.WardCode,
			BedCode:          b.BedCode,
			RoomCode:         rm.RoomCode,
			CohortPolicy:     rm.CohortPolicy,
			IsNegPressureIso: rm.IsNegPressureIso,
		})
	}
	if out == nil {
		return []SafeAlternativeBed{}
	}
	return out
}

func classifyAgeGroup(birthDate, now time.Time) string {
	if birthDate.IsZero() {
		return "DEWASA"
	}
	days := now.UTC().Sub(birthDate.UTC()).Hours() / 24.0
	if days <= 28.0 {
		return "NEONATUS"
	}
	years := now.UTC().Year() - birthDate.UTC().Year()
	if now.UTC().YearDay() < birthDate.UTC().YearDay() {
		years--
	}
	if years < 18 {
		return "ANAK"
	}
	return "DEWASA"
}
