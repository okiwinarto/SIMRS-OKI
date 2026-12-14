package antrol

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/empi"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

var (
	ErrInvalidAntrolInput    = errors.New("input antrean omnichannel / Antrol tidak valid")
	ErrScheduleClosed        = errors.New("sesi jadwal dokter sedang tutup atau cuti")
	ErrBiometricGateFailed   = errors.New("verifikasi biometrik FRISTA/sidik jari/e-KTP atau alasan pengecualian berizin pengawas wajib diisi")
	ErrNonMonotonicTimestamp = errors.New("stempel waktu Task Antrol tidak boleh mundur sebelum Task sebelumnya")
	ErrInvalidTaskTransition = errors.New("transisi Task ID Antrol tidak sesuai urutan atau status antrean sudah final")
	ErrBookingNotFound       = errors.New("kode booking antrean tidak ditemukan")
)

type Channel string

const (
	ChannelLoket     Channel = "LOKET"
	ChannelAPMKiosk  Channel = "APM_KIOSK"
	ChannelMobileJKN Channel = "MOBILE_JKN"
	ChannelPortalWeb Channel = "PORTAL_WEB"
	ChannelWhatsApp  Channel = "WHATSAPP"
	ChannelSapawarga Channel = "SAPAWARGA"
)

type BiometricMethod string

const (
	BioFrista      BiometricMethod = "FRISTA"
	BioFingerprint BiometricMethod = "FINGERPRINT"
	BioEKTP        BiometricMethod = "EKTP"
	BioException   BiometricMethod = "BIOMETRIC_EXCEPTION"
)

type CreateSlotRequest struct {
	PolyCode     string    `json:"poly_code"`
	DoctorID     uuid.UUID `json:"doctor_id"`
	ScheduleDate time.Time `json:"schedule_date"`
	SessionCode  string    `json:"session_code"`
	QuotaTotal   int32     `json:"quota_total"`
	HFISRef      string    `json:"hfis_ref"`
}

type BookSlotRequest struct {
	SlotID                   uuid.UUID                `json:"slot_id"`
	PatientID                uuid.UUID                `json:"patient_id"`
	EncounterClass           string                   `json:"encounter_class"`
	UnitID                   uuid.UUID                `json:"unit_id"`
	DPJPID                   uuid.UUID                `json:"dpjp_id"`
	Channel                  Channel                  `json:"channel"`
	HasPrescription          *bool                    `json:"has_prescription"`
	BiometricMethod          BiometricMethod          `json:"biometric_method"`
	BiometricExceptionReason string                   `json:"biometric_exception_reason"`
	BiometricSupervisorID    uuid.UUID                `json:"biometric_supervisor_id"`
	CoughScreening           empi.CoughScreeningInput `json:"cough_screening"`
	InitialTaskID            int16                    `json:"initial_task_id"`
	CorrelationID            string                   `json:"correlation_id"`
}

type BookingResult struct {
	BookingID          uuid.UUID                 `json:"booking_id"`
	EncounterID        uuid.UUID                 `json:"encounter_id"`
	SlotID             uuid.UUID                 `json:"slot_id"`
	PatientID          uuid.UUID                 `json:"patient_id"`
	KodeBooking        string                    `json:"kode_booking"`
	Channel            Channel                   `json:"channel"`
	QueueNumber        int32                     `json:"queue_number"`
	WaitingZone        empi.WaitingZone          `json:"waiting_zone"`
	AirbornePrecaution bool                      `json:"airborne_precaution"`
	HasPrescription    bool                      `json:"has_prescription"`
	LastTaskID         int16                     `json:"last_task_id"`
	LastTaskAt         time.Time                 `json:"last_task_at"`
	Status             string                    `json:"status"`
	OutboxEventID      uuid.UUID                 `json:"outbox_event_id"`
	Screening          empi.CoughScreeningResult `json:"screening"`
}

type TaskProgressResult struct {
	BookingID     uuid.UUID `json:"booking_id"`
	KodeBooking   string    `json:"kode_booking"`
	TaskID        int16     `json:"task_id"`
	OccurredAt    time.Time `json:"occurred_at"`
	Status        string    `json:"status"`
	OutboxEventID uuid.UUID `json:"outbox_event_id"`
}

