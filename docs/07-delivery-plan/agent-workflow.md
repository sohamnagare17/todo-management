# Agent workflow (Supervisor and Workers)

Approved as DLV-17. Identity and permissions: DLV-4 in [ci-cd-plan.md](ci-cd-plan.md). Issues: [work-breakdown.md](work-breakdown.md).

## Roles
- **Supervisor:** picks ready issues (all dependencies merged), assigns one issue per Worker, reviews each PR against its issue, then asks the user. Never merges, never pushes code.
- **Workers (2–4):** one issue each, one PR each.
- **The user:** approves and merges every PR (TRN-9, DLV-2).

## Worker count
Two in M0 and M1 (mostly sequential work); up to four from M2, when independent issues exist.

## Isolation and branches
- Each Worker works in its own **git worktree** on its own branch; working folders are never shared.
- Branch names: `<type>/<issue-id>-<short-name>`, e.g. `feat/m1-03-login-logout`, `ci/ci-6-deploy-k3d`.

## Pull requests
- Title: a Conventional Commit, e.g. `feat(auth): log in and log out (M1-03)` (DLV-1).
- Body: `Closes #<n>`; traced FR, US and decision IDs; what was tested; open points.

## Avoiding conflicts
- Two issues that change the same migration folder or the same spec section never run at the same time.
- The Supervisor assigns migration numbers when assigning an issue.
- After each merge, the Supervisor asks Workers with outdated branches to rebase.

## Supervisor checks before asking the user
1. All required checks green.
2. Scope matches the issue; nothing extra.
3. Traced `@US-` scenarios exist and pass.
4. Spec and documents updated where affected.
5. No secrets.

Then a one-paragraph summary goes to the user, who reviews and merges.

## Ambiguity
A Worker that finds an issue ambiguous, or in conflict with a decision, stops and reports. The Supervisor brings it to the user as a question. No agent decides product behaviour.
