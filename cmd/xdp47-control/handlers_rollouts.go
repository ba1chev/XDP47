package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	xdb "github.com/example/xdp47/internal/db"
	scheduler "github.com/example/xdp47/internal/scheduler"
	"github.com/go-chi/chi/v5"
)

func getRolloutRuns(w http.ResponseWriter, r *http.Request) {
	if store == nil || !store.Enabled {
		http.Error(w, "db store required", http.StatusPreconditionFailed)
		return
	}

	id := chi.URLParam(r, "id")
	rows, err := store.ListRolloutRuns(r.Context(), id)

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
	if store == nil || !store.Enabled {
		http.Error(w, "db store required", http.StatusPreconditionFailed)
		return
	}

	id := chi.URLParam(r, "id")
	old, err := store.GetRollout(r.Context(), id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	newID := fmt.Sprintf("ro-%d", time.Now().UnixNano())
	rec := xdb.Rollout{
		ID:        newID,
		Tenant:    old.Tenant,
		Artifact:  old.Artifact,
		Channel:   old.Channel,
		Selector:  old.Selector,
		Waves:     old.Waves,
		Status:    "draft",
		CreatedAt: time.Now().UTC(),
	}

	if err := store.CreateRollout(r.Context(), rec); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	go func() {
		opt := scheduler.Options{
			WaveInterval:   parseDurationEnv("XDP47_SCHED_INTERVAL", 8*time.Second),
			HeartbeatGrace: parseDurationEnv("XDP47_SCHED_GRACE", 2*time.Minute),
			RequireOK:      parseBoolEnv("XDP47_SCHED_REQUIRE_OK", false),
			SkipOffline:    parseBoolEnv("XDP47_SCHED_SKIP_OFFLINE", true),
		}
		_ = scheduler.StartRollout(context.Background(), store, rec, opt)
	}()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": newID, "status": "running"})
}

func listRollouts(w http.ResponseWriter, r *http.Request) {
	if store != nil && store.Enabled {
		rows, err := store.ListRollouts(r.Context(), "")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")

		_ = json.NewEncoder(w).Encode(rows)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	_ = json.NewEncoder(w).Encode([]any{})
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
	id := fmt.Sprintf("ro-%d", time.Now().UnixNano())
	rec := xdb.Rollout{
		ID: id, Tenant: q.Tenant, Artifact: q.Artifact, Channel: q.Channel,
		Selector: q.Selector, Waves: q.Waves, Status: "draft", CreatedAt: time.Now().UTC(),
	}
	if store != nil && store.Enabled {
		if err := store.CreateRollout(r.Context(), rec); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "status": "draft"})
}

func simulateRollout(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_ = id

	var list []Device
	if store != nil && store.Enabled {
		rows, err := store.ListDevices(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for _, d := range rows {
			list = append(list, Device{
				ID: d.ID, Tenant: d.Tenant, Labels: d.Labels, LastSeen: d.LastSeen,
				Health: d.Status, Location: d.Location, Version: d.Version, Channel: d.Channel,
			})
		}
	} else {
		for _, d := range devices {
			list = append(list, *d)
		}
	}

	type wave struct {
		Index     int      `json:"index"`
		DeviceIDs []string `json:"device_ids"`
	}
	plan := []wave{}

	waves := 1
	if q := r.URL.Query().Get("waves"); q != "" {
		var tmp int
		if _, err := fmt.Sscanf(q, "%d", &tmp); err == nil && tmp > 0 {
			waves = tmp
		}
	}
	buckets := make([][]string, waves)
	for i, d := range list {
		buckets[i%waves] = append(buckets[i%waves], d.ID)
	}
	for i := 0; i < waves; i++ {
		plan = append(plan, wave{Index: i + 1, DeviceIDs: buckets[i]})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"rollout_id":    id,
		"waves":         plan,
		"total_devices": len(list),
	})
}

func startRollout(w http.ResponseWriter, r *http.Request) {
	if store == nil || !store.Enabled {
		http.Error(w, "db store required for scheduler", http.StatusPreconditionFailed)
		return
	}
	id := chi.URLParam(r, "id")
	ro, err := store.GetRollout(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	go func() {
		opt := scheduler.Options{
			WaveInterval:   parseDurationEnv("XDP47_SCHED_INTERVAL", 8*time.Second),
			HeartbeatGrace: parseDurationEnv("XDP47_SCHED_GRACE", 2*time.Minute),
			RequireOK:      parseBoolEnv("XDP47_SCHED_REQUIRE_OK", false),
			SkipOffline:    parseBoolEnv("XDP47_SCHED_SKIP_OFFLINE", true),
		}
		_ = scheduler.StartRollout(context.Background(), store, ro, opt)
	}()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "status": "running"})
}
