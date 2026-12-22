# User Stories (V1)

User stories with acceptance criteria. Format and rules: US-1 in [DECISION_LOG.md](../../DECISION_LOG.md).

- Each story serves one user goal and lists the requirements it **covers** ([functional-requirements.md](functional-requirements.md)) and relevant **NFRs** ([non-functional-requirements.md](non-functional-requirements.md)) for testing.
- Stories never add behaviour; gaps are decided by the user and recorded in the decision log first.
- Gherkin `.feature` files are derived from these stories (TRN-4); the stories stay the source.
- Permissions follow [roles-and-permissions.md](../01-product/roles-and-permissions.md). An **outsider** (a logged-in user who is not a workspace member) gets **"not found"** for anything in that workspace (FR-API-01); a **Member** attempting an Owner-only action gets **"forbidden"** (FR-API-02).

| Batch | Areas | Status |
|-------|-------|--------|
| 1 | ACC, WS | ✅ Approved 2026-12-21 |
| 2 | TSK, ASG, COL | ✅ Approved 2026-12-21 |
| 3 | HIS, NTF, VW, API | ✅ Approved 2026-12-22 |

The requirement-to-story traceability matrix is at the end of this document.

---

## Accounts & security (ACC)

### US-ACC-01 Create an account
*As a new user, I want to sign up with a username and password, so that I can start organising my work.*
- **Happy path:** Given a free username, a valid display name and password, when I sign up, then my account and my **personal workspace** are created and I receive **10 recovery codes**.
- **Codes shown once:** Given I signed up, when I ask for my codes again, then they are not shown; I can only regenerate them (US-ACC-06).
- **Time zone:** Given no time zone, then mine is UTC. Given an unknown time zone, then sign-up is refused with a field error.
- **Username taken:** Given "asha" exists, when I sign up as "Asha", then I am told the username is taken (uniqueness ignores letter case).
- **Username boundaries:** 2 or 31 characters are refused; 3 and 30 are accepted; characters other than letters, digits, `_` and `-` are refused.
- **Password boundaries:** 7 characters refused; 8 and 128 accepted; 129 refused. Leading and trailing spaces are kept as part of the password.
- **Display name:** empty, whitespace-only or over 50 characters is refused; surrounding spaces are trimmed.
- **Rate limit:** Given too many sign-ups from one client, then further attempts are refused with a retry time.
- *Covers:* FR-ACC-01 · *NFRs:* SEC-01, PERF-01

### US-ACC-02 Log in
*As a registered user, I want to log in with my username and password, so that I can reach my workspaces.*
- **Happy path:** Given correct credentials, when I log in, then I get a new session.
- **Letter case:** Given my username is "asha", when I log in as "Asha" with the right password, then I am logged in (ACS-7).
- **No enumeration:** Given an unknown username or a wrong password, then the error is identical in both cases.
- **Rate limit:** Given repeated failed attempts, then further attempts are refused with a retry time.
- *Covers:* FR-ACC-02 · *NFRs:* SEC-02, PERF-01

### US-ACC-03 End my sessions
*As a user, I want to log out of this device or of every device, so that nobody can use a session I left open.*
- **Log out:** When I log out, then this session stops working; my other sessions continue.
- **Everywhere:** When I log out everywhere, then all my sessions stop working, including this one.
- **Inactivity:** Given a session unused for 30 days, then it no longer works; given one last used 29 days ago, then it still works.
- *Covers:* FR-ACC-03 · *NFRs:* SEC-02

### US-ACC-04 Change my password
*As a logged-in user, I want to change my password, so that I can keep my account secure.*
- **Happy path:** Given the correct current password and a valid new one, then the password changes, my **other** sessions end, and this one continues.
- **Wrong current password:** then the change is refused and nothing changes.
- **Invalid new password:** under 8 or over 128 characters is refused.
- *Covers:* FR-ACC-04 · *NFRs:* SEC-01, SEC-02

### US-ACC-05 Recover my account with a recovery code
*As a user who forgot my password, I want to reset it with a recovery code, so that I am not locked out.*
- **Happy path:** Given my username, an unused code and a valid new password, then the password changes, the code is used up, and **all** my sessions end.
- **Used code:** Given a code I already used, then the reset is refused.
- **One generic error:** an unknown username, a wrong code and a used code give the same error.
- **No codes left:** Given all 10 codes are used, then I cannot recover the account (accepted V1 behaviour, AC-2).
- **Rate limit:** repeated attempts are refused with a retry time.
- *Covers:* FR-ACC-05 · *NFRs:* SEC-01, SEC-02

### US-ACC-06 Get new recovery codes
*As a logged-in user, I want to replace my recovery codes, so that I am safe if they were lost or exposed.*
- **Happy path:** Given my correct password, then I get 10 new codes, shown once, and every old code stops working.
- **Wrong password:** then the request is refused and the old codes still work.
- *Covers:* FR-ACC-06 · *NFRs:* SEC-01

### US-ACC-07 Update my profile
*As a user, I want to change my display name and time zone, so that others see the right name and my "Due today" is correct.*
- **Happy path:** The new display name appears everywhere, including on my past comments; a new time zone changes my "Due today" grouping.
- **Validation:** display name limits as in US-ACC-01; an unknown time zone is refused.
- **Username fixed:** an attempt to change my username is refused.
- *Covers:* FR-ACC-07

