#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
# Licensed under the Apache License, Version 2.0
#
# The release gate matrix: every kdeps new template, run as its next steps
# say, plain and with --dev, with overlapping requests. One cell is one
# template in one mode on this OS. A red cell fails the script, and the
# release workflow does not publish.
#
#   KDEPS_BIN=./kdeps bash tests/e2e/release_matrix.sh
#
# RM_TEMPLATES and RM_MODES pick cells (default: all six templates, plain and
# dev). RM_OVERLAP is the number of overlapping requests (default 4).
# RM_RESULTS names a file that gets one tab-separated line per cell:
# os, template, mode, pass|fail, detail. On Windows the Try it command runs
# in PowerShell, as a user pastes it there.
#
# Not a scenario of e2e.sh: .github/workflows/release-gate.yml runs it on
# Linux, macOS and Windows before a release, and on pull requests that change
# a template or the gate.

# The printed run line ($args, $RM_ARGS) splits into its arguments on purpose.
# shellcheck disable=SC2086

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

PASSED=${PASSED:-0}
FAILED=${FAILED:-0}
SKIPPED=${SKIPPED:-0}

RM_TEMPLATES="${RM_TEMPLATES:-api-service agency assistant component sql-agent whatsapp-bot}"
RM_MODES="${RM_MODES:-plain dev}"
RM_OVERLAP="${RM_OVERLAP:-4}"
RM_RESULTS="${RM_RESULTS:-}"
RM_TOKEN=rm-token

case "$(uname -s)" in
    MINGW* | MSYS* | CYGWIN*) RM_OS=windows ;;
    Darwin) RM_OS=macos ;;
    *) RM_OS=linux ;;
esac

RM_DIR=$(mktemp -d)
RM_HOME="$RM_DIR/home"
mkdir -p "$RM_HOME"
RM_PID=""
RM_ROWS="$RM_DIR/rows.tsv"
: >"$RM_ROWS"

rm_stop_server() {
    if [ -n "$RM_PID" ]; then
        kill "$RM_PID" 2>/dev/null || true
        wait "$RM_PID" 2>/dev/null || true
        RM_PID=""
    fi
}
rm_cleanup() {
    rm_stop_server
    cd "$SCRIPT_DIR" || true
    rm -rf "$RM_DIR"
    declare -F _stop_mocks >/dev/null && _stop_mocks
}
trap rm_cleanup EXIT

rm_python() {
    if command -v python3 >/dev/null 2>&1; then python3 "$@"; else python "$@"; fi
}

