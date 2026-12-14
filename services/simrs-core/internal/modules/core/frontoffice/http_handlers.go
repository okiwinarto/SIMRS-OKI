package frontoffice

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/antrol"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/beds"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/empi"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/iam"
	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
)

// RouterConfig provides dependencies for P04 EMPI, Omnichannel Antrol, Bed KRIS, and General Consent endpoints.
type RouterConfig struct {
	Verifier         *iam.OIDCVerifier
	PDP              iam.PolicyEvaluator
	ViolationLogger  iam.SecurityViolationLogger
	IdempotencyStore httpplatform.IdempotencyStore
	EMPI             *empi.Service
	Antrol           *antrol.Service
	Beds             *beds.BedService
	Consents         *beds.ConsentService
	Now              func() time.Time
}

// MountRoutes attaches OIDC-authenticated Front-Office, EMPI, Antrol, Bed KRIS, and General Consent endpoints.
func MountRoutes(r chi.Router, cfg RouterConfig) {
	if cfg.PDP == nil {
		cfg.PDP = iam.NewLocalPolicyEngine()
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
		pr.Use(iam.OIDCAuthMiddleware(cfg.Verifier, cfg.ViolationLogger))
		pr.Use(httpplatform.PatientContextGuard())
		pr.Use(httpplatform.IdempotencyMiddleware(idempStore))

		// --- EMPI Endpoints (FR-001, FR-002, FR-007) ---
		pr.Post("/api/v1/patients/empi-match", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "search")
			if !ok {
				return
			}
			if cfg.EMPI == nil {
				writeServiceUnavailable(w, req, "Layanan EMPI belum terkonfigurasi.")
				return
			}
			var body empi.MatchRequest
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Pencarian EMPI Tidak Valid", "Format JSON pencarian EMPI tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			res, err := cfg.EMPI.MatchPatient(req.Context(), p.ActiveFacilityID, body)
			if err != nil {
				mapEMPIError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		pr.Post("/api/v1/patients", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "register")
			if !ok {
				return
			}
			if cfg.EMPI == nil {
				writeServiceUnavailable(w, req, "Layanan EMPI belum terkonfigurasi.")
				return
			}
			var body empi.RegisterPatientRequest
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Registrasi Pasien Tidak Valid", "Format JSON registrasi EMPI tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			res, err := cfg.EMPI.RegisterPatient(req.Context(), p.ActiveFacilityID, p.ActorID, body)
			if err != nil {
				mapEMPIError(w, req, err)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		})

		pr.Post("/api/v1/patients/quick-mr-x", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "quick_mrx")
			if !ok {
				return
			}
			if cfg.EMPI == nil {
				writeServiceUnavailable(w, req, "Layanan EMPI belum terkonfigurasi.")
				return
			}
			var body empi.QuickMrXRequest
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Registrasi Mr. X Tidak Valid", "Format JSON registrasi Mr. X tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			res, err := cfg.EMPI.QuickRegisterMrX(req.Context(), p.ActiveFacilityID, p.ActorID, body)
			if err != nil {
				mapEMPIError(w, req, err)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		})

		pr.Post("/api/v1/patients/merge", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "merge")
			if !ok {
				return
			}
			if cfg.EMPI == nil {
				writeServiceUnavailable(w, req, "Layanan EMPI belum terkonfigurasi.")
				return
			}
			var body struct {
				SourcePatientID uuid.UUID `json:"source_patient_id"`
				TargetPatientID uuid.UUID `json:"target_patient_id"`
				Reason          string    `json:"reason"`
			}
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Merge EMPI Tidak Valid", "Format JSON penggabungan EMPI tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			if !requireContextPatient(w, req, body.SourcePatientID) {
				return
			}
			res, err := cfg.EMPI.MergePatients(req.Context(), p, body.SourcePatientID, body.TargetPatientID, body.Reason)
			if err != nil {
				mapEMPIError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		pr.Post("/api/v1/patients/unmerge", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "unmerge")
			if !ok {
				return
			}
			if cfg.EMPI == nil {
				writeServiceUnavailable(w, req, "Layanan EMPI belum terkonfigurasi.")
				return
			}
			var body struct {
				SourcePatientID uuid.UUID `json:"source_patient_id"`
				TargetPatientID uuid.UUID `json:"target_patient_id"`
				Reason          string    `json:"reason"`
			}
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Unmerge EMPI Tidak Valid", "Format JSON pembatalan penggabungan EMPI tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			if !requireContextPatient(w, req, body.SourcePatientID) {
				return
			}
			res, err := cfg.EMPI.UnmergePatients(req.Context(), p, body.SourcePatientID, body.TargetPatientID, body.Reason)
			if err != nil {
				mapEMPIError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		pr.Post("/api/v1/patients/{patient_id}/wristband-zpl", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "wristband_zpl")
			if !ok {
				return
			}
			if cfg.EMPI == nil {
				writeServiceUnavailable(w, req, "Layanan EMPI belum terkonfigurasi.")
				return
			}
			patientID, err := uuid.Parse(chi.URLParam(req, "patient_id"))
			if err != nil || patientID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Pasien Tidak Valid", "Parameter patient_id wajib berupa UUID yang sah.", "urn:simrs:err:invalid-patient-id")
				return
			}
			res, err := cfg.EMPI.BuildPatientWristbandZPL(req.Context(), p.ActiveFacilityID, patientID)
			if err != nil {
				mapEMPIError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		// --- Omnichannel Queue & BPJS Antrol Task 1-7 / 99 (FR-003..FR-006) ---
		pr.Post("/api/v1/front-office/schedules", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "antrol_task")
			if !ok {
				return
			}
			if cfg.Antrol == nil {
				writeServiceUnavailable(w, req, "Layanan Antrol belum terkonfigurasi.")
				return
			}
			var body struct {
				PolyCode     string    `json:"poly_code"`
				DoctorID     uuid.UUID `json:"doctor_id"`
				ScheduleDate string    `json:"schedule_date"`
				SessionCode  string    `json:"session_code"`
				QuotaTotal   int32     `json:"quota_total"`
				HFISRef      string    `json:"hfis_ref"`
			}
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Jadwal Tidak Valid", "Format JSON jadwal dokter tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			dt, err := time.Parse("2006-01-02", strings.TrimSpace(body.ScheduleDate))
			if err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Tanggal Jadwal Tidak Valid", "Format schedule_date wajib YYYY-MM-DD.", "urn:simrs:err:invalid-date")
				return
			}
			res, err := cfg.Antrol.CreateScheduleSlot(req.Context(), p.ActiveFacilityID, p.ActorID, antrol.CreateSlotRequest{
				PolyCode:     body.PolyCode,
				DoctorID:     body.DoctorID,
				ScheduleDate: dt,
				SessionCode:  body.SessionCode,
				QuotaTotal:   body.QuotaTotal,
				HFISRef:      body.HFISRef,
			})
			if err != nil {
				mapAntrolError(w, req, err)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		})

		pr.Post("/api/v1/front-office/schedules/{slot_id}/cancel-doctor-leave", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "antrol_task")
			if !ok {
				return
			}
			if cfg.Antrol == nil {
				writeServiceUnavailable(w, req, "Layanan Antrol belum terkonfigurasi.")
				return
			}
			slotID, err := uuid.Parse(chi.URLParam(req, "slot_id"))
			if err != nil || slotID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Slot Jadwal Tidak Valid", "Parameter slot_id wajib berupa UUID yang sah.", "urn:simrs:err:invalid-slot-id")
				return
			}
			var body struct {
				Reason string `json:"reason"`
			}
			_ = json.NewDecoder(http.MaxBytesReader(w, req.Body, 16<<10)).Decode(&body)
			res, err := cfg.Antrol.CancelScheduleDoctorLeave(req.Context(), p.ActiveFacilityID, p.ActorID, slotID, body.Reason)
			if err != nil {
				mapAntrolError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		pr.Post("/api/v1/encounters/checkin", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "checkin")
			if !ok {
				return
			}
			if cfg.Antrol == nil {
				writeServiceUnavailable(w, req, "Layanan Antrol belum terkonfigurasi.")
				return
			}
			var body antrol.BookSlotRequest
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Check-In Tidak Valid", "Format JSON pendaftaran antrean tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			if !requireContextPatient(w, req, body.PatientID) {
				return
			}
			if body.CorrelationID == "" {
				body.CorrelationID = req.Header.Get("X-Correlation-Id")
			}
			res, err := cfg.Antrol.BookOmnichannelSlot(req.Context(), p.ActiveFacilityID, p.ActorID, body)
			if err != nil {
				mapAntrolError(w, req, err)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		})

		pr.Post("/api/v1/front-office/antrol/{kode_booking}/tasks", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "antrol_task")
			if !ok {
				return
			}
			if cfg.Antrol == nil {
				writeServiceUnavailable(w, req, "Layanan Antrol belum terkonfigurasi.")
				return
			}
			kodeBooking := chi.URLParam(req, "kode_booking")
			targetPatientID, bErr := cfg.Antrol.GetBookingPatientID(req.Context(), p.ActiveFacilityID, kodeBooking)
			if bErr != nil {
				mapAntrolError(w, req, bErr)
				return
			}
			if !requireContextPatient(w, req, targetPatientID) {
				return
			}
			var body struct {
				TaskID     int16  `json:"task_id"`
				OccurredAt string `json:"occurred_at"`
			}
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Task Antrol Tidak Valid", "Format JSON update Task Antrol tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			now := nowFn().UTC()
			ts := now
			if strings.TrimSpace(body.OccurredAt) != "" {
				parsed, pErr := time.Parse(time.RFC3339, strings.TrimSpace(body.OccurredAt))
				if pErr != nil {
					httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Format Waktu Task Tidak Valid", "occurred_at wajib format RFC3339 UTC.", "urn:simrs:err:invalid-timestamp")
					return
				}
				parsedUTC := parsed.UTC()
				if parsedUTC.After(now.Add(2*time.Minute)) || parsedUTC.Before(now.Add(-24*time.Hour)) {
					httpplatform.WriteProblem(w, req, http.StatusUnprocessableEntity, "Waktu Task Di Luar Jendela Server", "occurred_at tidak boleh melebihi +2 menit masa depan atau mundur > 24 jam dari waktu server.", "urn:simrs:err:antrol-timestamp-out-of-window")
					return
				}
				ts = parsedUTC
			}
			res, err := cfg.Antrol.RecordTaskProgress(req.Context(), p.ActiveFacilityID, p.ActorID, kodeBooking, body.TaskID, ts, req.Header.Get("X-Correlation-Id"))
			if err != nil {
				mapAntrolError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		// --- Bed Management KRIS 12 Criteria, Cohort Lock & General Consent (FR-008..FR-012) ---
		pr.Get("/api/v1/beds/kris-dashboard", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "read_kris")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			dash, err := cfg.Beds.GetKRISDashboard(req.Context(), p.ActiveFacilityID)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, dash)
		})

		pr.Post("/api/v1/beds/rooms", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "bed_manage")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			var body beds.CreateRoomRequest
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Kamar KRIS Tidak Valid", "Format JSON pembuatan kamar KRIS tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			res, err := cfg.Beds.CreateRoom(req.Context(), p.ActiveFacilityID, p.ActorID, body)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		})

		pr.Post("/api/v1/beds", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "bed_manage")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			var body beds.CreateBedRequest
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Bed Tidak Valid", "Format JSON pembuatan tempat tidur tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			res, err := cfg.Beds.CreateBed(req.Context(), p.ActiveFacilityID, p.ActorID, body)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		})

		pr.Post("/api/v1/beds/allocate", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "bed_allocate")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			var body beds.AllocateBedRequest
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Alokasi Bed Tidak Valid", "Format JSON alokasi tempat tidur tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			if !requireContextPatient(w, req, body.PatientID) {
				return
			}
			res, err := cfg.Beds.AllocateBedForAdmission(req.Context(), p.ActiveFacilityID, p.ActorID, body)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		})

		pr.Post("/api/v1/beds/surge-approvals", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "bed_surge_request")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			var body beds.SurgeApprovalRequest
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Permintaan Surge Tidak Valid", "Format JSON permintaan surge override tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			if !requireContextPatient(w, req, body.PatientID) {
				return
			}
			res, err := cfg.Beds.RequestSurgeApproval(req.Context(), p.ActiveFacilityID, p.ActorID, body)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusCreated, res)
		})

		pr.Post("/api/v1/beds/surge-approvals/{approval_id}/approve", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "bed_surge_approve")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			approvalID, err := uuid.Parse(chi.URLParam(req, "approval_id"))
			if err != nil || approvalID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Persetujuan Surge Tidak Valid", "Parameter approval_id wajib UUID sah.", "urn:simrs:err:invalid-approval-id")
				return
			}
			res, err := cfg.Beds.ApproveSurgeApproval(req.Context(), p, approvalID)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		pr.Post("/api/v1/beds/transfer", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "bed_transfer")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			var body struct {
				EncounterID     uuid.UUID `json:"encounter_id"`
				TargetBedID     uuid.UUID `json:"target_bed_id"`
				SurgeApprovalID uuid.UUID `json:"surge_approval_id,omitempty"`
			}
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Transfer Bed Tidak Valid", "Format JSON pindah tempat tidur tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			targetPatientID, pErr := cfg.Beds.GetEncounterPatientID(req.Context(), p.ActiveFacilityID, body.EncounterID)
			if pErr != nil {
				mapBedError(w, req, pErr)
				return
			}
			if !requireContextPatient(w, req, targetPatientID) {
				return
			}
			res, err := cfg.Beds.TransferBed(req.Context(), p.ActiveFacilityID, p.ActorID, body.EncounterID, body.TargetBedID, body.SurgeApprovalID)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		pr.Post("/api/v1/beds/{bed_id}/discharge-lounge", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "discharge_lounge")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			bedID, err := uuid.Parse(chi.URLParam(req, "bed_id"))
			if err != nil || bedID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Bed Tidak Valid", "Parameter bed_id wajib UUID sah.", "urn:simrs:err:invalid-bed-id")
				return
			}
			targetPatientID, pErr := cfg.Beds.GetBedCurrentPatientID(req.Context(), p.ActiveFacilityID, bedID)
			if pErr != nil {
				mapBedError(w, req, pErr)
				return
			}
			if !requireContextPatient(w, req, targetPatientID) {
				return
			}
			res, err := cfg.Beds.MoveToDischargeLounge(req.Context(), p.ActiveFacilityID, p.ActorID, bedID)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		pr.Post("/api/v1/beds/{bed_id}/ready", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "bed_ready")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			bedID, err := uuid.Parse(chi.URLParam(req, "bed_id"))
			if err != nil || bedID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Bed Tidak Valid", "Parameter bed_id wajib UUID sah.", "urn:simrs:err:invalid-bed-id")
				return
			}
			res, err := cfg.Beds.CompleteCleaningOrDecontamination(req.Context(), p.ActiveFacilityID, p.ActorID, bedID)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		pr.Post("/api/v1/beds/rooms/{room_id}/hvac-telemetry", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "hvac_telemetry")
			if !ok {
				return
			}
			if cfg.Beds == nil {
				writeServiceUnavailable(w, req, "Layanan Bed KRIS belum terkonfigurasi.")
				return
			}
			roomID, err := uuid.Parse(chi.URLParam(req, "room_id"))
			if err != nil || roomID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Kamar Tidak Valid", "Parameter room_id wajib UUID sah.", "urn:simrs:err:invalid-room-id")
				return
			}
			var body struct {
				PressurePa        float64 `json:"pressure_pa"`
				BreachDurationSec int     `json:"breach_duration_sec"`
			}
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload Telemetri HVAC Tidak Valid", "Format JSON telemetri HVAC tidak valid.", "urn:simrs:err:invalid-json")
				return
			}
			res, err := cfg.Beds.ReportHVACPressureTelemetry(req.Context(), p.ActiveFacilityID, p.ActorID, roomID, body.PressurePa, body.BreachDurationSec)
			if err != nil {
				mapBedError(w, req, err)
				return
			}
			writeJSON(w, http.StatusOK, res)
		})

		pr.Post("/api/v1/patients/{patient_id}/general-consent", func(w http.ResponseWriter, req *http.Request) {
			p, ok := authorizeFrontOffice(w, req, cfg.PDP, cfg.ViolationLogger, "consent_record")
			if !ok {
				return
			}
			if cfg.Consents == nil {
				writeServiceUnavailable(w, req, "Layanan General Consent belum terkonfigurasi.")
				return
			}
			patientID, err := uuid.Parse(chi.URLParam(req, "patient_id"))
			if err != nil || patientID == uuid.Nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "ID Pasien Tidak Valid", "Parameter patient_id wajib UUID sah.", "urn:simrs:err:invalid-patient-id")
				return
			}
			var body struct {
				ConsentMode           string    `json:"consent_mode"`
				EncounterID           uuid.UUID `json:"encounter_id"`
				ESILevel              int16     `json:"esi_level"`
				SignerName            string    `json:"signer_name"`
				SignerRelation        string    `json:"signer_relation"`
				SignaturePayload      string    `json:"signature_payload"`
				PDPClauseAccepted     bool      `json:"pdp_clause_accepted"`
				SATUSEHATClauseAccept bool      `json:"satusehat_clause_accepted"`
			}
			if err := decodeJSONBody(w, req, &body); err != nil {
				httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Payload General Consent Tidak Valid", "Format JSON persetujuan umum tidak valid.", "urn:simrs:err:invalid-json")
				return
			}

			mode := strings.ToUpper(strings.TrimSpace(body.ConsentMode))
			if mode == "" || mode == "SIGNED_DIGITAL" {
				res, sErr := cfg.Consents.RecordSignedConsent(req.Context(), p.ActiveFacilityID, p.ActorID, beds.SignedConsentRequest{
					PatientID:             patientID,
					EncounterID:           body.EncounterID,
					SignerName:            body.SignerName,
					SignerRelation:        body.SignerRelation,
					SignaturePayload:      body.SignaturePayload,
					PDPClauseAccepted:     body.PDPClauseAccepted,
					SATUSEHATClauseAccept: body.SATUSEHATClauseAccept,
				})
				if sErr != nil {
					mapBedError(w, req, sErr)
					return
				}
				writeJSON(w, http.StatusCreated, res)
				return
			}
			if mode == "DELAYED_EMERGENCY" {
				res, dErr := cfg.Consents.RecordDelayedEmergencyConsent(req.Context(), p.ActiveFacilityID, p.ActorID, beds.DelayedConsentRequest{
					PatientID:   patientID,
					EncounterID: body.EncounterID,
					ESILevel:    body.ESILevel,
				})
				if dErr != nil {
					mapBedError(w, req, dErr)
					return
				}
				writeJSON(w, http.StatusCreated, res)
				return
			}
			httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Mode General Consent Tidak Dikenal", "consent_mode harus SIGNED_DIGITAL atau DELAYED_EMERGENCY.", "urn:simrs:err:invalid-consent-mode")
		})
	})
}

