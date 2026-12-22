# Work breakdown

Milestones follow DLV-8. CI/CD issues (CI-0 to CI-12) are in [ci-cd-plan.md](ci-cd-plan.md). Requirements: [functional-requirements.md](../02-requirements/functional-requirements.md); stories: [user-stories.md](../02-requirements/user-stories.md).

## Conventions (DLV-9)

| Item | Rule |
|------|------|
| Issue IDs | `M<milestone>-<nn>` (e.g. `M1-03`); CI/CD issues keep `CI-0` to `CI-12`. The GitHub issue number follows each ID, e.g. `M1-03 (#24)` (I-6). |
| Size | One issue = one PR = one Worker; about 600 changed lines at most, excluding generated code and tests; split anything larger |
| Template | Goal; Traces (FR, US, decision IDs); Scope (endpoints, tables, jobs); Out of scope; Acceptance (`@US-` scenarios plus unit/integration tests); Depends on; Service |
| Labels | `service:auth`, `service:todo`, `service:both`, `area:<fr-area>`, `type:feature`, `type:infra`, `type:test` |
| Milestones | GitHub Milestones M0 to M8 |
| Definition of done | Required checks green; traced `@US-` scenarios pass; affected docs updated; PR lists traced IDs; user approves |

## M0: Walking skeleton (DLV-10)
Together with CI-0 to CI-12 (M0 part).

