# CI/CD plan

Approved 2026-12-22 (DLV-1 to DLV-7). Architecture: ARC-11 to ARC-14 ([ADR-007](../03-architecture/adr/ADR-007-local-deployment.md), [ADR-008](../03-architecture/adr/ADR-008-ci-cd-and-observability.md)). Test placement: [test-strategy.md](../06-testing/test-strategy.md).

## Merge and commit rules (DLV-1)
- **Squash merge only**; the squash commit message is the pull request title.
- `pr-title` check: the PR title must be a Conventional Commit (`amannn/action-semantic-pull-request`).
- `commits` check: every commit in the PR is validated with commitlint (TRN-8).

## Agent identity (DLV-4)
Setup steps: [agent-github-app.md](agent-github-app.md). Agents act through a **GitHub App** (`todo-agents[bot]`) installed on this repository only, using 1-hour installation tokens. The private key is stored outside the repository and never committed.

| Permission | Level |
|------------|-------|
| Contents, Pull requests, Issues, Workflows | Read and write |
| Checks, Actions, Metadata | Read |
| Administration, Secrets, Packages | None |

- Human approval is enforced by the ruleset: App-authored PRs need 1 approval, which only the user can give; the App is not on the bypass list.
- Agents receive only the App token (`GH_TOKEN`). Project Claude Code permission rules deny `gh pr review`, `gh pr merge` and the equivalent API calls for all agents.
- A PR opened by mistake with the user's own account cannot be merged (no self-approval), so that mistake fails safe.

## Branch protection on `main` (DLV-2)
A ruleset applied in two steps. A check becomes required only after it has passed on `main` once. Required workflows use no path filters, so every check runs on every PR and none stays pending.

| Setting | Value |
|---------|-------|
| Pull request required | Yes; no direct pushes (documentation included) |
| Approvals | 1; stale approvals dismissed on new pushes; conversations resolved |
| Branch up to date | Required |
| History | Linear (squash only); force pushes and deletion blocked |
| Bypass | None, including administrators |

| Check | Issue | Required from |
|-------|-------|---------------|
| `pr-title`, `commits`, `quality` | CI-1 | M0 (CI-11a) |
| `secret-scan` | CI-12 | M0 (CI-11a) |
| `test` | CI-2 | M0 (CI-11a) |
| `coverage` | CI-3 | M0 (CI-11a) |
| `build` | CI-4 | M0 (CI-11a) |
| `deploy-k3d` | CI-6 | M0 (CI-11a) |
| `e2e-k3d` | CI-7 | M1 (CI-11b) |
| `k6-smoke` | CI-8 | M1 (CI-11b) |

Not required: GHCR publish (runs after merge) and the load workflow (nightly or manual). Before CI-11a lands, the first M0 PRs are reviewed and merged by the user without GitHub enforcement.

## Coverage gate timing (DLV-3)
Clarifies TST-4. In M0 the `coverage` job reports only. The 80% gate on service and domain packages becomes mandatory **per service** from the first PR that adds that service's service or domain code (Auth in M1; TODO in its first milestone), under the same job name, and is never turned off afterwards.

## Runners (DLV-5)
GitHub-hosted `ubuntu-latest` (Docker preinstalled; Testcontainers starts Valkey; k3d installed by script; k6 via `grafana/setup-k6-action`). Nightly load results on shared runners are trend indicators; the report's numbers come from the manual release run (TST-3).

## `make reset` safeguards (DLV-6)
Clarifies TST-6:
- refuses unless the current Kubernetes context is `k3d-todo-local`;
- asks the user to type the cluster name (`FORCE=1` skips it for scripts);
- first backs up both SQLite files and the Valkey data to `backups/<time>/` (gitignored, last 5 kept); `make restore` puts a set back;
- deletes only the cluster's own data volumes;
- never used by CI (CI always uses a fresh cluster).

## Issues and milestones (DLV-7)

| # | Issue | Milestone | Depends on |
|---|-------|-----------|------------|
| CI-0 (#1) | GitHub App for agents, token script, deny rules (user approves creating the App) | M0, first | — |
| CI-1 (#2) | Pipeline skeleton: build, vet, golangci-lint, OpenAPI lint, `pr-title`, `commits` | M0 | CI-0, repository scaffold |
| CI-2 (#3) | `test` job: `-race`, SQLite, Valkey via Testcontainers | M0 | CI-1 |
| CI-3 (#4) | `coverage` job (report, then per-service gate) | M0 → M1 | CI-2 |
| CI-4 (#5) | Dockerfiles (Auth, TODO, Swagger UI; multi-stage, non-root); `build` job | M0 | CI-1 |
| CI-5 (#6) | Kustomize manifests; `make up` / `down` / `reset` / `restore` | M0 | CI-4 |
| CI-6 (#7) | `deploy-k3d` job: temporary cluster, `/readyz` and ingress checks | M0 | CI-4, CI-5 |
| CI-9 (#8) | Publish images to GHCR on merge (built-in token) | M0 | CI-4 |
| CI-12 (#9) | `secret-scan` with gitleaks | M0 | CI-1 |
| CI-11a (#10) | Ruleset with M0 checks (user approves applying it) | M0, last | CI-0, 1, 2, 3, 4, 6, 12 green on `main` |
| CI-7 (#11) | `e2e-k3d` Gherkin job with contract validation and `@US-` report | M1 | CI-6, Gherkin test setup, first Accounts feature |
| CI-8 (#12) | `k6-smoke` on every PR | M1 | CI-6 |
| CI-11b (#13) | Add `e2e-k3d` and `k6-smoke` to required checks (user approves) | M1, last | CI-7, CI-8 green on `main` |
| CI-10 (#14) | Load workflow: scenarios 2, 3, 6 nightly or on demand; 4, 5, 7 manual; fresh cluster; results kept | Before release | CI-8, seed scripts |
