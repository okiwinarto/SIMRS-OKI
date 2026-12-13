// Package mod_stub_dormant registers placeholder Extension SPI modules locked OFF in Wave 1 (ADR-005).
package mod_stub_dormant

import (
	"embed"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/registry"
)

type dormantStub struct {
	id           string
	schema       string
	capabilities []string
	label        string
}

// NewRadiotherapyStubPlugin returns the dormant mod_radiotherapy stub requiring BAPETEN BALIS license gate.
func NewRadiotherapyStubPlugin() registry.ModulePlugin {
	return &dormantStub{
		id:           "mod_radiotherapy",
		schema:       "mod_radiotherapy",
		capabilities: []string{"BAPETEN_BALIS"},
		label:        "Radioterapi Onkologi",
	}
}

// NewMCUStubPlugin returns the Wave 2 Quick-Win mod_mcu stub requiring DPIA Gate #2 approval.
func NewMCUStubPlugin() registry.ModulePlugin {
	return &dormantStub{
		id:           "mod_mcu",
		schema:       "mod_mcu",
		capabilities: []string{"DPIA_GATE_2"},
		label:        "MCU Korporasi Rebana",
	}
}

func (d *dormantStub) ID() string                     { return d.id }
func (d *dormantStub) SchemaName() string             { return d.schema }
func (d *dormantStub) Migrations() embed.FS           { return embed.FS{} }
func (d *dormantStub) FlagKey() string                { return d.id }
func (d *dormantStub) RequiredCapabilities() []string { return d.capabilities }

func (d *dormantStub) Permissions() []registry.PermissionDescriptor {
	return []registry.PermissionDescriptor{
		{Code: d.id + ".read", Description: "Akses modul " + d.label},
	}
}

func (d *dormantStub) Menus() []registry.MenuDescriptor {
	return []registry.MenuDescriptor{
		{ModuleID: d.id, Key: d.id, Label: d.label, Route: "/ext/" + d.id, Permission: d.id + ".read"},
	}
}

func (d *dormantStub) FormTemplates() []registry.JSONSchemaTemplate        { return nil }
func (d *dormantStub) EventSubscriptions() []registry.NATSSubscriptionSpec { return nil }

func (d *dormantStub) RegisterHTTP(r chi.Router) {
	r.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"active"}`))
	})
}
