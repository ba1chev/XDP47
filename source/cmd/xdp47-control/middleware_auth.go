package main

import (
	"net/http"
	"strings"

	domain "github.com/example/xdp47/internal/domain"
)

// BuildAuthMiddleware authenticates using TokenService; staticToken remains
// as a dev fallback. Scope enforcement is unchanged.
func BuildAuthMiddleware(staticToken string, tokSvc domain.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			const prefix = "Bearer "
			if !strings.HasPrefix(auth, prefix) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			token := strings.TrimSpace(auth[len(prefix):])
			if token == "" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			requiredScope := scopeFor(r.Method, r.URL.Path)

			// Check against token service if provided
			if tokSvc != nil {
				if tok, err := tokSvc.Find(r.Context(), token); err == nil {
					if hasScope(tok.Scopes, requiredScope) {
						next.ServeHTTP(w, r)
						return
					}
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
			}
			// Fallback to static token match (dev token bypasses scopes)
			if staticToken != "" && token == staticToken {
				next.ServeHTTP(w, r)
				return
			}
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		})
	}
}

func hasScope(scopes []string, required string) bool {
	if required == "" {
		return true
	}
	for _, s := range scopes {
		if s == required || s == "*" {
			return true
		}
	}
	return false
}

func scopeFor(method, path string) string {
	if method == http.MethodGet {
		return ""
	}
	switch {
	case strings.HasPrefix(path, "/api/devices"):
		return "devices:write"
	case strings.HasPrefix(path, "/api/rollouts"):
		return "rollouts:write"
	case strings.HasPrefix(path, "/api/artifacts"):
		return "artifacts:write"
	case strings.HasPrefix(path, "/api/policies"):
		return "policies:write"
	case strings.HasPrefix(path, "/api/tenants"):
		return "tenants:write"
	case strings.HasPrefix(path, "/api/tokens"):
		return "tokens:write"
	default:
		return ""
	}
}
