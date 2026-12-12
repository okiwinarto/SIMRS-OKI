// Package flags evaluates OpenFeature/Flipt feature toggles fail-closed for SIMRS modules.
package flags

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// FlagEvaluator evaluates whether a feature flag is enabled for a given facility tenant.
type FlagEvaluator interface {
	IsEnabled(ctx context.Context, flagKey string, facilityID string) bool
}

// StaticEvaluator holds in-memory boolean flags for tests and fail-closed defaults.
type StaticEvaluator struct {
	mu    sync.RWMutex
	flags map[string]bool
}

// NewStaticEvaluator returns a thread-safe StaticEvaluator seeded with initial flag states.
func NewStaticEvaluator(initial map[string]bool) *StaticEvaluator {
	cp := make(map[string]bool, len(initial))
	for k, v := range initial {
		cp[k] = v
	}
	return &StaticEvaluator{flags: cp}
}

// SetForTest updates a flag state dynamically during tests.
func (s *StaticEvaluator) SetForTest(flagKey string, enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.flags[flagKey] = enabled
}

// IsEnabled returns true only if flagKey exists and is enabled; defaults fail-closed to false.
func (s *StaticEvaluator) IsEnabled(_ context.Context, flagKey string, _ string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.flags[flagKey]
}

// FliptHTTPEvaluator queries Flipt REST boolean evaluation API and fails closed on errors.
type FliptHTTPEvaluator struct {
	endpoint string
	client   *http.Client
}

// NewFliptHTTPEvaluator constructs a Flipt evaluator with validated base URL and bounded timeout.
func NewFliptHTTPEvaluator(baseURL string) (*FliptHTTPEvaluator, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return nil, err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("flipt URL must use http or https scheme")
	}
	if parsed.Host == "" {
		return nil, errors.New("flipt URL host cannot be empty")
	}
	endpoint := strings.TrimRight(parsed.String(), "/") + "/evaluate/v1/boolean"
	return &FliptHTTPEvaluator{
		endpoint: endpoint,
		client:   &http.Client{Timeout: 3 * time.Second},
	}, nil
}

type fliptBooleanRequest struct {
	NamespaceKey string            `json:"namespaceKey"`
	FlagKey      string            `json:"flagKey"`
	EntityID     string            `json:"entityId"`
	Context      map[string]string `json:"context,omitempty"`
}

type fliptBooleanResponse struct {
	Enabled bool `json:"enabled"`
}

// IsEnabled calls Flipt /evaluate/v1/boolean; any transport or parse error fails closed to false.
func (f *FliptHTTPEvaluator) IsEnabled(ctx context.Context, flagKey string, facilityID string) bool {
	if f == nil || f.endpoint == "" || strings.TrimSpace(flagKey) == "" || strings.TrimSpace(facilityID) == "" {
		return false
	}
	payload, err := json.Marshal(fliptBooleanRequest{
		NamespaceKey: "default",
		FlagKey:      flagKey,
		EntityID:     facilityID,
		Context: map[string]string{
			"facility_id": facilityID,
		},
	})
	if err != nil {
		return false
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.endpoint, bytes.NewReader(payload))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")

	//nolint:gosec // G704: endpoint is validated at startup against http/https scheme in NewFliptHTTPEvaluator.
	resp, err := f.client.Do(req)
	if err != nil {
		return false
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusOK {
		return false
	}

	var decoded fliptBooleanResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&decoded); err != nil {
		return false
	}
	return decoded.Enabled
}