### US-ACC-08 Delete my account
*As a user, I want to permanently delete my account, so that my data is removed when I leave the product.*
- **Happy path:** Given my correct password and no team workspace that I own, then my account and personal workspace are permanently removed and I can no longer log in.
- **Team content:** Given I was a Member of a team, then my tasks there become unassigned (system action), my comments and history show "deleted user", and my reminders are cancelled.
- **Pending items:** Given I have pending invites, an ownership offer made to me, or pending unassignment requests, then they are all cancelled (ACS-8).
- **Owner blocked:** Given I own a team workspace, then deletion is refused until I transfer or delete it.
- **Wrong password:** then deletion is refused.
- *Covers:* FR-ACC-08 · *NFRs:* PRIV-01, PRIV-02

---

## Workspaces & membership (WS)

### US-WS-01 Create a team workspace
*As a user, I want to create a team workspace, so that my team can work together.*
- **Happy path:** Given a valid name, then the workspace is created, I am its **Owner**, and its time zone is mine unless I choose another.
- **Validation:** a name that is empty, whitespace-only or over 100 characters is refused.
- **Limit:** Given I already belong to 20 team workspaces, then creation is refused; given 19, then it is accepted.
- *Covers:* FR-WS-01 · *NFRs:* PERF-04

### US-WS-02 See my workspaces
*As a user, I want to list my workspaces with my role in each, so that I can move between them.*
- **Happy path:** The list shows my personal workspace and each team workspace with my role.
- **Deleted workspace:** Given a team I own was deleted, then I see it marked as deleted; its Members do not see it.
- *Covers:* FR-WS-02

### US-WS-03 See who is in a workspace
*As a workspace member, I want to see the members and their roles, so that I know who I am working with.*
- **Happy path:** The list shows every current member and whether they are Owner or Member.
- **Outsider:** gets "not found".
- *Covers:* FR-WS-03, FR-API-01

### US-WS-04 Change workspace settings
*As an Owner, I want to rename the workspace and set its time zone, so that it matches how my team works.*
- **Happy path:** The name changes. A time zone change keeps every due date's calendar date and time (Friday 17:00 stays Friday 17:00) and is recorded in workspace history.
- **Permission:** a Member gets "forbidden".
- **Validation:** name limits as in US-WS-01; an unknown time zone is refused.
- *Covers:* FR-WS-04

### US-WS-05 Invite someone
*As an Owner, I want to invite a user by username, so that they can join my team.*
- **Happy path:** Given an existing username, then a pending invite is created and the invitee is notified.
- **Unknown username:** gets "user not found".
- **Duplicates:** inviting a current member, or someone with a pending invite, is refused.
- **Capacity:** Given 48 members and 2 pending invites, then a new invite is refused; given 48 members and 1 pending invite, then it is accepted.
- **Former members:** Given someone who left earlier, then they can be invited again.
- **Permission:** a Member gets "forbidden".
- *Covers:* FR-WS-05

### US-WS-06 Respond to an invite
*As an invited user, I want to accept or decline an invite, so that I choose which teams I join.*
- **Accept:** I become a Member and the Owner is notified; if I was a member before, the "former member" label disappears from my earlier content.
- **Decline:** I do not join; the Owner is notified.
- **My limit:** Given I already belong to 20 team workspaces, then accepting is refused and the invite stays pending.
- **Expired or revoked invite:** cannot be accepted.
- **Not mine:** responding to someone else's invite gets "not found".
- *Covers:* FR-WS-06

### US-WS-07 Manage pending invites
*As an Owner, I want to see and revoke pending invites, so that I control who can still join.*
- **List:** shows pending invites with the invitee and date.
- **Revoke:** the invite can no longer be accepted.
- **Expiry:** Given an invite older than 7 days, then it is expired and cannot be accepted.
- **Permission:** a Member gets "forbidden".
- *Covers:* FR-WS-07

### US-WS-08 Leave a workspace
*As a Member, I want to leave a team, so that I am no longer part of work I have finished with.*
- **Happy path:** I lose access; my tasks become unassigned (system action) and reset to To Do; my reminders there are cancelled; the Owner is notified; my content shows "Name (former member)".
- **Owner:** Given I am the Owner, then leaving is refused until ownership is transferred; a sole Owner can only delete the workspace.
- **Pending offer to me:** Given an ownership offer made to me, then it is cancelled.
- **My requests:** Given my pending unassignment requests, then they are cancelled because the tasks were reassigned.
- **Personal workspace:** leaving it is refused.
- *Covers:* FR-WS-08

### US-WS-09 Remove a member
*As an Owner, I want to remove a Member, so that former colleagues no longer have access.*
- **Happy path:** The same cleanup as US-WS-08; the removed person is notified; other members see "X is no longer a member", and the Owner sees "removed".
- **Permission:** a Member gets "forbidden"; the Owner cannot remove themselves.
- *Covers:* FR-WS-09

