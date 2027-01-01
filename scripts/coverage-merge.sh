#!/bin/sh
# Merge Go coverage profiles and check the total.
#
#   scripts/coverage-merge.sh OUT PROFILE...
#
# A statement counts as tested when one of the suites runs it. The programs in
# tests/, such as the MCP server that a test starts, are tests themselves and do
# not count. OUT is a profile that `go tool cover` reads. The script fails when
# the total is below the percentage in .coverage-floor, or when a profile is
# missing.
set -eu

[ $# -ge 2 ] || { echo "usage: $0 OUT PROFILE..." >&2; exit 2; }
out=$1
shift
for profile in "$@"; do
    [ -s "$profile" ] || { echo "no coverage profile: $profile" >&2; exit 1; }
done
floor=$(cat "$(dirname "$0")/../.coverage-floor")

LC_ALL=C awk -v out="$out" -v floor="$floor" '
    /^mode:/ || $1 ~ /\/tests\// { next }
    {
        key = $1 " " $2
        if (!(key in hits)) { order[++n] = key; statements[key] = $2; hits[key] = 0 }
        hits[key] += $3
    }
    END {
        print "mode: atomic" > out
        for (i = 1; i <= n; i++) {
            key = order[i]
            print key, hits[key] > out
            total += statements[key]
            if (hits[key] > 0) tested += statements[key]
        }
        if (total == 0) { print "the profiles have no statements"; exit 1 }
        percent = 100 * tested / total
        printf "merged coverage: %.2f%% (%d of %d statements, %d not tested)\n", percent, tested, total, total - tested
        if (percent < floor) {
            printf "below the floor of %s%% in .coverage-floor: add tests for the new code\n", floor
            exit 1
        }
    }' "$@"