type DoctorLeaveResult struct {
	SlotID            uuid.UUID `json:"slot_id"`
	AffectedBookings  int       `json:"affected_bookings"`
	BroadcastOutboxID []uuid.UUID `json:"broadcast_outbox_ids"`
}

// Service manages omnichannel queue slots (Valkey atomic locks) and monotonic BPJS Antrol Task ID 1-7 / 99 tracking.
type Service struct {
	pool   *pgxpool.Pool
	locker SlotQuotaLocker
	nowFn  func() time.Time
}

func NewService(pool *pgxpool.Pool, locker SlotQuotaLocker) *Service {
	if locker == nil {
		locker = NewInMemorySlotLocker()
	}
	return &Service{
		pool:   pool,
		locker: locker,
		nowFn:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) WithClock(fn func() time.Time) *Service {
	if fn != nil {
		s.nowFn = fn
	}
	return s
}

func (s *Service) CreateScheduleSlot(ctx context.Context, facilityID, actorID uuid.UUID, req CreateSlotRequest) (sqlcgen.CoreDoctorScheduleSlot, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || req.DoctorID == uuid.Nil || req.QuotaTotal <= 0 || req.ScheduleDate.IsZero() {
		return sqlcgen.CoreDoctorScheduleSlot{}, ErrInvalidAntrolInput
	}
	poly := strings.ToUpper(strings.TrimSpace(req.PolyCode))
	sess := strings.ToUpper(strings.TrimSpace(req.SessionCode))
	if poly == "" || sess == "" {
		return sqlcgen.CoreDoctorScheduleSlot{}, ErrInvalidAntrolInput
	}

	var out sqlcgen.CoreDoctorScheduleSlot
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		var cErr error
		out, cErr = sqlcgen.New(tx).CreateScheduleSlot(ctx, sqlcgen.CreateScheduleSlotParams{
			FacilityID:   facilityID,
			PolyCode:     poly,
			DoctorID:     req.DoctorID,
			ScheduleDate: pgtype.Date{Time: req.ScheduleDate.UTC(), Valid: true},
			SessionCode:  sess,
			QuotaTotal:   req.QuotaTotal,
			HfisRef:      optionalText(req.HFISRef),
		})
		return cErr
	})
	return out, err
}