# rm_port_free PORT: wait until the last cell's server let go of the port, so
# the next readiness check cannot reach the old server.
rm_port_free() {
    local i
    for i in $(seq 1 20); do
        [ "$(http_status "http://127.0.0.1:$1/health")" = "000" ] && return 0
        sleep 0.5
    done
    return 1
}

# rm_run_args MODE NEW_LOG: the run line kdeps new printed, as arguments,
# with --dev in dev mode and without it in plain mode.
rm_run_args() {
    local mode=$1 log=$2 line
    line=$(sed -n 's/^  kdeps \(run.*\)$/\1/p' "$log" | head -1)
    [ -n "$line" ] || line="run"
    line=${line// --dev/}
    [ "$mode" = dev ] && line="$line --dev"
    echo "$line"
}

# rm_new TEMPLATE: kdeps new into a fresh folder, then kdeps validate.
# Leaves the shell in the project.
rm_new() {
    local tpl=$1 cell=$2 manifest=workflow.yaml
    [ "$tpl" = agency ] && manifest=agency.yaml
    mkdir -p "$RM_DIR/$cell" && cd "$RM_DIR/$cell" || return 1
    if ! "$KDEPS_BIN" new "rm-$tpl" --template "$tpl" </dev/null >"$RM_DIR/$cell/new.log" 2>&1; then
        test_failed "$cell: kdeps new" "$(tail -5 "$RM_DIR/$cell/new.log")"
        return 1
    fi
    cd "rm-$tpl" || return 1
    if ! KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION="sqlite://./app.db" \
        WHATSAPP_ACCESS_TOKEN=rm-wa-token WHATSAPP_PHONE_NUMBER_ID=123 \
        "$KDEPS_BIN" validate "$manifest" </dev/null >"$RM_DIR/$cell/validate.log" 2>&1; then
        test_failed "$cell: kdeps validate" "$(tail -5 "$RM_DIR/$cell/validate.log")"
        return 1
    fi
    test_passed "$cell: kdeps new and kdeps validate"
}

# rm_serve CELL PORT ENV... -- ARGS: start kdeps with ARGS in the background
# and wait for the port.
rm_serve() {
    local cell=$1 port=$2 log="$RM_DIR/$1/run.log"
    shift 2
    local envs=()
    while [ "$#" -gt 0 ] && [ "$1" != "--" ]; do
        envs+=("$1")
        shift
    done
    shift
    rm_port_free "$port" || true
    env "${envs[@]}" "$KDEPS_BIN" "$@" </dev/null >"$log" 2>&1 &
    RM_PID=$!
    if ! wait_for_kdeps_port "$port" 60 "$RM_PID" "$log"; then
        fail_server_startup "$cell: kdeps $* is ready" "$log"
        return 1
    fi
    test_passed "$cell: kdeps $* is ready"
}

# rm_tryit CELL EXPECT: run the printed Try it command as pasted (PowerShell
# on Windows, sh elsewhere); its answer must contain EXPECT.
rm_tryit() {
    local cell=$1 expect=$2 log="$RM_DIR/$1/run.log" script="$RM_DIR/$1/tryit" out
    awk '/^Try it:/ {on=1; next} on && /^  / {sub(/^  /, ""); print; next} on {exit}' "$log" >"$script.cmd"
    if [ ! -s "$script.cmd" ]; then
        test_failed "$cell: kdeps run prints a Try it command" "$(tail -5 "$log")"
        return 1
    fi
    case "$RM_OS" in
        windows)
            { echo "\$env:KDEPS_API_AUTH_TOKEN = \"$RM_TOKEN\""; cat "$script.cmd"; } >"$script.ps1"
            out=$(powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -w "$script.ps1")" 2>&1)
            ;;
        *)
            out=$(KDEPS_API_AUTH_TOKEN=$RM_TOKEN sh "$script.cmd" 2>&1)
            ;;
    esac
    if grep -q "$expect" <<<"$out"; then
        test_passed "$cell: the Try it command answers as pasted"
    else
        test_failed "$cell: the Try it command answers as pasted" "$(head -c 300 <<<"$out")"
    fi
}

# rm_overlap CELL EXPECT CMD...: start RM_OVERLAP copies of CMD at once;
# each output must contain EXPECT. CMD gets the copy number as $RM_I.
rm_overlap() {
    local cell=$1 expect=$2 i bad=0 pids=() detail=""
    shift 2
    for i in $(seq 1 "$RM_OVERLAP"); do
        RM_I=$i "$@" >"$RM_DIR/$cell/overlap-$i.out" 2>&1 &
        pids+=($!)
    done
    for i in "${!pids[@]}"; do
        wait "${pids[$i]}" 2>/dev/null
        if ! grep -q "$expect" "$RM_DIR/$cell/overlap-$((i + 1)).out"; then
            bad=$((bad + 1))
            detail="#$((i + 1)): $(tail -c 300 "$RM_DIR/$cell/overlap-$((i + 1)).out")"
        fi
    done
    if [ "$bad" -eq 0 ]; then
        test_passed "$cell: $RM_OVERLAP overlapping requests all answer"
    else
        test_failed "$cell: $RM_OVERLAP overlapping requests all answer" "$bad failed; $detail"
    fi
}

# rm_no_crash CELL: the server log has no panic and no data race.
rm_no_crash() {
    local log="$RM_DIR/$1/run.log"
    if grep -qE "^panic:|fatal error:|WARNING: DATA RACE" "$log"; then
        test_failed "$1: the server log has no panic" "$(grep -m3 -E "^panic:|fatal error:|DATA RACE" "$log")"
    else
        test_passed "$1: the server log has no panic"
    fi
}

rm_post() { # URL BODY
    command curl -s -X POST "$1" -H "Authorization: Bearer $RM_TOKEN" \
        -H "Content-Type: application/json" -d "$2" --max-time 90
}

