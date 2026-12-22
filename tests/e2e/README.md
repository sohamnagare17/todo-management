# tests/e2e — Gherkin end-to-end suite

godog runs the scenarios in [`features/`](../../features) against the running services (TST-1).
Steps call the API through typed clients generated from [`api/`](../../api) by oapi-codegen (API-1),
and every response is validated against the spec with kin-openapi (TST-4): an undocumented status,
header or body fails the scenario. Scenarios create their own run-unique data (`asha_<runId>_<n>`, TST-2, TST-6)
and run in parallel.

## Environment

| Variable | Required | Meaning |
|---|---|---|
| `E2E_BASE_URL` | yes | Ingress URL (e.g. `http://localhost:8080`). **If unset, `TestFeatures` is skipped**, so `go test ./...` stays green without a cluster. |
| `E2E_AUTH_URL` | for `@infra` | Auth Service URL. Defaults to `E2E_BASE_URL`. Needed for `/healthz`, which the ingress does not route (ARC-12). |
| `E2E_TODO_URL` | for `@infra` | TODO Service URL. Defaults to `E2E_BASE_URL`. Same reason. |
| `E2E_RUN_ID` | no | Run id used in names (`[a-z0-9]{1,12}`). Random 8 characters if unset. |
| `GODOG_TAGS` | no | godog tag expression, e.g. `@US-TSK-04`, `@infra`, `~@infra`. |

## Run

```sh
cd tests/e2e
E2E_BASE_URL=http://localhost:8080 E2E_AUTH_URL=http://localhost:8081 E2E_TODO_URL=http://localhost:8082 \
  GODOG_TAGS=@infra go test -count=1 -run TestFeatures -v .
```

## Regenerate the clients

After changing `api/*.yaml`: `go generate ./client/...` (oapi-codegen v2.8.2, the last release supporting Go 1.25).
