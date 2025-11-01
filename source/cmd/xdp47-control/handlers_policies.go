package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    xdb "github.com/example/xdp47/internal/db"
    "github.com/go-chi/chi/v5"
)

// listPolicies returns all deployment policies for the optional tenant query
// parameter. If the store is disabled, an empty list is returned. Standard
// no-cache headers are applied.
func listPolicies(w http.ResponseWriter, r *http.Request) {
    tenant := r.URL.Query().Get("tenant")
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
    w.Header().Set("Pragma", "no-cache")
    w.Header().Set("Expires", "0")
    if store == nil || !store.Enabled {
        // in memory mode we do not persist policies
        _, _ = w.Write([]byte("[]"))
        return
    }
    rows, err := store.ListPolicies(r.Context(), tenant)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    _ = json.NewEncoder(w).Encode(rows)
}

// getPolicy fetches a single policy by id. Returns 400 if id is empty,
// 503 if the store is disabled and 404 if not found. Standard no-cache
// headers are applied.
func getPolicy(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
    w.Header().Set("Pragma", "no-cache")
    w.Header().Set("Expires", "0")
    if id == "" {
        http.Error(w, "missing id", http.StatusBadRequest)
        return
    }
    if store == nil || !store.Enabled {
        http.Error(w, "store disabled", http.StatusServiceUnavailable)
        return
    }
    p, err := store.GetPolicy(r.Context(), id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }
    _ = json.NewEncoder(w).Encode(p)
}

// createPolicy creates a new deployment policy. Required fields are tenant and
// name. Optional fields map to scheduler knobs. Defaults are applied if
// omitted. A generated ID and timestamp are used. Returns the created policy
// with a 201 status on success.
func createPolicy(w http.ResponseWriter, r *http.Request) {
    if store == nil || !store.Enabled {
        http.Error(w, "store disabled", http.StatusServiceUnavailable)
        return
    }
    var req struct {
        Tenant             string   `json:"tenant"`
        Name               string   `json:"name"`
        RequireOK          *bool    `json:"require_ok"`
        SkipOffline        *bool    `json:"skip_offline"`
        GraceSeconds       *int     `json:"grace_seconds"`
        MinSuccessRatio    *float64 `json:"min_success_ratio"`
        MaxFailuresPerWave *int     `json:"max_failures_per_wave"`
        AbortOnZeroEligible *bool   `json:"abort_on_zero_eligible"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    if req.Tenant == "" || req.Name == "" {
        http.Error(w, "tenant and name required", http.StatusBadRequest)
        return
    }
    // apply defaults matching the table definitions
    requireOK := true
    skipOffline := false
    graceSeconds := 90
    minSuccessRatio := 0.8
    maxFailuresPerWave := 0
    abortOnZeroEligible := true
    if req.RequireOK != nil {
        requireOK = *req.RequireOK
    }
    if req.SkipOffline != nil {
        skipOffline = *req.SkipOffline
    }
    if req.GraceSeconds != nil {
        graceSeconds = *req.GraceSeconds
    }
    if req.MinSuccessRatio != nil {
        minSuccessRatio = *req.MinSuccessRatio
    }
    if req.MaxFailuresPerWave != nil {
        maxFailuresPerWave = *req.MaxFailuresPerWave
    }
    if req.AbortOnZeroEligible != nil {
        abortOnZeroEligible = *req.AbortOnZeroEligible
    }
    p := xdb.Policy{
        ID:                 fmt.Sprintf("pol-%d", time.Now().UnixNano()),
        Tenant:             req.Tenant,
        Name:               req.Name,
        RequireOK:          requireOK,
        SkipOffline:        skipOffline,
        GraceSeconds:       graceSeconds,
        MinSuccessRatio:    minSuccessRatio,
        MaxFailuresPerWave: maxFailuresPerWave,
        AbortOnZeroEligible: abortOnZeroEligible,
        CreatedAt:          time.Now().UTC(),
    }
    if err := store.CreatePolicy(r.Context(), p); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
    w.Header().Set("Pragma", "no-cache")
    w.Header().Set("Expires", "0")
    w.WriteHeader(http.StatusCreated)
    _ = json.NewEncoder(w).Encode(p)
}