package iam

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

// ClinicalActionKind enumerates clinical actions guarded by CredentialGate.
type ClinicalActionKind string

const (
	ActionClinicalRead      ClinicalActionKind = "CLINICAL_READ"
	ActionCPOEOrder         ClinicalActionKind = "CPOE_ORDER"
	ActionPrescribeNarcotic ClinicalActionKind = "PRESCRIBE_NARCOTIC"
	ActionSignTTE           ClinicalActionKind = "SIGN_TTE"
	ActionSurgeryExecute    ClinicalActionKind = "SURGERY_EXECUTE"
	ActionRadiationOperate  ClinicalActionKind = "RADIATION_OPERATE"
)

// ErrCredentialBlocked is returned whenever STR/SIP/RKK/PPR fails Red Line #9 or #14 checks.
var ErrCredentialBlocked = errors.New("kredensial praktisi tidak aktif atau kedaluwarsa")

// CredentialBlockedError adds a machine-readable violation code wrapped over ErrCredentialBlocked.
type CredentialBlockedError struct {
	Code   string
	Detail string
}

func (e *CredentialBlockedError) Error() string {
	return fmt.Sprintf("%s (%s)", e.Detail, e.Code)
}

func (e *CredentialBlockedError) Unwrap() error {
	return ErrCredentialBlocked
}

// PractitionerCredential models core.practitioner_credentials in Go domain code.
type PractitionerCredential struct {
	FacilityID       uuid.UUID
	PractitionerID   uuid.UUID
	STRNumber        string
	STRValidUntil    *time.Time
	SIPNumber        string
	SIPValidUntil    time.Time
	RKKValidUntil    *time.Time
	GracePeriodUntil *time.Time
	GraceApprovedBy  *uuid.UUID
	IsRadiatorPPR    bool
	IsActive         bool
}

// CredentialStore loads real-time credential state for a practitioner within a facility.
type CredentialStore interface {
	GetCredential(ctx context.Context, facilityID, practitionerID uuid.UUID) (PractitionerCredential, error)
}

// CredentialGate enforces Red Line #9 (STR/SIP/RKK active) & Red Line #14 (PPR BALIS) on every clinical execution.
type CredentialGate struct {
	store           CredentialStore
	violationLogger SecurityViolationLogger
}

func NewCredentialGate(store CredentialStore, violationLogger SecurityViolationLogger) *CredentialGate {
	return &CredentialGate{
		store:           store,
		violationLogger: violationLogger,
	}
}

// Check verifies real-time credential validity for the given clinical action.
func (g *CredentialGate) Check(ctx context.Context, facilityID, practitionerID uuid.UUID, action ClinicalActionKind, now time.Time) error {
	if action == ActionClinicalRead {
		return nil
	}
	if g == nil || g.store == nil {
		return &CredentialBlockedError{
			Code:   "CREDENTIAL_STORE_UNAVAILABLE",
			Detail: "Gerbang kredensial praktisi belum terkonfigurasi (fail-closed)",
		}
	}
	if facilityID == uuid.Nil || practitionerID == uuid.Nil {
		return g.blockAndLog(ctx, facilityID, practitionerID, action, "CREDENTIAL_NOT_FOUND", "ID fasilitas atau praktisi tidak valid")
	}

	cred, err := g.store.GetCredential(ctx, facilityID, practitionerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return g.blockAndLog(ctx, facilityID, practitionerID, action, "CREDENTIAL_NOT_FOUND", "Data kredensial STR/SIP/RKK praktisi belum terdaftar di HRIS")
		}
		return &CredentialBlockedError{
			Code:   "CREDENTIAL_LOOKUP_FAILED",
			Detail: "Gagal memverifikasi kredensial praktisi di basis data",
		}
	}

	if !cred.IsActive {
		return g.blockAndLog(ctx, facilityID, practitionerID, action, "CREDENTIAL_EXPIRED_OR_INACTIVE", "Status kredensial praktisi dinonaktifkan oleh HRIS / Komite Profesi")
	}

	today := dateOnlyUTC(now)

	if cred.STRValidUntil != nil && today.After(dateOnlyUTC(*cred.STRValidUntil)) {
		return g.blockAndLog(ctx, facilityID, practitionerID, action, "CREDENTIAL_EXPIRED_OR_INACTIVE", "Masa berlaku STR telah habis; eksekusi klinis/TTE diblokir")
	}

	if cred.RKKValidUntil != nil && today.After(dateOnlyUTC(*cred.RKKValidUntil)) {
		return g.blockAndLog(ctx, facilityID, practitionerID, action, "CREDENTIAL_EXPIRED_OR_INACTIVE", "Masa berlaku RKK/SPK telah habis; harap perbarui kredensialing Komite Profesi")
	}

	sipValid := !cred.SIPValidUntil.IsZero() && !today.After(dateOnlyUTC(cred.SIPValidUntil))
	graceValid := cred.GracePeriodUntil != nil &&
		cred.GraceApprovedBy != nil &&
		*cred.GraceApprovedBy != uuid.Nil &&
		!today.After(dateOnlyUTC(*cred.GracePeriodUntil))

	if !sipValid && !graceValid {
		return g.blockAndLog(ctx, facilityID, practitionerID, action, "CREDENTIAL_EXPIRED_OR_INACTIVE", "Masa berlaku SIP telah habis tanpa grace period resmi Direktur; silakan perbarui SIP/RKK")
	}

	if action == ActionRadiationOperate && !cred.IsRadiatorPPR {
		return g.blockAndLog(ctx, facilityID, practitionerID, action, "PPR_LICENSE_REQUIRED", "Pelanggaran Red Line #14: Pengoperasian alat radiasi wajib izin aktif BALIS BAPETEN / SIB PPR")
	}

	return nil
}

