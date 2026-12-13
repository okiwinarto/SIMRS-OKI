package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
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

	// Without PG_DSN, IAM-enabled /readyz must fail closed with 503
	reqReady := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	recReady := httptest.NewRecorder()
	router.ServeHTTP(recReady, reqReady)
	require.Equal(t, http.StatusServiceUnavailable, recReady.Code)
}

func TestStagingAndProductionFailClosedStartupGuards(t *testing.T) {
	t.Parallel()

	for _, envName := range []string{"staging", "production"} {
		t.Run(envName+" requires IAM_ENABLED", func(t *testing.T) {
			env := map[string]string{
				"PG_DSN":              "postgres://simrs_app@127.0.0.1:5432/simrs_dev?sslmode=disable",
				"KEYCLOAK_ISSUER_URL": "https://iam.internal.local/realms/rsd-sidawangi",
			}
			_, err := buildRouter(envName, func(k string) string { return env[k] }, newScrubbedLogger(io.Discard))
			require.Error(t, err)
			require.Contains(t, err.Error(), "IAM_ENABLED")
		})

		t.Run(envName+" requires PG_DSN", func(t *testing.T) {
			env := map[string]string{
				"IAM_ENABLED":         "true",
				"KEYCLOAK_ISSUER_URL": "https://iam.internal.local/realms/rsd-sidawangi",
			}
			_, err := buildRouter(envName, func(k string) string { return env[k] }, newScrubbedLogger(io.Discard))
			require.Error(t, err)
			require.Contains(t, err.Error(), "PG_DSN")
		})

		t.Run(envName+" requires KEYCLOAK_ISSUER_URL", func(t *testing.T) {
			env := map[string]string{
				"IAM_ENABLED": "true",
				"PG_DSN":      "postgres://simrs_app@127.0.0.1:5432/simrs_dev?sslmode=disable",
			}
			_, err := buildRouter(envName, func(k string) string { return env[k] }, newScrubbedLogger(io.Discard))
			require.Error(t, err)
			require.Contains(t, err.Error(), "KEYCLOAK_ISSUER_URL")
		})
		t.Run(envName+" requires EMPI_ENCRYPTION_KEY_HEX and EMPI_BLIND_INDEX_PEPPER_HEX", func(t *testing.T) {
			env := map[string]string{
				"IAM_ENABLED":         "true",
				"PG_DSN":              "postgres://simrs_app@127.0.0.1:5432/simrs_dev?sslmode=disable",
				"KEYCLOAK_ISSUER_URL": "https://iam.internal.local/realms/rsd-sidawangi",
			}
			_, err := buildRouter(envName, func(k string) string { return env[k] }, newScrubbedLogger(io.Discard))
			require.Error(t, err)
			require.Contains(t, err.Error(), "EMPI_ENCRYPTION_KEY_HEX")
		})
	}
}

func TestReadyzProbesDatabaseReachabilityAndLoggerScrubsNestedAttrs(t *testing.T) {
	t.Parallel()

	testHexKey := strings.Repeat("a1", 32)
	testHexPepper := strings.Repeat("b2", 32)

	// Unreachable PG -> /readyz fails closed with 503
	badEnv := map[string]string{
		"IAM_ENABLED":                "true",
		"PG_DSN":                     "postgres://simrs_app@127.0.0.1:1/simrs_dev?sslmode=disable&connect_timeout=1",
		"KEYCLOAK_ISSUER_URL":        "https://iam.internal.local/realms/rsd-sidawangi",
		"OIDC_JWKS_URL":              "https://iam.internal.local/realms/rsd-sidawangi/protocol/openid-connect/certs",
		"EMPI_ENCRYPTION_KEY_HEX":    testHexKey,
		"EMPI_BLIND_INDEX_PEPPER_HEX": testHexPepper,
	}
	badRouter, cleanupBad, err := buildRouterWithContext(context.Background(), "production", func(k string) string { return badEnv[k] }, newScrubbedLogger(io.Discard))
	require.NoError(t, err)
	defer cleanupBad()

	reqBad := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	recBad := httptest.NewRecorder()
	badRouter.ServeHTTP(recBad, reqBad)
	require.Equal(t, http.StatusServiceUnavailable, recBad.Code)

	// Nested slog group + Any attr must be PII-scrubbed
	var logBuf bytes.Buffer
	logger := newScrubbedLogger(&logBuf)
	logger.Info("uji log aman",
		slog.Group("payload",
			slog.String("nik", "3209123456789012"),
			slog.Any("token", map[string]string{"auth": "Bearer secret-jwt-token"}),
		),
	)
	logged := logBuf.String()
	require.NotContains(t, logged, "3209123456789012")
	require.NotContains(t, logged, "secret-jwt-token")

	// Live PG if SIMRS_TEST_PG_APP_DSN is configured -> /readyz returns 200
	if liveDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN"); liveDSN != "" {
		liveEnv := map[string]string{
			"IAM_ENABLED":                "true",
			"PG_DSN":                     liveDSN,
			"KEYCLOAK_ISSUER_URL":        "https://iam.internal.local/realms/rsd-sidawangi",
			"OIDC_JWKS_URL":              "https://iam.internal.local/realms/rsd-sidawangi/protocol/openid-connect/certs",
			"EMPI_ENCRYPTION_KEY_HEX":    testHexKey,
			"EMPI_BLIND_INDEX_PEPPER_HEX": testHexPepper,
		}
		liveRouter, cleanupLive, lErr := buildRouterWithContext(context.Background(), "staging", func(k string) string { return liveEnv[k] }, newScrubbedLogger(io.Discard))
		require.NoError(t, lErr)
		defer cleanupLive()

		reqOK := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		recOK := httptest.NewRecorder()
		liveRouter.ServeHTTP(recOK, reqOK)
		require.Equal(t, http.StatusOK, recOK.Code)
	}
}
