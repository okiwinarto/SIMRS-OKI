package iam_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/iam"
)

func TestLocalPolicyEngine4DDecisions(t *testing.T) {
	t.Parallel()

	pdp := iam.NewLocalPolicyEngine()
	facID := uuid.Must(uuid.NewV7())
	unitCare := uuid.Must(uuid.NewV7())
	unitOther := uuid.Must(uuid.NewV7())
	patientID := uuid.Must(uuid.NewV7())

	clinician := &iam.Principal{
		ActorID:          uuid.Must(uuid.NewV7()),
		PractitionerID:   uuid.Must(uuid.NewV7()),
		FacilityIDs:      []uuid.UUID{facID},
		ActiveFacilityID: facID,
		UnitIDs:          []uuid.UUID{unitCare},
		Roles:            []string{"DPJP"},
		DS4PClearances:   []string{"N"},
	}

	// 1) Non-care-team clinician reading N record without BTG -> DENY (BOLA)
	d1, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:       clinician,
		ResourceKind:    "clinical_record",
		Action:          "read",
		FacilityID:      facID,
		PatientID:       patientID,
		UnitID:          unitOther,
		Sensitivity:     "N",
		CareTeamUnitIDs: []uuid.UUID{unitOther},
		CredentialValid: true,
	})
	require.NoError(t, err)
	require.False(t, d1.Allowed)

	// 2) Care-team clinician reading N record -> ALLOW
	d2, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:       clinician,
		ResourceKind:    "clinical_record",
		Action:          "read",
		FacilityID:      facID,
		PatientID:       patientID,
		UnitID:          unitCare,
		Sensitivity:     "N",
		CareTeamUnitIDs: []uuid.UUID{unitCare},
		CredentialValid: true,
	})
	require.NoError(t, err)
	require.True(t, d2.Allowed)

	// 3) Non-cleared care-team clinician reading R (TB-RO/Psikiatri) or V (HIV/VIP) -> DENY DS4P
	d3r, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:       clinician,
		ResourceKind:    "clinical_record",
		Action:          "read",
		FacilityID:      facID,
		PatientID:       patientID,
		UnitID:          unitCare,
		Sensitivity:     "R",
		CareTeamUnitIDs: []uuid.UUID{unitCare},
		CredentialValid: true,
	})
	require.NoError(t, err)
	require.False(t, d3r.Allowed)
	require.Equal(t, "DS4P_SEGMENT_DENIED", d3r.ReasonCode)

	d3v, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:       clinician,
		ResourceKind:    "clinical_record",
		Action:          "read",
		FacilityID:      facID,
		PatientID:       patientID,
		UnitID:          unitCare,
		Sensitivity:     "V",
		CareTeamUnitIDs: []uuid.UUID{unitCare},
		CredentialValid: true,
	})
	require.NoError(t, err)
	require.False(t, d3v.Allowed)
	require.Equal(t, "DS4P_SEGMENT_DENIED", d3v.ReasonCode)

	// 4) Active BTG grants temporary read on N/R/V for exact patient, denied when HasActiveBTG=false
	d4btg, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:       clinician,
		ResourceKind:    "clinical_record",
		Action:          "read",
		FacilityID:      facID,
		PatientID:       patientID,
		UnitID:          unitOther,
		Sensitivity:     "V",
		CareTeamUnitIDs: []uuid.UUID{unitOther},
		HasActiveBTG:    true,
		CredentialValid: true,
	})
	require.NoError(t, err)
	require.True(t, d4btg.Allowed)
	require.Equal(t, "BTG_EMERGENCY_READ_ALLOW", d4btg.ReasonCode)

	// 5) READ_ONLY_CLAIM_EVIDENCE: read clinical_record (N/R) ALLOWED, write/sign/order DENIED + violation
	coder := &iam.Principal{
		ActorID:          uuid.Must(uuid.NewV7()),
		FacilityIDs:      []uuid.UUID{facID},
		ActiveFacilityID: facID,
		Roles:            []string{"READ_ONLY_CLAIM_EVIDENCE"},
		DS4PClearances:   []string{"N", "R"},
	}
	d5read, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:    coder,
		ResourceKind: "clinical_record",
		Action:       "read",
		FacilityID:   facID,
		PatientID:    patientID,
		UnitID:       unitCare,
		Sensitivity:  "R",
	})
	require.NoError(t, err)
	require.True(t, d5read.Allowed)

	d5write, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:    coder,
		ResourceKind: "clinical_record",
		Action:       "update",
		FacilityID:   facID,
		PatientID:    patientID,
		UnitID:       unitCare,
		Sensitivity:  "N",
	})
	require.NoError(t, err)
	require.False(t, d5write.Allowed)
	require.True(t, d5write.RecordSecurityViolation)
	require.Equal(t, "READ_ONLY_MUTATION_FORBIDDEN", d5write.ReasonCode)

	// 5b) READ_ONLY_CLAIM_EVIDENCE without "R" clearance denied on sensitivity="R"
	coderNoR := &iam.Principal{
		ActorID:          uuid.Must(uuid.NewV7()),
		FacilityIDs:      []uuid.UUID{facID},
		ActiveFacilityID: facID,
		Roles:            []string{"READ_ONLY_CLAIM_EVIDENCE"},
		DS4PClearances:   []string{"N"},
	}
	d5noR, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:    coderNoR,
		ResourceKind: "clinical_record",
		Action:       "read",
		FacilityID:   facID,
		PatientID:    patientID,
		UnitID:       unitCare,
		Sensitivity:  "R",
	})
	require.NoError(t, err)
	require.False(t, d5noR.Allowed)
	require.Equal(t, "DS4P_SEGMENT_DENIED", d5noR.ReasonCode)

	// 6) PPDS_RESIDEN ordering/signing requires Co-Sign DPJP (Red Line #14)
	ppds := &iam.Principal{
		ActorID:          uuid.Must(uuid.NewV7()),
		FacilityIDs:      []uuid.UUID{facID},
		ActiveFacilityID: facID,
		UnitIDs:          []uuid.UUID{unitCare},
		Roles:            []string{"PPDS_RESIDEN"},
		DS4PClearances:   []string{"N"},
	}
	d6noCosign, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:       ppds,
		ResourceKind:    "clinical_order",
		Action:          "sign",
		FacilityID:      facID,
		PatientID:       patientID,
		UnitID:          unitCare,
		Sensitivity:     "N",
		CareTeamUnitIDs: []uuid.UUID{unitCare},
		HasDPJPCoSign:   false,
		CredentialValid: true,
	})
	require.NoError(t, err)
	require.False(t, d6noCosign.Allowed)
	require.Equal(t, "CO_SIGN_REQUIRED", d6noCosign.ReasonCode)

	d6withCosign, err := pdp.Evaluate(context.Background(), iam.AccessRequest{
		Principal:       ppds,
		ResourceKind:    "clinical_order",
		Action:          "sign",
		FacilityID:      facID,
		PatientID:       patientID,
		UnitID:          unitCare,
		Sensitivity:     "N",
		CareTeamUnitIDs: []uuid.UUID{unitCare},
		HasDPJPCoSign:   true,
		CredentialValid: true,
	})
	require.NoError(t, err)
	require.True(t, d6withCosign.Allowed)

	// 7) Least-privilege Front-Office & Red Line #15 protections
	readOnlyClaims := &iam.Principal{ActorID: uuid.Must(uuid.NewV7()), FacilityIDs: []uuid.UUID{facID}, ActiveFacilityID: facID, Roles: []string{"READ_ONLY_CLAIM_EVIDENCE"}}
	frontClerk := &iam.Principal{ActorID: uuid.Must(uuid.NewV7()), FacilityIDs: []uuid.UUID{facID}, ActiveFacilityID: facID, Roles: []string{"FRONT_OFFICE"}}
	komitePPI := &iam.Principal{ActorID: uuid.Must(uuid.NewV7()), FacilityIDs: []uuid.UUID{facID}, ActiveFacilityID: facID, Roles: []string{"KOMITE_PPI"}}

	for _, tc := range []struct {
		principal *iam.Principal
		action    string
		wantAllow bool
	}{
		{readOnlyClaims, "read_kris", true},
		{readOnlyClaims, "wristband_zpl", false},
		{frontClerk, "register", true},
		{frontClerk, "bed_ready", false},
		{frontClerk, "hvac_telemetry", false},
		{frontClerk, "bed_surge_approve", false},
		{komitePPI, "bed_surge_approve", true},
		{komitePPI, "hvac_telemetry", true},
	} {
		dec, fErr := pdp.Evaluate(context.Background(), iam.AccessRequest{
			Principal:    tc.principal,
			ResourceKind: "front_office",
			Action:       tc.action,
			FacilityID:   facID,
		})
		require.NoError(t, fErr)
		require.Equalf(t, tc.wantAllow, dec.Allowed, "action %s for roles %v", tc.action, tc.principal.Roles)
	}
}

