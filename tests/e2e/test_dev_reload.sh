#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
# Licensed under the Apache License, Version 2.0
#
# kdeps run --dev: one save of a resource reloads the workflow once, and the
# next request uses the change. A route added to workflow.yaml is served
# after the reload.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps run --dev hot reload..."

DR_DIR=$(mktemp -d)
DR_HOME="$DR_DIR/home"
mkdir -p "$DR_HOME"
DR_LOG="$DR_DIR/run.log"
DR_PID=""
dr_cleanup() {
    if [ -n "$DR_PID" ]; then
        kill "$DR_PID" 2>/dev/null || true
        wait "$DR_PID" 2>/dev/null || true
    fi
    rm -rf "$DR_DIR"
}
trap dr_cleanup EXIT

dr_post() {
    curl -s -X POST "http://127.0.0.1:16395${1:-/api/v1/chat}" \
        -H "Authorization: Bearer dev-token" \
        -H "Content-Type: application/json" -d '{"q":"Hello!"}' --max-time 60
}

dr_run() {
    local body n
    cd "$DR_DIR" || return 0
    export HOME="$DR_HOME" USERPROFILE="$DR_HOME" # source_isolated puts them back
    unset KDEPS_SCALE_DIRECT
    if ! "$KDEPS_BIN" new my-agent </dev/null >"$DR_DIR/new.log" 2>&1; then
        test_failed "dev reload - kdeps new" "$(tail -5 "$DR_DIR/new.log")"
        return 0
    fi
    cd my-agent || return 0

    KDEPS_API_AUTH_TOKEN=dev-token "$KDEPS_BIN" run workflow.yaml --dev </dev/null >"$DR_LOG" 2>&1 &
    DR_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$DR_PID" "$DR_LOG"; then
        fail_server_startup "dev reload - kdeps run --dev ready" "$DR_LOG"
        return 0
    fi
    test_passed "dev reload - kdeps run --dev ready"
    body=$(dr_post)
    if ! grep -q '"answer":' <<<"$body"; then
        test_failed "dev reload - first reply" "$(head -c 300 <<<"$body")"
        return 0
    fi

    # One save, as an editor does it: write a new file, rename it over the old one.
    sed 's/answer: get/reply: get/' resources/response.yaml >"$DR_DIR/response.yaml" &&
        mv "$DR_DIR/response.yaml" resources/response.yaml
    for _ in $(seq 20); do
        grep -q "reloaded successfully" "$DR_LOG" && break
        sleep 0.25
    done
    sleep 1
    n=$(grep -c "reloading" "$DR_LOG")
    if [ "$n" -eq 1 ]; then
        test_passed "dev reload - one save reloads once"
    else
        test_failed "dev reload - one save reloads once" "$n reloads: $(grep reload "$DR_LOG" | head -5)"
    fi

    body=$(dr_post)
    if grep -q '"reply":' <<<"$body"; then
        test_passed "dev reload - the next request uses the change"
    else
        test_failed "dev reload - the next request uses the change" "$(head -c 300 <<<"$body")"
    fi

    # Add the route /api/v1/ask: workflow.yaml and the resources name it.
    body=$(curl -s -o /dev/null -w '%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/ask" \
        -H "Authorization: Bearer dev-token" -H "Content-Type: application/json" -d '{"q":"Hello!"}')
    if [ "$body" != "404" ]; then
        test_failed "dev reload - a new route is served after the reload" "before the change: HTTP $body, not 404"
        return 0
    fi
    for f in resources/llm.yaml resources/response.yaml; do
        sed 's#routes: \[/api/v1/chat\]#routes: [/api/v1/chat, /api/v1/ask]#' "$f" >"$DR_DIR/f.yaml" && mv "$DR_DIR/f.yaml" "$f"
    done
    awk '{print} /^      - path: \/api\/v1\/chat$/ {getline; print; print "      - path: /api/v1/ask"; print "        methods: [POST]"}' \
        workflow.yaml >"$DR_DIR/workflow.yaml" && mv "$DR_DIR/workflow.yaml" workflow.yaml
    n=$(grep -c "reloaded successfully" "$DR_LOG")
    for _ in $(seq 40); do
        sleep 0.25
        [ "$(grep -c "reloaded successfully" "$DR_LOG")" -gt "$n" ] || continue
        body=$(dr_post /api/v1/ask)
        grep -q '"reply":' <<<"$body" && break
    done
    if grep -q '"reply":' <<<"$body"; then
        test_passed "dev reload - a new route is served after the reload"
    else
        test_failed "dev reload - a new route is served after the reload" \
            "$(head -c 300 <<<"$body") $(grep -iE "reload|error" "$DR_LOG" | tail -3)"
    fi

    # A save that kdeps validate rejects is not served: the log names the
    # error, and the last good workflow keeps answering.
    cp resources/response.yaml "$DR_DIR/good.yaml"
    sed 's/^    - llm$/    - calcx/' "$DR_DIR/good.yaml" >"$DR_DIR/bad.yaml" && mv "$DR_DIR/bad.yaml" resources/response.yaml
    for _ in $(seq 40); do
        sleep 0.25
        grep -q "the previous one is still served" "$DR_LOG" && break
    done
    body=$(dr_post)
    if grep -q "invalid workflow, the previous one is still served.*depends on unknown resource 'calcx'" "$DR_LOG" &&
        grep -q '"reply":' <<<"$body"; then
        test_passed "dev reload - an invalid save keeps the last good workflow"
    else
        test_failed "dev reload - an invalid save keeps the last good workflow" \
            "$(head -c 300 <<<"$body") $(grep -iE "reload|error" "$DR_LOG" | tail -3)"
    fi
    n=$(grep -c "reloaded successfully" "$DR_LOG")
    cp "$DR_DIR/good.yaml" resources/response.yaml
    for _ in $(seq 40); do
        sleep 0.25
        [ "$(grep -c "reloaded successfully" "$DR_LOG")" -gt "$n" ] && break
    done
    if [ "$(grep -c "reloaded successfully" "$DR_LOG")" -gt "$n" ]; then
        test_passed "dev reload - the fixed save reloads"
    else
        test_failed "dev reload - the fixed save reloads" "$(grep -iE "reload|error" "$DR_LOG" | tail -3)"
    fi
}

dr_run
cd "$SCRIPT_DIR" || true
