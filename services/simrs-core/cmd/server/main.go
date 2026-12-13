package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/mod_stub_dormant"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/config"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/flags"
	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/registry"
)

func main() {
	logger := newScrubbedLogger(os.Stderr)
	if err := run(os.Getenv, logger); err != nil {
		logger.Error("simrs-core stopped with error", "error", err.Error())
		os.Exit(1)
	}
}

func run(getenv func(string) string, logger *slog.Logger) error {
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

	router, err := buildRouter(simrsEnv, getenv, logger)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
	r := chi.NewRouter()
	idempStore := httpplatform.NewInMemoryIdempotencyStore()
	r.Use(httpplatform.PatientContextGuard())
	r.Use(httpplatform.IdempotencyMiddleware(idempStore))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
			"env":    simrsEnv,
		})
	})

	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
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

	extRegistry := registry.NewRegistry(eval, registry.DenyAllCapabilities{})
	for _, stub := range []registry.ModulePlugin{
		mod_stub_dormant.NewRadiotherapyStubPlugin(),
		mod_stub_dormant.NewMCUStubPlugin(),
	} {
		if err := extRegistry.Register(stub); err != nil {
			return nil, err
		}
	}
	extRegistry.MountRoutes(r)

	return r, nil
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
	if a.Value.Kind() == slog.KindString {
		s := strings.NewReplacer("\r", "", "\n", "").Replace(a.Value.String())
		return slog.String(a.Key, httpplatform.ScrubPII(s))
	}
	return a
}
