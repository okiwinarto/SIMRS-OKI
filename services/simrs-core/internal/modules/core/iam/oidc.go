package iam

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	httpplatform "github.com/rsd-sidawangi/simrs-core/internal/platform/http"
)

const (
	maxJWKSBodyBytes   = 1 << 20
	jwksReloadCooldown = 30 * time.Second
)

type jwksDocument struct {
	Keys []jwkEntry `json:"keys"`
}

type jwkEntry struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

// JWKSKeyProvider fetches and caches Keycloak public verification keys keyed by kid.
type JWKSKeyProvider struct {
	jwksURL      string
	client       *http.Client
	mu           sync.RWMutex
	keys         map[string]any
	lastRefresh  time.Time
	reloadWindow time.Duration
}

// NewJWKSKeyProvider validates the JWKS endpoint and constructs a thread-safe key cache.
func NewJWKSKeyProvider(jwksURL string, requireHTTPS bool) (*JWKSKeyProvider, error) {
	parsed, err := url.Parse(strings.TrimSpace(jwksURL))
	if err != nil {
		return nil, fmt.Errorf("invalid JWKS URL: %w", err)
	}
	if parsed.Host == "" {
		return nil, errors.New("JWKS URL requires a host")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if requireHTTPS && scheme != "https" {
		return nil, errors.New("production JWKS URL must use https")
	}
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("unsupported JWKS URL scheme %q", parsed.Scheme)
	}

	return &JWKSKeyProvider{
		jwksURL:      parsed.String(),
		client:       &http.Client{Timeout: 5 * time.Second},
		keys:         make(map[string]any),
		reloadWindow: jwksReloadCooldown,
	}, nil
}

// KeyForToken returns the matching public key for token's kid, refreshing once on miss.
func (p *JWKSKeyProvider) KeyForToken(ctx context.Context, kid string) (any, error) {
	if strings.TrimSpace(kid) == "" {
		return nil, errors.New("token missing kid header")
	}

	p.mu.RLock()
	key, ok := p.keys[kid]
	last := p.lastRefresh
	p.mu.RUnlock()
	if ok {
		return key, nil
	}

	if !last.IsZero() && time.Since(last) < p.reloadWindow {
		return nil, fmt.Errorf("unknown JWKS kid %q", kid)
	}

	if err := p.Refresh(ctx); err != nil {
		return nil, err
	}

	p.mu.RLock()
	key, ok = p.keys[kid]
	p.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown JWKS kid %q after refresh", kid)
	}
	return key, nil
}

// Refresh retrieves the latest JWKS document from Keycloak.
func (p *JWKSKeyProvider) Refresh(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.jwksURL, nil)
	if err != nil {
		return fmt.Errorf("build JWKS request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req) // #nosec G107,G704 -- jwksURL is administrator-configured and scheme/host validated in NewJWKSKeyProvider
	if err != nil {
		return fmt.Errorf("fetch JWKS: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("JWKS endpoint returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxJWKSBodyBytes))
	if err != nil {
		return fmt.Errorf("read JWKS body: %w", err)
	}

	var doc jwksDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return fmt.Errorf("decode JWKS JSON: %w", err)
	}

	parsed := make(map[string]any, len(doc.Keys))
	for _, entry := range doc.Keys {
		if entry.Kid == "" || (entry.Use != "" && entry.Use != "sig") {
			continue
		}
		pub, kErr := parseJWKPublicKey(entry)
		if kErr != nil {
			continue
		}
		parsed[entry.Kid] = pub
	}
	if len(parsed) == 0 {
		return errors.New("JWKS response contained no valid signing keys")
	}

	p.mu.Lock()
	p.keys = parsed
	p.lastRefresh = time.Now().UTC()
	p.mu.Unlock()
	return nil
}

