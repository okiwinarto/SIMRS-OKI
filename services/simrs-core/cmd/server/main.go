package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/antrol"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/beds"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/empi"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/frontoffice"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/iam"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/mod_stub_dormant"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/config"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/flags"
	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/registry"
)

func main() {
	logger := newScrubbedLogger(os.Stderr)
	slog.SetDefault(logger)
	if err := run(os.Getenv, logger); err != nil {
		logger.Error("simrs-core stopped with error", "error", err.Error())
		os.Exit(1)
	}
}

func run(getenv func(string) string, logger *slog.Logger) error {
	if logger != nil {
		slog.SetDefault(logger)
	}
	simrsEnv := strings.ToLower(strings.TrimSpace(getenv("SIMRS_ENV")))
	if simrsEnv == "" {
		simrsEnv = "development"
	}

	externalURLs := CollectExternalURLsFromEnv(getenv)
	if err := config.ValidateEnvironmentSafety(simrsEnv, externalURLs); err != nil {
		return err
	}

	addr := strings.TrimSpace(getenv("CORE_HTTP_ADDR"))
	if addr == "" {
		addr = ":8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	router, cleanup, err := buildRouterWithContext(ctx, simrsEnv, getenv, logger)
	if err != nil {
		return err
	}
	if cleanup != nil {
		defer cleanup()
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErrCh := make(chan error, 1)
	go func() {
		logger.Info("simrs-core starting", "env", simrsEnv, "addr", addr)
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			serveErrCh <- serveErr
		}
		close(serveErrCh)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case serveErr := <-serveErrCh:
		return serveErr
	}
}

// CollectExternalURLsFromEnv reads canonical .env.example external bridging endpoints for env_guard checks.
func CollectExternalURLsFromEnv(getenv func(string) string) []string {
	keys := []string{
		"SATUSEHAT_AUTH_URL",
		"SATUSEHAT_FHIR_URL",
		"SITB_API_BASE_URL",
		"BSRE_SIGNER_BASE_URL",
		"BPJS_VCLAIM_BASE_URL",
		"BPJS_ANTROL_BASE_URL",
		"EKLAIM_LOCAL_URL",
		"BJB_H2H_BASE_URL",
		"OPENFEATURE_FLIPT_ADDR",
		"FLIPT_URL",
	}
	urls := make([]string, 0, len(keys))
	for _, k := range keys {
		if val := strings.TrimSpace(getenv(k)); val != "" {
			urls = append(urls, val)
		}
	}
	return urls
}

func buildRouter(simrsEnv string, getenv func(string) string, logger *slog.Logger) (chi.Router, error) {
	r, cleanup, err := buildRouterWithContext(context.Background(), simrsEnv, getenv, logger)
	if cleanup != nil {
		cleanup()
	}
	return r, err
}

func buildRouterWithContext(ctx context.Context, simrsEnv string, getenv func(string) string, logger *slog.Logger) (chi.Router, func(), error) {
	normalizedEnv := strings.ToLower(strings.TrimSpace(simrsEnv))
	iamEnabled := strings.EqualFold(strings.TrimSpace(getenv("IAM_ENABLED")), "true")
	pgDSN := strings.TrimSpace(getenv("PG_DSN"))
	issuer := strings.TrimSpace(getenv("KEYCLOAK_ISSUER_URL"))
	empiAESHex := strings.TrimSpace(getenv("EMPI_ENCRYPTION_KEY_HEX"))
	empiPepperHex := strings.TrimSpace(getenv("EMPI_BLIND_INDEX_PEPPER_HEX"))
	cerbosURL := strings.TrimSpace(getenv("CERBOS_HTTP_URL"))
	tsHost := strings.TrimSpace(getenv("TYPESENSE_HOST"))
	tsKey := strings.TrimSpace(getenv("TYPESENSE_API_KEY"))
	vkAddr := strings.TrimSpace(getenv("VALKEY_ADDR"))

	if normalizedEnv == "staging" || normalizedEnv == "production" {
		if !iamEnabled {
			return nil, nil, errors.New("fail-closed: IAM_ENABLED wajib bernilai true pada lingkungan staging/production")
		}
		if pgDSN == "" {
			return nil, nil, errors.New("fail-closed: PG_DSN wajib dikonfigurasi pada lingkungan staging/production")
		}
		if issuer == "" {
			return nil, nil, errors.New("fail-closed: KEYCLOAK_ISSUER_URL wajib dikonfigurasi pada lingkungan staging/production")
		}
		if empiAESHex == "" || empiPepperHex == "" {
			return nil, nil, errors.New("fail-closed: EMPI_ENCRYPTION_KEY_HEX dan EMPI_BLIND_INDEX_PEPPER_HEX wajib dikonfigurasi pada lingkungan staging/production")
		}
		if cerbosURL == "" {
			return nil, nil, errors.New("fail-closed: CERBOS_HTTP_URL wajib dikonfigurasi pada lingkungan staging/production")
		}
		if tsHost == "" || tsKey == "" {
			return nil, nil, errors.New("fail-closed: TYPESENSE_HOST dan TYPESENSE_API_KEY wajib dikonfigurasi pada lingkungan staging/production")
		}
		if vkAddr == "" {
			return nil, nil, errors.New("fail-closed: VALKEY_ADDR wajib dikonfigurasi pada lingkungan staging/production")
		}
	}

	r := chi.NewRouter()
	var idempStore httpplatform.IdempotencyStore = httpplatform.NewInMemoryIdempotencyStore()
	if !iamEnabled {
		// Unauthenticated development-only mode keeps PatientContextGuard on root router.
		r.Use(httpplatform.PatientContextGuard())
	}

	var pool *pgxpool.Pool
	var cleanups []func()
	cleanupFn := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
			"env":    simrsEnv,
		})
	})

	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		if pool != nil {
			pingCtx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
			defer cancel()
			if err := pool.Ping(pingCtx); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{
					"status": "not_ready",
					"env":    simrsEnv,
				})
				return
			}
		} else if normalizedEnv == "staging" || normalizedEnv == "production" || iamEnabled {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "not_ready",
				"env":    simrsEnv,
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ready",
			"env":    simrsEnv,
		})
	})

	var eval flags.FlagEvaluator = flags.NewStaticEvaluator(nil)
	fliptAddr := strings.TrimSpace(getenv("OPENFEATURE_FLIPT_ADDR"))
	if fliptAddr == "" {
		fliptAddr = strings.TrimSpace(getenv("FLIPT_URL"))
	}
	if fliptAddr != "" {
		if fliptEval, err := flags.NewFliptHTTPEvaluator(fliptAddr); err != nil {
			logger.Warn("flipt evaluator disabled; failing closed", "error", err.Error())
		} else {
			eval = fliptEval
		}
	}

	if pgDSN != "" {
		p, pErr := pgxpool.New(ctx, pgDSN)
		if pErr != nil {
			return nil, nil, pErr
		}
		pool = p
		cleanups = append(cleanups, pool.Close)
	}

	if iamEnabled {
		audience := strings.TrimSpace(getenv("KEYCLOAK_CLIENT_ID"))
		if audience == "" {
			audience = "simrs-core-api"
		}
		jwksURL := strings.TrimSpace(getenv("OIDC_JWKS_URL"))
		if jwksURL == "" && issuer != "" {
			jwksURL = strings.TrimRight(issuer, "/") + "/protocol/openid-connect/certs"
		}
		provider, err := iam.NewJWKSKeyProvider(jwksURL, normalizedEnv == "production")
		if err != nil {
			cleanupFn()
			return nil, nil, err
		}
		verifier, vErr := iam.NewOIDCVerifier(issuer, audience, provider)
		if vErr != nil {
			cleanupFn()
			return nil, nil, vErr
		}

		var pdp iam.PolicyEvaluator = iam.NewLocalPolicyEngine()
		if cerbosURL != "" {
			cerbosClient, cErr := iam.NewCerbosHTTPClient(cerbosURL)
			if cErr != nil {
				cleanupFn()
				return nil, nil, cErr
			}
			pdp = cerbosClient
		}

		nikCipher, cErr := initEMPICipher(normalizedEnv, empiAESHex, empiPepperHex)
		if cErr != nil {
			cleanupFn()
			return nil, nil, cErr
		}

		var tsIndex empi.PatientSearchIndex
		if tsHost != "" && tsKey != "" {
			tsCli, tsErr := empi.NewTypesenseClient(tsHost, tsKey)
			if tsErr != nil {
				cleanupFn()
				return nil, nil, tsErr
			}
			ensureCtx, cancelEnsure := context.WithTimeout(ctx, 5*time.Second)
			ensureErr := tsCli.EnsureCollection(ensureCtx)
			cancelEnsure()
			if ensureErr != nil {
				if normalizedEnv == "staging" || normalizedEnv == "production" {
					cleanupFn()
					return nil, nil, fmt.Errorf("fail-closed: inisialisasi koleksi Typesense EMPI gagal: %w", ensureErr)
				}
				if logger != nil {
					logger.Warn("gagal memastikan koleksi Typesense pada startup dev", "error", httpplatform.ScrubPII(ensureErr.Error()))
				}
			}
			tsIndex = tsCli
		}

		var locker antrol.SlotQuotaLocker = antrol.NewInMemorySlotLocker()
		if vkAddr != "" {
			vkLocker, vkErr := antrol.NewValkeySlotLocker(vkAddr, getenv("VALKEY_PASSWORD"))
			if vkErr != nil {
				cleanupFn()
				return nil, nil, vkErr
			}
			cleanups = append(cleanups, vkLocker.Close)
			locker = vkLocker

			vkIdemp, viErr := httpplatform.NewValkeyIdempotencyStore(vkAddr, getenv("VALKEY_PASSWORD"))
			if viErr != nil {
				cleanupFn()
				return nil, nil, viErr
			}
			cleanups = append(cleanups, vkIdemp.Close)
			idempStore = vkIdemp
		}

		violLogger := iam.NewPGViolationLogger(pool)
		credGate := iam.NewCredentialGate(iam.NewPGCredentialStore(pool), violLogger)
		btgSvc := iam.NewBTGService(pool, pdp, violLogger)

		iam.MountRoutes(r, iam.RouterConfig{
			Verifier:         verifier,
			PDP:              pdp,
			CredGate:         credGate,
			BTG:              btgSvc,
			AccessMetadata:   iam.NewPGPatientAccessMetadataStore(pool),
			CoSignVerifier:   iam.NewPGCoSignVerificationStore(pool),
			ViolationLogger:  violLogger,
			IdempotencyStore: idempStore,
		})

		frontoffice.MountRoutes(r, frontoffice.RouterConfig{
			Verifier:         verifier,
			PDP:              pdp,
			ViolationLogger:  violLogger,
			IdempotencyStore: idempStore,
			EMPI:             empi.NewService(pool, nikCipher, tsIndex),
			Antrol:           antrol.NewService(pool, locker),
			Beds:             beds.NewBedService(pool),
			Consents:         beds.NewConsentService(pool),
		})
	}

	extRegistry := registry.NewRegistry(eval, registry.DenyAllCapabilities{})
	for _, stub := range []registry.ModulePlugin{
		mod_stub_dormant.NewRadiotherapyStubPlugin(),
		mod_stub_dormant.NewMCUStubPlugin(),
	} {
		if err := extRegistry.Register(stub); err != nil {
			cleanupFn()
			return nil, nil, err
		}
	}
	extRegistry.MountRoutes(r)

	return r, cleanupFn, nil
}

