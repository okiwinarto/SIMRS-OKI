package httpplatform_test

import (
	"bytes"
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

	r := chi.NewRouter()
	r.With(httpplatform.PatientContextGuard()).Post("/api/v1/patients/{patient_id}/cppt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Mismatch header vs URL param -> 409 Conflict RFC 9457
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

	// Matching header -> passes to handler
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
	req1.Header.Set("Idempotency-Key", "key-001")
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, req1)
	require.Equal(t, http.StatusCreated, rec1.Code)
	require.Equal(t, 1, callCount)

	// 2) Replay identical body -> 201 without calling handler again
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":100000}`))
	req2.Header.Set("Idempotency-Key", "key-001")
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	require.Equal(t, http.StatusCreated, rec2.Code)
	require.Equal(t, 1, callCount)
	require.Equal(t, rec1.Body.String(), rec2.Body.String())

	// 3) Same Idempotency-Key with different body -> 422 Unprocessable Entity
	reqDiff := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":250000}`))
	reqDiff.Header.Set("Idempotency-Key", "key-001")
	recDiff := httptest.NewRecorder()
	r.ServeHTTP(recDiff, reqDiff)
	require.Equal(t, http.StatusUnprocessableEntity, recDiff.Code)
	require.Equal(t, "application/problem+json", recDiff.Header().Get("Content-Type"))

	// 4) In-flight key -> 409 Conflict
	require.NoError(t, store.SeedInFlightForTest("key-inflight"))
	reqInFlight := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"amount":100000}`))
	reqInFlight.Header.Set("Idempotency-Key", "key-inflight")
	recInFlight := httptest.NewRecorder()
	r.ServeHTTP(recInFlight, reqInFlight)
	require.Equal(t, http.StatusConflict, recInFlight.Code)
}

func TestScrubPIIRemovesNIKAndSecrets(t *testing.T) {
	t.Parallel()

	raw := `user logged nik=3209123456789012 Authorization="Bearer secret.jwt.token" passphrase=mysecretbsre payload={"nik":"3209876543210001"}`
	scrubbed := httpplatform.ScrubPII(raw)

	require.NotContains(t, scrubbed, "3209123456789012")
	require.NotContains(t, scrubbed, "3209876543210001")
	require.NotContains(t, scrubbed, "secret.jwt.token")
	require.NotContains(t, scrubbed, "mysecretbsre")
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

	var p httpplatform.ProblemDetail
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &p))
	require.Equal(t, http.StatusInternalServerError, p.Status)
	require.Equal(t, "corr-safe-1", p.CorrelationID)
	require.Equal(t, "/api/v1/patients/123", p.Instance)
}