rm_post_chat() { rm_post "http://127.0.0.1:$KDEPS_BOUND_PORT/api/v1/chat" "{\"q\":\"Hello $RM_I\"}"; }
rm_post_query() { rm_post "http://127.0.0.1:$KDEPS_BOUND_PORT/api/query" '{"status":"active"}'; }
rm_get_verify() {
    command curl -s --max-time 30 \
        "http://127.0.0.1:$KDEPS_BOUND_PORT/whatsapp?hub.mode=subscribe&hub.verify_token=rm-verify&hub.challenge=$((7000 + RM_I))"
}

cell_api_service() { # CELL MODE
    local cell=$1 mode=$2 args
    rm_new api-service "$cell" || return 0
    args=$(rm_run_args "$mode" "$RM_DIR/$cell/new.log")
    rm_serve "$cell" 16395 KDEPS_API_AUTH_TOKEN=$RM_TOKEN SHELL= MSYSTEM= -- $args || return 0
    rm_tryit "$cell" '"answer":"'
    rm_overlap "$cell" '"answer":"' rm_post_chat
    rm_stop_server
    rm_no_crash "$cell"
}

cell_sql_agent() {
    local cell=$1 mode=$2 args
    rm_new sql-agent "$cell" || return 0
    rm_python - <<'PY'
import sqlite3
c = sqlite3.connect("app.db")
c.execute("create table users(id integer, name text, status text)")
c.executemany("insert into users values(?,?,?)", [(1, "ada", "active"), (2, "bob", "pending")])
c.commit()
PY
    args=$(rm_run_args "$mode" "$RM_DIR/$cell/new.log")
    rm_serve "$cell" 16395 KDEPS_API_AUTH_TOKEN=$RM_TOKEN SHELL= MSYSTEM= \
        KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION="sqlite://./app.db" -- $args || return 0
    rm_tryit "$cell" 'ada'
    rm_overlap "$cell" 'ada' rm_post_query
    rm_stop_server
    rm_no_crash "$cell"
}

# The component template, as its next steps say: made inside a project and
# called from a resource.
cell_component() {
    local cell=$1 mode=$2 out args
    rm_new api-service "$cell" || return 0
    out=$("$KDEPS_BIN" new greeter --template component </dev/null 2>&1)
    if ! grep -qE 'kdeps validate components[/\\]greeter' <<<"$out" ||
        ! "$KDEPS_BIN" validate components/greeter </dev/null >/dev/null 2>&1; then
        test_failed "$cell: kdeps new greeter --template component, then its validate step" "$(tail -5 <<<"$out")"
        return 0
    fi
    printf 'actionId: ask\nname: Ask\ncomponent:\n  name: greeter\n  with:\n    question: "Say hello."\n' >resources/ask.yaml
    rm_python - <<'PY'
p = "resources/response.yaml"
s = open(p).read()
s = s.replace("    - llm\n", "    - llm\n    - ask\n", 1)
s = s.rstrip("\n") + "\n    asked: get('ask')\n"
open(p, "w").write(s)
PY
    args=$(rm_run_args "$mode" "$RM_DIR/$cell/new.log")
    rm_serve "$cell" 16395 KDEPS_API_AUTH_TOKEN=$RM_TOKEN SHELL= MSYSTEM= -- $args || return 0
    rm_tryit "$cell" '"asked":'
    rm_overlap "$cell" '"asked":' rm_post_chat
    rm_stop_server
    rm_no_crash "$cell"
}

cell_whatsapp_bot() {
    local cell=$1 mode=$2 args
    rm_new whatsapp-bot "$cell" || return 0
    args=$(rm_run_args "$mode" "$RM_DIR/$cell/new.log")
    rm_serve "$cell" 16396 WHATSAPP_VERIFY_TOKEN=rm-verify WHATSAPP_APP_SECRET=rm-secret \
        WHATSAPP_ACCESS_TOKEN=rm-wa-token WHATSAPP_PHONE_NUMBER_ID=123 -- $args || return 0
    # Meta's verification GET, several at once: each gets its own challenge
    # (a number, as Meta sends it).
    local i bad=0 pids=()
    for i in $(seq 1 "$RM_OVERLAP"); do
        RM_I=$i rm_get_verify >"$RM_DIR/$cell/overlap-$i.out" 2>&1 &
        pids+=($!)
    done
    for i in "${!pids[@]}"; do
        wait "${pids[$i]}" 2>/dev/null
        grep -qx "$((7001 + i))" "$RM_DIR/$cell/overlap-$((i + 1)).out" || bad=$((bad + 1))
    done
    if [ "$bad" -eq 0 ]; then
        test_passed "$cell: $RM_OVERLAP overlapping verification requests get their challenge"
    else
        test_failed "$cell: $RM_OVERLAP overlapping verification requests get their challenge" \
            "$bad wrong; $(head -c 200 "$RM_DIR/$cell/overlap-1.out")"
    fi
    rm_stop_server
    rm_no_crash "$cell"
}