func initEMPICipher(normalizedEnv, aesHex, pepperHex string) (*empi.NIKCipher, error) {
	if aesHex != "" && pepperHex != "" {
		return empi.NewNIKCipherFromHex(aesHex, pepperHex)
	}
	if normalizedEnv == "staging" || normalizedEnv == "production" {
		return nil, errors.New("fail-closed: kunci EMPI AES-256 dan HMAC pepper wajib tersedia")
	}
	// Development fallback generates fresh ephemeral 32-byte process keys (zero hardcoded secrets).
	aesKey := make([]byte, 32)
	pepper := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, aesKey); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(rand.Reader, pepper); err != nil {
		return nil, err
	}
	return empi.NewNIKCipher(aesKey, pepper)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

type scrubbingHandler struct {
	inner slog.Handler
}

func newScrubbedLogger(out io.Writer) *slog.Logger {
	return slog.New(&scrubbingHandler{
		inner: slog.NewJSONHandler(out, nil),
	})
}

func (h *scrubbingHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	return h.inner.Enabled(ctx, lvl)
}

func (h *scrubbingHandler) Handle(ctx context.Context, rec slog.Record) error {
	cleanRec := slog.NewRecord(rec.Time, rec.Level, httpplatform.ScrubPII(strings.NewReplacer("\r", "", "\n", "").Replace(rec.Message)), rec.PC)
	rec.Attrs(func(a slog.Attr) bool {
		cleanRec.AddAttrs(scrubAttr(a))
		return true
	})
	return h.inner.Handle(ctx, cleanRec)
}

