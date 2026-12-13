package iam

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

	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

const (
	minBTGDetailRunes  = 20
	minBTGMinutes      = int32(30)
	maxBTGMinutes      = int32(60)
	defaultBTGStepMax  = 5 * time.Minute
)

var (
	ErrStepUpRequired  = errors.New("step-up FIDO2/NFC diperlukan sebelum aktivasi Break-the-Glass")
	ErrInvalidBTGInput = errors.New("parameter aktivasi Break-the-Glass tidak valid")
	ErrBTGForbidden    = errors.New("aktor tidak berwenang pada operasi Break-the-Glass")
	ErrBTGNotFound     = errors.New("grant Break-the-Glass tidak ditemukan")
)

type BTGActivateRequest struct {
	PatientID       uuid.UUID `json:"patient_id"`
	ReasonCode      string    `json:"reason_code"`
	ReasonDetail    string    `json:"reason_detail"`
	DurationMinutes int32     `json:"duration_minutes"`
}

type BTGActivateResult struct {
	BTGID           uuid.UUID `json:"btg_id"`
	FacilityID      uuid.UUID `json:"facility_id"`
	ActorID         uuid.UUID `json:"actor_id"`
	PatientID       uuid.UUID `json:"patient_id"`
	ReasonCode      string    `json:"reason_code"`
	GrantedMinutes  int32     `json:"granted_minutes"`
	ExpiresAt       time.Time `json:"expires_at"`
	DPOAlertEventID uuid.UUID `json:"dpo_alert_event_id"`
}

// BTGService handles time-limited emergency access with atomic DPO/Kepala RM/Wazuh Outbox alerts.
type BTGService struct {
	pool            *pgxpool.Pool
	pdp             PolicyEvaluator
	violationLogger SecurityViolationLogger
}

func NewBTGService(pool *pgxpool.Pool, pdp PolicyEvaluator, violationLogger SecurityViolationLogger) *BTGService {
	if pdp == nil {
		pdp = NewLocalPolicyEngine()
	}
	return &BTGService{
		pool:            pool,
		pdp:             pdp,
		violationLogger: violationLogger,
	}
}

