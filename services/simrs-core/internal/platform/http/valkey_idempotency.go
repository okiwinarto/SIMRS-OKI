package httpplatform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/valkey-io/valkey-go"
)

const inFlightIdempotencyTTL = 2 * time.Minute

type valkeyIdempotencyRecord struct {
	InFlight    bool   `json:"in_flight"`
	PayloadHash string `json:"payload_hash"`
	StatusCode  int    `json:"status_code,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Body        []byte `json:"body,omitempty"`
}

// ValkeyIdempotencyStore coordinates distributed idempotency locks and cached HTTP responses via Valkey 9.
type ValkeyIdempotencyStore struct {
	client valkey.Client
}

// NewValkeyIdempotencyStore connects to Valkey without client-side stale caching.
func NewValkeyIdempotencyStore(addr, password string) (*ValkeyIdempotencyStore, error) {
	cleanAddr := strings.TrimSpace(addr)
	if cleanAddr == "" {
		return nil, errors.New("alamat Valkey untuk IdempotencyStore wajib diisi")
	}
	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress:       []string{cleanAddr},
		Password:          password,
		DisableCache:      true,
		ForceSingleClient: true,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal menghubungkan Valkey IdempotencyStore: %w", err)
	}
	return &ValkeyIdempotencyStore{client: client}, nil
}

// Close closes the underlying Valkey connection cleanly.
func (s *ValkeyIdempotencyStore) Close() {
	if s != nil && s.client != nil {
		s.client.Close()
	}
}

func valkeyIdempotencyKey(rawScopedKey string) string {
	sum := sha256.Sum256([]byte(rawScopedKey))
	return "simrs:idemp:" + hex.EncodeToString(sum[:])
}

func (s *ValkeyIdempotencyStore) AcquireOrLookup(ctx context.Context, key, payloadHash string) (*StoredResponse, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("idempotency store Valkey belum diinisialisasi")
	}
	vkKey := valkeyIdempotencyKey(key)
	pendingRaw, err := json.Marshal(valkeyIdempotencyRecord{
		InFlight:    true,
		PayloadHash: payloadHash,
	})
	if err != nil {
		return nil, err
	}

	ok, err := s.client.Do(ctx, s.client.B().Set().Key(vkKey).Value(string(pendingRaw)).Nx().Ex(inFlightIdempotencyTTL).Build()).AsBool()
	if err == nil && ok {
		return nil, nil
	}
	if err != nil && !valkey.IsValkeyNil(err) {
		return nil, err
	}

	raw, getErr := s.client.Do(ctx, s.client.B().Get().Key(vkKey).Build()).AsBytes()
	if getErr != nil {
		if valkey.IsValkeyNil(getErr) {
			return nil, ErrIdempotencyInFlight
		}
		return nil, getErr
	}

	var rec valkeyIdempotencyRecord
	if uErr := json.Unmarshal(raw, &rec); uErr != nil {
		return nil, uErr
	}
	if rec.InFlight {
		return nil, ErrIdempotencyInFlight
	}
	if rec.PayloadHash != payloadHash {
		return nil, ErrIdempotencyHashMismatch
	}
	return &StoredResponse{
		PayloadHash: rec.PayloadHash,
		StatusCode:  rec.StatusCode,
		ContentType: rec.ContentType,
		Body:        rec.Body,
	}, nil
}

func (s *ValkeyIdempotencyStore) Complete(ctx context.Context, key, payloadHash string, statusCode int, contentType string, body []byte) error {
	if s == nil || s.client == nil {
		return errors.New("idempotency store Valkey belum diinisialisasi")
	}
	vkKey := valkeyIdempotencyKey(key)
	copied := make([]byte, len(body))
	copy(copied, body)

	raw, err := json.Marshal(valkeyIdempotencyRecord{
		InFlight:    false,
		PayloadHash: payloadHash,
		StatusCode:  statusCode,
		ContentType: contentType,
		Body:        copied,
	})
	if err != nil {
		return err
	}
	return s.client.Do(ctx, s.client.B().Set().Key(vkKey).Value(string(raw)).Ex(defaultIdempotencyTTL).Build()).Error()
}

func (s *ValkeyIdempotencyStore) Release(ctx context.Context, key string) error {
	if s == nil || s.client == nil {
		return nil
	}
	return s.client.Do(ctx, s.client.B().Del().Key(valkeyIdempotencyKey(key)).Build()).Error()
}
