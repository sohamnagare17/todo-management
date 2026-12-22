# TODO Management Backend

An API-only task management backend in **Go**, for individuals and teams. It goes beyond CRUD: workspaces with Owner and Member roles, an accountable assignment workflow, guided task statuses, reminders, dashboards, comments and mentions, and a complete activity history.

> **Status:** see [PROJECT_CONTEXT.md](PROJECT_CONTEXT.md) for the current phase.

## Documentation
| Document | Contents |
|----------|----------|
| [PROJECT_CONTEXT.md](PROJECT_CONTEXT.md) | Start here: overview, current phase, next action |
| [docs/01-product/product-vision.md](docs/01-product/product-vision.md) | Vision, users, problems solved |
| [docs/01-product/product-scope.md](docs/01-product/product-scope.md) | V1 features, V2 backlog, non-goals |
| [docs/01-product/roles-and-permissions.md](docs/01-product/roles-and-permissions.md) | Workspaces, roles, permission matrix |
| [docs/01-product/glossary.md](docs/01-product/glossary.md) | Terminology |
| [DECISION_LOG.md](DECISION_LOG.md) | All decisions and their status |
| [PROGRESS.md](PROGRESS.md) | Progress and open questions |

## Repository layout (ARC-5)
| Path | Contents |
|------|----------|
| `services/auth` | Auth service (Go module) |
| `services/todo` | TODO service (Go module) |
| `contracts` | Shared cross-service formats only (Go module) |
| `tools/agent-token` | Token helper for the agents' GitHub App (Go module) |
| `go.work` | Ties the modules together for local development |
| `api/` | OpenAPI specifications |

## Developing
Requires Go 1.25 and GNU make (on Windows: `winget install ezwinports.make`, then use Git Bash).

```bash
make help    # list targets
make build   # build every module
make test    # run unit tests (with -race)
make vet     # go vet
make lint    # golangci-lint (install: https://golangci-lint.run)
make images  # build the Docker images (todo-management/*:dev; needs Docker)
make fmt     # format code
make secrets # gitleaks scan of git history (install: https://github.com/gitleaks/gitleaks)
```

## Running locally
Requires Docker Desktop, [k3d](https://k3d.io), kubectl and GNU make (on Windows: `winget install ezwinports.make`, then use Git Bash).

```bash
cp .env.example .env   # then replace the placeholder values
make up                # cluster todo-local; API and docs on http://localhost:8080 (HOST_PORT=... to change)
make reset             # back up to backups/, then empty the data (FORCE=1 skips the prompt)
make restore           # put the latest backup back (BACKUP=<name> for another)
make down              # delete the cluster and all its data
```
