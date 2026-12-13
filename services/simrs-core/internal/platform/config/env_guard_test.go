package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/config"
)

func TestEnvGuardBlocksProdURLInNonProd(t *testing.T) {
	t.Parallel()

	prodURLs := []string{
		"https://api-satusehat.kemkes.go.id/fhir-r4/v1",
		"https://apijkn.bpjs-kesehatan.go.id/vclaim-rest",
		"https://esign.bsre.bssn.go.id/api/v2/sign/pdf",
		"https://openapi.bankbjb.co.id/snap/v1.0",
		"https://penguatan.kemkes.go.id/api",
		"https://attest.bssn.go.id/api",
	}

	for _, env := range []string{"development", "staging"} {
		for _, prodURL := range prodURLs {
			err := config.ValidateEnvironmentSafety(env, []string{prodURL})
			require.Error(t, err, "env=%s must reject production url=%s", env, prodURL)
		}
		// Reject scheme-less bypasses
		require.Error(t, config.ValidateEnvironmentSafety(env, []string{"api-satusehat.kemkes.go.id/fhir-r4/v1"}))
	}

	sandboxURLs := []string{
		"https://api-satusehat-stg.dto.kemkes.go.id/fhir-r4/v1",
		"https://apijkn-dev.bpjs-kesehatan.go.id/vclaim-rest-dev",
		"https://sandbox-snap.bankbjb.co.id/v1.0",
		"http://127.0.0.1:9001/mock-bsre",
		"https://CHANGE_ME_SITB_ENDPOINT",
	}

	require.NoError(t, config.ValidateEnvironmentSafety("development", sandboxURLs))
	require.NoError(t, config.ValidateEnvironmentSafety("staging", sandboxURLs))
	require.NoError(t, config.ValidateEnvironmentSafety("production", prodURLs))
	require.Error(t, config.ValidateEnvironmentSafety("invalid_env", sandboxURLs))
}
