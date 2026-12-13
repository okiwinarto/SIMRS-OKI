package iam

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

const maxCerbosRespBytes = 512 << 10

// CerbosHTTPClient evaluates policies against a live Cerbos PDP sidecar and fails closed on errors.
type CerbosHTTPClient struct {
	checkURL string
	client   *http.Client
}

func NewCerbosHTTPClient(baseURL string) (*CerbosHTTPClient, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return nil, fmt.Errorf("invalid Cerbos base URL: %w", err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if parsed.Host == "" || (scheme != "http" && scheme != "https") {
		return nil, errors.New("cerbos base URL requires http/https scheme and host")
	}
	cleanBase := strings.TrimRight(parsed.String(), "/")
	return &CerbosHTTPClient{
		checkURL: cleanBase + "/api/check/resources",
		client: &http.Client{
			Timeout: 3 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

type cerbosCheckRequest struct {
	RequestID string                `json:"requestId"`
	Principal cerbosPrincipalSpec   `json:"principal"`
	Resources []cerbosResourceCheck `json:"resources"`
}

type cerbosPrincipalSpec struct {
	ID    string         `json:"id"`
	Roles []string       `json:"roles"`
	Attr  map[string]any `json:"attr"`
}

type cerbosResourceCheck struct {
	Resource cerbosResourceSpec `json:"resource"`
	Actions  []string           `json:"actions"`
}

type cerbosResourceSpec struct {
	Kind string         `json:"kind"`
	ID   string         `json:"id"`
	Attr map[string]any `json:"attr"`
}

type cerbosCheckResponse struct {
	Results []struct {
		Actions map[string]string `json:"actions"`
	} `json:"results"`
}

// Evaluate calls Cerbos /api/check/resources and always returns DENY on network/5xx/invalid responses.
func (c *CerbosHTTPClient) Evaluate(ctx context.Context, req AccessRequest) (PolicyDecision, error) {
	if c == nil || req.Principal == nil {
		return deny("PDP_UNAVAILABLE_FAIL_CLOSED", "Cerbos client atau principal belum siap", false), errors.New("cerbos client or principal nil")
	}
	if req.FacilityID == uuid.Nil || !req.Principal.HasFacility(req.FacilityID) ||
		(req.Principal.ActiveFacilityID != uuid.Nil && req.Principal.ActiveFacilityID != req.FacilityID) {
		return deny("CROSS_FACILITY_BOLA", "Akses lintas fasilitas ditolak", true), nil
	}

	activeFac := req.Principal.ActiveFacilityID
	if activeFac == uuid.Nil && len(req.Principal.FacilityIDs) > 0 {
		activeFac = req.Principal.FacilityIDs[0]
	}

	action := nonEmptyAction(req.Action)
	resourceID := req.PatientID.String()
	if req.PatientID == uuid.Nil {
		resourceID = req.FacilityID.String()
	}

	payload := cerbosCheckRequest{
		RequestID: uuid.Must(uuid.NewV7()).String(),
		Principal: cerbosPrincipalSpec{
			ID:    req.Principal.ActorID.String(),
			Roles: slicesCloneOrEmpty(req.Principal.Roles),
			Attr: map[string]any{
				"active_facility_id": activeFac.String(),
				"unit_ids":           stringsFromUUIDs(req.Principal.UnitIDs),
				"ds4p_clearances":    slicesCloneOrEmpty(req.Principal.DS4PClearances),
				"credential_valid":   req.CredentialValid,
				"acr":                req.Principal.ACR,
			},
		},
		Resources: []cerbosResourceCheck{
			{
				Resource: cerbosResourceSpec{
					Kind: req.ResourceKind,
					ID:   resourceID,
					Attr: map[string]any{
						"facility_id":        req.FacilityID.String(),
						"unit_id":            req.UnitID.String(),
						"care_team_unit_ids": stringsFromUUIDs(req.CareTeamUnitIDs),
						"ds4p_sensitivity":   req.Sensitivity,
						"has_active_btg":     req.HasActiveBTG,
						"has_dpjp_cosign":    req.HasDPJPCoSign,
					},
				},
				Actions: []string{action},
			},
		},
	}

	rawBody, err := json.Marshal(payload)
	if err != nil {
		return deny("PDP_UNAVAILABLE_FAIL_CLOSED", "Gagal menyusun payload Cerbos", false), err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.checkURL, bytes.NewReader(rawBody)) // #nosec G704 -- checkURL validated in NewCerbosHTTPClient
	if err != nil {
		return deny("PDP_UNAVAILABLE_FAIL_CLOSED", "Gagal membuat request Cerbos", false), err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(httpReq) // #nosec G107,G704 -- checkURL is administrator-configured and scheme/host validated in NewCerbosHTTPClient
	if err != nil {
		return deny("PDP_UNAVAILABLE_FAIL_CLOSED", "Cerbos PDP tidak dapat dijangkau (fail-closed)", false), err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return deny("PDP_UNAVAILABLE_FAIL_CLOSED", fmt.Sprintf("Cerbos PDP mengembalikan status %d (fail-closed)", resp.StatusCode), false), fmt.Errorf("cerbos HTTP %d", resp.StatusCode)
	}

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxCerbosRespBytes))
	if err != nil {
		return deny("PDP_UNAVAILABLE_FAIL_CLOSED", "Gagal membaca respons Cerbos", false), err
	}

	var parsed cerbosCheckResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return deny("PDP_UNAVAILABLE_FAIL_CLOSED", "Respons JSON Cerbos tidak valid (fail-closed)", false), err
	}
	if len(parsed.Results) == 0 {
		return deny("PDP_UNAVAILABLE_FAIL_CLOSED", "Cerbos mengembalikan hasil kosong (fail-closed)", false), errors.New("empty cerbos results")
	}

	if parsed.Results[0].Actions[action] == "EFFECT_ALLOW" {
		return allow("CERBOS_ALLOW", "Diizinkan oleh Cerbos PDP"), nil
	}
	return deny("CERBOS_DENY", "Ditolak oleh kebijakan Cerbos PDP", true), nil
}