func authorizeFrontOffice(w http.ResponseWriter, req *http.Request, pdp iam.PolicyEvaluator, logger iam.SecurityViolationLogger, action string) (*iam.Principal, bool) {
	p, ok := iam.PrincipalFromContext(req.Context())
	if !ok {
		httpplatform.WriteProblem(w, req, http.StatusUnauthorized, "Tidak Terautentikasi", "Sesi pengguna tidak ditemukan.", "urn:simrs:err:unauthenticated")
		return nil, false
	}
	dec, evalErr := pdp.Evaluate(req.Context(), iam.AccessRequest{
		Principal:    p,
		ResourceKind: "front_office",
		Action:       action,
		FacilityID:   p.ActiveFacilityID,
	})
	if evalErr != nil {
		slog.ErrorContext(req.Context(), "gagal mengevaluasi otorisasi front-office pada PDP",
			"facility_id", p.ActiveFacilityID.String(),
			"action", action,
			"error", httpplatform.ScrubPII(evalErr.Error()),
		)
		writeServiceUnavailable(w, req, "Layanan evaluasi otorisasi Front-Office sementara tidak tersedia.")
		return nil, false
	}
	if !dec.Allowed {
		if dec.RecordSecurityViolation && logger != nil {
			actorCopy := p.ActorID
			_ = logger.LogViolation(req.Context(), iam.SecurityViolationRecord{
				FacilityID:      p.ActiveFacilityID,
				ActorID:         &actorCopy,
				ViolationCode:   dec.ReasonCode,
				ResourcePath:    req.URL.Path,
				HttpMethod:      req.Method,
				DetailSanitized: dec.ReasonDetail,
				CorrelationID:   req.Header.Get("X-Correlation-Id"),
			})
		}
		httpplatform.WriteProblem(w, req, http.StatusForbidden, "Akses Front-Office Ditolak", dec.ReasonDetail, "urn:simrs:err:frontoffice-forbidden")
		return nil, false
	}
	return p, true
}

