# Functional Requirements (V1)

What the system shall do. Format and area order: REQ-1 in [DECISION_LOG.md](../../DECISION_LOG.md).

- Each requirement restates approved decisions; the **Source** column cites their IDs. Requirements never decide anything new.
- Who may perform an action is defined only in [roles-and-permissions.md](../01-product/roles-and-permissions.md). It is not repeated here.
- Terms follow the [glossary](../01-product/glossary.md).

| Area | Prefix | Status |
|------|--------|--------|
| 1. Accounts & security | ACC | ✅ Approved 2026-12-21 |
| 2. Workspaces & membership | WS | ✅ Approved 2026-12-21 |
| 3. Tasks & statuses | TSK | ✅ Approved 2026-12-21 |
| 4. Assignment & watchers | ASG | ✅ Approved 2026-12-21 |
| 5. Collaboration | COL | ✅ Approved 2026-12-21 |
| 6. History & activity feed | HIS | ✅ Approved 2026-12-21 |
| 7. Reminders & notifications | NTF | ✅ Approved 2026-12-21 |
| 8. Views | VW | ✅ Approved 2026-12-21 |
| 9. API conventions | API | ✅ Approved 2026-12-21 |

---

## 1. Accounts & security (ACC)

| ID | The system shall… | Key rules | Source |
|----|-------------------|-----------|--------|
| FR-ACC-01 | **Sign up** a user with username, display name, password and an optional time zone. | Username and display name follow FL-1; password follows ACS-1. Time zone defaults to UTC. Creates the user's **personal workspace**. Returns **10 recovery codes, shown only once**. A taken username is reported (ACS-6). | EM-1, FL-1, TZ-2, D3, AC-2, ACS-1, ACS-6 |
| FR-ACC-02 | **Log in** with username and password, creating a session. | The username ignores letter case. A wrong username and a wrong password return the **same error**. Rate-limited. | EM-1, NF-S (S3, S4), ACS-7 |
| FR-ACC-03 | **Log out** the current session, or **all** of the user's sessions. | Sessions end after 30 days of inactivity. | OP-1, ACS-2 |
| FR-ACC-04 | **Change the password** of a logged-in user. | Requires the current password. Ends all the user's **other** sessions. | AC-1, ACS-1, ACS-3 |
| FR-ACC-05 | **Reset a forgotten password** with username, one unused recovery code and a new password. | The code is used up. **All sessions end.** Any failure returns one generic error. Rate-limited. | AC-1, AC-2, NF-S (S3, S4) |
| FR-ACC-06 | **Regenerate recovery codes** for a logged-in user. | Requires the password. The old set stops working. The new set is shown only once. | AC-2 |
| FR-ACC-07 | Let a user **view and update their profile**: display name and time zone. | The username cannot be changed. | TZ-2, FL-1, ACS-4 |
| FR-ACC-08 | **Delete an account.** | Requires the password. Refused while the user owns a team workspace (transfer or delete it first). Deletion is **immediate and permanent**: the personal workspace is removed; in team workspaces the user's tasks are unassigned and their content is shown as "deleted user"; their reminders are cancelled; their received invites, ownership offers to them and pending unassignment requests are cancelled; all sessions end. | NF-D (D1, D2), RM-2, ACS-5, ACS-8 |

---

## 2. Workspaces & membership (WS)

