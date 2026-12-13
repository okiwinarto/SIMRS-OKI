package httpplatform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// HeaderIdempotencyKey carries the client-generated UUIDv7 idempotency token.
	HeaderIdempotencyKey   = "Idempotency-Key"
	maxIdempotentBodyLen   = 10 << 20 // 10 MiB
	storeOpTimeout         = 2 * time.Second
	maxIdempotencyEntries  = 10000
	defaultIdempotencyTTL  = 24 * time.Hour
)

type actorIDCtxKey struct{}

// ContextWithActorID attaches the authenticated actor identifier to scope idempotency keys.
func ContextWithActorID(ctx context.Context, actorID string) context.Context {
	return context.WithValue(ctx, actorIDCtxKey{}, strings.TrimSpace(actorID))
}

// ActorIDFromContext retrieves the authenticated actor identifier for idempotency scoping.
func ActorIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(actorIDCtxKey{}).(string)
	return strings.TrimSpace(v)
}

var (
	// ErrIdempotencyInFlight signals another request with the same key is still executing.
	ErrIdempotencyInFlight = errors.New("idempotency key currently in flight")
	// ErrIdempotencyHashMismatch signals an idempotency key was reused with a different request payload.
	ErrIdempotencyHashMismatch = errors.New("idempotency payload hash mismatch")
)

// StoredResponse caches the outcome of a completed idempotent request.
type StoredResponse struct {
	PayloadHash string
	StatusCode  int
	ContentType string
	Body        []byte
}

// IdempotencyStore coordinates in-flight locks and persisted idempotent responses.
type IdempotencyStore interface {
	AcquireOrLookup(ctx context.Context, key, payloadHash string) (*StoredResponse, error)
	Complete(ctx context.Context, key, payloadHash string, statusCode int, contentType string, body []byte) error
	Release(ctx context.Context, key string) error
}

type idempotencyEntry struct {
	inFlight    bool
	payloadHash string
	createdAt   time.Time
	response    *StoredResponse
}

// InMemoryIdempotencyStore is a concurrency-safe store intended for tests and single-instance sandboxes.
type InMemoryIdempotencyStore struct {
	mu      sync.Mutex
	entries map[string]*idempotencyEntry
}

// NewInMemoryIdempotencyStore constructs an empty InMemoryIdempotencyStore.
func NewInMemoryIdempotencyStore() *InMemoryIdempotencyStore {
	return &InMemoryIdempotencyStore{entries: make(map[string]*idempotencyEntry)}
}

// SeedInFlightForTest marks a scoped or raw key as currently processing to verify 409 Conflict handling.
func (s *InMemoryIdempotencyStore) SeedInFlightForTest(scopedKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[scopedKey] = &idempotencyEntry{inFlight: true, createdAt: time.Now().UTC()}
	return nil
}

// AcquireOrLookup reserves key or returns a previously completed response / conflict error.
func (s *InMemoryIdempotencyStore) AcquireOrLookup(_ context.Context, key, payloadHash string) (*StoredResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	existing, ok := s.entries[key]
	if ok {
		if existing.inFlight {
			return nil, ErrIdempotencyInFlight
		}
		if !existing.createdAt.IsZero() && now.Sub(existing.createdAt) > defaultIdempotencyTTL {
			delete(s.entries, key)
		} else {
			if existing.payloadHash != payloadHash {
				return nil, ErrIdempotencyHashMismatch
			}
			return existing.response, nil
		}
	}

	if len(s.entries) >= maxIdempotencyEntries {
		for k, v := range s.entries {
			if !v.inFlight && !v.createdAt.IsZero() && now.Sub(v.createdAt) > defaultIdempotencyTTL {
				delete(s.entries, k)
			}
		}
		if len(s.entries) >= maxIdempotencyEntries {
			var oldestKey string
			var oldestTime time.Time
			for k, v := range s.entries {
				if v.inFlight {
					continue
				}
				if oldestKey == "" || v.createdAt.Before(oldestTime) {
					oldestKey = k
					oldestTime = v.createdAt
				}
			}
			if oldestKey != "" {
				delete(s.entries, oldestKey)
			}
		}
	}

	s.entries[key] = &idempotencyEntry{
		inFlight:    true,
		payloadHash: payloadHash,
		createdAt:   now,
	}
	return nil, nil
}

// Complete persists the HTTP response so future identical retries replay cleanly.
func (s *InMemoryIdempotencyStore) Complete(_ context.Context, key, payloadHash string, statusCode int, contentType string, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	copied := make([]byte, len(body))
	copy(copied, body)
	s.entries[key] = &idempotencyEntry{
		inFlight:    false,
		payloadHash: payloadHash,
		createdAt:   time.Now().UTC(),
		response: &StoredResponse{
			PayloadHash: payloadHash,
			StatusCode:  statusCode,
			ContentType: contentType,
			Body:        copied,
		},
	}
	return nil
}

// Release frees an in-flight key after transient server failure or panic.
func (s *InMemoryIdempotencyStore) Release(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, key)
	return nil
}

