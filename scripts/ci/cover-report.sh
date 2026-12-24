#!/usr/bin/env bash
# Coverage report and gate (CI-3; TST-4, DLV-3).
# Usage: cover-report.sh <dir-with-*.out-profiles>
# Reports total coverage per module, and coverage of service/domain packages
# (services/<svc>/internal/{service,domain}/...) per service.
# The 80% gate applies only to services listed in COVERAGE_GATE_SERVICES
# (space-separated, e.g. "auth todo"); DLV-3 adds each service from its first
# PR with service/domain code, and it is never removed afterwards.
set -euo pipefail
dir="${1:?profile directory}"
threshold="${COVERAGE_THRESHOLD:-80}"
gate=" ${COVERAGE_GATE_SERVICES:-} "
out="${GITHUB_STEP_SUMMARY:-/dev/stdout}"
fail=0

# pct <regex> <files...>: covered/total statements for lines whose file matches.
# Generated code (*.gen.go, sqlc output in /store/db/) and main packages are excluded.
pct() {
  local re="$1"; shift
  awk -v re="$re" 'FNR>1 {
      split($1, a, ":"); f=a[1]
      if (f !~ re) next
      if (f ~ /\.gen\.go$/ || f ~ /\/internal\/store\/db\// || f ~ /\/cmd\//) next
      n=$2; c=$3; total+=n; if (c>0) cov+=n
    } END { if (total==0) print "-"; else printf "%.1f", 100*cov/total }' "$@"
}

{
  echo "## Coverage"
  echo
  echo "| Module | Total (reported only) |"
  echo "|--------|-----------------------|"
  for f in "$dir"/*.out; do
    [ -e "$f" ] || continue
    echo "| $(basename "$f" .out) | $(pct '.' "$f")% |"
  done
  echo
  echo "| Service | Service/domain packages | Gate (${threshold}%) |"
  echo "|---------|-------------------------|-----------|"
} >> "$out"

for svc in auth todo; do
  f="$dir/services-$svc.out"
  v="-"; [ -e "$f" ] && v=$(pct "/services/$svc/internal/(service|domain)/" "$f")
  if [[ "$gate" == *" $svc "* ]]; then
    if [ "$v" = "-" ] || awk -v v="$v" -v t="$threshold" 'BEGIN{exit !(v<t)}'; then
      status="❌ below ${threshold}%"; fail=1
    else
      status="✅ pass"
    fi
  else
    status="report only (DLV-3)"
  fi
  echo "| $svc | ${v}$( [ "$v" = "-" ] || echo % ) | $status |" >> "$out"
done

exit "$fail"
