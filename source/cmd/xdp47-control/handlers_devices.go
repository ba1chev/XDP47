package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	xdb "github.com/example/xdp47/internal/db"
	"github.com/go-chi/chi/v5"
)

func listDevices(w http.ResponseWriter, r *http.Request) {
	if store != nil && store.Enabled {
		rows, err := store.ListDevices(r.Context())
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

	type devOut struct {
		ID       string            `json:"id"`
		Tenant   string            `json:"tenant"`
		Labels   map[string]string `json:"labels"`
		LastSeen time.Time         `json:"last_seen"`
		Health   string            `json:"health"`
		Version  string            `json:"version"`
		Channel  string            `json:"channel"`
	}

	out := make([]devOut, 0, len(devices))

	for _, d := range devices {
		out = append(out, devOut{
			ID: d.ID, Tenant: d.Tenant, Labels: d.Labels, LastSeen: d.LastSeen, Health: d.Health,
			Version: d.Version, Channel: d.Channel,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].LastSeen.Equal(out[j].LastSeen) {
			return out[i].ID < out[j].ID
		}
		return out[i].LastSeen.After(out[j].LastSeen)
	})

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	_ = json.NewEncoder(w).Encode(out)
}

func claimHandler(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Tenant   string                 `json:"tenant"`
		Labels   map[string]interface{} `json:"labels"`
		Location string                 `json:"location"`
		Version  string                 `json:"version"`
		Channel  string                 `json:"channel"`
	}

	var q req

	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if q.Tenant == "" {
		http.Error(w, "tenant required", http.StatusBadRequest)
		return
	}

	id := fmt.Sprintf("dev-%d", time.Now().UnixNano())
	labels := map[string]string{}

	for k, v := range q.Labels {
		labels[k] = jsonValueToString(v)
	}

	now := time.Now().UTC()

	if store != nil && store.Enabled {
		dv := xdb.Device{
			ID: id, Tenant: q.Tenant, Labels: labels,
			Location: q.Location, Version: q.Version, Channel: q.Channel,
			Status: "unknown", LastSeen: now,
		}
		if err := store.UpsertDevice(r.Context(), dv); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		devices[id] = &Device{ID: id, Tenant: q.Tenant, Labels: labels, LastSeen: now, Health: "unknown",
			Location: q.Location, Version: q.Version, Channel: q.Channel}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"device_id": id})
}

func heartbeatHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	type hb struct {
		TS   time.Time         `json:"ts"`
		CPU  float64           `json:"cpu"`
		MEM  float64           `json:"mem"`
		Stat string            `json:"status"`
		Tags map[string]string `json:"tags"`
	}

	var q hb

	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if q.TS.IsZero() {
		q.TS = time.Now().UTC()
	}

	status := "ok"
	if q.Stat != "" {
		status = q.Stat
	}

	if store != nil && store.Enabled {
		if err := store.UpdateHeartbeat(r.Context(), id, status, q.TS); err != nil {
			if errors.Is(err, xdb.ErrNotFound) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		dv, ok := devices[id]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		dv.LastSeen = q.TS
		dv.Health = status
	}

	logJSON(r.Context(), jlog{
		"msg":       "heartbeat",
		"device_id": id,
		"status":    status,
		"ts":        q.TS,
		"cpu":       q.CPU,
		"mem":       q.MEM,
		"tags":      q.Tags,
	})

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
}

func jsonValueToString(v interface{}) string {
	return (func() string {
		switch t := v.(type) {
		case string:
			return t
		default:
			return toString(v)
		}
	})()
}

func toString(v interface{}) string {
	b, _ := json.Marshal(v)
	var s string

	_ = json.Unmarshal(b, &s)
	if s != "" {
		return s
	}

	return string(b)
}
