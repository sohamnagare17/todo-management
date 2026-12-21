# Product Vision

## Vision
A task management backend that helps **individuals and teams** make sure work is remembered, clearly owned, visible, and kept together with its context. It is delivered as an **API-only product** (SC-1), built in **Go**, and designed as a real product at **moderate scale** (D1, NF-1).

## Who it is for
- **Individuals** managing their own tasks in a private personal workspace.
- **Teams** (up to 50 Members, NF-2) collaborating in shared team workspaces, led by an Owner.

Every user has both: one personal workspace, plus any number of team workspaces they create or join (D3). See [roles-and-permissions.md](roles-and-permissions.md).

## Problems we solve (D5)
| # | Problem | Root cause | How V1 addresses it |
|---|---------|-----------|---------------------|
| 1 | **Forgetting things** | A task list is passive; it only helps if you open it. | Due dates and user-set in-app reminders. |
| 2 | **Unclear ownership** | A task without one owner is nobody's job. | A single assignee, Owner-controlled assignment, self-assignment, and an unassignment workflow. |
| 3 | **No visibility** | The data exists, but nobody sees the big picture. | Statuses, priority, dashboards, a workload view, "My work", search and filters. |
| 5 | **Scattered context** | Discussions and history live outside the task. | Comments, mentions, activity and edit history, links, checklists. |

Problem numbers follow the original discovery list. Problems #4 (repetitive work) and #6 (prioritization overload) were parked: #4 is addressed in V2 by recurring tasks (RC-1); #6 is covered by priority + "My work" (OP-3).

The features themselves are listed in [product-scope.md](product-scope.md).

## Product principles
These principles come from the approved decisions. Each cites its source.
1. **Accountability:** every task has at most one responsible person, and assignments to others are an Owner decision (P2-A, P2-R).
2. **Transparency within a team:** all workspace members (Owner and Members) can see every task in the team (V-P1).
3. **Nobody is surprised:** no silent assignment, and people are notified of decisions that affect them (T-N1, T-U3, T-U6).
4. **Consent:** nobody is added to a workspace or made Owner without agreeing (INV-1, LV-4). Nobody can subscribe someone else to a task; watching is self-service, apart from automatic watching for people involved in the task (creator, assignee, commenters) (T-W1, T-W2, C-N2).
5. **Truthful history:** history is append-only and records who did what, and when (C-C, H-4).
6. **Deletion means deletion:** deleted comment content is erased; purged tasks take their history with them (C-DEL, H-3).
7. **Recoverable mistakes:** task and workspace deletion is soft, with a recovery period (T-SD, TR-2).

## Project goal
Beyond serving users, the project demonstrates **real-world backend engineering**: multi-tenant isolation, authorization rules, state machines, event history, background processing, concurrency and reliability (NF-R, NF-S).
