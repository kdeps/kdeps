#!/usr/bin/env bash
# Runs govulncheck and fails on a vulnerability that .govulncheck-allow does
# not list, on an allowed entry past its review-by date, on an allowed entry
# that govulncheck no longer reports, and when govulncheck itself fails.
#
# Why: an accepted vulnerability needs a date to look at it again, or it
# stays accepted after a fix ships (ISO/IEC 25010 security, resistance).
#
# usage: scripts/check-govulncheck.sh [govulncheck-output-file]
#        With a file, it checks that output instead of running govulncheck.
set -euo pipefail

cd "$(dirname "$0")/.."
allow_file=.govulncheck-allow
out=$(mktemp)
trap 'rm -f "$out"' EXIT

if [ $# -gt 0 ]; then
  cp "$1" "$out"
  status=$(grep -q '^Vulnerability #' "$out" && echo 3 || echo 0)
else
  set +e
  go tool govulncheck ./... > "$out" 2>&1
  status=$?
  set -e
  cat "$out"
fi

found=$(grep -oE '^Vulnerability #[0-9]+: GO-[0-9]{4}-[0-9]+' "$out" | awk '{print $3}' | sort -u || true)

# govulncheck exits 3 when it found vulnerabilities; any other failure is an
# error of the tool (no network, a build error) and must not pass as clean.
if [ "$status" -ne 0 ] && [ "$status" -ne 3 ]; then
  echo "govulncheck failed (exit $status) without a vulnerability report."
  exit 1
fi

today=$(date -u +%Y-%m-%d)
fail=0
allowed=""
while read -r id until reason; do
  case "$id" in ''|'#'*) continue ;; esac
  allowed="$allowed $id"
  if [[ "$until" < "$today" ]]; then
    echo "$id: its review date $until has passed. Check for a fix: upgrade, or set a new date in $allow_file. ($reason)"
    fail=1
  fi
  if ! grep -qx "$id" <<< "$found"; then
    echo "$id is in $allow_file but govulncheck no longer reports it: remove the line."
    fail=1
  fi
done < "$allow_file"

for id in $found; do
  case " $allowed " in
    *" $id "*) ;;
    *) echo "$id: new vulnerability. Fix it, or add it to $allow_file with a review date and a reason."; fail=1 ;;
  esac
done

if [ "$fail" -eq 0 ]; then
  echo "govulncheck: $(wc -w <<< "$found" | tr -d ' ') reported, all listed in $allow_file."
fi
exit "$fail"
