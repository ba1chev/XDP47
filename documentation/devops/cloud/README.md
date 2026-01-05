# Public Cloud Usage

## Registry (GHCR)
- Images are pushed to GitHub Container Registry (cloud registry) on `main`.
- Reference images as `ghcr.io/<your-org>/xdp47-{control|agent|demoapp}:<tag>`.
- Auth: use `GITHUB_TOKEN` (Actions) or `GHCR_TOKEN` (Jenkins/locally via `docker login ghcr.io`).

## Managed Kubernetes
- Deploy Helm chart to managed clusters (EKS/AKS/GKE or any kubeconfig) using the same `helm upgrade --install` command as in `documentation/devops/deploy/README.md`.
- Provide cloud load balancer ingress via values: set `control.ingress.enabled=true`, `className`, `hosts`, and TLS settings.

## Managed Postgres
- Point `control.env.dbURL` to a cloud Postgres endpoint (RDS/Cloud SQL/Azure DB) with proper SSL parameters.
- Ensure network access (SG/VNet rules) from control pods to the DB endpoint.

## Secrets
- Store credentials (DB URL, agent token) in cloud secret managers or K8s secrets; Helm values can be templated to pull from secrets.

## Artifact hosting
- Artifacts are referenced by URI; for cloud setups host artifacts in object storage (e.g., S3/GCS/Azure Blob) and set public/authorized access accordingly.
