# Argo CD (GitOps)

This project can be managed by Argo CD using the Helm chart in `source/deploy/helm/xdp47`.
We keep the existing CI deploy logic; Argo CD is an optional GitOps layer (recommended for dev).

## Files
- Argo CD manifests: `source/deploy/argocd/`
  - `project.yaml` (AppProject)
  - `app-dev.yaml` (dev Application)
  - `app-prod.yaml` (prod Application)
- Helm values overrides:
  - `source/deploy/helm/xdp47/values-dev.yaml`
  - `source/deploy/helm/xdp47/values-prod.yaml`

## Install Argo CD on minikube
```sh
minikube start
kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
kubectl -n argocd rollout status deploy/argocd-server --timeout=180s
```

### Access UI (local)
```sh
kubectl -n argocd port-forward svc/argocd-server 8081:443
```
Then open `https://localhost:8081` and get the initial admin password:
```sh
kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath="{.data.password}" | base64 -d
```

## Apply GitOps apps (dev/prod)
```sh
kubectl apply -f source/deploy/argocd/project.yaml
kubectl apply -f source/deploy/argocd/app-dev.yaml
kubectl apply -f source/deploy/argocd/app-prod.yaml
```

## CI deploy coexistence
- CI deploy (GitHub Actions/Jenkins) can keep running as-is.
- Recommended: let Argo CD manage `xdp47-dev` and keep CI deploy for `xdp47-prod`.
- If Argo CD manages an env, avoid CI deploying into the same namespace unless values match, or Argo will report drift.