func TestCerbosHTTPClientFailClosed(t *testing.T) {
	t.Parallel()

	facID := uuid.Must(uuid.NewV7())
	actor := &iam.Principal{
		ActorID:          uuid.Must(uuid.NewV7()),
		FacilityIDs:      []uuid.UUID{facID},
		ActiveFacilityID: facID,
		Roles:            []string{"DPJP"},
	}
	req := iam.AccessRequest{
		Principal:    actor,
		ResourceKind: "clinical_record",
		Action:       "read",
		FacilityID:   facID,
		PatientID:    uuid.Must(uuid.NewV7()),
		UnitID:       uuid.Must(uuid.NewV7()),
		Sensitivity:  "N",
	}

	// 1) Server returning HTTP 500 -> STRICT FAIL-CLOSED (DENY + error)
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer errSrv.Close()

	client500, err := iam.NewCerbosHTTPClient(errSrv.URL)
	require.NoError(t, err)
	dec500, evalErr := client500.Evaluate(context.Background(), req)
	require.Error(t, evalErr)
	require.False(t, dec500.Allowed)
	require.Equal(t, "PDP_UNAVAILABLE_FAIL_CLOSED", dec500.ReasonCode)

	// 2) Server returning valid EFFECT_ALLOW -> ALLOW
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/check/resources", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"results": []map[string]any{
				{
					"actions": map[string]string{
						"read": "EFFECT_ALLOW",
					},
				},
			},
		})
	}))
	defer okSrv.Close()

	clientOK, err := iam.NewCerbosHTTPClient(okSrv.URL)
	require.NoError(t, err)
	decOK, err := clientOK.Evaluate(context.Background(), req)
	require.NoError(t, err)
	require.True(t, decOK.Allowed)

	// 3) Cross-facility BOLA blocked BEFORE contacting Cerbos server
	otherFac := uuid.Must(uuid.NewV7())
	reqCross := req
	reqCross.FacilityID = otherFac
	decCross, err := clientOK.Evaluate(context.Background(), reqCross)
	require.NoError(t, err)
	require.False(t, decCross.Allowed)
	require.Equal(t, "CROSS_FACILITY_BOLA", decCross.ReasonCode)
	require.True(t, decCross.RecordSecurityViolation)
}

