package main

import (
	_ "embed"
	"net/http"
)

//go:embed web/ui/artifacts.html
var pageArtifacts []byte

// uiArtifacts serves the artifacts UI page.
func uiArtifacts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if len(pageArtifacts) == 0 {
		http.Error(w, "artifacts UI not found", http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(pageArtifacts)
}
