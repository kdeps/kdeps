#!/bin/bash
# Temporary: the kill of common.sh and the TERM report of e2e.sh on Windows.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export KDEPS_BIN=true
source "$ROOT/tests/e2e/common.sh"
_e2e_scenario=check.sh
source <(sed -n '/^_e2e_on_term() {/,/^trap /p' "$ROOT/tests/e2e/e2e.sh")
PY=$(command -v python3)
for i in 1 2 3 4 5 6 7 8 9 10; do
    "$PY" -c 'import time; time.sleep(60)' & P=$!
    sleep 0.3
    t0=$EPOCHREALTIME
    kill "$P" 2>/dev/null; rc=$?
    t1=$EPOCHREALTIME
    wait "$P" 2>/dev/null
    echo "native $i: kill rc=$rc in $(awk -v a=$t0 -v b=$t1 'BEGIN{printf "%.2f", b-a}')s; note: $_e2e_kill_note"
done
timeout 60 "$PY" -c 'import time; time.sleep(60)' & P=$!
sleep 1
kill "$P" 2>/dev/null; echo "wrapper: kill rc=$?"; wait "$P" 2>/dev/null; echo "wait rc=$?"
kill 999999 2>/dev/null; echo "missing pid: rc=$?"
sleep 30 & P=$!
kill -0 "$P"; echo "kill -0 live: rc=$?"
kill "$P"; wait "$P" 2>/dev/null
kill -0 "$P" 2>/dev/null; echo "kill -0 dead: rc=$?"
ps -ef | grep -c "sleep\|python" ; ps -ef
echo "--- now a TERM to this shell"
builtin kill -TERM $$
sleep 2
echo "NOT REACHED"