func (s *Service) BookOmnichannelSlot(ctx context.Context, facilityID, actorID uuid.UUID, req BookSlotRequest) (BookingResult, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || req.SlotID == uuid.Nil || req.PatientID == uuid.Nil {
		return BookingResult{}, ErrInvalidAntrolInput
	}

	channel, ok := validateChannel(req.Channel)
	if !ok {
		return BookingResult{}, fmt.Errorf("%w: kanal pendaftaran omnichannel tidak dikenal", ErrInvalidAntrolInput)
	}
	bioMethod, bioReason, bioSup, err := validateBiometricGate(req.BiometricMethod, req.BiometricExceptionReason, req.BiometricSupervisorID)
	if err != nil {
		return BookingResult{}, err
	}

	initialTask := req.InitialTaskID
	if initialTask == 0 {
		initialTask = 1
	}
	if initialTask != 1 && initialTask != 2 {
		return BookingResult{}, fmt.Errorf("%w: initial_task_id wajib 1 atau 2", ErrInvalidAntrolInput)
	}

	hasRx := true
	if req.HasPrescription != nil {
		hasRx = *req.HasPrescription
	}

	encClass := strings.ToUpper(strings.TrimSpace(req.EncounterClass))
	if encClass == "" {
		encClass = "RJ"
	}
	switch encClass {
	case "IGD", "RJ", "RI", "ICU", "IBS", "VK", "HOME_CARE":
	default:
		return BookingResult{}, fmt.Errorf("%w: encounter_class %q tidak sah", ErrInvalidAntrolInput, encClass)
	}

	// Phase 1: Quick read of slot quota/status without holding DB row locks during Valkey distributed lock acquisition.
	var slotQuotaTotal, slotQuotaUsed int32
	var slotStatus string
	var slotDPJP uuid.UUID
	var slotDate time.Time
	err = db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		slot, gErr := sqlcgen.New(tx).GetScheduleSlotForUpdate(ctx, sqlcgen.GetScheduleSlotForUpdateParams{
			FacilityID: facilityID,
			SlotID:     req.SlotID,
		})
		if gErr != nil {
			return gErr
		}
		slotQuotaTotal = slot.QuotaTotal
		slotQuotaUsed = slot.QuotaUsed
		slotStatus = slot.Status
		slotDPJP = slot.DoctorID
		slotDate = slot.ScheduleDate.Time.UTC()
		return nil
	})
	if err != nil {
		return BookingResult{}, err
	}
	if slotStatus != "OPEN" {
		return BookingResult{}, ErrScheduleClosed
	}

	now := s.nowFn().UTC()
	ttlSec := minSlotTTLSeconds
	if !slotDate.IsZero() {
		if delta := int64(slotDate.Add(48 * time.Hour).Sub(now).Seconds()); delta > ttlSec {
			ttlSec = delta
		}
	}

	// Phase 2: Distributed atomic Valkey Lua capacity gate (decoupled from PG queue_number).
	if _, err = s.locker.AcquireSlot(ctx, facilityID, req.SlotID, slotQuotaTotal, slotQuotaUsed, ttlSec); err != nil {
		return BookingResult{}, err
	}

	// Compensate Valkey capacity automatically if DB persistence fails.
	committed := false
	defer func() {
		if !committed {
			_ = s.locker.ReleaseSlot(context.Background(), facilityID, req.SlotID)
		}
	}()

	screening := empi.EvaluateFrontDoorScreening(req.CoughScreening)
	unitID := req.UnitID
	if unitID == uuid.Nil {
		unitID = req.SlotID
	}
	dpjpID := req.DPJPID
	if dpjpID == uuid.Nil {
		dpjpID = slotDPJP
	}

	idHex := strings.ToUpper(strings.ReplaceAll(uuid.Must(uuid.NewV7()).String(), "-", ""))
	var out BookingResult

	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		slot, gErr := q.GetScheduleSlotForUpdate(ctx, sqlcgen.GetScheduleSlotForUpdateParams{
			FacilityID: facilityID,
			SlotID:     req.SlotID,
		})
		if gErr != nil {
			return gErr
		}
		if slot.Status != "OPEN" {
			return ErrScheduleClosed
		}
		if slot.QuotaUsed >= slot.QuotaTotal {
			return ErrQuotaExhausted
		}
		// Monotonic queue_number assigned exclusively inside locked TX; failed attempts never poison future numbers.
		queueNum := slot.NextQueueNumber + 1
		kodeBooking := fmt.Sprintf("RS-%s-%04d", idHex[len(idHex)-10:], queueNum)

		pat, pErr := q.GetPatientByID(ctx, sqlcgen.GetPatientByIDParams{
			FacilityID: facilityID,
			PatientID:  req.PatientID,
		})
		if pErr != nil {
			if errors.Is(pErr, pgx.ErrNoRows) {
				return fmt.Errorf("%w: pasien tidak ditemukan di fasilitas aktif", ErrInvalidAntrolInput)
			}
			return pErr
		}
		if pat.MergedIntoID.Valid {
			return fmt.Errorf("%w: pasien telah digabungkan ke profil aktif lain; gunakan profil target", ErrInvalidAntrolInput)
		}
		effectiveAirborne := pat.AirbornePrecaution || screening.AirbornePrecaution || pat.TbRoActive || pat.TbBtaPositif
		waitingZone := screening.WaitingZone
		if effectiveAirborne {
			waitingZone = empi.ZonePagodaAirborne
		}
		if effectiveAirborne && !pat.AirbornePrecaution {
			if _, upErr := q.UpdatePatientAirborneFlag(ctx, sqlcgen.UpdatePatientAirborneFlagParams{
				FacilityID:         facilityID,
				PatientID:          pat.PatientID,
				AirbornePrecaution: true,
			}); upErr != nil {
				return upErr
			}
		}

		enc, eErr := q.CreateEncounter(ctx, sqlcgen.CreateEncounterParams{
			FacilityID:         facilityID,
			PatientID:          pat.PatientID,
			UnitID:             unitID,
			DpjpID:             dpjpID,
			EncounterClass:     encClass,
			AirbornePrecaution: effectiveAirborne,
			TbRoActive:         pat.TbRoActive,
		})
		if eErr != nil {
			return eErr
		}

		if _, qErr := q.AdvanceScheduleSlotCounters(ctx, sqlcgen.AdvanceScheduleSlotCountersParams{
			FacilityID:      facilityID,
			SlotID:          req.SlotID,
			QuotaUsed:       slot.QuotaUsed + 1,
			NextQueueNumber: queueNum,
		}); qErr != nil {
			return qErr
		}

		bk, bErr := q.InsertAntrolBooking(ctx, sqlcgen.InsertAntrolBookingParams{
			FacilityID:               facilityID,
			SlotID:                   req.SlotID,
			PatientID:                pat.PatientID,
			EncounterID:              uuid.NullUUID{UUID: enc.EncounterID, Valid: true},
			KodeBooking:              kodeBooking,
			Channel:                  string(channel),
			QueueNumber:              queueNum,
			WaitingZone:              string(waitingZone),
			AirbornePrecaution:       effectiveAirborne,
			HasPrescription:          hasRx,
			BiometricMethod:          string(bioMethod),
			BiometricExceptionReason: optionalText(bioReason),
			BiometricSupervisorID:    optionalNullUUID(bioSup),
			LastTaskID:               initialTask,
			LastTaskAt:               pgtype.Timestamptz{Time: now, Valid: true},
			Status:                   "BOOKED",
		})
		if bErr != nil {
			return bErr
		}

		payloadRaw, mErr := json.Marshal(map[string]any{
			"kode_booking":   kodeBooking,
			"task_id":        initialTask,
			"occurred_at_ms": now.UnixMilli(),
			"channel":        string(channel),
			"queue_number":   queueNum,
			"correlation_id": req.CorrelationID,
			"idempotency":    fmt.Sprintf("antrol:%s:task:%d", kodeBooking, initialTask),
		})
		if mErr != nil {
			return mErr
		}
		ob, oErr := q.InsertOutboxEvent(ctx, sqlcgen.InsertOutboxEventParams{
			FacilityID:    facilityID,
			AggregateType: "antrol_booking",
			AggregateID:   bk.BookingID,
			EventType:     "interop.outbox.bpjs_antrol.v1",
			PayloadJsonb:  payloadRaw,
		})
		if oErr != nil {
			return oErr
		}

		if _, teErr := q.InsertAntrolTaskEvent(ctx, sqlcgen.InsertAntrolTaskEventParams{
			FacilityID:    facilityID,
			BookingID:     bk.BookingID,
			KodeBooking:   kodeBooking,
			TaskID:        initialTask,
			OccurredAt:    pgtype.Timestamptz{Time: now, Valid: true},
			ActorID:       actorID,
			OutboxEventID: ob.EventID,
		}); teErr != nil {
			return teErr
		}

		out = BookingResult{
			BookingID:          bk.BookingID,
			EncounterID:        enc.EncounterID,
			SlotID:             bk.SlotID,
			PatientID:          bk.PatientID,
			KodeBooking:        bk.KodeBooking,
			Channel:            channel,
			QueueNumber:        bk.QueueNumber,
			WaitingZone:        waitingZone,
			AirbornePrecaution: effectiveAirborne,
			HasPrescription:    hasRx,
			LastTaskID:         bk.LastTaskID,
			LastTaskAt:         now,
			Status:             bk.Status,
			OutboxEventID:      ob.EventID,
			Screening:          screening,
		}
		return nil
	})
	if txErr != nil {
		return BookingResult{}, txErr
	}
	committed = true
	return out, nil
}

