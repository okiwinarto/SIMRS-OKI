// Package config validates runtime environment isolation between development, staging, and production.
package config

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var protectedProdSuffixes = []string{
	".kemkes.go.id",
	".bpjs-kesehatan.go.id",
	".bssn.go.id",
	".bankbjb.co.id",
	".kemendagri.go.id",
}

// Match sandbox markers only on bounded host tokens (not inside Indonesian/English words like "penguatan" or "attest").
var nonProdTokenPattern = regexp.MustCompile(`(?i)(?:^|[.-])(dev|stg|staging|sandbox|uat|mock|test)(?:[.-]|$)`)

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
		if trimmed == "" || strings.Contains(trimmed, "CHANGE_ME_") {
			continue
		}
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return fmt.Errorf("invalid external URL %q: %w", raw, err)
		}
		scheme := strings.ToLower(parsed.Scheme)
		host := strings.ToLower(parsed.Hostname())
		if (scheme != "http" && scheme != "https") || host == "" {
			return fmt.Errorf("external URL %q must include valid http/https scheme and host", raw)
		}
		if isProtectedProdHost(host) {
			return fmt.Errorf("safety interlock: SIMRS_ENV=%s cannot target production endpoint host %q", env, host)
		}
	}
	return nil
}

func isProtectedProdHost(host string) bool {
	matchedSuffix := ""
	for _, suffix := range protectedProdSuffixes {
		root := strings.TrimPrefix(suffix, ".")
		if host == root || strings.HasSuffix(host, suffix) {
			matchedSuffix = root
			break
		}
	}
	if matchedSuffix == "" {
		return false
	}

	subdomainPrefix := strings.TrimSuffix(host, "."+matchedSuffix)
	if subdomainPrefix == matchedSuffix || subdomainPrefix == "" {
		return true
	}
	return !nonProdTokenPattern.MatchString(subdomainPrefix)
}
