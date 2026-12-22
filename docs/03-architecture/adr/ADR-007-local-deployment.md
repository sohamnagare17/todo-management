# ADR-007: Local deployment on k3d

- **Status:** Accepted (2026-12-22)
- **Decision IDs:** ARC-11 (Approved), ARC-12 (Approved; origin: Delegated) in [DECISION_LOG.md](../../../DECISION_LOG.md)
- **Related:** TRN-6, TRN-7, NFR-DEP-01, NFR-MNT-02, NFR-SEC-03, NFR-SEC-05, ARC-4, ARC-7; resolves Q20

## Context
The system is deployed on a local Kubernetes cluster (TRN-7) with one-command setup (NFR-MNT-02), on a Windows development machine and in CI.

## Options considered
- **kind:** reference Kubernetes in Docker; ingress and image loading need extra setup.
- **k3d:** k3s in Docker; built-in ingress (Traefik), load balancer and local registry. (chosen)
- **k3s:** installs on Linux hosts; needs WSL or a VM on Windows; harder for CI and one-command setup.

## Decision (ARC-11)
Use **k3d** for the local cluster and for CI deployments. Docker Desktop is a prerequisite on developer machines.

## Details (ARC-12, approved; origin: delegated)
- **Routing:** one ingress. `/v1/auth/...` → Auth Service; other `/v1/...` → TODO Service; `/docs` → Swagger UI.
- **Swagger UI:** a small static container serving the OpenAPI specifications from `api/` for both services (TRN-6).
- **Manifests:** Kustomize (base plus a local overlay).
- **Configuration:** ConfigMaps for settings (job intervals, limits); Kubernetes Secrets for secrets such as the service secret (ARC-4), created from a local `.env` that is never committed (NFR-SEC-05).
- **TLS:** none locally (NFR-SEC-03 applies outside local development).
- **One command:** `make up` creates the cluster and registry, builds and pushes images, and deploys; `make down` removes everything.
- **Volumes:** persistent volumes for each SQLite file (ARC-7) and for Valkey.

## Consequences
- Fast start-up and low resource use; the same tool locally and in CI.
- Small differences from upstream Kubernetes are irrelevant to this project.
