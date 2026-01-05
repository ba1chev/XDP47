package db

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestMigrationsApply spins up against a real Postgres instance (provided via
// TEST_PG_URL) and ensures all migration functions succeed.
func TestMigrationsApply(t *testing.T) {
	url := os.Getenv("TEST_PG_URL")
	if url == "" {
		url = "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
	}

	ctx := context.Background()
	var store *Store
	var err error
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		store, err = Connect(ctx, url)
		if err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		t.Skipf("skipping migrations check (db unavailable): %v", err)
	}
	defer store.Close()

	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("migrate devices: %v", err)
	}
	if err := store.MigrateArtifacts(ctx); err != nil {
		t.Fatalf("migrate artifacts: %v", err)
	}
	if err := store.MigratePolicies(ctx); err != nil {
		t.Fatalf("migrate policies: %v", err)
	}
	if err := store.MigrateTenants(ctx); err != nil {
		t.Fatalf("migrate tenants: %v", err)
	}
	if err := store.MigrateRollouts(ctx); err != nil {
		t.Fatalf("migrate rollouts: %v", err)
	}
	if err := store.MigrateScheduler(ctx); err != nil {
		t.Fatalf("migrate scheduler: %v", err)
	}

	// Simple sanity check that a query against a migrated table works.
	if _, err := store.pool.Exec(ctx, `SELECT 1 FROM devices LIMIT 1;`); err != nil {
		t.Fatalf("select after migrations: %v", err)
	}
}
