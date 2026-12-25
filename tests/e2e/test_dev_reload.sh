#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
# Licensed under the Apache License, Version 2.0
#
# kdeps run --dev: one save of a resource reloads the workflow once, and the
# next request uses the change. A route added to workflow.yaml is served
# after the reload. A save that does not load prints a notice (with a
# did-you-mean for a mistyped key) and answers carry a Kdeps-Reload-Error header.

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
    unset KDEPS_SCALE_DIRECT KDEPS_COMPONENT_DIR # a new user has only the shipped components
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

    # The error log line is easy to miss among request logs: kdeps run also
    # prints a notice, each answer from the old version carries the error in
    # a header, a mistyped key gets a did-you-mean, and the fix says so.
    sed 's/^    prompt:/    promt:/' resources/llm.yaml | dr_save resources/llm.yaml
    for _ in $(seq 40); do
        sleep 0.25
        grep -q "Reload failed:" "$DR_LOG" && break
    done
    local headers
    headers=$(curl -s -D - -o /dev/null -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer dev-token" -H "Content-Type: application/json" -d '{"q":"Hello!"}' --max-time 60)
    if grep -q "^  Reload failed: resources[^a-z]llm.yaml:[0-9]*:[0-9]*: chat.context" "$DR_LOG" &&
        grep -qF 'promt is not allowed; did you mean "prompt"?' "$DR_LOG" &&
        grep -q "Still serving the last version that loaded" "$DR_LOG" &&
        grep -qi '^Kdeps-Reload-Error: .*resources[^a-z]llm.yaml.*did you mean "prompt"' <<<"$headers"; then
        test_passed "dev reload - a bad save prints a notice with did-you-mean, and answers carry it in a header"
    else
        test_failed "dev reload - a bad save prints a notice with did-you-mean, and answers carry it in a header" \
            "$(grep -iE -A2 "reload failed|error" "$DR_LOG" | tail -4) headers: $(grep -i reload <<<"$headers")"
    fi
    sed 's/^    promt:/    prompt:/' resources/llm.yaml | dr_save resources/llm.yaml
    for _ in $(seq 40); do
        sleep 0.25
        grep -q "Reloaded: the last save loads again" "$DR_LOG" && break
    done
    headers=$(curl -s -D - -o /dev/null -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer dev-token" -H "Content-Type: application/json" -d '{"q":"Hello!"}' --max-time 60)
    if grep -q "Reloaded: the last save loads again" "$DR_LOG" && ! grep -qi '^Kdeps-Reload-Error' <<<"$headers"; then
        test_passed "dev reload - the fix prints that it loads again and the header is gone"
    else
        test_failed "dev reload - the fix prints that it loads again and the header is gone" \
            "$(grep -iE "reload" "$DR_LOG" | tail -3) headers: $(grep -i reload <<<"$headers")"
    fi
}

# dr_until <path> <text>: post to <path> until the body has <text> (10s).
dr_until() {
    local body=""
    for _ in $(seq 40); do
        sleep 0.25
        body=$(dr_post "$1")
        grep -qF "$2" <<<"$body" && break
    done
    printf '%s' "$body"
}

# dr_save <file>: one editor save (write a new file, rename it over <file>).
dr_save() {
    cat >"$DR_DIR/save.yaml" && mv "$DR_DIR/save.yaml" "$1"
}

# The edits a user makes after the first answer, each under --dev with no
# restart: add a component step, add a python step, rename the route, and
# delete a step that another step still requires.
dr_edit_loop() {
    local body
    [ -f workflow.yaml ] && kill -0 "$DR_PID" 2>/dev/null || return 0

    printf 'actionId: calc\nname: Calc\ncomponent:\n  name: calculator\n  with:\n    expression: "2 + 3"\n' |
        dr_save resources/calc.yaml
    sed -e 's/^    - llm$/    - llm\n    - calc/' \
        -e "s/^    reply: get('llm').message.content$/    reply: get('llm').message.content\n    sum: get('calc')/" \
        resources/response.yaml | dr_save resources/response.yaml
    body=$(dr_until /api/v1/chat '"sum":"5"')
    if grep -qF '"sum":"5"' <<<"$body" && grep -q '"reply":' <<<"$body"; then
        test_passed "edit loop - a new component step answers"
    else
        test_failed "edit loop - a new component step answers" \
            "$(head -c 300 <<<"$body") $(grep -iE "error" "$DR_LOG" | tail -2)"
    fi

    printf 'actionId: py\nname: Py\ncomponent:\n  name: python\n  with:\n    script: print("py-ok")\n' |
        dr_save resources/py.yaml
    sed -e 's/^    - calc$/    - calc\n    - py/' \
        -e "s/^    sum: get('calc')$/    sum: get('calc')\n    py: get('py')/" \
        resources/response.yaml | dr_save resources/response.yaml
    body=$(dr_until /api/v1/chat 'py-ok')
    if grep -qF '"py":"py-ok' <<<"$body"; then
        test_passed "edit loop - a new python step answers"
    else
        test_failed "edit loop - a new python step answers" \
            "$(head -c 300 <<<"$body") $(grep -iE "error" "$DR_LOG" | tail -2)"
    fi

    for f in resources/llm.yaml resources/response.yaml workflow.yaml; do
        sed 's#/api/v1/chat#/api/v1/talk#' "$f" | dr_save "$f"
    done
    body=$(dr_until /api/v1/talk '"reply":')
    if grep -q '"reply":' <<<"$body" &&
        [ "$(curl -s -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:16395/api/v1/chat \
            -H "Authorization: Bearer dev-token" -H "Content-Type: application/json" -d '{"q":"Hello!"}')" = "404" ]; then
        test_passed "edit loop - a renamed route answers and the old one is 404"
    else
        test_failed "edit loop - a renamed route answers and the old one is 404" \
            "$(head -c 300 <<<"$body") $(grep -iE "error" "$DR_LOG" | tail -2)"
    fi

    mv resources/calc.yaml "$DR_DIR/calc.yaml"
    for _ in $(seq 40); do
        sleep 0.25
        grep -q "depends on unknown resource 'calc'" "$DR_LOG" && break
    done
    body=$(dr_post /api/v1/talk)
    if grep -q "the previous one is still served.*depends on unknown resource 'calc'" "$DR_LOG" &&
        grep -qF '"sum":"5"' <<<"$body"; then
        test_passed "edit loop - a deleted required step is refused and the last good workflow answers"
    else
        test_failed "edit loop - a deleted required step is refused and the last good workflow answers" \
            "$(head -c 300 <<<"$body") $(grep -iE "error" "$DR_LOG" | tail -2)"
    fi
}

dr_run
dr_edit_loop
cd "$SCRIPT_DIR" || true
