#!/usr/bin/env bash
# make down: delete the local k3d cluster. This also deletes its data volumes.
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
need k3d
if ! cluster_exists; then echo "Cluster $CLUSTER does not exist; nothing to do."; exit 0; fi
echo "Deleting cluster $CLUSTER. This DELETES ALL LOCAL DATA (SQLite files and Valkey)."
echo "To keep a copy first, run 'make reset' (which backs up) or back up yourself. Backups in backups/ are kept."
k3d cluster delete "$CLUSTER"
