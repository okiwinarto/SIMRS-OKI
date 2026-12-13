package iam_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/iam"
)

type mapCredentialStore struct {
	records map[uuid.UUID]iam.PractitionerCredential
}

func (m *mapCredentialStore) GetCredential(_ context.Context, facilityID, practitionerID uuid.UUID) (iam.PractitionerCredential, error) {
	rec, ok := m.records[practitionerID]
	if !ok || rec.FacilityID != facilityID {
		return iam.PractitionerCredential{}, pgx.ErrNoRows
	}
	return rec, nil
}

func TestCredentialGateEnforcesSTRSIPRKKGraceAndPPR(t *testing.T) {
	t.Parallel()

	facID := uuid.Must(uuid.NewV7())
	pracID := uuid.Must(uuid.NewV7())
	direkturID := uuid.Must(uuid.NewV7())
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

	dateOffset := func(days int) *time.Time {
		d := time.Date(now.Year(), now.Month(), now.Day()+days, 0, 0, 0, 0, time.UTC)
		return &d
	}

	t.Run("active lifetime STR + valid SIP + valid RKK permits clinical execution", func(t *testing.T) {
		spy := &spyViolationLogger{}
		store := &mapCredentialStore{records: map[uuid.UUID]iam.PractitionerCredential{
			pracID: {
				FacilityID:    facID,
				PractitionerID: pracID,
				STRNumber:     "STR-LIFE-01",
				STRValidUntil: nil,
				SIPNumber:     "SIP-01",
				SIPValidUntil: *dateOffset(30),
				RKKValidUntil: dateOffset(30),
				IsActive:      true,
			},
		}}
		gate := iam.NewCredentialGate(store, spy)
		for _, act := range []iam.ClinicalActionKind{
			iam.ActionCPOEOrder,
			iam.ActionPrescribeNarcotic,
			iam.ActionSignTTE,
			iam.ActionSurgeryExecute,
		} {
			require.NoError(t, gate.Check(context.Background(), facID, pracID, act, now))
		}
		require.Empty(t, spy.events)
	})

	t.Run("expired SIP without grace blocks execution and logs violation", func(t *testing.T) {
		spy := &spyViolationLogger{}
		store := &mapCredentialStore{records: map[uuid.UUID]iam.PractitionerCredential{
			pracID: {
				FacilityID:    facID,
				PractitionerID: pracID,
				STRNumber:     "STR-01",
				SIPNumber:     "SIP-OLD",
				SIPValidUntil: *dateOffset(-1),
				IsActive:      true,
			},
		}}
		gate := iam.NewCredentialGate(store, spy)
		err := gate.Check(context.Background(), facID, pracID, iam.ActionPrescribeNarcotic, now)
		require.ErrorIs(t, err, iam.ErrCredentialBlocked)
		require.Len(t, spy.events, 1)
		require.Equal(t, "CREDENTIAL_EXPIRED_OR_INACTIVE", spy.events[0].ViolationCode)

		// CLINICAL_READ bypasses execution lock
		require.NoError(t, gate.Check(context.Background(), facID, pracID, iam.ActionClinicalRead, now))
	})

	t.Run("expired SIP requires non-nil grace_approved_by for grace period", func(t *testing.T) {
		unapprovedStore := &mapCredentialStore{records: map[uuid.UUID]iam.PractitionerCredential{
			pracID: {
				FacilityID:       facID,
				PractitionerID:   pracID,
				STRNumber:        "STR-01",
				SIPNumber:        "SIP-OLD",
				SIPValidUntil:    *dateOffset(-2),
				GracePeriodUntil: dateOffset(7),
				GraceApprovedBy:  nil,
				IsActive:         true,
			},
		}}
		gateUnapproved := iam.NewCredentialGate(unapprovedStore, nil)
		require.ErrorIs(t, gateUnapproved.Check(context.Background(), facID, pracID, iam.ActionSignTTE, now), iam.ErrCredentialBlocked)

		approvedStore := &mapCredentialStore{records: map[uuid.UUID]iam.PractitionerCredential{
			pracID: {
				FacilityID:       facID,
				PractitionerID:   pracID,
				STRNumber:        "STR-01",
				SIPNumber:        "SIP-OLD",
				SIPValidUntil:    *dateOffset(-2),
				GracePeriodUntil: dateOffset(7),
				GraceApprovedBy:  &direkturID,
				IsActive:         true,
			},
		}}
		gateApproved := iam.NewCredentialGate(approvedStore, nil)
		require.NoError(t, gateApproved.Check(context.Background(), facID, pracID, iam.ActionSignTTE, now))
	})

	t.Run("expired STR, expired RKK, inactive flag, or missing credential blocks", func(t *testing.T) {
		cases := []struct {
			name string
			rec  *iam.PractitionerCredential
		}{
			{
				name: "expired STR",
				rec: &iam.PractitionerCredential{
					FacilityID:     facID,
					PractitionerID: pracID,
					STRNumber:      "STR-01",
					STRValidUntil:  dateOffset(-1),
					SIPNumber:      "SIP-01",
					SIPValidUntil:  *dateOffset(30),
					IsActive:       true,
				},
			},
			{
				name: "expired RKK",
				rec: &iam.PractitionerCredential{
					FacilityID:     facID,
					PractitionerID: pracID,
					STRNumber:      "STR-01",
					SIPNumber:      "SIP-01",
					SIPValidUntil:  *dateOffset(30),
					RKKValidUntil:  dateOffset(-1),
					IsActive:       true,
				},
			},
			{
				name: "blank STR number",
				rec: &iam.PractitionerCredential{
					FacilityID:     facID,
					PractitionerID: pracID,
					STRNumber:      "   ",
					SIPNumber:      "SIP-01",
					SIPValidUntil:  *dateOffset(30),
					IsActive:       true,
				},
			},
			{
				name: "blank SIP number",
				rec: &iam.PractitionerCredential{
					FacilityID:     facID,
					PractitionerID: pracID,
					STRNumber:      "STR-01",
					SIPNumber:      "",
					SIPValidUntil:  *dateOffset(30),
					IsActive:       true,
				},
			},
			{
				name: "self-approved grace period rejected",
				rec: &iam.PractitionerCredential{
					FacilityID:       facID,
					PractitionerID:   pracID,
					STRNumber:        "STR-01",
					SIPNumber:        "SIP-OLD",
					SIPValidUntil:    *dateOffset(-2),
					GracePeriodUntil: dateOffset(7),
					GraceApprovedBy:  &pracID,
					IsActive:         true,
				},
			},
			{
				name: "inactive credential",
				rec: &iam.PractitionerCredential{
					FacilityID:     facID,
					PractitionerID: pracID,
					STRNumber:      "STR-01",
					SIPNumber:      "SIP-01",
					SIPValidUntil:  *dateOffset(30),
					IsActive:       false,
				},
			},
			{
				name: "missing row",
				rec:  nil,
			},
		}

		for _, tc := range cases {
			spy := &spyViolationLogger{}
			recs := map[uuid.UUID]iam.PractitionerCredential{}
			if tc.rec != nil {
				recs[pracID] = *tc.rec
			}
			gate := iam.NewCredentialGate(&mapCredentialStore{records: recs}, spy)
			err := gate.Check(context.Background(), facID, pracID, iam.ActionCPOEOrder, now)
			require.ErrorIs(t, err, iam.ErrCredentialBlocked, tc.name)
			require.Len(t, spy.events, 1, tc.name)
		}
	})

	t.Run("radiation operation requires active BALIS BAPETEN / SIB PPR license (Red Line #14)", func(t *testing.T) {
		spy := &spyViolationLogger{}
		store := &mapCredentialStore{records: map[uuid.UUID]iam.PractitionerCredential{
			pracID: {
				FacilityID:     facID,
				PractitionerID: pracID,
				STRNumber:      "STR-RAD-01",
				SIPNumber:      "SIP-RAD-01",
				SIPValidUntil:  *dateOffset(30),
				IsRadiatorPPR:  false,
				IsActive:       true,
			},
		}}
		gate := iam.NewCredentialGate(store, spy)
		err := gate.Check(context.Background(), facID, pracID, iam.ActionRadiationOperate, now)
		require.ErrorIs(t, err, iam.ErrCredentialBlocked)
		require.Equal(t, "PPR_LICENSE_REQUIRED", spy.events[0].ViolationCode)

		store.records[pracID] = iam.PractitionerCredential{
			FacilityID:     facID,
			PractitionerID: pracID,
			STRNumber:      "STR-RAD-01",
			SIPNumber:      "SIP-RAD-01",
			SIPValidUntil:  *dateOffset(30),
			IsRadiatorPPR:  true,
			IsActive:       true,
		}
		require.NoError(t, gate.Check(context.Background(), facID, pracID, iam.ActionRadiationOperate, now))
	})

	t.Run("WIB midnight cutoff enforces expiration at 00:00 Asia/Jakarta rather than UTC", func(t *testing.T) {
		spy := &spyViolationLogger{}
		sipUntil := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
		store := &mapCredentialStore{records: map[uuid.UUID]iam.PractitionerCredential{
			pracID: {
				FacilityID:     facID,
				PractitionerID: pracID,
				STRNumber:      "STR-WIB-01",
				SIPNumber:      "SIP-WIB-01",
				SIPValidUntil:  sipUntil,
				IsActive:       true,
			},
		}}
		gate := iam.NewCredentialGate(store, spy)

		// 2026-12-13 23:59:59 WIB == 2026-12-13 16:59:59 UTC -> still valid
		beforeWIBMidnight := time.Date(2026, 12, 13, 16, 59, 59, 0, time.UTC)
		require.NoError(t, gate.Check(context.Background(), facID, pracID, iam.ActionCPOEOrder, beforeWIBMidnight))

		// 2026-12-14 00:00:00 WIB == 2026-12-13 17:00:00 UTC -> expired immediately in WIB
		atWIBMidnight := time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC)
		err := gate.Check(context.Background(), facID, pracID, iam.ActionCPOEOrder, atWIBMidnight)
		require.ErrorIs(t, err, iam.ErrCredentialBlocked)
		require.Len(t, spy.events, 1)
		require.Equal(t, "CREDENTIAL_EXPIRED_OR_INACTIVE", spy.events[0].ViolationCode)
	})
}
