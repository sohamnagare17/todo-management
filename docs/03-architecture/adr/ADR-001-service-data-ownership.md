# ADR-001: Service data ownership (Auth vs TODO)

- **Status:** Accepted (2026-12-22)
- **Decision ID:** ARC-1 in [DECISION_LOG.md](../../../DECISION_LOG.md)
- **Related:** TRN-3 (two services), NFR-PERF-01, ACS-5, ACS-8, NF-D (D1, D2), TZ-1, EM-1

## Context
The application has an Auth Service and a TODO Service (TRN-3). Login data clearly belongs to Auth and workspace data to TODO. The user's profile (username, display name, time zone) is owned by one service but needed constantly by TODO: names in history and dashboards, time zones for "My work" and new workspaces, usernames for invites and @mentions.

## Options considered
- **A. Profile in TODO:** splits a user across two services; sign-up writes to both and can half-fail.
- **B. Auth owns the profile; TODO calls Auth on every use:** one source of truth, but TODO becomes slow and fails whenever Auth is down.
- **C. Auth owns the profile; TODO keeps a read-only copy updated from Auth's user events.** (chosen)

## Decision
- **Auth Service owns:** accounts, usernames, password hashes, recovery codes, sessions, and the profile (display name, time zone).
- **TODO Service owns:** workspaces, membership, invitations, tasks, assignment, watchers, comments, links, checklists, history, activity feed, reminders, notifications and views.
- Auth **publishes user events** (user created, profile changed, user deleted). TODO keeps a **read-only copy** of the user details it needs (user ID, username, display name, time zone) and reads only that copy. TODO never changes it.

## Consequences
- TODO stays fast and keeps working if Auth is briefly unavailable.
- The copy may lag briefly after a profile change (eventual consistency).
- These approved rules become reactions to Auth events, designed in the next architecture questions:
  - creating the personal workspace at sign-up;
  - account-deletion cleanup (NF-D, ACS-8);
  - refusing deletion while the user owns a team (D2), which needs Auth to ask TODO before deleting.
- Reliable event delivery between the services must be designed (Q18).
