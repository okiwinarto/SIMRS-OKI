package beds_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/beds"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/empi"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

func TestBedsLivePG18KRISCohortUVCHVACConsentAndADT(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 aktif")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, appDSN)
	require.NoError(t, err)
	defer pool.Close()

	now := time.Date(2026, 12, 13, 14, 0, 0, 0, time.UTC)
	bedSvc := beds.NewBedService(pool).WithClock(func() time.Time { return now })
	consentSvc := beds.NewConsentService(pool).WithClock(func() time.Time { return now })
	q := sqlcgen.New(pool)

	suf := uuid.Must(uuid.NewV7()).String()[28:36]
	fac, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3251" + suf,
		CodeBpjsPpk:  "0151" + suf,
		Name:         "RSD Sidawangi KRIS Uji",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	actorID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())
	dpjpID := uuid.Must(uuid.NewV7())

	// Create 3 rooms: KRIS Mawar (2 beds), TB-RO Isolasi Negatif (1 bed), TB-RO Cohort (2 beds)
	roomKRIS, err := bedSvc.CreateRoom(ctx, fac.FacilityID, actorID, beds.CreateRoomRequest{
		WardCode:     "MAWAR",
		RoomCode:     "KRIS-01-" + suf,
		MaxBeds:      2,
		CohortPolicy: "GENERAL",
	})
	require.NoError(t, err)
	bedMawar1, err := bedSvc.CreateBed(ctx, fac.FacilityID, actorID, beds.CreateBedRequest{RoomID: roomKRIS.RoomID, BedCode: "M1-A-" + suf})
	require.NoError(t, err)
	bedMawar2, err := bedSvc.CreateBed(ctx, fac.FacilityID, actorID, beds.CreateBedRequest{RoomID: roomKRIS.RoomID, BedCode: "M1-B-" + suf})
	require.NoError(t, err)

	roomIso, err := bedSvc.CreateRoom(ctx, fac.FacilityID, actorID, beds.CreateRoomRequest{
		WardCode:         "PAGODA",
		RoomCode:         "ISO-01-" + suf,
		MaxBeds:          1,
		IsKRISExempt:     true,
		KRISExemptReason: "NEG_PRESSURE_ISOLATION",
		IsNegPressureIso: true,
		CohortPolicy:     "ISOLATION_SINGLE",
		NegPressurePa:    -8.5,
	})
	require.NoError(t, err)
	bedIso, err := bedSvc.CreateBed(ctx, fac.FacilityID, actorID, beds.CreateBedRequest{RoomID: roomIso.RoomID, BedCode: "ISO-A-" + suf})
	require.NoError(t, err)

	roomTBROCohort, err := bedSvc.CreateRoom(ctx, fac.FacilityID, actorID, beds.CreateRoomRequest{
		WardCode:         "PAGODA",
		RoomCode:         "COHORT-" + suf,
		MaxBeds:          2,
		IsKRISExempt:     true,
		KRISExemptReason: "NEG_PRESSURE_ISOLATION",
		CohortPolicy:     "TB_RO_COHORT",
	})
	require.NoError(t, err)
	bedCohort1, err := bedSvc.CreateBed(ctx, fac.FacilityID, actorID, beds.CreateBedRequest{RoomID: roomTBROCohort.RoomID, BedCode: "TBRO-1-" + suf})
	require.NoError(t, err)

	// Seed 4 patients: Male Adult Non-TB, Female Adult Non-TB, Male Child Non-TB, Male Adult TB-RO
	seedPat := func(name, sex string, dob time.Time, tbro bool) (uuid.UUID, uuid.UUID, string, int16) {
		var pID, eID uuid.UUID
		encClass := "RI"
		var esi pgtype.Int2
		if tbro {
			encClass = "IGD"
			esi = pgtype.Int2{Int16: 1, Valid: true}
		}
		require.NoError(t, db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: fac.FacilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
			qt := q.WithTx(tx)
			seq, sErr := qt.NextNoRMSeq(ctx)
			require.NoError(t, sErr)
			rm, rErr := empi.FormatNoRM(uint64(seq)) // #nosec G115 -- seq >= 100001
			require.NoError(t, rErr)
			p, pErr := qt.InsertEMPIPatient(ctx, sqlcgen.InsertEMPIPatientParams{
				FacilityID:         fac.FacilityID,
				NoRm:               rm,
				FullName:           name,
				BirthDate:          pgtype.Date{Time: dob, Valid: true},
				Sex:                sex,
				TbRoActive:         tbro,
				AirbornePrecaution: tbro,
				ConfirmedAllergies: []string{},
			})
			require.NoError(t, pErr)
			pID = p.PatientID
			enc, eErr := qt.CreateEncounter(ctx, sqlcgen.CreateEncounterParams{
				FacilityID:         fac.FacilityID,
				PatientID:          p.PatientID,
				UnitID:             unitID,
				DpjpID:             dpjpID,
				EncounterClass:     encClass,
				EsiLevel:           esi,
				AirbornePrecaution: tbro,
				TbRoActive:         tbro,
			})
			require.NoError(t, eErr)
			eID = enc.EncounterID
			return nil
		}))
		return pID, eID, encClass, esi.Int16
	}

	adultMale, encMale, _, _ := seedPat("Tn. Andi", "L", time.Date(1985, 4, 1, 0, 0, 0, 0, time.UTC), false)
	adultFemale, encFemale, _, _ := seedPat("Ny. Rina", "P", time.Date(1987, 7, 1, 0, 0, 0, 0, time.UTC), false)
	childMale, encChild, _, _ := seedPat("An. Bima", "L", time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC), false)
	tbroMale, encTBRO, _, _ := seedPat("Tn. TB-RO", "L", time.Date(1980, 2, 1, 0, 0, 0, 0, time.UTC), true)

	// 1. General Consent FR-012 blocks non-emergency admission without consent
	_, errNoConsent := bedSvc.AllocateBedForAdmission(ctx, fac.FacilityID, actorID, beds.AllocateBedRequest{
		PatientID:   adultMale,
		EncounterID: encMale,
		BedID:       bedMawar1.BedID,
	})
	require.ErrorIs(t, errNoConsent, beds.ErrGeneralConsentRequired)

	// DELAYED_EMERGENCY denied for ESI != 1/2
	_, errBadDelay := consentSvc.RecordDelayedEmergencyConsent(ctx, fac.FacilityID, actorID, beds.DelayedConsentRequest{
		PatientID:   adultMale,
		EncounterID: encMale,
		ESILevel:    3,
	})
	require.ErrorIs(t, errBadDelay, beds.ErrDelayedConsentEmergencyOnly)

	// Record valid SIGNED_DIGITAL PDF/A-3 consents for non-emergency patients + DELAYED_EMERGENCY for ESI 1 TB-RO
	for _, item := range []struct {
		pID  uuid.UUID
		eID  uuid.UUID
		name string
	}{
		{adultMale, encMale, "Tn. Andi"},
		{adultFemale, encFemale, "Ny. Rina"},
		{childMale, encChild, "Orangtua Bima"},
	} {
		rec, cErr := consentSvc.RecordSignedConsent(ctx, fac.FacilityID, actorID, beds.SignedConsentRequest{
			PatientID:             item.pID,
			EncounterID:           item.eID,
			SignerName:            item.name,
			SignerRelation:        "SELF",
			SignaturePayload:      "sig-pad-" + item.name,
			PDPClauseAccepted:     true,
			SATUSEHATClauseAccept: true,
		})
		require.NoError(t, cErr)
		require.Contains(t, string(rec.PDFBytes), "%PDF-1.7")
	}

	_, errDelayOK := consentSvc.RecordDelayedEmergencyConsent(ctx, fac.FacilityID, actorID, beds.DelayedConsentRequest{
		PatientID:   tbroMale,
		EncounterID: encTBRO,
		ESILevel:    1,
	})
	require.NoError(t, errDelayOK)

	// 2. Non-TB patient hard-blocked from TB-RO cohort room, returns safe alternatives
	_, errNonTBInCohort := bedSvc.AllocateBedForAdmission(ctx, fac.FacilityID, actorID, beds.AllocateBedRequest{
		PatientID:   adultMale,
		EncounterID: encMale,
		BedID:       bedCohort1.BedID,
	})
	var cohortErr *beds.CohortViolationError
	require.ErrorAs(t, errNonTBInCohort, &cohortErr)
	require.Equal(t, "NONTB_CANNOT_ENTER_TBRO_COHORT", cohortErr.Code)
	require.NotEmpty(t, cohortErr.Alternatives)

	// 3. Allocate adultMale into KRIS Mawar M1-A -> locks room to L + DEWASA
	allocMale, err := bedSvc.AllocateBedForAdmission(ctx, fac.FacilityID, actorID, beds.AllocateBedRequest{
		PatientID:   adultMale,
		EncounterID: encMale,
		BedID:       bedMawar1.BedID,
	})
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, allocMale.AplicaresOutboxID)

	// Female & Male Child both blocked from Mawar M1-B while adult male occupies M1-A!
	_, errFemBlocked := bedSvc.AllocateBedForAdmission(ctx, fac.FacilityID, actorID, beds.AllocateBedRequest{
		PatientID:   adultFemale,
		EncounterID: encFemale,
		BedID:       bedMawar2.BedID,
	})
	require.ErrorIs(t, errFemBlocked, beds.ErrCohortViolation)

	_, errChildBlocked := bedSvc.AllocateBedForAdmission(ctx, fac.FacilityID, actorID, beds.AllocateBedRequest{
		PatientID:   childMale,
		EncounterID: encChild,
		BedID:       bedMawar2.BedID,
	})
	require.ErrorIs(t, errChildBlocked, beds.ErrCohortViolation)

	// 4. TB-RO patient blocked from general KRIS Mawar M1-B, permitted in negative-pressure Isolasi!
	_, errTBROInMawar := bedSvc.AllocateBedForAdmission(ctx, fac.FacilityID, actorID, beds.AllocateBedRequest{
		PatientID:   tbroMale,
		EncounterID: encTBRO,
		BedID:       bedMawar2.BedID,
	})
	require.ErrorAs(t, errTBROInMawar, &cohortErr)
	require.Equal(t, "TBRO_REQUIRES_ISOLATION_OR_COHORT", cohortErr.Code)

	allocTBRO, err := bedSvc.AllocateBedForAdmission(ctx, fac.FacilityID, actorID, beds.AllocateBedRequest{
		PatientID:   tbroMale,
		EncounterID: encTBRO,
		BedID:       bedIso.BedID,
	})
	require.NoError(t, err)
	require.Equal(t, bedIso.BedID, allocTBRO.BedID)

	// 5. ADT Transfer preserves encounter_id + Discharge Lounge + UV-C 45-min terminal lock
	// Transfer TB-RO patient from Isolasi to TB-RO Cohort -> ISO enters DECONTAMINATING_UVC!
	xferTBRO, err := bedSvc.TransferBed(ctx, fac.FacilityID, actorID, encTBRO, bedCohort1.BedID, nil)
	require.NoError(t, err)
	require.Equal(t, encTBRO, xferTBRO.EncounterID)
	require.Equal(t, bedCohort1.BedID, xferTBRO.BedID)

	// Trying to mark ISO bed ready at +10 min fails (45m UV-C timer still active)
	now = now.Add(10 * time.Minute)
	_, errEarlyUVC := bedSvc.CompleteCleaningOrDecontamination(ctx, fac.FacilityID, actorID, bedIso.BedID)
	require.ErrorIs(t, errEarlyUVC, beds.ErrDecontaminationActive)

	// Advance +40 min (total 50m > 45m) -> ISO bed becomes AVAILABLE cleanly
	now = now.Add(40 * time.Minute)
	relReady, err := bedSvc.CompleteCleaningOrDecontamination(ctx, fac.FacilityID, actorID, bedIso.BedID)
	require.NoError(t, err)
	require.Equal(t, "AVAILABLE", relReady.Status)

	// Move adultMale to Discharge Lounge -> M1-A frees immediately & clears room sex/age lock so adultFemale can enter M1-B!
	dlRes, err := bedSvc.MoveToDischargeLounge(ctx, fac.FacilityID, actorID, bedMawar1.BedID)
	require.NoError(t, err)
	require.Equal(t, "CLEANING", dlRes.Status)

	_, errFemNowOK := bedSvc.AllocateBedForAdmission(ctx, fac.FacilityID, actorID, beds.AllocateBedRequest{
		PatientID:   adultFemale,
		EncounterID: encFemale,
		BedID:       bedMawar2.BedID,
	})
	require.NoError(t, errFemNowOK)

	// 6. HVAC Negative Pressure Failure (> -2.5 Pa for > 60s) flips Isolasi to OUT_OF_SERVICE_HVAC + IPSRS Outbox
	hvacRes, err := bedSvc.ReportHVACPressureTelemetry(ctx, fac.FacilityID, actorID, roomIso.RoomID, -1.0, 90)
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{bedIso.BedID}, hvacRes.OutOfServiceBeds)
	require.NotNil(t, hvacRes.IPSRSTicketOutbox)

	// KRIS Dashboard readiness drops when O2 outlet fails on roomKRIS
	require.NoError(t, bedSvc.UpdateRoomKRISO2Status(ctx, fac.FacilityID, actorID, roomKRIS.RoomID, false))
	dash, err := bedSvc.GetKRISDashboard(ctx, fac.FacilityID)
	require.NoError(t, err)
	require.Equal(t, 1, dash.TotalStandardRooms)
	require.Equal(t, 0, dash.CompliantStandardRooms)
	require.Equal(t, 2, dash.TotalExemptRooms)
}
