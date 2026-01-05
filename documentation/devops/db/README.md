# Database Changes

## Schema & Tables
- Devices, rollouts (+runs), artifacts, policies, tenants, api_tokens. Defined in `internal/db/*.go`.
- Rollout policies influence scheduler; rollouts may reference policy_id.

## Migrations
- Programmatic migrations: `Migrate`, `MigrateArtifacts`, `MigratePolicies`, `MigrateTenants`, `MigrateRollouts`, `MigrateScheduler`.
- Integration test: `TestMigrationsApply` (uses `TEST_PG_URL`, skips if DB unavailable); CI spins up Postgres service and runs it.

## Local testing
```sh
cd source
TEST_PG_URL=postgres://user:pass@host:5432/db?sslmode=disable go test ./internal/db -run TestMigrationsApply -count=1
```

## Runtime config
- Control plane uses `XDP47_DB_URL`; if empty, runs in memory (no migrations).
- For Kubernetes, set `control.env.dbURL` in Helm values or provide external Postgres DSN.

## Change process
- Add/alter schema in migration functions; keep backward-compatible defaults.
- Update domain/pgstore adapters if adding columns.
- Add/extend tests covering new schema behavior where possible.
