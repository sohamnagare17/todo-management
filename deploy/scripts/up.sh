#!/usr/bin/env bash
# make up: create the k3d cluster if missing, build and import images, apply manifests (ARC-11, ARC-12).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
need docker k3d kubectl

[ -f "$ROOT/.env" ] || die "missing .env. Run: cp .env.example .env, then set real values."
set -a; source <(tr -d '\r' < "$ROOT/.env"); set +a
[ -n "${VALKEY_PASSWORD:-}" ] && [ "$VALKEY_PASSWORD" != "change-me" ] || die "set VALKEY_PASSWORD in .env"
[ "${#SERVICE_SECRET}" -ge 32 ] || die "SERVICE_SECRET in .env must be at least 32 characters"
case "$SERVICE_SECRET" in change-me*) die "replace the SERVICE_SECRET placeholder in .env";; esac

if cluster_exists; then
  echo "Cluster $CLUSTER exists."
else
  echo "Creating cluster $CLUSTER (ingress on http://localhost:$HOST_PORT)..."
  # Pin the API to 127.0.0.1: otherwise k3d writes host.docker.internal into the
  # kube config, which is unreachable on some Windows machines.
  k3d cluster create "$CLUSTER" --api-port 127.0.0.1:6550 -p "${HOST_PORT}:80@loadbalancer" --wait
fi
kubectl config use-context "$CONTEXT" >/dev/null

echo "Building images..."
docker build -f "$ROOT/services/auth/Dockerfile" -t todo-management/auth:dev "$ROOT"
docker build -f "$ROOT/services/todo/Dockerfile" -t todo-management/todo:dev "$ROOT"
docker build -f "$ROOT/deploy/swagger-ui/Dockerfile" -t todo-management/swagger-ui:dev "$ROOT"
k3d image import -c "$CLUSTER" todo-management/auth:dev todo-management/todo:dev todo-management/swagger-ui:dev

kubectl --context "$CONTEXT" create namespace "$NS" --dry-run=client -o yaml | kubectl --context "$CONTEXT" apply -f -
k create secret generic todo-secrets \
  --from-literal=VALKEY_PASSWORD="$VALKEY_PASSWORD" --from-literal=SERVICE_SECRET="$SERVICE_SECRET" \
  --dry-run=client -o yaml | k apply -f -
kubectl --context "$CONTEXT" apply -k "$ROOT/deploy/k8s/overlays/local"
# Pick up rebuilt :dev images and changed secrets.
k rollout restart deployment auth todo swagger-ui >/dev/null
for d in valkey auth todo swagger-ui; do k rollout status deployment "$d" --timeout=300s; done

cat <<MSG

Running on cluster $CLUSTER (context $CONTEXT):
  API docs:  http://localhost:$HOST_PORT/docs/
  Auth API:  http://localhost:$HOST_PORT/v1/auth/...
  TODO API:  http://localhost:$HOST_PORT/v1/...
MSG
