# Instructions for Claude

The project documentation in this repository is the **source of truth**. Do not rely on conversation history or AI memory.

## At the start of every session
1. Read [PROJECT_CONTEXT.md](PROJECT_CONTEXT.md).
2. Read [DECISION_LOG.md](DECISION_LOG.md).
3. Read [PROGRESS.md](PROGRESS.md).
4. Read the detailed documents for the current phase (linked from PROJECT_CONTEXT.md).
5. If a `local/` folder exists, read it too (local-only context, kept out of the repository).
6. Identify the last completed activity and the exact next action, then continue from there.
7. If information is missing or conflicting, ask the user. Never guess.

## Working rules
- Ask one question at a time. Explain options, trade-offs and a recommendation in plain language.
- Never mark a decision Approved without the user's explicit approval. Keep Proposed, Delegated and Approved separate.
- Record each decision in DECISION_LOG.md as soon as it is made, using the status conventions defined there; mark Approved only after explicit approval.
- Maintain traceability: decision ID → FR-xxx → US-xxx → GitHub issue (I-6).
- Never silently change an approved decision. If documents conflict with an approved decision, report it and ask.
- Do not introduce new features silently. Do not start implementation before planning phases are approved.
- Each fact lives in one document; elsewhere, link to it and cite decision IDs.
- Do not run `git init`, commit, push, or create GitHub repositories/branches without explicit approval.
- Commit messages follow Conventional Commits (TRN-8).
- Never commit secrets, credentials or personal data.
- During implementation, agents follow [docs/07-delivery-plan/agent-workflow.md](docs/07-delivery-plan/agent-workflow.md).

## At the end of every major phase
Update PROJECT_CONTEXT.md, PROGRESS.md and (if decisions changed) DECISION_LOG.md, and check detailed documents for consistency.
