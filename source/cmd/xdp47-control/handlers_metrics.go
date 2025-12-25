package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func sseMetrics(w http.ResponseWriter, r *http.Request) {
	//nolint:gosec // pseudo-random metrics for demo UI (math/rand is fine here)
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)

	if !ok {
		http.Error(w, "stream unsupported", http.StatusInternalServerError)
		return
	}

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case t := <-ticker.C:
			payload := map[string]interface{}{
				"ts":    t.UTC().Format(time.RFC3339Nano),
				"cpu":   5 + rand.Float64()*30,                                                       // #nosec G404
				"mem":   50 + rand.Float64()*100,                                                     // #nosec G404
				"psi":   map[string]float64{"cpu": rand.Float64() * 0.1, "io": rand.Float64() * 0.1}, // #nosec G404
				"event": randomEvent(),                                                               // #nosec G404
			}
			b, _ := json.Marshal(payload)
			if _, err := w.Write([]byte("data: ")); err != nil {
				return
			}
			if _, err := w.Write(b); err != nil {
				return
			}
			if _, err := w.Write([]byte("\n\n")); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func randomEvent() string {
	events := []string{"", "process_exit", "tcp_retransmit", ""}
	return events[rand.Intn(len(events))] // #nosec G404
}
