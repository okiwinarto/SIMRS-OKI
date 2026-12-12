// Package config validates runtime environment isolation between development, staging, and production.
package config

import (
	"fmt"
	"net/url"
	"strings"
)

var protectedProdSuffixes = []string{
	".kemkes.go.id",
	".bpjs-kesehatan.go.id",
	".bssn.go.id",
	".bankbjb.co.id",
	".kemendagri.go.id",
}

var nonProdHostMarkers = []string{
	"dev",
	"stg",
	"staging",
	"sandbox",
	"uat",
	"mock",
	"test",
}

// ValidateEnvironmentSafety blocks startup if a non-production runtime targets a production national/bank host.
func ValidateEnvironmentSafety(simrsEnv string, externalURLs []string) error {
	env := strings.ToLower(strings.TrimSpace(simrsEnv))
	switch env {
	case "production":
		return nil
	case "development", "staging":
	default:
		return fmt.Errorf("invalid SIMRS_ENV %q: must be development, staging, or production", simrsEnv)
	}

	for _, raw := range externalURLs {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return fmt.Errorf("invalid external URL %q: %w", raw, err)
		}
		host := strings.ToLower(parsed.Hostname())
		if isProtectedProdHost(host) {
			return fmt.Errorf("safety interlock: SIMRS_ENV=%s cannot target production endpoint host %q", env, host)
		}
	}
	return nil
}

func isProtectedProdHost(host string) bool {
	matchedDomain := false
	for _, suffix := range protectedProdSuffixes {
		if strings.HasSuffix(host, suffix) || host == strings.TrimPrefix(suffix, ".") {
			matchedDomain = true
			break
		}
	}
	if !matchedDomain {
		return false
	}
	for _, marker := range nonProdHostMarkers {
		if strings.Contains(host, marker) {
			return false
		}
	}
	return true
}
