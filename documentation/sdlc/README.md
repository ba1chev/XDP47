# SDLC in XDP47

## Plan & Requirements
- Multi-tenant rollout control plane + agents; REST + UI; Postgres persistence; Helm/Docker deployment.
- Requirements tracked via issues/PRs; feature branches implement scope.

## Design
- Domain-driven layers: `internal/domain` (models/interfaces), `internal/services` (use cases), adapters (HTTP handlers, pgstore/memory), scheduler, agent.
- Deployment design: containerized micro-binaries (control/agent/demoapp), Helm chart for K8s.

## Implement
- Go 1.23; code organized per component (cmd/internal/pkg).
- Coding standards enforced via gofmt, golangci-lint; security via gosec/Trivy.

## Verify
- Unit tests for services/scheduler/agent; migration test for DB.
- Shell smoke tests for API flows.
- CI enforces fmt/lint/test/SAST/image build+scan.

## Release
- Images pushed to GHCR on `main`; tags `vX.Y.Z` from `main` recommended.
- Helm deploy pipeline (Jenkins) upgrades cluster.

## Operate & Improve
- Observability via `/api/system` and UI; agents heartbeat with metrics.
- Backlog for improvements tracked in repo issues/PRs; continuous delivery via pipelines. 
