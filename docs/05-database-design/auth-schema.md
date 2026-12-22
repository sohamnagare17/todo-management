# Auth service schema (`auth.db`)

Decisions: DBD-6, DBD-7 in [DECISION_LOG.md](../../DECISION_LOG.md). Storage rules: DBD-2 (UUIDv7 BLOB IDs, INTEGER ms UTC times, TEXT enums with CHECK, foreign keys on). Migrations: goose; queries: sqlc (DBD-1).

## Tables

### users
| Column | Type | Notes |
|--------|------|-------|
| id | BLOB PK | UUIDv7 |
| username | TEXT NOT NULL | As entered; 3–30, `[A-Za-z0-9_-]` (FL-1) |
| username_norm | TEXT NOT NULL UNIQUE | Lower-cased; uniqueness and login ignore case (ACS-7) |
| display_name | TEXT NOT NULL | 1–50 |
| time_zone | TEXT NOT NULL | IANA name, default `UTC` |
| password_hash | TEXT NOT NULL | argon2id, parameters encoded in the hash |
| password_changed_at | INTEGER NOT NULL | |
| version | INTEGER NOT NULL | Profile ETag (API-2f) |
| created_at, updated_at | INTEGER NOT NULL | |

### recovery_codes
| Column | Type | Notes |
|--------|------|-------|
| id | BLOB PK | |
| user_id | BLOB NOT NULL | FK → users ON DELETE CASCADE; indexed |
| set_id | BLOB NOT NULL | Regeneration deletes the old set (AC-2) |
| code_hash | TEXT NOT NULL | argon2id |
| used_at | INTEGER | Set when used; a used code never works again |
| created_at | INTEGER NOT NULL | |

### outbox
| Column | Type | Notes |
|--------|------|-------|
| id | INTEGER PK AUTOINCREMENT | Publication order |
| event_id | BLOB NOT NULL UNIQUE | Envelope `eventId` (API-19) |
| type | TEXT NOT NULL | `user.created`, `user.profile_updated`, `user.deleted` |
| user_id | BLOB NOT NULL | Not a foreign key (survives user deletion) |
| payload | TEXT NOT NULL | JSON `data` |
| created_at | INTEGER NOT NULL | |
| published_at | INTEGER | Partial index `WHERE published_at IS NULL`; published rows deleted after 7 days |

## Not in SQLite
- Sessions and rate-limit counters: Valkey (ARC-2, ARC-8; format in [service-contracts.md](../04-api-design/service-contracts.md)).
- Deleted accounts: the user row is deleted (codes cascade) and `user.deleted` is written to the outbox in the same transaction (ACS-5, ARC-3).
