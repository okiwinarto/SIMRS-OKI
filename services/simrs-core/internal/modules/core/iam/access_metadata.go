package iam

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

var (
	// ErrPatientAccessPolicyNotFound indicates no authoritative unit/DS4P classification exists for the patient.
	ErrPatientAccessPolicyNotFound = errors.New("kebijakan unit dan sensitivitas DS4P pasien tidak ditemukan")
	// ErrPatientAccessPolicyUnavailable indicates fail-closed storage is missing for server-side DS4P/unit lookup.
	ErrPatientAccessPolicyUnavailable = errors.New("penyimpanan kebijakan akses pasien belum terkonfigurasi")
)

// PatientAccessMetadata represents authoritative server-side unit ownership, care-team membership, and FHIR DS4P sensitivity.
type PatientAccessMetadata struct {
	FacilityID      uuid.UUID
	PatientID       uuid.UUID
	PrimaryUnitID   uuid.UUID
	CareTeamUnitIDs []uuid.UUID
	Sensitivity     string
}

// PatientAccessMetadataStore resolves authoritative patient unit and DS4P metadata without trusting request parameters.
type PatientAccessMetadataStore interface {
	GetPatientAccessMetadata(ctx context.Context, facilityID, patientID uuid.UUID) (PatientAccessMetadata, error)
}

// PGPatientAccessMetadataStore reads clinical.patient_access_policies via RLS-scoped WithTenantTx.
type PGPatientAccessMetadataStore struct {
	pool *pgxpool.Pool
}

// NewPGPatientAccessMetadataStore creates a PostgreSQL-backed store for authoritative patient access policies.
func NewPGPatientAccessMetadataStore(pool *pgxpool.Pool) *PGPatientAccessMetadataStore {
	return &PGPatientAccessMetadataStore{pool: pool}
}

// GetPatientAccessMetadata fetches authoritative primary unit, care-team units, and DS4P sensitivity for facility+patient.
func (s *PGPatientAccessMetadataStore) GetPatientAccessMetadata(ctx context.Context, facilityID, patientID uuid.UUID) (PatientAccessMetadata, error) {
	if s == nil || s.pool == nil {
		return PatientAccessMetadata{}, ErrPatientAccessPolicyUnavailable
	}
	if facilityID == uuid.Nil || patientID == uuid.Nil {
		return PatientAccessMetadata{}, ErrPatientAccessPolicyNotFound
	}

	var row sqlcgen.ClinicalPatientAccessPolicy
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{
		FacilityID: facilityID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		var qErr error
		row, qErr = sqlcgen.New(tx).GetPatientAccessPolicy(ctx, sqlcgen.GetPatientAccessPolicyParams{
			FacilityID: facilityID,
			PatientID:  patientID,
		})
		return qErr
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PatientAccessMetadata{}, ErrPatientAccessPolicyNotFound
		}
		return PatientAccessMetadata{}, err
	}

	careUnits := make([]uuid.UUID, 0, len(row.CareTeamUnitIds)+1)
	if row.PrimaryUnitID != uuid.Nil {
		careUnits = append(careUnits, row.PrimaryUnitID)
	}
	for _, u := range row.CareTeamUnitIds {
		if u != uuid.Nil && !slices.Contains(careUnits, u) {
			careUnits = append(careUnits, u)
		}
	}

	sens := strings.ToUpper(strings.TrimSpace(row.Ds4pSensitivity))
	return PatientAccessMetadata{
		FacilityID:      row.FacilityID,
		PatientID:       row.PatientID,
		PrimaryUnitID:   row.PrimaryUnitID,
		CareTeamUnitIDs: careUnits,
		Sensitivity:     sens,
	}, nil
}

// CoSignVerificationStore verifies whether a PPDS trainee order has a valid, unexpired DPJP co-sign approval.
type CoSignVerificationStore interface {
	VerifyDPJPCoSignApproval(ctx context.Context, facilityID, patientID, ppdsActorID, approvalID uuid.UUID, now time.Time) (bool, error)
}

// PGCoSignVerificationStore checks clinical.dpjp_cosign_approvals via RLS-scoped WithTenantTx.
type PGCoSignVerificationStore struct {
	pool *pgxpool.Pool
}

// NewPGCoSignVerificationStore creates a PostgreSQL-backed verifier for PPDS DPJP co-sign approvals.
func NewPGCoSignVerificationStore(pool *pgxpool.Pool) *PGCoSignVerificationStore {
	return &PGCoSignVerificationStore{pool: pool}
}

// VerifyDPJPCoSignApproval returns true iff approval_id belongs to facility+patient+ppds_actor_id and expires after now.
func (s *PGCoSignVerificationStore) VerifyDPJPCoSignApproval(ctx context.Context, facilityID, patientID, ppdsActorID, approvalID uuid.UUID, now time.Time) (bool, error) {
	if s == nil || s.pool == nil {
		return false, errors.New("penyimpanan persetujuan co-sign DPJP belum terkonfigurasi")
	}
	if facilityID == uuid.Nil || patientID == uuid.Nil || ppdsActorID == uuid.Nil || approvalID == uuid.Nil {
		return false, nil
	}

	var approved bool
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{
		FacilityID: facilityID,
		ActorID:    ppdsActorID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		var qErr error
		approved, qErr = sqlcgen.New(tx).HasValidDPJPCoSignApproval(ctx, sqlcgen.HasValidDPJPCoSignApprovalParams{
			ApprovalID:  approvalID,
			FacilityID:  facilityID,
			PatientID:   patientID,
			PpdsActorID: ppdsActorID,
			ExpiresAt:   pgtype.Timestamptz{Time: now.UTC(), Valid: true},
		})
		return qErr
	})
	return approved, err
}
