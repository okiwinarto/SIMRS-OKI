// Package registry implements the Extension SPI for Wave 2 Quick-Win and 26 dormant modules (ADR-005).
package registry

import (
	"context"
	"embed"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/flags"
	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
)

// CanonicalModuleIDs lists all 29 modular extensions authorized by ADR-005 / FR-125 (3 Wave-2 Quick-Wins + 26 Dormant).
var CanonicalModuleIDs = []string{
	// Wave 2 Quick-Win
	"mod_mcu",
	"mod_executive",
	"mod_travel_vac",
	// 26 Dormant Phase 3-4 Expansion Modules
	"mod_cathlab",
	"mod_iccu",
	"mod_cardio_diag",
	"mod_chemo",
	"mod_radiotherapy",
	"mod_mdt",
	"mod_palliative",
	"mod_nucmed",
	"mod_btkv",
	"mod_stroke",
	"mod_endoscopy",
	"mod_urology",
	"mod_dialysis",
	"mod_sleeplab",
	"mod_pft_adv",
	"mod_genomics",
	"mod_hbot",
	"mod_nicu_picu",
	"mod_child_dev",
	"mod_ivf",
	"mod_geriatric",
	"mod_wound_aesthetic",
	"mod_transplant",
	"mod_homecare",
	"mod_academic",
	"mod_mobile_clinic",
}

// MandatoryCapabilities enforces non-bypassable regulatory gates per module ID (ADR-005 / FR-125 / Gate 3).
var MandatoryCapabilities = map[string][]string{
	"mod_mcu":          {"DPIA_GATE_2"},
	"mod_cathlab":      {"BAPETEN_BALIS"},
	"mod_radiotherapy": {"BAPETEN_BALIS"},
	"mod_nucmed":       {"BAPETEN_BALIS"},
	"mod_dialysis":     {"IZIN_DIALISIS_KEMENKES", "FRISTA_MANDATORY"},
	"mod_genomics":     {"DPIA_GATE_4", "KOMITE_ETIK_MTA"},
	"mod_academic":     {"DPJP_COSIGN_MANDATORY"},
	"mod_mobile_clinic": {"BAPETEN_BALIS", "TPM_LUKS2"},
}

// PermissionDescriptor declares a module RBAC/ABAC permission entry.
type PermissionDescriptor struct {
	Code        string
	Description string
}

// MenuDescriptor declares a navigation menu entry exposed to apps/simrs-desk when unlocked.
type MenuDescriptor struct {
	ModuleID   string
	Key        string
	Label      string
	Route      string
	Permission string
}

// JSONSchemaTemplate identifies a versioned Dynamic JSON Schema form provided by an extension module.
type JSONSchemaTemplate struct {
	TemplateID string
	Version    string
}

// NATSSubscriptionSpec describes an asynchronous JetStream consumer owned by a module.
type NATSSubscriptionSpec struct {
	Subject string
	Durable string
}

// ModulePlugin defines the Extension SPI contract specified in TDD.md §2.2 & FR-125.
type ModulePlugin interface {
	ID() string
	SchemaName() string
	Migrations() embed.FS
	FlagKey() string
	RequiredCapabilities() []string
	Permissions() []PermissionDescriptor
	Menus() []MenuDescriptor
	FormTemplates() []JSONSchemaTemplate
	RegisterHTTP(r chi.Router)
	EventSubscriptions() []NATSSubscriptionSpec
}

// CapabilityChecker validates mandatory regulatory/license prerequisites (e.g. BAPETEN BALIS, DPIA Gate #2).
type CapabilityChecker interface {
	HasCapabilities(ctx context.Context, facilityID string, required []string) bool
}

// DenyAllCapabilities fails closed until verified license/DPIA grants are persisted.
type DenyAllCapabilities struct{}

// HasCapabilities returns true only when a module requires no special license/DPIA prerequisite.
func (DenyAllCapabilities) HasCapabilities(_ context.Context, _ string, required []string) bool {
	return len(required) == 0
}

// Registry coordinates registered extension plugins and gates their routes/menus behind Flipt + capabilities.
type Registry struct {
	eval    flags.FlagEvaluator
	caps    CapabilityChecker
	plugins []ModulePlugin
	byID    map[string]ModulePlugin
}

