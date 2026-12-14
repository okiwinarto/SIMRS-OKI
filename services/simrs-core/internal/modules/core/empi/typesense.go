package empi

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

const typesensePatientsCollection = "simrs_empi_patients"

// TypesensePatientDoc stores strictly non-NIK EMPI search attributes (Red Line #5: zero plaintext NIK in search index).
type TypesensePatientDoc struct {
	ID                 string `json:"id"`
	FacilityID         string `json:"facility_id"`
	NoRM               string `json:"no_rm"`
	FullName           string `json:"full_name"`
	BirthDate          string `json:"birth_date"`
	Sex                string `json:"sex"`
	MotherName         string `json:"mother_name"`
	PhoneLast4         string `json:"phone_last4"`
	AirbornePrecaution bool   `json:"airborne_precaution"`
	TBROActive         bool   `json:"tb_ro_active"`
	IsMrX              bool   `json:"is_mr_x"`
	IsMerged           bool   `json:"is_merged"`
	MergedIntoID       string `json:"merged_into_id"`
	CreatedAt          int64  `json:"created_at"`
}

// PatientSearchIndex abstracts Typesense 30.2 indexing and tenant-isolated search.
type PatientSearchIndex interface {
	EnsureCollection(ctx context.Context) error
	UpsertPatient(ctx context.Context, doc TypesensePatientDoc) error
	SearchPatients(ctx context.Context, facilityID uuid.UUID, query string) ([]TypesensePatientDoc, error)
}

// TypesenseClient queries Typesense 30.2 over stdlib net/http without external SDK bloat.
type TypesenseClient struct {
	baseURL string
	apiKey  string
	httpCli *http.Client
}

// NewTypesenseClient creates a redirect-blocked, timeout-bounded Typesense client.
func NewTypesenseClient(baseURL, apiKey string) (*TypesenseClient, error) {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("URL Typesense tidak valid")
	}
	cleanKey := strings.TrimSpace(apiKey)
	if cleanKey == "" {
		return nil, errors.New("API key Typesense wajib diisi")
	}
	return &TypesenseClient{
		baseURL: strings.TrimRight(u.String(), "/"),
		apiKey:  cleanKey,
		httpCli: &http.Client{
			Timeout: 2 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

// EnsureCollection creates the Typesense EMPI patient schema if missing (idempotent).
func (c *TypesenseClient) EnsureCollection(ctx context.Context) error {
	if c == nil {
		return errors.New("typesense client nil")
	}
	target := c.baseURL + "/collections/" + typesensePatientsCollection
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-TYPESENSE-API-KEY", c.apiKey)
	// #nosec G107,G704 -- baseURL is validated on construction in NewTypesenseClient.
	resp, err := c.httpCli.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		// Ensure is_merged field exists on pre-existing collections (idempotent schema upgrade).
		patchBody, pErr := json.Marshal(map[string]any{
			"fields": []map[string]any{
				{"name": "is_merged", "type": "bool", "facet": true, "optional": true},
			},
		})
		if pErr == nil {
			pReq, prErr := http.NewRequestWithContext(ctx, http.MethodPatch, target, bytes.NewReader(patchBody))
			if prErr == nil {
				pReq.Header.Set("Content-Type", "application/json")
				pReq.Header.Set("X-TYPESENSE-API-KEY", c.apiKey)
				// #nosec G107,G704 -- baseURL is validated on construction in NewTypesenseClient.
				if pResp, pe := c.httpCli.Do(pReq); pe == nil {
					_ = pResp.Body.Close()
				}
			}
		}
		return nil
	}
	if resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("typesense collection check HTTP %d", resp.StatusCode)
	}

	schema := map[string]any{
		"name": typesensePatientsCollection,
		"fields": []map[string]any{
			{"name": "facility_id", "type": "string", "facet": true},
			{"name": "no_rm", "type": "string"},
			{"name": "full_name", "type": "string"},
			{"name": "birth_date", "type": "string"},
			{"name": "sex", "type": "string", "facet": true},
			{"name": "mother_name", "type": "string", "optional": true},
			{"name": "phone_last4", "type": "string", "optional": true},
			{"name": "airborne_precaution", "type": "bool", "facet": true},
			{"name": "tb_ro_active", "type": "bool", "facet": true},
			{"name": "is_mr_x", "type": "bool"},
			{"name": "is_merged", "type": "bool", "facet": true},
			{"name": "merged_into_id", "type": "string", "facet": true},
			{"name": "created_at", "type": "int64"},
		},
		"default_sorting_field": "created_at",
	}
	raw, err := json.Marshal(schema)
	if err != nil {
		return err
	}
	cReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/collections", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	cReq.Header.Set("Content-Type", "application/json")
	cReq.Header.Set("X-TYPESENSE-API-KEY", c.apiKey)
	// #nosec G107,G704 -- baseURL is validated on construction in NewTypesenseClient.
	cResp, err := c.httpCli.Do(cReq)
	if err != nil {
		return err
	}
	defer func() { _ = cResp.Body.Close() }()
	if cResp.StatusCode != http.StatusOK && cResp.StatusCode != http.StatusCreated && cResp.StatusCode != http.StatusConflict {
		body, _ := io.ReadAll(io.LimitReader(cResp.Body, 512))
		return fmt.Errorf("create typesense collection HTTP %d: %s", cResp.StatusCode, string(body))
	}
	return nil
}

