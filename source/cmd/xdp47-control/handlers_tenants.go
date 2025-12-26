package main

import (
	"encoding/json"
	"net/http"

	domain "github.com/example/xdp47/internal/domain"
)

// listTenants handles GET /api/tenants and returns all tenants. If the
// underlying store is disabled, it returns an empty list. Tenants are
// serialized as JSON.
func listTenants(w http.ResponseWriter, r *http.Request) {
	ts, err := application.Tenants.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	_ = json.NewEncoder(w).Encode(ts)
}

// createTenant handles POST /api/tenants and creates a new tenant. The
// request body must contain "name". An optional "id" may be provided;
// otherwise a unique id is generated. Settings field is ignored for now.
func createTenant(w http.ResponseWriter, r *http.Request) {
	// Expect JSON {"id":..., "name":...}
	var req struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	t, err := application.Tenants.Create(r.Context(), req.Name, req.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": t.ID, "name": t.Name})
}

// listTokens handles GET /api/tokens. It returns all API tokens, optionally
// filtered by tenant via query param "tenant". When the store is disabled
// an empty list is returned. Tokens are serialized as JSON.
func listTokens(w http.ResponseWriter, r *http.Request) {
	tenant := r.URL.Query().Get("tenant")
	ts, err := application.Tokens.List(r.Context(), tenant)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	_ = json.NewEncoder(w).Encode(ts)
}

// createToken handles POST /api/tokens. It creates a new API token for a
// tenant. The request must include "tenant" and "name". An optional
// "scopes" array can be provided. If no token ID is provided, a unique
// token string is generated. The created token string is returned.
func createToken(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateTokenInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	tok, err := application.Tokens.Create(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": tok.ID, "tenant": tok.Tenant, "name": tok.Name})
}
