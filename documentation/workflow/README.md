# Workflow & Branching

## Branching strategy
- Work happens on feature branches named `feature/<short-desc>` (or `bugfix/...`, `chore/...`).
- `main` is protected: no direct pushes; merge via PR only after green CI and at least one approval.
- Rebase/squash is preferred to keep history clean; avoid merge commits from stale branches.

## Pull requests
- Open a PR targeting `main`; include a brief summary and any testing notes.
- CI (`ci.yml`) must pass: gofmt, golangci-lint, go test, gosec, Trivy builds, migration check.
- Address review comments; squash if needed before merge.
- PR template: `.github/PULL_REQUEST_TEMPLATE.md` guides summary, testing checklist, deployment notes.

## Releases/Tags
- Tag releases from `main` as `vX.Y.Z` after CI is green. Tags feed image naming and can trigger publish steps.
- Images are pushed to GHCR on `main`; Helm values can pin specific tags.

## Hotfixes
- For urgent fixes, branch from the current `main` (or the release tag), run CI, and merge via PR.

## Issues
- Templates live in `.github/ISSUE_TEMPLATE/`: `bug_report.md` and `feature_request.md`.
- Use the appropriate template to capture repro steps, impact, or desired outcome; blank issues are disabled by config.
