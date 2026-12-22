# Test strategy

Decisions: TST-1 to TST-10 in [DECISION_LOG.md](../../DECISION_LOG.md). Requirements: NFR-TST-01–03, NFR-MNT-01, NFR-PERF-01–04, NFR-REL-02, NFR-REL-04, NFR-SEC-02/04 in [non-functional-requirements.md](../02-requirements/non-functional-requirements.md).

## Test levels

| Level | What it proves | How | Where | When |
|-------|----------------|-----|-------|------|
| Unit (service layer) | Business rules: permissions, transitions, assignment locks, limits, history entries, reminder maths, time rules | Table-driven Go tests; in-memory repository fakes; fake `Clock` | `services/*/internal/...` | Every push |
| Repository integration | SQL, migrations, CHECKs, unique indexes, FTS triggers, conditional updates, concurrency and failure (below) | Real SQLite file in a temp folder, migrations applied | `services/*/internal/repository` | Every push |
| Valkey / events integration | Sessions, outbox relay, stream consumption, duplicates, retries, dead-letter, restart recovery | testcontainers-go Valkey | `services/*` | Every push |
| Gherkin = end-to-end | Every user story's acceptance criteria against the real API | godog; client generated from `api/*.yaml`; per-scenario data | `features/`, steps in `tests/e2e` | Every PR, on temporary k3d |
| Contract | Every response matches the OpenAPI spec | kin-openapi validation inside the Gherkin client | `tests/e2e` | With Gherkin |
| Security | Isolation, permissions, authentication, rate limits, log hygiene | `security.feature` plus checks generated from the spec (below) | `features/`, `tests/e2e` | Every PR |
| Load | Performance and reliability targets | k6 suite (below) | `tests/load` | See schedule |

## Coverage gate (NFR-MNT-01)
- **80% line coverage** of service and domain packages in each service; a PR below it fails.
- Excluded: generated code (sqlc, oapi-codegen) and `main`. Total coverage is reported but not gated.

## Test data, clean-up and isolation (TST-2, TST-6)
- Each scenario signs up its own users and builds its data through the public API, with **run-unique names** (`asha_<runId>_<n>`), so repeated runs never collide. No shared state; scenarios run in parallel.
- **CI:** the temporary k3d cluster is discarded after each run.
- **Load runs** (nightly or manual) always start on a **fresh cluster** (`make down && make up`), seed their own data and are discarded, so earlier data never skews results.
- **Locally:** `make reset` deletes the cluster's data volumes. It is a cluster command, not an API endpoint; no wipe or time-travel endpoint exists in any deployment.

## Time and background jobs (TST-2, TST-10)
- Service code reads time through a `Clock` interface.
- Each scheduler is split into a **loop** (real ticker; interval from configuration, about 15 s) and a pure **`RunDue(now)`** pass.
  - Unit tests call `RunDue(fakeNow)` at chosen times: boundaries, "never twice", pause and skip rules, expiry and purge.
  - Repository tests run `RunDue` against real SQLite to prove the conditional update.
  - Gherkin uses the real clock: a task due 2 minutes ahead with a reminder at due time; the scenario waits up to 3 minutes (due times have 1-minute granularity).
  - **Restart:** the TODO pod is restarted before a reminder is due; it still arrives exactly once (NFR-REL-02).

## SQLite concurrency and failures (TST-7)
- **Concurrent writers:** many goroutines write at once; no "database is busy" error reaches callers and no write is lost (single writer plus busy timeout, ARC-7).
- **Races,** run with `-race`: self-assign, one pending invite, one pending transfer, the open-task limit.
- **Transaction failure injection:** a step failing mid-transaction leaves neither the change nor its history entry (NFR-REL-04).
- **Crash safety:** the process is killed mid-write; on reopen, `PRAGMA integrity_check` passes and committed data is intact.

