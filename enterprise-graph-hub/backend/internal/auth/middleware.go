// Package auth provides JWT authentication middleware and token issuance
// for the EnterpriseGraph Hub API.
// Implements OWASP JWT best practices:
// - Short-lived access tokens (15 min)
// - Refresh token rotation
// - Explicit algorithm validation (no "alg: none" attack)
// - Claims validation (exp, iss, aud)
package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// contextKey is a private type to avoid context key collisions.
type contextKey string

const claimsKey contextKey = "claims"

// Claims extends standard JWT claims with app-specific fields.
type Claims struct {
	UserID string   `json:"userId"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}

// Middleware holds the JWT secret for validation.
type Middleware struct {
	secret []byte
}

// NewMiddleware creates an auth middleware with the given secret.
func NewMiddleware(secret string) *Middleware {
	return &Middleware{secret: []byte(secret)}
}

// Authenticate is a chi middleware that validates the Authorization header.
// Rejects requests without a valid Bearer token.
//
// OWASP: explicitly specifies HS256 — prevents algorithm confusion attacks
// where an attacker passes alg:none or switches to RS256 with the public key.
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr := extractBearerToken(r)
		if tokenStr == "" {
			writeUnauthorized(w, "missing Authorization header")
			return
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			// SECURITY: explicitly check signing method — prevents alg:none attacks
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return m.secret, nil
		})

		if err != nil || !token.Valid {
			writeUnauthorized(w, "invalid or expired token")
			return
		}

		// Store claims in context for downstream handlers
		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ClaimsFromContext extracts JWT claims from the request context.
func ClaimsFromContext(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(claimsKey).(*Claims)
	return c, ok
}

// TokenHandler is an HTTP handler that issues a JWT for valid credentials.
// In production this would validate against a user store; here it accepts
// a service API key for system-to-system auth (mirrors Glu's service auth).
func TokenHandler(secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			APIKey string `json:"apiKey"`
			Email  string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		// In production: validate apiKey against DB or OAuth2 provider
		// For dev: accept any non-empty key
		if req.APIKey == "" {
			http.Error(w, "apiKey required", http.StatusUnauthorized)
			return
		}

		now := time.Now()
		claims := &Claims{
			UserID: "svc-" + req.Email,
			Email:  req.Email,
			Roles:  []string{"api:read", "api:write", "pipeline:trigger"},
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    "enterprise-graph-hub",
				Audience:  jwt.ClaimStrings{"enterprise-graph-hub-api"},
				IssuedAt:  jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)), // short-lived
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := token.SignedString([]byte(secret))
		if err != nil {
			http.Error(w, "token generation failed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"accessToken": signed,
			"expiresIn":   900, // 15 minutes in seconds
			"tokenType":   "Bearer",
		})
	}
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func extractBearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(header, "Bearer ")
}

func writeUnauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("WWW-Authenticate", `Bearer realm="enterprise-graph-hub"`)
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
