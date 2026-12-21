# Progress

## Current phase
**Phase 2: Documentation Foundation is complete** (2026-12-21). Next: Phase 3, Feature Definition & Functional Requirements (not started; needs the user's go-ahead).

## Completed activities
| Date | Activity |
|------|----------|
| 2026-12-21 | **Phase 1: Product Discovery** completed: purpose, audience, workspace model, roles, four focus problems explored, gaps resolved, opportunities triaged, non-functional expectations, non-goals. |
| 2026-12-21 | Revised V1 scope **explicitly approved** by the user. |
| 2026-12-21 | Documentation structure approved, with improvements I-1 to I-7. |
| 2026-12-21 | Initial documentation set drafted (this file, PROJECT_CONTEXT.md, DECISION_LOG.md, CLAUDE.md, README.md, `docs/01-product/*`, `.gitignore`). |
| 2026-12-21 | **Documentation audit** completed: 12 issues found (3 high, 5 medium, 4 low). All 12 corrections approved by the user and applied: vision principle 4, H-4 exceptions, glossary "Member", overdue marked proposed, PW-1 history note, P1-X status, Phase/Date columns, CLAUDE.md decision recording and traceability, T-S consequence label, README status pointer, `.gitignore` refinements, invitee notification in scope. Q12 and Q13 added. |
| 2026-12-21 | Q13 rewording approved and applied ("all Members" → "all workspace members (Owner and Members)" in V-P1, TR-1, vision principle 2, Q7). **Documentation set approved by the user.** |
| 2026-12-21 | Git repository initialized (branch `main`), first commit made, public GitHub repository `todo-management` created and pushed. **Phase 2 complete.** |

## Pending activities
1. Phase 3: Feature Definition & Functional Requirements (`docs/02-requirements/`).

## Unresolved questions
Found while documenting the approved scope. None of them change an approved decision; each needs a user decision, normally during Phase 3.

| # | Question | Context |
|---|----------|---------|
| Q1 | **Password reset vs. no email (conflict).** OP-1 includes password reset, but SC-1/N4 excludes email from V1. A reset normally needs email. Options: change-password only (when logged in) in V1; or an exception allowing email for account recovery only. | OP-1, SC-1 |
| Q2 | **Reminders on team tasks:** who can set reminders on a task: only the assignee, or anyone who can see it (for example, watchers)? Are reminders personal to the person who set them? | P1-A, ED-7 |
| Q3 | **V2 placement of the parked reminder ideas** (smart defaults, digest, escalation, snooze, default-reminder preference, overdue notice): add them to the V2 backlog, or drop them? | P1-X |
| Q4 | **Workspace deletion recovery period:** LV-5 says "recovery window" without a length. Same 30 days as TR-2? | LV-5, TR-2 |
| Q5 | **Workspace time zone default:** what is the time zone of a new team workspace before the Owner sets one (for example, the Owner's time zone)? | V-DUE2 |
| Q6 | **Display of removed Members' content:** how are a removed (not deleted) Member's comments and history entries shown? NF-D covers deleted accounts only. | NF-D, ED-9 |
| Q7 | **Visibility of workspace-level history and the activity feed:** all workspace members (consistent with V-P1), or the Owner only for membership events? | INV-5, LV-8, OP-1 |
| Q8 | **Team dashboard list details**, discussed but not decided: are unassigned overdue/blocked tasks shown as "Unassigned"? Are long lists limited, with "see all"? Should a hint warn that block reasons are visible to the whole team? Also, the **overdue definition** "a task without a due date is never overdue" (used in glossary.md) is **proposed, not approved**. | V-D2, V-DUE2 |
| Q9 | **Notification types** that can be muted (OP-1): which types exist, and can any of them (for example, assignment) not be muted? | OP-1, T-N1 |
| Q10 | **Field limits** for title, description and comment length are not defined (only checklist limits, C-G6). | C-G6 |
| Q11 | **Phase order after Phase 3** (architecture, API, database, testing, delivery) is to be confirmed. | — |
| Q12 | **Restoring after the deleter has left:** TR-1 lets the Owner and the person who deleted a task restore it. What happens when that person has left or been removed from the workspace? Not decided. | TR-1, LV-1, LV-2 |

## Decisions awaiting approval
| ID | Decision |
|----|----------|
| GIT-1 | Git/GitHub workflow (below). |

## Proposed Git/GitHub workflow
Each step that needs approval waits for the user's explicit approval.

1. Create the initial documents locally. ✅ Done
2. User reviews them; revise until approved. ✅ Done (approved 2026-12-21)
3. `git init`, set the main branch name, add `.gitignore`. ✅ Done (approved; branch `main`, 2026-12-21)
4. User confirms their Git identity (name and email) is configured. ✅ Identity is configured on this machine (not changed by Claude).
5. First commit, `docs: add project foundation and approved product scope`; the file list and message are shown first. ✅ Done (approved 2026-12-21; no co-author line)
6. Create the GitHub repository. ✅ Done: public repository `todo-management` (https://github.com/sohamnagare17/todo-management), approved 2026-12-21 (GIT-2).
7. Push the main branch. ✅ Done (2026-12-21); `main` tracks `origin/main`.
8. Later phases: one commit per approved document set (for example, `docs: add functional requirements`). Needs approval each time.

Every commit is checked for secrets and personal data first.

## Next recommended action
The user gives the go-ahead to start Phase 3 (Feature Definition & Functional Requirements). Recommended first step: resolve Q1 (password reset vs. no email), because it affects the account requirements.
