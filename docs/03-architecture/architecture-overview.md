# Architecture Overview (V1)

How the system is built. Each decision is detailed in an ADR in [adr/](adr/) and registered as ARC-x in [DECISION_LOG.md](../../DECISION_LOG.md). Product behaviour is unchanged: see [functional-requirements.md](../02-requirements/functional-requirements.md).

## System diagram

```mermaid
flowchart LR
    client[API client] --> ingress[Ingress - Traefik]
    subgraph k3d[k3d cluster]
        ingress -->|/v1/auth| auth[Auth Service]
        ingress -->|/v1| todo[TODO Service]
        ingress -->|/docs| swagger[Swagger UI]
        auth --- authdb[(Auth SQLite)]
        todo --- tododb[(TODO SQLite)]
        auth -->|sessions: write| valkey[(Valkey)]
        todo -->|sessions: read| valkey
        auth -->|user events via outbox| valkey
        valkey -->|stream consumer| todo
        auth -->|internal: owns a team?| todo
    end
```

## Services

| | Auth Service | TODO Service |
|---|---|---|
| **Owns** (ARC-1) | Accounts, usernames, password hashes, recovery codes, sessions, profile (display name, time zone) | Workspaces, membership, invites, tasks, assignment, watchers, comments, links, checklists, history, feed, reminders, notifications, views |
| **Database** (ARC-7) | Own SQLite file, one replica | Own SQLite file, one replica, plus a read-only copy of user details |
| **Valkey** (ARC-2, ARC-8) | Writes sessions; publishes events; rate limits; idempotency keys | Reads sessions (extends expiry only); consumes events; rate limits; idempotency keys |
| **Background jobs** (ARC-9) | Outbox relay, backups | Reminder scheduler (~15 s), purges, expiry sweeps, notification clean-up, event consumer, backups |

## Key flows

- **Authenticated request** (ARC-2): TODO hashes the session token, looks it up in Valkey, extends the 30-day expiry, and proceeds as that user.
- **Sign-up** (ARC-3, ARC-4): Auth creates the account and writes a "user created" event to its outbox in one transaction; the relay publishes it; TODO creates the personal workspace (or already did on the first request).
- **Account deletion** (ARC-3, ARC-4): Auth ends sessions → asks TODO whether the user owns a team → if not, deletes and emits "user deleted"; TODO runs the approved cleanup (NF-D).
- **Reminder** (ARC-9): the scheduler finds due reminders and, in one transaction, creates the notification and marks the reminder sent.

## Code organisation (ARC-5, ARC-6)

```text
todo-management/
├── services/
│   ├── auth/          Go module: transport → endpoint → service → repository
│   └── todo/          Go module: same layers
├── contracts/         Go module: event schemas and session format only
├── go.work
├── api/               OpenAPI specifications (served by Swagger UI)
├── features/          Gherkin .feature files
├── tests/
│   ├── e2e/           End-to-end API tests
│   └── load/          k6 scenarios
├── deploy/            Kustomize base and local overlay
├── .github/workflows/ CI/CD
├── Makefile           make up / make down
└── docs/
```

## Deployment and delivery (ARC-11 to ARC-14)

- **Local:** k3d with Traefik ingress and a local registry; `make up` builds, pushes and deploys everything; secrets come from an uncommitted `.env`.
- **CI/CD:** GitHub Actions on every pull request: quality checks (including Conventional Commits) → tests (80% business-rule coverage, Gherkin) → image builds → temporary k3d cluster → end-to-end tests and a k6 smoke test. On merge to `main`, images go to GitHub Container Registry. Full load tests run manually or nightly.
- **Observability:** JSON logs with request IDs, `/healthz`, `/readyz`, `/metrics`.

## Decisions

| ADR | Topic | Decisions |
|-----|-------|-----------|
| [ADR-001](adr/ADR-001-service-data-ownership.md) | Service data ownership | ARC-1 |
| [ADR-002](adr/ADR-002-session-validation.md) | Session validation | ARC-2 |
| [ADR-003](adr/ADR-003-inter-service-communication.md) | Inter-service communication | ARC-3, ARC-4 |
| [ADR-004](adr/ADR-004-code-organisation.md) | Code organisation | ARC-5, ARC-6 |
| [ADR-005](adr/ADR-005-storage.md) | Storage | ARC-7, ARC-8 |
| [ADR-006](adr/ADR-006-background-jobs.md) | Background jobs | ARC-9, ARC-10 |
| [ADR-007](adr/ADR-007-local-deployment.md) | Local deployment | ARC-11, ARC-12 |
| [ADR-008](adr/ADR-008-ci-cd-and-observability.md) | CI/CD and observability | ARC-13, ARC-14 |
