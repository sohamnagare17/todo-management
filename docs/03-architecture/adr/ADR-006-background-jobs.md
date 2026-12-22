# ADR-006: Background jobs and reminder delivery

- **Status:** Accepted (2026-12-22)
- **Decision IDs:** ARC-9 (Approved), ARC-10 (Approved; origin: Delegated) in [DECISION_LOG.md](../../../DECISION_LOG.md)
- **Related:** ARC-3, ARC-7, NFR-REL-02, NFR-REL-03, TR-2, WS-1, INV-2, WSM-4, RE-6

## Context
Scheduled work: deliver reminders (within 1 minute, never twice, never lost; NFR-REL-02); purge tasks and workspaces 30 days after deletion (TR-2, WS-1); expire invites and ownership offers after 7 days (INV-2, WSM-4); delete notifications after 90 days (RE-6); publish outbox events and consume user events (ARC-3); back up SQLite (NFR-REL-03).

## Options considered
- **A. Jobs inside each service; reminders in SQLite** (chosen).
- **B. Reminder times also indexed in a Valkey sorted set:** two stores to keep in step; a mismatch causes missed or duplicate reminders.
- **C. Kubernetes CronJobs:** would need the service's database file, breaking ARC-7; 1-minute minimum interval is too coarse.

## Decision (ARC-9)
- Each service runs its background jobs **in-process**, alongside its API, against its own database.
- **Reminders:** stored in TODO's SQLite. A scheduler checks every **~15 seconds** for due reminders and, in **one transaction**, creates the notification and marks the reminder sent. This guarantees never twice and never lost.
- **Sweeps:** purges, expiry and notification clean-up run on intervals (hourly or daily).
- **Events:** Auth runs the outbox relay; TODO runs the stream consumer (ARC-3).

## Details (ARC-10, approved; origin: delegated)
- **Expiry is also enforced on read:** an expired invite or offer is treated as expired even before the sweep runs.
- **Backups:** each service writes a backup with SQLite's online backup; a Kubernetes CronJob only copies the finished backup file and removes copies older than 30 days (NFR-PRIV-02). The database file keeps one owner.

## Consequences
- Simple and testable; no coordination between replicas is needed (one replica per service, ARC-7).
- Job timings are configuration values.
- A restart pauses jobs for seconds only; reminders that came due meanwhile are delivered on the next check.
