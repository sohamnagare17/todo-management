# Roles and Permissions

The single source for **who can do what**. Decision IDs refer to [DECISION_LOG.md](../../DECISION_LOG.md). Terms are defined in [glossary.md](glossary.md).

## Workspace model
- Every user has exactly **one personal workspace** and can belong to up to **20 team workspaces** (D3, NF-2).
- **Team roles:** **Owner** (the creator; exactly one per team) and **Member** (D4). No other roles in V1 (SC-1/N6).
- **All tasks in a team are visible to all workspace members (Owner and Members)** (V-P1).
- Nobody can see or act on a workspace they don't belong to, and errors don't reveal that it exists (NF-S).

## Team permission matrix

### Tasks
| Action | Owner | Member | IDs |
|--------|-------|--------|-----|
| Create a task (starts unassigned) | ✅ | ✅ | T-C |
| View tasks, dashboard, trash, task history | ✅ | ✅ | V-P1, V-D1, TR-1 |
| Edit details, priority, links, checklist items | ✅ | Only as **creator or assignee** | T-E, PR-3, C-F4, C-G1 |
| Change status; check/uncheck checklist items | ✅ | Only as **assignee** | T-S, C-G2 |
| Delete a task (soft delete) | ✅ | Only as **creator or assignee** | T-D, T-SD |
| Restore a deleted task | ✅ | Only the Member **who deleted it**, while still a member | TR-1, TR-3 |
| Workload view | ✅ | ❌ | V-D1 |

### Assignment
| Action | Owner | Member | IDs |
|--------|-------|--------|-----|
| Assign a task to any Member (including themselves) | ✅ | ❌ | P2-R |
| Reassign a task from one Member to another | ✅ | ❌ | P2-R |
| Unassign anyone from any task | ✅ | ❌ | P2-R, T-U1 |
| Self-assign a task | ✅ | Only if the task is **unassigned** | P2-R, T-C |
| Unassign self | ✅ | Only if the assignment was a **self-assignment** | T-U1, T-U2 |
| Reassign or unassign an **Owner-assigned** task | ✅ | ❌ (must request instead) | T-U1 |
| Request unassignment from an Owner-assigned task | — | ✅ as its assignee, with a reason | T-U6, T-U7 |
| Approve or decline an unassignment request | ✅ | ❌ | T-U6 |

### Collaboration
| Action | Owner | Member | IDs |
|--------|-------|--------|-----|
| Comment | ✅ | ✅ | C-A1 |
| Edit a comment | Own comments only | Own comments only | C-A2 |
| Delete a comment | Any comment | Own comments only | C-A3 |
| Watch / unwatch (self only) | ✅ | ✅ | T-W1, P2-W |
| Set / edit / delete own reminders on any task they can see (personal; only the setter is notified) | ✅ | ✅ | RM-1 |
| Mention current Members (in comments) | ✅ | ✅ | C-B1, C-B2 |

### Workspace administration
| Action | Owner | Member | IDs |
|--------|-------|--------|-----|
| Invite Members, revoke invites | ✅ | ❌ | INV-1, INV-2 |
| Remove Members | ✅ | ❌ | LV-2 |
| Transfer ownership | ✅ | ❌ | LV-4 |
| Rename the workspace, change its time zone | ✅ | ❌ | WSM-1 |
| Delete the workspace (soft delete) | ✅ | ❌ | LV-5, LV-7 |
| Leave the workspace | Only after transferring ownership (a sole Owner can only delete the workspace) | ✅ | LV-1, LV-3, LV-5 |

## Assignment rules
1. A task has **at most one assignee** (P2-A).
2. An assignment is **Owner-assigned** if anyone other than the assignee made it, even after an ownership transfer (ED-3). Re-assigning a self-assigned task to the same Member makes it Owner-assigned (ED-1).
3. Every assignment change records who made it (T-U4).
4. When a task returns to the **unassigned pool**, its status **resets to To Do** (T-U5).
5. A Member cannot unassign themselves from a **Done** task (ED-8).
6. If two Members self-assign the same task at the same time, the first succeeds and the second gets "already taken" (ED-10).
7. Reminders set by a previous assignee on the task are cancelled when they are unassigned (ED-7); anyone who leaves or is removed loses their reminders in that workspace (RM-2). The previous assignee keeps watching (ED-6).
8. A restored task keeps its assignee only if that person is still a Member (ED-11).
9. A direct reassignment keeps the status (AS-1); the Owner can change the assignment of a Done task (AS-2); only current members can be assigned (AS-5).

### Unassignment request workflow (T-U6, T-U7)
- Only the assignee of an **Owner-assigned** task can request; a **reason** is required.
- At most **one pending request** per task.
- **Approve:** the task returns to the unassigned pool and resets to To Do. **Decline:** the Member keeps the task.
- The Member can **withdraw** a pending request. A request is **auto-cancelled** if the task is completed, deleted or reassigned. Otherwise it stays pending indefinitely.
- The Owner is notified of new requests; the Member is notified of the decision. Every step is recorded in history.

### Assignment notifications
| Event | Notified | IDs |
|-------|----------|-----|
| The Owner assigns or removes a Member | That Member | T-N1 |
| A Member unassigns themselves | Owner | T-U3 |
| An unassignment request is created / decided | Owner / Member | T-U7 |
| A Member is removed, so their tasks are auto-unassigned | Owner | ED-9 |

Which notification types can be muted, and which are always on: NT-1.

## Membership lifecycle
- **Joining:** only by Owner invitation, to an **existing user** (by **username**; EM-1), accepted or declined in-app (INV-1). Invites move from pending to accepted / declined / revoked / expired (7 days), with one pending invite per person (INV-2, INV-3). The Owner is notified of the outcome (INV-4). Inviting an unknown username returns "user not found" (WSM-2).
- **Leaving:** Members can leave freely; the Owner is notified (LV-1).
- **Removal:** by the Owner; the removed Member is notified (LV-2). Leaving or removal auto-unassigns that person's tasks as a system action (ED-9).
- **Ownership transfer:** required before the Owner leaves (LV-3); accept-based; the old Owner becomes a Member (LV-4); one pending transfer at a time, auto-cancelled if the target leaves (LV-6).
- **Workspace deletion:** Owner only; soft delete with recovery; deletion hides tasks, restoring brings them back (LV-5, LV-7).
- **Account deletion:** a user who owns a team must transfer or delete it first (NF-D).
- Invitations, leaving, removal and transfers are recorded in workspace-level history (INV-5, LV-8). All workspace members see neutral membership events; only the Owner sees invite details and removals (VH-1, VH-2).

## Personal workspaces (PW-1 to PW-3)
- The user holds **every permission**; the creator is automatically the assignee.
- **Not available:** other members, watchers, mentions, reassignment, unassignment requests, team dashboard, workload view.
- **Available:** statuses and transitions, due dates and reminders (user's time zone), priority, comments as notes to self (no notifications), history, links, checklists, soft delete and restore (30 days).