func parseJWKPublicKey(entry jwkEntry) (any, error) {
	switch entry.Kty {
	case "RSA":
		nBytes, err := base64.RawURLEncoding.DecodeString(entry.N)
		if err != nil || len(nBytes) < 128 {
			return nil, errors.New("invalid RSA modulus")
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(entry.E)
		if err != nil || len(eBytes) == 0 || len(eBytes) > 4 {
			return nil, errors.New("invalid RSA exponent")
		}
		var exp uint32
		for _, b := range eBytes {
			exp = (exp << 8) | uint32(b)
		}
		if exp < 3 || exp > 1<<30 {
			return nil, errors.New("RSA exponent out of bounds")
		}
		return &rsa.PublicKey{
			N: new(big.Int).SetBytes(nBytes),
			E: int(exp),
		}, nil

	case "EC":
		var curve elliptic.Curve
		switch entry.Crv {
		case "P-256":
			curve = elliptic.P256()
		case "P-384":
			curve = elliptic.P384()
		default:
			return nil, fmt.Errorf("unsupported EC curve %q", entry.Crv)
		}
		coordSize := (curve.Params().BitSize + 7) / 8
		xBytes, err := base64.RawURLEncoding.DecodeString(entry.X)
		if err != nil || len(xBytes) == 0 || len(xBytes) > coordSize {
			return nil, errors.New("invalid EC X coordinate")
		}
		yBytes, err := base64.RawURLEncoding.DecodeString(entry.Y)
		if err != nil || len(yBytes) == 0 || len(yBytes) > coordSize {
			return nil, errors.New("invalid EC Y coordinate")
		}
		uncompressed := make([]byte, 1+2*coordSize)
		uncompressed[0] = 0x04
		copy(uncompressed[1+coordSize-len(xBytes):1+coordSize], xBytes)
		copy(uncompressed[1+2*coordSize-len(yBytes):], yBytes)
		pub, err := ecdsa.ParseUncompressedPublicKey(curve, uncompressed)
		if err != nil {
			return nil, fmt.Errorf("invalid EC public key point: %w", err)
		}
		return pub, nil

	default:
		return nil, fmt.Errorf("unsupported JWK key type %q", entry.Kty)
	}
}

// OIDCVerifier strictly verifies RS256/ES256 access tokens from Keycloak.
type OIDCVerifier struct {
	issuer   string
	audience string
	keys     *JWKSKeyProvider
}

func NewOIDCVerifier(issuer, audience string, keys *JWKSKeyProvider) *OIDCVerifier {
	return &OIDCVerifier{
		issuer:   strings.TrimSpace(issuer),
		audience: strings.TrimSpace(audience),
		keys:     keys,
	}
}

// VerifyToken parses and validates JWT signature, issuer, audience, expiry, and SIMRS claims.
func (v *OIDCVerifier) VerifyToken(ctx context.Context, rawToken string) (*Principal, error) {
	if v == nil || v.keys == nil {
		return nil, errors.New("OIDC verifier not configured")
	}
	trimmed := strings.TrimSpace(rawToken)
	if trimmed == "" {
		return nil, errors.New("empty bearer token")
	}

	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(
		trimmed,
		claims,
		func(tok *jwt.Token) (any, error) {
			alg := tok.Method.Alg()
			if alg != "RS256" && alg != "ES256" {
				return nil, fmt.Errorf("disallowed JWT algorithm %q", alg)
			}
			kid, _ := tok.Header["kid"].(string)
			return v.keys.KeyForToken(ctx, kid)
		},
		jwt.WithValidMethods([]string{"RS256", "ES256"}),
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !parsed.Valid {
		return nil, fmt.Errorf("invalid access token: %w", err)
	}

	subStr, _ := claims["sub"].(string)
	actorID, err := uuid.Parse(strings.TrimSpace(subStr))
	if err != nil || actorID == uuid.Nil {
		return nil, errors.New("access token sub must be a valid non-nil UUID")
	}

	practitionerID := actorID
	if pracStr, ok := claims["practitioner_id"].(string); ok && strings.TrimSpace(pracStr) != "" {
		if parsedPrac, pErr := uuid.Parse(strings.TrimSpace(pracStr)); pErr == nil && parsedPrac != uuid.Nil {
			practitionerID = parsedPrac
		}
	}

	roles := extractStringSlice(claims["roles"])
	if realmAccess, ok := claims["realm_access"].(map[string]any); ok {
		roles = append(roles, extractStringSlice(realmAccess["roles"])...)
	}

	authTime := extractUnixTime(claims["auth_time"])
	if authTime.IsZero() {
		authTime = extractUnixTime(claims["iat"])
	}

	jti, _ := claims["jti"].(string)
	acr, _ := claims["acr"].(string)

	return &Principal{
		Subject:        subStr,
		ActorID:        actorID,
		PractitionerID: practitionerID,
		FacilityIDs:    extractUUIDSlice(claims["facility_ids"]),
		UnitIDs:        extractUUIDSlice(claims["unit_ids"]),
		Roles:          dedupeStrings(roles),
		DS4PClearances: dedupeStrings(extractStringSlice(claims["ds4p_clearances"])),
		AMR:            dedupeStrings(extractStringSlice(claims["amr"])),
		ACR:            strings.TrimSpace(acr),
		AuthTime:       authTime,
		TokenID:        strings.TrimSpace(jti),
	}, nil
}

// ValidateStepUp requires recent FIDO2/NFC/TOTP step-up authentication per SECURITY-COMPLIANCE §6.4.
func ValidateStepUp(p *Principal, now time.Time, maxAge time.Duration) error {
	if p == nil {
		return errors.New("unauthenticated principal")
	}
	if maxAge <= 0 {
		maxAge = 5 * time.Minute
	}
	if p.ACR != StepUpACR {
		return errors.New("step-up authentication (acr urn:simrs:acr:fido2-stepup) required")
	}
	hasHardwareOrMFA := slices.ContainsFunc(p.AMR, func(m string) bool {
		switch strings.ToLower(strings.TrimSpace(m)) {
		case "hwk", "fido2", "nfc", "otp":
			return true
		default:
			return false
		}
	})
	if !hasHardwareOrMFA {
		return errors.New("step-up authentication requires FIDO2/NFC/OTP amr claim")
	}
	if p.AuthTime.IsZero() {
		return errors.New("step-up auth_time claim missing")
	}
	age := now.Sub(p.AuthTime)
	if age < -30*time.Second || age > maxAge {
		return errors.New("step-up authentication expired; please tap NFC/FIDO2 again")
	}
	return nil
}

// OIDCAuthMiddleware authenticates bearer JWTs and enforces X-Facility-Id tenant membership.
func OIDCAuthMiddleware(verifier *OIDCVerifier, violationLogger SecurityViolationLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			const prefix = "Bearer "
			if !strings.HasPrefix(authHeader, prefix) {
				httpplatform.WriteProblem(w, r, http.StatusUnauthorized, "urn:simrs:err:unauthenticated", "Token Autentikasi Diperlukan", "Header Authorization Bearer wajib disertakan.")
				return
			}

			tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
			principal, err := verifier.VerifyToken(r.Context(), tokenStr)
			if err != nil {
				httpplatform.WriteProblem(w, r, http.StatusUnauthorized, "urn:simrs:err:invalid-token", "Token Autentikasi Tidak Valid", "Sesi OIDC tidak valid atau sudah kedaluwarsa.")
				return
			}

			rawFacility := strings.TrimSpace(r.Header.Get("X-Facility-Id"))
			facilityID, err := uuid.Parse(rawFacility)
			if err != nil || facilityID == uuid.Nil {
				httpplatform.WriteProblem(w, r, http.StatusBadRequest, "urn:simrs:err:missing-facility-id", "Header X-Facility-Id Diperlukan", "Header X-Facility-Id wajib berisi UUID fasilitas yang sah.")
				return
			}

			if !principal.HasFacility(facilityID) {
				if violationLogger != nil {
					actorCopy := principal.ActorID
					logFacility := facilityID
					if len(principal.FacilityIDs) > 0 && principal.FacilityIDs[0] != uuid.Nil {
						logFacility = principal.FacilityIDs[0]
					}
					_ = violationLogger.LogViolation(r.Context(), SecurityViolationRecord{
						FacilityID:      logFacility,
						ActorID:         &actorCopy,
						ViolationCode:   "CROSS_FACILITY_BOLA",
						ResourcePath:    r.URL.Path,
						HttpMethod:      r.Method,
						DetailSanitized: fmt.Sprintf("upaya akses lintas fasilitas ke target %s ditolak", facilityID.String()),
						CorrelationID:   r.Header.Get("X-Correlation-Id"),
					})
				}
				httpplatform.WriteProblem(w, r, http.StatusForbidden, "urn:simrs:err:cross-facility-forbidden", "Akses Fasilitas Ditolak", "Akun Anda tidak memiliki otorisasi untuk fasilitas yang diminta.")
				return
			}

			principal.ActiveFacilityID = facilityID
			next.ServeHTTP(w, r.WithContext(ContextWithPrincipal(r.Context(), principal)))
		})
	}
}

