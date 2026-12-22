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
- All decisions and their status: [DECISION_LOG.md](DECISION_LOG.md)
- Detailed progress and open questions: [PROGRESS.md](PROGRESS.md)

## Phases
| # | Phase | Status |
|---|-------|--------|
| 1 | Product Discovery | ✅ Complete. V1 scope approved 2026-12-21 |
| 2 | Documentation Foundation | ✅ Complete (2026-12-21). Repository: https://github.com/sohamnagare17/todo-management |
| 3 | Feature Definition & Functional Requirements | 🔄 In progress (started 2026-12-21): requirements and all 77 user stories approved; consistency check done; commit pending |
| 4+ | Architecture → API design → Database design → Testing → Delivery plan, then implementation (PH-1) | ⏳ Not started |

## Key constraints
- Language: **Go**. Product: **API only** (no UI) (SC-1 / N1).
- Planning before implementation: no code until the planning phases are approved.
- Decisions follow Proposed → Approved only with the user's explicit approval.
- No Git or GitHub actions without the user's explicit approval.

## Pending work
- Phase 3: functional requirements, non-functional requirements, user stories (see [PROGRESS.md](PROGRESS.md)).

## Exact next action
**Phase 3, step 4:** functional and non-functional requirements are approved. Story format approved (US-1). All 77 user stories approved (Batches 1–3). Next: **step 5**, the Phase 3 consistency check, then the user approves the commit (`docs/02-requirements/`).
