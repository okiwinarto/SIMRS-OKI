// Package httpplatform provides RFC 9457 error formatting, patient context guards, idempotency, and PII log scrubbing.
package httpplatform

import (
	"encoding/json"
	"net/http"
)

// Violation describes an individual field or clinical-rule failure in an RFC 9457 response.
type Violation struct {
	Field   string `json:"field,omitempty"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
}

// ProblemDetail represents an RFC 9457 application/problem+json payload without internal stack traces or PII.
type ProblemDetail struct {
	Type          string      `json:"type"`
	Title         string      `json:"title"`
	Status        int         `json:"status"`
	Detail        string      `json:"detail"`
	Instance      string      `json:"instance"`
	CorrelationID string      `json:"correlation_id,omitempty"`
	Violations    []Violation `json:"violations,omitempty"`
}

// WriteProblem writes a standardized RFC 9457 JSON error payload.
func WriteProblem(w http.ResponseWriter, r *http.Request, status int, title, detail, problemType string, violations ...Violation) {
	if problemType == "" {
		problemType = "about:blank"
	}
	corrID := ""
	instance := ""
	if r != nil {
		corrID = r.Header.Get("X-Correlation-Id")
		if r.URL != nil {
			instance = r.URL.Path
		}
	}

	payload := ProblemDetail{
		Type:          problemType,
		Title:         title,
		Status:        status,
		Detail:        detail,
		Instance:      instance,
		CorrelationID: corrID,
		Violations:    violations,
	}

	if corrID != "" {
		w.Header().Set("X-Correlation-Id", corrID)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
