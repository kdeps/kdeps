#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# E2E: a busy model. kdeps sends the request again before the first byte
# (chat-retries), so a model that is busy twice and then answers gives the
# answer, for a plain chat (JSON 503) and a chat with loop: (a stream whose
# first data line is a 503 error). When the retries run out, the
# model-busy-fallback event decides: error (the default) fails with
# MODEL_UNAVAILABLE, pybot answers with PyBot and a notice, pybot-quiet
# answers with PyBot and no notice. The events are set in ~/.kdeps/events,
# with short waits.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing retries of a busy model and the busy-model fallback..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Busy model - python3 not available"
    return 0 2>/dev/null || exit 0
fi
if [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Busy model - the mock LLM is not running"
    return 0 2>/dev/null || exit 0
fi

MB_DIR=$(mktemp -d)
mkdir -p "$MB_DIR/resources" "$MB_DIR/home/.kdeps/events"
MB_LOG=$(mktemp)
MB_BODY=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$MB_DIR" "$MB_LOG" "$MB_BODY"' EXIT

cat > "$MB_DIR/home/.kdeps/events/chat-retries.yaml" <<'YAML'
name: chat-retries
items: 3
run: cap
retry:
  statuses: [429, 503]
  backoffMs: 50
  maxBackoffMs: 200
  retryAfterMaxSeconds: 5
YAML

# fallback <mode>: set the model-busy-fallback event.
fallback() {
    cat > "$MB_DIR/home/.kdeps/events/model-busy-fallback.yaml" <<YAML
name: model-busy-fallback
fallback: $1
notice: "Model {model} is busy (provider status {status}), so PyBot answered instead."
YAML
}

cat > "$MB_DIR/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [ask]
apiResponse:
  success: true
  response:
    answer: "{{ output('ask') }}"
YAML

# serve <label> <prompt> <loop yaml or empty>: serve the workflow with the
# events in $MB_DIR/home, call /ask once. Sets STATUS and BODY.
serve() {
    local port
    port=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
    cat > "$MB_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: model-busy-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${port}
    routes:
      - path: /ask
        methods: [GET]
YAML
    cat > "$MB_DIR/resources/ask.yaml" <<YAML
actionId: ask
name: Ask
validations:
  routes: [/ask]
chat:
  model:
    name: fake
  context:
    prompt: "$2"
$3
YAML
    HOME="$MB_DIR/home" USERPROFILE="$(to_native_path "$MB_DIR/home")" \
        "$KDEPS_BIN" run "$MB_DIR/workflow.yaml" > "$MB_LOG" 2>&1 &
    KDEPS_PID=$!
    STATUS=000
    BODY=""
    if ! wait_for_kdeps_port "$port" 20 "" "$MB_LOG"; then
        fail_server_startup "Busy model - $1: server failed to start" "$MB_LOG"
        return 1
    fi
    STATUS=$(curl -s --max-time 120 -o "$MB_BODY" -w '%{http_code}' "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
    BODY=$(cat "$MB_BODY")
    kill "$KDEPS_PID" 2>/dev/null
    wait "$KDEPS_PID" 2>/dev/null
    KDEPS_PID=""
}

# requests <text>: how many model requests carried text.
requests() {
    grep -c "$1" "$E2E_MOCK_LLM_LOG" 2>/dev/null || echo 0
}

LOOP="  loop:
    maxRounds: 3"

# answered <label> <tag>: the model was busy twice, then answered.
answered() {
    if [ "$STATUS" = "200" ] && echo "$BODY" | grep -q "MOCK REPLY" &&
        ! echo "$BODY" | grep -qi "reasoning only"; then
        test_passed "Busy model - $1: busy twice, then the answer"
    else
        test_failed "Busy model - $1: busy twice, then the answer" "status=$STATUS body=$BODY $(tail -n 20 "$MB_LOG")"
    fi
    local n
    n=$(requests "BUSYTWICE $2")
    if [ "$n" = "3" ]; then
        test_passed "Busy model - $1: three model requests"
    else
        test_failed "Busy model - $1: three model requests" "requests=$n"
    fi
}

fallback error
serve "plain chat" "BUSYTWICE plain1 hello" ""
answered "plain chat" plain1

serve "chat loop" "BUSYTWICE loop1 hello" "$LOOP"
answered "chat loop" loop1

# Retries run out, default mode: the named error, no PyBot.
before=$(requests '"model":"pybot"')
serve "error mode" "BUSYALWAYS hello" ""
if [ "$STATUS" = "503" ] && echo "$BODY" | grep -q '"code":"MODEL_UNAVAILABLE"' &&
    echo "$BODY" | grep -q "provider status 503" && echo "$BODY" | grep -q '"nextStep":"[^"]*kdeps model' &&
    ! echo "$BODY" | grep -q "PYBOT REPLY"; then
    test_passed "Busy model - error mode: 503 MODEL_UNAVAILABLE with a next step, no PyBot"
else
    test_failed "Busy model - error mode: 503 MODEL_UNAVAILABLE with a next step, no PyBot" "status=$STATUS body=$BODY"
fi
if [ "$(requests '"model":"pybot"')" = "$before" ]; then
    test_passed "Busy model - error mode: PyBot is not asked"
else
    test_failed "Busy model - error mode: PyBot is not asked" "$(grep -c pybot "$E2E_MOCK_LLM_LOG")"
fi

NOTICE="Model fake is busy (provider status 503), so PyBot answered instead."

fallback pybot
serve "pybot mode" "BUSYALWAYS hello" ""
if [ "$STATUS" = "200" ] && echo "$BODY" | grep -q "PYBOT REPLY" && echo "$BODY" | grep -qF "$NOTICE"; then
    test_passed "Busy model - pybot mode: PyBot answers, with the notice"
else
    test_failed "Busy model - pybot mode: PyBot answers, with the notice" "status=$STATUS body=$BODY $(tail -n 20 "$MB_LOG")"
fi
if grep -qF "$NOTICE" "$MB_LOG"; then
    test_passed "Busy model - pybot mode: the log says PyBot answered"
else
    test_failed "Busy model - pybot mode: the log says PyBot answered" "$(tail -n 20 "$MB_LOG")"
fi

serve "pybot mode, chat loop" "BUSYALWAYS hello" "$LOOP"
if [ "$STATUS" = "200" ] && echo "$BODY" | grep -q "PYBOT REPLY" && echo "$BODY" | grep -qF "$NOTICE"; then
    test_passed "Busy model - pybot mode, chat loop: PyBot answers, with the notice"
else
    test_failed "Busy model - pybot mode, chat loop: PyBot answers, with the notice" "status=$STATUS body=$BODY $(tail -n 20 "$MB_LOG")"
fi

fallback pybot-quiet
serve "pybot-quiet mode" "BUSYALWAYS hello" ""
if [ "$STATUS" = "200" ] && echo "$BODY" | grep -q "PYBOT REPLY" && ! echo "$BODY" | grep -qF "PyBot answered"; then
    test_passed "Busy model - pybot-quiet mode: PyBot answers, no notice"
else
    test_failed "Busy model - pybot-quiet mode: PyBot answers, no notice" "status=$STATUS body=$BODY $(tail -n 20 "$MB_LOG")"
fi
