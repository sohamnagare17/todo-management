# Developer commands. Local deployment (ARC-11, ARC-12, DLV-6): up, down, reset, restore.
MODULES := contracts services/auth services/todo tools/agent-token tests/e2e

.PHONY: help build test vet lint fmt fmt-check tidy generate secrets images up down reset restore

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

build: ## Build every module
	@for m in $(MODULES); do (cd $$m && go build ./...) || exit 1; done

test: ## Run unit tests in every module
	@for m in $(MODULES); do (cd $$m && go test -race ./...) || exit 1; done

vet: ## Run go vet in every module
	@for m in $(MODULES); do (cd $$m && go vet ./...) || exit 1; done

lint: ## Run golangci-lint in every module
	@for m in $(MODULES); do (cd $$m && golangci-lint run --config $(CURDIR)/.golangci.yml ./...) || exit 1; done

fmt: ## Format all Go code
	@gofmt -w $(MODULES)

fmt-check: ## Fail if any Go file is not formatted
	@out=$$(gofmt -l $(MODULES)); if [ -n "$$out" ]; then echo "$$out"; exit 1; fi

tidy: ## Tidy every module
	@for m in $(MODULES); do (cd $$m && go mod tidy) || exit 1; done

generate: ## Regenerate sqlc query code (DBD-1; needs sqlc v1.30.0)
	cd services/auth && sqlc generate

secrets: ## Scan git history for secrets with gitleaks (if installed)
	@command -v gitleaks >/dev/null || { echo "gitleaks not installed: https://github.com/gitleaks/gitleaks"; exit 1; }
	@gitleaks git --redact --config .gitleaks.toml .

images: ## Build the Auth, TODO and Swagger UI images (tag :dev; needs Docker)
	docker build -f services/auth/Dockerfile -t todo-management/auth:dev .
	docker build -f services/todo/Dockerfile -t todo-management/todo:dev .
	docker build -f deploy/swagger-ui/Dockerfile -t todo-management/swagger-ui:dev .

up: ## Create the k3d cluster todo-local if missing, build, import and deploy (needs .env)
	@bash deploy/scripts/up.sh

down: ## Delete the k3d cluster, INCLUDING ALL ITS DATA
	@bash deploy/scripts/down.sh

reset: ## Back up to backups/, then empty the cluster's data volumes (FORCE=1 skips the prompt)
	@FORCE=$(FORCE) bash deploy/scripts/reset.sh

restore: ## Put a backup set back (BACKUP=<name>, default latest; FORCE=1 skips the prompt)
	@FORCE=$(FORCE) BACKUP=$(BACKUP) bash deploy/scripts/restore.sh
