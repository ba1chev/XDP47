package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    xdb "github.com/example/xdp47/internal/db"
    "github.com/go-chi/chi/v5"
)

// listArtifacts returns all artifacts for the optional tenant query parameter. If the
// store is disabled, an empty array is returned to preserve the API shape.
func listArtifacts(w http.ResponseWriter, r *http.Request) {
    tenant := r.URL.Query().Get("tenant")
    // Always return JSON and instruct clients not to cache
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
    w.Header().Set("Pragma", "no-cache")
    w.Header().Set("Expires", "0")
    if store == nil || !store.Enabled {
        // in memory mode artifacts are not persisted; return empty list
        _, _ = w.Write([]byte("[]"))
        return
    }
    rows, err := store.ListArtifacts(r.Context(), tenant)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    _ = json.NewEncoder(w).Encode(rows)
}

// getArtifact fetches a single artifact by id. 404 is returned if not found or
// if the store is disabled. Cache-control headers are set as with listArtifacts.
func getArtifact(w http.ResponseWriter, r *http.Request) {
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
    art, err := store.GetArtifact(r.Context(), id)
    if err != nil {
        // propagate underlying error as 404; database will return no rows
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }
    _ = json.NewEncoder(w).Encode(art)
}

// createArtifact creates a new artifact. The request body must provide
// tenant, uri and sha256; optional fields are type, version, signature and
// metadata. A generated ID and timestamp are populated server-side. The
// resulting artifact is returned with a 201 status on success.
func createArtifact(w http.ResponseWriter, r *http.Request) {
    if store == nil || !store.Enabled {
        http.Error(w, "store disabled", http.StatusServiceUnavailable)
        return
    }
    var req struct {
        Tenant    string                 `json:"tenant"`
        URI       string                 `json:"uri"`
        Type      string                 `json:"type"`
        Version   string                 `json:"version"`
        SHA256    string                 `json:"sha256"`
        Signature string                 `json:"signature"`
        Metadata  map[string]interface{} `json:"metadata"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    if req.Tenant == "" || req.URI == "" || req.SHA256 == "" {
        http.Error(w, "tenant, uri and sha256 required", http.StatusBadRequest)
        return
    }
    // generate a unique identifier with a timestamp prefix
    a := xdb.Artifact{
        ID:        fmt.Sprintf("art-%d", time.Now().UnixNano()),
        Tenant:    req.Tenant,
        URI:       req.URI,
        Type:      req.Type,
        Version:   req.Version,
        SHA256:    req.SHA256,
        Signature: req.Signature,
        Metadata:  req.Metadata,
        CreatedAt: time.Now().UTC(),
    }
    if err := store.CreateArtifact(r.Context(), a); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
    w.Header().Set("Pragma", "no-cache")
    w.Header().Set("Expires", "0")
    w.WriteHeader(http.StatusCreated)
    _ = json.NewEncoder(w).Encode(a)
}