## Valkey and event recovery (TST-8)
- **Valkey restart:** sessions survive (persistence, ARC-8); the outbox relay resumes; the consumer reclaims unconfirmed events.
- **Duplicate delivery:** the same event twice has no effect (API-19).
- **Poison event:** retried 5 times, then moved to `events:users:dead` (API-20).
- **TODO down:** events wait in the stream and are processed after restart.
- **Valkey unavailable:** session-checked requests return **503 `service_unavailable`** with `Retry-After`, never a wrong 401; background jobs pause and resume (API-21).
- **Chaos step on k3d:** the Valkey pod and the TODO pod are deleted during load scenario 6; reminders are still delivered within the target and never twice.

## Security (TST-9)
- **Workspace isolation:** for every operation in `api/todo.yaml`, an outsider gets 404 (NF-S S1). Generated from the spec, so new endpoints are covered automatically.
- **Permissions:** a Member gets 403 on every Owner-only action (S2).
- **Authentication:** missing, malformed, logged-out, password-changed and reset sessions all get 401.
- **Rate limiting:** login, signup and password reset return 429 with `Retry-After` (S4).
- **No enumeration:** login returns the same error for a wrong username or password (S3).
- **Log hygiene:** a test scans service logs for passwords, recovery codes, tokens and comment text (NFR-SEC-04).
- **Session expiry:** integration test with a short session lifetime set by configuration; the real value stays 30 days (ACS-2).

## Gherkin conventions (TST-5, TST-6)
- One `.feature` file per area (`accounts.feature`, `workspaces.feature`, …, `security.feature`); one scenario per acceptance criterion.
- Written in business language, not HTTP details. Shared setup in `Background:`; variants (validation limits, permission matrix) as **Scenario Outline** tables, not copied scenarios.
- Rules that apply to every endpoint (outsider 404, missing session 401) are tested once, across all operations, in `security.feature`.
- Each scenario is tagged with its user story (`@US-TSK-04`) and, where useful, an NFR tag. CI reports user stories without a scenario and scenarios without a story tag.

## Load tests (TST-3, TST-6)
**200 requests/s (NFR-PERF-03) means the whole system, measured at the ingress,** with traffic split by the mix across Auth and TODO.

| # | Scenario | Pass criteria | Schedule |
|---|----------|---------------|----------|
| 1 | Smoke: 1–2 users, 30 s | No errors; p95 < 300 ms | Every PR |
| 2 | Realistic mix, 200 req/s for 10 min (≈60% reads, 25% writes, 10% views, 5% auth) | Ordinary p95 < 300 ms (PERF-01); views/search p95 < 1 s (PERF-02); *test criterion:* errors < 1% | Nightly / on demand |
| 3 | Large workspace, 10,000 open tasks | Dashboards, My work, filters, search (3+ and 2 chars) p95 < 1 s (PERF-02) | Nightly / on demand |
| 4 | Stress, ramp past 200 req/s | Breaking point recorded (no pass/fail) | Manual, before release |
| 5 | Soak, 100 req/s for 1 h | *Test criteria:* no latency drift, memory growth or errors | Manual, before release |
| 6 | Reminders under load, with the chaos step | Delivered within 1 min, never twice, not lost on restart (REL-02) | Nightly / on demand |
| 7 | Spike: 20 → 400 req/s within 10 s, hold 1 min, back down | *Test criteria:* errors < 5% during the spike; p95 back under 300 ms within 60 s | Manual, before release |

*Test criteria* are acceptance criteria for the tests themselves, not product requirements. Seeding uses the public API. Results go to `tests/load/results/`. A missed target is reported to the user, never quietly accepted (TRN-10).

## CI placement (ARC-13, ARC-14)
Every PR: lint and checks → unit + integration tests (incl. concurrency, failure and Valkey recovery) with the coverage gate → image builds → temporary k3d → Gherkin with contract and security checks → k6 smoke. Nightly or on demand, each on a fresh cluster: load scenarios 2, 3, 6. Manual before release: 4, 5, 7.

## Traceability
User story → Gherkin scenario (tag) → step code; FR → user story via [user-stories.md](../02-requirements/user-stories.md); FR → endpoint via [api-traceability.md](../04-api-design/api-traceability.md).
