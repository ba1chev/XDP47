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
					// Ensure all domain tables are created before serving requests. Order
					// does not matter, but we keep devices first for backward
					// compatibility.
					_ = store.MigrateArtifacts(ctx)
					_ = store.MigratePolicies(ctx)
					_ = store.MigrateTenants(ctx)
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

	mustAuth := BuildAuthMiddleware(agentToken, store)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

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

	// abort rollout (cancel running scheduler)
	r.With(mustAuth).Post("/api/rollouts/{id}:abort", abortRollout)

	// artifacts API: list and get are public; create requires authentication
	r.Get("/api/artifacts", listArtifacts)
	r.Get("/api/artifacts/{id}", getArtifact)
	r.With(mustAuth).Post("/api/artifacts", createArtifact)

	// policies API: list and get are public; create requires authentication
	r.Get("/api/policies", listPolicies)
	r.Get("/api/policies/{id}", getPolicy)
	r.With(mustAuth).Post("/api/policies", createPolicy)

	r.Get("/api/system", apiSystem)

	// tenants & tokens API
	r.Get("/api/tenants", listTenants)
	r.With(mustAuth).Post("/api/tenants", createTenant)
	r.Get("/api/tokens", listTokens)
	r.With(mustAuth).Post("/api/tokens", createToken)
	r.Get("/ui/devices", uiDevices)
	r.Get("/ui/rollouts", uiRollouts)
	r.Get("/ui/system", uiSystem)
	// serve policies UI page
	r.Get("/ui/policies", uiPolicies)
	// serve tenants UI page
	r.Get("/ui/tenants", uiTenants)

	log.Printf("xdp47-control listening on %s", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