| ID | The system shall… | Key rules | Source |
|----|-------------------|-----------|--------|
| FR-WS-01 | **Create a team workspace** with a name and an optional time zone. | The creator becomes the **Owner**. The time zone defaults to the Owner's. A user can belong to at most **20 team workspaces**. Name follows FL-1. | D4, TZ-1, FL-1, NF-2 |
| FR-WS-02 | **List the user's workspaces** (personal and team), with the user's role in each. | A deleted team workspace is listed only to its Owner, marked as deleted. | D3, WS-2 |
| FR-WS-03 | **Show a workspace's members** and their roles. | Visible to all workspace members. | V-P1 |
| FR-WS-04 | **Update workspace settings**: name and time zone. | A time zone change keeps due dates' calendar date and time, and is recorded in workspace history. | TZ-1, TZ-2, WSM-1 |
| FR-WS-05 | **Invite a user by username** to a team workspace. | One pending invite per person; inviting an existing member is rejected; an unknown username returns "user not found". Refused if members plus pending invites would exceed **50**. The invitee is notified in-app. | INV-1, INV-3, EM-1, NF-2, WSM-2, WSM-3 |
| FR-WS-06 | Let a user **list, accept or decline** the invites they received. | Accepting is refused if the user already belongs to 20 team workspaces. The Owner is notified of the outcome. | INV-1, INV-4, WSM-3 |
| FR-WS-07 | Let the Owner **list and revoke** pending invites. | Invites **expire after 7 days**. | INV-2 |
| FR-WS-08 | Let a member **leave** a team workspace. | The Owner must transfer ownership first. The leaver's tasks are auto-unassigned (system action) and their reminders cancelled. The Owner is notified. | LV-1, LV-3, ED-9, RM-2 |
| FR-WS-09 | Let the Owner **remove a Member**. | Same cleanup as leaving. The removed person is notified. Other members see "X is no longer a member". | LV-2, ED-9, RM-2, VH-2 |
| FR-WS-10 | Support **ownership transfer**: request, accept or decline, withdraw. | One pending transfer at a time; auto-cancelled if the target leaves or is removed. The old Owner becomes a Member. Requests **expire after 7 days**; the Owner is notified of acceptance or decline. | LV-4, LV-6, WSM-4 |
| FR-WS-11 | Let the Owner **delete a team workspace** (soft delete). | Members can no longer open it; its reminders and notifications stop; its pending invites and ownership transfer are cancelled. | LV-5, LV-7, WS-2, WSM-5 |
| FR-WS-12 | Let the Owner **restore a deleted workspace** within 30 days, and **purge** it permanently afterwards. | The purge removes everything in it. | WS-1, WS-2 |

A personal workspace can't gain members or be deleted on its own; it is removed only with its account (PW-2, FR-ACC-08).

---

## 3. Tasks & statuses (TSK)

| ID | The system shall… | Key rules | Source |
|----|-------------------|-----------|--------|
| FR-TSK-01 | **Create a task** with a title and, optionally, a description, due date and priority. | **Team tasks start unassigned**; personal tasks are assigned to their creator. Status starts at **To Do**; priority defaults to **None**. Fields follow FL-1. Refused if the workspace already has **10,000 open tasks** (To Do, In Progress, Blocked); the limit is enforced atomically. | T-C, PW-1, PR-1, PR-2, V-DUE1, FL-1, NF-2, TK-5, TK-7 |
| FR-TSK-02 | **View a task** and **list a workspace's tasks**. | Lists are paginated; the default sort is priority (Urgent first), then due date (soonest first), then creation date. Filters and search: see area 8 (VW). | V-P1, PR-6, SF-5 |
| FR-TSK-03 | **Edit a task's details**: title, description, due date, priority. | Recorded in history (short fields with before/after values; the description as "description changed"). An edit based on an **outdated version** of the task is **rejected as a conflict**. Done tasks can be edited; deleted tasks cannot. | T-E, PR-3, PR-5, H-2, NF-R (R4), TK-1 |
| FR-TSK-04 | **Change a task's status** along the guided transitions. | To Do→In Progress; In Progress→Blocked / Done / To Do; Blocked→In Progress / To Do; Done→To Do (reopen). **Blocked requires a reason** (FL-1), visible to everyone who can see the task; setting it returns a notice that the reason is visible to the team. The reason can be changed while the task stays Blocked (history keeps previous and new). Leaving Blocked clears the active reason; history keeps it. A reopen keeps the assignee and is refused at the 10,000 open-task limit. | V-S, V-S2, V-T, T-S, DB-1, TK-6, TK-7 |
| FR-TSK-05 | **Handle due dates** as a date with an optional time, evaluated in the workspace time zone. | A date-only task is due at **end of day**. A past due date is accepted. A task is **overdue** when its due date has passed and its status is not Done; a task with no due date is never overdue. | V-DUE1, V-DUE2, DUE-3, OD-1, TK-2 |
| FR-TSK-06 | **Soft-delete a task.** | It disappears from lists, dashboards and search; its reminders are paused; links to it are hidden. | T-D, T-SD, RM-2, C-F2 |
| FR-TSK-07 | **List the trash.** | Visible to all workspace members. Shows who deleted each task, when, and the days left before purge. Most recently deleted first. | TR-1, TR-2, TK-4 |
| FR-TSK-08 | **Restore a deleted task.** | The assignee is kept only if still a member; otherwise the task returns to the unassigned pool and resets to To Do. Reminders resume; any whose time passed while the task was deleted are skipped. A restore that makes the task open is refused at the 10,000 open-task limit; a task that stays Done uses no slot. | TR-1, TR-3, ED-11, T-U5, RM-2, TK-7 |
| FR-TSK-09 | **Purge a task permanently** 30 days after deletion. | Its history is purged too; a minimal "task deleted" record remains at workspace level. | TR-2, H-3, NF-D (D3) |