func (h *scrubbingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cleaned := make([]slog.Attr, len(attrs))
	for i, a := range attrs {
		cleaned[i] = scrubAttr(a)
	}
	return &scrubbingHandler{inner: h.inner.WithAttrs(cleaned)}
}

func (h *scrubbingHandler) WithGroup(name string) slog.Handler {
	return &scrubbingHandler{inner: h.inner.WithGroup(name)}
}

func scrubAttr(a slog.Attr) slog.Attr {
	a.Value = a.Value.Resolve()
	switch a.Value.Kind() {
	case slog.KindString:
		s := strings.NewReplacer("\r", "", "\n", "").Replace(a.Value.String())
		return slog.String(a.Key, httpplatform.ScrubPII(s))
	case slog.KindGroup:
		group := a.Value.Group()
		cleaned := make([]slog.Attr, len(group))
		for i, child := range group {
			cleaned[i] = scrubAttr(child)
		}
		return slog.Attr{Key: a.Key, Value: slog.GroupValue(cleaned...)}
	case slog.KindAny:
		if a.Value.Any() == nil {
			return a
		}
		s := strings.NewReplacer("\r", "", "\n", "").Replace(fmt.Sprint(a.Value.Any()))
		return slog.String(a.Key, httpplatform.ScrubPII(s))
	default:
		return a
	}
}