// Activate validates fresh FIDO2/NFC step-up, writes a sanitized DPO/Wazuh outbox alert, and logs audit.btg_events atomically.
func (s *BTGService) Activate(ctx context.Context, principal *Principal, req BTGActivateRequest, now time.Time) (BTGActivateResult, error) {
	if s == nil || s.pool == nil {
		return BTGActivateResult{}, errors.New("btg service not configured")
	}
	if principal == nil || principal.ActiveFacilityID == uuid.Nil || principal.ActorID == uuid.Nil {
		return BTGActivateResult{}, ErrBTGForbidden
	}

	if err := ValidateStepUp(principal, now, defaultBTGStepMax); err != nil {
		if s.violationLogger != nil {
			actorCopy := principal.ActorID
			_ = s.violationLogger.LogViolation(ctx, SecurityViolationRecord{
				FacilityID:      principal.ActiveFacilityID,
				ActorID:         &actorCopy,
				ViolationCode:   "BTG_STEPUP_MISSING_OR_STALE",
				ResourcePath:    "/api/v1/iam/break-the-glass",
				HttpMethod:      "POST",
				DetailSanitized: "upaya aktivasi Break-the-Glass tanpa token step-up FIDO2/NFC segar",
			})
		}
		return BTGActivateResult{}, fmt.Errorf("%w: %v", ErrStepUpRequired, err)
	}

	decision, err := s.pdp.Evaluate(ctx, AccessRequest{
		Principal:    principal,
		ResourceKind: "break_the_glass",
		Action:       "activate",
		FacilityID:   principal.ActiveFacilityID,
		PatientID:    req.PatientID,
	})
	if err != nil || !decision.Allowed {
		if s.violationLogger != nil {
			actorCopy := principal.ActorID
			code := "BTG_ACTIVATE_FORBIDDEN"
			detail := "aktor tidak berwenang mengaktifkan Break-the-Glass"
			if err == nil && decision.ReasonCode != "" {
				code = decision.ReasonCode
			}
			if err == nil && decision.ReasonDetail != "" {
				detail = decision.ReasonDetail
			}
			_ = s.violationLogger.LogViolation(ctx, SecurityViolationRecord{
				FacilityID:      principal.ActiveFacilityID,
				ActorID:         &actorCopy,
				ViolationCode:   code,
				ResourcePath:    "/api/v1/iam/break-the-glass",
				HttpMethod:      "POST",
				DetailSanitized: detail,
			})
		}
		return BTGActivateResult{}, ErrBTGForbidden
	}

	reasonCode := strings.ToUpper(strings.TrimSpace(req.ReasonCode))
	switch reasonCode {
	case "IGD_EMERGENCY", "CODE_BLUE", "URGENT_CONSULT", "RESUSCITATION":
	default:
		return BTGActivateResult{}, fmt.Errorf("%w: reason_code harus IGD_EMERGENCY, CODE_BLUE, URGENT_CONSULT, atau RESUSCITATION", ErrInvalidBTGInput)
	}

	reasonDetail := strings.TrimSpace(req.ReasonDetail)
	if utf8.RuneCountInString(reasonDetail) < minBTGDetailRunes {
		return BTGActivateResult{}, fmt.Errorf("%w: reason_detail wajib minimal 20 karakter bermakna", ErrInvalidBTGInput)
	}

	if req.PatientID == uuid.Nil {
		return BTGActivateResult{}, fmt.Errorf("%w: patient_id wajib diisi", ErrInvalidBTGInput)
	}

	minutes := req.DurationMinutes
	if minutes == 0 {
		minutes = minBTGMinutes
	}
	if minutes < minBTGMinutes || minutes > maxBTGMinutes {
		return BTGActivateResult{}, fmt.Errorf("%w: durasi token Break-the-Glass wajib 30..60 menit", ErrInvalidBTGInput)
	}

	expiresAt := now.UTC().Add(time.Duration(minutes) * time.Minute)
	alertPayload, err := json.Marshal(map[string]any{
		"facility_id":      principal.ActiveFacilityID.String(),
		"actor_id":         principal.ActorID.String(),
		"patient_id":       req.PatientID.String(),
		"reason_code":      reasonCode,
		"granted_minutes":  minutes,
		"expires_at":       expiresAt.Format(time.RFC3339),
		"targets":          []string{"DPO_PPDP", "KEPALA_RM", "WAZUH_SIEM"},
		"review_sla_hours": 24,
	})
	if err != nil {
		return BTGActivateResult{}, fmt.Errorf("encode BTG outbox payload: %w", err)
	}

	var result BTGActivateResult
	txErr := db.WithTenantTx(ctx, s.pool, db.TenantContext{
		FacilityID: principal.ActiveFacilityID,
		ActorID:    principal.ActorID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		outboxRow, oErr := q.InsertOutboxEvent(ctx, sqlcgen.InsertOutboxEventParams{
			FacilityID:    principal.ActiveFacilityID,
			AggregateType: "btg_patient",
			AggregateID:   req.PatientID,
			EventType:     "security.btg.activated",
			PayloadJsonb:  alertPayload,
		})
		if oErr != nil {
			return fmt.Errorf("insert BTG outbox alert: %w", oErr)
		}

		btgRow, bErr := q.InsertBTGEvent(ctx, sqlcgen.InsertBTGEventParams{
			FacilityID:      principal.ActiveFacilityID,
			ActorID:         principal.ActorID,
			PatientID:       req.PatientID,
			ReasonCode:      reasonCode,
			ReasonDetail:    reasonDetail,
			StepUpAcr:       principal.ACR,
			StepUpAmr:       slicesCloneOrEmpty(principal.AMR),
			GrantedMinutes:  minutes,
			ExpiresAt:       pgtype.Timestamptz{Time: expiresAt, Valid: true},
			DpoAlertEventID: outboxRow.EventID,
		})
		if bErr != nil {
			return fmt.Errorf("insert audit.btg_events: %w", bErr)
		}

		result = BTGActivateResult{
			BTGID:           btgRow.BtgID,
			FacilityID:      btgRow.FacilityID,
			ActorID:         btgRow.ActorID,
			PatientID:       btgRow.PatientID,
			ReasonCode:      btgRow.ReasonCode,
			GrantedMinutes:  btgRow.GrantedMinutes,
			ExpiresAt:       btgRow.ExpiresAt.Time,
			DPOAlertEventID: btgRow.DpoAlertEventID,
		}
		return nil
	})
	if txErr != nil {
		return BTGActivateResult{}, txErr
	}
	return result, nil
}

