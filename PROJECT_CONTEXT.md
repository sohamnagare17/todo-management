# Project Context

> Entry point for anyone (human or Claude) picking up this project. Keep it short; details live in the linked documents.

## Product overview
An **API-only task management backend in Go** for **individuals and teams**. It solves four problems: forgetting things, unclear ownership, lack of visibility, and scattered context. It is designed as a real product at moderate scale, and to demonstrate real-world backend engineering beyond CRUD.

- Vision: [docs/01-product/product-vision.md](docs/01-product/product-vision.md)
- Approved V1 scope, V2 backlog, non-goals: [docs/01-product/product-scope.md](docs/01-product/product-scope.md)
- Workspaces, roles, permission matrix: [docs/01-product/roles-and-permissions.md](docs/01-product/roles-and-permissions.md)
- Terminology: [docs/01-product/glossary.md](docs/01-product/glossary.md)
- All decisions and their status: [DECISION_LOG.md](DECISION_LOG.md)
- Detailed progress and open questions: [PROGRESS.md](PROGRESS.md)

## Phases
| # | Phase | Status |
|---|-------|--------|
| 1 | Product Discovery | ✅ Complete. V1 scope approved 2026-12-21 |
| 2 | Documentation Foundation | 🔄 Documents approved 2026-12-21; Git and GitHub setup pending |
| 3 | Feature Definition & Functional Requirements | ⏳ Not started (`docs/02-requirements/`) |
| 4+ | Architecture, API design, database design, testing, delivery plan, then implementation | ⏳ Not started. Order to be confirmed |

## Key constraints
- Language: **Go**. Product: **API only** (no UI) (SC-1 / N1).
- Planning before implementation: no code until the planning phases are approved.
- Decisions follow Proposed → Approved only with the user's explicit approval.
- No Git or GitHub actions without the user's explicit approval.

## Pending work
- GitHub setup (PROGRESS.md workflow, steps 6–7). Local repository on branch `main` with the first commit.
- Unresolved details found while documenting (listed in [PROGRESS.md](PROGRESS.md#unresolved-questions)).

## Exact next action
**Git setup, step 6:** with the user's approval, create the GitHub repository (name and visibility chosen by the user), then continue the workflow in [PROGRESS.md](PROGRESS.md#proposed-gitgithub-workflow) (GIT-1), with approval at each step. After Git setup: start Phase 3, Feature Definition & Functional Requirements.
