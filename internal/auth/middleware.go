package auth

import (
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/SolaTyolo/apihub/internal/config"
)

// AdminMiddleware enforces X-API-Key and/or JWT (HS256) for admin routes.
// If both HUB_ADMIN_API_KEY and HUB_JWT_SECRET are empty, admin is open (local dev only).
func AdminMiddleware(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cfg.AdminAPIKey == "" && cfg.JWTSecret == "" {
				next.ServeHTTP(w, r)
				return
			}
			if cfg.AdminAPIKey != "" && r.Header.Get("X-API-Key") == cfg.AdminAPIKey {
				next.ServeHTTP(w, r)
				return
			}
			if cfg.JWTSecret != "" {
				raw := bearerToken(r.Header.Get("Authorization"))
				if raw != "" {
					tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
						if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
							return nil, jwt.ErrSignatureInvalid
						}
						return []byte(cfg.JWTSecret), nil
					}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
					if err == nil && tok.Valid {
						next.ServeHTTP(w, r)
						return
					}
				}
			}
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		})
	}
}

// GatewayMiddleware optionally protects public ingress routes.
func GatewayMiddleware(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cfg.GatewayAPIKey == "" {
				next.ServeHTTP(w, r)
				return
			}
			if r.Header.Get("X-API-Key") == cfg.GatewayAPIKey {
				next.ServeHTTP(w, r)
				return
			}
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		})
	}
}

func bearerToken(authorization string) string {
	const p = "Bearer "
	if !strings.HasPrefix(strings.TrimSpace(authorization), p) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(authorization, p))
}
