# Deployment & Operations

## Images
- Control plane: `xdp47-control`
- Agent: `xdp47-agent`
- Demo app: `xdp47-demoapp`
- Published to GHCR on `main` via CI (or Jenkins) with tags `ghcr.io/<org-or-user-lc>/xdp47-{control|agent|demoapp}:<sha>`; use release tags for prod. Authenticate with `GITHUB_TOKEN` (Actions) or `GHCR_TOKEN` (Jenkins/local).

## Local/dev stack (Docker Compose)
- File: `source/docker/docker-compose.dev.yml`
- Services: Postgres 16, control, 5 agents, 5 demo apps; shared volumes for agent state and app metrics.
- Commands (from repo root):
  - Build: `docker compose -f source/docker/docker-compose.dev.yml build --no-cache`
  - Up: `docker compose -f source/docker/docker-compose.dev.yml up -d`
  - Down: `docker compose -f source/docker/docker-compose.dev.yml down`
  - Logs: `docker compose -f source/docker/docker-compose.dev.yml logs -f control` (or agentX/appX)
- UI: http://127.0.0.1:8080/ui/devices, /ui/rollouts, /ui/policies, /ui/tenants, /ui/artifacts.
- Dev token: `devtoken123` (bypasses scopes).

## Kubernetes (Helm)
- Chart: `source/deploy/helm/xdp47`
- Basic install (adjust images/tokens/DB):
  ```sh
  helm upgrade --install xdp47 source/deploy/helm/xdp47 \
    --namespace xdp47 --create-namespace --wait --timeout 5m \
    --set control.image=ghcr.io/your-org/xdp47-control:TAG \
    --set agent.image=ghcr.io/your-org/xdp47-agent:TAG \
    --set control.env.dbURL=postgres://user:pass@host:5432/db?sslmode=disable \
    --set control.env.agentToken=devtoken123 \
    --set agent.env.agentToken=devtoken123
  ```
- Optional demo app sidecar:
  ```sh
  --set demoApp.enabled=true \
  --set agent.env.metricsURL=http://127.0.0.1:9090/metrics
  ```
- Ingress: configure in `values.yaml` (`control.ingress.enabled`, class, hosts, tls).
- Postgres: use in-cluster by default (`postgres.enabled=true`) or provide external DSN via `control.env.dbURL`.
- Scaling: adjust `control.replicaCount` and `agent.replicaCount`; agents are stateless, control depends on Postgres.
- CI deploy: GitHub Actions deploys only on `main` and only if `KUBECONFIG_B64` secret is set (base64 kubeconfig). If absent, deploy is skipped. For local minikube, use a self-hosted runner with network access to the cluster, set `KUBECONFIG_B64` from your kubeconfig (base64), and the deploy job will run Helm.

## Argo CD (dev/prod)
- Argo CD manifests live in `source/deploy/argocd/`.
- Helm values overrides for environments:
  - Dev: `source/deploy/helm/xdp47/values-dev.yaml`
  - Prod: `source/deploy/helm/xdp47/values-prod.yaml`
- Set `spec.source.repoURL` in the Argo Applications to your repo URL.
- Recommendation: Argo manages `xdp47-dev` while CI deploys `xdp47-prod` to avoid drift.

## Environment variables (control)
- `XDP47_DB_URL` (required for DB mode), `XDP47_AGENT_TOKEN`, `XDP47_LISTEN_ADDR`
- Scheduler knobs: `XDP47_SCHED_INTERVAL`, `XDP47_SCHED_GRACE`, `XDP47_SCHED_REQUIRE_OK`, `XDP47_SCHED_SKIP_OFFLINE`

## Environment variables (agent)
- `XDP47_CONTROL_URL`, `XDP47_TENANT`, `XDP47_DEVICE_LABELS`, `XDP47_AGENT_TOKEN`, `XDP47_METRICS_URL`, `XDP47_STATE_DIR`, `XDP47_DEVICE_ID` (optional override)

## Systemd packaging (optional)
- Units in `source/packaging/systemd/` for control and agent; install binaries to `/usr/local/bin` and enable services with appropriate env files.
