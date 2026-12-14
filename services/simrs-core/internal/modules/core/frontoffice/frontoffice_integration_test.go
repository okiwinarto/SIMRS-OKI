package frontoffice_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/antrol"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/beds"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/empi"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/frontoffice"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/iam"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

func TestFrontOfficeE2ELivePG18ValkeyAndTypesenseHTTPFlows(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 aktif")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, appDSN)
	require.NoError(t, err)
	defer pool.Close()

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]any{
				{
					"kid": "fo-rsa-1",
					"kty": "RSA",
					"alg": "RS256",
					"use": "sig",
					"n":   base64.RawURLEncoding.EncodeToString(rsaKey.N.Bytes()),
					"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaKey.E)).Bytes()),
				},
			},
		})
	}))
	defer jwksSrv.Close()

	provider, err := iam.NewJWKSKeyProvider(jwksSrv.URL, false)
	require.NoError(t, err)
	const issuer = "https://iam.internal.local/realms/rsd-sidawangi"
	const audience = "simrs-core-api"
	verifier, err := iam.NewOIDCVerifier(issuer, audience, provider)
	require.NoError(t, err)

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

	valkeyAddr := os.Getenv("SIMRS_TEST_VALKEY_ADDR")
	if valkeyAddr == "" {
		valkeyAddr = "127.0.0.1:16379"
	}
	locker, err := antrol.NewValkeySlotLocker(valkeyAddr, os.Getenv("SIMRS_TEST_VALKEY_PASSWORD"))
	require.NoError(t, err)
	defer locker.Close()

	q := sqlcgen.New(pool)
	suf := uuid.Must(uuid.NewV7()).String()[28:36]
	fac, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3261" + suf,
		CodeBpjsPpk:  "0161" + suf,
		Name:         "RSD Sidawangi FO HTTP Uji",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	otherFac, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3262" + suf,
		CodeBpjsPpk:  "0162" + suf,
		Name:         "RSUD Lain FO BOLA",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	violLogger := iam.NewPGViolationLogger(pool)
	baseClock := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)

	router := chi.NewRouter()
	frontoffice.MountRoutes(router, frontoffice.RouterConfig{
		Verifier:        verifier,
		PDP:             iam.NewLocalPolicyEngine(),
		ViolationLogger: violLogger,
		EMPI:            empi.NewService(pool, cipher, tsClient),
		Antrol:          antrol.NewService(pool, locker).WithClock(func() time.Time { return baseClock }),
		Beds:            beds.NewBedService(pool).WithClock(func() time.Time { return baseClock }),
		Consents:        beds.NewConsentService(pool).WithClock(func() time.Time { return baseClock }),
		Now:             func() time.Time { return baseClock },
	})

	signToken := func(actor uuid.UUID, roles []string) string {
		claims := jwt.MapClaims{
			"iss":             issuer,
			"aud":             audience,
			"sub":             actor.String(),
			"practitioner_id": actor.String(),
			"facility_ids":    []string{fac.FacilityID.String()},
			"roles":           roles,
			"ds4p_clearances": []string{"N", "R"},
			"exp":             time.Now().UTC().Add(15 * time.Minute).Unix(),
			"iat":             time.Now().UTC().Unix(),
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["kid"] = "fo-rsa-1"
		signed, sErr := tok.SignedString(rsaKey)
		require.NoError(t, sErr)
		return signed
	}

	doJSON := func(method, path, token string, facID, ctxPatient uuid.UUID, idempKey string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			require.NoError(t, json.NewEncoder(&buf).Encode(body))
		}
		req := httptest.NewRequest(method, path, &buf)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("X-Facility-Id", facID.String())
		if ctxPatient != uuid.Nil {
			req.Header.Set("X-Context-Patient-Id", ctxPatient.String())
		}
		if idempKey != "" {
			req.Header.Set("Idempotency-Key", idempKey)
		}
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	frontOfficeTok := signToken(uuid.Must(uuid.NewV7()), []string{"FRONT_OFFICE"})
	stewardTok := signToken(uuid.Must(uuid.NewV7()), []string{"EMPI_STEWARD"})
	coderTok := signToken(uuid.Must(uuid.NewV7()), []string{"READ_ONLY_CLAIM_EVIDENCE"})
	ppiTok := signToken(uuid.Must(uuid.NewV7()), []string{"KOMITE_PPI"})
	yanmedTok := signToken(uuid.Must(uuid.NewV7()), []string{"KABID_YANMED"})
	nurseTok := signToken(uuid.Must(uuid.NewV7()), []string{"PERAWAT"})

	// 1. Unauthenticated -> 401 & cross-facility BOLA -> 403
	require.Equal(t, http.StatusUnauthorized, doJSON(http.MethodGet, "/api/v1/beds/kris-dashboard", "", fac.FacilityID, uuid.Nil, "", nil).Code)
	require.Equal(t, http.StatusForbidden, doJSON(http.MethodGet, "/api/v1/beds/kris-dashboard", frontOfficeTok, otherFac.FacilityID, uuid.Nil, "", nil).Code)

	// 2. READ_ONLY_CLAIM_EVIDENCE can read KRIS dashboard (200) but cannot mutate or request wristband ZPL (403, I7)
	require.Equal(t, http.StatusOK, doJSON(http.MethodGet, "/api/v1/beds/kris-dashboard", coderTok, fac.FacilityID, uuid.Nil, "", nil).Code)
	require.Equal(t, http.StatusForbidden, doJSON(http.MethodPost, "/api/v1/patients", coderTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"passport_or_kitas": "PASS-CODER",
		"full_name":         "Percobaan Mutasi Koder",
		"birth_date":        "1990-01-01",
		"sex":               "L",
	}).Code)

	// 3. Register patient + Quick Mr. X + EMPI Match + Steward-only Merge & Unmerge + ZPL
	nikDigits := build16DigitNIK(suf)
	recPat := doJSON(http.MethodPost, "/api/v1/patients", frontOfficeTok, fac.FacilityID, uuid.Nil, uuid.Must(uuid.NewV7()).String(), map[string]any{
		"nik":        nikDigits,
		"full_name":  "Tn. HTTP Integrasi " + suf,
		"birth_date": "1986-04-20",
		"sex":        "L",
	})
	require.Equal(t, http.StatusCreated, recPat.Code)
	var pat empi.PatientRecord
	require.NoError(t, json.Unmarshal(recPat.Body.Bytes(), &pat))

	recMatch := doJSON(http.MethodPost, "/api/v1/patients/empi-match", frontOfficeTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"nik": nikDigits,
	})
	require.Equal(t, http.StatusOK, recMatch.Code)
	var matchResp empi.MatchResponse
	require.NoError(t, json.Unmarshal(recMatch.Body.Bytes(), &matchResp))
	require.Equal(t, empi.OutcomeHardStopDeterministic, matchResp.Outcome)

	recMrX := doJSON(http.MethodPost, "/api/v1/patients/quick-mr-x", frontOfficeTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"estimated_sex":       "L",
		"distinguishing_marks": "Jaket biru IGD HTTP",
	})
	require.Equal(t, http.StatusCreated, recMrX.Code)
	var mrx empi.PatientRecord
	require.NoError(t, json.Unmarshal(recMrX.Body.Bytes(), &mrx))

	// FRONT_OFFICE denied merge (403); EMPI_STEWARD allowed (200) -> unmerge (200)
	require.Equal(t, http.StatusForbidden, doJSON(http.MethodPost, "/api/v1/patients/merge", frontOfficeTok, fac.FacilityID, mrx.PatientID, "", map[string]any{
		"source_patient_id": mrx.PatientID,
		"target_patient_id": pat.PatientID,
		"reason":            "Percobaan merge oleh front office non steward",
	}).Code)
	require.Equal(t, http.StatusOK, doJSON(http.MethodPost, "/api/v1/patients/merge", stewardTok, fac.FacilityID, mrx.PatientID, "", map[string]any{
		"source_patient_id": mrx.PatientID,
		"target_patient_id": pat.PatientID,
		"reason":            "Steward EMPI memvalidasi identitas kembar identik",
	}).Code)
	require.Equal(t, http.StatusOK, doJSON(http.MethodPost, "/api/v1/patients/unmerge", stewardTok, fac.FacilityID, mrx.PatientID, "", map[string]any{
		"source_patient_id": mrx.PatientID,
		"target_patient_id": pat.PatientID,
		"reason":            "Konfirmasi ulang menunjukkan pasien berbeda",
	}).Code)

	// Duplicate NIK -> 409 Problem Details must carry non-NIK candidate violations (Minor 5)
	recDup := doJSON(http.MethodPost, "/api/v1/patients", frontOfficeTok, fac.FacilityID, uuid.Nil, uuid.Must(uuid.NewV7()).String(), map[string]any{
		"nik":        nikDigits,
		"full_name":  "Tn. HTTP Integrasi " + suf,
		"birth_date": "1986-04-20",
		"sex":        "L",
	})
	require.Equal(t, http.StatusConflict, recDup.Code)
	require.Contains(t, recDup.Body.String(), "candidate_patient_id")
	require.NotContains(t, recDup.Body.String(), nikDigits)

	// ZPL wristband respects X-Context-Patient-Id 409 mismatch guard AND denies READ_ONLY_CLAIM_EVIDENCE (403)!
	require.Equal(t, http.StatusForbidden, doJSON(http.MethodPost, "/api/v1/patients/"+pat.PatientID.String()+"/wristband-zpl", coderTok, fac.FacilityID, pat.PatientID, "", nil).Code)
	require.Equal(t, http.StatusConflict, doJSON(http.MethodPost, "/api/v1/patients/"+pat.PatientID.String()+"/wristband-zpl", frontOfficeTok, fac.FacilityID, mrx.PatientID, "", nil).Code)
	require.Equal(t, http.StatusOK, doJSON(http.MethodPost, "/api/v1/patients/"+pat.PatientID.String()+"/wristband-zpl", frontOfficeTok, fac.FacilityID, pat.PatientID, "", nil).Code)

	// 4. Create Schedule + Omnichannel Check-in (no prescription) + Antrol Task 1..5 + mandatory X-Context-Patient-Id
	// Missing X-Context-Patient-Id on check-in fails closed with 409 (I1)
	require.Equal(t, http.StatusConflict, doJSON(http.MethodPost, "/api/v1/encounters/checkin", frontOfficeTok, fac.FacilityID, uuid.Nil, uuid.Must(uuid.NewV7()).String(), map[string]any{
		"slot_id":          uuid.Must(uuid.NewV7()),
		"patient_id":       pat.PatientID,
		"encounter_class":  "RI",
		"channel":          "APM_KIOSK",
		"has_prescription": false,
		"biometric_method": "FRISTA",
	}).Code)

	recSlot := doJSON(http.MethodPost, "/api/v1/front-office/schedules", frontOfficeTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"poly_code":     "PARU",
		"doctor_id":     uuid.Must(uuid.NewV7()),
		"schedule_date": "2026-12-13",
		"session_code":  "PAGI-" + suf,
		"quota_total":   5,
	})
	require.Equal(t, http.StatusCreated, recSlot.Code)
	var slotRow sqlcgen.CoreDoctorScheduleSlot
	require.NoError(t, json.Unmarshal(recSlot.Body.Bytes(), &slotRow))

	noRx := false
	recCheckin := doJSON(http.MethodPost, "/api/v1/encounters/checkin", frontOfficeTok, fac.FacilityID, pat.PatientID, uuid.Must(uuid.NewV7()).String(), map[string]any{
		"slot_id":          slotRow.SlotID,
		"patient_id":       pat.PatientID,
		"encounter_class":  "RI",
		"channel":          "APM_KIOSK",
		"has_prescription": noRx,
		"biometric_method": "FRISTA",
	})
	require.Equal(t, http.StatusCreated, recCheckin.Code)
	var booking antrol.BookingResult
	require.NoError(t, json.Unmarshal(recCheckin.Body.Bytes(), &booking))

	// Out-of-window future Antrol timestamp rejected with 422 (Minor 3)
	require.Equal(t, http.StatusUnprocessableEntity, doJSON(http.MethodPost, "/api/v1/front-office/antrol/"+booking.KodeBooking+"/tasks", frontOfficeTok, fac.FacilityID, pat.PatientID, "", map[string]any{
		"task_id":     2,
		"occurred_at": baseClock.Add(30 * time.Minute).Format(time.RFC3339),
	}).Code)

	// Missing X-Context-Patient-Id on Antrol task update rejected with 409 (I1)
	require.Equal(t, http.StatusConflict, doJSON(http.MethodPost, "/api/v1/front-office/antrol/"+booking.KodeBooking+"/tasks", frontOfficeTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"task_id":     2,
		"occurred_at": baseClock.Add(time.Second).Format(time.RFC3339),
	}).Code)

	for step := int16(2); step <= 5; step++ {
		recTask := doJSON(http.MethodPost, "/api/v1/front-office/antrol/"+booking.KodeBooking+"/tasks", frontOfficeTok, fac.FacilityID, pat.PatientID, "", map[string]any{
			"task_id":     step,
			"occurred_at": baseClock.Add(time.Duration(step) * time.Second).Format(time.RFC3339),
		})
		require.Equal(t, http.StatusOK, recTask.Code)
	}

	// 5. KRIS rooms (KOMITE_PPI/KABID_YANMED only — FRONT_OFFICE denied 403 I7) + General Consent + Bed Allocation + Surge HTTP + Discharge Lounge
	require.Equal(t, http.StatusForbidden, doJSON(http.MethodPost, "/api/v1/beds/rooms", frontOfficeTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"ward_code": "ANGGREK", "room_code": "DENY", "max_beds": 2, "cohort_policy": "GENERAL",
	}).Code)

	recRoomKRIS := doJSON(http.MethodPost, "/api/v1/beds/rooms", yanmedTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"ward_code":     "ANGGREK",
		"room_code":     "KRIS-" + suf,
		"max_beds":      2,
		"cohort_policy": "GENERAL",
	})
	require.Equal(t, http.StatusCreated, recRoomKRIS.Code)
	var roomKRIS sqlcgen.CoreBedRoom
	require.NoError(t, json.Unmarshal(recRoomKRIS.Body.Bytes(), &roomKRIS))

	recBedKRIS := doJSON(http.MethodPost, "/api/v1/beds", yanmedTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"room_id":  roomKRIS.RoomID,
		"bed_code": "A1-" + suf,
	})
	require.Equal(t, http.StatusCreated, recBedKRIS.Code)
	var bedKRIS sqlcgen.CoreLocationsBed
	require.NoError(t, json.Unmarshal(recBedKRIS.Body.Bytes(), &bedKRIS))

	recRoomTBRO := doJSON(http.MethodPost, "/api/v1/beds/rooms", ppiTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"ward_code":          "PAGODA",
		"room_code":          "TBRO-" + suf,
		"max_beds":           1,
		"is_kris_exempt":     true,
		"kris_exempt_reason": "NEG_PRESSURE_ISOLATION",
		"cohort_policy":      "TB_RO_COHORT",
	})
	require.Equal(t, http.StatusCreated, recRoomTBRO.Code)
	var roomTBRO sqlcgen.CoreBedRoom
	require.NoError(t, json.Unmarshal(recRoomTBRO.Body.Bytes(), &roomTBRO))

	recBedTBRO := doJSON(http.MethodPost, "/api/v1/beds", ppiTok, fac.FacilityID, uuid.Nil, "", map[string]any{
		"room_id":  roomTBRO.RoomID,
		"bed_code": "T1-" + suf,
	})
	require.Equal(t, http.StatusCreated, recBedTBRO.Code)
	var bedTBRO sqlcgen.CoreLocationsBed
	require.NoError(t, json.Unmarshal(recBedTBRO.Body.Bytes(), &bedTBRO))

	// Signed Digital PDF/A-3 General Consent
	recConsent := doJSON(http.MethodPost, "/api/v1/patients/"+pat.PatientID.String()+"/general-consent", frontOfficeTok, fac.FacilityID, pat.PatientID, "", map[string]any{
		"consent_mode":              "SIGNED_DIGITAL",
		"encounter_id":              booking.EncounterID,
		"signer_name":               pat.FullName,
		"signer_relation":           "SELF",
		"signature_payload":         "sig-http-01",
		"pdp_clause_accepted":       true,
		"satusehat_clause_accepted": true,
	})
	require.Equal(t, http.StatusCreated, recConsent.Code)

	// Non-TB patient in TB-RO room -> 409 Conflict with safe alternative in Problem Details
	recCohortBlock := doJSON(http.MethodPost, "/api/v1/beds/allocate", frontOfficeTok, fac.FacilityID, pat.PatientID, "", map[string]any{
		"patient_id":   pat.PatientID,
		"encounter_id": booking.EncounterID,
		"bed_id":       bedTBRO.BedID,
	})
	require.Equal(t, http.StatusConflict, recCohortBlock.Code)
	require.Contains(t, recCohortBlock.Body.String(), "SAFE_ALTERNATIVE")

	// Allocate into safe KRIS bed -> 201 Created, then Discharge Lounge -> 200 OK
	require.Equal(t, http.StatusCreated, doJSON(http.MethodPost, "/api/v1/beds/allocate", frontOfficeTok, fac.FacilityID, pat.PatientID, "", map[string]any{
		"patient_id":   pat.PatientID,
		"encounter_id": booking.EncounterID,
		"bed_id":       bedKRIS.BedID,
	}).Code)

	// Missing X-Context-Patient-Id on discharge-lounge -> 409 (I1); valid context -> 200 OK
	require.Equal(t, http.StatusConflict, doJSON(http.MethodPost, "/api/v1/beds/"+bedKRIS.BedID.String()+"/discharge-lounge", frontOfficeTok, fac.FacilityID, uuid.Nil, "", nil).Code)
	require.Equal(t, http.StatusOK, doJSON(http.MethodPost, "/api/v1/beds/"+bedKRIS.BedID.String()+"/discharge-lounge", frontOfficeTok, fac.FacilityID, pat.PatientID, "", nil).Code)

	// bed_ready denied for FRONT_OFFICE (403) and allowed for PERAWAT (200) (I7)
	require.Equal(t, http.StatusForbidden, doJSON(http.MethodPost, "/api/v1/beds/"+bedKRIS.BedID.String()+"/ready", frontOfficeTok, fac.FacilityID, uuid.Nil, "", nil).Code)
	require.Equal(t, http.StatusOK, doJSON(http.MethodPost, "/api/v1/beds/"+bedKRIS.BedID.String()+"/ready", nurseTok, fac.FacilityID, uuid.Nil, "", nil).Code)
}

func build16DigitNIK(hexSuffix string) string {
	digits := make([]byte, 0, 16)
	digits = append(digits, []byte("32090202")...)
	for i := 0; i < len(hexSuffix) && len(digits) < 16; i++ {
		ch := hexSuffix[i]
		if ch >= '0' && ch <= '9' {
			digits = append(digits, ch)
		} else if ch >= 'a' && ch <= 'f' {
			digits = append(digits, '0'+(ch-'a'))
		}
	}
	for len(digits) < 16 {
		digits = append(digits, '5')
	}
	return string(digits)
}
