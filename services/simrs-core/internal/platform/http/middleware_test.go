package httpplatform_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
)

func TestPatientContextGuardMismatchReturns409(t *testing.T) {
	t.Parallel()

	uuidA := uuid.Must(uuid.NewV7()).String()
	uuidB := uuid.Must(uuid.NewV7()).String()

	// Mount globally with r.Use(...) matching cmd/server/main.go (pre-route-match)
	r := chi.NewRouter()
	r.Use(httpplatform.PatientContextGuard())
	r.Post("/api/v1/patients/{patient_id}/cppt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	reqMismatch := httptest.NewRequest(http.MethodPost, "/api/v1/patients/"+uuidA+"/cppt", bytes.NewBufferString(`{}`))
	reqMismatch.Header.Set("X-Context-Patient-Id", uuidB)
	reqMismatch.Header.Set("X-Correlation-Id", "corr-409-test")
	recMismatch := httptest.NewRecorder()
	r.ServeHTTP(recMismatch, reqMismatch)

	require.Equal(t, http.StatusConflict, recMismatch.Code)
	require.Equal(t, "application/problem+json", recMismatch.Header().Get("Content-Type"))

	var problem httpplatform.ProblemDetail
	require.NoError(t, json.Unmarshal(recMismatch.Body.Bytes(), &problem))
	require.Equal(t, http.StatusConflict, problem.Status)
	require.Equal(t, "corr-409-test", problem.CorrelationID)
	require.NotEmpty(t, problem.Type)
	require.NotEmpty(t, problem.Title)

	reqMatch := httptest.NewRequest(http.MethodPost, "/api/v1/patients/"+uuidA+"/cppt", bytes.NewBufferString(`{}`))
	reqMatch.Header.Set("X-Context-Patient-Id", uuidA)
	recMatch := httptest.NewRecorder()
	r.ServeHTTP(recMatch, reqMatch)
	require.Equal(t, http.StatusOK, recMatch.Code)
}

func TestIdempotencyMiddlewareConflictAndHashMismatch(t *testing.T) {
	t.Parallel()

	store := httpplatform.NewInMemoryIdempotencyStore()
	callCount := 0

	r := chi.NewRouter()
	r.With(httpplatform.IdempotencyMiddleware(store)).Post("/api/v1/billing/payments", func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"intent_id":"0193f100-0000-7000-8000-000000000001"}`))
	})

	// 1) First request executes handler once -> 201
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":100000}`))
	req1.Header.Set("X-Facility-Id", "fac-a")
	req1.Header.Set("Idempotency-Key", "key-001")
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, req1)
	require.Equal(t, http.StatusCreated, rec1.Code)
	require.Equal(t, 1, callCount)

	// 2) Replay identical facility + key + body -> 201 without calling handler again
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":100000}`))
	req2.Header.Set("X-Facility-Id", "fac-a")
	req2.Header.Set("Idempotency-Key", "key-001")
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	require.Equal(t, http.StatusCreated, rec2.Code)
	require.Equal(t, 1, callCount)
	require.Equal(t, rec1.Body.String(), rec2.Body.String())

	// 3) Same key in different facility does NOT leak fac-a response
	reqFacB := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":100000}`))
	reqFacB.Header.Set("X-Facility-Id", "fac-b")
	reqFacB.Header.Set("Idempotency-Key", "key-001")
	recFacB := httptest.NewRecorder()
	r.ServeHTTP(recFacB, reqFacB)
	require.Equal(t, http.StatusCreated, recFacB.Code)
	require.Equal(t, 2, callCount)

	// 4) Same facility + key with different body -> 422 Unprocessable Entity
	reqDiff := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":250000}`))
	reqDiff.Header.Set("X-Facility-Id", "fac-a")
	reqDiff.Header.Set("Idempotency-Key", "key-001")
	recDiff := httptest.NewRecorder()
	r.ServeHTTP(recDiff, reqDiff)
	require.Equal(t, http.StatusUnprocessableEntity, recDiff.Code)
	require.Equal(t, "application/problem+json", recDiff.Header().Get("Content-Type"))

	// 5) In-flight scoped key -> 409 Conflict
	reqInFlight := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":100000}`))
	reqInFlight.Header.Set("X-Facility-Id", "fac-a")
	reqInFlight.Header.Set("Idempotency-Key", "key-inflight")
	scopedInFlight := httpplatform.BuildScopedIdempotencyKey(reqInFlight, "key-inflight")
	require.NoError(t, store.SeedInFlightForTest(scopedInFlight))

	recInFlight := httptest.NewRecorder()
	r.ServeHTTP(recInFlight, reqInFlight)
	require.Equal(t, http.StatusConflict, recInFlight.Code)

	// 6) Client cancellation releases in-flight lock via WithoutCancel
	rCancel := chi.NewRouter()
	rCancel.With(httpplatform.IdempotencyMiddleware(store)).Post("/api/v1/billing/payments", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	reqCanceled := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":1}`)).WithContext(canceledCtx)
	reqCanceled.Header.Set("X-Facility-Id", "fac-c")
	reqCanceled.Header.Set("Idempotency-Key", "key-canceled")
	recCanceled := httptest.NewRecorder()
	rCancel.ServeHTTP(recCanceled, reqCanceled)
	require.Equal(t, http.StatusInternalServerError, recCanceled.Code)
	// Retry must succeed cleanly rather than getting stuck 409 IN_FLIGHT
	reqRetry := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":1}`))
	reqRetry.Header.Set("X-Facility-Id", "fac-c")
	reqRetry.Header.Set("Idempotency-Key", "key-canceled")
	recRetry := httptest.NewRecorder()
	r.ServeHTTP(recRetry, reqRetry)
	require.Equal(t, http.StatusCreated, recRetry.Code)

	// 7) Actor isolation: same facility & key for different actor executes handler independently
	reqActorA := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":50}`)).WithContext(httpplatform.ContextWithActorID(context.Background(), "actor-1"))
	reqActorA.Header.Set("X-Facility-Id", "fac-d")
	reqActorA.Header.Set("Idempotency-Key", "key-shared")
	recActorA := httptest.NewRecorder()
	r.ServeHTTP(recActorA, reqActorA)
	require.Equal(t, http.StatusCreated, recActorA.Code)

	reqActorB := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":50}`)).WithContext(httpplatform.ContextWithActorID(context.Background(), "actor-2"))
	reqActorB.Header.Set("X-Facility-Id", "fac-d")
	reqActorB.Header.Set("Idempotency-Key", "key-shared")
	recActorB := httptest.NewRecorder()
	r.ServeHTTP(recActorB, reqActorB)
	require.Equal(t, http.StatusCreated, recActorB.Code)
	require.Equal(t, 5, callCount)

	// 8) Auth rejections (401/403) are never cached/replayed
	authRejects := 0
	rAuth := chi.NewRouter()
	rAuth.With(httpplatform.IdempotencyMiddleware(store)).Post("/api/v1/protected", func(w http.ResponseWriter, r *http.Request) {
		authRejects++
		w.WriteHeader(http.StatusUnauthorized)
	})
	for i := 0; i < 2; i++ {
		req401 := httptest.NewRequest(http.MethodPost, "/api/v1/protected", bytes.NewBufferString(`{}`))
		req401.Header.Set("X-Facility-Id", "fac-a")
		req401.Header.Set("Idempotency-Key", "key-401")
		rec401 := httptest.NewRecorder()
		rAuth.ServeHTTP(rec401, req401)
		require.Equal(t, http.StatusUnauthorized, rec401.Code)
	}
	require.Equal(t, 2, authRejects)
}

