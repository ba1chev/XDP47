package main

import (
	"encoding/json"
	"net/http"

	domain "github.com/example/xdp47/internal/domain"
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
	rows, err := application.Artifacts.List(r.Context(), tenant)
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
	art, err := application.Artifacts.Get(r.Context(), id)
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
	var req domain.CreateArtifactInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	a, err := application.Artifacts.Create(r.Context(), req)
	if err != nil {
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
