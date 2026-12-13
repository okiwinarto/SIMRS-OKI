package iam

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
)

// RouterConfig provides dependencies for protected IAM and clinical authorization endpoints.
type RouterConfig struct {
	Verifier         *OIDCVerifier
	PDP              PolicyEvaluator
	CredGate         *CredentialGate
	BTG              *BTGService
	AccessMetadata   PatientAccessMetadataStore
	CoSignVerifier   CoSignVerificationStore
	ViolationLogger  SecurityViolationLogger
	IdempotencyStore httpplatform.IdempotencyStore
	Now              func() time.Time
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
	idempStore := cfg.IdempotencyStore
	if idempStore == nil {
		idempStore = httpplatform.NewInMemoryIdempotencyStore()
	}

	r.Group(func(pr chi.Router) {
		pr.Use(OIDCAuthMiddleware(cfg.Verifier, cfg.ViolationLogger))
		pr.Use(httpplatform.PatientContextGuard())
		pr.Use(httpplatform.IdempotencyMiddleware(idempStore))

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

			if cfg.BTG == nil {
				httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Break-the-Glass Tidak Tersedia", "Layanan otorisasi darurat Break-the-Glass belum terkonfigurasi.", "urn:simrs:err:btg-unavailable")
				return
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

		pr.Post("/api/v1/iam/break-the-glass/{btg_id}/revoke", func(w http.ResponseWriter, req *http.Request) {
			p, ok := PrincipalFromContext(req.Context())
			if !ok {
				httpplatform.WriteProblem(w, req, http.StatusUnauthorized, "Tidak Terautentikasi", "Sesi pengguna tidak ditemukan.", "urn:simrs:err:unauthenticated")
				return
			}
			if cfg.BTG == nil {
				httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Break-the-Glass Tidak Tersedia", "Layanan Break-the-Glass belum terkonfigurasi.", "urn:simrs:err:btg-unavailable")
				return
			}
			btgID, err := uuid.Parse(chi.URLParam(req, "btg_id"))
			if err != nil || btgID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Break-the-Glass Tidak Valid", "Parameter btg_id harus UUID yang sah.", "urn:simrs:err:invalid-btg-id")
				return
			}
			var body struct {
				Reason string `json:"reason"`
			}
			if dErr := json.NewDecoder(http.MaxBytesReader(w, req.Body, 16<<10)).Decode(&body); dErr != nil && !errors.Is(dErr, io.EOF) {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Tidak Valid", "Format JSON pencabutan Break-the-Glass tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			if rErr := cfg.BTG.RevokeGrant(req.Context(), p, btgID, body.Reason); rErr != nil {
				switch {
				case errors.Is(rErr, ErrBTGForbidden):
					httpplatform.WriteProblem(w, req, http.StatusForbidden, "Pencabutan Break-the-Glass Ditolak", "Hanya DPO/PPDP yang berwenang mencabut grant Break-the-Glass.", "urn:simrs:err:btg-forbidden")
				case errors.Is(rErr, ErrBTGNotFound):
					httpplatform.WriteProblem(w, req, http.StatusNotFound, "Grant Break-the-Glass Tidak Ditemukan", "Grant Break-the-Glass tidak ditemukan pada fasilitas aktif.", "urn:simrs:err:btg-not-found")
				case errors.Is(rErr, ErrInvalidBTGInput):
					httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Permintaan Tidak Valid", rErr.Error(), "urn:simrs:err:invalid-btg-request")
				default:
					httpplatform.WriteProblem(w, req, http.StatusInternalServerError, "Gagal Mencabut Break-the-Glass", "Terjadi kegagalan penyimpanan pencabutan Break-the-Glass.", "urn:simrs:err:btg-revoke-failed")
				}
				return
			}
			writeIAMJSON(w, http.StatusOK, map[string]string{
				"btg_id": btgID.String(),
				"status": "REVOKED",
			})
		})

		pr.Post("/api/v1/iam/break-the-glass/{btg_id}/reviews", func(w http.ResponseWriter, req *http.Request) {
			p, ok := PrincipalFromContext(req.Context())
			if !ok {
				httpplatform.WriteProblem(w, req, http.StatusUnauthorized, "Tidak Terautentikasi", "Sesi pengguna tidak ditemukan.", "urn:simrs:err:unauthenticated")
				return
			}
			if cfg.BTG == nil {
				httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Break-the-Glass Tidak Tersedia", "Layanan Break-the-Glass belum terkonfigurasi.", "urn:simrs:err:btg-unavailable")
				return
			}
			btgID, err := uuid.Parse(chi.URLParam(req, "btg_id"))
			if err != nil || btgID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Break-the-Glass Tidak Valid", "Parameter btg_id harus UUID yang sah.", "urn:simrs:err:invalid-btg-id")
				return
			}
			var body struct {
				Verdict string `json:"verdict"`
				Notes   string `json:"notes"`
			}
			if dErr := json.NewDecoder(http.MaxBytesReader(w, req.Body, 16<<10)).Decode(&body); dErr != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Tidak Valid", "Format JSON peninjauan Break-the-Glass tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			if rErr := cfg.BTG.RecordDPOReview(req.Context(), p, btgID, body.Verdict, body.Notes); rErr != nil {
				switch {
				case errors.Is(rErr, ErrBTGForbidden):
					httpplatform.WriteProblem(w, req, http.StatusForbidden, "Peninjauan Break-the-Glass Ditolak", "Hanya DPO/PPDP yang berwenang mencatat verdict audit Break-the-Glass.", "urn:simrs:err:btg-forbidden")
				case errors.Is(rErr, ErrBTGNotFound):
					httpplatform.WriteProblem(w, req, http.StatusNotFound, "Grant Break-the-Glass Tidak Ditemukan", "Grant Break-the-Glass tidak ditemukan pada fasilitas aktif.", "urn:simrs:err:btg-not-found")
				case errors.Is(rErr, ErrInvalidBTGInput):
					httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Verdict Audit Tidak Valid", rErr.Error(), "urn:simrs:err:invalid-btg-request")
				default:
					httpplatform.WriteProblem(w, req, http.StatusInternalServerError, "Gagal Mencatat Review DPO", "Terjadi kegagalan penyimpanan verdict audit Break-the-Glass.", "urn:simrs:err:btg-review-failed")
				}
				return
			}
			writeIAMJSON(w, http.StatusCreated, map[string]string{
				"btg_id":  btgID.String(),
				"verdict": strings.ToUpper(strings.TrimSpace(body.Verdict)),
				"status":  "REVIEWED",
			})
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

			if cfg.AccessMetadata == nil {
				httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Kebijakan Akses Tidak Tersedia", "Metadata unit perawatan dan sensitivitas DS4P pasien belum terkonfigurasi.", "urn:simrs:err:access-policy-unavailable")
				return
			}
			meta, mErr := cfg.AccessMetadata.GetPatientAccessMetadata(req.Context(), p.ActiveFacilityID, patientID)
			if mErr != nil {
				if errors.Is(mErr, ErrPatientAccessPolicyNotFound) {
					httpplatform.WriteProblem(w, req, http.StatusNotFound, "Kebijakan Akses Pasien Tidak Ditemukan", "Data pasien atau klasifikasi unit/DS4P tidak ditemukan di fasilitas aktif.", "urn:simrs:err:patient-not-found")
					return
				}
				slog.ErrorContext(req.Context(), "gagal memuat metadata akses pasien",
					"facility_id", p.ActiveFacilityID.String(),
					"error", httpplatform.ScrubPII(mErr.Error()),
				)
				httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Kebijakan Akses Gagal", "Gagal memuat metadata unit dan sensitivitas DS4P pasien.", "urn:simrs:err:access-policy-unavailable")
				return
			}

			hasActiveBTG := false
			if rawBTG := strings.TrimSpace(req.Header.Get("X-BTG-Grant-Id")); rawBTG != "" {
				btgUUID, bErr := uuid.Parse(rawBTG)
				if bErr != nil || cfg.BTG == nil {
					logViolationBestEffort(req, cfg.ViolationLogger, p, "BTG_INVALID_GRANT_ATTEMPT", "Format header X-BTG-Grant-Id tidak valid")
				} else {
					active, vErr := cfg.BTG.ValidateActiveGrant(req.Context(), p.ActiveFacilityID, p.ActorID, patientID, btgUUID, nowFn())
					if vErr != nil {
						logViolationBestEffort(req, cfg.ViolationLogger, p, "BTG_VALIDATION_FAILED", "Gagal memverifikasi grant Break-the-Glass")
						httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Validasi Break-the-Glass Gagal", "Layanan validasi grant Break-the-Glass sementara tidak tersedia.", "urn:simrs:err:btg-unavailable")
						return
					}
					if active {
						hasActiveBTG = true
					} else {
						logViolationBestEffort(req, cfg.ViolationLogger, p, "BTG_INVALID_GRANT_ATTEMPT", "Header X-BTG-Grant-Id tidak aktif, kedaluwarsa, dicabut, atau bukan milik aktor/pasien ini")
					}
				}
			}

			dec, evalErr := cfg.PDP.Evaluate(req.Context(), AccessRequest{
				Principal:       p,
				ResourceKind:    "clinical_record",
				Action:          "read",
				FacilityID:      p.ActiveFacilityID,
				PatientID:       patientID,
				UnitID:          meta.PrimaryUnitID,
				Sensitivity:     meta.Sensitivity,
				CareTeamUnitIDs: meta.CareTeamUnitIDs,
				HasActiveBTG:    hasActiveBTG,
				CredentialValid: true,
			})
			if evalErr != nil {
				slog.ErrorContext(req.Context(), "gagal mengevaluasi otorisasi baca RME pada PDP",
					"facility_id", p.ActiveFacilityID.String(),
					"error", httpplatform.ScrubPII(evalErr.Error()),
				)
				httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Otorisasi Tidak Tersedia", "Layanan evaluasi kebijakan akses klinis sementara tidak tersedia.", "urn:simrs:err:pdp-unavailable")
				return
			}
			if !dec.Allowed {
				if dec.RecordSecurityViolation {
					logViolationBestEffort(req, cfg.ViolationLogger, p, dec.ReasonCode, dec.ReasonDetail)
				}
				httpplatform.WriteProblem(w, req, http.StatusForbidden, "Akses RME Ditolak", dec.ReasonDetail, "urn:simrs:err:access-denied")
				return
			}

			writeIAMJSON(w, http.StatusOK, map[string]any{
				"patient_id":      patientID.String(),
				"facility_id":     p.ActiveFacilityID.String(),
				"primary_unit_id": meta.PrimaryUnitID.String(),
				"sensitivity":     meta.Sensitivity,
				"decision_code":   dec.ReasonCode,
				"btg_active":      hasActiveBTG,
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
				ActionKind       ClinicalActionKind `json:"action_kind"`
				CoSignApprovalID *uuid.UUID         `json:"co_sign_approval_id"`
				CoSignedByDPJPID *uuid.UUID         `json:"co_signed_by_dpjp_id"`
				Summary          string             `json:"summary"`
			}
			if dErr := json.NewDecoder(http.MaxBytesReader(w, req.Body, 64<<10)).Decode(&body); dErr != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Order Tidak Valid", "Format JSON order klinis tidak valid.", "urn:simrs:err:invalid-json")
				return
			}

			actionKind := ClinicalActionKind(strings.ToUpper(strings.TrimSpace(string(body.ActionKind))))
			if actionKind == "" {
				actionKind = ActionCPOEOrder
			}
			switch actionKind {
			case ActionCPOEOrder, ActionPrescribeNarcotic, ActionSignTTE, ActionSurgeryExecute, ActionRadiationOperate:
			default:
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Action Kind Tidak Valid", "Nilai action_kind wajib salah satu aksi eksekusi klinis dan tidak boleh CLINICAL_READ.", "urn:simrs:err:invalid-action-kind")
				return
			}

			if cfg.AccessMetadata == nil {
				httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Kebijakan Akses Tidak Tersedia", "Metadata unit perawatan dan sensitivitas DS4P pasien belum terkonfigurasi.", "urn:simrs:err:access-policy-unavailable")
				return
			}
			meta, mErr := cfg.AccessMetadata.GetPatientAccessMetadata(req.Context(), p.ActiveFacilityID, patientID)
			if mErr != nil {
				if errors.Is(mErr, ErrPatientAccessPolicyNotFound) {
					httpplatform.WriteProblem(w, req, http.StatusNotFound, "Kebijakan Akses Pasien Tidak Ditemukan", "Data pasien atau klasifikasi unit/DS4P tidak ditemukan di fasilitas aktif.", "urn:simrs:err:patient-not-found")
					return
				}
				slog.ErrorContext(req.Context(), "gagal memuat metadata akses pasien untuk order klinis",
					"facility_id", p.ActiveFacilityID.String(),
					"error", httpplatform.ScrubPII(mErr.Error()),
				)
				httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Kebijakan Akses Gagal", "Gagal memuat metadata unit dan sensitivitas DS4P pasien.", "urn:simrs:err:access-policy-unavailable")
				return
			}

			now := nowFn()
			hasCoSign := false
			var approvalID uuid.UUID
			if body.CoSignApprovalID != nil && *body.CoSignApprovalID != uuid.Nil {
				approvalID = *body.CoSignApprovalID
			} else if body.CoSignedByDPJPID != nil && *body.CoSignedByDPJPID != uuid.Nil {
				approvalID = *body.CoSignedByDPJPID
			}
			if approvalID != uuid.Nil {
				if cfg.CoSignVerifier == nil {
					httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Verifikasi Co-Sign Tidak Tersedia", "Penyimpanan persetujuan co-sign DPJP belum terkonfigurasi.", "urn:simrs:err:cosign-unavailable")
					return
				}
				verified, cErr := cfg.CoSignVerifier.VerifyDPJPCoSignApproval(req.Context(), p.ActiveFacilityID, patientID, p.ActorID, approvalID, now)
				if cErr != nil {
					slog.ErrorContext(req.Context(), "gagal memverifikasi persetujuan co-sign DPJP",
						"facility_id", p.ActiveFacilityID.String(),
						"error", httpplatform.ScrubPII(cErr.Error()),
					)
					httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Verifikasi Co-Sign Gagal", "Gagal memverifikasi persetujuan co-sign DPJP dari basis data.", "urn:simrs:err:cosign-unavailable")
					return
				}
				hasCoSign = verified
			}

			var credErr error
			credentialValid := false
			if cfg.CredGate != nil {
				credErr = cfg.CredGate.Check(req.Context(), p.ActiveFacilityID, p.PractitionerID, actionKind, now)
				var blockedErr *CredentialBlockedError
				if errors.As(credErr, &blockedErr) && (blockedErr.Code == "CREDENTIAL_LOOKUP_FAILED" || blockedErr.Code == "CREDENTIAL_STORE_UNAVAILABLE") {
					httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Kredensial Tidak Tersedia", "Gagal memverifikasi status aktif STR/SIP/RKK praktisi di basis data.", "urn:simrs:err:credential-store-unavailable")
					return
				}
				credentialValid = credErr == nil
			}

			dec, evalErr := cfg.PDP.Evaluate(req.Context(), AccessRequest{
				Principal:       p,
				ResourceKind:    "clinical_order",
				Action:          "order",
				FacilityID:      p.ActiveFacilityID,
				PatientID:       patientID,
				UnitID:          meta.PrimaryUnitID,
				Sensitivity:     meta.Sensitivity,
				CareTeamUnitIDs: meta.CareTeamUnitIDs,
				HasDPJPCoSign:   hasCoSign,
				CredentialValid: credentialValid,
			})
			if evalErr != nil {
				slog.ErrorContext(req.Context(), "gagal mengevaluasi otorisasi order klinis pada PDP",
					"facility_id", p.ActiveFacilityID.String(),
					"error", httpplatform.ScrubPII(evalErr.Error()),
				)
				httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Otorisasi Tidak Tersedia", "Layanan evaluasi kebijakan akses klinis sementara tidak tersedia.", "urn:simrs:err:pdp-unavailable")
				return
			}
			if !dec.Allowed {
				if dec.ReasonCode == "CREDENTIAL_EXPIRED_OR_INACTIVE" && credErr != nil {
					httpplatform.WriteProblem(w, req, http.StatusForbidden, "Kredensial STR/SIP/RKK Diblokir", credErr.Error(), "urn:simrs:err:credential-blocked")
					return
				}
				if dec.RecordSecurityViolation {
					logViolationBestEffort(req, cfg.ViolationLogger, p, dec.ReasonCode, dec.ReasonDetail)
				}
				httpplatform.WriteProblem(w, req, http.StatusForbidden, "Order Klinis Ditolak", dec.ReasonDetail, "urn:simrs:err:order-forbidden")
				return
			}
			if !credentialValid {
				detail := "Gerbang kredensial praktisi belum terkonfigurasi atau tidak valid (fail-closed)"
				if credErr != nil {
					detail = credErr.Error()
				}
				httpplatform.WriteProblem(w, req, http.StatusForbidden, "Kredensial STR/SIP/RKK Diblokir", detail, "urn:simrs:err:credential-blocked")
				return
			}

			writeIAMJSON(w, http.StatusCreated, map[string]any{
				"order_id":        uuid.Must(uuid.NewV7()).String(),
				"patient_id":      patientID.String(),
				"facility_id":     p.ActiveFacilityID.String(),
				"primary_unit_id": meta.PrimaryUnitID.String(),
				"sensitivity":     meta.Sensitivity,
				"action_kind":     actionKind,
				"status":          "ACCEPTED",
			})
		})
	})
}

func logViolationBestEffort(req *http.Request, logger SecurityViolationLogger, p *Principal, code, detail string) {
	if logger == nil || p == nil || p.ActiveFacilityID == uuid.Nil {
		return
	}
	actorCopy := p.ActorID
	_ = logger.LogViolation(req.Context(), SecurityViolationRecord{
		FacilityID:      p.ActiveFacilityID,
		ActorID:         &actorCopy,
		ViolationCode:   code,
		ResourcePath:    req.URL.Path,
		HttpMethod:      req.Method,
		DetailSanitized: detail,
		CorrelationID:   req.Header.Get("X-Correlation-Id"),
	})
}

func writeIAMJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
