# Decision Log

Central register of project decisions. Detailed descriptions live in the linked documents. This log is the authority on **status**.

## Conventions
- **Status:** `Proposed` (under discussion) · `Delegated` (minor detail decided by Claude under the user's delegation, open to veto) · `Approved` (explicitly approved by the user).
- **Origin notes:** `Approved (origin: Delegated)` marks a decision first made by Claude under delegation; `Approved (origin: Proposed default)` or `(origin: Proposed, approved with V1 scope)` marks a recommendation the user did not approve individually. All of them became Approved when the user explicitly approved the complete revised V1 scope on 2026-12-21.
- **IDs:** original IDs from the discussion are preserved. IDs marked **†** were assigned while writing this log, for decisions that were agreed without an ID (the original reference is given in the decision text).
- **Phase / Date:** given on every row. All Product Discovery decisions were made and approved on **2026-12-21**, in a single session.
- **History notes:** when a decision's text is refined, amended or corrected, the row keeps its ID and records the change in a *History:* note.

---

## 1. Product foundation

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| D1 | The project is a **real product** usable by real users, not only a portfolio or learning piece. | Approved | Shapes priorities towards realism and real user needs. | — | Product Discovery | 2026-12-21 |
| D2 | It serves **both individuals and teams** from day one. | Approved | User's target audience. | D3 | Product Discovery | 2026-12-21 |
| D3 | Every user has a **private personal workspace** and can create or join **team workspaces**. | Approved | One consistent model for both audiences. | D2, PW-1 | Product Discovery | 2026-12-21 |
| D4 | Team roles are **Owner + Member**; the creator of a team workspace automatically becomes its Owner. | Approved | Simplest role model that still gives control. | LV-3 | Product Discovery | 2026-12-21 |
| D5 | Focus problems: **#1 forgetting things, #2 unclear ownership, #3 no visibility, #5 scattered context**. Problems #4 (repetitive work) and #6 (prioritization overload) were parked; see RC-1 and OP-3 for how they were resolved. | Approved | Keeps V1 aimed at the most important pain points. | RC-1, OP-3 | Product Discovery | 2026-12-21 |

## 2. Reminders and due dates (Problem 1)

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| P1-A | Forgetting is addressed by **due dates + user-set reminders**. | Approved | The baseline users expect; keeps V1 simple. | P1-CH | Product Discovery | 2026-12-21 |
| P1-CH | Reminder delivery is **in-app only**; email and webhooks are not in V1. | Approved | Avoids external delivery integrations in V1. | OP-2, SC-1 | Product Discovery | 2026-12-21 |
| P1-X† | The other Problem 1 approaches discussed (smart default reminders, daily/weekly digest, escalation, snooze, an optional default-reminder preference, a one-off overdue notice) are **not in V1**. They are in the **V2 backlog** (OP-2). | Approved | Kept V1 small. *History:* originally parked without a V2 placement; added to the V2 backlog on 2026-12-21, resolving Q3 (user-approved). | P1-A, OP-2 | Product Discovery | 2026-12-21 |
| V-DUE1 | A due date is a **date with an optional time**. | Approved | Flexible; matches common expectations. | V-DUE2, DUE-3 | Product Discovery | 2026-12-21 |
| V-DUE2 | "Overdue" is evaluated in the **workspace time zone** set by the Owner; personal workspaces use the user's own time zone. | Approved | One shared view of "overdue" per team. | MW-4 | Product Discovery | 2026-12-21 |
| DUE-3 | A date-only task is due at **end of day** in the workspace time zone; a reminder set relative to a date-only task is calculated from **09:00** that day. | Approved (origin: Delegated) | Reminders need a time to calculate from. | V-DUE1 | Product Discovery | 2026-12-21 |
| TZ-1 | A new team workspace **copies the Owner's time zone** when it is created; the Owner can change it later. | Approved | Correct for most teams immediately, with nothing extra to enter. Resolves Q5. | V-DUE2 | Feature Definition | 2026-12-21 |
| TZ-2 | Time zone details: each user has a **profile time zone**, set at sign-up, defaulting to **UTC** if not given, changeable at any time; when a workspace's time zone changes, existing due dates **keep their calendar date and time** in the new zone, and the change is recorded in workspace history. | Delegated | Needed for V-DUE2 and TZ-1 to work. | TZ-1, V-DUE2, MW-4 | Feature Definition | 2026-12-21 |
| RM-1 | **Reminders on team tasks are personal:** anyone who can see a task can set reminders on it **for themselves only**; only the person who set a reminder is notified, and nobody else sees it. | Approved | A reminder is a personal "don't let me forget" tool; avoids nagging others. Resolves Q2. | P1-A, ED-7, V-P1 | Feature Definition | 2026-12-21 |
| RM-2 | Reminder cleanup: a person's reminders on a workspace's tasks are cancelled when they **leave or are removed** (extends ED-7, which covers only the previous assignee); reminders on a **soft-deleted** task are paused and resume if it is restored (a reminder whose time passed while deleted is skipped). | Approved | Keeps reminders consistent with membership and soft delete. | RM-1, ED-7, LV-1, LV-2, TR-2 | Feature Definition | 2026-12-21 |

## 3. Ownership and assignment (Problem 2)

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| P2-A | Each task has **at most one assignee**. | Approved | Clear accountability. | P2-C | Product Discovery | 2026-12-21 |
| P2-C | Tasks can have **multiple watchers**. | Approved | Shared awareness without shared responsibility. | T-W1 | Product Discovery | 2026-12-21 |
| P2-R | **Members can self-assign; only the Owner can assign tasks to others.** *History:* first proposed as "only the Owner assigns"; refined in the same session to allow self-assignment. | Approved | Avoids an Owner bottleneck while keeping control. | T-C, T-U1, T-U2 | Product Discovery | 2026-12-21 |
| P2-W | Any Member can watch any task in their workspace. | Approved | Follows from team transparency. | V-P1, T-W1 | Product Discovery | 2026-12-21 |
| T-S | Team task **status** can be changed only by **the assignee and the Owner**. *Consequence:* an unassigned task's status can be changed only by the Owner. | Approved | Accountability for progress. | C-G2 | Product Discovery | 2026-12-21 |
| T-E | Team task **details** can be edited by **the creator, the assignee and the Owner** (the creator keeps this right even after the task is assigned to someone else). | Approved | People closest to the task can refine it; changes are visible in history. | C-D, PR-3, C-F4, C-G1 | Product Discovery | 2026-12-21 |
| T-D | Team tasks can be **deleted** by **the creator, the assignee and the Owner**. | Approved | Mirrors edit rights; risk reduced by soft delete. | T-SD | Product Discovery | 2026-12-21 |
| T-SD | Deletion is a **soft delete**. | Approved | Recoverable mistakes. | TR-1, TR-2 | Product Discovery | 2026-12-21 |
| T-C | Any Member can create team tasks; new tasks **start unassigned** (the creator may self-assign immediately). | Approved | Supports the unassigned pool. | P2-R | Product Discovery | 2026-12-21 |
| T-W1 | Watching is **self-service**: Members watch and unwatch only themselves. | Approved | Nobody is subscribed without consent. | P2-C | Product Discovery | 2026-12-21 |
| T-W2 | The **creator and assignee are auto-watchers**; they can unwatch. | Approved | People involved don't miss updates. | C-N2 | Product Discovery | 2026-12-21 |
| T-U1 | An **Owner-assigned** task cannot be unassigned by its Member; only the Owner can change it. | Approved | Respects the Owner's assignment decision. | ED-3, T-U6 | Product Discovery | 2026-12-21 |
| T-U2 | A **self-assigned** task can be unassigned by its Member and returns to the unassigned pool. | Approved | Members can back out of work they claimed. | T-U5 | Product Discovery | 2026-12-21 |
| T-U3 | The Owner receives an in-app notification on self-unassignment. | Approved | Owner keeps visibility. | — | Product Discovery | 2026-12-21 |
| T-U4 | Assignment history records every change, including **who made each assignment** ("assigned by"). | Approved | Needed to apply T-U1/T-U2; accountability. | C-C | Product Discovery | 2026-12-21 |
| T-U5 | A task returning to the unassigned pool **resets to To Do** (recorded in history). | Approved | No task stays "In Progress" with no owner. | V-T | Product Discovery | 2026-12-21 |
| T-U6 | A Member can **request unassignment** from an Owner-assigned task; the Owner is notified and **approves** (the task returns to the pool and resets to To Do) or **declines** (the Member keeps it). | Approved | A formal way out for stuck Members. | T-U7 | Product Discovery | 2026-12-21 |
| T-U7† | Unassignment request rules (originally the unnumbered "details to settle" for T-U6): one pending request per task; a reason is required; the request is auto-cancelled if the task is completed, deleted or reassigned; the Member can withdraw it; it stays pending indefinitely; the Member is notified of the decision; every request and decision is recorded in history. | Approved (origin: Proposed details, approved with V1 scope) | Makes the workflow unambiguous. | T-U6 | Product Discovery | 2026-12-21 |
| T-N1 | Members are notified in-app when the Owner **assigns** them a task or **removes** them from one. | Approved | No silent assignment. | — | Product Discovery | 2026-12-21 |
| ED-1† | (Originally "default 1") The Owner re-assigning a self-assigned task to the same Member makes it Owner-assigned and therefore locked. | Approved (origin: Proposed default) | Lets the Owner formalize ownership. | T-U1 | Product Discovery | 2026-12-21 |
| ED-3† | (Originally "default 3") The lock applies to any assignment made by someone other than the assignee, including after an ownership transfer. | Approved (origin: Proposed default) | A stable rule independent of who is Owner now. | T-U1, LV-4 | Product Discovery | 2026-12-21 |
| ED-6† | (Originally "default 6") A previous assignee keeps watching after unassignment, and can unwatch. | Approved (origin: Proposed default) | Keeps context for the person who worked on it. | T-W2 | Product Discovery | 2026-12-21 |
| ED-7† | (Originally "default 7") Reminders set by the previous assignee on that task are cancelled on unassignment. | Approved (origin: Proposed default) | Avoids stale reminders. | P1-A | Product Discovery | 2026-12-21 |
| ED-8† | (Originally "default 8") A Member cannot unassign themselves from a **Done** task. | Approved (origin: Proposed default) | Keeps history truthful. | T-U2 | Product Discovery | 2026-12-21 |
| ED-9† | (Originally "default 9") Removing a Member auto-unassigns all their tasks (recorded as a system action), and the Owner is notified. | Approved (origin: Proposed default) | No orphaned tasks. | LV-1, LV-2 | Product Discovery | 2026-12-21 |
| ED-10† | (Originally "default 10") If two Members self-assign the same task at the same time, the first succeeds and the second gets an "already taken" error. | Approved (origin: Proposed default) | Deterministic concurrency behaviour. | NF-R | Product Discovery | 2026-12-21 |
| ED-11† | (Originally "default 11") A restored task keeps its assignee only if that person is still a Member; otherwise it returns to the unassigned pool. | Approved (origin: Proposed default) | Consistent with membership. | TR-1 | Product Discovery | 2026-12-21 |

## 4. Statuses, priority and visibility (Problem 3)

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| V-S | Statuses: **To Do, In Progress, Blocked, Done**; Blocked **requires a reason**. | Approved | Shows why work stalls. | V-T | Product Discovery | 2026-12-21 |
| V-S2† | (Originally unnumbered "suggested defaults" for V-S) The block reason is visible to everyone who can see the task and is recorded in history; leaving Blocked clears the active reason, but history keeps it; personal workspaces use the same statuses. | Approved (origin: Proposed default) | Consistency and transparency. | V-S, V-P1 | Product Discovery | 2026-12-21 |
| V-T | Guided transitions: To Do→In Progress; In Progress→Blocked / Done / To Do; Blocked→In Progress / To Do; Done→To Do (reopen). **To Do→Done and To Do→Blocked are not allowed.** A reopen keeps the current assignee. A system reset to To Do (T-U5) bypasses these rules. | Approved | Prevents nonsense states; supports reopening. | T-U5 | Product Discovery | 2026-12-21 |
| PR-1 | Priority levels: **None / Low / Medium / High / Urgent**. | Approved | Urgent works as an escape valve. | PR-2 | Product Discovery | 2026-12-21 |
| PR-2 | New tasks default to priority **None**. | Approved | Unprioritized work stays visible as such. | — | Product Discovery | 2026-12-21 |
| PR-3 | Priority is set by **the creator, the assignee and the Owner** (team); by the user (personal). | Approved | Same as edit rights. | T-E | Product Discovery | 2026-12-21 |
| PR-4 | **Urgent** tasks appear on the team dashboard alongside overdue and blocked; no extra notifications. | Approved | Visibility without more notifications. | V-D2 | Product Discovery | 2026-12-21 |
| PR-5 | Priority changes are recorded in history with before/after values. | Approved (origin: Delegated) | Follows from H-2. | H-2 | Product Discovery | 2026-12-21 |
| PR-6 | Default sort: priority (Urgent first), then due date (soonest first), then creation date. | Approved (origin: Delegated) | A sensible default ordering. | SF-5 | Product Discovery | 2026-12-21 |
| V-P1 | **All tasks in a team workspace are visible to all workspace members (Owner and Members)**; there are no private team tasks. *History:* wording clarified per Q13 (user-approved, 2026-12-21); meaning unchanged. | Approved | Transparency and collaboration are product goals. | V-D2 | Product Discovery | 2026-12-21 |
| V-D1 | Three views: **team dashboard** (Owner + Members), **workload view** (Owner only: open, overdue and blocked tasks per Member), **personal dashboard** (the user). | Approved | Separates team health from per-person load. | V-D2 | Product Discovery | 2026-12-21 |
| V-D2 | The team dashboard shows status totals, overdue and blocked counts, and **named lists**: overdue (title + assignee), blocked (title + assignee + reason), urgent (PR-4). Visible to Owner + Members. | Approved | Transparency; teammates can help. | V-P1, PR-4 | Product Discovery | 2026-12-21 |
| OD-1 | **Overdue definition:** a task is overdue when its due date has passed (in its workspace time zone) and its status is not Done. **A task with no due date is never overdue.** | Approved | One precise rule for dashboards, "My work", filters and reminders. Resolves part of Q8. | V-DUE2, MW-2 | Feature Definition | 2026-12-21 |
| DB-1 | Team dashboard list details: overdue or blocked tasks with no assignee appear as **"Unassigned"**; each list shows the **10 most urgent** (overdue by lateness, blocked by time blocked) with a paginated **"see all"**; setting Blocked returns a notice that the **reason is visible to the whole team**. | Approved | Makes ownership gaps visible, keeps the dashboard readable, protects privacy. Resolves the rest of Q8. | V-D2, V-S | Feature Definition | 2026-12-21 |
| SF-1 | Filters: status, priority, assignee (including unassigned and "me"), creator, due date range, overdue, watched by me; filters can be combined. | Approved | Finding work quickly. | MW-3 | Product Discovery | 2026-12-21 |
| SF-2 | Free-text search across **title + description**, within one workspace. | Approved | Covers most needs at reasonable cost. | MW-3 | Product Discovery | 2026-12-21 |
| SF-3 | A **trash view** lists soft-deleted tasks for restore. | Approved | Makes soft delete usable. | TR-1 | Product Discovery | 2026-12-21 |
| SF-4 | Saved views and comment search are **V2**. | Approved | Scope control. | OP-2 | Product Discovery | 2026-12-21 |
| SF-5 | All lists are paginated; default sort follows PR-6; search ignores letter case. | Approved (origin: Delegated) | Required at moderate scale. | NF-1 | Product Discovery | 2026-12-21 |
| MW-1 | **"My work"** shows tasks assigned to me across all my workspaces, with a toggle to include watched tasks. | Approved | One place to start the day. | — | Product Discovery | 2026-12-21 |
| MW-2 | "My work" is grouped into **Overdue / Due today / Upcoming / No due date**. | Approved | Daily planning. | — | Product Discovery | 2026-12-21 |
| MW-3 | "My work" supports SF-1 filters, a workspace filter, and title + description search, limited to the view's tasks. | Approved | Consistency with workspace lists. | SF-1, SF-2 | Product Discovery | 2026-12-21 |
| MW-4 | Overdue follows each task's workspace time zone; the "Due today" grouping follows the user's own time zone. | Approved (origin: Delegated) | Resolves the multi-time-zone case. | V-DUE2 | Product Discovery | 2026-12-21 |
| MW-5 | Each task in "My work" shows its workspace name. | Approved (origin: Delegated) | Context across workspaces. | — | Product Discovery | 2026-12-21 |
| TR-1 | The **trash is visible to all workspace members (Owner and Members)**; **the Owner and the person who deleted a task** can restore it. *History:* wording clarified per Q13 (user-approved, 2026-12-21); meaning unchanged. | Approved | Undo for one's own mistakes; Owner can rescue anything. | T-SD, ED-11 | Product Discovery | 2026-12-21 |
| TR-2 | **30-day recovery period** before permanent purge, in team and personal workspaces. | Approved | Common, forgiving default. | NF-D, H-3 | Product Discovery | 2026-12-21 |
| TR-3 | If the person who deleted a task **leaves or is removed**, **only the Owner** can restore it. The deleter's restore right depends on membership and returns if they rejoin within the recovery period. | Approved | No new permission; the Owner is the safety net (TR-1). Resolves Q12. | TR-1, TR-2, LV-1, LV-2 | Feature Definition | 2026-12-21 |
| PH-1 | **Phase order after Phase 3 (contract-first):** Architecture → API design → Database design → Testing strategy → Delivery plan, then implementation. ADRs are written during architecture (I-7); the delivery plan links milestones and GitHub issues to FR/US IDs (I-6). | Approved | An API-only product is defined by its API; matches the approved folder numbering (03–07). Resolves Q11. | I-4, I-6, I-7 | Feature Definition | 2026-12-21 |
| REQ-1 | **Functional requirements format:** IDs by area (FR-ACC-01 …); one testable "The system shall…" behaviour each, with key rules beneath; a Source line citing decision IDs; requirements restate decisions and never decide (gaps go to the user); permissions are linked to roles-and-permissions.md, not copied. **Area order:** ACC, WS, TSK, ASG, COL, HIS, NTF, VW, API; each area is drafted, approved by the user, then written. | Approved | Traceability (I-6) and no duplication. | I-6, PH-1 | Feature Definition | 2026-12-21 |
| EM-1 | **No email on accounts in V1:** users sign up and log in with **username + password**; invites are by **username only** (narrows INV-1). Email addresses on accounts, with verification, come back in V2 together with email delivery. | Approved | V1 can't verify email (N4), so inviting by email could reach an impostor; recovery codes (AC-1) remove the other need for email; less personal data held. Resolves Q14. | INV-1, INV-6, AC-1, SC-1, NF-S, OP-2 | Feature Definition | 2026-12-21 |

## 5. Context and collaboration (Problem 5)

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| C-A | Comments: any Owner or Member can comment on tasks in their team workspace. | Approved | Discussion stays with the work. | C-A1 | Product Discovery | 2026-12-21 |
| C-B | @mentions of workspace members trigger in-app notifications. | Approved | Pulls in the right person. | C-B1 | Product Discovery | 2026-12-21 |
| C-C | Task activity history is a **foundational** feature. | Approved | Many rules depend on it. | H-1 | Product Discovery | 2026-12-21 |
| C-D | Edit history records the field, old value, new value, actor and time. *Refined by H-2* (description records only "description changed"). | Approved | Accountability for changes. | H-2 | Product Discovery | 2026-12-21 |
| C-E | Attachments are **V2**. | Approved | Storage and security complexity. | OP-2 | Product Discovery | 2026-12-21 |
| C-F | Links to related tasks and external URLs. | Approved | Connects related work. | C-F1 | Product Discovery | 2026-12-21 |
| C-G | Checklists rather than subtasks; items have **no assignee or lifecycle of their own**. | Approved | Avoids subtask complexity. | C-G1 | Product Discovery | 2026-12-21 |
| C-A1 | Any Owner or Member can add comments to team tasks. | Approved | — | C-A | Product Discovery | 2026-12-21 |
| C-A2 | Only the **comment author** can edit their comment. | Approved | Nobody can put words in someone else's mouth. | — | Product Discovery | 2026-12-21 |
| C-A3 | The **comment author and the Owner** can delete a comment. | Approved | Owner moderation. | C-DEL | Product Discovery | 2026-12-21 |
| C-A4 | A deleted comment remains as a **"Comment deleted"** placeholder. | Approved | Threads still make sense. | C-DEL | Product Discovery | 2026-12-21 |
| C-A5 | Previous versions of edited comments are preserved in history **until the comment is deleted**. *History:* approved without the "until deleted" clause; amended (explicitly approved) after C-DEL. | Approved | Consistency with C-DEL. | C-DEL | Product Discovery | 2026-12-21 |
| C-A6 | Edited comments show an **"Edited"** indicator. | Approved | Honesty about changes. | — | Product Discovery | 2026-12-21 |
| C-A7 | Comments remain available on **completed tasks**. | Approved | For example, to discuss a reopen. | — | Product Discovery | 2026-12-21 |
| C-A8 | **No time limit** on editing comments. | Approved | History makes a limit unnecessary. | — | Product Discovery | 2026-12-21 |
| C-N1 | **All watchers** (except the commenter) are notified of new comments. | Approved | Watching is how people follow a conversation. | — | Product Discovery | 2026-12-21 |
| C-N2 | **Commenting makes you a watcher** automatically; you can unwatch. | Approved | Commenters see the replies. | T-W2 | Product Discovery | 2026-12-21 |
| C-N3 | Notifications are **deduplicated**: one notification per person per event. | Approved | Avoids noise. | — | Product Discovery | 2026-12-21 |
| C-B1 | Mention rules: only current Members of that workspace can be mentioned (anything else stays plain text); mentions refer to the person, not the display name; self-mentions don't notify; editing a comment notifies only newly added mentions; a removed Member's mention becomes plain text; a mention does not make someone a watcher; no group mentions (@all); no mentions in personal workspaces. | Approved | Prevents leaks and spam. | C-B2 | Product Discovery | 2026-12-21 |
| C-B2 | Mentions are supported **in comments only**, not task descriptions. | Approved | Simpler; no re-notification on description edits. | — | Product Discovery | 2026-12-21 |
| C-DEL | Deleting a comment **erases its content and all its previous versions**; history records only that the comment (by X) was deleted (by Y, at time Z). | Approved | Deletion must really remove content (for example, a password pasted by mistake). | C-A5 | Product Discovery | 2026-12-21 |
| H-1 | Watch and unwatch events are **not** recorded in history. | Approved | Personal and noisy. | — | Product Discovery | 2026-12-21 |
| H-2 | Short fields (title, due date, priority, status, assignee) record **full before/after**; the description records only **"description changed"**. | Approved | Avoids keeping sensitive or bulky text. | C-D | Product Discovery | 2026-12-21 |
| H-3 | When a task is permanently purged, **its task-level history is purged too**; only a **minimal workspace-level "task deleted" record** remains. | Approved | Retention consistent with deletion. | TR-2 | Product Discovery | 2026-12-21 |
| H-4† | (Originally stated in the Problem 5 exploration) History is **append-only**; every entry records an actor (a user or "system"); task history is visible to everyone who can see the task. Exceptions to append-only: erasing deleted comment content (C-DEL), purging a task's history with the task (H-3), and anonymizing a deleted user's identity (NF-D). *History:* corrected in the documentation audit (2026-12-21); the first draft listed only C-DEL. | Approved (origin: Proposed, approved with V1 scope) | History must be trustworthy. | C-C, C-DEL, H-3, NF-D | Product Discovery | 2026-12-21 |
| C-F1 | Task links use a single **"related to"** type, shown from both sides. Richer types are V2. | Approved | Simple first version. | OP-2 | Product Discovery | 2026-12-21 |
| C-F2 | Links stay within the same workspace; no self-links or duplicates; a link is hidden while the linked task is deleted, and shown again if it's restored. | Approved | Prevents cross-workspace leaks. | V-P1 | Product Discovery | 2026-12-21 |
| C-F3 | External URLs are **format-checked only**; never fetched, no previews. | Approved | Avoids SSRF risk. | NF-S | Product Discovery | 2026-12-21 |
| C-F4 | Links are added and removed by **the creator, the assignee and the Owner**. | Approved | Same as edit rights. | T-E | Product Discovery | 2026-12-21 |
| C-G1 | Checklist items are added, edited, removed and reordered by **the creator, the assignee and the Owner**. | Approved | Same as edit rights. | T-E | Product Discovery | 2026-12-21 |
| C-G2 | Checklist items are checked and unchecked by **the assignee and the Owner**. | Approved | Progress reporting, like status. | T-S | Product Discovery | 2026-12-21 |
| C-G3 | Checking all items does **not** complete the task automatically. | Approved | Completion is a deliberate act. | V-T | Product Discovery | 2026-12-21 |
| C-G4 | A task **can be Done with unchecked items**; history notes the progress (for example, "3 of 5 done"). | Approved | Flexibility. | — | Product Discovery | 2026-12-21 |
| C-G5 | On reopen, **checked items stay checked**. | Approved | Preserves progress. | — | Product Discovery | 2026-12-21 |
| C-G6 | Limits: at most **50 items** per checklist, each up to **200 characters**. | Approved | Abuse prevention. | NF-2 | Product Discovery | 2026-12-21 |

## 6. Personal workspaces

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| PW-1 | Personal workspaces support statuses and transitions, due dates and reminders, comments as **notes to self** (no notifications), history, links, checklists, priority, and soft delete. The creator is automatically the assignee. *History:* text consolidated with PR-3 (priority) and the user's original workspace model (creator is assignee). | Approved | Same task model everywhere. | D3 | Product Discovery | 2026-12-21 |
| PW-2 | Personal workspaces have **no** mentions, watchers, reassignment, unassignment requests, team dashboard or workload view. They can never have other members. | Approved | There are no other people. | — | Product Discovery | 2026-12-21 |
| PW-3 | In a personal workspace, **the one user holds every permission**. | Approved | — | — | Product Discovery | 2026-12-21 |

## 7. Membership, invitations and ownership

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| INV-1 | Members join **only by Owner invitation**, targeting an **existing user** (by **username**), accepted or declined in-app. | Approved | Consent and control. *History:* 2026-12-21, "by username or email" narrowed to "by username" because V1 accounts have no email (EM-1, resolves Q14); approved by the user. | INV-2 | Product Discovery | 2026-12-21 |
| INV-2 | Invite lifecycle: pending → accepted / declined / revoked / expired; invites **expire after 7 days**. | Approved (origin: Delegated) | Bounded lifecycle. | — | Product Discovery | 2026-12-21 |
| INV-3 | One pending invite per person per workspace; inviting an existing Member is rejected. | Approved (origin: Delegated) | Avoids duplicates. | — | Product Discovery | 2026-12-21 |
| INV-4 | The Owner is notified when an invite is accepted or declined. | Approved (origin: Delegated) | Visibility. | — | Product Discovery | 2026-12-21 |
| INV-5 | Invitations and their outcomes are recorded in workspace-level history. | Approved (origin: Delegated) | Auditability. | — | Product Discovery | 2026-12-21 |
| INV-6† | Invite links and inviting people without an account (which needs email) are **V2**. (Originally an unnumbered "parked" row.) | Approved | Depends on email, which is not in V1. | OP-2 | Product Discovery | 2026-12-21 |
| LV-1 | Members can **leave** a team voluntarily; same cleanup as removal (ED-9); the Owner is notified. | Approved | — | ED-9 | Product Discovery | 2026-12-21 |
| LV-2 | Only the Owner can **remove** Members; the removed Member is notified in-app. | Approved | — | ED-9 | Product Discovery | 2026-12-21 |
| LV-3 | The Owner **must transfer ownership** before leaving. | Approved | A team always has an Owner. | LV-4 | Product Discovery | 2026-12-21 |
| LV-4 | Ownership transfer is **accept-based**; the old Owner becomes a regular Member. | Approved | Nobody becomes Owner against their will. | ED-3 | Product Discovery | 2026-12-21 |
| LV-5 | A sole Owner can only **delete** the workspace (soft delete with a recovery window). | Approved | — | LV-7 | Product Discovery | 2026-12-21 |
| LV-6 | One pending transfer at a time; it's auto-cancelled if the target leaves or is removed; the Owner can withdraw it. | Approved (origin: Delegated) | — | LV-4 | Product Discovery | 2026-12-21 |
| LV-7 | Only the Owner can delete a team workspace; deletion hides its tasks; restoring the workspace brings them back. | Approved (origin: Delegated) | — | LV-5 | Product Discovery | 2026-12-21 |
| LV-8 | Leaving, removal and transfers are recorded in workspace-level history. | Approved (origin: Delegated) | Auditability. | — | Product Discovery | 2026-12-21 |
| WS-1 | A deleted team workspace can be restored for **30 days**, the same as tasks (TR-2); after that it is permanently purged. | Approved | One consistent recovery rule. Resolves Q4. | LV-5, LV-7, TR-2 | Feature Definition | 2026-12-21 |
| WS-2 | Deleted-workspace details: **only the Owner can restore** it; while deleted, Members can't open it and its reminders and notifications stop; tasks deleted **before** the workspace keep their own 30-day countdown; a permanent purge removes everything in the workspace (tasks, history, comments, links, checklists, reminders). | Delegated | Follows from LV-7, TR-2 and RM-2. | WS-1, RM-2, H-3 | Feature Definition | 2026-12-21 |
| FM-1 | A Member who **leaves or is removed** keeps their **name** on their comments and history entries, shown with a **"former member"** label. If they rejoin, the label disappears; if they delete their account, NF-D applies ("deleted user"). | Approved | Keeps team history accountable and honest about the person's status. Resolves Q6. | NF-D, ED-9, LV-1, LV-2, C-B1 | Feature Definition | 2026-12-21 |
| VH-1 | **Workspace history visibility is split by sensitivity:** all workspace members see the activity feed (task events) and **neutral membership events** (joined, left, ownership transferred, time zone changed); **only the Owner** sees **invite details** (pending, declined, revoked, expired) and **removals**. | Approved | Transparent about who is on the team; private about awkward events. Resolves Q7. | V-P1, INV-5, LV-8, OP-1 | Feature Definition | 2026-12-21 |
| VH-2 | A removed Member's departure appears to non-Owners as **"X is no longer a member"**; the word "removed" appears in the Owner's view only. | Delegated | Follows from VH-1. | VH-1, FM-1 | Feature Definition | 2026-12-21 |
| NT-1 | **Notification muting:** users can mute, by type, notifications that keep them informed: new comment on a watched task, @mention, a Member unassigned themselves, Member left or was auto-unassigned on removal, invite accepted/declined. Notifications that **change responsibilities or need an answer** are **always on**: assigned to / removed from a task, unassignment request and its decision, invite received, ownership transfer request, removed from a workspace, reminders. Muted types are kept out of the notification list and unread count only; events still appear in history and the activity feed. Mute settings apply to **all workspaces**. | Approved | Prevents fatigue without breaking the clear-ownership goal. Resolves Q9. | OP-1, T-N1, T-U3, T-U6, C-N1, C-B1, INV-1, INV-4, LV-1, LV-2, LV-4, ED-9, RM-1 | Feature Definition | 2026-12-21 |
| FL-1 | **Field limits** (trimmed first; whitespace-only counts as empty): task title 1–200 (required); description up to 10,000; comment 1–5,000; block reason 1–500 (required when Blocked); unassignment request reason 1–500 (required); external URL up to 2,048; workspace name 1–100 (required); username 3–30, letters/digits/`_`/`-`, unique ignoring letter case; display name 1–50. | Approved | Keeps data sane and protects the API from oversized requests. Resolves Q10. | C-G6, V-S, T-U7, C-F3, INV-1 | Feature Definition | 2026-12-21 |

## 8. Scope (V1 / V2 / non-goals)

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| RC-1 | Recurring tasks (Problem #4) are **V2**. | Approved | They touch almost every V1 rule. | D5 | Product Discovery | 2026-12-21 |
| RC-2 | The V1 task design must **leave room for recurrence** (a design consideration, not a feature). | Approved | Avoid painful redesign later. | RC-1 | Product Discovery | 2026-12-21 |
| OP-1 | **V1 includes:** account & security (sign-up, login, sessions, logout everywhere, password change/reset), API quality (rate limiting, idempotent requests, versioning, consistent errors), notification basics (list, unread count, mark read / mark all read), lightweight notification preferences (mute by type), workspace activity feed. | Approved | Required for V1 to function, or cheap because they build on existing features. *History:* 2026-12-21, "password reset" specified as reset with a one-time recovery code, with no email (AC-1, resolves Q1); approved by the user. | NF-S, AC-1 | Product Discovery | 2026-12-21 |
| OP-2 | **V2 backlog:** labels/tags, bulk actions, export, email/webhooks, invite links / inviting non-users, attachments, saved views, comment search, richer link types, recurring tasks. **Reminder extras (P1-X):** smart default reminders, daily/weekly digest, escalation, snooze, default-reminder preference, one-off overdue notice. | Approved | Scope control. *History:* 2026-12-21, the parked reminder ideas (P1-X) were added to the V2 backlog, resolving Q3; approved by the user. | RC-1 | Product Discovery | 2026-12-21 |
| OP-3 | **Dropped:** a separate "Today" view (Problem #6 is covered by "My work" + priority + sort). | Approved | Avoids duplication. | D5, MW-1 | Product Discovery | 2026-12-21 |
| SC-1 | **V1 non-goals:** N1 no UI (API only); N2 no billing; N3 no SSO; N4 no push notifications or email; N5 no admin console; N6 no extra roles; N7 no projects inside workspaces; N8 no offline support; N9 no AI features; N10 English only; N11 everything marked V2. | Approved | Prevents scope creep. | OP-2 | Product Discovery | 2026-12-21 |
| AC-1 | **Password recovery without email:** logged-in users can **change** their password; a user who has forgotten it **resets it with a one-time recovery code** issued at sign-up. No email is involved, so N4 stays intact. | Approved | Resolves the conflict between OP-1 and SC-1/N4 (Q1). | OP-1, SC-1 | Feature Definition | 2026-12-21 |
| AC-2 | Recovery code details: **10 codes** issued at sign-up and shown only once; each code works once; codes are stored so they can't be read back; a logged-in user can **regenerate** a new set, which disables the old set; a reset with a code **logs out all sessions**; a user who has lost every code can't recover the account in V1. | Delegated | Standard, safe recovery-code behaviour. | AC-1, NF-S | Feature Definition | 2026-12-21 |
| ACS-1 | **Password rules:** 8–128 characters; no forced symbol or digit rules; leading and trailing spaces in passwords are kept (an exception to FL-1 trimming). | Approved | Length over composition, per current security guidance. | AC-1, FL-1 | Feature Definition | 2026-12-21 |
| ACS-2 | **Sessions end after 30 days of inactivity.** | Approved | Balances convenience and safety. | OP-1 | Feature Definition | 2026-12-21 |
| ACS-3 | **Changing the password ends all the user's other sessions.** | Approved | A stolen session stops working. | AC-1 | Feature Definition | 2026-12-21 |
| ACS-4 | **Usernames cannot be changed in V1.** | Approved | Invites and @mentions use usernames. | EM-1, FL-1 | Feature Definition | 2026-12-21 |
| ACS-5 | **Account deletion is immediate and permanent** (no recovery period). | Approved | Deliberate and password-protected; keeping the data would contradict the request. | NF-D | Feature Definition | 2026-12-21 |
| ACS-6 | **Sign-up reports a taken username.** This is an accepted exception to "no enumeration" (S3), because usernames must be unique; rate limiting limits mass checking. | Approved | Unavoidable with unique usernames; stated honestly. | NF-S, EM-1 | Feature Definition | 2026-12-21 |
| ACS-7 | **Login ignores letter case in the username** ("Asha" logs in to "asha"). | Approved | Consistent with case-insensitive uniqueness (FL-1). Gap G1 from user stories. | FL-1, EM-1 | Feature Definition | 2026-12-21 |
| ACS-8 | **Deleting an account cancels** the user's received invites, ownership offers made to them, and their pending unassignment requests. | Approved | Same cleanup as leaving. Gap G2 from user stories. | NF-D, LV-6, T-U7 | Feature Definition | 2026-12-21 |
| WSM-1 | **Only the Owner** can rename a team workspace or change its time zone. | Approved | Workspace-level settings belong to the Owner. | TZ-1 | Feature Definition | 2026-12-21 |
| WSM-2 | **Inviting an unknown username returns "user not found"** (amends S3 in NF-S for invites). | Approved | Sign-up already reveals usernames (ACS-6), so hiding them in invites protects nothing and leaves Owners waiting on invites that can never arrive. | NF-S, ACS-6, EM-1 | Feature Definition | 2026-12-21 |
| WSM-3 | **Membership limits:** an invite is refused if members plus pending invites would exceed 50; accepting is refused if the invitee already belongs to 20 team workspaces. | Approved | Enforces NF-2. | NF-2 | Feature Definition | 2026-12-21 |
| WSM-4 | **Ownership transfer requests expire after 7 days**, like invites; the Owner is notified when a transfer is accepted or declined (mutable, per the NT-1 principle). | Approved | Bounded lifecycle; visibility. | LV-4, LV-6, NT-1 | Feature Definition | 2026-12-21 |
| WSM-5 | **Deleting a team workspace cancels** its pending invites and ownership transfer. | Approved | Nothing can be accepted into a deleted workspace. | LV-7, WS-2 | Feature Definition | 2026-12-21 |
| TK-1 | **Done tasks can be edited** (recorded in history); **deleted tasks can't be edited** until restored. | Approved | Typos happen after completion; deleted items stay frozen. | T-E, T-SD | Feature Definition | 2026-12-21 |
| TK-2 | **A due date in the past is accepted**; the task is overdue at once. | Approved | Real tasks are sometimes logged late. | OD-1 | Feature Definition | 2026-12-21 |
| TK-3 | **Tasks can't be moved between workspaces in V1.** | Approved | Avoids cross-workspace permission and history problems. | — | Feature Definition | 2026-12-21 |
| TK-4 | The trash is sorted **most recently deleted first**. | Approved | Recent mistakes are the ones people undo. | TR-1 | Feature Definition | 2026-12-21 |
| TK-5 | The **10k task limit counts open tasks only** (To Do, In Progress, Blocked), clarifying NF-2's "active". | Approved | Finished work never blocks new work. | NF-2 | Feature Definition | 2026-12-21 |
| TK-6 | **The block reason can be changed while the task stays Blocked**, by the assignee or the Owner; history records the previous and new reason. | Approved | Situations change while work is stalled. Gap G3 from user stories. | V-S, V-S2, T-S | Feature Definition | 2026-12-21 |
| TK-7 | **The 10k open-task limit also applies to reopening and restoring**, enforced atomically (two simultaneous requests can never exceed it). Restoring a task that **stays Done** uses no open-task slot; a restore that makes the task open (for example, the assignee left, so it returns unassigned in To Do) counts toward the limit. | Approved | The limit can't be bypassed. Gap G4 from user stories, with the user's clarification. | TK-5, ED-11, T-U5, NF-R | Feature Definition | 2026-12-21 |
| AS-1 | **A direct reassignment keeps the task's status**; the reset to To Do applies only when a task returns to the pool (T-U5). | Approved | Work in progress stays in progress under its new owner. | T-U5, P2-R | Feature Definition | 2026-12-21 |
| AS-2 | **The Owner can change the assignment of a Done task**; it stays Done. Members still can't unassign themselves from Done tasks (ED-8). | Approved | Lets the Owner correct records. | ED-8 | Feature Definition | 2026-12-21 |
| AS-3 | **The watcher list is visible to all workspace members.** | Approved | Consistent with V-P1 transparency. | V-P1, P2-W | Feature Definition | 2026-12-21 |
| AS-4 | **Assignment and watching can't change on a deleted task**; watchers aren't notified about it while it is deleted. | Approved | Deleted items stay frozen (TK-1). | TK-1, T-SD | Feature Definition | 2026-12-21 |
| AS-5 | **Only current members can be assigned.** | Approved | Consistent with ED-9 and ED-11. | ED-9, ED-11 | Feature Definition | 2026-12-21 |
| AS-6 | **A release (unassignment) request can't be created for a Done task**, because completion cancels pending requests (T-U7). | Approved | Consistency with T-U7. Gap G5 from user stories. | T-U6, T-U7 | Feature Definition | 2026-12-21 |
| CO-1 | **Mentions are written as `@username`.** | Approved | Usernames never change (ACS-4), so mentions can't break. | C-B1, ACS-4 | Feature Definition | 2026-12-21 |
| CO-2 | **Comments are a flat list**: no replies or threads in V1. | Approved | Simple first version. | C-A | Feature Definition | 2026-12-21 |
| CO-3 | **A deleted task is frozen**: no comments, links or checklist changes until restored (extends TK-1). | Approved | Consistent with TK-1 and AS-4. | TK-1, AS-4 | Feature Definition | 2026-12-21 |
| CO-4 | **External URLs must use `http` or `https`.** | Approved | Other schemes (for example `javascript:`) could run code in client apps. | C-F3, NF-S | Feature Definition | 2026-12-21 |
| CO-5 | **At most 50 links per task** (related tasks and URLs together). | Approved | Bounded data. | C-F, NF-2 | Feature Definition | 2026-12-21 |
| CO-6 | **Checklist changes are recorded in history**: items added, removed, checked or unchecked, and text before/after an edit; reordering is not recorded. | Approved | Accountability without noise. | C-C, H-2 | Feature Definition | 2026-12-21 |
| HI-1 | **Activity feed entries are summaries** (for example, "Asha commented on *Fix login bug*") **without comment text**. | Approved | Deleted comment content never lingers in the feed (C-DEL). | C-DEL, OP-1 | Feature Definition | 2026-12-21 |
| HI-2 | **A deleted task's feed entries are hidden** while it is in the trash, return if it is restored, and disappear when it is purged. | Approved | Consistent with soft delete and H-3. | T-SD, H-3 | Feature Definition | 2026-12-21 |
| HI-3 | **No time limit on history**: entries last as long as their task or workspace. | Approved | Accountability; purge rules already bound retention. | H-3, WS-1 | Feature Definition | 2026-12-21 |
| HI-4 | **A personal workspace has an activity feed** showing only the user's own task events. | Approved | Matches personal activity history (PW-1). | PW-1 | Feature Definition | 2026-12-21 |
| HI-5 | **The activity feed can be filtered** by task, person and event type. | Approved | Useful at moderate scale. | OP-1, NF-1 | Feature Definition | 2026-12-21 |
| HI-6 | **A task's history can be read while it is in the trash**, read-only, by anyone who can see the trash. | Approved | Helps decide whether to restore it. Resolves story gap G6. | TR-1, H-4 | Feature Definition | 2026-12-22 |
| RE-1 | **Reminders are always relative to the due date** (from "at due time" to "30 days before"); a task without a due date can't have reminders. Fixed-clock-time reminders are a V2 idea. | Approved | Matches the glossary definition (P1-A). | P1-A, RM-1 | Feature Definition | 2026-12-21 |
| RE-2 | **When the due date moves, reminders move with it; when it is removed, the task's reminders are cancelled.** | Approved | Reminders stay meaningful. | RE-1 | Feature Definition | 2026-12-21 |
| RE-3 | **No reminders are sent for Done tasks**; on reopen, reminders still in the future resume. | Approved | Finished work needs no nudges. | V-T | Feature Definition | 2026-12-21 |
| RE-4 | **A reminder whose time has already passed can't be created.** | Approved | It could never fire correctly. | RE-1 | Feature Definition | 2026-12-21 |
| RE-5 | **At most 5 reminders per person per task.** | Approved | Bounded data. | NF-2 | Feature Definition | 2026-12-21 |
| RE-6 | **Notifications are deleted after 90 days**; history keeps the underlying events. | Approved | Bounded storage; history is the record. | HI-3 | Feature Definition | 2026-12-21 |
| RE-7 | A notification about a task that is now **deleted or out of reach** stays listed, but opening it shows **"no longer available"** and never reveals current content. | Approved | Workspace isolation (S1). | NF-S | Feature Definition | 2026-12-21 |
| RE-8 | **Reminders can't be created or edited on a Done or deleted task.** Existing reminders still follow RE-3 and RM-2. | Approved | A deleted task is frozen (CO-3); a Done task has nothing to remind about. Resolves story gap G7. | RE-3, RM-2, CO-3 | Feature Definition | 2026-12-22 |
| NT-2 | **One notification per person per event:** when several types apply (e.g. watcher + mentioned), the person gets one, of the **most specific** type; it is suppressed only if **every** applicable type is muted. | Approved | Avoids duplicates; a mute never hides something another unmuted type would show. Resolves story gap G8. | NT-1, C-N3 | Feature Definition | 2026-12-22 |
| VI-1 | **"Upcoming" in "My work" covers every future due date**, soonest first. | Approved | Nothing scheduled gets hidden. | MW-2 | Feature Definition | 2026-12-21 |
| VI-2 | **The personal dashboard covers the user's assigned tasks across all their workspaces**, with the team dashboard's totals and a workspace filter. | Approved | Answers "how am I doing overall?"; "My work" answers "what next?". | V-D1, MW-1 | Feature Definition | 2026-12-21 |
| VI-3 | **The team dashboard also shows the unassigned count and tasks completed in the last 7 days.** | Approved | From the original discovery sketch; makes ownership gaps and progress visible. | V-D2 | Feature Definition | 2026-12-21 |
| VI-4 | **The workload view includes the Owner and an "Unassigned" row**, sorted by most open tasks first. | Approved | Complete picture of the load. | V-D1 | Feature Definition | 2026-12-21 |
| VI-5 | **Search matches any part of a word** and needs **at least 2 characters**. | Approved | Practical search without noise. | SF-2 | Feature Definition | 2026-12-21 |
| VI-6 | **Personal workspaces use the same filters except assignee, creator and watched.** | Approved | Those have no meaning with one user. | SF-1, PW-2 | Feature Definition | 2026-12-21 |
| AP-1 | **Idempotency keys are remembered for 24 hours**; reusing a key with a different request is rejected. | Approved | Covers realistic retry windows. | NF-R | Feature Definition | 2026-12-21 |
| AP-2 | **Page size defaults to 20, maximum 100**; each page says whether more results exist. | Approved | Bounded responses at moderate scale. | SF-5 | Feature Definition | 2026-12-21 |
| AP-3 | **Breaking changes only in a new API version**; additive changes may go into the current one; product V1 ships **API version 1**. | Approved | Clients don't break unexpectedly. | OP-1 | Feature Definition | 2026-12-21 |
| AP-4 | **Times include their time zone in a standard format; date-only due dates are sent as plain dates.** | Approved | "Friday" never becomes Thursday in another zone. | V-DUE1, DUE-3 | Feature Definition | 2026-12-21 |
| NFQ-1 | **Non-functional targets** as listed in `docs/02-requirements/non-functional-requirements.md` (NFR-PERF-01 to NFR-MNT-02), including: 95% of ordinary requests under 300 ms; dashboards/search under 1 s; 200 requests/s; 99.5% monthly availability (single region); reminders within 1 minute, never duplicated or lost; daily backups (24 h data loss, 4 h restore); **backups kept at most 30 days**; slow salted password hashing; HTTPS only; no secrets or sensitive text in logs or the repository; 80% business-rule test coverage in CI; one-command local setup. | Approved | Makes NF-1, NF-R, NF-S and NF-D testable. | NF-1, NF-2, NF-R, NF-S, NF-D | Feature Definition | 2026-12-21 |
| US-1 | **User story format:** IDs by area (US-ACC-01 …); "As a… I want… so that…"; Given/When/Then acceptance criteria covering happy paths, validation failures, permission failures, boundaries and edge cases; one user goal per story; every FR covered by at least one story, with a requirement-to-story traceability matrix; relevant NFRs noted per story; stories never add behaviour (gaps go to the user). About 45–55 stories in three batches (ACC+WS; TSK+ASG+COL; HIS+NTF+VW+API), each approved before the next. GitHub issues are created only in the development backlog phase. | Approved | Traceability (I-6) and testable criteria. | REQ-1, I-6, PH-1 | Feature Definition | 2026-12-21 |

## 9. Non-functional expectations

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| NF-1 | Designed for **moderate scale**: tens of thousands of users, workspaces with up to ~10k tasks. | Approved | Realistic without over-engineering. | NF-2 | Product Discovery | 2026-12-21 |
| NF-2 | Limits: **50 Members per team**, **20 team workspaces per user**, **10k active tasks per workspace**. | Approved (origin: Delegated) | Bounded product behaviour. *History:* 2026-12-21, "active tasks" clarified as open tasks (To Do, In Progress, Blocked) (TK-5); approved by the user. | NF-1 | Product Discovery | 2026-12-21 |
| NF-R | Reliability: R1 reminders on time (within about a minute) and never duplicated; R2 a change and its history record succeed or fail together; R3 retrying a request never duplicates its effect; R4 concurrent edits are detected, not silently overwritten. | Approved | Trust and correctness. | C-C | Product Discovery | 2026-12-21 |
| NF-S | Security: S1 strict workspace isolation, without revealing that a workspace exists; S2 server-side permission checks on every action; S3 no account enumeration (invites and login); S4 rate limiting on sensitive actions. | Approved | Multi-tenant safety. *History:* 2026-12-21, S3 amended for invites: inviting an unknown username returns "user not found" (WSM-2), since usernames are already discoverable at sign-up (ACS-6); approved by the user. | INV-1 | Product Discovery | 2026-12-21 |
| NF-D | Data: D1 account deletion deletes the personal workspace; in teams, the user's tasks are unassigned and their content is attributed to an anonymized "deleted user"; D2 a user who owns a team must transfer or delete it before deleting their account; D3 soft-deleted items are purged after the recovery period. | Approved | Clear data lifecycle. | LV-3, TR-2 | Product Discovery | 2026-12-21 |

## 10. Documentation and process

| ID | Decision | Status | Reasoning | Related | Phase | Date |
|----|----------|--------|-----------|---------|-------|------|
| I-1 | `v1-v2-scope.md` merged into `product-scope.md`. | Approved | No duplication. | — | Documentation Foundation | 2026-12-21 |
| I-2 | Add `docs/01-product/glossary.md`. | Approved | Consistent terminology. | — | Documentation Foundation | 2026-12-21 |
| I-3 | Add a concise `CLAUDE.md` for automatic context recovery. | Approved | Recovery doesn't depend on memory. | — | Documentation Foundation | 2026-12-21 |
| I-4 | Create phase folders only when each phase starts. | Approved | No empty files or folders. | — | Documentation Foundation | 2026-12-21 |
| I-5 | Preserve original decision IDs; new decisions use per-phase prefixes. | Approved | Traceability. | — | Documentation Foundation | 2026-12-21 |
| I-6 | Traceability chain: decision → `FR-xxx` → `US-xxx` → GitHub issue. | Approved | Traceability without a separate matrix. | — | Documentation Foundation | 2026-12-21 |
| I-7 | Architecture decisions recorded as ADRs later, each summarized in this log. | Approved | Detail and a concise register. | — | Documentation Foundation | 2026-12-21 |
| GIT-1† | Git/GitHub workflow as described in PROGRESS.md (explicit approval at every Git step). | Proposed | Workflow shown to the user; not yet explicitly approved. | — | Documentation Foundation | 2026-12-21 |
| GIT-2† | GitHub repository: **public**, named **`todo-management`**, under the user's account (https://github.com/sohamnagare17/todo-management). Commits omit the Claude co-author line. | Approved | User's choice; public suits a portfolio project. | GIT-1 | Documentation Foundation | 2026-12-21 |
