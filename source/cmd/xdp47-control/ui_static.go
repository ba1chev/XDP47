package main

import (
	"embed"
	"net/http"
)

//go:embed web/ui/*.html
var uiFS embed.FS

func uiDevices(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b, err := uiFS.ReadFile("web/ui/devices.html")
	if err != nil {
		http.Error(w, "devices UI not found", http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(b)
}

func uiRollouts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b, err := uiFS.ReadFile("web/ui/rollouts.html")
	if err != nil {
		http.Error(w, "rollouts UI not found", http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(b)
}
