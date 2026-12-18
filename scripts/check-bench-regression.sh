#!/usr/bin/env bash
# Fails when a benchmark got significantly worse between two `make bench`
# outputs. benchstat marks a change only when it is significant (p < 0.05);
# "~" means no significant change. A significant change fails when it is
# above the limit for its unit:
#
#   sec/op      BENCH_MAX_TIME_PCT    (default 20)
#   B/op        BENCH_MAX_BYTES_PCT   (default 10)
#   allocs/op   BENCH_MAX_ALLOCS_PCT  (default 5)
#
# Time has the widest limit because shared CI runners are noisy: the base
# and head medians of unchanged code differ by up to about 2%. Bytes and
# allocations are close to deterministic.
#
# Why: ISO/IEC 25010 performance efficiency (time behaviour, resource
# utilisation) needs a check that fails, not only a report.
#
# usage: scripts/check-bench-regression.sh BASE.txt HEAD.txt
set -euo pipefail

base=$1
head=$2

if [ ! -s "$base" ]; then
  echo "No base benchmarks (the base predates them): nothing to compare."
  exit 0
fi

go run golang.org/x/perf/cmd/benchstat@v0.0.0-20261209194708-331cfee220ce \
  -format csv base="$base" head="$head" 2>/dev/null |
  awk -F, \
    -v tmax="${BENCH_MAX_TIME_PCT:-20}" \
    -v bmax="${BENCH_MAX_BYTES_PCT:-10}" \
    -v amax="${BENCH_MAX_ALLOCS_PCT:-5}" '
    /^pkg: / { pkg = substr($0, 6); next }
    $1 == "" && $2 != "" && $2 != "base" { unit = $2; next }
    $1 == "" || $1 == "geomean" { next }
    unit != "" && $6 ~ /^[+-][0-9.]+%$/ {
      pct = $6; sub(/%$/, "", pct); pct += 0
      limit = (unit == "sec/op") ? tmax : (unit == "B/op") ? bmax : (unit == "allocs/op") ? amax : -1
      if (limit >= 0 && pct > limit) {
        printf "%s %s: %s %s (%s), limit +%s%%\n", pkg, $1, $6, unit, $7, limit
        bad = 1
      }
    }
    END {
      if (bad) {
        print "Benchmarks got slower or use more memory than the limits allow."
        print "Fix the regression, or explain it in the pull request and raise the limit."
        exit 1
      }
      print "No benchmark regression above the limits."
    }'