### US-WS-10 Offer ownership
*As an Owner, I want to offer ownership to a Member, so that I can hand over the team.*
- **Happy path:** The Member gets an always-on notification and the offer is pending.
- **One at a time:** a second offer while one is pending is refused.
- **Withdraw:** I can withdraw a pending offer.
- **Expiry and auto-cancel:** the offer expires after 7 days, and is cancelled if the target leaves or is removed.
- **Validation:** offering ownership to myself or to a non-member is refused.
- **Permission:** a Member gets "forbidden".
- *Covers:* FR-WS-10

### US-WS-11 Accept or decline ownership
*As a Member offered ownership, I want to accept or decline, so that I never become Owner against my will.*
- **Accept:** I become Owner; the old Owner becomes a Member and is notified; the change is recorded in workspace history. Tasks the old Owner assigned stay locked (ED-3).
- **Decline:** nothing changes; the Owner is notified.
- **Expired or withdrawn offer:** cannot be accepted.
- *Covers:* FR-WS-10

### US-WS-12 Delete a team workspace
*As an Owner, I want to delete a team workspace, so that finished projects don't clutter everyone's list.*
- **Happy path:** Members lose access; its reminders and notifications stop; its pending invites and ownership offer are cancelled.
- **Permission:** a Member gets "forbidden".
- **Personal workspace:** deleting it directly is refused (only via account deletion).
- *Covers:* FR-WS-11

### US-WS-13 Restore a deleted workspace
*As an Owner, I want to restore a deleted workspace within 30 days, so that a mistaken deletion isn't a disaster.*
- **Happy path:** Given 29 days after deletion, then the workspace is restored, Members regain access, and tasks deleted before the workspace keep their own countdown.
- **Too late:** Given more than 30 days, then everything in it has been permanently purged and it cannot be restored.
- **Permission:** only the Owner can restore it.
- *Covers:* FR-WS-12

---

## Tasks & statuses (TSK)

*Editors* of a task are its creator, its assignee and the Owner (T-E).

### US-TSK-01 Create a team task
*As a workspace member, I want to add a task to the team workspace, so that work is captured where everyone can see it.*
- **Happy path:** Given a valid title, when I create a task, then it starts **unassigned**, in **To Do**, with priority **None**, and I watch it automatically.
- **Optional fields:** a description, a due date (with or without a time) and a priority are saved when given.
- **Validation:** a title that is empty, whitespace-only or over 200 characters is refused; a description over 10,000 characters is refused; an unknown priority is refused.
- **Limit:** Given 10,000 open tasks, then creation is refused; given 9,999, then it is accepted; Done tasks don't count. Given two simultaneous creations at 9,999, then exactly one succeeds.
- **Outsider:** gets "not found".
- *Covers:* FR-TSK-01 · *NFRs:* PERF-01, PERF-04, REL-04

### US-TSK-02 Create a personal task
*As a user, I want to add tasks to my personal workspace, so that I can track my own work.*
- **Happy path:** The task is **assigned to me** automatically and starts in To Do.
- **Validation:** as in US-TSK-01.
- *Covers:* FR-TSK-01

### US-TSK-03 Browse tasks
*As a workspace member, I want to open a task and list the workspace's tasks, so that I can see what's going on.*
- **Default order:** Urgent first, then due soonest, then oldest created.
- **Pagination:** 20 per page by default, at most 100; each page says whether more exist.
- **Deleted tasks:** not listed; opening one outside the trash gets "not found".
- **Outsider:** gets "not found".
- *Covers:* FR-TSK-02 · *NFRs:* PERF-01

### US-TSK-04 Edit task details
*As an editor of a task, I want to change its title, description, due date and priority, so that it stays accurate.*
- **Happy path:** The change is saved; history records before/after values (for the description, only "description changed").
- **Creator keeps rights:** Given a task I created that is now assigned to someone else, then I can still edit it.
- **Permission:** a Member who is neither creator nor assignee gets "forbidden".
- **Conflict:** Given someone saved a change after I loaded the task, when I save, then I get a **conflict** and nothing is overwritten.
- **Done task:** can be edited. **Deleted task:** editing is refused.
- *Covers:* FR-TSK-03 · *NFRs:* REL-04

### US-TSK-05 Move a task through its workflow
*As the assignee (or the Owner), I want to change a task's status, so that everyone knows its progress.*
- **Allowed moves:** To Do→In Progress; In Progress→Done or To Do; Blocked→In Progress or To Do; Done→To Do (reopen, keeping the assignee).
- **Refused moves:** To Do→Done and To Do→Blocked.
- **Permission:** a creator who is not the assignee gets "forbidden"; on an **unassigned** task only the Owner can change the status.
- **Checklist:** Given unchecked items, then Done is still allowed and history notes "x of y done".
- **Reopen at the limit:** Given 10,000 open tasks, when I reopen a Done task, then it is refused; given 9,999, then it is accepted.
- *Covers:* FR-TSK-04

### US-TSK-06 Flag a task as blocked
*As the assignee, I want to mark a task Blocked with a reason, so that the team knows why it stalled.*
- **Happy path:** In Progress→Blocked with a reason; the reason is visible to everyone who can see the task, and the response notes that it is visible to the team.
- **Validation:** a missing or blank reason, or one over 500 characters, is refused.
- **Change the reason:** Given a Blocked task, when the assignee or Owner changes the reason, then it stays Blocked and history records the previous and new reason; another Member gets "forbidden".
- **Unblock:** leaving Blocked clears the active reason; history keeps it.
- *Covers:* FR-TSK-04