rm_assistant_once() { printf 'Say hello %s.\n' "$RM_I" | "$KDEPS_BIN" $RM_ARGS; }
rm_agency_once() { "$KDEPS_BIN" $RM_ARGS </dev/null; }

cell_assistant() {
    local cell=$1 mode=$2
    rm_new assistant "$cell" || return 0
    RM_ARGS=$(rm_run_args "$mode" "$RM_DIR/$cell/new.log")
    RM_I=0 rm_assistant_once >"$RM_DIR/$cell/run.log" 2>&1
    if grep -q "MOCK REPLY" "$RM_DIR/$cell/run.log"; then
        test_passed "$cell: kdeps $RM_ARGS answers a prompt line"
    else
        test_failed "$cell: kdeps $RM_ARGS answers a prompt line" "$(tail -5 "$RM_DIR/$cell/run.log")"
    fi
    rm_overlap "$cell" "MOCK REPLY" rm_assistant_once
    rm_no_crash "$cell"
}

cell_agency() {
    local cell=$1 mode=$2
    rm_new agency "$cell" || return 0
    RM_ARGS=$(rm_run_args "$mode" "$RM_DIR/$cell/new.log")
    RM_I=0 rm_agency_once >"$RM_DIR/$cell/run.log" 2>&1
    if grep -q "Hello from example-agent!" "$RM_DIR/$cell/run.log"; then
        test_passed "$cell: kdeps $RM_ARGS runs the entry agent"
    else
        test_failed "$cell: kdeps $RM_ARGS runs the entry agent" "$(tail -5 "$RM_DIR/$cell/run.log")"
    fi
    rm_overlap "$cell" "Hello from example-agent!" rm_agency_once
    rm_no_crash "$cell"
}

rm_main() {
    local tpl mode cell before t0 result detail fn
    export HOME="$RM_HOME" USERPROFILE="$RM_HOME"
    unset KDEPS_SCALE_DIRECT
    for tpl in $RM_TEMPLATES; do
        for mode in $RM_MODES; do
            cell="$RM_OS-$tpl-$mode"
            echo "=== cell $cell ($(date -u +%H:%M:%S))"
            before=$FAILED
            t0=$(date +%s)
            fn="cell_${tpl//-/_}"
            if declare -F "$fn" >/dev/null; then
                "$fn" "$cell" "$mode"
            else
                test_failed "$cell: known template" "no cell for template $tpl"
            fi
            rm_stop_server
            cd "$RM_DIR" || true
            if [ "$FAILED" -eq "$before" ]; then
                result=pass
                detail="$(($(date +%s) - t0))s"
            else
                result=fail
                detail="$((FAILED - before)) check(s) failed"
            fi
            printf '%s\t%s\t%s\t%s\t%s\n' "$RM_OS" "$tpl" "$mode" "$result" "$detail" >>"$RM_ROWS"
        done
    done

    echo ""
    echo "Release matrix ($RM_OS):"
    awk -F'\t' '{ printf "  %-13s %-6s %-5s %s\n", $2, $3, toupper($4), $5 }' "$RM_ROWS"
    [ -n "$RM_RESULTS" ] && cat "$RM_ROWS" >>"$RM_RESULTS"
    echo "Checks: $PASSED passed, $FAILED failed, $SKIPPED skipped"
    # A skipped check is a red cell too: the gate must see each cell answer.
    if [ "$FAILED" -ne 0 ] || [ "$SKIPPED" -ne 0 ] || grep -q $'\tfail\t' "$RM_ROWS"; then
        return 1
    fi
}

rm_main
