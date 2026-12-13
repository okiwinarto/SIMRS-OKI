package iam

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
)

// RouterConfig provides dependencies for protected IAM and clinical authorization endpoints.
type RouterConfig struct {
	Verifier        *OIDCVerifier
	PDP             PolicyEvaluator
	CredGate        *CredentialGate
	BTG             *BTGService
	ViolationLogger SecurityViolationLogger
	Now             func() time.Time
}

// MountRoutes attaches OIDC-authenticated IAM, Break-the-Glass, and guarded clinical routes.
func MountRoutes(r chi.Router, cfg RouterConfig) {
	if cfg.PDP == nil {
		cfg.PDP = NewLocalPolicyEngine()
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}

	r.Group(func(pr chi.Router) {
		pr.Use(OIDCAuthMiddleware(cfg.Verifier, cfg.ViolationLogger))

		pr.Get("/api/v1/iam/me", func(w http.ResponseWriter, req *http.Request) {
			p, ok := PrincipalFromContext(req.Context())
			if !ok {
				httpplatform.WriteProblem(w, req, http.StatusUnauthorized, "Tidak Terautentikasi", "Sesi pengguna tidak ditemukan.", "urn:simrs:err:unauthenticated")
				return
			}
			writeIAMJSON(w, http.StatusOK, map[string]any{
				"actor_id":           p.ActorID.String(),
				"practitioner_id":    p.PractitionerID.String(),
				"active_facility_id": p.ActiveFacilityID.String(),
				"roles":              slicesCloneOrEmpty(p.Roles),
				"ds4p_clearances":    slicesCloneOrEmpty(p.DS4PClearances),
				"unit_ids":           stringsFromUUIDs(p.UnitIDs),
				"acr":                p.ACR,
			})
		})

		pr.Post("/api/v1/iam/break-the-glass", func(w http.ResponseWriter, req *http.Request) {
			p, ok := PrincipalFromContext(req.Context())
			if !ok {
				httpplatform.WriteProblem(w, req, http.StatusUnauthorized, "Tidak Terautentikasi", "Sesi pengguna tidak ditemukan.", "urn:simrs:err:unauthenticated")
				return
			}

			var body BTGActivateRequest
			if err := json.NewDecoder(http.MaxBytesReader(w, req.Body, 64<<10)).Decode(&body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Tidak Valid", "Format JSON aktivasi Break-the-Glass tidak valid.", "urn:simrs:err:invalid-json")
				return
			}

			if ctxPatient := strings.TrimSpace(req.Header.Get("X-Context-Patient-Id")); ctxPatient != "" {
				if parsedCtx, err := uuid.Parse(ctxPatient); err != nil || parsedCtx != body.PatientID {
					httpplatform.WriteProblem(w, req, http.StatusConflict, "Patient Context Mismatch", "Header X-Context-Patient-Id tidak cocok dengan patient_id target Break-the-Glass.", "urn:simrs:err:patient-context-mismatch")
					return
				}
			}

			res, err := cfg.BTG.Activate(req.Context(), p, body, nowFn())
			if err != nil {
				switch {
				case errors.Is(err, ErrStepUpRequired):
					httpplatform.WriteProblem(w, req, http.StatusForbidden, "Step-Up MFA Diperlukan", "Aktivasi Break-the-Glass mewajibkan autentikasi ulang FIDO2 atau Smartcard NFC dalam 5 menit terakhir.", "urn:simrs:err:step-up-required")
				case errors.Is(err, ErrBTGForbidden):
					httpplatform.WriteProblem(w, req, http.StatusForbidden, "Akses Break-the-Glass Ditolak", "Peran akun tidak memiliki kewenangan aktivasi Break-the-Glass.", "urn:simrs:err:btg-forbidden")
				case errors.Is(err, ErrInvalidBTGInput):
					httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Permintaan Break-the-Glass Tidak Valid", err.Error(), "urn:simrs:err:invalid-btg-request")
				default:
					httpplatform.WriteProblem(w, req, http.StatusInternalServerError, "Gagal Mengaktifkan Break-the-Glass", "Terjadi kegagalan penyimpanan audit darurat.", "urn:simrs:err:btg-failed")
				}
				return
			}

			writeIAMJSON(w, http.StatusCreated, res)
		})

		pr.Get("/api/v1/clinical/patients/{patient_id}/records", func(w http.ResponseWriter, req *http.Request) {
			p, ok := PrincipalFromContext(req.Context())
			if !ok {
				httpplatform.WriteProblem(w, req, http.StatusUnauthorized, "Tidak Terautentikasi", "Sesi pengguna tidak ditemukan.", "urn:simrs:err:unauthenticated")
				return
			}

			patientID, err := uuid.Parse(chi.URLParam(req, "patient_id"))
			if err != nil || patientID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Pasien Tidak Valid", "Parameter patient_id harus UUID yang sah.", "urn:simrs:err:invalid-patient-id")
				return
			}

			var unitID uuid.UUID
			if rawUnit := strings.TrimSpace(req.URL.Query().Get("unit_id")); rawUnit != "" {
				parsedUnit, uErr := uuid.Parse(rawUnit)
				if uErr != nil {
					httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Unit Tidak Valid", "Parameter unit_id harus UUID yang sah.", "urn:simrs:err:invalid-unit-id")
					return
				}
				unitID = parsedUnit
			}

			sensitivity := strings.ToUpper(strings.TrimSpace(req.URL.Query().Get("sensitivity")))
			if sensitivity == "" {
				sensitivity = "N"
			}

			hasActiveBTG := false
			if rawBTG := strings.TrimSpace(req.Header.Get("X-BTG-Grant-Id")); rawBTG != "" && cfg.BTG != nil {
				if btgUUID, bErr := uuid.Parse(rawBTG); bErr == nil {
					active, vErr := cfg.BTG.ValidateActiveGrant(req.Context(), p.ActiveFacilityID, p.ActorID, patientID, btgUUID, nowFn())
					if vErr == nil && active {
						hasActiveBTG = true
					}
				}
			}

			dec, evalErr := cfg.PDP.Evaluate(req.Context(), AccessRequest{
				Principal:       p,
				ResourceKind:    "clinical_record",
				Action:          "read",
				FacilityID:      p.ActiveFacilityID,
				PatientID:       patientID,
				UnitID:          unitID,
				Sensitivity:     sensitivity,
				CareTeamUnitIDs: []uuid.UUID{unitID},
				HasActiveBTG:    hasActiveBTG,
				CredentialValid: true,
			})
			if evalErr != nil || !dec.Allowed {
				if dec.RecordSecurityViolation && cfg.ViolationLogger != nil {
					actorCopy := p.ActorID
					_ = cfg.ViolationLogger.LogViolation(req.Context(), SecurityViolationRecord{
						FacilityID:      p.ActiveFacilityID,
						ActorID:         &actorCopy,
						ViolationCode:   dec.ReasonCode,
						ResourcePath:    req.URL.Path,
						HttpMethod:      req.Method,
						DetailSanitized: dec.ReasonDetail,
						CorrelationID:   req.Header.Get("X-Correlation-Id"),
					})
				}
				httpplatform.WriteProblem(w, req, http.StatusForbidden, "Akses RME Ditolak", dec.ReasonDetail, "urn:simrs:err:access-denied")
				return
			}

			writeIAMJSON(w, http.StatusOK, map[string]any{
				"patient_id":    patientID.String(),
				"facility_id":   p.ActiveFacilityID.String(),
				"sensitivity":   sensitivity,
				"decision_code": dec.ReasonCode,
				"btg_active":    hasActiveBTG,
			})
		})

		pr.Post("/api/v1/clinical/patients/{patient_id}/orders", func(w http.ResponseWriter, req *http.Request) {
			p, ok := PrincipalFromContext(req.Context())
			if !ok {
				httpplatform.WriteProblem(w, req, http.StatusUnauthorized, "Tidak Terautentikasi", "Sesi pengguna tidak ditemukan.", "urn:simrs:err:unauthenticated")
				return
			}

			patientID, err := uuid.Parse(chi.URLParam(req, "patient_id"))
			if err != nil || patientID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Pasien Tidak Valid", "Parameter patient_id harus UUID yang sah.", "urn:simrs:err:invalid-patient-id")
				return
			}

			var body struct {
				UnitID            uuid.UUID          `json:"unit_id"`
				Sensitivity       string             `json:"sensitivity"`
				ActionKind        ClinicalActionKind `json:"action_kind"`
				CoSignedByDPJPID  *uuid.UUID         `json:"co_signed_by_dpjp_id"`
				Summary           string             `json:"summary"`
			}
			if dErr := json.NewDecoder(http.MaxBytesReader(w, req.Body, 64<<10)).Decode(&body); dErr != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Order Tidak Valid", "Format JSON order klinis tidak valid.", "urn:simrs:err:invalid-json")
				return
			}

			sensitivity := strings.ToUpper(strings.TrimSpace(body.Sensitivity))
			if sensitivity == "" {
				sensitivity = "N"
			}
			hasCoSign := body.CoSignedByDPJPID != nil && *body.CoSignedByDPJPID != uuid.Nil

			// Evaluate RBAC / ReBAC CareTeam / DS4P / READ_ONLY_CLAIM_EVIDENCE / Co-Sign first.
			dec, evalErr := cfg.PDP.Evaluate(req.Context(), AccessRequest{
				Principal:       p,
				ResourceKind:    "clinical_order",
				Action:          "order",
				FacilityID:      p.ActiveFacilityID,
				PatientID:       patientID,
				UnitID:          body.UnitID,
				Sensitivity:     sensitivity,
				CareTeamUnitIDs: []uuid.UUID{body.UnitID},
				HasDPJPCoSign:   hasCoSign,
				CredentialValid: true,
			})
			if evalErr != nil || !dec.Allowed {
				if dec.RecordSecurityViolation && cfg.ViolationLogger != nil {
					actorCopy := p.ActorID
					_ = cfg.ViolationLogger.LogViolation(req.Context(), SecurityViolationRecord{
						FacilityID:      p.ActiveFacilityID,
						ActorID:         &actorCopy,
						ViolationCode:   dec.ReasonCode,
						ResourcePath:    req.URL.Path,
						HttpMethod:      req.Method,
						DetailSanitized: dec.ReasonDetail,
						CorrelationID:   req.Header.Get("X-Correlation-Id"),
					})
				}
				httpplatform.WriteProblem(w, req, http.StatusForbidden, "Order Klinis Ditolak", dec.ReasonDetail, "urn:simrs:err:order-forbidden")
				return
			}

			actionKind := body.ActionKind
			if actionKind == "" {
				actionKind = ActionCPOEOrder
			}
			if cfg.CredGate != nil {
				if cErr := cfg.CredGate.Check(req.Context(), p.ActiveFacilityID, p.PractitionerID, actionKind, nowFn()); cErr != nil {
					httpplatform.WriteProblem(w, req, http.StatusForbidden, "Kredensial STR/SIP/RKK Diblokir", cErr.Error(), "urn:simrs:err:credential-blocked")
					return
				}
			}

			writeIAMJSON(w, http.StatusCreated, map[string]any{
				"order_id":    uuid.Must(uuid.NewV7()).String(),
				"patient_id":  patientID.String(),
				"facility_id": p.ActiveFacilityID.String(),
				"action_kind": actionKind,
				"status":      "ACCEPTED",
			})
		})
	})
}

func writeIAMJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
