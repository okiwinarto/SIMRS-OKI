package antrol_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/modules/core/antrol"
)

func TestInMemorySlotLockerConcurrentAtomicQuota(t *testing.T) {
	t.Parallel()

	locker := antrol.NewInMemorySlotLocker()
	facID := uuid.Must(uuid.NewV7())
	slotID := uuid.Must(uuid.NewV7())
	const quota = int32(4)

	var wg sync.WaitGroup
	var successCount atomic.Int32
	seen := make(map[int32]bool)
	var mu sync.Mutex

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			num, err := locker.AcquireSlot(context.Background(), facID, slotID, quota, 0, 172800)
			if err == nil {
				successCount.Add(1)
				mu.Lock()
				require.False(t, seen[num], "duplicate queue number %d", num)
				seen[num] = true
				mu.Unlock()
			} else {
				require.ErrorIs(t, err, antrol.ErrQuotaExhausted)
			}
		}()
	}
	wg.Wait()
	require.Equal(t, quota, successCount.Load())
	require.Len(t, seen, int(quota))

	// Release 1 slot allows exactly 1 more acquisition
	require.NoError(t, locker.ReleaseSlot(context.Background(), facID, slotID))
	next, err := locker.AcquireSlot(context.Background(), facID, slotID, quota, 0, 172800)
	require.NoError(t, err)
	require.Equal(t, int32(4), next)
}