### US-TSK-07 Set a due date
*As an editor, I want to give a task a due date, with or without a time, so that deadlines are clear.*
- **Date only:** due at **end of that day** in the workspace time zone.
- **Overdue:** Given the due date has passed and the task is not Done, then it is overdue; given no due date, then it is never overdue (OD-1); given Done, then it is not overdue.
- **Past date:** accepted; the task is overdue immediately.
- **Remove:** clearing the due date makes the task no longer overdue.
- *Covers:* FR-TSK-05

### US-TSK-08 Delete a task
*As an editor of a task, I want to delete it, so that mistakes and obsolete work disappear.*
- **Happy path:** The task leaves lists, dashboards and search; its reminders pause; links to it are hidden.
- **Side effects:** a pending unassignment request on it is cancelled.
- **Permission:** a Member who is neither creator nor assignee gets "forbidden".
- *Covers:* FR-TSK-06

### US-TSK-09 Look in the trash
*As a workspace member, I want to see deleted tasks, so that I can find something removed by mistake.*
- **Happy path:** Shows deleted tasks, most recently deleted first, with who deleted each, when, and the days left.
- **Visibility:** all members; an outsider gets "not found".
- *Covers:* FR-TSK-07

### US-TSK-10 Restore a task
*As the person who deleted a task (or the Owner), I want to restore it, so that a mistake can be undone.*
- **Happy path:** The task returns with its links and its future reminders; reminders whose time passed are skipped.
- **Assignee gone:** Given the assignee has left, then the task returns unassigned in To Do.
- **Deleter left:** Given the person who deleted it has left, then only the Owner can restore it.
- **Permission:** any other Member gets "forbidden".
- **Stays Done:** Given a Done task whose assignee is still a member, then restoring succeeds even at 10,000 open tasks; it stays Done and uses no slot.
- **Becomes open:** Given a Done task whose assignee has left, then it returns unassigned in To Do and counts toward the limit; at 10,000 open tasks, restoring it is refused.
- **Open task at the limit:** Given an open task and 10,000 open tasks, then restoring it is refused.
- *Covers:* FR-TSK-08 · *NFRs:* REL-04

### US-TSK-11 Old deleted tasks are purged
*As a user, I want tasks in the trash to be permanently removed after 30 days, so that deleted data doesn't linger.*
- **Day 29:** still restorable. **After 30 days:** gone, with its history; workspace history keeps only "task deleted".
- *Covers:* FR-TSK-09 · *NFRs:* PRIV-02

---

## Assignment & watchers (ASG)

### US-ASG-01 Assign work to a team member
*As an Owner, I want to assign or reassign a task to a member, so that every task has a clear owner.*
- **Happy path:** The member becomes assignee; the assignment is **Owner-assigned** (locked); the member is notified (always on) and starts watching.
- **Reassign:** the previous assignee is notified, loses their reminders on the task and keeps watching; the **status is kept**.
- **Locking a claim:** Given a task a Member self-assigned, when I assign it to the same Member, then it becomes locked.
- **Done task:** reassigning is allowed; it stays Done.
- **Validation:** assigning a non-member is refused.
- **Permission:** a Member assigning someone else gets "forbidden".
- **Deleted task:** refused.
- *Covers:* FR-ASG-01, FR-ASG-05

### US-ASG-02 Take a task off someone
*As an Owner, I want to unassign a task, so that it goes back to the pool for someone else.*
- **Happy path:** The task becomes unassigned and resets to **To Do**; the person is notified and their reminders on it are cancelled.
- **Permission:** a Member unassigning someone else gets "forbidden".
- *Covers:* FR-ASG-01, FR-ASG-05

### US-ASG-03 Pick up a task
*As a member, I want to self-assign an unassigned task, so that I can take on work without waiting.*
- **Happy path:** I become assignee (self-assigned, not locked) and start watching.
- **Already assigned:** refused.
- **Race:** Given two members self-assign at the same moment, then one succeeds and the other gets "already taken".
- **Deleted task:** refused.
- *Covers:* FR-ASG-02 · *NFRs:* REL-04

### US-ASG-04 Hand back a task I picked up
*As a member, I want to unassign myself from a task I self-assigned, so that I can back out of work I claimed.*
- **Happy path:** The task returns to the pool and resets to To Do; the Owner is notified; my reminders on it are cancelled.
- **Locked:** Given the Owner assigned it, then it is refused; I must request release (US-ASG-05).
- **Done:** refused.
- *Covers:* FR-ASG-03

### US-ASG-05 Ask to be released from a task
*As a Member assigned a task by the Owner, I want to request unassignment with a reason, so that I can hand back work I can't do.*
- **Happy path:** The request is pending and the Owner is notified (always on).
- **Validation:** a missing reason or one over 500 characters is refused.
- **One at a time:** a second request is refused.
- **Withdraw:** I can withdraw my pending request.
- **Auto-cancel:** cancelled if the task is completed, deleted or reassigned.
- **Not locked:** requesting on a self-assigned task is refused (I can unassign myself).
- **Done task:** Given an Owner-assigned task that is Done, then a request is refused.
- *Covers:* FR-ASG-04

