#!/usr/bin/env bash
# make restore (DLV-6): put a backup set back. BACKUP=<name> picks a set; default is the latest.
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
need kubectl
refuse_in_ci
require_local_context

[ -d "$BACKUP_DIR" ] || die "no backups in $BACKUP_DIR"
name="${BACKUP:-$(ls -1 "$BACKUP_DIR" | sort | tail -n 1)}"
src="$BACKUP_DIR/$name"
[ -n "$name" ] && [ -d "$src" ] || die "backup set '$name' not found. Available: $(ls -1 "$BACKUP_DIR" | tr '\n' ' ')"
for p in "${DATA_PVCS[@]}"; do [ -f "$src/$p.tar" ] || die "$src/$p.tar is missing"; done
confirm "This replaces all data in cluster $CLUSTER with backup set $name."

echo "Stopping services..."
stop_data
start_helper
for p in "${DATA_PVCS[@]}"; do
  k exec data-helper -- sh -c "find /mnt/$p -mindepth 1 -delete"
  k exec -i data-helper -- tar xf - -C "/mnt/$p" < "$src/$p.tar"
done
# Give files back to the users the services run as.
k exec data-helper -- chown -R 65532:65532 /mnt/auth-data /mnt/todo-data
k exec data-helper -- chown -R 999:999 /mnt/valkey-data
stop_helper
start_data
echo "Restored backup set $name."
