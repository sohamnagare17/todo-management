# API traceability

Each functional requirement maps to operations in [api/auth.yaml](../../api/auth.yaml) or [api/todo.yaml](../../api/todo.yaml); operation summaries cite their FR IDs. Requirements met by behaviour or conventions rather than an endpoint are listed below.

| Area | Decision | Spec | Operations |
|------|----------|------|-----------|
| Accounts (FR-ACC-01–08) | API-3, API-4 | auth.yaml | 10 |
| Workspaces & membership (FR-WS-01–12) | API-5, API-6 | todo.yaml | 19 (incl. internal `owns-team`) |
| Tasks (FR-TSK-01–08) | API-7, API-8 | todo.yaml | 8 |
| Assignment & watchers (FR-ASG-01–04, 07) | API-9, API-10 | todo.yaml | 11 |
| Collaboration (FR-COL-01–09) | API-11, API-12 | todo.yaml | 12 |
| History & activity feed (FR-HIS-01, 03–07) | API-13, API-14 | todo.yaml | 2 |
| Reminders & notifications (FR-NTF-01, 05, 06) | API-15, API-16 | todo.yaml | 10 |
| Views (FR-VW-01–06) | API-17, API-18 | todo.yaml | 4 + task-list filters |
| Operations (ARC-14) | API-18 | both | 3 each |

## Requirements without a dedicated endpoint

| FR | Met by |
|----|--------|
| FR-TSK-09 purge | Background job (ARC-9) |
| FR-ASG-05 clean-up on assignee change | Side effect of `/assign`, `/unassign`, request approval |
| FR-ASG-06 assignment history | Task history entries `assignment.changed`, `release_request.*` (API-13) |
| FR-HIS-02 change + history together | One transaction per change (ARC-7) |
| FR-NTF-02 reminder delivery | Scheduler (ARC-9) |
| FR-NTF-03 reminder consistency | Side effect of task edits, status, assignment, membership |
| FR-NTF-04 notification creation | Side effect of the events in NT-1 |
| FR-API-01–09 | [api-conventions.md](api-conventions.md) (API-2): 404 for outsiders, server-side permission checks, `Idempotency-Key`, `ETag`/`If-Match`, problem details, cursor pagination, rate limits with `Retry-After`, `/v1` versioning |

Cross-service formats: [service-contracts.md](service-contracts.md) (API-19, API-20).
