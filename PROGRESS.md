# Progress

## Current phase
**Phase 9: Implementation is in progress** (started 2026-12-22). **M0 (walking skeleton) complete** (2026-12-24); next M1 (Accounts).

Phase 3 steps: (1) settle open questions; (2) functional requirements per feature area (FR-xxx, each approved by the user); (3) non-functional requirements; (4) user stories with acceptance criteria (US-xxx); (5) consistency check, document updates, commit after approval.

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
| 2026-12-21 | **Phase 3 started.** Q1 resolved: password change + reset with one-time recovery codes, no email (AC-1 Approved, AC-2 Delegated, history note on OP-1). |
| 2026-12-21 | Q2 resolved: reminders are personal; anyone who can see a task can set their own (RM-1 Approved). RM-2 (reminder cleanup) approved. |
| 2026-12-21 | Q4 resolved: deleted team workspaces are recoverable for 30 days (WS-1 Approved, WS-2 Delegated). |
| 2026-12-21 | Q5 resolved: a new team workspace copies the Owner's time zone (TZ-1 Approved, TZ-2 Delegated). |
| 2026-12-21 | Q6 resolved: a former Member's content shows their name with a "former member" label (FM-1 Approved). |
| 2026-12-21 | Q7 resolved: workspace history visibility split by sensitivity (VH-1 Approved, VH-2 Delegated). |
| 2026-12-21 | Q8 resolved: overdue definition and team dashboard list details approved (OD-1, DB-1). |
| 2026-12-21 | Q9 resolved: mutable vs. always-on notification types (NT-1 Approved). |
| 2026-12-21 | Q10 resolved: field length limits (FL-1 Approved). |
| 2026-12-21 | Q12 resolved: only the Owner restores a task whose deleter has left (TR-3 Approved). |
| 2026-12-21 | Q3 resolved: all parked reminder ideas added to the V2 backlog (history note on OP-2 and P1-X). |
| 2026-12-21 | Q11 resolved: contract-first phase order (PH-1 Approved). **Phase 3 step 1 complete:** all open questions resolved. |
| 2026-12-21 | Functional requirements format and area order approved (REQ-1). Q14 resolved: no email on accounts in V1; username + password; invites by username (EM-1 Approved; history note on INV-1). |
| 2026-12-21 | FR area 1, **Accounts & security (ACC)**, approved and written (FR-ACC-01 to 08; ACS-1 to ACS-6 Approved). `docs/02-requirements/` created. |
| 2026-12-21 | FR area 2, **Workspaces & membership (WS)**, approved and written (FR-WS-01 to 12; WSM-1 to WSM-5 Approved; S3 history note on NF-S). |
| 2026-12-21 | FR area 3, **Tasks & statuses (TSK)**, approved and written (FR-TSK-01 to 09; TK-1 to TK-5 Approved; history note on NF-2). |
| 2026-12-21 | FR area 4, **Assignment & watchers (ASG)**, approved and written (FR-ASG-01 to 07; AS-1 to AS-5 Approved). |
| 2026-12-21 | FR area 5, **Collaboration (COL)**, approved and written (FR-COL-01 to 09; CO-1 to CO-6 Approved). |
| 2026-12-21 | FR area 6, **History & activity feed (HIS)**, approved and written (FR-HIS-01 to 07; HI-1 to HI-5 Approved). |
| 2026-12-21 | FR area 7, **Reminders & notifications (NTF)**, approved and written (FR-NTF-01 to 06; RE-1 to RE-7 Approved). |
| 2026-12-21 | FR area 8, **Views (VW)**, approved and written (FR-VW-01 to 06; VI-1 to VI-6 Approved). |
| 2026-12-21 | FR area 9, **API conventions (API)**, approved and written (FR-API-01 to 09; AP-1 to AP-4 Approved). **Phase 3 step 2 complete:** all 9 functional requirement areas approved (73 requirements). |
| 2026-12-21 | **Non-functional requirements** approved and written (NFQ-1). **Phase 3 step 3 complete.** |
| 2026-12-21 | User story format, scope and batching approved (US-1). Batch 1 (ACC + WS) approved and written (US-ACC-01 to 08, US-WS-01 to 13; gaps G1 and G2 resolved as ACS-7 and ACS-8, FR-ACC-02 and FR-ACC-08 updated). |
| 2026-12-21 | Batch 2 (TSK + ASG + COL) drafted; review feedback applied: G3, G4 (with clarification), G5 approved (TK-6, TK-7, AS-6; FR-TSK-01/04/08 and FR-ASG-04 updated). Q15 resolved: the user confirmed OD-1 stays Approved. **Batch 2 approved and written** (US-TSK-01 to 11, US-ASG-01 to 08, US-COL-01 to 10). |
| 2026-12-22 | Batch 3 (HIS + NTF + VW + API) approved and written (US-HIS-01–05, US-NTF-01–07, US-VW-01–06, US-API-01–09); gaps G6–G8 approved as HI-6, RE-8, NT-2. **Step 4 complete: 77 stories, all 73 FRs covered.** |
| 2026-12-22 | Step 5: consistency check passed (all FRs covered, no missing IDs or broken links, no secrets); Phase 3 committed and pushed (6a871af). **Phase 3 complete.** |
| 2026-12-22 | Phase 3.5: engineering and delivery requirements reviewed; TRN-1 to TRN-10 approved and recorded; GIT-1 approved; NFRs adjusted for local Kubernetes (REL-01, REL-03, PRIV-02, PERF-01–03, MNT-02); engineering NFRs added; source mapping kept locally in `local/`. No FR or user story changed. |
| 2026-12-22 | Q16 resolved: no scope reduction (TRN-11). Full V1 stays; incremental delivery in delivery-plan order. **Phase 3.5 complete.** |
| 2026-12-22 | Phase 4 started. Q1: Auth owns the profile; TODO keeps a read-only copy (ARC-1, ADR-001). |
| 2026-12-22 | Q2: sessions in a shared Valkey store; Auth writes, TODO reads (ARC-2, ADR-002). |
| 2026-12-22 | Q3: Valkey Streams outbox plus an internal ownership check (ARC-3, ARC-4 delegated, ADR-003). Q18 resolved. |
| 2026-12-22 | Q4: one repository, one Go module per service, shared contracts module (ARC-5); go-kit layers (ARC-6 delegated); ADR-004. |
| 2026-12-22 | Q5: one replica per service owning its SQLite file (ARC-7); Valkey usage and driver (ARC-8 delegated); ADR-005. Q19 resolved by design, to be verified with k6. |
| 2026-12-22 | Q6: in-process jobs; reminders in SQLite with transactional delivery (ARC-9); expiry on read and backups (ARC-10 delegated); ADR-006. |
| 2026-12-22 | Q7: k3d for local and CI clusters (ARC-11); routing, Swagger UI, Kustomize, config and secrets (ARC-12 delegated); ADR-007. Q20 resolved. |
| 2026-12-22 | Q8: GitHub Actions with a temporary k3d cluster (ARC-13); pipeline stages and observability (ARC-14 delegated); ADR-008. Architecture overview written. All architecture questions answered. |
| 2026-12-22 | User approved the Phase 4 architecture, including all delegated details (ARC-4, 6, 8, 10, 12, 14). **Phase 4 complete.** |
| 2026-12-22 | Phase 4 committed and pushed (aa11c26). Phase 5 (API design) started. |
| 2026-12-22 | Phase 5 complete: conventions, Auth and TODO OpenAPI specs (84 operations, lint-valid), cross-service contracts, API traceability. API-1 to API-20 approved. |
| 2026-12-22 | Phase 5 committed and pushed (8427ed6). Phase 6 (Database design) started. |
| 2026-12-22 | Phase 6 complete: approach decisions (sqlc + goose, storage rules, history table, FTS5 search), Auth schema, TODO schema in four areas, query-coverage map. DBD-1 to DBD-15 approved. |
| 2026-12-22 | Phase 6 committed and pushed (e4cc8b7). Phase 7 (Testing strategy) started. |
| 2026-12-22 | Phase 7 complete: Gherkin via godog against the real API (also the end-to-end suite), per-scenario data, seven k6 scenarios, unit/integration levels, 80% coverage gate; review refinements for concurrency, Valkey recovery, security and schedulers. TST-1 to TST-10 and API-21 approved. |
| 2026-12-22 | Phase 7 committed and pushed (a956eda). CI/CD plan approved (DLV-1 to DLV-7). Phase 8 (Delivery plan) started. |
| 2026-12-22 | Delivery plan documented: CI/CD plan, milestones by feature area, 68 issues (all 73 FRs and 77 stories traced), Supervisor and Worker workflow (DLV-1 to DLV-17). |
| 2026-12-22 | Delivery plan committed (db421c6). GitHub Milestones M0–M8, 18 labels and issues #1–#68 created; issue numbers added to the plan (I-6). Phase 8 complete. |
| 2026-12-22 | Phase 8 links committed (0c816c8). Phase 9 started: CI-0 (#1) prepared (token tool, deny rules, App setup guide). |
| 2026-12-22 | CI-0 merged (#69); agents' GitHub App created and verified (access to this repository only). M0-01 scaffold prepared. |
| 2026-12-22 – 12-24 | **M0 complete.** Merged: M0-01 to M0-07 (#70, #72–#74, #76–#78) and CI-1 to CI-6, CI-9, CI-12 (#71, #75, #79–#83). Decisions API-22 (toolkit details), API-23 (rate limits), API-24 (idempotency). k3d flow live-tested on Windows (#82). CI-11a: ruleset on `main` applied 2026-12-24 (8 required checks, 1 approval, squash only, no bypass). |

## Pending activities
1. M1 (Accounts): M1-01 (#22) Auth schema, then M1-02 to M1-08; CI-7 (#11), CI-8 (#12), then CI-11b (#13) adds `e2e-k3d` and `k6-smoke` to the required checks.

## Unresolved questions
Found while documenting the approved scope. None of them change an approved decision; each needs a user decision, normally during Phase 3.

New questions are added here.

| # | Question | Context |
|---|----------|---------|

## Decisions awaiting approval
| ID | Decision |
|----|----------|
| — | None. |

## Git/GitHub workflow
Approved as GIT-1, with Conventional Commits (TRN-8) and the multi-agent workflow (TRN-9). Every Git step (commit, push, repository changes, merges) needs the user's explicit approval. Every commit is checked for secrets and personal data first. Repository: public `todo-management` (GIT-2, TRN-1).

## Next recommended action
M1-01 (#22): Auth schema migrations and repositories. Every change goes through a pull request opened by the agents' App; the user approves and squash-merges.