// BuildScopedIdempotencyKey namespaces client idempotency keys by facility, actor, method, and URL path.
func BuildScopedIdempotencyKey(r *http.Request, rawKey string) string {
	facility := strings.TrimSpace(r.Header.Get("X-Facility-Id"))
	if facility == "" {
		facility = "_unscoped"
	}
	actor := ActorIDFromContext(r.Context())
	if actor == "" {
		actor = "_anon"
	}
	path := ""
	if r.URL != nil {
		path = r.URL.Path
	}
	return facility + "|" + actor + "|" + r.Method + "|" + path + "|" + rawKey
}

// IdempotencyMiddleware enforces SHA-256 request parity across Idempotency-Key retries.
func IdempotencyMiddleware(store IdempotencyStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawKey := strings.TrimSpace(r.Header.Get(HeaderIdempotencyKey))
			if rawKey == "" || !isMutatingMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}

			scopedKey := BuildScopedIdempotencyKey(r, rawKey)

			bodyBytes, err := io.ReadAll(io.LimitReader(r.Body, maxIdempotentBodyLen+1))
			if err != nil {
				WriteProblem(w, r, http.StatusBadRequest, "Unreadable Request Body", "Gagal membaca payload permintaan.", "https://simrs.sidawangi.local/errors/bad-request")
				return
			}
			if len(bodyBytes) > maxIdempotentBodyLen {
				WriteProblem(w, r, http.StatusRequestEntityTooLarge, "Payload Too Large", "Ukuran payload melebihi batas aman.", "https://simrs.sidawangi.local/errors/payload-too-large")
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(bodyBytes))

			sum := sha256.Sum256(append([]byte(r.Method+"|"+r.URL.Path+"|"), bodyBytes...))
			payloadHash := hex.EncodeToString(sum[:])

			stored, acqErr := store.AcquireOrLookup(r.Context(), scopedKey, payloadHash)
			if acqErr != nil {
				switch {
				case errors.Is(acqErr, ErrIdempotencyInFlight):
					WriteProblem(w, r, http.StatusConflict, "Idempotency Conflict", "Permintaan dengan Idempotency-Key ini sedang diproses.", "https://simrs.sidawangi.local/errors/idempotency-in-flight")
				case errors.Is(acqErr, ErrIdempotencyHashMismatch):
					WriteProblem(w, r, http.StatusUnprocessableEntity, "Idempotency Payload Mismatch", "Idempotency-Key telah digunakan oleh payload yang berbeda.", "https://simrs.sidawangi.local/errors/idempotency-mismatch")
				default:
					WriteProblem(w, r, http.StatusInternalServerError, "Idempotency Error", "Gagal memverifikasi kunci idempotensi.", "https://simrs.sidawangi.local/errors/internal")
				}
				return
			}

			if stored != nil {
				contentType := safeReplayContentType(stored.ContentType)
				w.Header().Set("Content-Type", contentType)
				w.Header().Set("X-Content-Type-Options", "nosniff")
				w.Header().Set("X-Idempotent-Replay", "true")
				w.WriteHeader(stored.StatusCode)
				//nolint:gosec // G705: stored body is replayed strictly as non-HTML JSON/problem+json with nosniff.
				_, _ = w.Write(stored.Body)
				return
			}

			completed := false
			defer func() {
				if !completed {
					relCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), storeOpTimeout)
					defer cancel()
					_ = store.Release(relCtx, scopedKey)
				}
			}()

			rec := &responseCaptureWriter{
				header: make(http.Header),
				status: http.StatusOK,
			}
			next.ServeHTTP(rec, r)

			for k, vals := range rec.header {
				for _, v := range vals {
					w.Header().Add(k, v)
				}
			}
			w.Header().Set("X-Content-Type-Options", "nosniff")

			storeCtx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), storeOpTimeout)
			defer cancel()
			if rec.status >= http.StatusInternalServerError ||
				rec.status == http.StatusUnauthorized ||
				rec.status == http.StatusForbidden {
				_ = store.Release(storeCtx, scopedKey)
			} else {
				_ = store.Complete(storeCtx, scopedKey, payloadHash, rec.status, rec.header.Get("Content-Type"), rec.buf.Bytes())
			}
			completed = true

			w.WriteHeader(rec.status)
			_, _ = w.Write(rec.buf.Bytes())
		})
	}
}

type responseCaptureWriter struct {
	header http.Header
	buf    bytes.Buffer
	status int
}

func (rw *responseCaptureWriter) Header() http.Header {
	return rw.header
}

func (rw *responseCaptureWriter) WriteHeader(code int) {
	rw.status = code
}

func (rw *responseCaptureWriter) Write(p []byte) (int, error) {
	return rw.buf.Write(p)
}

func safeReplayContentType(ct string) string {
	lower := strings.ToLower(strings.TrimSpace(ct))
	if strings.HasPrefix(lower, "application/json") || strings.HasPrefix(lower, "application/problem+json") {
		return ct
	}
	return "application/json"
}