Tasks can't be moved between workspaces in V1 (TK-3).

---

## 4. Assignment & watchers (ASG)

Team workspaces only; a personal workspace has no assignment changes or watchers (PW-2). Only current members can be assigned, and assignment and watching can't change on a deleted task (AS-4, AS-5).

| ID | The system shall… | Key rules | Source |
|----|-------------------|-----------|--------|
| FR-ASG-01 | Let the Owner **assign, reassign or unassign** any task. | An assignment the Owner makes to someone else is **Owner-assigned** (locked); re-assigning a self-assigned task to the same Member locks it too. A direct reassignment **keeps the status**. The Owner may change the assignment of a Done task (it stays Done). The Member who gains or loses the task is notified. | P2-R, ED-1, ED-3, T-N1, AS-1, AS-2 |
| FR-ASG-02 | Let a member **self-assign** an unassigned task. | If two people try at once, the first succeeds and the second gets "already taken". | P2-R, T-C, ED-10 |
| FR-ASG-03 | Let an assignee **unassign themselves** from a **self-assigned** task. | Not allowed on Done tasks. The task returns to the pool and resets to To Do. The Owner is notified. | T-U2, T-U3, T-U5, ED-8 |
| FR-ASG-04 | Support **unassignment requests** on Owner-assigned tasks: create (with a reason), withdraw, approve, decline. | One pending request per task; not allowed on Done tasks. Approval returns the task to the pool and resets it to To Do. Auto-cancelled if the task is completed, deleted or reassigned. The Owner is notified of new requests; the Member of the decision. | T-U6, T-U7, AS-6 |
| FR-ASG-05 | **Clean up on assignee change.** | The previous assignee's reminders on the task are cancelled; they keep watching. The new assignee becomes a watcher. | ED-6, ED-7, T-W2 |
| FR-ASG-06 | **Record every assignment change** with who made it (a user or "system"). | Covers assignments, unassignments, request steps and auto-unassignment on leaving or removal. | T-U4, ED-9 |
| FR-ASG-07 | Let a member **watch or unwatch** a task, for themselves only. | The creator, the assignee and commenters watch automatically. The watcher list is visible to all workspace members. Watch events are not recorded in history. Watchers aren't notified about a task while it is deleted. | T-W1, T-W2, C-N2, P2-W, H-1, AS-3, AS-4 |

---

## 5. Collaboration (COL)

In a personal workspace, comments are **notes to self**: no notifications, no mentions (PW-1, PW-2). A deleted task is frozen: no comments, links or checklist changes until it is restored (CO-3). Comments are a flat list, with no replies or threads (CO-2).

| ID | The system shall… | Key rules | Source |
|----|-------------------|-----------|--------|
| FR-COL-01 | **Add a comment** to a task. | Follows FL-1; allowed on Done tasks. The commenter starts watching the task. All watchers except the commenter are notified, one notification per person per event. | C-A1, C-A7, C-N1, C-N2, C-N3, FL-1 |
| FR-COL-02 | **List a task's comments.** | Oldest first, paginated. Deleted comments appear as "Comment deleted"; edited comments show "Edited". | C-A4, C-A6, SF-5, CO-2 |
| FR-COL-03 | Let the author **edit a comment**. | No time limit. Earlier versions are kept in history. Only newly added mentions notify. | C-A2, C-A5, C-A8, C-B1 |
| FR-COL-04 | Let the author or the Owner **delete a comment**. | The content **and all earlier versions are erased**; history keeps only "comment by X deleted by Y at time Z". | C-A3, C-A4, C-DEL |
| FR-COL-05 | **Recognise @mentions** (`@username`) in comments. | Only current members can be mentioned; anything else stays plain text. Self-mentions don't notify. A mention doesn't make someone a watcher. No @all. Mentions of people who later leave become plain text. | C-B1, C-B2, CO-1 |
| FR-COL-06 | **Link related tasks** ("related to"): add and remove. | Same workspace only; no self-links or duplicates. Shown from both sides; hidden while the linked task is deleted. | C-F1, C-F2, C-F4, CO-5 |
| FR-COL-07 | **Attach external URLs**: add and remove. | `http` or `https` only; format-checked, never fetched, no previews; up to 2,048 characters. At most **50 links per task** (tasks and URLs together). | C-F3, C-F4, FL-1, CO-4, CO-5 |
| FR-COL-08 | **Manage a checklist**: add, edit, remove and reorder items. | Up to 50 items of up to 200 characters. Additions, removals and text edits (before/after) are recorded in history; reordering is not. | C-G, C-G1, C-G6, CO-6 |
| FR-COL-09 | **Check and uncheck checklist items.** | Recorded in history. Checking every item doesn't complete the task. A task can be Done with unchecked items; history notes "x of y done". Items stay checked on reopen. | C-G2, C-G3, C-G4, C-G5, CO-6 |

