package main

import (
	"net/http"
	"strings"

	xdb "github.com/example/xdp47/internal/db"
)

// BuildAuthMiddleware returns a middleware that authenticates requests based on
// a bearer token. The provided staticToken is used as a fallback for dev
// environments. If a database store is available, the middleware also
// attempts to resolve the incoming token against the api_tokens table. A
// request is authorized if either the token exists in DB or it matches
// staticToken. When staticToken is empty and the store is disabled, all
// requests are allowed. Otherwise, missing or invalid tokens result in 401.
func BuildAuthMiddleware(staticToken string, store *xdb.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// If no static token and store disabled, skip auth entirely
			if staticToken == "" && (store == nil || !store.Enabled) {
				next.ServeHTTP(w, r)
				return
			}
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

			// Check against DB tokens if store is available
			if store != nil && store.Enabled {
				if tok, err := store.FindToken(r.Context(), token); err == nil {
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
	if len(scopes) == 0 {
		return true // treat empty scopes as full access for backwards compatibility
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
