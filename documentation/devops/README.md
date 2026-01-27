# DevOps Guide

A single entry point for CI/CD, security, delivery, and day-to-day ops around XDP47.

## Visual flow

![DevOps Flow](../diagrams/devops_flow/devops_flow.png)

The diagram shows the end-to-end delivery: development → GitHub Actions/Jenkins → GHCR → Helm deploy into Kubernetes namespace `xdp47`, plus local docker-compose and Terraform for namespace prep.

## What lives here

- `workflow/` — branching model, PR/review expectations, release tagging.
- `pipelines/` — CI/CD stages, required env/secrets, how to run locally.
- `security/` — SAST and Trivy setup, handling findings.
- `deploy/` — local Docker Compose, Helm steps, value examples.
- `testing/` — unit tests, migration checks, API smoke scripts.
- `sdlc/` — SDLC guidance for the team.
- `docker/` — Dockerfiles, build/push flow, compose details.
- `db/` — schema/migrations and how to validate DB changes.
- `cloud/` — GHCR usage and cloud K8s/Postgres pointers.
- `argocd/` — GitOps setup for dev/prod environments (Argo CD Applications/Project).

## How to use it

- Need CI status or stage details? Open `pipelines/README.md`.
- Shipping to a cluster? Follow `deploy/README.md` and align values with the diagram (branch=main, GHCR tags, kubeconfig secret).
- Running locally? Start with `docker/README.md` for compose and `testing/README.md` for quick checks.
