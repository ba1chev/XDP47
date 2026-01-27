# Deployment notes

## GitHub Actions CI/CD (proposed)
- Runs gofmt, golangci-lint, go test, gosec
- Builds control/agent images, scans with Trivy, pushes to GHCR on main
- Workflow location: `.github/workflows/ci.yml`
- gosec excludes G404 (non-crypto rand) by config; for real randomness replace with crypto/rand
- CD workflow (helm upgrade/install) with kubeconfig secret: `.github/workflows/cd.yml`
- Jenkins alternative pipeline provided in `Jenkinsfile` (stages: lint/test, SAST, build, scan, push, deploy). Demo app image is built/scanned/pushed as `${IMAGE_REPO}-demoapp`; Helm chart does not deploy it (used only for local demos).

## Helm chart
- Chart path: `source/deploy/helm/xdp47`
- Components: control Deployment/Service, optional agent Deployment, optional Ingress, optional Postgres (enabled by default in values)
- Demo app sidecar (demoApp.enabled) can be added to the agent pod for demo metrics; defaults to disabled.
- Configure values (examples):
  - `control.env.dbURL=postgres://user:pass@host:5432/db?sslmode=disable`
  - `control.env.agentToken=...`
  - `agent.env.controlURL=http://xdp47-control:8080`
  - `agent.env.tenant=demo-tenant`
  - `agent.env.deviceLabels=store=demo,role=kiosk`

Install:
```sh
helm upgrade --install xdp47 source/deploy/helm/xdp47 \
  --set control.image=ghcr.io/your-org/xdp47-control:TAG \
  --set agent.image=ghcr.io/your-org/xdp47-agent:TAG \
  --set agent.replicaCount=5 \
  --set control.env.dbURL=... \
  --set control.env.agentToken=... \
  --set agent.env.agentToken=...
```
Notes:
- If `postgres.enabled=true` (default), DSN is auto-wired to the in-cluster Postgres service. Override `control.env.dbURL` to use an external DB.

## Argo CD (GitOps, optional)
- Manifests: `source/deploy/argocd/`
- Env values: `source/deploy/helm/xdp47/values-dev.yaml` and `values-prod.yaml`
- Set `spec.source.repoURL` in the Argo Applications to your repo URL.
- Suggested split: Argo manages `xdp47-dev`, CI deploys `xdp47-prod`.

## Minikube quickstart (local demo)
If you want a local cluster without managed K8s:
```sh
minikube start --cpus=4 --memory=6g
# build images inside minikube's Docker daemon
eval $(minikube docker-env)
docker build -f source/docker/control/Dockerfile -t xdp47-control:dev source
docker build -f source/docker/agent/Dockerfile   -t xdp47-agent:dev source

# helm install (in-memory mode: no DB URL; or point to external Postgres)
helm upgrade --install xdp47 source/deploy/helm/xdp47 \
  --set control.image=xdp47-control:dev \
  --set agent.image=xdp47-agent:dev \
  --set agent.replicaCount=5 \
  --set control.env.agentToken=devtoken123 \
  --set agent.env.agentToken=devtoken123 \
  --set agent.env.controlURL=http://xdp47-xdp47-control:8080

# access UI (no ingress)
kubectl port-forward svc/xdp47-xdp47-control 8080:8080
```
Notes:
- If you need Postgres locally, deploy your own (e.g., bitnami/postgresql) and set `control.env.dbURL`.
- Enable ingress with `minikube addons enable ingress` and set `control.ingress.enabled=true` if you prefer Ingress over port-forward.

## Cleanup (minikube)
After testing, clean up resources:
```sh
# detach Docker from minikube
eval $(minikube docker-env -u)

# remove release and PVCs (or delete namespace)
helm uninstall xdp47
kubectl delete pvc -l app=xdp47
# optional: kubectl delete ns xdp47

# stop or delete cluster
minikube stop
minikube delete

# remove images inside minikube (optional)
eval $(minikube docker-env)
docker rmi xdp47-control:dev xdp47-agent:dev || true
eval $(minikube docker-env -u)
```

## Terraform (Kubernetes namespace)
Path: `source/deploy/terraform`
Creates a namespace for xdp47 (can extend with secrets/ingress later).
Usage:
```sh
cd source/deploy/terraform
terraform init
terraform apply -var="namespace=xdp47" -var="kubeconfig=~/.kube/config"
```

## Database migrations
Run control with `XDP47_DB_URL` set; it auto-migrates on startup. For stricter pipelines, add a Job that starts the binary with `MIGRATE_ONLY=true` (not implemented yet) or run `go test` with DB set in CI against a temp Postgres.
