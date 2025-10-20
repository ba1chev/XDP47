package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

func redacted(url string) string {
	if i := index(url, "://"); i >= 0 {
		if j := index(url, "@"); j > i {
			k := i + 3
			if q := index(url[k:j], ":"); q >= 0 {
				return url[:k+q+1] + "***" + url[k+q+1:]
			}
		}
	}

	return url
}

func index(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func parseDurationEnv(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}

	return def
}

func parseBoolEnv(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		if v == "1" || strings.EqualFold(v, "true") {
			return true
		}
		if v == "0" || strings.EqualFold(v, "false") {
			return false
		}
	}

	return def
}

func logJSON(ctx context.Context, m jlog) {
	if rid := middleware.GetReqID(ctx); rid != "" {
		m["request_id"] = rid
	}

	b, _ := json.Marshal(m)
	log.Print(string(b))
}