func requireContextPatient(w http.ResponseWriter, req *http.Request, patientID uuid.UUID) bool {
	hdr := strings.TrimSpace(req.Header.Get(httpplatform.HeaderContextPatientID))
	parsed, err := uuid.Parse(hdr)
	if hdr == "" || err != nil || parsed != patientID {
		httpplatform.WriteProblem(w, req, http.StatusConflict, "Patient Context Mismatch", "Header X-Context-Patient-Id wajib hadir dan cocok dengan patient_id target.", "urn:simrs:err:patient-context-mismatch")
		return false
	}
	return true
}

func decodeJSONBody(w http.ResponseWriter, req *http.Request, dst any) error {
	return json.NewDecoder(http.MaxBytesReader(w, req.Body, 64<<10)).Decode(dst)
}

func mapEMPIError(w http.ResponseWriter, req *http.Request, err error) {
	var dup *empi.ConflictDuplicateError
	switch {
	case errors.As(err, &dup):
		violations := make([]httpplatform.Violation, 0, len(dup.Candidates))
		for _, c := range dup.Candidates {
			violations = append(violations, httpplatform.Violation{
				Field:   "candidate_patient_id",
				Code:    string(dup.Outcome),
				Message: c.NoRM + " | " + c.FullName + " | skor=" + strconv.FormatFloat(c.Score, 'f', 1, 64),
			})
		}
		httpplatform.WriteProblem(w, req, http.StatusConflict, "Kandidat Duplikat EMPI Terdeteksi", dup.Error(), "urn:simrs:err:empi-duplicate", violations...)
	case errors.Is(err, empi.ErrConcurrentEncounters):
		httpplatform.WriteProblem(w, req, http.StatusConflict, "Bentrok Kunjungan Aktif", err.Error(), "urn:simrs:err:concurrent-encounters")
	case errors.Is(err, empi.ErrEMPIForbidden):
		httpplatform.WriteProblem(w, req, http.StatusForbidden, "Akses Steward EMPI Ditolak", err.Error(), "urn:simrs:err:empi-forbidden")
	case errors.Is(err, empi.ErrPatientNotFound):
		httpplatform.WriteProblem(w, req, http.StatusNotFound, "Pasien Tidak Ditemukan", err.Error(), "urn:simrs:err:patient-not-found")
	case errors.Is(err, empi.ErrInvalidNIK), errors.Is(err, empi.ErrInvalidEMPIInput), errors.Is(err, empi.ErrInvalidNoRM), errors.Is(err, empi.ErrInvalidMergeState):
		httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Input EMPI Tidak Valid", err.Error(), "urn:simrs:err:invalid-empi-input")
	default:
		slog.ErrorContext(req.Context(), "kesalahan internal EMPI", "error", httpplatform.ScrubPII(err.Error()))
		httpplatform.WriteProblem(w, req, http.StatusInternalServerError, "Kesalahan Layanan EMPI", "Terjadi kegagalan pemrosesan data EMPI.", "urn:simrs:err:empi-internal")
	}
}

