package iam

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// AccessRequest carries the 4D authorization inputs (RBAC, ABAC, ReBAC CareTeam, DS4P).
type AccessRequest struct {
	Principal       *Principal
	ResourceKind    string
	Action          string
	FacilityID      uuid.UUID
	PatientID       uuid.UUID
	UnitID          uuid.UUID
	Sensitivity     string
	CareTeamUnitIDs []uuid.UUID
	HasActiveBTG    bool
	HasDPJPCoSign   bool
	CredentialValid bool
}

// PolicyDecision captures the fail-closed PDP verdict and audit reason.
type PolicyDecision struct {
	Allowed                 bool
	ReasonCode              string
	ReasonDetail            string
	RecordSecurityViolation bool
}

// PolicyEvaluator defines the unified authorization interface backed by Cerbos or LocalPolicyEngine.
type PolicyEvaluator interface {
	Evaluate(ctx context.Context, req AccessRequest) (PolicyDecision, error)
}

// LocalPolicyEngine enforces exact Go-native parity with cerbos/policies/*.yaml.
type LocalPolicyEngine struct{}

func NewLocalPolicyEngine() *LocalPolicyEngine {
	return &LocalPolicyEngine{}
}

func (e *LocalPolicyEngine) Evaluate(_ context.Context, req AccessRequest) (PolicyDecision, error) {
	if req.Principal == nil {
		return deny("UNAUTHENTICATED", "Principal tidak ditemukan", false), nil
	}
	if req.FacilityID == uuid.Nil || !req.Principal.HasFacility(req.FacilityID) ||
		(req.Principal.ActiveFacilityID != uuid.Nil && req.Principal.ActiveFacilityID != req.FacilityID) {
		return deny("CROSS_FACILITY_BOLA", "Akses lintas fasilitas ditolak", true), nil
	}

	kind := strings.ToLower(strings.TrimSpace(req.ResourceKind))
	action := strings.ToLower(strings.TrimSpace(req.Action))
	sensitivity := strings.ToUpper(strings.TrimSpace(req.Sensitivity))
	if sensitivity == "" {
		sensitivity = "N"
	}

	switch kind {
	case "claim_workbench":
		return evaluateClaimWorkbench(req.Principal, action), nil
	case "break_the_glass":
		return evaluateBTGPolicy(req.Principal, action), nil
	case "front_office":
		return evaluateFrontOffice(req.Principal, action), nil
	case "clinical_record", "clinical_order":
		return evaluateClinicalAccess(req, kind, action, sensitivity), nil
	default:
		return deny("UNKNOWN_RESOURCE", "Jenis resource otorisasi tidak dikenal", false), nil
	}
}

func evaluateClaimWorkbench(p *Principal, action string) PolicyDecision {
	switch action {
	case "write_cppt", "sign_clinical", "edit_medical_record":
		return deny("READ_ONLY_MUTATION_FORBIDDEN", "Pelanggaran Red Line #15: Casemix dilarang memodifikasi RME klinis.", true)
	case "read", "preview", "query_dpjp":
		if p.HasRole("READ_ONLY_CLAIM_EVIDENCE") {
			return allow("CLAIM_WORKBENCH_ALLOW", "Akses workbench casemix diizinkan")
		}
		return deny("ROLE_FORBIDDEN", "Hanya peran casemix terotorisasi yang dapat membuka workbench klaim", false)
	default:
		return deny("ACTION_FORBIDDEN", "Aksi tidak diizinkan pada claim_workbench", false)
	}
}

func evaluateBTGPolicy(p *Principal, action string) PolicyDecision {
	switch action {
	case "activate":
		if hasAnyRole(p, "DPJP", "PERAWAT", "APOTEKER", "PPDS_RESIDEN") {
			if p.ACR != StepUpACR {
				return deny("STEP_UP_REQUIRED", "Aktivasi Break-the-Glass wajib step-up FIDO2/NFC", true)
			}
			return allow("BTG_ACTIVATE_ALLOW", "Aktor memenuhi syarat step-up aktivasi Break-the-Glass")
		}
		return deny("ROLE_FORBIDDEN", "Peran tidak diizinkan mengaktifkan Break-the-Glass", true)
	case "review", "revoke":
		if p.HasRole("DPO_PPDP") {
			return allow("BTG_DPO_ALLOW", "Akses audit/revokasi DPO diizinkan")
		}
		return deny("ROLE_FORBIDDEN", "Hanya DPO/PPDP yang berwenang mereview atau mencabut BTG", true)
	default:
		return deny("ACTION_FORBIDDEN", "Aksi break_the_glass tidak dikenal", false)
	}
}