func extractStringSlice(raw any) []string {
	switch val := raw.(type) {
	case []string:
		return slices.Clone(val)
	case []any:
		out := make([]string, 0, len(val))
		for _, item := range val {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	case string:
		if strings.TrimSpace(val) == "" {
			return nil
		}
		return []string{strings.TrimSpace(val)}
	default:
		return nil
	}
}

func extractUUIDSlice(raw any) []uuid.UUID {
	strs := extractStringSlice(raw)
	out := make([]uuid.UUID, 0, len(strs))
	for _, s := range strs {
		if id, err := uuid.Parse(s); err == nil && id != uuid.Nil {
			out = append(out, id)
		}
	}
	return out
}

func extractUnixTime(raw any) time.Time {
	switch v := raw.(type) {
	case float64:
		if v > 0 {
			return time.Unix(int64(v), 0).UTC()
		}
	case int64:
		if v > 0 {
			return time.Unix(v, 0).UTC()
		}
	case json.Number:
		if sec, err := strconv.ParseInt(v.String(), 10, 64); err == nil && sec > 0 {
			return time.Unix(sec, 0).UTC()
		}
	}
	return time.Time{}
}

func dedupeStrings(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		t := strings.TrimSpace(item)
		if t == "" {
			continue
		}
		if _, exists := seen[t]; exists {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	return out
}
