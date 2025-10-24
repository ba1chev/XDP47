package main

import (
    _ "embed"
    "net/http"
)

// tenants UI page is served at /ui/tenants. It embeds the static HTML from
// web/ui/tenants.html at build time. This keeps the UI entirely client-side
// and avoids runtime template rendering. See web/ui/tenants.html for markup
// and scripting.
//go:embed web/ui/tenants.html
var pageTenants []byte

// uiTenants writes out the tenants page. It sets the content type to
// text/html and otherwise streams the embedded HTML to the response. If the
// asset is missing it returns an internal server error.
func uiTenants(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    if len(pageTenants) == 0 {
        http.Error(w, "tenants UI not found", http.StatusInternalServerError)
        return
    }
    _, _ = w.Write(pageTenants)
}