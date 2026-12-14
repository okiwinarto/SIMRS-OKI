package db_test

import (
	"context"
	"crypto/sha256"
	"errors"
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

func TestP04MigrationSQLInvariants(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../../migrations/000003_empi_antrol_beds_kris.up.sql")
	require.NoError(t, err)

	sqlText := string(raw)
	requiredFragments := []string{
		"CREATE SEQUENCE core.patient_no_rm_seq",
		"idx_patients_nik_blind_active_uniq",
		"idx_patients_bpjs_active_uniq",
		"core.empi_review_queue",
		"audit.empi_lineage",
		"clinical.encounters",
		"core.doctor_schedule_slots",
		"core.antrol_bookings",
		"core.antrol_task_events",
		"core.bed_rooms",
		"core.locations_beds",
		"audit.bed_surge_overrides",
		"core.bed_surge_approvals",
		"core.general_consents",
		"CHECK (is_kris_exempt OR max_beds <= 4)",
		"trg_immutable_empi_lineage",
		"trg_no_truncate_empi_lineage",
		"trg_immutable_clinical_encounters",
		"trg_no_truncate_clinical_encounters",
		"trg_immutable_antrol_task_events",
		"trg_no_truncate_antrol_task_events",
		"trg_immutable_bed_surge_overrides",
		"trg_no_truncate_bed_surge_overrides",
		"trg_immutable_general_consents",
		"trg_no_truncate_general_consents",
		"GRANT SELECT, INSERT ON audit.empi_lineage TO simrs_app;",
		"GRANT SELECT, INSERT ON core.antrol_task_events TO simrs_app;",
		"GRANT SELECT, INSERT ON audit.bed_surge_overrides TO simrs_app;",
		"GRANT SELECT, INSERT, UPDATE (completed_at, patient_id) ON core.general_consents TO simrs_app;",
	}
	for _, fragment := range requiredFragments {
		require.Containsf(t, sqlText, fragment, "000003 migration must enforce %q", fragment)
	}
}

func TestP04MigrationLivePG18RLSUniqueAndImmutability(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 aktif")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, appDSN)
	require.NoError(t, err)
	defer pool.Close()

	q := sqlcgen.New(pool)
	s1 := uuid.Must(uuid.NewV7()).String()[28:36]
	s2 := uuid.Must(uuid.NewV7()).String()[28:36]

	f1, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3221" + s1,
		CodeBpjsPpk:  "0121" + s1,
		Name:         "Faskes Uji P04 A",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	f2, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3222" + s2,
		CodeBpjsPpk:  "0122" + s2,
		Name:         "Faskes Uji P04 B",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	actorID := uuid.Must(uuid.NewV7())
	blindHash := sha256.Sum256([]byte("3209010101900001-" + s1))
	dob := pgtype.Date{Time: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true}

	var pat1ID, pat2ID, roomID, bedID, slotID, bookingID, lineageID, taskEventID, overrideID, consentID, closedEncID uuid.UUID

	// 1. Insert patient in F1 + KRIS room + bed + slot + booking + task event + consent
	err = db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		qt := q.WithTx(tx)
		seq, sErr := qt.NextNoRMSeq(ctx)
		require.NoError(t, sErr)
		require.GreaterOrEqual(t, seq, int64(100001))

		p1, pErr := qt.InsertEMPIPatient(ctx, sqlcgen.InsertEMPIPatientParams{
			FacilityID:         f1.FacilityID,
			NoRm:               "RM-" + s1 + "-1",
			NikCiphertext:      []byte("enc-nik"),
			NikBlindIdx:        blindHash[:],
			FullName:           "Budi Santoso",
			BirthDate:          dob,
			Sex:                "L",
			ConfirmedAllergies: []string{},
		})
		require.NoError(t, pErr)
		pat1ID = p1.PatientID

		p2, p2Err := qt.InsertEMPIPatient(ctx, sqlcgen.InsertEMPIPatientParams{
			FacilityID:         f1.FacilityID,
			NoRm:               "RM-" + s1 + "-2",
			FullName:           "Tn. X Tanpa Identitas",
			BirthDate:          dob,
			Sex:                "L",
			IsMrX:              true,
			IsUnknownIdentity:  true,
			ConfirmedAllergies: []string{},
		})
		require.NoError(t, p2Err)
		pat2ID = p2.PatientID

		lin, lErr := qt.InsertEMPILineage(ctx, sqlcgen.InsertEMPILineageParams{
			FacilityID:             f1.FacilityID,
			Action:                 "MERGE",
			SourcePatientID:        pat2ID,
			TargetPatientID:        pat1ID,
			ActorID:                actorID,
			Reason:                 "Verifikasi EMPI steward identitas sama persis",
			ReassignedEncounterIds: []byte(`[]`),
		})
		require.NoError(t, lErr)
		lineageID = lin.LineageID

		rm, rErr := qt.CreateBedRoom(ctx, sqlcgen.CreateBedRoomParams{
			FacilityID:                 f1.FacilityID,
			WardCode:                   "MAWAR",
			RoomCode:                   "R-01",
			MaxBeds:                    4,
			CohortPolicy:               "GENERAL",
			KrisBuildingPorosity:       true,
			KrisVentilation6ach:        true,
			KrisLightingOk:             true,
			KrisBedAdjustable:          true,
			KrisBedsideCabinet:         true,
			KrisTemp2026c:              true,
			KrisSeparationGenderAgeInf: true,
			KrisMax4Beds:               true,
			KrisCurtainPartition:       true,
			KrisEnsuiteBathroom:        true,
			KrisAccessibleBathroom:     true,
			KrisO2Outlet:               true,
		})
		require.NoError(t, rErr)
		roomID = rm.RoomID

		bd, bErr := qt.CreateLocationBed(ctx, sqlcgen.CreateLocationBedParams{
			FacilityID: f1.FacilityID,
			RoomID:     roomID,
			WardCode:   "MAWAR",
			BedCode:    "R01-A",
			Status:     "AVAILABLE",
		})
		require.NoError(t, bErr)
		bedID = bd.BedID

		ppi := uuid.Must(uuid.NewV7())
		kabid := uuid.Must(uuid.NewV7())
		ov, oErr := qt.InsertBedSurgeOverride(ctx, sqlcgen.InsertBedSurgeOverrideParams{
			FacilityID:           f1.FacilityID,
			RoomID:               roomID,
			BedID:                bedID,
			PatientID:            pat1ID,
			DiagnosisCohort:      "TB_RO",
			RequestedBy:          actorID,
			PpiApproverID:        ppi,
			KabidYanmedApproverID: kabid,
			Reason:               "Lonjakan KLB dengan ruang kohor sejenis disetujui PPI",
		})
		require.NoError(t, oErr)
		overrideID = ov.OverrideID

		sl, slErr := qt.CreateScheduleSlot(ctx, sqlcgen.CreateScheduleSlotParams{
			FacilityID:   f1.FacilityID,
			PolyCode:     "PARU",
			DoctorID:     actorID,
			ScheduleDate: pgtype.Date{Time: time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC), Valid: true},
			SessionCode:  "PAGI",
			QuotaTotal:   10,
		})
		require.NoError(t, slErr)
		slotID = sl.SlotID

		bk, bkErr := qt.InsertAntrolBooking(ctx, sqlcgen.InsertAntrolBookingParams{
			FacilityID:      f1.FacilityID,
			SlotID:          slotID,
			PatientID:       pat1ID,
			KodeBooking:     "KB-" + s1,
			Channel:         "APM_KIOSK",
			QueueNumber:     1,
			WaitingZone:     "GENERAL",
			HasPrescription: true,
			BiometricMethod: "FRISTA",
			LastTaskID:      1,
			LastTaskAt:      pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
			Status:          "BOOKED",
		})
		require.NoError(t, bkErr)
		bookingID = bk.BookingID

		te, teErr := qt.InsertAntrolTaskEvent(ctx, sqlcgen.InsertAntrolTaskEventParams{
			FacilityID:    f1.FacilityID,
			BookingID:     bookingID,
			KodeBooking:   "KB-" + s1,
			TaskID:        1,
			OccurredAt:    pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
			ActorID:       actorID,
			OutboxEventID: uuid.Must(uuid.NewV7()),
		})
		require.NoError(t, teErr)
		taskEventID = te.TaskEventID

		sigHash := sha256.Sum256([]byte("sig"))
		pdfHash := sha256.Sum256([]byte("%PDF-1.7"))
		gc, gcErr := qt.InsertGeneralConsent(ctx, sqlcgen.InsertGeneralConsentParams{
			FacilityID:              f1.FacilityID,
			PatientID:               pat1ID,
			ConsentMode:             "SIGNED_DIGITAL",
			SignerName:              pgtype.Text{String: "Budi Santoso", Valid: true},
			SignerRelation:          pgtype.Text{String: "SELF", Valid: true},
			SignatureSha256:         sigHash[:],
			PdpClauseAccepted:       true,
			SatusehatClauseAccepted: true,
			PdfContentSha256:        pdfHash[:],
			VerifiedBy:              actorID,
			SignedAt:                pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
			CompletedAt:             pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		})
		if gcErr != nil {
			return gcErr
		}
		consentID = gc.ConsentID

		ce, ceErr := qt.CreateEncounter(ctx, sqlcgen.CreateEncounterParams{
			FacilityID:     f1.FacilityID,
			PatientID:      pat1ID,
			UnitID:         roomID,
			DpjpID:         actorID,
			EncounterClass: "RI",
		})
		if ceErr != nil {
			return ceErr
		}
		if _, stErr := qt.UpdateEncounterStatus(ctx, sqlcgen.UpdateEncounterStatusParams{
			FacilityID:   f1.FacilityID,
			EncounterID:  ce.EncounterID,
			Status:       "DISCHARGED",
			DischargedAt: pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		}); stErr != nil {
			return stErr
		}
		closedEncID = ce.EncounterID
		return nil
	})
	require.NoError(t, err)

	// 2. Duplicate NIK blind index in F1 for active patient -> 23505 unique violation
	errDup := db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		_, pErr := q.WithTx(tx).InsertEMPIPatient(ctx, sqlcgen.InsertEMPIPatientParams{
			FacilityID:         f1.FacilityID,
			NoRm:               "RM-" + s1 + "-DUP",
			NikCiphertext:      []byte("enc-nik-2"),
			NikBlindIdx:        blindHash[:],
			FullName:           "Duplikat NIK",
			BirthDate:          dob,
			Sex:                "L",
			ConfirmedAllergies: []string{},
		})
		return pErr
	})
	var pgDup *pgconn.PgError
	require.ErrorAs(t, errDup, &pgDup)
	require.Equal(t, "23505", pgDup.Code)

	// 3. Cross-facility RLS isolation: F2 sees 0 F1 rooms/beds/bookings
	err = db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f2.FacilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		rooms, rErr := q.WithTx(tx).ListBedRoomsByFacility(ctx, f1.FacilityID)
		require.NoError(t, rErr)
		require.Empty(t, rooms)

		beds, bErr := q.WithTx(tx).ListBedsByFacility(ctx, f1.FacilityID)
		require.NoError(t, bErr)
		require.Empty(t, beds)

		pat, pErr := q.WithTx(tx).GetPatientByID(ctx, sqlcgen.GetPatientByIDParams{FacilityID: f1.FacilityID, PatientID: pat1ID})
		require.ErrorIs(t, pErr, pgx.ErrNoRows)
		require.Equal(t, uuid.Nil, pat.PatientID)
		return nil
	})
	require.NoError(t, err)

	// 4. Constraint enforcement: non-exempt KRIS room with max_beds = 5 rejected
	errKRIS := db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		_, cErr := q.WithTx(tx).CreateBedRoom(ctx, sqlcgen.CreateBedRoomParams{
			FacilityID:   f1.FacilityID,
			WardCode:     "MELATI",
			RoomCode:     "R-5BED",
			MaxBeds:      5,
			IsKrisExempt: false,
			CohortPolicy: "GENERAL",
		})
		return cErr
	})
	var pgKRIS *pgconn.PgError
	require.ErrorAs(t, errKRIS, &pgKRIS)
	require.Equal(t, "23514", pgKRIS.Code)

	// 5. Immutability triggers / privilege denial (SQLSTATE 42501) on audit & event tables
	for _, tc := range []struct {
		name string
		sql  string
		id   uuid.UUID
	}{
		{"empi_lineage update", `UPDATE audit.empi_lineage SET reason = 'tampered' WHERE lineage_id = $1`, lineageID},
		{"antrol_task_events update", `UPDATE core.antrol_task_events SET task_id = 7 WHERE task_event_id = $1`, taskEventID},
		{"bed_surge_overrides delete", `DELETE FROM audit.bed_surge_overrides WHERE override_id = $1`, overrideID},
		{"general_consents delete", `DELETE FROM core.general_consents WHERE consent_id = $1`, consentID},
		{"general_consents update signed", `UPDATE core.general_consents SET pdp_clause_accepted = false WHERE consent_id = $1`, consentID},
		{"general_consents update completed_at signed", `UPDATE core.general_consents SET completed_at = now() WHERE consent_id = $1`, consentID},
		{"clinical_encounters delete", `DELETE FROM clinical.encounters WHERE encounter_id = $1`, closedEncID},
		{"clinical_encounters update closed without lineage", `UPDATE clinical.encounters SET patient_id = gen_random_uuid() WHERE encounter_id = $1`, closedEncID},
	} {
		errImm := db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
			_, execErr := tx.Exec(ctx, tc.sql, tc.id)
			return execErr
		})
		var pgImm *pgconn.PgError
		require.Truef(t, errors.As(errImm, &pgImm) && pgImm.Code == "42501", "expected 42501 for %s, got %v", tc.name, errImm)
	}

	// 6. Verify TRUNCATE triggers reject with 42501 (using admin pool without ownership privilege masking)
	adminDSN := os.Getenv("SIMRS_TEST_PG_ADMIN_DSN")
	if adminDSN != "" {
		adminPool, aErr := pgxpool.New(ctx, adminDSN)
		require.NoError(t, aErr)
		defer adminPool.Close()
		for _, tbl := range []string{"core.general_consents", "clinical.encounters"} {
			_, tErr := adminPool.Exec(ctx, "TRUNCATE TABLE "+tbl)
			var pgTrunc *pgconn.PgError
			require.Truef(t, errors.As(tErr, &pgTrunc) && pgTrunc.Code == "42501", "expected 42501 TRUNCATE on %s, got %v", tbl, tErr)
		}
	}
}
