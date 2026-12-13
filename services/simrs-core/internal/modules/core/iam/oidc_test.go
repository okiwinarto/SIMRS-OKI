package iam_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/iam"
)

type spyViolationLogger struct {
	mu     sync.Mutex
	events []iam.SecurityViolationRecord
}

func (s *spyViolationLogger) LogViolation(_ context.Context, rec iam.SecurityViolationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, rec)
	return nil
}

func startMockJWKSServer(t *testing.T, rsaKid string, rsaPub *rsa.PublicKey, ecKid string, ecPub *ecdsa.PublicKey) *httptest.Server {
	t.Helper()
	ecRaw, err := ecPub.Bytes()
	require.NoError(t, err)
	coordLen := (len(ecRaw) - 1) / 2
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys := []map[string]any{
			{
				"kid": rsaKid,
				"kty": "RSA",
				"alg": "RS256",
				"use": "sig",
				"n":   base64.RawURLEncoding.EncodeToString(rsaPub.N.Bytes()),
				"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaPub.E)).Bytes()),
			},
			{
				"kid": ecKid,
				"kty": "EC",
				"alg": "ES256",
				"use": "sig",
				"crv": "P-256",
				"x":   base64.RawURLEncoding.EncodeToString(ecRaw[1 : 1+coordLen]),
				"y":   base64.RawURLEncoding.EncodeToString(ecRaw[1+coordLen:]),
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": keys})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestOIDCVerifierRS256ES256AndRejectsAlgConfusion(t *testing.T) {
	t.Parallel()

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	jwksSrv := startMockJWKSServer(t, "rsa-1", &rsaKey.PublicKey, "ec-1", &ecKey.PublicKey)
	provider, err := iam.NewJWKSKeyProvider(jwksSrv.URL, false)
	require.NoError(t, err)

	issuer := "https://iam.internal.local/realms/rsd-sidawangi"
	aud := "simrs-core-api"
	verifier := iam.NewOIDCVerifier(issuer, aud, provider)

	facID := uuid.Must(uuid.NewV7())
	actorID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())
	now := time.Now().UTC()

	claims := jwt.MapClaims{
		"iss":             issuer,
		"aud":             aud,
		"sub":             actorID.String(),
		"practitioner_id": actorID.String(),
		"facility_ids":    []string{facID.String()},
		"unit_ids":        []string{unitID.String()},
		"realm_access":    map[string]any{"roles": []string{"DPJP"}},
		"ds4p_clearances": []string{"N", "R"},
		"acr":             iam.StepUpACR,
		"amr":             []string{"hwk", "pin"},
		"auth_time":       now.Add(-1 * time.Minute).Unix(),
		"exp":             now.Add(5 * time.Minute).Unix(),
		"iat":             now.Unix(),
		"jti":             uuid.Must(uuid.NewV7()).String(),
	}

	// 1) Valid RS256 token succeeds
	tokRSA := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tokRSA.Header["kid"] = "rsa-1"
	signedRSA, err := tokRSA.SignedString(rsaKey)
	require.NoError(t, err)

	pRSA, err := verifier.VerifyToken(context.Background(), signedRSA)
	require.NoError(t, err)
	require.Equal(t, actorID, pRSA.ActorID)
	require.True(t, pRSA.HasRole("DPJP"))
	require.True(t, pRSA.HasFacility(facID))
	require.True(t, pRSA.HasDS4PClearance("R"))

	// 2) Valid ES256 token succeeds
	tokEC := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	tokEC.Header["kid"] = "ec-1"
	signedEC, err := tokEC.SignedString(ecKey)
	require.NoError(t, err)
	_, err = verifier.VerifyToken(context.Background(), signedEC)
	require.NoError(t, err)

	// 3) alg=none and HS256 algorithm confusion MUST fail
	tokNone := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	signedNone, err := tokNone.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)
	_, err = verifier.VerifyToken(context.Background(), signedNone)
	require.Error(t, err)

	tokHS := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedHS, err := tokHS.SignedString([]byte("arbitrary-hmac-secret-attempt"))
	require.NoError(t, err)
	_, err = verifier.VerifyToken(context.Background(), signedHS)
	require.Error(t, err)
}

