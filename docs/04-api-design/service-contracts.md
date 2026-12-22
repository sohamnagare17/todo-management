# Cross-service contracts

Formats shared by the Auth and TODO services outside the public HTTP API. In code they live in the `contracts` module (ARC-5). Decisions: API-19, API-20 in [DECISION_LOG.md](../../DECISION_LOG.md); builds on ARC-2, ARC-3, ARC-4.

## 1. Session record in Valkey (ARC-2)

| Item | Value |
|------|-------|
| Key | `session:{sha256(token)}` (hex) |
| Value | Hash: `userId`, `createdAt`, `lastSeenAt` |
| Expiry | 30 days; renewed on each request with `EXPIRE` (TODO's only write) |
| Per-user index | Set `user_sessions:{userId}`, used by Auth to end all of a user's sessions (logout-all, password change, reset, deletion) |
| Writers | Auth only; TODO reads and renews expiry |

## 2. User events stream (ARC-3)

| Item | Value |
|------|-------|
| Stream | `events:users`; TODO consumes as group `todo` |
| Envelope | `{ eventId (UUIDv7), type, version: 1, occurredAt, userId, data }` |
| `user.created` | `{ username, displayName, timeZone }` |
| `user.profile_updated` | `{ displayName?, timeZone? }` (changed fields only) |
| `user.deleted` | `{}`; TODO runs the deletion clean-up (NF-D, ACS-8) |
| Duplicates | TODO records each processed `eventId`; repeats have no effect |
| Evolution | New optional fields keep `version: 1`; a breaking change uses a new `type` or `version`, supported by the consumer before the producer sends it |
| Retention | About 30 days (approximate stream trimming) |
| Failures | Retried 5 times, then moved to `events:users:dead` and logged |

Events are written to Auth's outbox in the same transaction as the change and published by a relay (ARC-3).

## 3. Internal HTTP call (ARC-3, ARC-4)
`GET /internal/v1/users/{userId}/owns-team` on the TODO service, authenticated with `X-Service-Secret`. Defined in [api/todo.yaml](../../api/todo.yaml) (API-5, API-6).
