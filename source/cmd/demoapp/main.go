package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Metrics struct {
	CPU     float64 `json:"cpu"`
	MEM     float64 `json:"mem"`
	Status  string  `json:"status"`
	Version string  `json:"version"`
}

func version(stateDir string) string {
	path := filepath.Join(stateDir, "applied_version") // fixed filename, no user input
	b, err := os.ReadFile(path)                        // #nosec G304 false positive: fixed filename in trusted state dir
	if err != nil {
		return "v0"
	}
	return strings.TrimSpace(string(b))
}

func metrics(v string) Metrics {
	// deterministic pseudo-metrics based on version string length
	cpu := float64(len(v))*3 + 5
	mem := float64(len(v))*7 + 42
	return Metrics{CPU: cpu, MEM: mem, Status: "ok", Version: v}
}

func main() {
	stateDir := os.Getenv("APP_STATE_DIR")
	if stateDir == "" {
		stateDir = "/var/lib/xdp47"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		m := metrics(version(stateDir))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(m)
	})
	addr := ":9090"
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("demoapp listening on %s (state=%s)", addr, stateDir)
	log.Fatal(srv.ListenAndServe())
}
