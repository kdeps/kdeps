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

# E2E: a provider that accepts a chat with HTTP 200 and then sends only an error
# object (OpenRouter does this when the model host is busy) fails the served
# request. A chat with loop: streams, so the error arrives as an SSE data line;
# a plain chat gets it as a JSON body. Both replies must be an error status
# with success:false, never a 200 with an empty or invented answer. For the
# streamed case the server log names the provider code (503) and message.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing a provider error inside the model stream and a failed model call..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Provider stream error - python3 not available"
    return 0 2>/dev/null || exit 0
fi
if [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Provider stream error - the mock LLM is not running"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
LOG_FILE=$(mktemp)
BODY_FILE=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE" "$BODY_FILE"' EXIT

# serve <label> <loop yaml or empty>: serve the workflow, call /ask once.
# Sets STATUS and BODY; the server log stays in LOG_FILE.
serve() {
    local port
    port=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
    cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: stream-error-e2e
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
    cat > "$TEST_DIR/resources/ask.yaml" <<YAML
actionId: ask
name: Ask
validations:
  routes: [/ask]
chat:
  model:
    name: fake
    retries: 0
  context:
    prompt: "${3:-STREAMERROR} hello"
$2
YAML
    "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
    KDEPS_PID=$!
    STATUS=000
    BODY=""
    if ! wait_for_kdeps_port "$port" 20 "" "$LOG_FILE"; then
        fail_server_startup "Provider stream error - $1: server failed to start" "$LOG_FILE"
        return 1
    fi
    STATUS=$(curl -s --max-time 120 -o "$BODY_FILE" -w '%{http_code}' "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
    BODY=$(cat "$BODY_FILE")
    kill "$KDEPS_PID" 2>/dev/null
    wait "$KDEPS_PID" 2>/dev/null
    KDEPS_PID=""
}

cat > "$TEST_DIR/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [ask]
apiResponse:
  success: true
  response:
    answer: "{{ output('ask') }}"
YAML

# check <label> <status> <code> <provider status>: the reply is the typed
# model error: the served status, error.code, a message that names the
# provider status and a next step, and no answer text.
check() {
    if [ "$STATUS" = "$2" ] && echo "$BODY" | grep -q '"success":false'; then
        test_passed "Provider stream error - $1: HTTP $2, success:false"
    else
        test_failed "Provider stream error - $1: HTTP $2, success:false" "status=$STATUS body=$BODY"
    fi
    if echo "$BODY" | grep -q "\"code\":\"$3\"" &&
        echo "$BODY" | grep -q "provider status $4" &&
        echo "$BODY" | grep -q '"nextStep":"[^"]*kdeps ' &&
        ! echo "$BODY" | grep -q "Internal server error"; then
        test_passed "Provider stream error - $1: error.code $3 names provider status $4 and a next step"
    else
        test_failed "Provider stream error - $1: error.code $3 names provider status $4 and a next step" "body=$BODY"
    fi
    if echo "$BODY" | grep -q "MOCK REPLY" || echo "$BODY" | grep -qi "reasoning only"; then
        test_failed "Provider stream error - $1: no invented answer" "body=$BODY"
    else
        test_passed "Provider stream error - $1: no invented answer"
    fi
}

serve "streamed (chat loop)" "  loop:
    maxRounds: 3"
check "streamed (chat loop)" 503 MODEL_UNAVAILABLE 503
if grep -q "model provider error (code 503, provider Mock): Provider returned error: mock host is busy" "$LOG_FILE"; then
    test_passed "Provider stream error - streamed (chat loop): the log names the provider code and message"
else
    test_failed "Provider stream error - streamed (chat loop): the log names the provider code and message" "$(tail -n 40 "$LOG_FILE")"
fi

serve "plain chat" ""
check "plain chat" 503 MODEL_UNAVAILABLE 503

serve "HTTP 429" "" "HTTPERROR 429"
check "HTTP 429" 503 MODEL_RATE_LIMITED 429

serve "HTTP 401" "" "HTTPERROR 401"
check "HTTP 401" 502 MODEL_AUTH_FAILED 401
