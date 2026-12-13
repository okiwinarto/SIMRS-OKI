package antrol

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"
)

const slotTTLSeconds = "172800" // 48 hours

var ErrQuotaExhausted = errors.New("kuota antrean sesi dokter telah penuh")

// SlotQuotaLocker provides atomic queue number allocation across all omnichannel booking sources.
type SlotQuotaLocker interface {
	AcquireSlot(ctx context.Context, facilityID, slotID uuid.UUID, quotaTotal int32) (int32, error)
	ReleaseSlot(ctx context.Context, facilityID, slotID uuid.UUID) error
}

var (
	acquireSlotLua = valkey.NewLuaScript(`
local cur = tonumber(redis.call('GET', KEYS[1]) or '0')
local limit = tonumber(ARGV[1])
if cur >= limit then
  return 0
end
local nxt = redis.call('INCR', KEYS[1])
if nxt == 1 then
  redis.call('EXPIRE', KEYS[1], tonumber(ARGV[2]))
end
if nxt > limit then
  redis.call('DECR', KEYS[1])
  return 0
end
return nxt
`)

	releaseSlotLua = valkey.NewLuaScript(`
local cur = tonumber(redis.call('GET', KEYS[1]) or '0')
if cur > 0 then
  return redis.call('DECR', KEYS[1])
end
return 0
`)
)

// ValkeySlotLocker enforces atomic distributed quota limits on Valkey 9.x via Lua EVALSHA/EVAL.
type ValkeySlotLocker struct {
	client valkey.Client
}

// NewValkeySlotLocker connects to Valkey using valkey-go without client-side stale caching.
func NewValkeySlotLocker(addr, password string) (*ValkeySlotLocker, error) {
	cleanAddr := strings.TrimSpace(addr)
	if cleanAddr == "" {
		return nil, errors.New("alamat Valkey wajib diisi")
	}
	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress:       []string{cleanAddr},
		Password:          password,
		DisableCache:      true,
		ForceSingleClient: true,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal menghubungkan Valkey slot locker: %w", err)
	}
	return &ValkeySlotLocker{client: client}, nil
}

// Close closes the underlying Valkey connection pool cleanly.
func (v *ValkeySlotLocker) Close() {
	if v != nil && v.client != nil {
		v.client.Close()
	}
}

func slotKey(facilityID, slotID uuid.UUID) string {
	return "simrs:slot:" + facilityID.String() + ":" + slotID.String()
}

// AcquireSlot atomically claims queue_number (1..quotaTotal) or returns ErrQuotaExhausted.
func (v *ValkeySlotLocker) AcquireSlot(ctx context.Context, facilityID, slotID uuid.UUID, quotaTotal int32) (int32, error) {
	if v == nil || v.client == nil || facilityID == uuid.Nil || slotID == uuid.Nil || quotaTotal <= 0 {
		return 0, ErrQuotaExhausted
	}
	res := acquireSlotLua.Exec(ctx, v.client, []string{slotKey(facilityID, slotID)}, []string{
		strconv.Itoa(int(quotaTotal)),
		slotTTLSeconds,
	})
	val, err := res.AsInt64()
	if err != nil {
		return 0, fmt.Errorf("gagal mengunci kuota antrean Valkey: %w", err)
	}
	if val <= 0 || val > int64(quotaTotal) {
		return 0, ErrQuotaExhausted
	}
	return int32(val), nil // #nosec G115 -- val bounded to 1..quotaTotal (int32)
}

// ReleaseSlot compensates atomic quota usage when a database booking transaction fails to commit.
func (v *ValkeySlotLocker) ReleaseSlot(ctx context.Context, facilityID, slotID uuid.UUID) error {
	if v == nil || v.client == nil || facilityID == uuid.Nil || slotID == uuid.Nil {
		return nil
	}
	return releaseSlotLua.Exec(ctx, v.client, []string{slotKey(facilityID, slotID)}, nil).Error()
}

// InMemorySlotLocker provides an atomic mutex-backed locker for deterministic unit tests.
type InMemorySlotLocker struct {
	mu     sync.Mutex
	counts map[string]int32
}

func NewInMemorySlotLocker() *InMemorySlotLocker {
	return &InMemorySlotLocker{counts: make(map[string]int32)}
}

func (m *InMemorySlotLocker) AcquireSlot(_ context.Context, facilityID, slotID uuid.UUID, quotaTotal int32) (int32, error) {
	if facilityID == uuid.Nil || slotID == uuid.Nil || quotaTotal <= 0 {
		return 0, ErrQuotaExhausted
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	key := slotKey(facilityID, slotID)
	cur := m.counts[key]
	if cur >= quotaTotal {
		return 0, ErrQuotaExhausted
	}
	cur++
	m.counts[key] = cur
	return cur, nil
}

func (m *InMemorySlotLocker) ReleaseSlot(_ context.Context, facilityID, slotID uuid.UUID) error {
	if facilityID == uuid.Nil || slotID == uuid.Nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	key := slotKey(facilityID, slotID)
	if m.counts[key] > 0 {
		m.counts[key]--
	}
	return nil
}
