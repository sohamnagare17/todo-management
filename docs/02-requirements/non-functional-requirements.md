# Non-Functional Requirements (V1)

Measurable quality targets, approved by the user on 2026-12-21 (NFQ-1 in [DECISION_LOG.md](../../DECISION_LOG.md)). They turn the discovery expectations (NF-1, NF-2, NF-R, NF-S, NF-D) into targets that testing can check. Functional behaviour is in [functional-requirements.md](functional-requirements.md).

## Performance and scale

| ID | Requirement | Target | Source |
|----|-------------|--------|--------|
| NFR-PERF-01 | Response time for ordinary reads and writes | 95% under **300 ms** at expected load | NF-1 |
| NFR-PERF-02 | Dashboards, "My work" and search | 95% under **1 second** on a workspace with 10,000 open tasks | NF-1, TK-5 |
| NFR-PERF-03 | Expected load | **200 requests per second** sustained | NF-1 |
| NFR-PERF-04 | Data limits | 50 members per team, 20 team workspaces per user, 10,000 open tasks per workspace, and the other approved limits (FL-1, C-G6, CO-5, RE-5) | NF-2, TK-5 |

## Reliability

| ID | Requirement | Target | Source |
|----|-------------|--------|--------|
| NFR-REL-01 | Availability | **99.5% per month** (about 3.6 hours of downtime), assuming a single-region deployment | NF-R |
| NFR-REL-02 | Reminder delivery | Within **1 minute**, **never twice**, and **not lost** if the server restarts | NF-R (R1) |
| NFR-REL-03 | Backups and recovery | **Daily** backups; at most **24 hours** of data lost in a disaster; service restored within **4 hours**; restore tested before launch | NF-R |
| NFR-REL-04 | Atomic history, safe retries, conflict detection | As specified in FR-HIS-02, FR-API-03 and FR-API-04 | NF-R (R2–R4) |

## Security and privacy

| ID | Requirement | Target | Source |
|----|-------------|--------|--------|
| NFR-SEC-01 | Passwords and recovery codes | Stored with a **slow, salted password hash**; never readable | AC-2, ACS-1 |
| NFR-SEC-02 | Sessions | Random, unguessable tokens; ended on logout and on password change | ACS-2, ACS-3 |
| NFR-SEC-03 | Transport | **HTTPS only** outside local development | NF-S |
| NFR-SEC-04 | Logs | Never contain passwords, recovery codes, session tokens, or comment or description text | NF-S, C-DEL |
| NFR-SEC-05 | Secrets | Never stored in the repository; supplied through configuration | — |
| NFR-PRIV-01 | Personal data held | Only username, display name, time zone and the user's own content | EM-1 |
| NFR-PRIV-02 | Deleted data in backups | Backups are kept for **at most 30 days**, so purged or deleted data disappears from them within 30 days | NF-D, C-DEL |

## Operability and maintainability

| ID | Requirement | Target | Source |
|----|-------------|--------|--------|
| NFR-OPS-01 | Logging | Structured logs with a **request ID** on every request | — |
| NFR-OPS-02 | Health check | A health endpoint for deployment and monitoring | — |
| NFR-OPS-03 | Metrics | Request rates, error rates, response times and reminder delays are measured | NF-R |
| NFR-MNT-01 | Automated tests | Run on every push (CI); at least **80% coverage of business rules** (permissions, transitions, assignment) | D1 |
| NFR-MNT-02 | Local setup | The whole system starts locally with **one command** | — |
