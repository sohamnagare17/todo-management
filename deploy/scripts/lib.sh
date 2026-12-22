#!/usr/bin/env bash
# Shared settings and helpers for the local deployment scripts (ARC-11, ARC-12, DLV-6).
set -euo pipefail
# Errors inside $(...) must stop the script too (a failed backup must never be followed by a delete).
shopt -s inherit_errexit
# Git Bash on Windows rewrites arguments that look like paths (/mnt/...) into Windows paths;
# the paths passed to kubectl exec are paths inside the pod, so turn that off.
export MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL="*"

# pwd -W gives C:/... on Git Bash (native Windows tools need it, since path rewriting is off); plain pwd elsewhere.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && { pwd -W 2>/dev/null || pwd; })"
CLUSTER="todo-local"
CONTEXT="k3d-${CLUSTER}"
NS="todo"
HOST_PORT="${HOST_PORT:-8080}"
BACKUP_DIR="${ROOT}/backups"
KEEP_BACKUPS=5
HELPER_IMAGE="busybox:1.37"
# Deployments that own data volumes, and their PVCs.
DATA_DEPLOYS=(auth todo valkey)
DATA_PVCS=(auth-data todo-data valkey-data)

die() { echo "ERROR: $*" >&2; exit 1; }
need() { for c in "$@"; do command -v "$c" >/dev/null || die "$c is not installed (see README, Running locally)"; done; }
k() { kubectl --context "$CONTEXT" -n "$NS" "$@"; }

cluster_exists() { k3d cluster list "$CLUSTER" >/dev/null 2>&1; }

# DLV-6: refuse unless the current context is the local cluster.
require_local_context() {
  local cur
  cur="$(kubectl config current-context 2>/dev/null || true)"
  [ "$cur" = "$CONTEXT" ] || die "current kube context is '${cur:-none}', expected '$CONTEXT'. Run: kubectl config use-context $CONTEXT"
}

# DLV-6: typed confirmation; FORCE=1 skips it for scripts.
confirm() {
  local what="$1"
  if [ "${FORCE:-0}" = "1" ]; then echo "FORCE=1: skipping confirmation."; return; fi
  echo "$what"
  read -r -p "Type the cluster name ($CLUSTER) to continue: " answer
  [ "$answer" = "$CLUSTER" ] || die "confirmation did not match; nothing changed."
}

# Never run in CI (DLV-6): CI always uses a fresh cluster.
refuse_in_ci() { [ -z "${CI:-}" ] || die "this command is never used by CI (DLV-6)."; }

scale_data() { for d in "${DATA_DEPLOYS[@]}"; do k scale deployment "$d" --replicas="$1" >/dev/null; done; }

stop_data() {
  scale_data 0
  for d in "${DATA_DEPLOYS[@]}"; do
    k wait --for=delete pod -l "app.kubernetes.io/name=$d" --timeout=120s >/dev/null 2>&1 || true
  done
}

start_data() {
  scale_data 1
  for d in "${DATA_DEPLOYS[@]}"; do k rollout status deployment "$d" --timeout=180s; done
}

# A short-lived root pod that mounts the three data volumes at /mnt/<pvc>.
# Root is needed to read and restore files owned by the services' users.
start_helper() {
  k delete pod data-helper --ignore-not-found --wait=true >/dev/null
  k apply -f - >/dev/null <<YAML
apiVersion: v1
kind: Pod
metadata: {name: data-helper}
spec:
  restartPolicy: Never
  containers:
    - name: helper
      image: $HELPER_IMAGE
      command: ["sleep", "3600"]
      volumeMounts:
        - {name: auth-data, mountPath: /mnt/auth-data}
        - {name: todo-data, mountPath: /mnt/todo-data}
        - {name: valkey-data, mountPath: /mnt/valkey-data}
  volumes:
    - {name: auth-data, persistentVolumeClaim: {claimName: auth-data}}
    - {name: todo-data, persistentVolumeClaim: {claimName: todo-data}}
    - {name: valkey-data, persistentVolumeClaim: {claimName: valkey-data}}
YAML
  k wait --for=condition=Ready pod/data-helper --timeout=120s >/dev/null
}

stop_helper() { k delete pod data-helper --ignore-not-found --wait=true >/dev/null; }

# Back up both SQLite files and the Valkey data (services stopped, so the copy is consistent).
# Prints the backup directory. Keeps the last $KEEP_BACKUPS sets.
backup_volumes() {
  local dest="$BACKUP_DIR/$(date -u +%Y%m%dT%H%M%SZ)"
  mkdir -p "$dest"
  for p in "${DATA_PVCS[@]}"; do
    k exec data-helper -- tar cf - -C "/mnt/$p" . > "$dest/$p.tar"
    # DLV-6: never continue to a delete with an empty or missing backup.
    [ -s "$dest/$p.tar" ] || die "backup of $p is empty; nothing was deleted. Backup set: $dest"
  done
  # Prune: keep the newest $KEEP_BACKUPS sets (names sort by time).
  ls -1d "$BACKUP_DIR"/*/ 2>/dev/null | sort | head -n -"$KEEP_BACKUPS" | while read -r old; do rm -rf "$old"; done
  echo "$dest"
}
