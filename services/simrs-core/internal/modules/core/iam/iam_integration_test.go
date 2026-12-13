package iam_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/iam"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
)

func TestIAMEndToEndLivePG18HTTPFlows(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 / Docker Desktop aktif")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, appDSN)
	require.NoError(t, err)
	defer pool.Close()

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	jwksSrv := startMockJWKSServer(t, "rsa-1", &rsaKey.PublicKey, "ec-1", &ecKey.PublicKey)
	provider, err := iam.NewJWKSKeyProvider(jwksSrv.URL, false)
	require.NoError(t, err)

	const issuer = "https://iam.internal.local/realms/rsd-sidawangi"
	const audience = "simrs-core-api"
	verifier := iam.NewOIDCVerifier(issuer, audience, provider)

	q := sqlcgen.New(pool)
	s1 := uuid.Must(uuid.NewV7()).String()[28:36]
	s2 := uuid.Must(uuid.NewV7()).String()[28:36]

	f1, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3215" + s1,
		CodeBpjsPpk:  "0115" + s1,
		Name:         "RSUD Sidawangi Live IAM",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	fOther, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3216" + s2,
		CodeBpjsPpk:  "0116" + s2,
		Name:         "RSUD Pembanding BOLA",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	unitIGD := uuid.Must(uuid.NewV7())
	unitPoli := uuid.Must(uuid.NewV7())
	dpjpID := uuid.Must(uuid.NewV7())
	expiredDocID := uuid.Must(uuid.NewV7())
	coderID := uuid.Must(uuid.NewV7())
	dpoID := uuid.Must(uuid.NewV7())
	patientA := uuid.Must(uuid.NewV7())
	patientB := uuid.Must(uuid.NewV7())
	direkturID := uuid.Must(uuid.NewV7())

	baseNow := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	currentNow := baseNow

	// Seed credentials in F1
	err = db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID, ActorID: dpjpID}, func(ctx context.Context, tx pgx.Tx) error {
		qt := q.WithTx(tx)
		_, e1 := qt.UpsertPractitionerCredential(ctx, sqlcgen.UpsertPractitionerCredentialParams{
			FacilityID:     f1.FacilityID,
			PractitionerID: dpjpID,
			StrNumber:      "STR-DPJP-01",
			SipNumber:      "SIP-DPJP-01",
			SipValidUntil:  pgtype.Date{Time: baseNow.AddDate(1, 0, 0), Valid: true},
			IsRadiatorPpr:  false,
			IsActive:       true,
		})
		require.NoError(t, e1)

		_, e2 := qt.UpsertPractitionerCredential(ctx, sqlcgen.UpsertPractitionerCredentialParams{
			FacilityID:     f1.FacilityID,
			PractitionerID: expiredDocID,
			StrNumber:      "STR-EXP-01",
			SipNumber:      "SIP-EXP-01",
			SipValidUntil:  pgtype.Date{Time: baseNow.AddDate(0, 0, -2), Valid: true},
			IsRadiatorPpr:  false,
			IsActive:       true,
		})
		return e2
	})
	require.NoError(t, err)

	violLogger := iam.NewPGViolationLogger(pool)
	credGate := iam.NewCredentialGate(iam.NewPGCredentialStore(pool), violLogger)
	pdp := iam.NewLocalPolicyEngine()
	btgSvc := iam.NewBTGService(pool, pdp, violLogger)

	router := chi.NewRouter()
	router.Use(httpplatform.PatientContextGuard())
	iam.MountRoutes(router, iam.RouterConfig{
		Verifier:        verifier,
		PDP:             pdp,
		CredGate:        credGate,
		BTG:             btgSvc,
		ViolationLogger: violLogger,
		Now:             func() time.Time { return currentNow },
	})

	signToken := func(actor uuid.UUID, roles []string, units []uuid.UUID, clearances []string, stepUp bool, authOffset time.Duration, expired bool) string {
		exp := time.Now().UTC().Add(10 * time.Minute)
		if expired {
			exp = time.Now().UTC().Add(-2 * time.Minute)
		}
		claims := jwt.MapClaims{
			"iss":             issuer,
			"aud":             audience,
			"sub":             actor.String(),
			"practitioner_id": actor.String(),
			"facility_ids":    []string{f1.FacilityID.String()},
			"unit_ids":        uuidSliceToStrings(units),
			"roles":           roles,
			"ds4p_clearances": clearances,
			"exp":             exp.Unix(),
			"iat":             time.Now().UTC().Unix(),
		}
		if stepUp {
			claims["acr"] = iam.StepUpACR
			claims["amr"] = []string{"hwk", "pin"}
			claims["auth_time"] = currentNow.Add(authOffset).Unix()
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["kid"] = "rsa-1"
		signed, sErr := tok.SignedString(rsaKey)
		require.NoError(t, sErr)
		return signed
	}

	doReq := func(method, path, token string, facID uuid.UUID, patientHdr uuid.UUID, btgHdr string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			require.NoError(t, json.NewEncoder(&buf).Encode(body))
		}
		req := httptest.NewRequest(method, path, &buf)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("X-Facility-Id", facID.String())
		if patientHdr != uuid.Nil {
			req.Header.Set("X-Context-Patient-Id", patientHdr.String())
		}
		if btgHdr != "" {
			req.Header.Set("X-BTG-Grant-Id", btgHdr)
		}
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// 1. Expired JWT -> 401
	expiredTok := signToken(dpjpID, []string{"DPJP"}, []uuid.UUID{unitIGD}, []string{"N"}, false, 0, true)
	rec401 := doReq(http.MethodGet, "/api/v1/iam/me", expiredTok, f1.FacilityID, uuid.Nil, "", nil)
	require.Equal(t, http.StatusUnauthorized, rec401.Code)

	// 2. Cross-facility BOLA -> 403
	dpjpTok := signToken(dpjpID, []string{"DPJP"}, []uuid.UUID{unitIGD}, []string{"N"}, false, 0, false)
	recBOLA := doReq(http.MethodGet, "/api/v1/iam/me", dpjpTok, fOther.FacilityID, uuid.Nil, "", nil)
	require.Equal(t, http.StatusForbidden, recBOLA.Code)

	// 3. Non-care-team & DS4P R/V -> 403
	recOutUnit := doReq(http.MethodGet, "/api/v1/clinical/patients/"+patientA.String()+"/records?unit_id="+unitPoli.String()+"&sensitivity=N", dpjpTok, f1.FacilityID, uuid.Nil, "", nil)
	require.Equal(t, http.StatusForbidden, recOutUnit.Code)

	recDS4P := doReq(http.MethodGet, "/api/v1/clinical/patients/"+patientA.String()+"/records?unit_id="+unitIGD.String()+"&sensitivity=V", dpjpTok, f1.FacilityID, uuid.Nil, "", nil)
	require.Equal(t, http.StatusForbidden, recDS4P.Code)

	// 4. READ_ONLY_CLAIM_EVIDENCE: read R allowed (200), clinical order denied (403)
	coderTok := signToken(coderID, []string{"READ_ONLY_CLAIM_EVIDENCE"}, nil, []string{"N", "R"}, false, 0, false)
	recCoderRead := doReq(http.MethodGet, "/api/v1/clinical/patients/"+patientA.String()+"/records?unit_id="+unitPoli.String()+"&sensitivity=R", coderTok, f1.FacilityID, uuid.Nil, "", nil)
	require.Equal(t, http.StatusOK, recCoderRead.Code)

	recCoderWrite := doReq(http.MethodPost, "/api/v1/clinical/patients/"+patientA.String()+"/orders", coderTok, f1.FacilityID, patientA, "", map[string]any{
		"unit_id": unitPoli, "sensitivity": "N", "summary": "Percobaan mutasi order oleh koder",
	})
	require.Equal(t, http.StatusForbidden, recCoderWrite.Code)

	// 5. Credential Gate: Expired SIP blocks order (403), then Direktur grace period unlocks (201)
	expTok := signToken(expiredDocID, []string{"DPJP"}, []uuid.UUID{unitIGD}, []string{"N"}, false, 0, false)
	recExpOrder := doReq(http.MethodPost, "/api/v1/clinical/patients/"+patientA.String()+"/orders", expTok, f1.FacilityID, patientA, "", map[string]any{
		"unit_id": unitIGD, "sensitivity": "N", "action_kind": "PRESCRIBE_NARCOTIC", "summary": "Morfin 2mg IV",
	})
	require.Equal(t, http.StatusForbidden, recExpOrder.Code)

	err = db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: f1.FacilityID, ActorID: direkturID}, func(ctx context.Context, tx pgx.Tx) error {
		_, uErr := q.WithTx(tx).UpsertPractitionerCredential(ctx, sqlcgen.UpsertPractitionerCredentialParams{
			FacilityID:       f1.FacilityID,
			PractitionerID:   expiredDocID,
			StrNumber:        "STR-EXP-01",
			SipNumber:        "SIP-EXP-01",
			SipValidUntil:    pgtype.Date{Time: baseNow.AddDate(0, 0, -2), Valid: true},
			GracePeriodUntil: pgtype.Date{Time: baseNow.AddDate(0, 0, 7), Valid: true},
			GraceApprovedBy:  uuid.NullUUID{UUID: direkturID, Valid: true},
			IsActive:         true,
		})
		return uErr
	})
	require.NoError(t, err)

	recGraceOrder := doReq(http.MethodPost, "/api/v1/clinical/patients/"+patientA.String()+"/orders", expTok, f1.FacilityID, patientA, "", map[string]any{
		"unit_id": unitIGD, "sensitivity": "N", "action_kind": "PRESCRIBE_NARCOTIC", "summary": "Morfin 2mg IV",
	})
	require.Equal(t, http.StatusCreated, recGraceOrder.Code)

	// 6. Break-the-Glass full lifecycle:
	// 6a. Without Step-Up MFA -> 403
	recBTGNoStep := doReq(http.MethodPost, "/api/v1/iam/break-the-glass", dpjpTok, f1.FacilityID, patientA, "", map[string]any{
		"patient_id":       patientA,
		"reason_code":      "CODE_BLUE",
		"reason_detail":    "Pasien henti napas di ruang Poli Paru butuh resusitasi.",
		"duration_minutes": 30,
	})
	require.Equal(t, http.StatusForbidden, recBTGNoStep.Code)

	// 6b. With FIDO2 Step-Up but invalid duration (15 min < 30) -> 400
	stepUpTok := signToken(dpjpID, []string{"DPJP"}, []uuid.UUID{unitIGD}, []string{"N"}, true, -1*time.Minute, false)
	recBTGBadDur := doReq(http.MethodPost, "/api/v1/iam/break-the-glass", stepUpTok, f1.FacilityID, patientA, "", map[string]any{
		"patient_id":       patientA,
		"reason_code":      "CODE_BLUE",
		"reason_detail":    "Pasien henti napas di ruang Poli Paru butuh resusitasi.",
		"duration_minutes": 15,
	})
	require.Equal(t, http.StatusBadRequest, recBTGBadDur.Code)

	// 6c. Valid Step-Up BTG -> 201 + outbox DPO alert + unlocks patientA DS4P V, stays 403 on patientB, expires after 31m
	recBTGOK := doReq(http.MethodPost, "/api/v1/iam/break-the-glass", stepUpTok, f1.FacilityID, patientA, "", map[string]any{
		"patient_id":       patientA,
		"reason_code":      "CODE_BLUE",
		"reason_detail":    "Code Blue di lantai 2 membutuhkan akses riwayat alergi dan status HIV/OAT pasien segera.",
		"duration_minutes": 30,
	})
	require.Equal(t, http.StatusCreated, recBTGOK.Code)

	var btgResp iam.BTGActivateResult
	require.NoError(t, json.Unmarshal(recBTGOK.Body.Bytes(), &btgResp))
	require.NotEqual(t, uuid.Nil, btgResp.BTGID)
	require.NotEqual(t, uuid.Nil, btgResp.DPOAlertEventID)

	// Verify outbox alert row & security violation rows in live PostgreSQL 18
	if adminDSN := os.Getenv("SIMRS_TEST_PG_ADMIN_DSN"); adminDSN != "" {
		adminPool, admErr := pgxpool.New(ctx, adminDSN)
		require.NoError(t, admErr)
		defer adminPool.Close()

		var eventType string
		require.NoError(t, adminPool.QueryRow(ctx, `SELECT event_type FROM interop_outbox.outbox_events WHERE event_id = $1`, btgResp.DPOAlertEventID).Scan(&eventType))
		require.Equal(t, "security.btg.activated", eventType)

		var violCount int
		require.NoError(t, adminPool.QueryRow(ctx, `SELECT count(*) FROM audit.security_violations WHERE facility_id = $1`, f1.FacilityID).Scan(&violCount))
		require.GreaterOrEqual(t, violCount, 3)
	}

	// Unlocks patientA V segment on non-care unit
	recPatABTG := doReq(http.MethodGet, "/api/v1/clinical/patients/"+patientA.String()+"/records?unit_id="+unitPoli.String()+"&sensitivity=V", dpjpTok, f1.FacilityID, uuid.Nil, btgResp.BTGID.String(), nil)
	require.Equal(t, http.StatusOK, recPatABTG.Code)

	// Remains blocked on patientB!
	recPatBBTG := doReq(http.MethodGet, "/api/v1/clinical/patients/"+patientB.String()+"/records?unit_id="+unitPoli.String()+"&sensitivity=V", dpjpTok, f1.FacilityID, uuid.Nil, btgResp.BTGID.String(), nil)
	require.Equal(t, http.StatusForbidden, recPatBBTG.Code)

	// Advance clock 31 minutes -> BTG TTL expired -> 403!
	currentNow = baseNow.Add(31 * time.Minute)
	recExpiredBTG := doReq(http.MethodGet, "/api/v1/clinical/patients/"+patientA.String()+"/records?unit_id="+unitPoli.String()+"&sensitivity=V", dpjpTok, f1.FacilityID, uuid.Nil, btgResp.BTGID.String(), nil)
	require.Equal(t, http.StatusForbidden, recExpiredBTG.Code)

	// Verify DPO_PPDP review & revoke succeeds cleanly
	currentNow = baseNow
	dpoPrincipal := &iam.Principal{
		ActorID:          dpoID,
		FacilityIDs:      []uuid.UUID{f1.FacilityID},
		ActiveFacilityID: f1.FacilityID,
		Roles:            []string{"DPO_PPDP"},
	}
	require.NoError(t, btgSvc.RecordDPOReview(ctx, dpoPrincipal, btgResp.BTGID, "JUSTIFIED", "Verifikasi rekaman Code Blue valid < 24 jam."))
	require.NoError(t, btgSvc.RevokeGrant(ctx, dpoPrincipal, btgResp.BTGID, "Penanganan kegawatdaruratan selesai."))
}

func uuidSliceToStrings(ids []uuid.UUID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}
