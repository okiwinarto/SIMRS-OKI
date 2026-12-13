package db_test

import (
	"context"
	"crypto/sha256"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

func TestMigrationSQLInvariants(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../../migrations/000001_core_rls_foundation.up.sql")
	require.NoError(t, err)

	sqlText := string(raw)
	requiredFragments := []string{
		"DEFAULT uuidv7()",
		"PARTITION BY RANGE (created_at)",
		"ENABLE ROW LEVEL SECURITY",
		"FORCE ROW LEVEL SECURITY",
		"WITH CHECK",
		"SIGNED_FINAL",
		"AMENDED",
		"ENTERED_IN_ERROR",
		"LEGACY_IMPORTED_FINAL",
		"ERRCODE = '42501'",
		"IF TG_OP = 'DELETE' THEN",
		"RETURN OLD;",
		"trg_immutable_clinical_docs",
		"trg_immutable_claim_ledger",
		"READ_ONLY_CLAIM_EVIDENCE",
	}

	for _, fragment := range requiredFragments {
		require.Containsf(t, sqlText, fragment, "migration must enforce %q", fragment)
	}
}

func TestRLSFacilityIsolation(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 / Docker Desktop aktif")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, appDSN)
	require.NoError(t, err)
	defer pool.Close()

	q := sqlcgen.New(pool)

	suffix1 := uuid.Must(uuid.NewV7()).String()[28:36]
	suffix2 := uuid.Must(uuid.NewV7()).String()[28:36]

	f1, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3209" + suffix1,
		CodeBpjsPpk:  "0101" + suffix1,
		Name:         "UOBK RSD Sidawangi",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	f2, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3208" + suffix2,
		CodeBpjsPpk:  "0102" + suffix2,
		Name:         "RSUD Uji Pembanding",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	unitU1 := uuid.Must(uuid.NewV7())
	unitU2 := uuid.Must(uuid.NewV7())
	author := uuid.Must(uuid.NewV7())

	insertDraft := func(facilityID, unitID uuid.UUID, rm string) {
		tx, txErr := pool.Begin(ctx)
		require.NoError(t, txErr)
		defer func() { _ = tx.Rollback(ctx) }()

		_, setErr := tx.Exec(ctx, `SELECT set_config('app.facility_id', $1, true), set_config('app.unit_ids', $2, true)`,
			facilityID.String(), unitID.String())
		require.NoError(t, setErr)

		qt := q.WithTx(tx)
		p, pErr := qt.CreatePatient(ctx, sqlcgen.CreatePatientParams{
			FacilityID: facilityID,
			NoRm:       rm,
			FullName:   "Pasien Sintetis " + rm,
			BirthDate:  pgtype.Date{Time: time.Date(1990, 5, 14, 0, 0, 0, 0, time.UTC), Valid: true},
			Sex:        "L",
		})
		require.NoError(t, pErr)

		digest := sha256.Sum256([]byte(`{"soap":"draft"}`))
		_, dErr := qt.InsertClinicalDocumentVersion(ctx, sqlcgen.InsertClinicalDocumentVersionParams{
			FacilityID:      facilityID,
			UnitID:          unitID,
			DocumentGroupID: uuid.Must(uuid.NewV7()),
			VersionNumber:   1,
			PatientID:       p.PatientID,
			EncounterID:     uuid.Must(uuid.NewV7()),
			DocType:         "CPPT",
			SchemaRef:       "cppt/v1",
			ContentJsonb:    []byte(`{"soap":"draft"}`),
			Status:          "DRAFT",
			AuthorID:        author,
			ContentSha256:   digest[:],
		})
		require.NoError(t, dErr)
		require.NoError(t, tx.Commit(ctx))
	}

	insertDraft(f1.FacilityID, unitU1, "00000011")
	insertDraft(f1.FacilityID, unitU2, "00000012")
	insertDraft(f2.FacilityID, unitU1, "00000021")

	// 1) Konteks F1 + Unit U1 hanya melihat dokumen F1 di U1
	tx1, err := pool.Begin(ctx)
	require.NoError(t, err)
	_, err = tx1.Exec(ctx, `SELECT set_config('app.facility_id', $1, true), set_config('app.unit_ids', $2, true)`,
		f1.FacilityID.String(), unitU1.String())
	require.NoError(t, err)
	docsF1U1, err := q.WithTx(tx1).ListVisibleClinicalDocumentVersions(ctx)
	require.NoError(t, err)
	require.Len(t, docsF1U1, 1)
	require.Equal(t, f1.FacilityID, docsF1U1[0].FacilityID)
	_ = tx1.Rollback(ctx)

	// 2) Tanpa app.facility_id -> 0 baris (FORCE RLS aktif)
	docsUnscoped, err := q.ListVisibleClinicalDocumentVersions(ctx)
	require.NoError(t, err)
	require.Empty(t, docsUnscoped)

	// 3) READ_ONLY_CLAIM_EVIDENCE pada F1 boleh baca U1+U2 di F1, tapi nol baris dari F2
	txRo, err := pool.Begin(ctx)
	require.NoError(t, err)
	_, err = txRo.Exec(ctx, `SELECT set_config('app.facility_id', $1, true), set_config('app.role_scope', 'READ_ONLY_CLAIM_EVIDENCE', true)`,
		f1.FacilityID.String())
	require.NoError(t, err)
	docsRo, err := q.WithTx(txRo).ListVisibleClinicalDocumentVersions(ctx)
	require.NoError(t, err)
	require.Len(t, docsRo, 2)
	for _, doc := range docsRo {
		require.Equal(t, f1.FacilityID, doc.FacilityID)
	}
	_ = txRo.Rollback(ctx)
}

func TestImmutableFinalRMETrigger42501(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 / Docker Desktop aktif")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, appDSN)
	require.NoError(t, err)
	defer pool.Close()

	q := sqlcgen.New(pool)
	suffix := uuid.Must(uuid.NewV7()).String()[28:36]
	fac, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3207" + suffix,
		CodeBpjsPpk:  "0103" + suffix,
		Name:         "Sidawangi Trigger Uji",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	unitID := uuid.Must(uuid.NewV7())
	authorID := uuid.Must(uuid.NewV7())

	tx, err := pool.Begin(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `SELECT set_config('app.facility_id', $1, true), set_config('app.unit_ids', $2, true)`,
		fac.FacilityID.String(), unitID.String())
	require.NoError(t, err)

	qt := q.WithTx(tx)
	pat, err := qt.CreatePatient(ctx, sqlcgen.CreatePatientParams{
		FacilityID: fac.FacilityID,
		NoRm:       "99000011",
		FullName:   "Pasien Uji Imutabilitas",
		BirthDate:  pgtype.Date{Time: time.Date(1992, 3, 10, 0, 0, 0, 0, time.UTC), Valid: true},
		Sex:        "P",
	})
	require.NoError(t, err)

	sum := sha256.Sum256([]byte(`{"soap":"final"}`))
	finalDoc, err := qt.InsertClinicalDocumentVersion(ctx, sqlcgen.InsertClinicalDocumentVersionParams{
		FacilityID:      fac.FacilityID,
		UnitID:          unitID,
		DocumentGroupID: uuid.Must(uuid.NewV7()),
		VersionNumber:   1,
		PatientID:       pat.PatientID,
		EncounterID:     uuid.Must(uuid.NewV7()),
		DocType:         "CPPT",
		SchemaRef:       "cppt/v1",
		ContentJsonb:    []byte(`{"soap":"final"}`),
		Status:          "SIGNED_FINAL",
		AuthorID:        authorID,
		ContentSha256:   sum[:],
	})
	require.NoError(t, err)
	require.NoError(t, tx.Commit(ctx))

	// Isolasikan UPDATE terlarang dalam transaksi terpisah agar 42501 tidak memicu 25P02 pada uji berikutnya.
	txUpd, err := pool.Begin(ctx)
	require.NoError(t, err)
	_, err = txUpd.Exec(ctx, `SELECT set_config('app.facility_id', $1, true), set_config('app.unit_ids', $2, true)`,
		fac.FacilityID.String(), unitID.String())
	require.NoError(t, err)
	_, updErr := q.WithTx(txUpd).UpdateDraftClinicalDocumentContent(ctx, sqlcgen.UpdateDraftClinicalDocumentContentParams{
		VersionID:     finalDoc.VersionID,
		Version:       finalDoc.Version,
		ContentJsonb:  []byte(`{"soap":"tampered"}`),
		ContentSha256: sum[:],
	})
	var pgErr *pgconn.PgError
	require.ErrorAs(t, updErr, &pgErr)
	require.Equal(t, "42501", pgErr.Code)
	_ = txUpd.Rollback(ctx)

	// Runtime role simrs_app tidak memiliki hak DELETE (42501 insufficient_privilege), dan trigger owner juga menolak 42501.
	txDel, err := pool.Begin(ctx)
	require.NoError(t, err)
	_, err = txDel.Exec(ctx, `SELECT set_config('app.facility_id', $1, true), set_config('app.unit_ids', $2, true)`,
		fac.FacilityID.String(), unitID.String())
	require.NoError(t, err)
	_, execDelErr := txDel.Exec(ctx, `DELETE FROM clinical.clinical_document_versions WHERE version_id = $1`, finalDoc.VersionID)
	require.ErrorAs(t, execDelErr, &pgErr)
	require.Equal(t, "42501", pgErr.Code)
	_ = txDel.Rollback(ctx)

	if adminDSN := os.Getenv("SIMRS_TEST_PG_ADMIN_DSN"); adminDSN != "" {
		adminPool, admErr := pgxpool.New(ctx, adminDSN)
		require.NoError(t, admErr)
		defer adminPool.Close()
		_, trigDelErr := adminPool.Exec(ctx, `DELETE FROM clinical.clinical_document_versions WHERE version_id = $1`, finalDoc.VersionID)
		require.ErrorAs(t, trigDelErr, &pgErr)
		require.Equal(t, "42501", pgErr.Code)
	}
}
