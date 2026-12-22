# ADR-002: Session validation via a shared Valkey session store

- **Status:** Accepted (2026-12-22)
- **Decision ID:** ARC-2 in [DECISION_LOG.md](../../../DECISION_LOG.md)
- **Related:** ARC-1 (ADR-001), ACS-2, ACS-3, AC-2, NFR-SEC-02, NFR-PERF-01

## Context
Every TODO Service request carries a session token issued by the Auth Service (ARC-1). TODO must validate it and identify the user. Approved rules: logout ends the session immediately; a password change ends the user's other sessions (ACS-3); a password reset ends all sessions (AC-2); sessions expire after 30 days of inactivity (ACS-2).

## Options considered
- **A. Shared session store in Valkey:** Auth writes sessions; TODO reads them. (chosen)
- **B. TODO calls Auth to check every token:** an extra network call per request; TODO fails when Auth is down; caching delays logout.
- **C. Signed JWTs checked locally:** logout and password changes are not immediate without a Valkey blocklist; conflicts with ACS-3 and AC-2.

## Decision
- Sessions live in **Valkey**, keyed by a **hash of the session token** (a leaked dump can't be replayed). The value holds the user ID and session metadata.
- **Auth Service** creates and deletes sessions (login, logout, password change, password reset, account deletion).
- **TODO Service** reads sessions to authenticate requests. Its **only write** is extending the session's 30-day inactivity expiry, as one atomic Valkey command.
- The key format and value structure are a **documented contract** owned by Auth; it is specified during API/database design.

## Consequences
- Fast validation (one Valkey lookup); logout and password changes take effect immediately.
- TODO keeps authenticating while Auth is down; both depend on Valkey being available.
- The session format is a cross-service contract: changing it requires updating both services together.
