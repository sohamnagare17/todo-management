# Project Context

> Entry point for anyone (human or Claude) picking up this project. Keep it short; details live in the linked documents.

## Product overview
An **API-only task management backend in Go** for **individuals and teams**. It solves four problems: forgetting things, unclear ownership, lack of visibility, and scattered context. It is designed as a real product at moderate scale, and to demonstrate real-world backend engineering beyond CRUD.

- Vision: [docs/01-product/product-vision.md](docs/01-product/product-vision.md)
- Approved V1 scope, V2 backlog, non-goals: [docs/01-product/product-scope.md](docs/01-product/product-scope.md)
- Workspaces, roles, permission matrix: [docs/01-product/roles-and-permissions.md](docs/01-product/roles-and-permissions.md)
- Terminology: [docs/01-product/glossary.md](docs/01-product/glossary.md)
- Functional requirements (FR-xxx): [docs/02-requirements/functional-requirements.md](docs/02-requirements/functional-requirements.md)
- Non-functional requirements (NFR-xxx): [docs/02-requirements/non-functional-requirements.md](docs/02-requirements/non-functional-requirements.md)
- User stories (US-xxx) and traceability matrix: [docs/02-requirements/user-stories.md](docs/02-requirements/user-stories.md)
- Architecture overview and ADRs: [docs/03-architecture/architecture-overview.md](docs/03-architecture/architecture-overview.md)
- All decisions and their status: [DECISION_LOG.md](DECISION_LOG.md)
- Detailed progress and open questions: [PROGRESS.md](PROGRESS.md)

## Phases
| # | Phase | Status |
|---|-------|--------|
| 1 | Product Discovery | ✅ Complete. V1 scope approved 2026-12-21 |
| 2 | Documentation Foundation | ✅ Complete (2026-12-21). Repository: https://github.com/sohamnagare17/todo-management |
| 3 | Feature Definition & Functional Requirements | ✅ Complete (2026-12-22): 73 FRs, NFRs, 77 user stories |
| 3.5 | Requirements Reconciliation (engineering & delivery) | ✅ Complete (2026-12-22): TRN-1 to TRN-11; full V1 kept (TRN-11) |
| 4 | Architecture | ✅ Complete (2026-12-22): ARC-1 to ARC-14, 8 ADRs |
| 5 | API design | ✅ Complete: API-1 to API-20; `api/auth.yaml`, `api/todo.yaml`, [docs/04-api-design/](docs/04-api-design/api-conventions.md) |
| 6 | Database design | ✅ Complete: DBD-1 to DBD-15; pushed e4cc8b7; [docs/05-database-design/](docs/05-database-design/todo-schema.md) |
| 7 | Testing strategy | ✅ Complete: TST-1 to TST-10; [docs/06-testing/test-strategy.md](docs/06-testing/test-strategy.md) |
| 8 | Delivery plan | ✅ Complete: DLV-1 to DLV-17; [docs/07-delivery-plan/](docs/07-delivery-plan/); issues #1–#68 |
| 9 | Implementation (PH-1) | 🔄 In progress: M0 (CI-0, #1) |

## Key constraints
- Stack: **Go, go-kit, Valkey, SQLite** (TRN-2). Services: at least **Auth** and **TODO** (TRN-3). Product: **API only** (SC-1 / N1); Swagger UI is developer documentation (TRN-6).
- Deployment: **local Kubernetes** with CI/CD (TRN-7). Commits: **Conventional Commits** (TRN-8). Development: 1 Supervisor + 2–4 Worker agents, human approval before merge (TRN-9).
- Repository is **public**; work tracked with GitHub Issues (TRN-1).
- Scope: **full V1 kept** and delivered incrementally (TRN-11).
- Planning before implementation: no code until the planning phases are approved.
- Decisions follow Proposed → Approved only with the user's explicit approval.
- No Git or GitHub actions without the user's explicit approval.

## Pending work
- Phase 9: Implementation, milestone M0 (walking skeleton). See [PROGRESS.md](PROGRESS.md).

## Exact next action
**CI-0 (#1):** merge its PR, then the user creates the agents' GitHub App ([agent-github-app.md](docs/07-delivery-plan/agent-github-app.md)). Next: **M0-01 (#15)**, repository scaffold. From now on every change goes through a pull request (DLV-2).
