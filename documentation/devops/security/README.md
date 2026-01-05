# Security & Scanning

## SAST (gosec)
- Run via CI (GitHub Actions and Jenkins) with `G404` excluded (intentional math/rand use in demo paths).
- Local: `cd source && gosec -exclude=G404 ./...`.
- Findings: fix or justify; if suppressing, add clear comments or exclusions.

## Image scanning (Trivy)
- CI builds control/agent/demoapp images and scans them for CRITICAL (GH Actions) or CRITICAL/HIGH (Jenkins).
- Local: `trivy image xdp47-control:dev` (or agent/demoapp tags).

## Dependencies
- Go modules are vendored via `go mod download`; keep `go.mod` tidy and update regularly.

## Auth & tokens
- Control plane supports scoped API tokens; dev token bypasses scopes. Avoid committing real tokens; use `XDP47_AGENT_TOKEN` envs/Secrets in pipelines.

## Secrets management
- CI: use GitHub Actions secrets / Jenkins credentials for GHCR tokens, DB URLs, agent tokens.
- K8s: set sensitive values via Helm `--set control.env.dbURL=... --set control.env.agentToken=...` or use sealed secrets/externally mounted configmaps/secrets.
- Do not commit `.env` files with real credentials; use examples and docs instead.

## Transport
- HTTP endpoints default to plain HTTP; when exposed publicly use ingress/TLS termination at the edge (configure in Helm chart values).

## Data validation
- API tokens and write operations require scopes or dev token; handlers enforce method/route scopes. Keep dev token only for non-prod. tightened with scoped tokens for production. 
