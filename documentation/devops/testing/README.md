# Testing

## Unit tests (Go)
- Run all: `cd source && GOCACHE=$PWD/.gocache go test ./...`
- Services: coverage for device/rollout/policy/artifact/token/tenant, scheduler, agent.
- Scheduler: `go test ./internal/scheduler`
- Agent: `go test ./internal/agent`

## Migration check (Postgres)
- Test uses `TEST_PG_URL` (defaults to `postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable`), skips if unreachable.
- Run: `cd source && TEST_PG_URL=postgres://... go test ./internal/db -run TestMigrationsApply -count=1`
- CI spins up Postgres service and runs this test.

## Lint & SAST
- `gofmt -l .`
- `golangci-lint run ./...` (if installed)
- `gosec -exclude=G404 ./...`

## Smoke/API tests (shell)
- Location: `source/tests/*.sh`
- Run all (requires control plane running on :8080): `cd source/tests && BASE_URL=http://localhost:8080 TOKEN=devtoken123 ./smoke_all.sh`
- Includes health, claim/heartbeat, artifacts, policies, rollouts (happy/no-match/mixed), auth negative, tenants/tokens, list views.