---

## 6. History & activity feed (HIS)

History has no time limit: entries last as long as their task or workspace (HI-3).

| ID | The system shall… | Key rules | Source |
|----|-------------------|-----------|--------|
| FR-HIS-01 | **Record task history** for every meaningful change. | Each entry has an actor (a user or "system") and a time. Short fields (title, due date, priority, status, assignee) record before/after values; the description records only "description changed". Watch events are not recorded. | C-C, C-D, H-1, H-2, H-4, T-U4, CO-6 |
| FR-HIS-02 | **Save a change and its history entry together.** | If either fails, both fail. | NF-R (R2) |
| FR-HIS-03 | **Show a task's history.** | Visible to everyone who can see the task. Newest first, paginated. Readable (read-only) while the task is in the trash. | H-4, SF-5, HI-6 |
| FR-HIS-04 | **Keep history append-only**, except for the approved exceptions. | Exceptions: deleted comment content is erased (C-DEL); a purged task's history goes with it (H-3); deleted accounts are anonymized (NF-D). | H-4, C-DEL, H-3, NF-D |
| FR-HIS-05 | **Record workspace history.** | Invites, joins, leaves, removals, ownership transfers, time zone changes, and minimal "task deleted" records. | INV-5, LV-8, TZ-2, H-3 |
| FR-HIS-06 | **Provide a workspace activity feed.** | Task events from the whole workspace plus membership events. All members see neutral membership events; **only the Owner** sees invite details and removals (others see "X is no longer a member"). Entries are **summaries without comment text**. A deleted task's entries are hidden while it is in the trash, return on restore and disappear on purge. Filterable by task, person and event type. Newest first, paginated. A personal workspace's feed shows only the user's own task events. | OP-1, VH-1, VH-2, HI-1, HI-2, HI-4, HI-5 |
| FR-HIS-07 | **Show people correctly** in history and the feed. | Current member: name. Former member: "Name (former member)". Deleted account: "deleted user". | FM-1, NF-D |

---

## 7. Reminders & notifications (NTF)

| ID | The system shall… | Key rules | Source |
|----|-------------------|-----------|--------|
| FR-NTF-01 | Let a user **set, edit and delete reminders** on a task, for themselves only. | Personal: nobody else sees them; only the setter is notified, in-app. Always **relative to the due date**, from "at due time" to "30 days before"; a task without a due date can't have reminders. A reminder whose time has already passed can't be created. At most **5 per person per task**. For a date-only task, reminders are calculated from 09:00 on the due day (workspace time zone). Not on Done or deleted tasks (RE-8). | P1-A, P1-CH, RM-1, DUE-3, RE-1, RE-4, RE-5, RE-8 |
| FR-NTF-02 | **Deliver reminders on time.** | Within about a minute of the scheduled time; never twice. | NF-R (R1) |
| FR-NTF-03 | **Keep reminders consistent with the task.** | When the due date moves, reminders move with it; when it is removed, they are cancelled. No reminders are sent while the task is Done; on reopen, future reminders resume. Cancelled when the setter (as assignee) is unassigned or leaves the workspace. Paused while the task is deleted; on restore they resume, skipping any whose time passed. | ED-7, RM-2, RE-2, RE-3 |
| FR-NTF-04 | **Create in-app notifications** for each notification type in NT-1. | One per person per event; nobody is notified of their own action. Overlapping types collapse into the most specific; suppressed only if all applicable types are muted. | NT-1, NT-2, C-N3, T-N1 |
| FR-NTF-05 | **List notifications**, show the **unread count**, and **mark one or all as read**. | Newest first, paginated. Notifications are deleted after **90 days** (history keeps the events). A notification about a task that is now deleted or out of reach stays listed, but opening it shows "no longer available" and reveals nothing current. | OP-1, SF-5, RE-6, RE-7 |
| FR-NTF-06 | Let a user **mute or unmute notification types**. | Only the types NT-1 lists as mutable; applies to all workspaces. Muted notifications are left out of the list and unread count; events still appear in history. | NT-1 |