// UpsertPatient indexes sanitized non-NIK EMPI attributes into Typesense.
func (c *TypesenseClient) UpsertPatient(ctx context.Context, doc TypesensePatientDoc) error {
	if c == nil {
		return errors.New("typesense client nil")
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	target := c.baseURL + "/collections/" + typesensePatientsCollection + "/documents?action=upsert"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-TYPESENSE-API-KEY", c.apiKey)
	// #nosec G107,G704 -- baseURL is validated on construction in NewTypesenseClient.
	resp, err := c.httpCli.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("typesense upsert HTTP %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

// SearchPatients searches active unmerged patients strictly constrained to facility_id (BOLA-safe).
func (c *TypesenseClient) SearchPatients(ctx context.Context, facilityID uuid.UUID, query string) ([]TypesensePatientDoc, error) {
	if c == nil || facilityID == uuid.Nil {
		return nil, errors.New("invalid typesense search parameters")
	}
	cleanQuery := strings.TrimSpace(query)
	if cleanQuery == "" {
		cleanQuery = "*"
	}

	params := url.Values{}
	params.Set("q", cleanQuery)
	params.Set("query_by", "full_name,no_rm,mother_name,phone_last4")
	// Allow fuzzy spelling on names while preventing 2-digit NoRM/phone hallucinations.
	params.Set("num_typos", "2,0,2,0")
	// Always isolate strictly by facility_id and exclude already merged source records.
	params.Set("filter_by", fmt.Sprintf("facility_id:=%s && is_merged:=false", facilityID.String()))
	params.Set("per_page", "20")

	target := c.baseURL + "/collections/" + typesensePatientsCollection + "/documents/search?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-TYPESENSE-API-KEY", c.apiKey)
	// #nosec G107,G704 -- baseURL is validated on construction in NewTypesenseClient.
	resp, err := c.httpCli.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("typesense search HTTP %d", resp.StatusCode)
	}

	var decoded struct {
		Hits []struct {
			Document TypesensePatientDoc `json:"document"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&decoded); err != nil {
		return nil, err
	}
	out := make([]TypesensePatientDoc, 0, len(decoded.Hits))
	for _, h := range decoded.Hits {
		// Defense-in-depth BOLA filter on decoded result.
		if h.Document.FacilityID == facilityID.String() && !h.Document.IsMerged && h.Document.MergedIntoID == "" {
			out = append(out, h.Document)
		}
	}
	return out, nil
}