func TestScrubPIIRemovesNIKAndSecrets(t *testing.T) {
	t.Parallel()

	sampleUUID := "01950000-0000-7000-8000-000000000001"
	raw := `id=` + sampleUUID + ` nik=3209123456789012 spaced_nik="3209-1234-5678-9012" gap_nik="3209 1234 5678 9012" client_secret=verysecretclient access_token=tok_abc_999 bpjs_card_no=0001234567890 dsn=postgres://simrs_app:SuperSecretDB1!@127.0.0.1:5432/simrs_dev Authorization="Bearer secret.jwt.token" passphrase=mysecretbsre payload={"nik":"3209876543210001"}`
	scrubbed := httpplatform.ScrubPII(raw)

	for _, sensitive := range []string{
		"3209123456789012",
		"3209-1234-5678-9012",
		"3209 1234 5678 9012",
		"3209876543210001",
		"verysecretclient",
		"tok_abc_999",
		"0001234567890",
		"SuperSecretDB1!",
		"secret.jwt.token",
		"mysecretbsre",
	} {
		require.NotContains(t, scrubbed, sensitive)
	}
	require.Contains(t, scrubbed, sampleUUID)
	require.Contains(t, scrubbed, "[REDACTED]")
}

func TestWriteProblemRFC9457NoLeak(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/patients/123", nil)
	req.Header.Set("X-Correlation-Id", "corr-safe-1")
	rec := httptest.NewRecorder()

	httpplatform.WriteProblem(
		rec,
		req,
		http.StatusInternalServerError,
		"Internal Processing Error",
		"Permintaan tidak dapat diproses saat ini.",
		"https://simrs.sidawangi.local/errors/internal",
	)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	require.Equal(t, "corr-safe-1", rec.Header().Get("X-Correlation-Id"))
	require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))

	var p httpplatform.ProblemDetail
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &p))
	require.Equal(t, http.StatusInternalServerError, p.Status)
	require.Equal(t, "corr-safe-1", p.CorrelationID)
	require.Equal(t, "/api/v1/patients/123", p.Instance)
}
