package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	domain "github.com/example/xdp47/internal/domain"
	"github.com/go-chi/chi/v5"
)

// rolloutCancels maps rollout IDs to context.CancelFunc. When a rollout is
// started, its cancel function is stored here. Aborting a rollout will call
// the cancel function and remove the entry. A sync.Map is used for safe
// concurrent access. It is declared in this file but shared across all
// handlers in the package.
var rolloutCancels sync.Map

func getRolloutRuns(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rows, err := application.Rollouts.Runs(r.Context(), id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	_ = json.NewEncoder(w).Encode(rows)
}

func retryRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rec, cancel, err := application.Rollouts.Retry(r.Context(), id)
	if cancel != nil {
		rolloutCancels.Store(rec.ID, cancel)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": rec.ID, "status": "running"})
}

func listRollouts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	rows, err := application.Rollouts.List(r.Context(), "")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(rows)
}

func createRollout(w http.ResponseWriter, r *http.Request) {
	var q rolloutReq
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if q.Tenant == "" {
		http.Error(w, "tenant required", http.StatusBadRequest)
		return
	}
	if q.Waves <= 0 {
		q.Waves = 1
	}
	if q.Selector == nil {
		q.Selector = map[string]string{}
	}
	rec, err := application.Rollouts.Create(r.Context(), domain.CreateRolloutInput{
		Tenant:   q.Tenant,
		Artifact: q.Artifact,
		Channel:  q.Channel,
		Selector: q.Selector,
		Waves:    q.Waves,
		PolicyID: q.PolicyID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": rec.ID, "status": "draft"})
}

func simulateRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_ = id

	waves := 1
	if q := r.URL.Query().Get("waves"); q != "" {
		var tmp int
		if _, err := fmt.Sscanf(q, "%d", &tmp); err == nil && tmp > 0 {
			waves = tmp
		}
	}

	plan, total, err := application.Rollouts.Simulate(r.Context(), id, waves)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"rollout_id":    id,
		"waves":         plan,
		"total_devices": total,
	})
}

func startRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	// Launch scheduler in a separate goroutine with its own cancellable context.
	// Store the cancel func so that an abort handler can cancel it.
	ctx, cancel := context.WithCancel(r.Context())
	cf, err := application.Rollouts.Start(ctx, id)
	if cancel != nil {
		rolloutCancels.Store(id, cancel)
	}
	if cf != nil {
		rolloutCancels.Store(id, cf)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "status": "running"})
}

// abortRollout handles POST /api/rollouts/{id}:abort. It cancels the running
// scheduler goroutine for the rollout (if any) and sets the rollout status
// to "aborted" in the database. The handler requires the DB store to be
// enabled. A JSON response with the rollout id and new status is returned.
func abortRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	// Update rollout status to aborted
	if err := application.Rollouts.Abort(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Cancel running scheduler if present
	if v, ok := rolloutCancels.LoadAndDelete(id); ok {
		if cancel, ok2 := v.(context.CancelFunc); ok2 {
			cancel()
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "status": "aborted"})
}