### US-ASG-06 Decide a release request
*As an Owner, I want to approve or decline release requests, so that I stay in control of assignments.*
- **Approve:** the task returns to the pool and resets to To Do; the Member is notified.
- **Decline:** the Member keeps the task and is notified.
- **No longer pending:** deciding a withdrawn or cancelled request is refused.
- **Permission:** a Member gets "forbidden".
- *Covers:* FR-ASG-04

### US-ASG-07 See who assigned what
*As a workspace member, I want to see a task's assignment history, so that ownership is never a mystery.*
- **Happy path:** Every assignment change shows who made it (or "system") and when, including request steps and automatic unassignment on leaving or removal.
- *Covers:* FR-ASG-06 · *NFRs:* REL-04

### US-ASG-08 Follow a task
*As a member, I want to watch or unwatch a task, so that I get updates on what matters to me.*
- **Watch / unwatch:** only for myself; not recorded in history.
- **Automatic:** the creator, the assignee and commenters are watchers; each can unwatch.
- **Watcher list:** visible to all members.
- **Deleted task:** watching can't change, and watchers get no notifications about it.
- **Personal workspace:** no watching.
- *Covers:* FR-ASG-07

---

## Collaboration (COL)

### US-COL-01 Comment on a task
*As a workspace member, I want to comment on a task, so that the discussion stays with the work.*
- **Happy path:** The comment is added; I start watching; every other watcher is notified once.
- **Done task:** allowed. **Deleted task:** refused.
- **Validation:** an empty comment or one over 5,000 characters is refused.
- *Covers:* FR-COL-01

### US-COL-02 Read the discussion
*As a workspace member, I want to read a task's comments, so that I can catch up.*
- **Order:** oldest first, paginated, flat (no threads).
- **Markers:** deleted comments show "Comment deleted"; edited ones show "Edited"; authors show as name, "Name (former member)" or "deleted user".
- *Covers:* FR-COL-02

### US-COL-03 Edit my comment
*As a comment's author, I want to edit it, so that I can fix mistakes.*
- **Happy path:** The comment shows "Edited"; the earlier version is kept in history.
- **Mentions:** only mentions newly added by the edit notify.
- **Permission:** anyone else, including the Owner, gets "forbidden".
- *Covers:* FR-COL-03

### US-COL-04 Delete a comment
*As a comment's author (or the Owner), I want to delete it, so that mistakes, such as a pasted password, are really gone.*
- **Happy path:** The comment shows "Comment deleted"; its text and all earlier versions are erased; history shows only who deleted whose comment, and when.
- **Permission:** another Member gets "forbidden".
- *Covers:* FR-COL-04 · *NFRs:* SEC-04, PRIV-02

### US-COL-05 Mention a teammate
*As a member, I want to @mention someone in a comment, so that they are pulled into the conversation.*
- **Happy path:** writing `@priya` notifies Priya; she does not become a watcher.
- **Plain text:** a non-member or unknown username, and `@all`, stay plain text and notify nobody.
- **Self:** mentioning myself notifies nobody.
- **Departure:** Given Priya later leaves, then the mention shows as plain text.
- **Personal workspace:** no mentions.
- *Covers:* FR-COL-05

### US-COL-06 Link related tasks
*As an editor, I want to link a task to a related task, so that connected work is easy to follow.*
- **Happy path:** The link appears on both tasks.
- **Refused:** a link to itself, a duplicate, or a task in another workspace.
- **Limit:** at most **50 links per task in total**, related tasks and URLs combined (CO-5); given 49 task links and 1 URL, then any further link is refused.
- **Deleted target:** the link is hidden while the other task is in the trash and reappears on restore.
- **Permission:** a non-editor gets "forbidden".
- *Covers:* FR-COL-06

### US-COL-07 Attach a web link
*As an editor, I want to add a URL to a task, so that outside resources are one click away.*
- **Happy path:** an `https://…` URL is saved; it is never fetched and no preview is made.
- **Refused:** `javascript:` and other non-http(s) schemes, malformed URLs, or more than 2,048 characters.
- **Limit:** the combined 50-link total, as in US-COL-06.
- *Covers:* FR-COL-07 · *NFRs:* SEC-03

### US-COL-08 Build a checklist
*As an editor, I want to add, edit, remove and reorder checklist items, so that I can break work into steps.*
- **Happy path:** Changes are saved; additions, removals and text edits (before/after) appear in history; reordering does not (CO-6).
- **Limits:** a 51st item is refused; an empty item or one over 200 characters is refused.
- **Permission:** a non-editor gets "forbidden".
- *Covers:* FR-COL-08

### US-COL-09 Tick off checklist items
*As the assignee (or the Owner), I want to check items off, so that progress is visible.*
- **Happy path:** Checking and unchecking are recorded in history.
- **No auto-complete:** checking every item leaves the status unchanged.
- **Reopen:** checked items stay checked.
- **Permission:** a creator who is not the assignee gets "forbidden".
- *Covers:* FR-COL-09

