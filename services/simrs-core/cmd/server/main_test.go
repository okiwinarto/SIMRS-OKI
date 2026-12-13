package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/config"
)

func TestBuildRouterEnforcesPatientContextGuardAndDormantSPI(t *testing.T) {
	t.Parallel()

	router, err := buildRouter("development", func(string) string { return "" }, newScrubbedLogger(io.Discard))
	require.NoError(t, err)

	// Mount a patient-scoped route after global r.Use(...) middlewares just like future P04/P05 handlers
	router.Post("/api/v1/patients/{patient_id}/cppt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	uuidA := uuid.Must(uuid.NewV7()).String()
	uuidB := uuid.Must(uuid.NewV7()).String()

	// Global r.Use(PatientContextGuard()) must reject mismatch with 409
	reqMismatch := httptest.NewRequest(http.MethodPost, "/api/v1/patients/"+uuidA+"/cppt", bytes.NewBufferString(`{}`))
	reqMismatch.Header.Set("X-Context-Patient-Id", uuidB)
	recMismatch := httptest.NewRecorder()
	router.ServeHTTP(recMismatch, reqMismatch)
	require.Equal(t, http.StatusConflict, recMismatch.Code)

	// Matching patient context succeeds
	reqMatch := httptest.NewRequest(http.MethodPost, "/api/v1/patients/"+uuidA+"/cppt", bytes.NewBufferString(`{}`))
	reqMatch.Header.Set("X-Context-Patient-Id", uuidA)
	recMatch := httptest.NewRecorder()
	router.ServeHTTP(recMatch, reqMatch)
	require.Equal(t, http.StatusCreated, recMatch.Code)

	// Dormant extension route blocked with 403
	reqDormant := httptest.NewRequest(http.MethodGet, "/api/v1/ext/mod_radiotherapy/ping", nil)
	reqDormant.Header.Set("X-Facility-Id", uuidA)
	recDormant := httptest.NewRecorder()
	router.ServeHTTP(recDormant, reqDormant)
	require.Equal(t, http.StatusForbidden, recDormant.Code)

	// Health endpoint returns 200
	reqHealth := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recHealth := httptest.NewRecorder()
	router.ServeHTTP(recHealth, reqHealth)
	require.Equal(t, http.StatusOK, recHealth.Code)
}

func TestCollectExternalURLsUsesCanonicalEnvExampleKeys(t *testing.T) {
	t.Parallel()

	fakeEnv := map[string]string{
		"SATUSEHAT_FHIR_URL":   "https://api-satusehat.kemkes.go.id/fhir-r4/v1",
		"BPJS_VCLAIM_BASE_URL": "https://apijkn-dev.bpjs-kesehatan.go.id/vclaim-rest-dev",
	}
	urls := CollectExternalURLsFromEnv(func(k string) string { return fakeEnv[k] })
	require.Len(t, urls, 2)
	require.Error(t, config.ValidateEnvironmentSafety("staging", urls))
}

func TestBuildRouterMountsIAMRoutesWhenEnabled(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"IAM_ENABLED":         "true",
		"KEYCLOAK_ISSUER_URL": "https://iam.internal.local/realms/rsd-sidawangi",
		"OIDC_JWKS_URL":       "http://127.0.0.1:8080/realms/rsd-sidawangi/protocol/openid-connect/certs",
	}
	router, err := buildRouter("development", func(k string) string { return env[k] }, newScrubbedLogger(io.Discard))
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/iam/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