func evaluateFrontOffice(p *Principal, action string) PolicyDecision {
	if p.HasRole("READ_ONLY_CLAIM_EVIDENCE") && action != "search" && action != "read_kris" {
		return deny("READ_ONLY_MUTATION_FORBIDDEN", "Pelanggaran Red Line #15: Token READ_ONLY_CLAIM_EVIDENCE dilarang mengakses gelang/mutasi EMPI, Antrol, atau Bed KRIS.", true)
	}
	switch action {
	case "search", "read_kris":
		if hasAnyRole(p, "FRONT_OFFICE", "EMPI_STEWARD", "DPJP", "PERAWAT", "KOMITE_PPI", "KABID_YANMED", "APOTEKER", "READ_ONLY_CLAIM_EVIDENCE") {
			return allow("FRONT_OFFICE_READ_ALLOW", "Akses baca data Front-Office/KRIS diizinkan")
		}
		return deny("ROLE_FORBIDDEN", "Peran tidak memiliki hak baca layanan Front-Office/KRIS", true)
	case "merge", "unmerge":
		if p.HasRole("EMPI_STEWARD") {
			return allow("EMPI_STEWARD_ALLOW", "Aksi merge/unmerge EMPI diizinkan untuk EMPI_STEWARD")
		}
		return deny("EMPI_STEWARD_REQUIRED", "Hanya peran EMPI_STEWARD (Kepala RM) yang berwenang melakukan merge/unmerge EMPI", true)
	case "register", "quick_mrx", "checkin", "consent_record", "wristband_zpl":
		if hasAnyRole(p, "FRONT_OFFICE", "EMPI_STEWARD", "PERAWAT", "DPJP") {
			return allow("FRONT_OFFICE_REG_ALLOW", "Aksi registrasi, check-in, consent, atau gelang diizinkan")
		}
		return deny("ROLE_FORBIDDEN", "Peran tidak berwenang untuk aksi registrasi/consent/gelang Front-Office", true)
	case "antrol_task":
		if hasAnyRole(p, "FRONT_OFFICE", "PERAWAT", "DPJP", "APOTEKER") {
			return allow("ANTROL_TASK_ALLOW", "Aksi pembaruan Task Antrol diizinkan")
		}
		return deny("ROLE_FORBIDDEN", "Peran tidak berwenang memperbarui Task Antrol", true)
	case "bed_allocate", "bed_transfer", "discharge_lounge":
		if hasAnyRole(p, "FRONT_OFFICE", "PERAWAT", "DPJP", "KOMITE_PPI", "KABID_YANMED") {
			return allow("BED_PLACEMENT_ALLOW", "Aksi penempatan/transfer/discharge lounge bed diizinkan")
		}
		return deny("ROLE_FORBIDDEN", "Peran tidak berwenang mengelola penempatan tempat tidur", true)
	case "bed_ready":
		if hasAnyRole(p, "PERAWAT", "KOMITE_PPI", "KABID_YANMED") {
			return allow("BED_READY_ALLOW", "Dekontaminasi selesai & kesiapan bed diizinkan untuk Perawat/PPI/Kabid Yanmed")
		}
		return deny("ROLE_FORBIDDEN", "Hanya PERAWAT, KOMITE_PPI, atau KABID_YANMED yang dapat menyatakan bed siap pakai", true)
	case "bed_manage", "hvac_telemetry", "bed_surge_approve":
		if hasAnyRole(p, "KOMITE_PPI", "KABID_YANMED") {
			return allow("BED_GOVERNANCE_ALLOW", "Aksi tata kelola kamar/HVAC/persetujuan surge PPI & Yanmed diizinkan")
		}
		return deny("ROLE_FORBIDDEN", "Hanya KOMITE_PPI atau KABID_YANMED yang berwenang melakukan aksi ini", true)
	case "bed_surge_request":
		if hasAnyRole(p, "DPJP", "PERAWAT", "KOMITE_PPI", "KABID_YANMED") {
			return allow("BED_SURGE_REQUEST_ALLOW", "Pengajuan permintaan surge override kohort diizinkan")
		}
		return deny("ROLE_FORBIDDEN", "Peran tidak berwenang mengajukan permintaan surge override", true)
	default:
		return deny("ACTION_FORBIDDEN", "Aksi front_office tidak dikenal (fail-closed)", false)
	}
}

