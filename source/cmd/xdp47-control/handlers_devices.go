package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"time"

	domain "github.com/example/xdp47/internal/domain"
	"github.com/go-chi/chi/v5"
)

func listDevices(w http.ResponseWriter, r *http.Request) {
	rows, err := application.Devices.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].LastSeen.Equal(rows[j].LastSeen) {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].LastSeen.After(rows[j].LastSeen)
	})

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	_ = json.NewEncoder(w).Encode(rows)
}

func claimHandler(w http.ResponseWriter, r *http.Request) {
	var q domain.ClaimInput

	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if q.Tenant == "" {
		http.Error(w, "tenant required", http.StatusBadRequest)
		return
	}

	dev, err := application.Devices.Claim(r.Context(), q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"device_id": dev.ID})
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

	in := domain.HeartbeatInput{DeviceID: id, Status: q.Stat, TS: &q.TS}
	if err := application.Devices.Heartbeat(r.Context(), in); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	logJSON(r.Context(), jlog{
		"msg":       "heartbeat",
		"device_id": id,
		"status":    q.Stat,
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
