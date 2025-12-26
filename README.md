# XDP47 — Edge Rollout Orchestrator

Lightweight control plane + agents for staged updates on edge devices. Demo stack includes 5 agents and 5 demo apps; rollouts change the desired version, agents download the artifact, verify SHA, and “apply” it locally.

## How it works
- Control plane (Go/Chi + Postgres) hosts REST + UI, tracks devices, artifacts, policies, tokens, rollouts.
- Agent (Go) claims a device, sends heartbeats, checks desired version, downloads artifact from `artifact.uri`, verifies SHA256, writes it to shared state; the co-located demo app reads that version for metrics.
- Rollout = selector + channel + artifact + waves; scheduler marks target devices, agents pull/apply.
- Auth: bearer token (`XDP47_AGENT_TOKEN` or per-tenant token with scopes).

## Quick start (dev/demo)
```bash
docker compose -f source/docker/docker-compose.dev.yml build --no-cache
docker compose -f source/docker/docker-compose.dev.yml down
docker compose -f source/docker/docker-compose.dev.yml up -d
```
Starts control + db + 5 agents + 5 demo apps. UI: http://127.0.0.1:8080/ui/devices and /ui/rollouts.

## Workflow
1) Create artifact (UI or POST /api/artifacts) with URI/SHA.  
2) Optional policy (require_ok, grace, ratio, skip_offline).  
3) Create rollout (tenant, label selector, channel, waves, artifact_id, policy_id).  
4) Start rollout: scheduler waves through devices; agents pull artifact and apply.  
5) Observe status/runs in UI or `/api/rollouts/{id}/runs`.

## CI/CD
- GitHub Actions: gofmt/lint/test/gosec, build + Trivy scan, push (control/agent/demoapp) to GHCR on `main`.
- Jenkinsfile: same build/scan/push; Helm deploy hook (demo app not part of chart by default).

## Kubernetes (Helm)
Chart: `deploy/helm/xdp47`. Control + Agent; optional demo app sidecar (`demoApp.enabled=true`, `agent.env.metricsURL=http://127.0.0.1:9090/metrics`). Example:
```bash
helm upgrade --install xdp47 source/deploy/helm/xdp47 \
  --set control.image=ghcr.io/your-org/xdp47-control:TAG \
  --set agent.image=ghcr.io/your-org/xdp47-agent:TAG \
  --set control.env.dbURL=postgres://... \
  --set control.env.agentToken=devtoken123 \
  --set agent.env.agentToken=devtoken123
```

## Config (essentials)
- Control: `XDP47_DB_URL`, `XDP47_AGENT_TOKEN`, `XDP47_SCHED_*` (interval/grace/require_ok/skip_offline).  
- Agent: `XDP47_CONTROL_URL`, `XDP47_TENANT`, `XDP47_DEVICE_LABELS`, `XDP47_AGENT_TOKEN`, `XDP47_METRICS_URL` (if demo app), `XDP47_STATE_DIR`.

## API (short)
- Public GET: `/api/devices`, `/api/rollouts`, `/api/rollouts/{id}/runs`, `/api/artifacts`, `/api/policies`, `/api/tenants`, `/api/tokens`, `/healthz`.
- Auth POST: `/api/devices/claim`, `/api/devices/{id}/heartbeat`, `/api/rollouts` + `:start|:retry|:abort`, `/api/artifacts`, `/api/policies`, `/api/tenants`, `/api/tokens`.

## Demo metrics
Demo app listens on `:9090/metrics`, returns cpu/mem/status based on `applied_version` in the shared volume. Agent forwards these in heartbeat.