func (s *Service) RecordTaskProgress(ctx context.Context, facilityID, actorID uuid.UUID, kodeBooking string, nextTaskID int16, occurredAt time.Time, correlationID string) (TaskProgressResult, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || strings.TrimSpace(kodeBooking) == "" {
		return TaskProgressResult{}, ErrInvalidAntrolInput
	}
	if occurredAt.IsZero() {
		occurredAt = s.nowFn()
	}
	tsUTC := occurredAt.UTC()

	var out TaskProgressResult
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		bk, gErr := q.GetAntrolBookingByKodeForUpdate(ctx, sqlcgen.GetAntrolBookingByKodeForUpdateParams{
			FacilityID:  facilityID,
			KodeBooking: strings.TrimSpace(kodeBooking),
		})
		if gErr != nil {
			if errors.Is(gErr, pgx.ErrNoRows) {
				return ErrBookingNotFound
			}
			return gErr
		}
		if bk.Status == "CANCELLED" || bk.Status == "COMPLETED" {
			return ErrInvalidTaskTransition
		}

		nextStatus := "IN_SERVICE"
		if nextTaskID == 99 {
			nextStatus = "CANCELLED"
		} else {
			if bk.Status == "RESCHEDULE_REQUIRED" || nextTaskID != bk.LastTaskID+1 || nextTaskID > 7 {
				return ErrInvalidTaskTransition
			}
			if nextTaskID > 5 && !bk.HasPrescription {
				return fmt.Errorf("%w: kunjungan tanpa resep otomatis selesai pada Task 5", ErrInvalidTaskTransition)
			}
			if nextTaskID == 7 || (nextTaskID == 5 && !bk.HasPrescription) {
				nextStatus = "COMPLETED"
			}
		}

		// Monotonic timestamp guard (FR-005: Task N+1 >= Task N strictly in UTC)
		if bk.LastTaskAt.Valid && tsUTC.Before(bk.LastTaskAt.Time.UTC()) {
			return ErrNonMonotonicTimestamp
		}

		payloadRaw, mErr := json.Marshal(map[string]any{
			"kode_booking":     bk.KodeBooking,
			"task_id":          nextTaskID,
			"occurred_at_ms":   tsUTC.UnixMilli(),
			"status_after":     nextStatus,
			"has_prescription": bk.HasPrescription,
			"correlation_id":   correlationID,
			"idempotency":      fmt.Sprintf("antrol:%s:task:%d", bk.KodeBooking, nextTaskID),
		})
		if mErr != nil {
			return mErr
		}
		ob, oErr := q.InsertOutboxEvent(ctx, sqlcgen.InsertOutboxEventParams{
			FacilityID:    facilityID,
			AggregateType: "antrol_booking",
			AggregateID:   bk.BookingID,
			EventType:     "interop.outbox.bpjs_antrol.v1",
			PayloadJsonb:  payloadRaw,
		})
		if oErr != nil {
			return oErr
		}

		if _, teErr := q.InsertAntrolTaskEvent(ctx, sqlcgen.InsertAntrolTaskEventParams{
			FacilityID:    facilityID,
			BookingID:     bk.BookingID,
			KodeBooking:   bk.KodeBooking,
			TaskID:        nextTaskID,
			OccurredAt:    pgtype.Timestamptz{Time: tsUTC, Valid: true},
			ActorID:       actorID,
			OutboxEventID: ob.EventID,
		}); teErr != nil {
			return teErr
		}

		if _, uErr := q.UpdateAntrolBookingTaskState(ctx, sqlcgen.UpdateAntrolBookingTaskStateParams{
			FacilityID: facilityID,
			BookingID:  bk.BookingID,
			LastTaskID: nextTaskID,
			LastTaskAt: pgtype.Timestamptz{Time: tsUTC, Valid: true},
			Status:     nextStatus,
		}); uErr != nil {
			return uErr
		}

		out = TaskProgressResult{
			BookingID:     bk.BookingID,
			KodeBooking:   bk.KodeBooking,
			TaskID:        nextTaskID,
			OccurredAt:    tsUTC,
			Status:        nextStatus,
			OutboxEventID: ob.EventID,
		}
		return nil
	})
	return out, txErr
}

