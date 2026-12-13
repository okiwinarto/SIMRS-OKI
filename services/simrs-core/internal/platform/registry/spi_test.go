package registry_test

import (
	"context"
	"embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/mod_stub_dormant"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/flags"
	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/registry"
)

type mapCapabilityChecker map[string]bool

func (m mapCapabilityChecker) HasCapabilities(_ context.Context, _ string, required []string) bool {
	for _, capKey := range required {
		if !m[capKey] {
			return false
		}
	}
	return true
}

func TestCanonicalModuleRegistryMatchesFlipt29Flags(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../../../../deploy/environments/dev/flipt/features.yml")
	require.NoError(t, err)

	re := regexp.MustCompile(`(?m)^\s*-\s*key:\s*(mod_[a-z0-9_]+)\s*$`)
	matches := re.FindAllStringSubmatch(string(raw), -1)
	require.Len(t, matches, 29)
	require.Len(t, registry.CanonicalModuleIDs, 29)

	fliptSet := make(map[string]bool, len(matches))
	for _, m := range matches {
		fliptSet[m[1]] = true
	}
	for _, modID := range registry.CanonicalModuleIDs {
		require.Truef(t, fliptSet[modID], "canonical module %q missing from flipt features.yml", modID)
	}
}

func TestDormantModuleBlockedWhenFlagOffOrNoLicense(t *testing.T) {
	t.Parallel()

	facID := "0193f100-0000-7000-8000-320900000001"
	eval := flags.NewStaticEvaluator(map[string]bool{
		"mod_radiotherapy": false,
		"mod_mcu":          false,
	})
	caps := mapCapabilityChecker{}

	reg := registry.NewRegistry(eval, caps)
	require.NoError(t, reg.Register(mod_stub_dormant.NewRadiotherapyStubPlugin()))
	require.NoError(t, reg.Register(mod_stub_dormant.NewMCUStubPlugin()))

	r := chi.NewRouter()
	reg.MountRoutes(r)

	// 1) Flag OFF -> 403 Feature Disabled & menus hidden
	reqOff := httptest.NewRequest(http.MethodGet, "/api/v1/ext/mod_radiotherapy/ping", nil)
	reqOff.Header.Set("X-Facility-Id", facID)
	recOff := httptest.NewRecorder()
	r.ServeHTTP(recOff, reqOff)

	require.Equal(t, http.StatusForbidden, recOff.Code)
	require.Equal(t, "application/problem+json", recOff.Header().Get("Content-Type"))
	var prob httpplatform.ProblemDetail
	require.NoError(t, json.Unmarshal(recOff.Body.Bytes(), &prob))
	require.Equal(t, "https://simrs.sidawangi.local/errors/feature-disabled", prob.Type)
	require.Empty(t, reg.MenusForActor(context.Background(), facID, []string{"ADMIN"}))

	// 2) Flag ON, missing BAPETEN_BALIS capability -> still 403 & menu omitted
	eval.SetForTest("mod_radiotherapy", true)
	reqNoCap := httptest.NewRequest(http.MethodGet, "/api/v1/ext/mod_radiotherapy/ping", nil)
	reqNoCap.Header.Set("X-Facility-Id", facID)
	recNoCap := httptest.NewRecorder()
	r.ServeHTTP(recNoCap, reqNoCap)
	require.Equal(t, http.StatusForbidden, recNoCap.Code)
	require.Empty(t, reg.MenusForActor(context.Background(), facID, []string{"ADMIN"}))

	// 3) Flag ON + valid BAPETEN_BALIS capability -> 200 OK & menu visible
	caps["BAPETEN_BALIS"] = true
	reqReady := httptest.NewRequest(http.MethodGet, "/api/v1/ext/mod_radiotherapy/ping", nil)
	reqReady.Header.Set("X-Facility-Id", facID)
	recReady := httptest.NewRecorder()
	r.ServeHTTP(recReady, reqReady)
	require.Equal(t, http.StatusOK, recReady.Code)

	menus := reg.MenusForActor(context.Background(), facID, []string{"ADMIN"})
	require.Len(t, menus, 1)
	require.Equal(t, "mod_radiotherapy", menus[0].ModuleID)
}

type unguardedDialysisStub struct{}

func (unguardedDialysisStub) ID() string                              { return "mod_dialysis" }
func (unguardedDialysisStub) SchemaName() string                      { return "mod_dialysis" }
func (unguardedDialysisStub) Migrations() embed.FS                    { return embed.FS{} }
func (unguardedDialysisStub) FlagKey() string                         { return "mod_dialysis" }
func (unguardedDialysisStub) RequiredCapabilities() []string          { return nil }
func (unguardedDialysisStub) Permissions() []registry.PermissionDescriptor { return nil }
func (unguardedDialysisStub) Menus() []registry.MenuDescriptor        { return nil }
func (unguardedDialysisStub) FormTemplates() []registry.JSONSchemaTemplate { return nil }
func (unguardedDialysisStub) EventSubscriptions() []registry.NATSSubscriptionSpec {
	return nil
}
func (unguardedDialysisStub) RegisterHTTP(r chi.Router) {
	r.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func TestMandatoryCapabilityCannotBeBypassedByPlugin(t *testing.T) {
	t.Parallel()

	facID := "0193f100-0000-7000-8000-320900000001"
	eval := flags.NewStaticEvaluator(map[string]bool{"mod_dialysis": true})
	reg := registry.NewRegistry(eval, registry.DenyAllCapabilities{})
	require.NoError(t, reg.Register(unguardedDialysisStub{}))

	r := chi.NewRouter()
	reg.MountRoutes(r)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ext/mod_dialysis/ping", nil)
	req.Header.Set("X-Facility-Id", facID)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}
