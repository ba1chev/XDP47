package main

import (
    _ "embed"
    "net/http"
)

// policies UI page is served at /ui/policies. It embeds the static HTML from
// web/ui/policies.html at build time. This keeps the UI entirely client-side
// with no dependencies on server templates. The page provides a simple form
// to create new deployment policies and a table listing existing policies
// filtered by tenant. See web/ui/policies.html for markup and scripting.
//go:embed web/ui/policies.html
var pagePolicies []byte

// uiPolicies writes out the policies page. It sets the content type to
// text/html and otherwise streams the embedded HTML to the response. No
// caching headers are set here; the browser should default to caching
// behaviour for HTML. If the asset is missing, an internal server error is
// returned.
func uiPolicies(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    if len(pagePolicies) == 0 {
        http.Error(w, "policies UI not found", http.StatusInternalServerError)
        return
    }
    _, _ = w.Write(pagePolicies)
}