func (g *CredentialGate) blockAndLog(ctx context.Context, facilityID, practitionerID uuid.UUID, action ClinicalActionKind, code, detail string) error {
	if g.violationLogger != nil && facilityID != uuid.Nil {
		var actorPtr *uuid.UUID
		if practitionerID != uuid.Nil {
			pCopy := practitionerID
			actorPtr = &pCopy
		}
		_ = g.violationLogger.LogViolation(ctx, SecurityViolationRecord{
			FacilityID:      facilityID,
			ActorID:         actorPtr,
			ViolationCode:   code,
			ResourcePath:    "/clinical/credential-gate/" + string(action),
			HttpMethod:      "EXECUTE",
			DetailSanitized: detail,
		})
	}
	return &CredentialBlockedError{
		Code:   code,
		Detail: detail,
	}
}

func dateOnlyUTC(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// PGCredentialStore reads core.practitioner_credentials using RLS-scoped WithTenantTx.
type PGCredentialStore struct {
	pool *pgxpool.Pool
}

func NewPGCredentialStore(pool *pgxpool.Pool) *PGCredentialStore {
	return &PGCredentialStore{pool: pool}
}

func (s *PGCredentialStore) GetCredential(ctx context.Context, facilityID, practitionerID uuid.UUID) (PractitionerCredential, error) {
	if s == nil || s.pool == nil {
		return PractitionerCredential{}, errors.New("credential pool nil")
	}
	var row sqlcgen.CorePractitionerCredential
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{
		FacilityID: facilityID,
		ActorID:    practitionerID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		var qErr error
		row, qErr = sqlcgen.New(tx).GetPractitionerCredential(ctx, sqlcgen.GetPractitionerCredentialParams{
			FacilityID:     facilityID,
			PractitionerID: practitionerID,
		})
		return qErr
	})
	if err != nil {
		return PractitionerCredential{}, err
	}

	out := PractitionerCredential{
		FacilityID:     row.FacilityID,
		PractitionerID: row.PractitionerID,
		STRNumber:      row.StrNumber,
		SIPNumber:      row.SipNumber,
		SIPValidUntil:  row.SipValidUntil.Time,
		IsRadiatorPPR:  row.IsRadiatorPpr,
		IsActive:       row.IsActive,
	}
	if row.StrValidUntil.Valid {
		t := row.StrValidUntil.Time
		out.STRValidUntil = &t
	}
	if row.RkkValidUntil.Valid {
		t := row.RkkValidUntil.Time
		out.RKKValidUntil = &t
	}
	if row.GracePeriodUntil.Valid {
		t := row.GracePeriodUntil.Time
		out.GracePeriodUntil = &t
	}
	if row.GraceApprovedBy.Valid {
		id := row.GraceApprovedBy.UUID
		out.GraceApprovedBy = &id
	}
	return out, nil
}

// PGViolationLogger persists immutable security violations into audit.security_violations.
type PGViolationLogger struct {
	pool *pgxpool.Pool
}

func NewPGViolationLogger(pool *pgxpool.Pool) *PGViolationLogger {
	return &PGViolationLogger{pool: pool}
}

func (l *PGViolationLogger) LogViolation(ctx context.Context, rec SecurityViolationRecord) error {
	if l == nil || l.pool == nil || rec.FacilityID == uuid.Nil {
		return nil
	}
	var actorNull uuid.NullUUID
	var actorCtxID uuid.UUID
	if rec.ActorID != nil && *rec.ActorID != uuid.Nil {
		actorNull = uuid.NullUUID{UUID: *rec.ActorID, Valid: true}
		actorCtxID = *rec.ActorID
	}
	var corrText pgtype.Text
	if rec.CorrelationID != "" {
		corrText = pgtype.Text{String: rec.CorrelationID, Valid: true}
	}

	return db.WithTenantTx(ctx, l.pool, db.TenantContext{
		FacilityID: rec.FacilityID,
		ActorID:    actorCtxID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := sqlcgen.New(tx).InsertSecurityViolation(ctx, sqlcgen.InsertSecurityViolationParams{
			FacilityID:      rec.FacilityID,
			ActorID:         actorNull,
			ViolationCode:   rec.ViolationCode,
			ResourcePath:    rec.ResourcePath,
			HttpMethod:      rec.HttpMethod,
			DetailSanitized: rec.DetailSanitized,
			CorrelationID:   corrText,
		})
		return err
	})
}
