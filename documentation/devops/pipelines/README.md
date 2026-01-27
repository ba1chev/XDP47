# CI/CD Pipelines

## GitHub Actions (`.github/workflows/ci.yml`)
- Triggers: PRs and pushes to `main`.
- Stages: gofmt → golangci-lint → go test → gosec (G404 excluded) → DB migrations check (Postgres service) → build 3 Docker images → Trivy scan (CRITICAL) → push images on `main`.
- Services: Postgres 16 for migration test (env `TEST_PG_URL`).
- Key env: `GO_VERSION`, `WORKDIR=source`.
- Outputs: images tagged `ghcr.io/<repo-lc>/xdp47-{control|agent|demoapp}:<sha>`; pushed on `main`.
- Secrets: uses default `GITHUB_TOKEN` for GHCR login in build job.
- Deploy job: runs only on `main`; requires kubeconfig secret `KUBECONFIG_B64` (base64 kubeconfig). If not set, deploy is skipped gracefully. Runner must reach the cluster API (self-hosted if using local minikube). Targets namespace `xdp47-prod` with `values-prod.yaml` and expects `XDP47_DB_URL` + `XDP47_AGENT_TOKEN` secrets.

## Jenkinsfile
- Stages: gofmt/lint/test → gosec → build images → Trivy scan (CRITICAL/HIGH) → push images on `main` (optional GHCR creds) → Helm deploy to K8s (`deploy/helm/xdp47`).
- Env: `GO_VERSION=1.23`, `WORKDIR=source`, `IMAGE_REPO`.
- Secrets: `GHCR_TOKEN`/`GHCR_USERNAME` optional for push.
- Deploy: `helm upgrade --install xdp47-prod ...` to namespace `xdp47-prod`, waits 5m. Uses `values-prod.yaml`; supply `XDP47_DB_URL` and `XDP47_AGENT_TOKEN` envs for prod.

## GitHub Actions (manual CD: `.github/workflows/cd.yml`)
- Trigger: `workflow_dispatch` with image tag input.
- Requires secrets: `KUBECONFIG_B64`, `XDP47_DB_URL`, `XDP47_AGENT_TOKEN`.
- Targets: `xdp47-prod` namespace, `values-prod.yaml`.

## Local runs
- Quick checks: `cd source && gofmt -l .` and `GOCACHE=$PWD/.gocache go test ./...`.
- Migration test locally (requires Postgres): `TEST_PG_URL=postgres://... go test ./internal/db -run TestMigrationsApply -count=1`.
- Lint: `golangci-lint run ./...` (if installed).
- SAST: `gosec -exclude=G404 ./...`.
- Image build: `docker build -f docker/control/Dockerfile -t xdp47-control:dev source` (repeat for agent/app).
- Smoke tests (requires running control): `cd source/tests && TOKEN=devtoken123 ./smoke_all.sh`.
