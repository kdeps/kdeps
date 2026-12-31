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
# E2E: a route with background: true. The caller gets 202 at once, and later
# the state, the answer itself, a stream of the steps, or a cancel. The answer
# survives a restart.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing requests that take minutes..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "long requests - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

LR_DIR=$(mktemp -d)
trap 'rm -rf "$LR_DIR"' EXIT
mkdir -p "$LR_DIR/home" "$LR_DIR/data" "$LR_DIR/proj/resources"
PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
cat > "$LR_DIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: long-requests-e2e
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: $PORT
    routes: [{path: /report, methods: [POST], background: true}]
  scale: {min: 1, max: 1}
YAML
cat > "$LR_DIR/proj/resources/work.yaml" <<'YAML'
actionId: work
component:
  name: exec
  with:
    command: 'sleep "$SECONDS_TO_WORK"'
    env: {SECONDS_TO_WORK: "{{ default(input('seconds'), 0) }}"}
YAML
cat > "$LR_DIR/proj/resources/tell.yaml" <<'YAML'
actionId: tell
flow: {requires: [work]}
validations:
  skip:
    - input('callback') == nil
component:
  name: http_request
  with:
    method: POST
    url: "{{ input('callback') }}"
    data: {topic: "{{ input('topic') }}"}
YAML
cat > "$LR_DIR/proj/resources/answer.yaml" <<'YAML'
actionId: answer
flow: {requires: [work, tell]}
validations:
  check:
    - input('topic') != nil
  error: {code: 422, message: "Give a topic"}
apiResponse:
  response: {report: "All about {{ input('topic') }}"}
YAML

start_kdeps() {
    (cd "$LR_DIR/proj" && HOME="$LR_DIR/home" USERPROFILE="$(to_native_path "$LR_DIR/home")" \
        KDEPS_DATA_DIR="$(to_native_path "$LR_DIR/data")" "$KDEPS_BIN" run workflow.yaml > "$LR_DIR/run.log" 2>&1) &
    KPID=$!
    if ! wait_for_kdeps_port "$PORT" 30 "$KPID" "$LR_DIR/run.log"; then
        return 1
    fi
    PORT="$KDEPS_BOUND_PORT"
    return 0
}
stop_kdeps() {
    pkill -P "$KPID" 2>/dev/null || true
    kill "$KPID" 2>/dev/null || true
    wait "$KPID" 2>/dev/null || true
}
start_run() { # body -> run id; the status code in $LR_DIR/code.txt
    curl -s -o "$LR_DIR/b.txt" -w '%{http_code}' --max-time 30 -H 'Content-Type: application/json' \
        -X POST --data "$1" "http://127.0.0.1:${PORT}/report" > "$LR_DIR/code.txt"
    sed 's/.*"run":"\([^"]*\)".*/\1/' "$LR_DIR/b.txt"
}
ask() { curl -s --max-time 40 -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$@"; }

if ! start_kdeps; then
    test_failed "long requests - kdeps run starts" "$(tail -20 "$LR_DIR/run.log")"
    return 0 2>/dev/null || exit 0
fi
RUNS="http://127.0.0.1:${PORT}/_kdeps/runs"

R=$(start_run '{"topic":"tea","seconds":2}')
FIRST=$(ask "$RUNS/$R")
LAST=$(ask "$RUNS/$R?wait=30s")
if [ "$(cat "$LR_DIR/code.txt")" = 202 ] && echo "$FIRST" | grep -qE '"state":"(queued|running)"' \
    && echo "$LAST" | grep -q '"state":"done"' && echo "$LAST" | grep -q '"result":{"report":"All about tea"}'; then
    test_passed "long requests - 202 at once, and the result after the run"
else
    test_failed "long requests - state" "code $(cat "$LR_DIR/code.txt"), first $FIRST, last $LAST"
fi

ANSWER=$(ask -w ' %{http_code}' "$RUNS/$R/result")
if echo "$ANSWER" | grep -q '"success":true' && echo "$ANSWER" | grep -q ' 200$'; then
    test_passed "long requests - /result is the answer of the route"
else
    test_failed "long requests - /result" "$ANSWER"
fi

BAD=$(start_run '{"seconds":0}')
FAILED_RUN=$(ask "$RUNS/$BAD?wait=30s")
BAD_ANSWER=$(ask -w ' %{http_code}' "$RUNS/$BAD/result")
if echo "$FAILED_RUN" | grep -q '"state":"failed"' && echo "$FAILED_RUN" | grep -q 'Give a topic' \
    && echo "$BAD_ANSWER" | grep -q ' 422$'; then
    test_passed "long requests - a run that fails has the message and the status of the route"
else
    test_failed "long requests - failed run" "$FAILED_RUN, $BAD_ANSWER"
fi

S=$(start_run '{"topic":"tea","seconds":1}')
STREAM=$(ask -N -H 'Accept: text/event-stream' "$RUNS/$S")
if echo "$STREAM" | grep -q '"event":"resource.completed".*"actionId":"work"' \
    && echo "$STREAM" | tail -3 | grep -q '"state":"done"'; then
    test_passed "long requests - the stream has each step and then the state"
else
    test_failed "long requests - stream" "$STREAM"
fi

C=$(start_run '{"topic":"tea","seconds":25}')
ask -X POST "$RUNS/$C/cancel" > "$LR_DIR/cancel.txt"
CANCELLED=$(ask "$RUNS/$C?wait=15s")
if echo "$CANCELLED" | grep -q '"state":"cancelled"'; then
    test_passed "long requests - a cancel stops the run"
else
    test_failed "long requests - cancel" "$(cat "$LR_DIR/cancel.txt"), $CANCELLED"
fi

stop_kdeps
if start_kdeps; then
    AGAIN=$(ask "http://127.0.0.1:${PORT}/_kdeps/runs/$R")
    if echo "$AGAIN" | grep -q 'All about tea'; then
        test_passed "long requests - the result survives a restart of kdeps"
    else
        test_failed "long requests - restart" "$AGAIN, $(tail -10 "$LR_DIR/run.log")"
    fi
    stop_kdeps
else
    test_failed "long requests - kdeps run starts again" "$(tail -20 "$LR_DIR/run.log")"
fi
