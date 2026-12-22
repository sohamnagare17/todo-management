# ADR-008: CI/CD pipeline and observability

- **Status:** Accepted (2026-12-22)
- **Decision IDs:** ARC-13 (Approved), ARC-14 (Approved; origin: Delegated) in [DECISION_LOG.md](../../../DECISION_LOG.md)
- **Related:** TRN-5, TRN-7, TRN-8, TRN-9, ARC-11, NFR-MNT-01, NFR-OPS-01–03, NFR-TST-01–03

## Context
CI/CD must run quality checks, tests, image builds and a deployment (TRN-7). The local cluster runs on the developer's machine, which GitHub cannot reach. The repository is public.

## Options considered
- **A. GitHub Actions with a temporary k3d cluster in the runner** (chosen).
- **B. Self-hosted runner on the developer's machine:** on a public repository, pull requests could run code on that machine; GitHub advises against it. Rejected.
- **C. GitOps (Argo CD or Flux) in the local cluster:** true automatic deployment, but another component to install; may be considered later as a separate decision.

## Decision (ARC-13)
- **GitHub Actions** runs on every pull request: quality checks, tests, image builds, then a **temporary k3d cluster** in the runner, deployment, and end-to-end tests against it.
- On merge to `main`, images are published to **GitHub Container Registry**. `make up` can deploy them to the local cluster.

## Details (ARC-14, approved; origin: delegated)
**Pipeline stages:**
1. **Quality:** formatting, `go vet`, golangci-lint, govulncheck, Conventional Commits check (TRN-8), OpenAPI lint.
2. **Test:** unit tests with the 80% business-rule coverage gate (NFR-MNT-01); Gherkin scenarios (NFR-TST-01).
3. **Build:** images for Auth, TODO and Swagger UI.
4. **Deploy and verify:** k3d cluster, deployment, end-to-end tests (NFR-TST-02), short k6 smoke test.
5. **Full load test** (NFR-TST-03): manual or nightly, not on every pull request.

Merging still requires human approval (TRN-9).

**Observability:**
- Structured JSON logs with a request ID propagated across both services (NFR-OPS-01).
- `/healthz` and `/readyz` endpoints (NFR-OPS-02).
- `/metrics` for Prometheus: request rates, errors, response times, reminder delay (NFR-OPS-03).

## Consequences
- Every pull request is proven buildable, testable and deployable, with no access to developer machines.
- The developer's own cluster updates when they run `make up`.