// GetBookingPatientID resolves the patient owning a booking for mandatory X-Context-Patient-Id validation.
func (s *Service) GetBookingPatientID(ctx context.Context, facilityID uuid.UUID, kodeBooking string) (uuid.UUID, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || strings.TrimSpace(kodeBooking) == "" {
		return uuid.Nil, ErrInvalidAntrolInput
	}
	var patID uuid.UUID
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID}, func(ctx context.Context, tx pgx.Tx) error {
		row, gErr := sqlcgen.New(tx).GetAntrolBookingPatientID(ctx, sqlcgen.GetAntrolBookingPatientIDParams{
			FacilityID:  facilityID,
			KodeBooking: strings.TrimSpace(kodeBooking),
		})
		if gErr != nil {
			if errors.Is(gErr, pgx.ErrNoRows) {
				return ErrBookingNotFound
			}
			return gErr
		}
		patID = row.PatientID
		return nil
	})
	return patID, err
}

func (s *Service) CancelScheduleDoctorLeave(ctx context.Context, facilityID, actorID, slotID uuid.UUID, reason string) (DoctorLeaveResult, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || slotID == uuid.Nil {
		return DoctorLeaveResult{}, ErrInvalidAntrolInput
	}
	cleanReason := strings.TrimSpace(reason)
	if cleanReason == "" {
		cleanReason = "Dokter berhalangan mendadak / cuti"
	}

	var out DoctorLeaveResult
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{FacilityID: facilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		slot, gErr := q.GetScheduleSlotForUpdate(ctx, sqlcgen.GetScheduleSlotForUpdateParams{
			FacilityID: facilityID,
			SlotID:     slotID,
		})
		if gErr != nil {
			return gErr
		}
		if _, sErr := q.UpdateScheduleSlotStatus(ctx, sqlcgen.UpdateScheduleSlotStatusParams{
			FacilityID: facilityID,
			SlotID:     slot.SlotID,
			Status:     "DOCTOR_LEAVE",
		}); sErr != nil {
			return sErr
		}

		bookings, lErr := q.ListActiveBookingsBySlot(ctx, sqlcgen.ListActiveBookingsBySlotParams{
			FacilityID: facilityID,
			SlotID:     slot.SlotID,
		})
		if lErr != nil {
			return lErr
		}

		outboxIDs := make([]uuid.UUID, 0, len(bookings))
		for _, bk := range bookings {
			if _, mErr := q.MarkBookingRescheduleRequired(ctx, sqlcgen.MarkBookingRescheduleRequiredParams{
				FacilityID: facilityID,
				BookingID:  bk.BookingID,
			}); mErr != nil {
				return mErr
			}
			payloadRaw, jErr := json.Marshal(map[string]any{
				"kode_booking": bk.KodeBooking,
				"patient_id":   bk.PatientID.String(),
				"slot_id":      slot.SlotID.String(),
				"poly_code":    slot.PolyCode,
				"channel":      "WHATSAPP_GATEWAY",
				"reason":       cleanReason,
			})
			if jErr != nil {
				return jErr
			}
			ob, oErr := q.InsertOutboxEvent(ctx, sqlcgen.InsertOutboxEventParams{
				FacilityID:    facilityID,
				AggregateType: "antrol_doctor_leave",
				AggregateID:   bk.BookingID,
				EventType:     "whatsapp.antrol.doctor_leave_reschedule.v1",
				PayloadJsonb:  payloadRaw,
			})
			if oErr != nil {
				return oErr
			}
			outboxIDs = append(outboxIDs, ob.EventID)
		}
		out = DoctorLeaveResult{
			SlotID:            slot.SlotID,
			AffectedBookings:  len(bookings),
			BroadcastOutboxID: outboxIDs,
		}
		return nil
	})
	return out, txErr
}

