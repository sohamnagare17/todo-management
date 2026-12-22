# TODO service schema (`todo.db`)

Storage rules: DBD-2 (UUIDv7 BLOB IDs, INTEGER ms UTC times, TEXT enums with CHECK, foreign keys on, `deleted_at` soft delete with partial indexes). Migrations: goose; queries: sqlc (DBD-1). Decisions per section are in [DECISION_LOG.md](../../DECISION_LOG.md).

## 1. Users, workspaces and membership (DBD-8, DBD-9)

| Table | Main columns | Keys and constraints |
|-------|--------------|----------------------|
| users (read-only copy, ARC-1) | `id` PK, `username`, `display_name`, `time_zone`, `deleted_at`, `updated_at` | Filled from Auth events. Deletion blanks the name and sets `deleted_at` (DBD-4). Index on lower-cased `username`. |
| processed_events | `event_id` PK, `processed_at` | Idempotent consumption (API-19); rows older than 30 days deleted. |
| workspaces | `id` PK, `kind` (`personal`/`team`), `name`, `time_zone`, `owner_id` FK→users, `version`, `created_at`, `updated_at`, `deleted_at` | Unique partial index: one personal workspace per owner (ARC-4). |
| memberships | `workspace_id` FK, `user_id` FK, `role` (`owner`/`member`), `joined_at`, `left_at`, `left_reason` (`left`/`removed`/`account_deleted`) | PK `(workspace_id, user_id)`. Former members keep the row (FM-1, TR-3); rejoining clears `left_at`. Index `(user_id) WHERE left_at IS NULL`. |
| invites | `id` PK, `workspace_id` FK, `invitee_id` FK, `invited_by` FK, `status`, `created_at`, `expires_at`, `responded_at` | Unique partial index `(workspace_id, invitee_id) WHERE status='pending'` (INV-3). |
| ownership_transfers | `id` PK, `workspace_id` FK, `from_id`, `to_id`, `status`, `created_at`, `expires_at`, `responded_at` | Unique partial index `(workspace_id) WHERE status='pending'` (LV-4). |

Limits (20 team workspaces per user; 50 members plus pending invites) are counted inside the write transaction; the single write connection prevents races (ARC-7). Expiry: hourly sweep sets `expired`, and reads compare `expires_at` (ARC-10). Deleted users remain as anonymized rows, so references never break.

## 2. Tasks, assignment and watchers (DBD-10, DBD-11)

| Table | Main columns | Keys and constraints |
|-------|--------------|----------------------|
| tasks | `id` PK, `workspace_id` FK, `title`, `description`, `status`, `priority`, `priority_rank` (0–4), `due_date`, `due_time`, `due_at`, `blocked_reason`, `creator_id` FK, `assignee_id` FK, `assignment_type` (`self`/`owner`), `completed_at`, `version`, `created_at`, `updated_at`, `deleted_at`, `deleted_by` | CHECK: `blocked_reason` set exactly when `blocked`; `assignment_type` set exactly when assigned; title 1–200. |
| workspace_counters | `workspace_id` PK, `open_tasks` | Maintained in each write transaction; the 10,000 limit is one read (TK-6, TK-7). |
| release_requests | `id` PK, `task_id` FK, `workspace_id` FK, `requester_id` FK, `reason`, `status`, `decided_by`, `created_at`, `decided_at` | Unique partial `(task_id) WHERE status='pending'`; index `(workspace_id, status)` for the Owner queue. |
| watchers | `task_id` FK, `user_id` FK, `created_at` | PK `(task_id, user_id)`; INSERT OR IGNORE (API-10). |

Hot-path indexes (partial, `deleted_at IS NULL`):

| Index | Serves |
|-------|--------|
| `(workspace_id, priority_rank DESC, due_at, created_at)` | Default task-list sort (PR-6) |
| `(workspace_id, status)` | Status filter, dashboard counts |
| `(assignee_id, status)` | My work, personal dashboard, workload |
| `(workspace_id, due_at) WHERE status <> 'done'` | Overdue counts and lists |
| `(workspace_id, deleted_at) WHERE deleted_at IS NOT NULL` | Trash and purge sweep |

`completed_at` is set on Done and cleared on reopen (feeds "completed in the last 7 days"). Overdue is computed, never stored (OD-1). Self-assign uses `UPDATE … WHERE assignee_id IS NULL`; zero rows changed means `already_taken` (ED-10). Restore recalculates the open-task counter and resets to unassigned / To Do if the assignee has left.

## 3. Collaboration (DBD-12, DBD-13)

