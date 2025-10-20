package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	xdb "github.com/example/xdp47/internal/db"
)

var devices = map[string]*Device{}
var store *xdb.Store

func main() {
	dbURL := os.Getenv("XDP47_DB_URL")
	agentToken := os.Getenv("XDP47_AGENT_TOKEN")

	if dbURL != "" {
		ctx := context.Background()
		var err error

		for i := 0; i < 6; i++ {
			store, err = xdb.Connect(ctx, dbURL)
			if err == nil {
				if err = store.Migrate(ctx); err == nil {
					_ = store.MigrateRollouts(ctx)
					_ = store.MigrateScheduler(ctx)
					log.Printf("[db] connected & migrated: %s", redacted(dbURL))
					break
				}
			}

			log.Printf("[db] connect/migrate failed: %v (retrying...)", err)
			time.Sleep(time.Duration(1<<i) * time.Second)
		}
		if store == nil || !store.Enabled {
			log.Printf("[db] giving up; running in memory mode")
		}
	} else {
		log.Printf("[db] XDP47_DB_URL not set; running in memory mode")
	}

	addr := os.Getenv("XDP47_LISTEN_ADDR")

	if addr == "" {
		addr = ":8080"
	}

	mustAuth := BuildAuthMiddleware(agentToken)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Get("/api/devices", listDevices)
	r.With(mustAuth).Post("/api/devices/claim", claimHandler)
	r.With(mustAuth).Post("/api/devices/{id}/heartbeat", heartbeatHandler)
	r.Get("/api/devices/{id}/metrics/stream", sseMetrics)

	r.Get("/api/rollouts", listRollouts)
	r.With(mustAuth).Post("/api/rollouts", createRollout)
	r.Post("/api/rollouts/{id}:simulate", simulateRollout)
	r.With(mustAuth).Post("/api/rollouts/{id}:start", startRollout)
	r.With(mustAuth).Post("/api/rollouts/{id}/start", startRollout)
	r.Get("/api/rollouts/{id}/runs", getRolloutRuns)
	r.With(mustAuth).Post("/api/rollouts/{id}:retry", retryRollout)

	r.Get("/api/system", apiSystem)
	//r.With(mustAuth).Get("/api/system", apiSystem)

	r.Get("/ui/devices", uiDevices)
	r.Get("/ui/rollouts", uiRollouts)
	r.Get("/ui/system", uiSystem)

	log.Printf("xdp47-control listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