func TestCerbosYAMLPoliciesParseAndContainMandatoryRules(t *testing.T) {
	t.Parallel()

	policyFS := os.DirFS("../../../../../../cerbos/policies")
	expectedFiles := []string{
		"derived_roles_simrs.yaml",
		"clinical_record.yaml",
		"clinical_order.yaml",
		"claim_workbench.yaml",
		"break_the_glass.yaml",
		"front_office.yaml",
	}

	var combinedText string
	for _, name := range expectedFiles {
		raw, err := fs.ReadFile(policyFS, name)
		require.NoError(t, err)
		var parsed map[string]any
		require.NoError(t, yaml.Unmarshal(raw, &parsed), "invalid YAML in %s", name)
		require.Equal(t, "api.cerbos.dev/v1", parsed["apiVersion"])

		if rp, ok := parsed["resourcePolicy"].(map[string]any); ok {
			if rules, ok := rp["rules"].([]any); ok {
				for _, rRaw := range rules {
					rule, _ := rRaw.(map[string]any)
					if rule["effect"] == "EFFECT_ALLOW" {
						derived, hasDerived := rule["derivedRoles"].([]any)
						roles, hasRoles := rule["roles"].([]any)
						require.False(t, hasDerived && hasRoles, "%s rule mixes derivedRoles and roles (OR bypass risk)", name)
						if hasDerived {
							require.LessOrEqual(t, len(derived), 1, "%s rule lists >1 derivedRoles (OR bypass risk)", name)
						}
						_ = roles
					}
				}
			}
		}

		combinedText += string(raw)
	}

	require.Contains(t, combinedText, "READ_ONLY_CLAIM_EVIDENCE")
	require.Contains(t, combinedText, "EFFECT_DENY")
	require.Contains(t, combinedText, `"N", "R", "V"`)
	require.Contains(t, combinedText, "PPDS_RESIDEN")
}