func mapAntrolError(w http.ResponseWriter, req *http.Request, err error) {
	switch {
	case errors.Is(err, antrol.ErrQuotaExhausted):
		httpplatform.WriteProblem(w, req, http.StatusConflict, "Kuota Antrean Penuh", err.Error(), "urn:simrs:err:antrol-quota-exhausted")
	case errors.Is(err, antrol.ErrInvalidTaskTransition):
		httpplatform.WriteProblem(w, req, http.StatusConflict, "Transisi Task Antrol Ditolak", err.Error(), "urn:simrs:err:antrol-invalid-transition")
	case errors.Is(err, antrol.ErrNonMonotonicTimestamp):
		httpplatform.WriteProblem(w, req, http.StatusUnprocessableEntity, "Timestamp Task Antrol Mundur", err.Error(), "urn:simrs:err:antrol-non-monotonic-ts")
	case errors.Is(err, antrol.ErrBiometricGateFailed):
		httpplatform.WriteProblem(w, req, http.StatusUnprocessableEntity, "Verifikasi Biometrik Diperlukan", err.Error(), "urn:simrs:err:biometric-required")
	case errors.Is(err, antrol.ErrScheduleClosed):
		httpplatform.WriteProblem(w, req, http.StatusConflict, "Jadwal Dokter Tidak Tersedia", err.Error(), "urn:simrs:err:schedule-closed")
	case errors.Is(err, antrol.ErrBookingNotFound):
		httpplatform.WriteProblem(w, req, http.StatusNotFound, "Booking Tidak Ditemukan", err.Error(), "urn:simrs:err:booking-not-found")
	case errors.Is(err, antrol.ErrInvalidAntrolInput):
		httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Input Antrol Tidak Valid", err.Error(), "urn:simrs:err:invalid-antrol-input")
	default:
		slog.ErrorContext(req.Context(), "kesalahan internal Antrol", "error", httpplatform.ScrubPII(err.Error()))
		httpplatform.WriteProblem(w, req, http.StatusInternalServerError, "Kesalahan Layanan Antrol", "Terjadi kegagalan pemrosesan antrean Antrol.", "urn:simrs:err:antrol-internal")
	}
}