func evaluateClinicalAccess(req AccessRequest, kind, action, sensitivity string) PolicyDecision {
	p := req.Principal

	// Red Line #15: READ_ONLY_CLAIM_EVIDENCE unconditionally overrides write/order roles.
	if p.HasRole("READ_ONLY_CLAIM_EVIDENCE") && (kind == "clinical_order" || action != "read") {
		return deny("READ_ONLY_MUTATION_FORBIDDEN", "Pelanggaran Red Line #15: Token READ_ONLY_CLAIM_EVIDENCE dilarang melakukan mutasi RME/order.", true)
	}
	if p.HasRole("READ_ONLY_CLAIM_EVIDENCE") && !hasClinicalPracticeRole(p) {
		if sensitivity == "N" || (sensitivity == "R" && p.HasDS4PClearance("R")) {
			return allow("READ_ONLY_CLAIM_EVIDENCE_ALLOW", "Akses baca bukti klaim diizinkan dalam lingkup episode")
		}
		return deny("DS4P_SEGMENT_DENIED", "Segmen DS4P ("+sensitivity+") melebihi clearance READ_ONLY_CLAIM_EVIDENCE", false)
	}

	if !hasClinicalPracticeRole(p) {
		return deny("ROLE_FORBIDDEN", "Aktor tidak memiliki peran klinis untuk mengakses RME", true)
	}

	if kind == "clinical_record" && action == "read" {
		if req.HasActiveBTG && req.PatientID != uuid.Nil {
			return allow("BTG_EMERGENCY_READ_ALLOW", "Akses baca darurat Break-the-Glass aktif")
		}
		if !isCareTeamMember(p, req.UnitID, req.CareTeamUnitIDs) {
			return deny("CARE_TEAM_BOLA_DENIED", "Aktor bukan anggota tim perawatan aktif (ReBAC CareTeam/Unit tidak cocok)", true)
		}
		if !p.HasDS4PClearance(sensitivity) {
			return deny("DS4P_SEGMENT_DENIED", "Segmen sensitivitas DS4P ("+sensitivity+") melebihi clearance aktor", true)
		}
		return allow("CARE_TEAM_READ_ALLOW", "Akses baca RME terverifikasi 4 dimensi")
	}

	if action == "create" || action == "update" || action == "sign" || action == "order" {
		if !hasClinicalWriteRole(p) {
			return deny("ROLE_FORBIDDEN", "Peran aktor hanya memiliki hak baca pada tindakan ini", true)
		}
		// Red Line #14: Student/PPDS must have DPJP Co-Sign before signing or ordering.
		if p.HasRole("PPDS_RESIDEN") && !p.HasRole("DPJP") && !req.HasDPJPCoSign {
			return deny("CO_SIGN_REQUIRED", "Pelanggaran Red Line #14: Eksekusi peserta didik/PPDS wajib Co-Sign DPJP", true)
		}
		if !isCareTeamMember(p, req.UnitID, req.CareTeamUnitIDs) {
			return deny("CARE_TEAM_BOLA_DENIED", "Penulisan RME/order ditolak untuk unit di luar penugasan perawatan aktif", true)
		}
		if !p.HasDS4PClearance(sensitivity) {
			return deny("DS4P_SEGMENT_DENIED", "Segmen sensitivitas DS4P ("+sensitivity+") melebihi clearance penulisan", true)
		}
		if !req.CredentialValid {
			return deny("CREDENTIAL_EXPIRED_OR_INACTIVE", "Kredensial STR/SIP/RKK tidak aktif", true)
		}
		return allow("CLINICAL_WRITE_ALLOW", "Aksi penulisan/order klinis terverifikasi")
	}

	return deny("ACTION_FORBIDDEN", "Aksi klinis tidak diizinkan secara default (fail-closed)", false)
}

func isCareTeamMember(p *Principal, resourceUnit uuid.UUID, careTeamUnits []uuid.UUID) bool {
	if resourceUnit != uuid.Nil && p.HasUnit(resourceUnit) {
		return true
	}
	for _, cu := range careTeamUnits {
		if p.HasUnit(cu) {
			return true
		}
	}
	return false
}

func hasAnyRole(p *Principal, roles ...string) bool {
	for _, r := range roles {
		if p.HasRole(r) {
			return true
		}
	}
	return false
}

func hasClinicalPracticeRole(p *Principal) bool {
	return hasAnyRole(p, "DPJP", "PERAWAT", "APOTEKER", "ANALIS_LAB", "RADIOGRAFER", "PPDS_RESIDEN")
}

func hasClinicalWriteRole(p *Principal) bool {
	return hasAnyRole(p, "DPJP", "PERAWAT", "APOTEKER", "RADIOGRAFER", "PPDS_RESIDEN")
}

func allow(code, detail string) PolicyDecision {
	return PolicyDecision{
		Allowed:      true,
		ReasonCode:   code,
		ReasonDetail: detail,
	}
}

func deny(code, detail string, violation bool) PolicyDecision {
	return PolicyDecision{
		Allowed:                 false,
		ReasonCode:              code,
		ReasonDetail:            detail,
		RecordSecurityViolation: violation,
	}
}

func stringsFromUUIDs(ids []uuid.UUID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != uuid.Nil {
			out = append(out, id.String())
		}
	}
	return out
}

func nonEmptyAction(a string) string {
	t := strings.ToLower(strings.TrimSpace(a))
	if t == "" {
		return "read"
	}
	return t
}

func slicesCloneOrEmpty(s []string) []string {
	if len(s) == 0 {
		return []string{}
	}
	return slices.Clone(s)
}
