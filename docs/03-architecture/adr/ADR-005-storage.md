# ADR-005: Storage (SQLite per service, Valkey usage)

- **Status:** Accepted (2026-12-22)
- **Decision IDs:** ARC-7 (Approved), ARC-8 (Approved; origin: Delegated) in [DECISION_LOG.md](../../../DECISION_LOG.md)
- **Related:** TRN-2, TRN-10, ARC-2, ARC-3, NFR-PERF-01–03, NFR-REL-01, NFR-REL-03, AP-1, FR-API-07; addresses Q19

## Context
Each service has its own SQLite database (TRN-2, ARC-1). SQLite allows one writer at a time while reads run in parallel. The target load is 200 requests/s (NFR-PERF-03), mostly reads.

## Options considered
- **A. One replica per service, owning its SQLite file** (chosen).
- **B. Several replicas sharing one file on network storage:** file locking is unreliable and can corrupt the database. Rejected.
- **C. Replicated SQLite (LiteFS, rqlite):** production-grade high availability with significant extra infrastructure; not needed for a local cluster.

## Decision (ARC-7)
- Each service runs as **one replica** that alone owns its SQLite file on a Kubernetes **persistent volume**.
- SQLite runs in **WAL mode**; writes use **one connection** with short transactions; reads use a connection pool.
- Services never read each other's databases.
- **Q19** (200 requests/s): expected to be met by this design; verified with k6 on the reference cluster (TRN-10). A shortfall goes back to the user.

## Details (ARC-8, approved; origin: delegated)
- **SQLite is the source of truth** for all product data.
- **Valkey holds:** sessions (ARC-2), the user-event stream (ARC-3), rate-limit counters (FR-API-07) and idempotency keys with a 24-hour expiry (AP-1). Valkey runs with **append-only persistence** on its own volume.
- **Driver:** `modernc.org/sqlite` (pure Go; no C toolchain, simpler images).

## Consequences
- Simple and safe; no cross-replica coordination is needed for writes or background jobs.
- No hot standby: a crashed pod restarts in seconds, consistent with NFR-REL-01 ("designed for availability").
- Backups (NFR-REL-03) copy each service's database file using SQLite's online backup.
