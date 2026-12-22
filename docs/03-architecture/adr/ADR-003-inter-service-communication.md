# ADR-003: Inter-service communication and consistency

- **Status:** Accepted (2026-12-22)
- **Decision IDs:** ARC-3 (Approved), ARC-4 (Approved; origin: Delegated) in [DECISION_LOG.md](../../../DECISION_LOG.md)
- **Related:** ARC-1, ARC-2, NF-D (D1, D2), ACS-5, ACS-8, NFR-REL-04; resolves Q18

## Context
Under ARC-1, Auth must inform TODO of **user created** (create the personal workspace), **profile changed** (update the copy) and **user deleted** (approved cleanup: remove the personal workspace, unassign team tasks, show content as "deleted user", cancel reminders and pending items). Before deleting an account, Auth must know whether the user owns a team (D2). A change must never be half-applied across services.

## Options considered
- **A. Valkey Streams with a transactional outbox** (chosen).
- **B. Direct HTTP calls from Auth to TODO:** half-fails if TODO is down after Auth commits.
- **C. Valkey Pub/Sub:** messages are lost when TODO isn't listening.

## Decision (ARC-3)
- **Outbox:** Auth writes each event to an outbox table **in the same SQLite transaction** as the change. A relay in Auth publishes outbox rows to a **Valkey Stream** and marks them sent.
- **Consumer:** TODO reads the stream through a **consumer group**, records processed event IDs (handling is **idempotent**), and acknowledges each event after its own transaction commits. Delivery is at-least-once; duplicates are ignored.
- **Ownership check:** before deleting an account, Auth makes a **synchronous internal HTTP call** to TODO ("does this user own a team?"). It is read-only.

## Details (ARC-4, approved; origin: delegated)
- **First request after sign-up:** if the personal workspace doesn't exist yet, TODO creates it; the later "user created" event is then a no-op.
- **Deletion order:** Auth ends all the user's sessions, then calls the ownership check, then deletes. If TODO refuses, nothing is deleted and the user logs in again.
- **Internal endpoints:** reachable only inside the cluster and authenticated with a shared service secret.

## Consequences
- No event is lost through crashes or downtime; TODO catches up when it returns.
- TODO's view of users is eventually consistent (normally within a second).
- Adds an outbox table, a relay and an idempotent consumer; event schemas become a documented cross-service contract.