func validateChannel(c Channel) (Channel, bool) {
	up := Channel(strings.ToUpper(strings.TrimSpace(string(c))))
	switch up {
	case ChannelLoket, ChannelAPMKiosk, ChannelMobileJKN, ChannelPortalWeb, ChannelWhatsApp, ChannelSapawarga:
		return up, true
	default:
		return "", false
	}
}

func validateBiometricGate(m BiometricMethod, reason string, supervisorID uuid.UUID) (BiometricMethod, string, uuid.UUID, error) {
	up := BiometricMethod(strings.ToUpper(strings.TrimSpace(string(m))))
	switch up {
	case BioFrista, BioFingerprint, BioEKTP:
		return up, "", uuid.Nil, nil
	case BioException:
		cleanReason := strings.TrimSpace(reason)
		if utf8.RuneCountInString(cleanReason) < 5 || supervisorID == uuid.Nil {
			return "", "", uuid.Nil, ErrBiometricGateFailed
		}
		return up, cleanReason, supervisorID, nil
	default:
		return "", "", uuid.Nil, ErrBiometricGateFailed
	}
}

func optionalText(s string) pgtype.Text {
	clean := strings.TrimSpace(s)
	if clean == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: clean, Valid: true}
}

func optionalNullUUID(id uuid.UUID) uuid.NullUUID {
	if id == uuid.Nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: id, Valid: true}
}
