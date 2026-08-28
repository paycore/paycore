package httpx

import (
	"context"
	"crypto"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
)

// PrincipalKind distinguishes who is calling.
type PrincipalKind string

const (
	PrincipalUser    PrincipalKind = "user"
	PrincipalService PrincipalKind = "service"
	PrincipalAPIKey  PrincipalKind = "api_key"
)

// Principal is the authenticated caller. It is recorded on audit trails, so
// every financial state change can name who initiated it (DOCUMENTATION
// section 25).
type Principal struct {
	Kind    PrincipalKind
	Subject string
	// Scopes are the granted permissions, e.g. "payments:write".
	Scopes []string
}

// HasScope reports whether the principal holds scope.
func (p Principal) HasScope(scope string) bool {
	for _, s := range p.Scopes {
		if s == scope || s == "*" {
			return true
		}
	}
	return false
}

type principalCtxKey struct{}

// WithPrincipal stores the authenticated caller on the context.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey{}, p)
}

// PrincipalFrom returns the authenticated caller carried by ctx.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalCtxKey{}).(Principal)
	return p, ok
}

// Authenticator verifies bearer tokens and API keys.
//
// Webhook endpoints deliberately do NOT use this: they are authenticated by
// the provider's own signature scheme (DOCUMENTATION section 22).
type Authenticator struct {
	issuer    string
	audience  string
	publicKey crypto.PublicKey
	// apiKeys maps client name to the SHA-256 hex digest of its key. Raw keys
	// are never held in memory or written to config.
	apiKeys map[string]string
}

// AuthenticatorConfig configures an Authenticator.
type AuthenticatorConfig struct {
	Issuer   string
	Audience string
	// PublicKeyPEM is the PEM-encoded public key that signs platform JWTs.
	PublicKeyPEM string
	// APIKeyHashes maps client name to the SHA-256 hex digest of its API key.
	APIKeyHashes map[string]string
}

// NewAuthenticator builds an Authenticator, parsing the JWT public key.
func NewAuthenticator(cfg AuthenticatorConfig) (*Authenticator, error) {
	a := &Authenticator{
		issuer:   cfg.Issuer,
		audience: cfg.Audience,
		apiKeys:  cfg.APIKeyHashes,
	}

	if cfg.PublicKeyPEM != "" {
		block, _ := pem.Decode([]byte(cfg.PublicKeyPEM))
		if block == nil {
			return nil, fmt.Errorf("httpx: JWT public key is not valid PEM")
		}
		key, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("httpx: parse JWT public key: %w", err)
		}
		a.publicKey = key
	}

	return a, nil
}

// Authenticate rejects unauthenticated requests.
func (a *Authenticator) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, err := a.principalFor(r)
		if err != nil {
			Error(w, r, nil, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
	})
}

// RequireScope rejects callers that lack the given scope.
func RequireScope(scope string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := PrincipalFrom(r.Context())
			if !ok {
				Error(w, r, nil, apperr.Unauthorized("unauthenticated", "Authentication is required."))
				return
			}
			if !principal.HasScope(scope) {
				Error(w, r, nil, apperr.Forbidden("insufficient_scope", "This credential is not permitted to perform that operation."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (a *Authenticator) principalFor(r *http.Request) (Principal, error) {
	if key := r.Header.Get("X-Api-Key"); key != "" {
		return a.authenticateAPIKey(key)
	}

	auth := r.Header.Get("Authorization")
	scheme, credential, ok := strings.Cut(auth, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || credential == "" {
		return Principal{}, apperr.Unauthorized("unauthenticated", "A bearer token or API key is required.")
	}
	return a.authenticateJWT(credential)
}

func (a *Authenticator) authenticateAPIKey(key string) (Principal, error) {
	if len(a.apiKeys) == 0 {
		return Principal{}, apperr.Unauthorized("invalid_credentials", "The provided credentials are not valid.")
	}

	sum := sha256.Sum256([]byte(key))
	presented := hex.EncodeToString(sum[:])

	// Compare against every configured key so the response time does not
	// reveal which client name matched.
	matched := ""
	for name, digest := range a.apiKeys {
		if subtle.ConstantTimeCompare([]byte(presented), []byte(digest)) == 1 {
			matched = name
		}
	}
	if matched == "" {
		return Principal{}, apperr.Unauthorized("invalid_credentials", "The provided credentials are not valid.")
	}

	return Principal{Kind: PrincipalAPIKey, Subject: matched, Scopes: []string{"*"}}, nil
}

func (a *Authenticator) authenticateJWT(token string) (Principal, error) {
	if a.publicKey == nil {
		return Principal{}, apperr.Unauthorized("invalid_credentials", "The provided credentials are not valid.")
	}

	parserOpts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{"RS256", "RS512", "ES256", "EdDSA"}),
		jwt.WithExpirationRequired(),
	}
	if a.issuer != "" {
		parserOpts = append(parserOpts, jwt.WithIssuer(a.issuer))
	}
	if a.audience != "" {
		parserOpts = append(parserOpts, jwt.WithAudience(a.audience))
	}

	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) {
		return a.publicKey, nil
	}, parserOpts...)
	if err != nil || !parsed.Valid {
		return Principal{}, apperr.Unauthorized("invalid_token", "The provided token is not valid.")
	}

	subject, _ := claims["sub"].(string)
	if subject == "" {
		return Principal{}, apperr.Unauthorized("invalid_token", "The provided token is missing a subject.")
	}

	kind := PrincipalUser
	if k, _ := claims["typ"].(string); k == string(PrincipalService) {
		kind = PrincipalService
	}

	return Principal{Kind: kind, Subject: subject, Scopes: scopesFromClaims(claims)}, nil
}

func scopesFromClaims(claims jwt.MapClaims) []string {
	switch scope := claims["scope"].(type) {
	case string:
		return strings.Fields(scope)
	case []any:
		out := make([]string, 0, len(scope))
		for _, s := range scope {
			if str, ok := s.(string); ok {
				out = append(out, str)
			}
		}
		return out
	}
	return nil
}

// HashAPIKey returns the digest to store in configuration for a raw API key.
// Use it from an admin tool; never store the raw key.
func HashAPIKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