// NewRegistry builds a fail-closed extension registry.
func NewRegistry(eval flags.FlagEvaluator, caps CapabilityChecker) *Registry {
	if eval == nil {
		eval = flags.NewStaticEvaluator(nil)
	}
	if caps == nil {
		caps = DenyAllCapabilities{}
	}
	return &Registry{
		eval: eval,
		caps: caps,
		byID: make(map[string]ModulePlugin),
	}
}

// Register validates plugin identity against CanonicalModuleIDs and stores it in the registry.
func (reg *Registry) Register(plugin ModulePlugin) error {
	if plugin == nil {
		return fmt.Errorf("cannot register nil module plugin")
	}
	id := plugin.ID()
	if !slices.Contains(CanonicalModuleIDs, id) {
		return fmt.Errorf("module ID %q is not part of CanonicalModuleIDs (ADR-005)", id)
	}
	if _, exists := reg.byID[id]; exists {
		return fmt.Errorf("duplicate module registration for %q", id)
	}
	reg.byID[id] = plugin
	reg.plugins = append(reg.plugins, plugin)
	return nil
}

// MountRoutes attaches every registered module under /api/v1/ext/{moduleID} guarded by RequireModuleEnabled.
func (reg *Registry) MountRoutes(r chi.Router) {
	r.Route("/api/v1/ext", func(extRouter chi.Router) {
		for _, plugin := range reg.plugins {
			p := plugin
			extRouter.Route("/"+p.ID(), func(modRouter chi.Router) {
				modRouter.Use(RequireModuleEnabled(reg.eval, reg.caps, p))
				p.RegisterHTTP(modRouter)
			})
		}
	})
}

// MenusForActor returns only menus of modules active for facilityID with all required capabilities satisfied.
func (reg *Registry) MenusForActor(ctx context.Context, facilityID string, _ []string) []MenuDescriptor {
	var active []MenuDescriptor
	for _, plugin := range reg.plugins {
		if !reg.isModuleReady(ctx, facilityID, plugin) {
			continue
		}
		active = append(active, plugin.Menus()...)
	}
	return active
}

func (reg *Registry) isModuleReady(ctx context.Context, facilityID string, plugin ModulePlugin) bool {
	if strings.TrimSpace(facilityID) == "" {
		return false
	}
	if !reg.eval.IsEnabled(ctx, plugin.FlagKey(), facilityID) {
		return false
	}
	return reg.caps.HasCapabilities(ctx, facilityID, effectiveCapabilities(plugin))
}

// effectiveCapabilities merges framework-enforced MandatoryCapabilities with plugin-declared gates.
func effectiveCapabilities(plugin ModulePlugin) []string {
	req := slices.Clone(plugin.RequiredCapabilities())
	for _, mandatory := range MandatoryCapabilities[plugin.ID()] {
		if !slices.Contains(req, mandatory) {
			req = append(req, mandatory)
		}
	}
	return req
}

// RequireModuleEnabled blocks dormant or unlicensed extension endpoints with HTTP 403 RFC 9457.
func RequireModuleEnabled(eval flags.FlagEvaluator, caps CapabilityChecker, plugin ModulePlugin) func(http.Handler) http.Handler {
	if eval == nil {
		eval = flags.NewStaticEvaluator(nil)
	}
	if caps == nil {
		caps = DenyAllCapabilities{}
	}
	requiredCaps := effectiveCapabilities(plugin)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			facilityID := strings.TrimSpace(r.Header.Get("X-Facility-Id"))
			if facilityID == "" || !eval.IsEnabled(r.Context(), plugin.FlagKey(), facilityID) || !caps.HasCapabilities(r.Context(), facilityID, requiredCaps) {
				httpplatform.WriteProblem(
					w,
					r,
					http.StatusForbidden,
					"Feature Disabled",
					"Modul ekspansi belum diaktifkan atau prasyarat izin regulasi belum terpenuhi (ADR-005 / Gate 3).",
					"https://simrs.sidawangi.local/errors/feature-disabled",
					httpplatform.Violation{
						Field:   "module",
						Code:    "FEATURE_DISABLED",
						Message: plugin.ID(),
					},
				)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
