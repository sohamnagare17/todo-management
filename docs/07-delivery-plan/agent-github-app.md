# Agents' GitHub App: setup (CI-0, DLV-4)

The agents act through a GitHub App, never through the user's own account. These steps are done once by the user in the GitHub web interface. Nothing secret is stored in this repository.

## 1. Create the App
GitHub → Settings → Developer settings → GitHub Apps → **New GitHub App**.

| Field | Value |
|-------|-------|
| Name | `todo-agents-<your-username>` (App names are global) |
| Homepage URL | this repository's URL |
| Webhook | **Active: off** |
| Where can it be installed | Only on this account |

**Repository permissions** (leave everything else at "No access"):

| Permission | Access |
|------------|--------|
| Contents | Read and write |
| Pull requests | Read and write |
| Issues | Read and write |
| Workflows | Read and write |
| Checks | Read-only |
| Actions | Read-only |
| Metadata | Read-only (mandatory) |

Administration, Secrets and Packages stay at **No access**.

## 2. Private key
On the App's page: **Generate a private key**. Save the `.pem` file **outside the repository**, for example `%USERPROFILE%\.todo-agents\key.pem`. Never commit it (`*.pem` is also gitignored).

## 3. Install it on this repository only
App page → **Install App** → your account → **Only select repositories** → `todo-management`.

## 4. Note the two IDs
- **App ID**: on the App's General page.
- **Installation ID**: the number at the end of the installation's settings URL (`…/settings/installations/<id>`).

## 5. Environment variables (on your machine, not in the repository)

| Variable | Value |
|----------|-------|
| `AGENT_APP_ID` | the App ID |
| `AGENT_INSTALLATION_ID` | the installation ID |
| `AGENT_APP_KEY` | full path to the `.pem` file |

## 6. Get a token for the agents
```bash
export GH_TOKEN="$(go run ./tools/agent-token)"   # valid for 1 hour
gh api /installation/repositories --jq '.repositories[].full_name'   # should print only this repository
```
Agents run with this `GH_TOKEN` only. Pull requests they open appear as `todo-agents-<name>[bot]`.

## Guard rails
- The App cannot change repository settings, read secrets or publish packages.
- `.claude/settings.json` denies `gh pr merge`, `gh pr review`, the matching API calls, pushes to `main` and force pushes for every Claude session in this repository.
- The `main` ruleset (CI-11a) requires your approval on every pull request; the App is not on its bypass list.