| Table | Main columns | Keys and constraints |
|-------|--------------|----------------------|
| comments | `id` PK, `task_id` FK, `author_id` FK, `body`, `edited_at`, `version`, `created_at`, `deleted_at` | CHECK: `body` NULL once deleted (C-DEL). Index `(task_id, created_at)`. |
| comment_versions | `id` PK, `comment_id` FK ON DELETE CASCADE, `body`, `replaced_at` | Previous text per edit; deleted with the comment's content (C-DEL, DBD-3). |
| comment_mentions | `comment_id` FK, `user_id` FK | PK `(comment_id, user_id)`; replaced on edit; only new mentions notify (C-B1). |
| task_links | `id` PK, `task_id` FK, `type` (`task`/`url`), `target_task_id` FK, `url`, `title`, `created_by` FK, `created_at` | CHECK: exactly one target; no self-link; URL ≤ 2,048. Unique indexes block duplicates. Index on `target_task_id`. |
| checklist_items | `id` PK, `task_id` FK, `text`, `checked`, `position`, `created_at` | Index `(task_id, position)`; 50-item limit checked in the write transaction. |
| tasks_fts | FTS5 trigram virtual table over `title`, `description` | Synced by triggers on `tasks` (DBD-5). |

Task-to-task links are stored once and read from both sides; duplicates are blocked in both directions, and the 50-link limit counts both. Reorder rewrites positions 0…n−1. Purging a task cascades to comments, versions, mentions, links (both directions), checklist and watchers in one transaction (H-3).

## 4. History, reminders and notifications (DBD-14, DBD-15)

| Table | Main columns | Keys and constraints |
|-------|--------------|----------------------|
| history_events | `id` PK, `workspace_id` FK, `task_id`, `type`, `actor_id`, `system`, `visibility` (`all`/`owner`), `at`, `changes` JSON, `subject` JSON | Indexes `(task_id, at DESC)`, `(workspace_id, at DESC)`, `(workspace_id, actor_id, at DESC)`, `(workspace_id, type, at DESC)`. `task_id` is not a foreign key (purge keeps a `task.purged` record, H-3). |
| reminders | `id` PK, `task_id` FK, `user_id` FK, `offset_minutes`, `remind_at`, `status`, `sent_at` | Index `(remind_at) WHERE status='scheduled'`; CHECK offset 0–43,200; 5 per person per task checked in the write transaction (RE-5). |
| notifications | `id` PK, `user_id` FK, `type`, `workspace_id`, `task_id`, `actor_id`, `summary`, `read_at`, `created_at` | Indexes `(user_id, created_at DESC)`, `(user_id) WHERE read_at IS NULL`; rows older than 90 days deleted daily (RE-6). |
| notification_mutes | `user_id` FK, `type` | PK `(user_id, type)`; CHECK limits `type` to mutable types (NT-1). |

Idempotency keys live in Valkey, not SQLite (ARC-8). Reminder delivery: one transaction per reminder, `UPDATE … SET status='sent' WHERE id=? AND status='scheduled'`, notification inserted only if a row changed (ARC-9). Due-date edits recompute `remind_at` in the same transaction (RE-2). Muted types are excluded by join; unmuting shows them again. Feed entries of deleted tasks are hidden by a join on `tasks.deleted_at`. Notification task details are read live (RE-7).

## 5. Query coverage

Every list and background job reads through an index.

| Use | Index |
|-----|-------|
| Task list, default sort / filters | §2 `(workspace_id, priority_rank DESC, due_at, created_at)`, `(workspace_id, status)` |
| Search | `tasks_fts` (3+ chars); 2-char `LIKE` within one workspace's live tasks (DBD-5) |
| My work, personal dashboard, workload | §2 `(assignee_id, status)`; watched via `watchers` PK |
| Team dashboard overdue/blocked/urgent/unassigned | §2 `(workspace_id, status)`, `(workspace_id, due_at) WHERE status <> 'done'` |
| Trash, task purge | §2 `(workspace_id, deleted_at) WHERE deleted_at IS NOT NULL` |
| Workspace purge (30 days) | `workspaces (deleted_at) WHERE deleted_at IS NOT NULL` |
| My workspaces, members | §1 memberships PK and `(user_id) WHERE left_at IS NULL` |
| Invites, transfers, expiry sweep | §1 partial indexes on `status='pending'`, plus `(invitee_id) WHERE status='pending'` and `(expires_at) WHERE status='pending'` |
| Release-request queue | §2 `(workspace_id, status)` |
| Comments, links, checklist | §3 `(task_id, created_at)`, link indexes, `(task_id, position)` |
| Task history, activity feed | §4 history indexes |
| My reminders on a task | `reminders (task_id, user_id)` |
| Reminder scheduler | §4 `(remind_at) WHERE status='scheduled'` |
| Notifications, unread count, 90-day clean-up | §4 notification indexes, plus `(created_at)` |
| Processed-events clean-up | `processed_events (processed_at)` |