### US-COL-10 Keep notes on personal tasks
*As a user, I want to write, read, edit and delete notes on my personal tasks, so that I can log progress for myself.*
- **Add:** a note is saved with no notifications and no watching; limits as for comments (1–5,000 characters).
- **Read:** oldest first, paginated, with "Edited" and "Comment deleted" markers.
- **Edit:** the note shows "Edited"; earlier versions are kept in history.
- **Delete:** the text and all earlier versions are erased; history records only the deletion.
- **No mentions:** `@username` stays plain text.
- **Deleted task:** adding or changing notes is refused until the task is restored.
- *Covers:* FR-COL-01, FR-COL-02, FR-COL-03, FR-COL-04, FR-COL-05


---

## History & activity feed (HIS)

### US-HIS-01 See what happened to a task
*As a workspace member, I want to read a task's history, so that I understand how it got to its current state.*
- **Happy path:** newest first, paginated; each entry shows the actor (or "system") and the time; short fields show before and after values; the description shows "description changed".
- **People:** current members by name; people who left as "Name (former member)"; deleted accounts as "deleted user".
- **Not shown:** watch and unwatch events.
- **Deleted comments:** shown only as "comment by X deleted by Y", with no text.
- **Task in the trash:** its history can be read, read-only, by anyone who can see the trash (HI-6).
- **Outsider:** "not found".
- *Covers:* FR-HIS-01, FR-HIS-03, FR-HIS-04, FR-HIS-07

### US-HIS-02 Never lose track of a change
*As a workspace member, I want every change to come with its history entry, so that history can be trusted completely.*
- **Together:** Given a change whose history entry can't be saved, then the change is not saved either and the client gets an error.
- **No partial edits:** Given a failure partway through a change, then neither the task nor its history shows any part of it.
- *Covers:* FR-HIS-02 · *NFRs:* REL-04

### US-HIS-03 Follow the workspace activity feed
*As a workspace member, I want a feed of what's happening across the workspace, so that I stay aware without opening every task.*
- **Happy path:** task and membership events, newest first, paginated (20 default, 100 maximum; AP-2).
- **Summaries:** for example "Asha commented on *Fix login bug*", **without the comment text** (HI-1).
- **Sensitivity:** Members see joins, leaves, ownership transfers and time zone changes; only the **Owner** sees invite details and removals; others see "X is no longer a member".
- **Deleted tasks:** their entries are hidden while in the trash, return on restore, disappear on purge.
- *Covers:* FR-HIS-05, FR-HIS-06, FR-HIS-07

### US-HIS-04 Narrow down the feed
*As a workspace member, I want to filter the feed by task, person or event type, so that I can find what I'm looking for.*
- **Happy path:** each filter alone, and combined, shows only matching entries.
- **Former members:** can be chosen as the person.
- **No matches:** an empty page, not an error.
- *Covers:* FR-HIS-06

### US-HIS-05 Review my own activity
*As a user, I want an activity feed for my personal workspace, so that I can look back on what I did.*
- **Happy path:** only my own task events; no membership events.
- *Covers:* FR-HIS-06

---

## Reminders & notifications (NTF)

### US-NTF-01 Set a reminder
*As anyone who can see a task, I want to set a reminder for myself, so that I don't forget its deadline.*
- **Happy path:** Given a task due Friday 17:00, when I set "1 day before", then I am reminded Thursday 17:00 in-app; nobody else sees the reminder.
- **Date-only task:** Given a task due Friday (no time), then reminders are calculated from Friday 09:00 in the workspace time zone (DUE-3).
- **Boundaries:** "at due time" and "30 days before" accepted; "31 days before" refused (RE-1).
- **No due date:** refused (RE-1).
- **Already past:** refused (RE-4).
- **Limit:** my 6th reminder on the same task is refused (RE-5); other people's reminders don't count.
- **Done or deleted task:** creating a reminder is refused (RE-8).
- **Personal workspace:** works the same way.
- *Covers:* FR-NTF-01

### US-NTF-02 Change or remove my reminders
*As a user, I want to edit or delete my reminders, so that they match my plans.*
- **Edit:** a new offset is saved, with the same rules as US-NTF-01, including RE-8 (no edits on Done or deleted tasks).
- **Delete:** the reminder is gone and won't fire.
- **Privacy:** someone else's reminder gets "not found".
- *Covers:* FR-NTF-01

### US-NTF-03 Get reminders exactly when I asked
*As a user, I want my reminder delivered on time and only once, so that I can rely on it.*
- **On time:** delivered within 1 minute of its time.
- **Never twice:** Given a retry or a restart, then I get exactly one notification.
- **Not lost:** Given the server restarts before the reminder time, then it is still delivered.
- **Always on:** reminders can't be muted (NT-1).
- *Covers:* FR-NTF-02 · *NFRs:* REL-02, OPS-03

### US-NTF-04 Reminders follow the task
*As a user, I want my reminders to adjust when the task changes, so that they're never wrong or stale.*
- **Due date moves:** "1 day before" follows the new date (RE-2).
- **Due date removed:** the task's reminders are cancelled (RE-2).
- **Done:** no reminders fire; **reopened:** future reminders resume (RE-3).
- **Unassigned:** the previous assignee's reminders on the task are cancelled (ED-7); watchers keep theirs.
- **Left the workspace:** all my reminders there are cancelled (RM-2).
- **Deleted, then restored:** reminders pause; on restore, future ones resume and missed ones are skipped (RM-2).
- **Workspace deleted:** its reminders stop (WS-2).
- *Covers:* FR-NTF-03