// ValidateActiveGrant returns true iff the BTG grant exists for this exact actor, facility, and patient, is unexpired, and unrevoked.
func (s *BTGService) ValidateActiveGrant(ctx context.Context, facilityID, actorID, patientID, btgID uuid.UUID, now time.Time) (bool, error) {
	if s == nil || s.pool == nil || facilityID == uuid.Nil || actorID == uuid.Nil || patientID == uuid.Nil || btgID == uuid.Nil {
		return false, nil
	}
	var found bool
	err := db.WithTenantTx(ctx, s.pool, db.TenantContext{
		FacilityID: facilityID,
		ActorID:    actorID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		_, gErr := sqlcgen.New(tx).GetActiveBTGEvent(ctx, sqlcgen.GetActiveBTGEventParams{
			BtgID:      btgID,
			FacilityID: facilityID,
			ActorID:    actorID,
			PatientID:  patientID,
			ExpiresAt:  pgtype.Timestamptz{Time: now.UTC(), Valid: true},
		})
		if gErr == nil {
			found = true
			return nil
		}
		if errors.Is(gErr, pgx.ErrNoRows) {
			return nil
		}
		return gErr
	})
	return found, err
}

// RevokeGrant enables DPO_PPDP to terminate an active Break-the-Glass grant prior to TTL expiry.
func (s *BTGService) RevokeGrant(ctx context.Context, dpoPrincipal *Principal, btgID uuid.UUID, reason string) error {
	if s == nil || s.pool == nil || dpoPrincipal == nil || dpoPrincipal.ActiveFacilityID == uuid.Nil || dpoPrincipal.ActorID == uuid.Nil || btgID == uuid.Nil {
		return ErrBTGForbidden
	}
	dec, err := s.pdp.Evaluate(ctx, AccessRequest{
		Principal:    dpoPrincipal,
		ResourceKind: "break_the_glass",
		Action:       "revoke",
		FacilityID:   dpoPrincipal.ActiveFacilityID,
	})
	if err != nil || !dec.Allowed {
		if s.violationLogger != nil {
			actorCopy := dpoPrincipal.ActorID
			code := "BTG_REVOKE_FORBIDDEN"
			if err == nil && dec.ReasonCode != "" {
				code = dec.ReasonCode
			}
			_ = s.violationLogger.LogViolation(ctx, SecurityViolationRecord{
				FacilityID:      dpoPrincipal.ActiveFacilityID,
				ActorID:         &actorCopy,
				ViolationCode:   code,
				ResourcePath:    "/api/v1/iam/break-the-glass/" + btgID.String() + "/revoke",
				HttpMethod:      "POST",
				DetailSanitized: "upaya pencabutan Break-the-Glass tanpa otoritas DPO/PPDP",
			})
		}
		return ErrBTGForbidden
	}
	cleanReason := strings.TrimSpace(reason)
	if cleanReason == "" {
		cleanReason = "Dicabut oleh DPO/PPDP setelah verifikasi"
	}
	return db.WithTenantTx(ctx, s.pool, db.TenantContext{
		FacilityID: dpoPrincipal.ActiveFacilityID,
		ActorID:    dpoPrincipal.ActorID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		if _, gErr := q.GetBTGEventByID(ctx, sqlcgen.GetBTGEventByIDParams{
			FacilityID: dpoPrincipal.ActiveFacilityID,
			BtgID:      btgID,
		}); gErr != nil {
			if errors.Is(gErr, pgx.ErrNoRows) {
				return ErrBTGNotFound
			}
			return gErr
		}
		_, rErr := q.InsertBTGRevocation(ctx, sqlcgen.InsertBTGRevocationParams{
			FacilityID: dpoPrincipal.ActiveFacilityID,
			BtgID:      btgID,
			RevokedBy:  dpoPrincipal.ActorID,
			Reason:     cleanReason,
		})
		return rErr
	})
}