func mapBedError(w http.ResponseWriter, req *http.Request, err error) {
	var cohort *beds.CohortViolationError
	switch {
	case errors.As(err, &cohort):
		violations := make([]httpplatform.Violation, 0, len(cohort.Alternatives))
		for _, alt := range cohort.Alternatives {
			violations = append(violations, httpplatform.Violation{
				Field:   "bed_id",
				Code:    "SAFE_ALTERNATIVE",
				Message: alt.WardCode + "/" + alt.BedCode + " (" + alt.BedID.String() + ")",
			})
		}
		httpplatform.WriteProblem(w, req, http.StatusConflict, "Pelanggaran Kohort / Kunci Kamar KRIS", cohort.Error(), "urn:simrs:err:cohort-violation", violations...)
	case errors.Is(err, beds.ErrGeneralConsentRequired):
		httpplatform.WriteProblem(w, req, http.StatusUnprocessableEntity, "General Consent Diperlukan", err.Error(), "urn:simrs:err:general-consent-required")
	case errors.Is(err, beds.ErrDelayedConsentEmergencyOnly), errors.Is(err, beds.ErrConsentInputInvalid), errors.Is(err, beds.ErrInvalidBedInput), errors.Is(err, beds.ErrInvalidSurgeOverride):
		httpplatform.WriteProblem(w, req, http.StatusBadRequest, "Input Manajemen Bed / Consent Tidak Valid", err.Error(), "urn:simrs:err:invalid-bed-input")
	case errors.Is(err, beds.ErrDecontaminationActive), errors.Is(err, beds.ErrBedNotAvailable):
		httpplatform.WriteProblem(w, req, http.StatusConflict, "Tempat Tidur Tidak Tersedia", err.Error(), "urn:simrs:err:bed-unavailable")
	case errors.Is(err, beds.ErrBedNotFound):
		httpplatform.WriteProblem(w, req, http.StatusNotFound, "Kamar / Tempat Tidur Tidak Ditemukan", err.Error(), "urn:simrs:err:bed-not-found")
	default:
		slog.ErrorContext(req.Context(), "kesalahan internal Bed KRIS", "error", httpplatform.ScrubPII(err.Error()))
		httpplatform.WriteProblem(w, req, http.StatusInternalServerError, "Kesalahan Layanan Bed KRIS", "Terjadi kegagalan layanan tempat tidur KRIS.", "urn:simrs:err:bed-internal")
	}
}

func writeServiceUnavailable(w http.ResponseWriter, req *http.Request, detail string) {
	httpplatform.WriteProblem(w, req, http.StatusServiceUnavailable, "Layanan Sementara Tidak Tersedia", detail, "urn:simrs:err:service-unavailable")
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