### US-NTF-05 Be told about what involves me
*As a user, I want in-app notifications for events that concern me, so that I can react without checking everything.*
- **Types:** every NT-1 type is produced in its situation; for example, Priya is notified when the Owner assigns her a task.
- **Own actions:** never notify the person who did them.
- **One per event:** Given Priya watches a task and is @mentioned in a new comment, then she gets **one** notification, of the most specific type (the mention) (NT-2).
- **Mutes and overlaps:** it is suppressed only if **every** type that applies to her is muted (NT-2).
- *Covers:* FR-NTF-04

### US-NTF-06 Work through my notifications
*As a user, I want to list my notifications and mark them read, so that I know what still needs attention.*
- **List:** newest first, paginated, with an unread count.
- **Mark read:** one, or all; the unread count updates.
- **Retention:** notifications older than 90 days are gone (RE-6).
- **Out of reach:** Given a notification about a now-deleted task, or a workspace I left, then opening it shows "no longer available" and reveals nothing current (RE-7).
- *Covers:* FR-NTF-05

### US-NTF-07 Mute the noise
*As a user, I want to mute notification types I don't need, so that important ones stand out.*
- **Mute:** a muted type no longer appears in my list or unread count, in any workspace; the events still appear in history.
- **Unmute:** new notifications of that type appear again; ones from the muted period don't reappear.
- **Always-on types:** muting one is refused (NT-1).
- *Covers:* FR-NTF-06

---

## Views (VW)

### US-VW-01 See team health at a glance
*As a workspace member, I want a team dashboard, so that I can see where the team stands and where help is needed.*
- **Totals:** by status, plus overdue, blocked, urgent and unassigned counts, and tasks completed in the last 7 days in the workspace time zone (VI-3).
- **Named lists:** overdue (title + assignee), blocked (title + assignee + reason), urgent; unassigned tasks show as "Unassigned".
- **Top 10:** each list shows the 10 most urgent (overdue by lateness, blocked by time blocked), with a paginated "see all" (DB-1).
- **Excluded:** deleted tasks.
- **Outsider:** "not found".
- *Covers:* FR-VW-01 · *NFRs:* PERF-02

### US-VW-02 Balance the workload
*As an Owner, I want to see each member's open, overdue and blocked tasks, so that I can spread the work fairly.*
- **Happy path:** one row per current member including me, plus an "Unassigned" row, sorted by most open tasks first (VI-4).
- **Former members:** not listed (their tasks were unassigned).
- **Permission:** a Member gets "forbidden".
- *Covers:* FR-VW-02 · *NFRs:* PERF-02

### US-VW-03 See how I'm doing overall
*As a user, I want a personal dashboard across all my workspaces, so that I see my whole load in one place.*
- **Happy path:** the team-dashboard totals, counting only tasks assigned to me in every workspace I belong to (VI-2).
- **Workspace filter:** narrows the totals to one workspace.
- **Excluded:** workspaces I left, deleted workspaces, deleted tasks.
- *Covers:* FR-VW-03 · *NFRs:* PERF-02

