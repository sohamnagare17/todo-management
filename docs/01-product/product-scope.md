# Product Scope

Approved V1 scope (approved 2026-12-21), V2 backlog, and non-goals. Decision IDs refer to [DECISION_LOG.md](../../DECISION_LOG.md). Who may do what is defined only in [roles-and-permissions.md](roles-and-permissions.md); terms are defined in [glossary.md](glossary.md).

## V1 features

### Tasks
- Fields: title, description, due date, priority, status, assignee (P2-A).
- **Due date:** a date with an optional time (V-DUE1); overdue is evaluated in the workspace time zone (V-DUE2); a date-only task is due at end of day (DUE-3).
- **Priority:** None / Low / Medium / High / Urgent; the default is None (PR-1, PR-2).
- **Statuses:** To Do, In Progress, Blocked (with a required reason), Done (V-S, V-S2).
- **Guided transitions**, including reopening (V-T).
- **Soft delete**, a trash view, and a **30-day** recovery period before permanent purge (T-SD, SF-3, TR-1, TR-2).

### Ownership and assignment
- A single assignee and multiple watchers (P2-A, P2-C).
- New team tasks start unassigned (T-C).
- Assignment, self-assignment, unassignment and the **request-unassignment** workflow: see [roles-and-permissions.md](roles-and-permissions.md#assignment-rules).
- Auto-watchers: creator, assignee and commenters (T-W2, C-N2).

### Reminders
- User-set reminders tied to due dates, delivered **in-app only** (P1-A, P1-CH).

### Visibility
- **Team dashboard:** status totals; overdue, blocked and urgent counts; named lists (overdue: title + assignee; blocked: title + assignee + reason; urgent) (V-D1, V-D2, PR-4).
- **Workload view** (Owner only): open, overdue and blocked tasks per Member (V-D1).
- **Personal dashboard:** the user's own statistics, across all their workspaces (V-D1, VI-2).
- **"My work":** assigned tasks across all workspaces, with an optional watched-tasks toggle; grouped into Overdue / Due today / Upcoming / No due date (MW-1 to MW-5).
- **Filters:** status, priority, assignee, creator, due date range, overdue, watched by me (SF-1).
- **Search:** title + description, within a workspace (SF-2).
- Paginated lists with a default sort (PR-6, SF-5).
- **Workspace activity feed** (OP-1).

### Context and collaboration
- **Comments,** with edit and delete rules (C-A1 to C-A8, C-DEL).
- **@mentions** in comments only (C-B1, C-B2).
- **Comment notifications** to watchers, deduplicated (C-N1 to C-N3).
- **Unified activity and edit history** per task (C-C, C-D, H-1 to H-4, T-U4).
- **Links:** "related to" task links and external URLs (C-F1 to C-F4).
- **Checklists** (C-G, C-G1 to C-G6).

### Teams and membership
- Personal and team workspaces (D3, PW-1 to PW-3).
- Invitees receive invitations as in-app notifications (INV-1).
- Invitations, leaving, removal, ownership transfer and workspace deletion: see [roles-and-permissions.md](roles-and-permissions.md#membership-lifecycle).

### Platform
- **Accounts and security:** sign-up and login with username + password (no email on accounts, EM-1), sessions, logout everywhere, password change, and password reset with one-time recovery codes instead of email (OP-1, AC-1, AC-2).
- **In-app notifications:** list, unread count, mark read / mark all read, mute by type (OP-1).
- **API quality:** rate limiting, idempotent requests, versioning, consistent errors (OP-1).

## Non-functional expectations (summary)
Detailed requirements: [non-functional-requirements.md](../02-requirements/non-functional-requirements.md).
- **Scale:** moderate; limits are 50 Members per team, 20 team workspaces per user, 10k open tasks per workspace (TK-5) (NF-1, NF-2).
- **Reliability:** on-time and non-duplicated reminders; a change and its history record succeed or fail together; safe retries; concurrent-edit detection (NF-R).
- **Security:** workspace isolation; server-side permission checks; no account enumeration; rate limiting (NF-S).
- **Data:** account deletion with anonymized team content; teams must be transferred or deleted first; purge after the recovery period (NF-D).
- **Design for later:** the task model must leave room for recurring tasks (RC-2).

## Engineering & delivery (Phase 3.5)
- **Stack:** Go, go-kit, Valkey, SQLite (TRN-2). **Services:** at least Auth and TODO (TRN-3).
- **Deployment:** local Kubernetes (kind, k3d or k3s) with CI/CD (TRN-7).
- **Documentation and tests:** OpenAPI + Swagger UI (TRN-6); Gherkin feature files, end-to-end tests, k6 load tests (TRN-4, TRN-5).
- Decisions: TRN-1 to TRN-11 in [DECISION_LOG.md](../../DECISION_LOG.md).

## V2 backlog (OP-2, RC-1, SF-4, C-E, C-F1, INV-6, P1-X)
Recurring tasks · labels/tags · attachments · email and webhooks (including email addresses on accounts, with verification; EM-1) · invite links and inviting non-users · bulk actions · export (CSV/JSON) · saved views · comment search · richer link types. · reminder extras: smart default reminders, daily/weekly digest, escalation, snooze, default-reminder preference, one-off overdue notice · fixed-clock-time reminders (RE-1)

## Dropped
- A separate "Today" view: covered by "My work" + priority + sort (OP-3).

## V1 non-goals (SC-1)
| # | Not in V1 |
|---|-----------|
| N1 | A user interface. The API is the product. (Swagger UI for API documentation is developer documentation, not a product UI; TRN-6.) |
| N2 | Billing, plans, payments |
| N3 | Single sign-on |
| N4 | Push notifications and email |
| N5 | Platform admin / support console |
| N6 | Roles beyond Owner and Member |
| N7 | Projects or folders inside a workspace |
| N8 | Offline support and sync |
| N9 | AI features |
| N10 | Multiple languages (English only) |
| N11 | Everything in the V2 backlog |
