package iam

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// StepUpACR identifies tokens issued after fresh FIDO2 Passkey or Smartcard NFC verification.
const StepUpACR = "urn:simrs:acr:fido2-stepup"

// SecurityViolationRecord captures sanitized security breach attempts (BOLA, DS4P, Expired Credential, BTG Abuse).
type SecurityViolationRecord struct {
	FacilityID      uuid.UUID
	ActorID         *uuid.UUID
	ViolationCode   string
	ResourcePath    string
	HttpMethod      string
	DetailSanitized string
	CorrelationID   string
}

// SecurityViolationLogger persists immutable audit records for rejected access attempts.
type SecurityViolationLogger interface {
	LogViolation(ctx context.Context, rec SecurityViolationRecord) error
}

// Principal represents the authenticated actor extracted from a verified Keycloak OIDC access token.
type Principal struct {
	Subject          string
	ActorID          uuid.UUID
	PractitionerID   uuid.UUID
	FacilityIDs      []uuid.UUID
	ActiveFacilityID uuid.UUID
	UnitIDs          []uuid.UUID
	Roles            []string
	DS4PClearances   []string
	AMR              []string
	ACR              string
	AuthTime         time.Time
	TokenID          string
}

func (p *Principal) HasRole(role string) bool {
	if p == nil {
		return false
	}
	return slices.ContainsFunc(p.Roles, func(r string) bool {
		return strings.EqualFold(strings.TrimSpace(r), strings.TrimSpace(role))
	})
}

func (p *Principal) HasFacility(facilityID uuid.UUID) bool {
	if p == nil || facilityID == uuid.Nil {
		return false
	}
	return slices.Contains(p.FacilityIDs, facilityID)
}

func (p *Principal) HasUnit(unitID uuid.UUID) bool {
	if p == nil || unitID == uuid.Nil {
		return false
	}
	return slices.Contains(p.UnitIDs, unitID)
}

func (p *Principal) HasDS4PClearance(level string) bool {
	if p == nil {
		return false
	}
	target := strings.ToUpper(strings.TrimSpace(level))
	switch target {
	case "", "N":
		return true
	case "R":
		return slices.ContainsFunc(p.DS4PClearances, func(c string) bool {
			u := strings.ToUpper(strings.TrimSpace(c))
			return u == "R" || u == "V"
		})
	case "V":
		return slices.ContainsFunc(p.DS4PClearances, func(c string) bool {
			return strings.EqualFold(strings.TrimSpace(c), "V")
		})
	default:
		return false
	}
}

type principalCtxKey struct{}

// ContextWithPrincipal binds the verified Principal into request context.
func ContextWithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey{}, p)
}

// PrincipalFromContext retrieves the verified Principal if present.
func PrincipalFromContext(ctx context.Context) (*Principal, bool) {
	if ctx == nil {
		return nil, false
	}
	p, ok := ctx.Value(principalCtxKey{}).(*Principal)
	return p, ok && p != nil
}