### US-VW-04 Plan my day
*As a user, I want "My work" to group my tasks by urgency, so that I know what to do next.*
- **Groups:** Overdue (each task's workspace time zone), Due today (my time zone), Upcoming (every future due date, soonest first; VI-1), No due date.
- **Watched:** a toggle adds tasks I watch.
- **Context:** each task shows its workspace name.
- **Time zones:** Given a task due 23:00 in a workspace 5 hours ahead of me, then it is grouped by **my** "today", while its overdue status follows **its** workspace.
- *Covers:* FR-VW-04 · *NFRs:* PERF-02

### US-VW-05 Filter task lists
*As a user, I want to filter tasks, so that I see exactly the work I care about.*
- **Filters:** status, priority, assignee (including "unassigned" and "me"), creator, due date range, overdue, watched by me; combined filters must all match.
- **Personal workspace:** assignee, creator and watched filters are refused (VI-6).
- **Invalid values:** an unknown status, or a range ending before it starts, is refused with a field error.
- *Covers:* FR-VW-05

### US-VW-06 Search for a task
*As a user, I want to search titles and descriptions, so that I can find "that task about invoices".*
- **Happy path:** "invo" finds "Invoice review"; letter case is ignored (VI-5).
- **Boundary:** 1 character is refused; 2 are accepted (VI-5).
- **Scope:** one workspace, or within "My work"; deleted tasks and comment text are excluded (SF-4).
- *Covers:* FR-VW-06 · *NFRs:* PERF-02

---

## API conventions (API)

### US-API-01 Keep my workspaces invisible to outsiders
*As a user, I want outsiders unable to see or even detect my workspaces, so that our work stays private.*
- **Happy path:** any outsider request for a workspace, task, comment or history entry gets the **same "not found"** as an ID that doesn't exist.
- **No hints:** the error body and status don't differ between the two cases.
- *Covers:* FR-API-01

### US-API-02 Rules can't be bypassed
*As an Owner, I want every rule enforced by the server, so that a modified client can't break our permissions.*
- **Happy path:** a request that breaks a permission rule gets "forbidden" (or "not found" for outsiders), whatever client sent it.
- *Covers:* FR-API-02

### US-API-03 Retry safely
*As a client developer, I want to retry a request without creating duplicates, so that flaky networks don't corrupt data.*
- **Happy path:** repeating a create with the same idempotency key within 24 hours returns the original result and creates nothing new (AP-1).
- **Misuse:** reusing a key with a **different** request is refused.
- **Expired key:** after 24 hours it is treated as new.
- *Covers:* FR-API-03 · *NFRs:* REL-04

### US-API-04 Never overwrite someone else's change
*As a client developer, I want stale updates rejected, so that users don't silently lose each other's work.*
- **Happy path:** an update based on the current version succeeds.
- **Stale:** an update based on an older version gets a **conflict**; nothing changes.
- *Covers:* FR-API-04 · *NFRs:* REL-04

### US-API-05 Handle errors in code
*As a client developer, I want consistent errors, so that my app can react to each case.*
- **Shape:** every error has a stable code and a message.
- **Validation:** field errors name each failing field and why.
- **Stability:** the same situation always produces the same code.
- *Covers:* FR-API-05

### US-API-06 Page through long lists
*As a client developer, I want predictable pagination, so that large lists stay fast.*
- **Defaults:** 20 per page; 100 accepted; 101 refused (AP-2).
- **More:** each page says whether more results exist.
- *Covers:* FR-API-06 · *NFRs:* PERF-01

### US-API-07 Know when to slow down
*As a client developer, I want rate-limit errors to say when to retry, so that my app backs off correctly.*
- **Happy path:** over the limit, requests are refused and the error says when to retry.
- **Sensitive actions:** sign-up, login and password reset have stricter limits; exact numbers are set during architecture.
- *Covers:* FR-API-07

### US-API-08 Stable API
*As a client developer, I want breaking changes only in new API versions, so that my app keeps working.*
- **Happy path:** API version 1 is available; adding a response field doesn't break version 1 clients.
- **Unknown version:** "not found".
- *Covers:* FR-API-08

### US-API-09 Unambiguous dates and times
*As a client developer, I want times with their time zone and plain dates for date-only due dates, so that "Friday" never becomes Thursday.*
- **Times:** every time includes its time zone in a standard format.
- **Dates:** a date-only due date is sent and accepted as a plain date.
- **Invalid:** a malformed date or time is refused with a field error.
- *Covers:* FR-API-09
---

## Traceability matrix (requirement → stories)

| Requirement | Stories |
|-------------|---------|
| FR-ACC-01 … FR-ACC-08 | US-ACC-01 … US-ACC-08 (one each, same number) |
| FR-WS-01 … FR-WS-09 | US-WS-01 … US-WS-09 (one each, same number) |
| FR-WS-10 | US-WS-10, US-WS-11 |
| FR-WS-11 | US-WS-12 |
| FR-WS-12 | US-WS-13 |
| FR-TSK-01 | US-TSK-01, US-TSK-02 |
| FR-TSK-02 | US-TSK-03 |
| FR-TSK-03 | US-TSK-04 |
| FR-TSK-04 | US-TSK-05, US-TSK-06 |
| FR-TSK-05 | US-TSK-07 |
| FR-TSK-06 | US-TSK-08 |
| FR-TSK-07 | US-TSK-09 |
| FR-TSK-08 | US-TSK-10 |
| FR-TSK-09 | US-TSK-11 |
| FR-ASG-01 | US-ASG-01, US-ASG-02 |
| FR-ASG-02 | US-ASG-03 |
| FR-ASG-03 | US-ASG-04 |
| FR-ASG-04 | US-ASG-05, US-ASG-06 |
| FR-ASG-05 | US-ASG-01, US-ASG-02 |
| FR-ASG-06 | US-ASG-07 |
| FR-ASG-07 | US-ASG-08 |
| FR-COL-01 | US-COL-01, US-COL-10 |
| FR-COL-02 | US-COL-02, US-COL-10 |
| FR-COL-03 | US-COL-03, US-COL-10 |
| FR-COL-04 | US-COL-04, US-COL-10 |
| FR-COL-05 | US-COL-05, US-COL-10 |
| FR-COL-06 … FR-COL-09 | US-COL-06 … US-COL-09 (one each, same number) |
| FR-HIS-01, FR-HIS-03, FR-HIS-04 | US-HIS-01 |
| FR-HIS-02 | US-HIS-02 |
| FR-HIS-05 | US-HIS-03 |
| FR-HIS-06 | US-HIS-03, US-HIS-04, US-HIS-05 |
| FR-HIS-07 | US-HIS-01, US-HIS-03 |
| FR-NTF-01 | US-NTF-01, US-NTF-02 |
| FR-NTF-02 … FR-NTF-06 | US-NTF-03 … US-NTF-07 (one each, in order) |
| FR-VW-01 … FR-VW-06 | US-VW-01 … US-VW-06 (one each, same number) |
| FR-API-01 | US-API-01, US-WS-03 and every "outsider" criterion |
| FR-API-02 … FR-API-09 | US-API-02 … US-API-09 (one each, same number) |
