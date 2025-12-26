package main

import (
	"encoding/json"
	"net/http"

	domain "github.com/example/xdp47/internal/domain"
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
	rows, err := application.Policies.List(r.Context(), tenant)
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
	p, err := application.Policies.Get(r.Context(), id)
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
	var req domain.CreatePolicyInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p, err := application.Policies.Create(r.Context(), req)
	if err != nil {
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