| ID | Issue | Traces | Depends on |
|----|-------|--------|------------|
| M0-01 (#15) | Repository scaffold: `services/auth`, `services/todo`, `contracts` modules, `go.work`, Makefile | ARC-5 | CI-0 |
| M0-02 (#16) | Service skeleton (both): go-kit layers, config from env/Secrets, JSON logs with request IDs, `/healthz`, `/readyz`, `/metrics`; stub internal owns-team endpoint answering "no team" | ARC-6, ARC-14, ARC-4 | M0-01 |
| M0-03 (#17) | SQLite foundation: modernc driver, WAL, single write connection, goose runner, sqlc config, `Clock` interface | ARC-7, DBD-1, TST-2 | M0-02 |
| M0-04 (#18) | Valkey foundation: client, readiness check, 503 when unavailable | ARC-8, API-21 | M0-02 |
| M0-05 (#19) | Gherkin test setup: godog, spec-generated client, kin-openapi response validation, run-unique data helpers | TST-1, TST-2, TST-6 | M0-01 |
| M0-06 (#20) | API toolkit in `contracts`: problem+json errors, cursor pagination, ETag/If-Match (412/428), `/v1` routing, date and time formats (added by DLV-14) | API-2, FR-API-04–06, FR-API-08, FR-API-09 | M0-02 |
| M0-07 (#21) | Idempotency-Key and general rate-limit middleware (Valkey), 429 with `Retry-After` (added by DLV-14) | FR-API-03, FR-API-07, ARC-8, AP-1 | M0-04, M0-06 |

## M1: Accounts (DLV-10)

| ID | Issue | Traces | Depends on |
|----|-------|--------|------------|
| M1-01 (#22) | Auth schema migrations and repositories (users, recovery codes, outbox) | DBD-6, DBD-7 | M0-03 |
| M1-02 (#23) | Sign up with first recovery codes (argon2id) | FR-ACC-01, US-ACC-01 | M1-01 |
| M1-03 (#24) | Log in; log out (one or all); Valkey sessions; login rate limit; no username enumeration | FR-ACC-02, FR-ACC-03, US-ACC-02, US-ACC-03, ARC-2, ARC-8 | M1-02, M0-04 |
| M1-04 (#25) | Session-check middleware in `contracts`, shared by both services | ARC-2, API-19 | M1-03 |
| M1-05 (#26) | Change password; reset with a recovery code; regenerate codes | FR-ACC-04–06, US-ACC-04–06 | M1-04 |
| M1-06 (#27) | View and update profile with ETag | FR-ACC-07, US-ACC-07 | M1-04 |
| M1-07 (#28) | Outbox relay to `events:users` (`user.created`, `user.profile_updated`) | ARC-3, API-19, API-20 | M1-02, M0-04 |
| M1-08 (#29) | Delete account: owns-team check, `user.deleted` event, end all sessions. The "cannot delete while owning a team" scenario moves to M2, where the real endpoint exists (DLV-11). | FR-ACC-08, US-ACC-08, ARC-3, ARC-4 | M1-07 |

M1-02 to M1-08 also depend on M0-06 and M0-07 (DLV-14). M1 ends with CI-7, CI-8 and CI-11b.

## M2: Workspaces & membership (DLV-12)

| ID | Issue | Traces | Depends on |
|----|-------|--------|------------|
| M2-01 (#30) | Schema section 1 migrations and repositories: user copy, processed events, workspaces, memberships, invites, ownership transfers | DBD-8, DBD-9 | M0-03 |
| M2-02 (#31) | User-event consumer: consumer group, duplicate skipping, retries and dead-letter; create, update and anonymize the user copy | ARC-1, ARC-3, API-19, API-20, NF-D | M2-01, M1-07 |
| M2-03 (#32) | Personal workspace on first use; create team workspace; list my workspaces; members; settings with ETag | FR-WS-01–04, US-WS-01–04, ARC-4 | M2-02 |
| M2-04 (#33) | Invites: send, list mine, accept/decline, Owner list/revoke; limits (20 teams, 50 members); expiry on read | FR-WS-05–07, US-WS-05–07 | M2-03 |
| M2-05 (#34) | Leave; Owner removes a member; "former member" label (membership only; task clean-up in M4-03, DLV-13) | FR-WS-08, FR-WS-09, US-WS-08, US-WS-09, FM-1 | M2-03 |
| M2-06 (#35) | Ownership transfer: offer, accept/decline, withdraw | FR-WS-10, US-WS-10, US-WS-11, LV-4 | M2-05 |
| M2-07 (#36) | Delete and restore a team workspace | FR-WS-11, FR-WS-12, US-WS-12, US-WS-13, WS-1, WS-2 | M2-03 |
| M2-08 (#37) | Job runner (`RunDue(now)` loop): workspace purge, invite/transfer expiry sweep, processed-events clean-up | FR-WS-12, ARC-9, ARC-10, TST-10 | M2-07, M2-04 |
| M2-09 (#38) | Real internal owns-team endpoint (service secret); deferred US-ACC-08 scenario (DLV-11) | ARC-4, US-ACC-08 | M2-06 |

## M3: Tasks (DLV-12)
History entries written from here on (DLV-8).

| ID | Issue | Traces | Depends on |
|----|-------|--------|------------|
| M3-01 (#39) | Schema section 2 for tasks (open-task counters, `tasks_fts` and triggers); `history_events` and the history writer | DBD-3, DBD-4, DBD-5, DBD-10, DBD-11, FR-HIS-02 | M2-01 |
| M3-02 (#40) | Create (team or personal), view, list with default sort and pagination; open-task limit | FR-TSK-01, FR-TSK-02, US-TSK-01–03, TK-6, PR-6 | M3-01, M2-03 |
| M3-03 (#41) | Edit details with ETag; due date/time in workspace time zone; recalculate `due_at` on time-zone change | FR-TSK-03, FR-TSK-05, US-TSK-04, US-TSK-07, TZ-2, AP-4 | M3-02 |
| M3-04 (#42) | Status changes, guided transitions, Blocked reason and notice | FR-TSK-04, US-TSK-05, US-TSK-06 | M3-02 |
| M3-05 (#43) | Soft delete, trash, restore (rights, reset rules, limit) | FR-TSK-06–08, US-TSK-08–10, TR-1–3 | M3-04 |
| M3-06 (#44) | Task purge job with minimal `task.purged` record | FR-TSK-09, US-TSK-11, H-3 | M3-05, M2-08 |
| M3-07 (#45) | Record workspace history for the M2 membership actions (joins, leaves, removals, invites, transfers, settings) (added by DLV-15) | FR-HIS-05 | M3-01, M2-04–M2-07 |

## M4: Assignment & watchers (DLV-12)

| ID | Issue | Traces | Depends on |
|----|-------|--------|------------|
| M4-01 (#46) | Owner assign/reassign/unassign; self-assign (first wins); self-unassign; `assignmentType`; assignment history | FR-ASG-01–03, FR-ASG-06, US-ASG-01–04, US-ASG-07, ED-10 | M3-04 |
| M4-02 (#47) | Release requests: create, withdraw, approve/decline, Owner queue; cancelled on Done | FR-ASG-04, US-ASG-05, US-ASG-06 | M4-01 |
| M4-03 (#48) | Clean-up on assignee change; task clean-up when a member leaves or is removed (completes M2-05) | FR-ASG-05, FM-1, TR rules | M4-02, M2-05 |
| M4-04 (#49) | Watch, unwatch, watcher list | FR-ASG-07, US-ASG-08 | M3-02 |

## M5: Collaboration (DLV-16)

| ID | Issue | Traces | Depends on |
|----|-------|--------|------------|
| M5-01 (#50) | Schema section 3: comments, comment versions, mentions, links, checklist | DBD-12, DBD-13 | M3-01 |
| M5-02 (#51) | Comments: add, list, edit with versions, delete with text erased; personal notes-to-self | FR-COL-01–04, US-COL-01–04, US-COL-10, C-DEL | M5-01 |
| M5-03 (#52) | Recognise @mentions (notifications in M6) | FR-COL-05, US-COL-05 | M5-02 |
| M5-04 (#53) | Task links and web links: limits, duplicates, self-links | FR-COL-06, FR-COL-07, US-COL-06, US-COL-07 | M5-01 |
| M5-05 (#54) | Checklist: add, edit, remove, reorder, check/uncheck | FR-COL-08, FR-COL-09, US-COL-08, US-COL-09 | M5-01 |

## M6: History feeds, reminders & notifications (DLV-16)

| ID | Issue | Traces | Depends on |
|----|-------|--------|------------|
| M6-01 (#55) | Schema section 4: reminders, notifications, mutes | DBD-14, DBD-15 | M3-01 |
| M6-02 (#56) | Task history and workspace activity feed: filters, role visibility, deleted-task entries hidden, people shown correctly | FR-HIS-01, FR-HIS-03–07, US-HIS-01–05, VH-1, VH-2 | M3-07, M5-02 |
| M6-03 (#57) | Reminders: set, edit, delete; scheduler delivers exactly once; kept in step with the task | FR-NTF-01–03, US-NTF-01–04, ARC-9, TST-10 | M6-01, M2-08 |
| M6-04 (#58) | Create notifications for every NT-1 type, wired into M3–M5 actions | FR-NTF-04, US-NTF-05, DLV-13 | M6-01, M4-03, M5-03 |
| M6-05 (#59) | Notification list, unread count, mark read, muting, 90-day clean-up | FR-NTF-05, FR-NTF-06, US-NTF-06, US-NTF-07, RE-6 | M6-04 |

## M7: Views (DLV-16)

| ID | Issue | Traces | Depends on |
|----|-------|--------|------------|
| M7-01 (#60) | Task list filters | FR-VW-05, US-VW-05, VI-6 | M4-04 |
| M7-02 (#61) | Search: FTS5 trigram with 2-character fallback | FR-VW-06, US-VW-06, DBD-5 | M7-01 |
| M7-03 (#62) | Team dashboard and Owner workload | FR-VW-01, FR-VW-02, US-VW-01, US-VW-02, OD-1, DB-1 | M4-03 |
| M7-04 (#63) | Personal dashboard and "My work" (grouped paging) | FR-VW-03, FR-VW-04, US-VW-03, US-VW-04 | M7-01 |

## M8: Hardening & release (DLV-16)

| ID | Issue | Traces | Depends on |
|----|-------|--------|------------|
| M8-01 (#64) | `security.feature`: outsider 404 from the spec, 403, 401, 429, no enumeration, log scan | FR-API-01, FR-API-02, FR-API-07, US-API-01, US-API-02, US-API-07, TST-9 | M7 |
| M8-02 (#65) | Reliability tests: SQLite concurrency and failure, Valkey recovery, chaos step | TST-7, TST-8, NFR-REL | M6-03 |
| M8-03 (#66) | API-convention scenarios: retries, concurrent edits, errors, paging, versioning, dates | US-API-03–06, US-API-08, US-API-09 | M0-07, M7 |
| M8-04 (#67) | Load seed scripts and CI-10; manual release run; performance report | TST-3, DLV-5 | CI-8, M7 |
| M8-05 (#68) | Release documentation: README run guide, Swagger UI check, final traceability report (decision → FR → US → scenario → issue) | TRN-6, I-6 | M8-01–M8-04 |

Total: 68 issues (54 `M` issues + 14 CI/CD rows).
