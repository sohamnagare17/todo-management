# Glossary

Terms used in all project documents. Use them exactly as defined here.

| Term | Definition | IDs |
|------|------------|-----|
| **Workspace** | The container for tasks. Either personal or team. The only container in V1 (no projects or folders). | D3, SC-1/N7 |
| **Personal workspace** | The single private workspace every user has. It can never have other members. | D3, PW-2 |
| **Team workspace** | A shared workspace with one Owner and any number of Members (up to 50). | D3, NF-2 |
| **Owner** | The team role of the workspace creator, or of whoever accepted an ownership transfer. Exactly one per team. | D4, LV-4 |
| **Member** | The team role of every person in a team workspace other than the Owner. Where a rule applies to both roles, documents say "all workspace members (Owner and Members)". | D4 |
| **Creator** | The person who created a task. | T-E |
| **Assignee** | The one person responsible for a task. A task has at most one. | P2-A |
| **Unassigned pool** | The team tasks that currently have no assignee. Members can self-assign from it. | T-C, P2-R |
| **Self-assignment** | A Member assigning an unassigned task to themselves. | P2-R |
| **Owner-assigned** | An assignment made by anyone other than the assignee. Its Member cannot undo it; they can only request unassignment. | T-U1, ED-3 |
| **Unassignment request** | A Member's request, with a reason, to be released from an Owner-assigned task. The Owner approves or declines it. | T-U6, T-U7 |
| **Watcher** | Someone who follows a task's updates without being responsible for it. Self-service; creators, assignees and commenters are added automatically. | P2-C, T-W1, T-W2, C-N2 |
| **Mention** | A reference to a current workspace Member inside a comment, which notifies them. | C-B1, C-B2 |
| **Status** | One of To Do, In Progress, Blocked, Done. | V-S |
| **Block reason** | The required explanation when a task is Blocked. Visible to everyone who can see the task. | V-S, V-S2 |
| **Reopen** | Moving a Done task back to To Do. | V-T |
| **Priority** | One of None, Low, Medium, High, Urgent. | PR-1 |
| **Due date** | A date with an optional time. A date-only due date ends at end of day. | V-DUE1, DUE-3 |
| **Overdue** | A task whose due date has passed (in its workspace time zone) and whose status is not Done. Tasks without a due date are never overdue. (The "no due date is never overdue" part is proposed; see PROGRESS.md Q8.) | V-DUE2 |
| **Workspace time zone** | The time zone that decides "overdue" in a team workspace, set by the Owner. A personal workspace uses the user's own time zone. | V-DUE2 |
| **Reminder** | A user-set, in-app notification relative to a task's due date. | P1-A, P1-CH |
| **Notification** | An in-app message to a user. The only delivery channel in V1. | P1-CH, OP-1 |
| **Soft delete** | Deleting an item by moving it to the trash, where it can be restored. | T-SD |
| **Trash** | The list of soft-deleted tasks in a workspace. Visible to all workspace members (Owner and Members). | SF-3, TR-1 |
| **Recovery period** | 30 days during which a soft-deleted task can be restored. | TR-2 |
| **Purge** | Permanent removal after the recovery period. Takes the task's history with it, leaving a minimal workspace-level "task deleted" record. | H-3, NF-D |
| **Activity history** | The append-only timeline of events for a task, including field edits. Each entry records an actor: a user or "system". | C-C, C-D, H-4 |
| **Workspace-level history** | Records of workspace events: invitations, membership changes, transfers, purged tasks. | INV-5, LV-8, H-3 |
| **Activity feed** | The workspace-wide stream of recent activity. | OP-1 |
| **System action** | A change made automatically by the product (for example, auto-unassignment on Member removal), recorded with the actor "system". | ED-9, H-4 |
| **Checklist** | A list of up to 50 items inside a task. Items have no assignee or status of their own. | C-G, C-G6 |
| **Link** | A "related to" connection between two tasks in the same workspace, or an external URL on a task. | C-F1 to C-F3 |
| **My work** | The cross-workspace view of a user's assigned (and optionally watched) tasks. | MW-1 |
| **Team dashboard** | The team-wide summary view, visible to all workspace members (Owner and Members). | V-D1, V-D2 |
| **Workload view** | The per-Member load view, visible to the Owner only. | V-D1 |
