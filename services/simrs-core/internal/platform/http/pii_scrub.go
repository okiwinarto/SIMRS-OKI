package httpplatform

import "regexp"

var (
	nikDigitPattern   = regexp.MustCompile(`\b\d{16}\b`)
	bearerPattern     = regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9\-._~+/]+=*`)
	kvSecretPattern   = regexp.MustCompile(`(?i)\b(passphrase|password|secret|token|api_key|nik)\s*[:=]\s*("[^"]*"|[^\s,}]+)`)
	jsonSecretPattern = regexp.MustCompile(`(?i)("(?:passphrase|password|secret|token|api_key|nik)"\s*:\s*)"[^"]*"`)
)

// ScrubPII removes 16-digit Indonesian NIKs, bearer tokens, and passphrases from logs and telemetry.
func ScrubPII(raw string) string {
	cleaned := jsonSecretPattern.ReplaceAllString(raw, `$1"[REDACTED]"`)
	cleaned = kvSecretPattern.ReplaceAllString(cleaned, `$1=[REDACTED]`)
	cleaned = bearerPattern.ReplaceAllString(cleaned, `Bearer [REDACTED]`)
	cleaned = nikDigitPattern.ReplaceAllString(cleaned, `[REDACTED]`)
	return cleaned
}
