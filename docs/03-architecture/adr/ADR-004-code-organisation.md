# ADR-004: Code organisation (repository layout and service layers)

- **Status:** Accepted (2026-12-22)
- **Decision IDs:** ARC-5 (Approved), ARC-6 (Approved; origin: Delegated) in [DECISION_LOG.md](../../../DECISION_LOG.md)
- **Related:** TRN-2, TRN-3, TRN-9, NFR-MNT-01

## Context
Two independent services (TRN-3) built with go-kit (TRN-2) by a Supervisor and 2–4 Worker agents (TRN-9) in one GitHub repository with shared issues and CI.

## Options considered (layout)
- **A. One repository, one Go module per service, tied by a Go workspace** (chosen).
- **B. One repository, one module:** services could import each other freely, undermining independence.
- **C. One repository per service:** issues, CI and docs split; end-to-end tests and coordination harder.

## Decision
**Layout (ARC-5):**
- `services/auth` and `services/todo`: separate Go modules, each with its own dependencies, build and container image.
- `contracts`: a small shared module containing **only** cross-service formats (event schemas, session format). No business logic.
- `go.work` ties the modules together for local development.
- Alongside: `api/` (OpenAPI), `features/` (Gherkin), `tests/e2e/`, `tests/load/` (k6), `deploy/` (Kubernetes), `docs/`.
- Services never import each other's code.

**Layers inside each service (ARC-6, approved; origin: delegated):** go-kit's standard shape.
- **Transport:** HTTP decoding and encoding, error mapping.
- **Endpoint:** one per API operation; middleware for authentication, rate limiting, logging and metrics.
- **Service:** business rules (permissions, state transitions, assignment).
- **Repository:** SQLite, outbox and Valkey access.

## Consequences
- Services are independent in code, dependencies and deployment.
- Business rules are testable without HTTP or a database (supports NFR-MNT-01).
- Work splits cleanly by folder for parallel agents.
- The exact folder tree is shown in the architecture overview.
