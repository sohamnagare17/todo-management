# API conventions

Rules every endpoint follows. Decisions: API-1, API-2 in [DECISION_LOG.md](../../DECISION_LOG.md); builds on AP-1 to AP-4 and FR-API-01 to 08 in [functional-requirements.md](../02-requirements/functional-requirements.md).

## Specification
- Spec-first OpenAPI 3.1, one file per service: `api/auth.yaml`, `api/todo.yaml`. Swagger UI serves both at `/docs` (ARC-12). oapi-codegen generates Go types only (API-1).
- Versioning: every path starts with `/v1`; breaking changes only in a new version (AP-3). Auth paths start with `/v1/auth` (ARC-12).

## Resources and URLs
- Collections are nested under their owner: `/v1/workspaces/{wsId}/tasks`.
- Once an item has an ID it has a short URL: `/v1/tasks/{taskId}`, `/v1/tasks/{taskId}/comments`, `/v1/comments/{commentId}`.
- The current user is `/v1/me` (e.g. `/v1/me/tasks` for "My work").
- Plain field edits use `PATCH`. State changes governed by rules use action endpoints with `POST` (e.g. `/v1/tasks/{taskId}/assign`, `/unassign`, `/status`, `/restore`).
- JSON field names are `camelCase`. IDs are **UUIDv7** strings.
- Times are RFC 3339 with offset; date-only due dates are `YYYY-MM-DD` (AP-4).

## Authentication
- `Authorization: Bearer <session token>` on every request except sign-up, login and password reset (ARC-2).

## Errors
RFC 9457 problem details (`application/problem+json`), extended with:
- `code`: stable machine-readable string (e.g. `task_not_found`, `assignment_locked`);
- `errors`: per-field list `[{ "field", "code", "message" }]` for validation failures (FR-API-05).

| Status | Meaning |
|--------|---------|
| 400 | Validation failed |
| 401 | Missing, invalid or expired session |
| 403 | Member of the workspace, but not allowed (e.g. Owner-only action) |
| 404 | Does not exist, **or** caller is not a member (FR-API-01) |
| 409 | Business rule violated (e.g. open-task limit, invalid transition, duplicate) |
| 412 | `If-Match` version is outdated (FR-API-04) |
| 428 | `If-Match` required but missing |
| 429 | Rate-limited; `Retry-After` header set (FR-API-07) |
| 503 | Session store (Valkey) unavailable; `Retry-After` set; code `service_unavailable` (API-21) |

## Pagination
- Cursor-based: `?limit=` (default 20, max 100) and `?cursor=` (AP-2).
- Response: `{ "items": [...], "nextCursor": "..." }`; `nextCursor` is absent on the last page.

## Concurrency
- Updatable items return an `ETag`. `PATCH` and rule-governed actions on them require `If-Match`; a stale value returns 412 (FR-API-04).

## Safe retries
- `POST` requests that create something accept an `Idempotency-Key` header. Keys are kept 24 hours; a reused key with a different body returns 409 (AP-1).
