#!/usr/bin/env bash
# make reset (TST-6, DLV-6): back up, then empty the cluster's data volumes.
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
need kubectl
refuse_in_ci
require_local_context
confirm "This deletes all data in cluster $CLUSTER (both SQLite files and Valkey). A backup is made first."

echo "Stopping services..."
stop_data
start_helper
dest="$(backup_volumes)"
stop_helper
echo "Backup written to $dest"

echo "Deleting data volumes..."
k delete pvc "${DATA_PVCS[@]}" --wait=true
kubectl --context "$CONTEXT" apply -k "$ROOT/deploy/k8s/overlays/local" >/dev/null
start_data
echo "Reset done. Restore with: make restore BACKUP=$(basename "$dest")"
