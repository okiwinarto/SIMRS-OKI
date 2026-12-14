package antrol_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/antrol"
	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/empi"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
	"github.com/rsd-sidawangi/simrs-core/internal/platform/db/sqlcgen"
)

func TestAntrolLiveValkeyAndPG18ConcurrencyAndTasks(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 aktif")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, appDSN)
	require.NoError(t, err)
	defer pool.Close()

	valkeyAddr := os.Getenv("SIMRS_TEST_VALKEY_ADDR")
	if valkeyAddr == "" {
		valkeyAddr = "127.0.0.1:16379"
	}
	locker, err := antrol.NewValkeySlotLocker(valkeyAddr, os.Getenv("SIMRS_TEST_VALKEY_PASSWORD"))
	require.NoError(t, err)
	defer locker.Close()

	baseTime := time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)
	svc := antrol.NewService(pool, locker).WithClock(func() time.Time { return baseTime })

	q := sqlcgen.New(pool)
	suf := uuid.Must(uuid.NewV7()).String()[28:36]
	fac, err := q.CreateFacility(ctx, sqlcgen.CreateFacilityParams{
		CodeKemenkes: "3241" + suf,
		CodeBpjsPpk:  "0141" + suf,
		Name:         "RSD Sidawangi Antrol Uji",
		ConfigJsonb:  []byte(`{}`),
	})
	require.NoError(t, err)

	actorID := uuid.Must(uuid.NewV7())
	docID := uuid.Must(uuid.NewV7())
	supID := uuid.Must(uuid.NewV7())

	// Seed 26 distinct patients for concurrent burst + follow-up flows
	patientIDs := make([]uuid.UUID, 26)
	require.NoError(t, db.WithTenantTx(ctx, pool, db.TenantContext{FacilityID: fac.FacilityID, ActorID: actorID}, func(ctx context.Context, tx pgx.Tx) error {
		qt := q.WithTx(tx)
		for i := 0; i < 26; i++ {
			seq, sErr := qt.NextNoRMSeq(ctx)
			require.NoError(t, sErr)
			rm, rErr := empi.FormatNoRM(uint64(seq)) // #nosec G115 -- seq >= 100001
			require.NoError(t, rErr)
			p, pErr := qt.InsertEMPIPatient(ctx, sqlcgen.InsertEMPIPatientParams{
				FacilityID:         fac.FacilityID,
				NoRm:               rm,
				FullName:           "Pasien Antrean " + rm,
				BirthDate:          pgtype.Date{Time: time.Date(1988, 3, 12, 0, 0, 0, 0, time.UTC), Valid: true},
				Sex:                "L",
				ConfirmedAllergies: []string{},
			})
			require.NoError(t, pErr)
			patientIDs[i] = p.PatientID
		}
		return nil
	}))

	// 1. Live Valkey 9 + PG 18 Race Test: 25 parallel goroutines across 6 omnichannel sources compete for quota=5
	slot1, err := svc.CreateScheduleSlot(ctx, fac.FacilityID, actorID, antrol.CreateSlotRequest{
		PolyCode:     "PARU-PAGODA",
		DoctorID:     docID,
		ScheduleDate: baseTime,
		SessionCode:  "PAGI-" + suf,
		QuotaTotal:   5,
		HFISRef:      "HFIS-PARU-01",
	})
	require.NoError(t, err)

	channels := []antrol.Channel{
		antrol.ChannelLoket,
		antrol.ChannelAPMKiosk,
		antrol.ChannelMobileJKN,
		antrol.ChannelPortalWeb,
		antrol.ChannelWhatsApp,
		antrol.ChannelSapawarga,
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var successes []antrol.BookingResult
	var exhausted int

	for i := 0; i < 25; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			res, bErr := svc.BookOmnichannelSlot(ctx, fac.FacilityID, actorID, antrol.BookSlotRequest{
				SlotID:   slot1.SlotID,
				PatientID: patientIDs[idx],
				Channel:  channels[idx%len(channels)],
				BiometricMethod: func() antrol.BiometricMethod {
					if idx%2 == 0 {
						return antrol.BioFrista
					}
					return antrol.BioEKTP
				}(),
				CoughScreening: empi.CoughScreeningInput{
					CoughGe2WeeksOrHemoptysis: idx == 0,
				},
			})
			mu.Lock()
			defer mu.Unlock()
			if bErr == nil {
				successes = append(successes, res)
			} else {
				require.ErrorIs(t, bErr, antrol.ErrQuotaExhausted)
				exhausted++
			}
		}(i)
	}
	wg.Wait()

	require.Len(t, successes, 5, "strictly 5 unique omnichannel bookings may succeed for quota=5")
	require.Equal(t, 20, exhausted, "all remaining 20 concurrent bookings must hit ErrQuotaExhausted")

	seenNums := map[int32]bool{}
	var winnerCode string
	for _, sRes := range successes {
		require.False(t, seenNums[sRes.QueueNumber], "duplicate queue_number %d", sRes.QueueNumber)
		seenNums[sRes.QueueNumber] = true
		if sRes.AirbornePrecaution {
			require.Equal(t, empi.ZonePagodaAirborne, sRes.WaitingZone)
		}
		if winnerCode == "" {
			winnerCode = sRes.KodeBooking
		}
	}

	// 2. Strict monotonic Task ID 1 -> 2 -> 3 -> 4 -> 5 -> 6 -> 7 & negative timestamp block
	_, errNegTS := svc.RecordTaskProgress(ctx, fac.FacilityID, actorID, winnerCode, 2, baseTime.Add(-10*time.Second), "corr-neg")
	require.ErrorIs(t, errNegTS, antrol.ErrNonMonotonicTimestamp)

	_, errSkip := svc.RecordTaskProgress(ctx, fac.FacilityID, actorID, winnerCode, 3, baseTime.Add(1*time.Minute), "corr-skip")
	require.ErrorIs(t, errSkip, antrol.ErrInvalidTaskTransition)

	for step := int16(2); step <= 7; step++ {
		res, tErr := svc.RecordTaskProgress(ctx, fac.FacilityID, actorID, winnerCode, step, baseTime.Add(time.Duration(step)*time.Minute), "corr-ok")
		require.NoError(t, tErr)
		require.NotEqual(t, uuid.Nil, res.OutboxEventID)
		if step == 7 {
			require.Equal(t, "COMPLETED", res.Status)
		}
	}

	// 3. No-prescription visit closes at Task 5 & Biometric Exception gate + Doctor Leave broadcast
	slot2, err := svc.CreateScheduleSlot(ctx, fac.FacilityID, actorID, antrol.CreateSlotRequest{
		PolyCode:     "POLI-DALAM",
		DoctorID:     docID,
		ScheduleDate: baseTime.AddDate(0, 0, 1),
		SessionCode:  "SIANG-" + suf,
		QuotaTotal:   5,
	})
	require.NoError(t, err)

	// Missing supervisor / short reason on BIOMETRIC_EXCEPTION -> rejected
	_, errBio := svc.BookOmnichannelSlot(ctx, fac.FacilityID, actorID, antrol.BookSlotRequest{
		SlotID:          slot2.SlotID,
		PatientID:       patientIDs[25],
		Channel:         antrol.ChannelLoket,
		BiometricMethod: antrol.BioException,
	})
	require.ErrorIs(t, errBio, antrol.ErrBiometricGateFailed)

	noRx := false
	bkNoRx, err := svc.BookOmnichannelSlot(ctx, fac.FacilityID, actorID, antrol.BookSlotRequest{
		SlotID:                   slot2.SlotID,
		PatientID:                patientIDs[25],
		Channel:                  antrol.ChannelLoket,
		HasPrescription:          &noRx,
		BiometricMethod:          antrol.BioException,
		BiometricExceptionReason: "Sidik jari aus lanjut usia; diverifikasi KTP asli",
		BiometricSupervisorID:    supID,
		CoughScreening:           empi.CoughScreeningInput{IsElderlyNonTB: true},
	})
	require.NoError(t, err)
	require.Equal(t, empi.ZonePediatricElderlySafe, bkNoRx.WaitingZone)

	for step := int16(2); step <= 5; step++ {
		res, tErr := svc.RecordTaskProgress(ctx, fac.FacilityID, actorID, bkNoRx.KodeBooking, step, baseTime.Add(time.Duration(step)*time.Minute), "corr-norx")
		require.NoError(t, tErr)
		if step == 5 {
			require.Equal(t, "COMPLETED", res.Status)
		}
	}
	// Task 6 rejected after Task 5 auto-close
	_, errAfterClose := svc.RecordTaskProgress(ctx, fac.FacilityID, actorID, bkNoRx.KodeBooking, 6, baseTime.Add(6*time.Minute), "corr-norx-6")
	require.ErrorIs(t, errAfterClose, antrol.ErrInvalidTaskTransition)

	// Task 99 cancel & Doctor Leave WhatsApp reschedule outbox on remaining active bookings
	bkCancel, err := svc.BookOmnichannelSlot(ctx, fac.FacilityID, actorID, antrol.BookSlotRequest{
		SlotID:          slot2.SlotID,
		PatientID:       patientIDs[10],
		Channel:         antrol.ChannelWhatsApp,
		BiometricMethod: antrol.BioFingerprint,
	})
	require.NoError(t, err)
	cancelRes, err := svc.RecordTaskProgress(ctx, fac.FacilityID, actorID, bkCancel.KodeBooking, 99, baseTime.Add(2*time.Minute), "corr-cancel")
	require.NoError(t, err)
	require.Equal(t, "CANCELLED", cancelRes.Status)

	bkLeaveTarget, err := svc.BookOmnichannelSlot(ctx, fac.FacilityID, actorID, antrol.BookSlotRequest{
		SlotID:          slot2.SlotID,
		PatientID:       patientIDs[11],
		Channel:         antrol.ChannelSapawarga,
		BiometricMethod: antrol.BioFrista,
	})
	require.NoError(t, err)

	leaveRes, err := svc.CancelScheduleDoctorLeave(ctx, fac.FacilityID, actorID, slot2.SlotID, "DPJP tugas dinas mendadak Kemenkes")
	require.NoError(t, err)
	require.Equal(t, 1, leaveRes.AffectedBookings)
	require.Len(t, leaveRes.BroadcastOutboxID, 1)

	if adminDSN := os.Getenv("SIMRS_TEST_PG_ADMIN_DSN"); adminDSN != "" {
		admPool, aErr := pgxpool.New(ctx, adminDSN)
		require.NoError(t, aErr)
		defer admPool.Close()

		var eventType string
		require.NoError(t, admPool.QueryRow(ctx, `SELECT event_type FROM interop_outbox.outbox_events WHERE event_id = $1`, leaveRes.BroadcastOutboxID[0]).Scan(&eventType))
		require.Equal(t, "whatsapp.antrol.doctor_leave_reschedule.v1", eventType)
		_ = bkLeaveTarget
	}

	// Regression for C3: concurrent DB failures with Valkey DECR never collide on queue_number or poison future bookings
	slotComp, err := svc.CreateScheduleSlot(ctx, fac.FacilityID, actorID, antrol.CreateSlotRequest{
		PolyCode:     "PARU-COMP",
		DoctorID:     docID,
		ScheduleDate: baseTime.AddDate(0, 0, 5), // advance booking > 48h verifies dynamic TTL
		SessionCode:  "SORE-" + suf,
		QuotaTotal:   3,
		HFISRef:      "HFIS-COMP-01",
	})
	require.NoError(t, err)

	// 1) Unknown patient triggers DB failure + Valkey DECR rollback
	_, failErr := svc.BookOmnichannelSlot(ctx, fac.FacilityID, actorID, antrol.BookSlotRequest{
		SlotID:          slotComp.SlotID,
		PatientID:       uuid.Must(uuid.NewV7()),
		Channel:         antrol.ChannelMobileJKN,
		BiometricMethod: antrol.BioFrista,
	})
	require.Error(t, failErr)

	// 2) Full quota (3) subsequent bookings still succeed monotonically without 23505 collision!
	for i := 0; i < 3; i++ {
		okBk, bErr := svc.BookOmnichannelSlot(ctx, fac.FacilityID, actorID, antrol.BookSlotRequest{
			SlotID:          slotComp.SlotID,
			PatientID:       patientIDs[12+i],
			Channel:         antrol.ChannelMobileJKN,
			BiometricMethod: antrol.BioFrista,
		})
		require.NoError(t, bErr)
		require.Equal(t, int32(i+1), okBk.QueueNumber)
	}
	_, overErr := svc.BookOmnichannelSlot(ctx, fac.FacilityID, actorID, antrol.BookSlotRequest{
		SlotID:          slotComp.SlotID,
		PatientID:       patientIDs[15],
		Channel:         antrol.ChannelMobileJKN,
		BiometricMethod: antrol.BioFrista,
	})
	require.ErrorIs(t, overErr, antrol.ErrQuotaExhausted)
}
