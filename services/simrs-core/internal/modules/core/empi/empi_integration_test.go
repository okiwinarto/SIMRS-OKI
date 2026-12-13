package empi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/empi"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/iam"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

func TestEMPIEndToEndLivePG18AndTypesense(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 aktif")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, appDSN)
	require.NoError(t, err)
	defer pool.Close()

	cipher, err := empi.NewNIKCipher(
		[]byte("0123456789abcdef0123456789abcdef"),
		[]byte("fedcba9876543210fedcba9876543210"),
	)
	require.NoError(t, err)

	tsURL := os.Getenv("SIMRS_TEST_TYPESENSE_URL")
	if tsURL == "" {
		tsURL = "http://127.0.0.1:8108"
	}
	tsKey := os.Getenv("SIMRS_TEST_TYPESENSE_KEY")
	if tsKey == "" {
		tsKey = "simrs_dev_only_local_ts"
	}
	tsClient, err := empi.NewTypesenseClient(tsURL, tsKey)
	require.NoError(t, err)
	require.NoError(t, tsClient.EnsureCollection(ctx))

	svc := empi.NewService(pool, cipher, tsClient)
	q := sqlcgen.New(pool)
	suf := uuid.Must(uuid.NewV7()).String()[28:36]

	f1, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3231" + suf,
		CodeBpjsPpk:  "0131" + suf,
		Name:         "RSD Sidawangi EMPI Uji",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	f2, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3232" + suf,
		CodeBpjsPpk:  "0132" + suf,
		Name:         "RSUD Pembanding EMPI",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	actorID := uuid.Must(uuid.NewV7())
	stewardPrincipal := &iam.Principal{
		ActorID:          actorID,
		FacilityIDs:      []uuid.UUID{f1.FacilityID},
		ActiveFacilityID: f1.FacilityID,
		Roles:            []string{"EMPI_STEWARD"},
	}
	frontOfficePrincipal := &iam.Principal{
		ActorID:          actorID,
		FacilityIDs:      []uuid.UUID{f1.FacilityID},
		ActiveFacilityID: f1.FacilityID,
		Roles:            []string{"FRONT_OFFICE"},
	}

	// Build a deterministic unique 16-digit NIK using 8 hex->digit suffix
	nikDigits := build16DigitNIK(suf)

	// 1. Register patient with NIK + 3-point airborne screening -> encrypted NIK + Typesense zero-NIK + Pagoda zone
	rec1, err := svc.RegisterPatient(ctx, f1.FacilityID, actorID, empi.RegisterPatientRequest{
		NIK:                nikDigits,
		IHSNumber:          "P-IHS-" + suf,
		BPJSCardNo:         "00099" + suf,
		FullName:           "Ny. Siti Aminah " + suf,
		BirthDate:          "1978-08-14",
		Sex:                "P",
		MotherName:         "Hj. Mariam",
		PhoneLast4:         "8812",
		ConfirmedAllergies: []string{"PENISILIN"},
		FallRiskHigh:       true,
		TBROActive:         true,
		CoughScreening: empi.CoughScreeningInput{
			CoughGe2WeeksOrHemoptysis: true,
		},
	})
	require.NoError(t, err)
	require.True(t, empi.ValidateNoRM(rec1.NoRM))
	require.True(t, rec1.AirbornePrecaution)
	require.NotNil(t, rec1.Screening)
	require.Equal(t, empi.ZonePagodaAirborne, rec1.Screening.WaitingZone)

	// Verify encrypted NIK stored cleanly and Typesense doc contains ZERO raw NIK
	var rawRow sqlcgen.GetPatientByIDRow
	require.NoError(t, db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID}, func(ctx context.Context, tx pgx.Tx) error {
		var rErr error
		rawRow, rErr = sqlcgen.New(tx).GetPatientByID(ctx, sqlcgen.GetPatientByIDParams{FacilityID: f1.FacilityID, PatientID: rec1.PatientID})
		return rErr
	}))
	decNIK, err := cipher.DecryptNIK(rawRow.NikCiphertext)
	require.NoError(t, err)
	require.Equal(t, nikDigits, decNIK)

	// #nosec G107,G704 -- integration test probes controlled local Typesense endpoint
	rawReq, err := http.NewRequestWithContext(ctx, http.MethodGet, tsURL+"/collections/simrs_empi_patients/documents/"+rec1.PatientID.String(), nil)
	require.NoError(t, err)
	rawReq.Header.Set("X-TYPESENSE-API-KEY", tsKey)
	// #nosec G107,G704 -- controlled local Typesense URL
	rawResp, err := http.DefaultClient.Do(rawReq)
	require.NoError(t, err)
	rawDocBytes, err := io.ReadAll(rawResp.Body)
	_ = rawResp.Body.Close()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rawResp.StatusCode)
	require.NotContains(t, string(rawDocBytes), nikDigits)

	// Typesense search benchmark + cross-facility isolation
	start := time.Now()
	hitsF1, err := tsClient.SearchPatients(ctx, f1.FacilityID, rec1.NoRM)
	require.NoError(t, err)
	elapsed := time.Since(start)
	require.Less(t, elapsed, 250*time.Millisecond)
	require.Len(t, hitsF1, 1)

	hitsF2, err := tsClient.SearchPatients(ctx, f2.FacilityID, rec1.NoRM)
	require.NoError(t, err)
	require.Empty(t, hitsF2)

	// 2. Layer 1 Hard-Stop duplicate NIK blocks creation
	_, errDupNIK := svc.RegisterPatient(ctx, f1.FacilityID, actorID, empi.RegisterPatientRequest{
		NIK:       nikDigits[:4] + "-" + nikDigits[4:8] + "-" + nikDigits[8:12] + "-" + nikDigits[12:],
		FullName:  "Duplikat Siti",
		BirthDate: "1978-08-14",
		Sex:       "P",
	})
	require.ErrorIs(t, errDupNIK, empi.ErrDeterministicDuplicate)

	// 3. Layer 2 Probabilistic: >=85 blocked side-by-side, 65..84 creates steward queue row
	_, errHighMatch := svc.RegisterPatient(ctx, f1.FacilityID, actorID, empi.RegisterPatientRequest{
		PassportOrKITAS: "WNA-" + suf,
		FullName:        "Siti Aminah " + suf,
		BirthDate:       "1978-08-14",
		Sex:             "P",
		MotherName:      "Mariam",
		PhoneLast4:      "8812",
	})
	require.ErrorIs(t, errHighMatch, empi.ErrHighProbabilityDuplicate)

	recMidMatch, err := svc.RegisterPatient(ctx, f1.FacilityID, actorID, empi.RegisterPatientRequest{
		DinsosLetterRef: "DINSOS-" + suf,
		FullName:        "Siti Aminah " + suf,
		BirthDate:       "1978-08-14",
		Sex:             "P",
	})
	require.NoError(t, err)
	require.NotNil(t, recMidMatch.ReviewQueueID)

	// 4. Newborn registration + SKP 1/6 ZPL
	baby, err := svc.RegisterPatient(ctx, f1.FacilityID, actorID, empi.RegisterPatientRequest{
		IsNewborn:       true,
		MotherPatientID: rec1.PatientID,
		BirthDate:       "2026-12-13",
		Sex:             "L",
	})
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(baby.FullName, "By. Ny. "))
	zplOut, err := svc.BuildPatientWristbandZPL(ctx, f1.FacilityID, baby.PatientID)
	require.NoError(t, err)
	require.Contains(t, zplOut.ZPL, rec1.PatientID.String())

	// 5. Quick Mr. X registration + Merge/Unmerge governance & concurrent encounter guard
	mrx, err := svc.QuickRegisterMrX(ctx, f1.FacilityID, actorID, empi.QuickMrXRequest{
		EstimatedSex:        "P",
		DistinguishingMarks: "Bekas luka di lengan kiri, baju hijau IGD",
	})
	require.NoError(t, err)
	require.True(t, mrx.IsMrX)

	unitID := uuid.Must(uuid.NewV7())
	var encMrX, encRec1 uuid.UUID
	require.NoError(t, db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		qt := sqlcgen.New(tx)
		e1, eErr := qt.CreateEncounter(ctx, sqlcgen.CreateEncounterParams{
			FacilityID:     f1.FacilityID,
			PatientID:      mrx.PatientID,
			UnitID:         unitID,
			DpjpID:         actorID,
			EncounterClass: "IGD",
			EsiLevel:       pgtype.Int2{Int16: 1, Valid: true},
		})
		require.NoError(t, eErr)
		encMrX = e1.EncounterID

		e2, e2Err := qt.CreateEncounter(ctx, sqlcgen.CreateEncounterParams{
			FacilityID:     f1.FacilityID,
			PatientID:      rec1.PatientID,
			UnitID:         unitID,
			DpjpID:         actorID,
			EncounterClass: "RI",
		})
		require.NoError(t, e2Err)
		encRec1 = e2.EncounterID
		return nil
	}))

	// Non-EMPI_STEWARD blocked
	_, errNonSteward := svc.MergePatients(ctx, frontOfficePrincipal, mrx.PatientID, rec1.PatientID, "Identitas ternyata sama dengan pasien lama")
	require.ErrorIs(t, errNonSteward, empi.ErrEMPIForbidden)

	// Both have active encounters -> 409 CONCURRENT_ENCOUNTERS
	_, errConcurrent := svc.MergePatients(ctx, stewardPrincipal, mrx.PatientID, rec1.PatientID, "Identitas ternyata sama dengan pasien lama")
	require.ErrorIs(t, errConcurrent, empi.ErrConcurrentEncounters)

	// Complete encRec1 -> now merge succeeds cleanly!
	require.NoError(t, db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		_, uErr := sqlcgen.New(tx).UpdateEncounterBed(ctx, sqlcgen.UpdateEncounterBedParams{
			FacilityID:        f1.FacilityID,
			EncounterID:       encRec1,
			InDischargeLounge: false,
			Status:            "DISCHARGED",
		})
		return uErr
	}))

	merged, err := svc.MergePatients(ctx, stewardPrincipal, mrx.PatientID, rec1.PatientID, "Verifikasi sidik jari & keluarga cocok dengan Ny. Siti Aminah")
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{encMrX}, merged.ReassignedEncounterIDs)

	// Verify encounter now belongs to targetPatientID & merged MrX excluded from Typesense search
	require.NoError(t, db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID}, func(ctx context.Context, tx pgx.Tx) error {
		encRow, gErr := sqlcgen.New(tx).GetEncounterByID(ctx, sqlcgen.GetEncounterByIDParams{FacilityID: f1.FacilityID, EncounterID: encMrX})
		require.NoError(t, gErr)
		require.Equal(t, rec1.PatientID, encRow.PatientID)
		return nil
	}))

	mrxHitsAfterMerge, err := tsClient.SearchPatients(ctx, f1.FacilityID, mrx.NoRM)
	require.NoError(t, err)
	require.Empty(t, mrxHitsAfterMerge)
	for _, h := range mrxHitsAfterMerge {
		require.NotEqual(t, mrx.PatientID.String(), h.ID)
	}

	// Unmerge restores encounter losslessly back to mrx.PatientID!
	unmerged, err := svc.UnmergePatients(ctx, stewardPrincipal, mrx.PatientID, rec1.PatientID, "Hasil konfirmasi keluarga ternyata saudara kembar")
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{encMrX}, unmerged.ReassignedEncounterIDs)

	require.NoError(t, db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID}, func(ctx context.Context, tx pgx.Tx) error {
		encRow, gErr := sqlcgen.New(tx).GetEncounterByID(ctx, sqlcgen.GetEncounterByIDParams{FacilityID: f1.FacilityID, EncounterID: encMrX})
		require.NoError(t, gErr)
		require.Equal(t, mrx.PatientID, encRow.PatientID)
		return nil
	}))

	// Verify immutable lineage entries recorded both MERGE and UNMERGE
	if adminDSN := os.Getenv("SIMRS_TEST_PG_ADMIN_DSN"); adminDSN != "" {
		admPool, aErr := pgxpool.New(ctx, adminDSN)
		require.NoError(t, aErr)
		defer admPool.Close()

		var cnt int
		require.NoError(t, admPool.QueryRow(ctx, `SELECT count(*) FROM audit.empi_lineage WHERE facility_id = $1 AND source_patient_id = $2`, f1.FacilityID, mrx.PatientID).Scan(&cnt))
		require.Equal(t, 2, cnt)

		var rawJSON []byte
		require.NoError(t, admPool.QueryRow(ctx, `SELECT reassigned_encounter_ids FROM audit.empi_lineage WHERE lineage_id = $1`, merged.LineageID).Scan(&rawJSON))
		var ids []uuid.UUID
		require.NoError(t, json.Unmarshal(rawJSON, &ids))
		require.Equal(t, []uuid.UUID{encMrX}, ids)
	}
}

func build16DigitNIK(hexSuffix string) string {
	digits := make([]byte, 0, 16)
	digits = append(digits, []byte("32090101")...)
	for i := 0; i < len(hexSuffix) && len(digits) < 16; i++ {
		ch := hexSuffix[i]
		if ch >= '0' && ch <= '9' {
			digits = append(digits, ch)
		} else if ch >= 'a' && ch <= 'f' {
			digits = append(digits, '0'+(ch-'a'))
		}
	}
	for len(digits) < 16 {
		digits = append(digits, '7')
	}
	return string(digits)
}
