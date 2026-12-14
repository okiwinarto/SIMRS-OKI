package httpplatform

import "regexp"

var (
	nikDigitPattern     = regexp.MustCompile(`\b\d{16}\b`)
	nikFormattedPattern = regexp.MustCompile(`(^|[^0-9A-Za-z-])(\d{4}[-\s]\d{4}[-\s]\d{4}[-\s]\d{4})($|[^0-9A-Za-z-])`)
	dsnPasswordRegex    = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^:\s/@]+:)([^@\s/]+)(@)`)
	bearerPattern       = regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9\-._~+/]+=*`)
	kvSecretPattern     = regexp.MustCompile(`(?i)(?:^|[\s,{])([A-Za-z0-9_]*(?:passphrase|password|secret|token|api_key|nik|bpjs_card_no|no_kartu)\s*[:=]\s*)("[^"]*"|[^\s,}]+)`)
	jsonSecretPattern   = regexp.MustCompile(`(?i)("[A-Za-z0-9_]*(?:passphrase|password|secret|token|api_key|nik|bpjs_card_no|no_kartu)"\s*:\s*)"[^"]*"`)
)

// ScrubPII removes 16-digit Indonesian NIKs (contiguous or formatted), bearer tokens, DSN passwords, and secret fields from logs.
func ScrubPII(raw string) string {
	cleaned := dsnPasswordRegex.ReplaceAllString(raw, `${1}[REDACTED]${3}`)
	cleaned = jsonSecretPattern.ReplaceAllString(cleaned, `$1"[REDACTED]"`)
	cleaned = kvSecretPattern.ReplaceAllStringFunc(cleaned, func(match string) string {
		loc := kvSecretPattern.FindStringSubmatchIndex(match)
		if len(loc) < 6 {
			return match
		}
		prefix := match[:loc[3]]
		return prefix + "[REDACTED]"
	})
	cleaned = bearerPattern.ReplaceAllString(cleaned, `Bearer [REDACTED]`)
	cleaned = nikDigitPattern.ReplaceAllString(cleaned, `[REDACTED]`)
	cleaned = nikFormattedPattern.ReplaceAllString(cleaned, `${1}[REDACTED]${3}`)
	return cleaned
}
