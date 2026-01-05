# CI/CD Pipelines

## GitHub Actions (`.github/workflows/ci.yml`)
- Triggers: PRs and pushes to `main`.
- Stages: gofmt → golangci-lint → go test → gosec (G404 excluded) → migrations check (Postgres service) → build 3 Docker images → Trivy scan (CRITICAL) → push images on `main`.
- Services: Postgres 16 for migration test (env `TEST_PG_URL`).
- Key env: `GO_VERSION`, `WORKDIR=source`.

## Jenkinsfile
- Stages: gofmt/lint/test → gosec → build images → Trivy scan → push images on `main` (optional GHCR creds) → Helm deploy to K8s (`deploy/helm/xdp47`).
- Env: `GO_VERSION=1.23`, `WORKDIR=source`, `IMAGE_REPO`.

## Local runs
- Quick checks: `cd source && gofmt -l .` and `GOCACHE=$PWD/.gocache go test ./...`.
- Migration test locally (requires Postgres): `TEST_PG_URL=postgres://... go test ./internal/db -run TestMigrationsApply -count=1`.
- Lint: `golangci-lint run ./...` (if installed).
- SAST: `gosec -exclude=G404 ./...`.
- Image build: `docker build -f docker/control/Dockerfile -t xdp47-control:dev source` (repeat for agent/app).
