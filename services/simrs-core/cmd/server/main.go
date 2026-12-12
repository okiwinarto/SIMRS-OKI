package main

import (
	"context"
	"encoding/json"
	"errors"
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
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	simrsEnv := strings.ToLower(strings.TrimSpace(os.Getenv("SIMRS_ENV")))
	if simrsEnv == "" {
		simrsEnv = "development"
	}

	externalURLs := []string{
		os.Getenv("SATUSEHAT_BASE_URL"),
		os.Getenv("BPJS_VCLAIM_URL"),
		os.Getenv("BSRE_ESIGN_URL"),
		os.Getenv("BJB_SNAP_BASE_URL"),
	}
	if err := config.ValidateEnvironmentSafety(simrsEnv, externalURLs); err != nil {
		logger.Error("environment safety startup check failed", "error", singleLine(httpplatform.ScrubPII(err.Error())))
		os.Exit(1)
	}

	addr := singleLine(strings.TrimSpace(os.Getenv("CORE_HTTP_ADDR")))
	if addr == "" {
		addr = ":8080"
	}

	r := buildRouter(simrsEnv, logger)
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("simrs-core starting", "env", singleLine(simrsEnv), "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", singleLine(err.Error()))
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown error", "error", singleLine(err.Error()))
	}
}

func singleLine(s string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(s)
}

func buildRouter(simrsEnv string, logger *slog.Logger) http.Handler {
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
	if fliptURL := strings.TrimSpace(os.Getenv("FLIPT_URL")); fliptURL != "" {
		if fliptEval, err := flags.NewFliptHTTPEvaluator(fliptURL); err != nil {
			logger.Warn("flipt evaluator disabled; failing closed", "error", singleLine(err.Error()))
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
			logger.Error("extension SPI registration failed", "module", stub.ID(), "error", singleLine(err.Error()))
			os.Exit(1)
		}
	}
	extRegistry.MountRoutes(r)

	return r
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