func TestOIDCMiddlewareBlocksMissingAuthAndCrossFacilityBOLA(t *testing.T) {
	t.Parallel()

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	jwksSrv := startMockJWKSServer(t, "rsa-1", &rsaKey.PublicKey, "ec-1", &ecKey.PublicKey)
	provider, err := iam.NewJWKSKeyProvider(jwksSrv.URL, false)
	require.NoError(t, err)

	issuer := "https://iam.internal.local/realms/rsd-sidawangi"
	aud := "simrs-core-api"
	verifier := iam.NewOIDCVerifier(issuer, aud, provider)
	spyLog := &spyViolationLogger{}

	facAllowed := uuid.Must(uuid.NewV7())
	facOther := uuid.Must(uuid.NewV7())
	actorID := uuid.Must(uuid.NewV7())
	now := time.Now().UTC()

	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss":          issuer,
		"aud":          aud,
		"sub":          actorID.String(),
		"facility_ids": []string{facAllowed.String()},
		"roles":        []string{"DPJP"},
		"exp":          now.Add(5 * time.Minute).Unix(),
	})
	tok.Header["kid"] = "rsa-1"
	bearer, err := tok.SignedString(rsaKey)
	require.NoError(t, err)

	handler := iam.OIDCAuthMiddleware(verifier, spyLog)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := iam.PrincipalFromContext(r.Context())
		require.True(t, ok)
		require.Equal(t, facAllowed, p.ActiveFacilityID)
		w.WriteHeader(http.StatusOK)
	}))

	// 1) Missing token -> 401
	req401 := httptest.NewRequest(http.MethodGet, "/api/v1/iam/me", nil)
	req401.Header.Set("X-Facility-Id", facAllowed.String())
	rec401 := httptest.NewRecorder()
	handler.ServeHTTP(rec401, req401)
	require.Equal(t, http.StatusUnauthorized, rec401.Code)

	// 2) Cross-facility BOLA -> 403 + security violation logged
	reqBOLA := httptest.NewRequest(http.MethodGet, "/api/v1/iam/me", nil)
	reqBOLA.Header.Set("Authorization", "Bearer "+bearer)
	reqBOLA.Header.Set("X-Facility-Id", facOther.String())
	recBOLA := httptest.NewRecorder()
	handler.ServeHTTP(recBOLA, reqBOLA)
	require.Equal(t, http.StatusForbidden, recBOLA.Code)
	require.Len(t, spyLog.events, 1)
	require.Equal(t, "CROSS_FACILITY_BOLA", spyLog.events[0].ViolationCode)

	// 3) Matching facility -> 200
	reqOK := httptest.NewRequest(http.MethodGet, "/api/v1/iam/me", nil)
	reqOK.Header.Set("Authorization", "Bearer "+bearer)
	reqOK.Header.Set("X-Facility-Id", facAllowed.String())
	recOK := httptest.NewRecorder()
	handler.ServeHTTP(recOK, reqOK)
	require.Equal(t, http.StatusOK, recOK.Code)
}

func TestValidateStepUpRequiresFreshFIDO2OrNFC(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()

	valid := &iam.Principal{
		ActorID:  uuid.Must(uuid.NewV7()),
		ACR:      iam.StepUpACR,
		AMR:      []string{"hwk", "pin"},
		AuthTime: now.Add(-2 * time.Minute),
	}
	require.NoError(t, iam.ValidateStepUp(valid, now, 5*time.Minute))

	stale := &iam.Principal{
		ActorID:  uuid.Must(uuid.NewV7()),
		ACR:      iam.StepUpACR,
		AMR:      []string{"nfc"},
		AuthTime: now.Add(-6 * time.Minute),
	}
	require.Error(t, iam.ValidateStepUp(stale, now, 5*time.Minute))

	wrongAMR := &iam.Principal{
		ActorID:  uuid.Must(uuid.NewV7()),
		ACR:      iam.StepUpACR,
		AMR:      []string{"pwd"},
		AuthTime: now.Add(-1 * time.Minute),
	}
	require.Error(t, iam.ValidateStepUp(wrongAMR, now, 5*time.Minute))
}

func TestKeycloakRealmJSONValid(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../../../../deploy/keycloak/rsd-sidawangi-realm.json")
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, json.Unmarshal(raw, &doc))
	require.Equal(t, "rsd-sidawangi", doc["realm"])
	require.Equal(t, float64(180), doc["ssoSessionIdleTimeout"])
}
