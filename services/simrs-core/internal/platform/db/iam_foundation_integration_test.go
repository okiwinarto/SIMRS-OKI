package db_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

func TestIAMMigrationSQLInvariants(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../../migrations/000002_iam_btg_credentials.up.sql")
	require.NoError(t, err)

	sqlText := string(raw)
	requiredFragments := []string{
		"core.practitioner_credentials",
		"audit.btg_events",
		"audit.btg_revocations",
		"audit.btg_dpo_reviews",
		"audit.security_violations",
		"char_length(trim(reason_detail)) >= 20",
		"granted_minutes BETWEEN 30 AND 60",
		"ERRCODE = '42501'",
		"trg_immutable_btg_events",
		"trg_immutable_btg_revocations",
		"trg_immutable_btg_dpo_reviews",
		"trg_immutable_security_violations",
		"ENABLE ROW LEVEL SECURITY",
		"FORCE ROW LEVEL SECURITY",
		"GRANT SELECT, INSERT ON audit.btg_events TO simrs_app;",
		"GRANT SELECT, INSERT ON audit.security_violations TO simrs_app;",
	}
	for _, fragment := range requiredFragments {
		require.Containsf(t, sqlText, fragment, "000002 migration must enforce %q", fragment)
	}
}

func TestIAMMigrationLiveRLSBtgImmutabilityAndConstraints(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 / Docker Desktop aktif")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, appDSN)
	require.NoError(t, err)
	defer pool.Close()

	q := sqlcgen.New(pool)
	s1 := uuid.Must(uuid.NewV7()).String()[28:36]
	s2 := uuid.Must(uuid.NewV7()).String()[28:36]

	f1, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3211" + s1,
		CodeBpjsPpk:  "0111" + s1,
		Name:         "Faskes Uji IAM 1",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	f2, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3212" + s2,
		CodeBpjsPpk:  "0112" + s2,
		Name:         "Faskes Uji IAM 2",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	practitionerID := uuid.Must(uuid.NewV7())
	patientID := uuid.Must(uuid.NewV7())
	alertID := uuid.Must(uuid.NewV7())
	now := time.Now().UTC()

	// 1. Upsert credential in F1 via WithTenantTx, verify unseen from F2
	err = db.WithTenantTx(ctx, pool, db.TenantContext{
		FacilityID: f1.FacilityID,
		ActorID:    practitionerID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		_, upErr := q.WithTx(tx).UpsertPractitionerCredential(ctx, sqlcgen.UpsertPractitionerCredentialParams{
			FacilityID:     f1.FacilityID,
			PractitionerID: practitionerID,
			StrNumber:      "STR-001",
			SipNumber:      "SIP-001",
			SipValidUntil:  pgtype.Date{Time: now.AddDate(1, 0, 0), Valid: true},
			IsRadiatorPpr:  false,
			IsActive:       true,
		})
		return upErr
	})
	require.NoError(t, err)

	err = db.WithTenantTx(ctx, pool, db.TenantContext{
		FacilityID: f2.FacilityID,
		ActorID:    practitionerID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		_, gErr := q.WithTx(tx).GetPractitionerCredential(ctx, sqlcgen.GetPractitionerCredentialParams{
			FacilityID:     f1.FacilityID,
			PractitionerID: practitionerID,
		})
		require.ErrorIs(t, gErr, pgx.ErrNoRows)
		return nil
	})
	require.NoError(t, err)

	// 2. Check DB constraints on reason_detail (< 20 chars) and granted_minutes (outside 30..60)
	err = db.WithTenantTx(ctx, pool, db.TenantContext{
		FacilityID: f1.FacilityID,
		ActorID:    practitionerID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		_, cErr := q.WithTx(tx).InsertBTGEvent(ctx, sqlcgen.InsertBTGEventParams{
			FacilityID:      f1.FacilityID,
			ActorID:         practitionerID,
			PatientID:       patientID,
			ReasonCode:      "CODE_BLUE",
			ReasonDetail:    "terlalu pendek",
			StepUpAcr:       "urn:simrs:acr:fido2-stepup",
			StepUpAmr:       []string{"hwk", "pin"},
			GrantedMinutes:  30,
			ExpiresAt:       pgtype.Timestamptz{Time: now.Add(30 * time.Minute), Valid: true},
			DpoAlertEventID: alertID,
		})
		return cErr
	})
	var pgCheckErr *pgconn.PgError
	require.ErrorAs(t, err, &pgCheckErr)
	require.Equal(t, "23514", pgCheckErr.Code)

	err = db.WithTenantTx(ctx, pool, db.TenantContext{
		FacilityID: f1.FacilityID,
		ActorID:    practitionerID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		_, cErr := q.WithTx(tx).InsertBTGEvent(ctx, sqlcgen.InsertBTGEventParams{
			FacilityID:      f1.FacilityID,
			ActorID:         practitionerID,
			PatientID:       patientID,
			ReasonCode:      "CODE_BLUE",
			ReasonDetail:    "Pasien henti napas mendadak di IGD perlu tindakan resusitasi.",
			StepUpAcr:       "urn:simrs:acr:fido2-stepup",
			StepUpAmr:       []string{"hwk", "pin"},
			GrantedMinutes:  120,
			ExpiresAt:       pgtype.Timestamptz{Time: now.Add(120 * time.Minute), Valid: true},
			DpoAlertEventID: alertID,
		})
		return cErr
	})
	require.ErrorAs(t, err, &pgCheckErr)
	require.Equal(t, "23514", pgCheckErr.Code)

	// 3. Insert valid BTG + SecurityViolation, test active lookup -> revocation -> immutability 42501
	var btgID uuid.UUID
	var violationID uuid.UUID
	err = db.WithTenantTx(ctx, pool, db.TenantContext{
		FacilityID: f1.FacilityID,
		ActorID:    practitionerID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		qt := q.WithTx(tx)
		ev, bErr := qt.InsertBTGEvent(ctx, sqlcgen.InsertBTGEventParams{
			FacilityID:      f1.FacilityID,
			ActorID:         practitionerID,
			PatientID:       patientID,
			ReasonCode:      "IGD_EMERGENCY",
			ReasonDetail:    "Code Blue di lantai 2 membutuhkan akses alergi dan OAT pasien.",
			StepUpAcr:       "urn:simrs:acr:fido2-stepup",
			StepUpAmr:       []string{"hwk", "pin"},
			GrantedMinutes:  30,
			ExpiresAt:       pgtype.Timestamptz{Time: now.Add(30 * time.Minute), Valid: true},
			DpoAlertEventID: alertID,
		})
		require.NoError(t, bErr)
		btgID = ev.BtgID

		active, aErr := qt.GetActiveBTGEvent(ctx, sqlcgen.GetActiveBTGEventParams{
			BtgID:      btgID,
			FacilityID: f1.FacilityID,
			ActorID:    practitionerID,
			PatientID:  patientID,
			ExpiresAt:  pgtype.Timestamptz{Time: now, Valid: true},
		})
		require.NoError(t, aErr)
		require.Equal(t, btgID, active.BtgID)

		sv, sErr := qt.InsertSecurityViolation(ctx, sqlcgen.InsertSecurityViolationParams{
			FacilityID:      f1.FacilityID,
			ActorID:         uuid.NullUUID{UUID: practitionerID, Valid: true},
			ViolationCode:   "CROSS_FACILITY_BOLA",
			ResourcePath:    "/api/v1/clinical/records",
			HttpMethod:      "GET",
			DetailSanitized: "facility_id header mismatch against OIDC token",
			CorrelationID:   pgtype.Text{String: "corr-test-1", Valid: true},
		})
		require.NoError(t, sErr)
		violationID = sv.ViolationID
		return nil
	})
	require.NoError(t, err)

	// Revoke BTG and ensure GetActiveBTGEvent no longer sees it
	err = db.WithTenantTx(ctx, pool, db.TenantContext{
		FacilityID: f1.FacilityID,
		ActorID:    practitionerID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		qt := q.WithTx(tx)
		_, rErr := qt.InsertBTGRevocation(ctx, sqlcgen.InsertBTGRevocationParams{
			FacilityID: f1.FacilityID,
			BtgID:      btgID,
			RevokedBy:  practitionerID,
			Reason:     "Penanganan gawat darurat selesai oleh dokter DPJP.",
		})
		require.NoError(t, rErr)

		_, gErr := qt.GetActiveBTGEvent(ctx, sqlcgen.GetActiveBTGEventParams{
			BtgID:      btgID,
			FacilityID: f1.FacilityID,
			ActorID:    practitionerID,
			PatientID:  patientID,
			ExpiresAt:  pgtype.Timestamptz{Time: now, Valid: true},
		})
		require.ErrorIs(t, gErr, pgx.ErrNoRows)
		return nil
	})
	require.NoError(t, err)

	// Verify simrs_app lacks UPDATE/DELETE grants (42501 insufficient_privilege)
	var pgAppErr *pgconn.PgError
	_, appUpdErr := pool.Exec(ctx, `UPDATE audit.btg_events SET reason_code = 'CODE_BLUE' WHERE btg_id = $1`, btgID)
	require.ErrorAs(t, appUpdErr, &pgAppErr)
	require.Equal(t, "42501", pgAppErr.Code)

	_, appDelErr := pool.Exec(ctx, `DELETE FROM audit.security_violations WHERE violation_id = $1`, violationID)
	require.ErrorAs(t, appDelErr, &pgAppErr)
	require.Equal(t, "42501", pgAppErr.Code)

	// Verify trigger enforces 42501 even as owner/admin on audit.btg_events & audit.security_violations
	if adminDSN := os.Getenv("SIMRS_TEST_PG_ADMIN_DSN"); adminDSN != "" {
		adminPool, admErr := pgxpool.New(ctx, adminDSN)
		require.NoError(t, admErr)
		defer adminPool.Close()

		var pgErr *pgconn.PgError
		_, uBtgErr := adminPool.Exec(ctx, `UPDATE audit.btg_events SET reason_code = 'CODE_BLUE' WHERE btg_id = $1`, btgID)
		require.ErrorAs(t, uBtgErr, &pgErr)
		require.Equal(t, "42501", pgErr.Code)

		_, dBtgErr := adminPool.Exec(ctx, `DELETE FROM audit.btg_events WHERE btg_id = $1`, btgID)
		require.ErrorAs(t, dBtgErr, &pgErr)
		require.Equal(t, "42501", pgErr.Code)

		_, dViolErr := adminPool.Exec(ctx, `DELETE FROM audit.security_violations WHERE violation_id = $1`, violationID)
		require.ErrorAs(t, dViolErr, &pgErr)
		require.Equal(t, "42501", pgErr.Code)
	}
}
