# Docker

## Images and Dockerfiles
- Control: `source/docker/control/Dockerfile` (Go build → Ubuntu runtime, embeds static assets).
- Agent: `source/docker/agent/Dockerfile` (Go build → Ubuntu runtime, state dir `/var/lib/xdp47`).
- Demo app: `source/docker/app/Dockerfile` (Go build → Alpine runtime).

## Build locally
```sh
cd source
docker build -f docker/control/Dockerfile -t xdp47-control:dev .
docker build -f docker/agent/Dockerfile   -t xdp47-agent:dev   .
docker build -f docker/app/Dockerfile     -t xdp47-demoapp:dev .
```

## Compose stack
- File: `source/docker/docker-compose.dev.yml`; runs Postgres, control, 5 agents, 5 demo apps with shared volumes.
- Usage: see `documentation/devops/deploy/README.md` for commands.

## Registry (GHCR)
- CI/ Jenkins builds and pushes images to `ghcr.io/<repo-lc>/xdp47-{control|agent|demoapp}:<sha|tag>`.
- Authenticate with `GITHUB_TOKEN` (Actions) or `GHCR_TOKEN` (Jenkins) before push.
