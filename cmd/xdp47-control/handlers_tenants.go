package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    xdb "github.com/example/xdp47/internal/db"
)

// listTenants handles GET /api/tenants and returns all tenants. If the
// underlying store is disabled, it returns an empty list. Tenants are
// serialized as JSON.
func listTenants(w http.ResponseWriter, r *http.Request) {
    if store == nil || !store.Enabled {
        // memory mode: no tenants
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode([]any{})
        return
    }
    ts, err := store.ListTenants(r.Context())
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
    if req.ID == "" {
        req.ID = fmt.Sprintf("tenant-%d", time.Now().UnixNano())
    }
    t := xdb.Tenant{ID: req.ID, Name: req.Name, Settings: map[string]any{}, CreatedAt: time.Now().UTC()}
    if store != nil && store.Enabled {
        if err := store.CreateTenant(r.Context(), t); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
    }
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]any{"id": t.ID, "name": t.Name})
}

// listTokens handles GET /api/tokens. It returns all API tokens, optionally
// filtered by tenant via query param "tenant". When the store is disabled
// an empty list is returned. Tokens are serialized as JSON.
func listTokens(w http.ResponseWriter, r *http.Request) {
    tenant := r.URL.Query().Get("tenant")
    if store == nil || !store.Enabled {
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode([]any{})
        return
    }
    ts, err := store.ListApiTokens(r.Context(), tenant)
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
    var req struct {
        ID     string   `json:"id"`
        Tenant string   `json:"tenant"`
        Name   string   `json:"name"`
        Scopes []string `json:"scopes"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    if req.Tenant == "" || req.Name == "" {
        http.Error(w, "tenant and name required", http.StatusBadRequest)
        return
    }
    if req.ID == "" {
        req.ID = fmt.Sprintf("tok-%d", time.Now().UnixNano())
    }
    tok := xdb.ApiToken{ID: req.ID, Tenant: req.Tenant, Name: req.Name, Scopes: req.Scopes, CreatedAt: time.Now().UTC()}
    if store != nil && store.Enabled {
        if err := store.CreateApiToken(r.Context(), tok); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
    }
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]any{"id": tok.ID, "tenant": tok.Tenant, "name": tok.Name})
}