// RecordDPOReview appends an immutable DPO forensic review verdict (< 24h SLA).
func (s *BTGService) RecordDPOReview(ctx context.Context, dpoPrincipal *Principal, btgID uuid.UUID, verdict, notes string) error {
	if s == nil || s.pool == nil || dpoPrincipal == nil || dpoPrincipal.ActiveFacilityID == uuid.Nil || dpoPrincipal.ActorID == uuid.Nil || btgID == uuid.Nil {
		return ErrBTGForbidden
	}
	dec, err := s.pdp.Evaluate(ctx, AccessRequest{
		Principal:    dpoPrincipal,
		ResourceKind: "break_the_glass",
		Action:       "review",
		FacilityID:   dpoPrincipal.ActiveFacilityID,
	})
	if err != nil || !dec.Allowed {
		if s.violationLogger != nil {
			actorCopy := dpoPrincipal.ActorID
			code := "BTG_REVIEW_FORBIDDEN"
			if err == nil && dec.ReasonCode != "" {
				code = dec.ReasonCode
			}
			_ = s.violationLogger.LogViolation(ctx, SecurityViolationRecord{
				FacilityID:      dpoPrincipal.ActiveFacilityID,
				ActorID:         &actorCopy,
				ViolationCode:   code,
				ResourcePath:    "/api/v1/iam/break-the-glass/" + btgID.String() + "/reviews",
				HttpMethod:      "POST",
				DetailSanitized: "upaya peninjauan forensik Break-the-Glass tanpa otoritas DPO/PPDP",
			})
		}
		return ErrBTGForbidden
	}
	v := strings.ToUpper(strings.TrimSpace(verdict))
	switch v {
	case "JUSTIFIED", "UNJUSTIFIED_INCIDENT", "NEEDS_CLARIFICATION":
	default:
		return fmt.Errorf("%w: verdict audit DPO tidak dikenal", ErrInvalidBTGInput)
	}
	cleanNotes := strings.TrimSpace(notes)
	if v == "UNJUSTIFIED_INCIDENT" && cleanNotes == "" {
		return fmt.Errorf("%w: catatan investigasi wajib diisi untuk verdict UNJUSTIFIED_INCIDENT", ErrInvalidBTGInput)
	}
	return db.WithTenantTx(ctx, s.pool, db.TenantContext{
		FacilityID: dpoPrincipal.ActiveFacilityID,
		ActorID:    dpoPrincipal.ActorID,
	}, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		if _, gErr := q.GetBTGEventByID(ctx, sqlcgen.GetBTGEventByIDParams{
			FacilityID: dpoPrincipal.ActiveFacilityID,
			BtgID:      btgID,
		}); gErr != nil {
			if errors.Is(gErr, pgx.ErrNoRows) {
				return ErrBTGNotFound
			}
			return gErr
		}
		_, rErr := q.InsertBTGDPOReview(ctx, sqlcgen.InsertBTGDPOReviewParams{
			FacilityID: dpoPrincipal.ActiveFacilityID,
			BtgID:      btgID,
			DpoActorID: dpoPrincipal.ActorID,
			Verdict:    v,
			Notes:      cleanNotes,
		})
		return rErr
	})
}