---

## 8. Views (VW)

Deleted tasks never appear in these views, only in the trash (FR-TSK-07). Lists are paginated with the PR-6 default sort.

| ID | The system shall… | Key rules | Source |
|----|-------------------|-----------|--------|
| FR-VW-01 | Provide a **team dashboard** to all workspace members. | Totals by status; overdue, blocked, urgent and **unassigned** counts; tasks **completed in the last 7 days**. **Named lists:** overdue (title + assignee), blocked (title + assignee + reason), urgent. Tasks with no assignee appear as "Unassigned". Each list shows the 10 most urgent with a paginated "see all". | V-D1, V-D2, PR-4, DB-1, OD-1, VI-3 |
| FR-VW-02 | Provide a **workload view** to the Owner. | Open, overdue and blocked counts **per member**, including the Owner, plus an "Unassigned" row; most open tasks first. | V-D1, VI-4 |
| FR-VW-03 | Provide a **personal dashboard**. | The same totals as the team dashboard, for **the user's assigned tasks across all their workspaces**, with a workspace filter. | V-D1, VI-2 |
| FR-VW-04 | Provide **"My work"**. | Tasks assigned to the user across all their workspaces, with a toggle to include watched tasks. Grouped into Overdue / Due today / Upcoming (every future due date, soonest first) / No due date. Overdue follows each task's workspace time zone; "Due today" follows the user's. Each task shows its workspace. Supports VW-05 filters, a workspace filter and VW-06 search. | MW-1 to MW-5, VI-1 |
| FR-VW-05 | **Filter task lists.** | Status, priority, assignee (including "unassigned" and "me"), creator, due date range, overdue, watched by me; combinable. Personal workspaces offer the same filters except assignee, creator and watched. | SF-1, VI-6 |
| FR-VW-06 | **Search tasks** by title and description. | Within one workspace or within "My work". Ignores letter case; matches any part of a word; needs at least 2 characters. | SF-2, SF-5, MW-3, VI-5 |

---

## 9. API conventions (API)

What the API promises to every client. How it is expressed (URL shapes, status codes, header names) belongs to the API design phase (PH-1).

| ID | The system shall… | Key rules | Source |
|----|-------------------|-----------|--------|
| FR-API-01 | **Isolate workspaces.** | A request for anything in a workspace the user doesn't belong to gets the **same "not found" response** as something that doesn't exist. | NF-S (S1) |
| FR-API-02 | **Check permissions server-side** on every action. | According to [roles-and-permissions.md](../01-product/roles-and-permissions.md); the client is never trusted. | NF-S (S2) |
| FR-API-03 | **Make retries safe.** | A request that creates something can carry a client-chosen **idempotency key**; a repeat returns the original result. Keys are remembered for **24 hours**; reusing a key with a different request is rejected. | NF-R (R3), OP-1, AP-1 |
| FR-API-04 | **Detect concurrent edits.** | An update states the version it is based on; an outdated version gets a **conflict** error. | NF-R (R4), FR-TSK-03 |
| FR-API-05 | **Return consistent errors.** | Every error has a stable machine-readable **code**, a readable **message**, and **per-field details** for validation errors. | OP-1 |
| FR-API-06 | **Paginate every list.** | Default page size **20**, maximum **100**; each page says whether more results exist. | SF-5, AP-2 |
| FR-API-07 | **Rate-limit requests.** | Stricter limits on sign-up, login and password reset. An over-limit error says **when to retry**. Exact numbers are set during architecture. | NF-S (S4), OP-1 |
| FR-API-08 | **Version the API.** | Breaking changes only in a new API version; additive changes may go into the current one. Product V1 ships **API version 1**. | OP-1, AP-3 |
| FR-API-09 | **Exchange dates and times unambiguously.** | Times use a standard format that includes the time zone; date-only due dates are sent as plain dates. | V-DUE1, AP-4 |
