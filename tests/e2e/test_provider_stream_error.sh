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

# E2E: a provider that fails after HTTP 200 sends the error inside the stream.
# An agent-loop chat names that error. It does not say that the model's
# response was reasoning only.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing a provider error inside the stream..."

if ! command -v python3 &> /dev/null || [ -z "${KDEPS_LLM_OVERRIDE_URL:-}" ]; then
    test_skipped "Provider stream error - the mock LLM is not available"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
LOG_FILE=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE"' EXIT

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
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
    portNum: ${PORT}
    routes:
      - path: /ask
        methods: [GET]
YAML

cat > "$TEST_DIR/resources/ask.yaml" <<'YAML'
actionId: ask
name: Ask
chat:
  model:
    name: fake
  context:
    prompt: "STREAMERROR"
  loop:
    tools: [read_file]
    maxRounds: 3
YAML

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

"$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 30 "$KDEPS_PID" "$LOG_FILE"; then
    fail_server_startup "Provider stream error: server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
RESP=$(curl -s --max-time 60 -w "\nHTTP %{http_code}" -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN:-}" \
    "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null

STATUS=$(tail -n 1 <<<"$RESP")
BODY=$(sed '$d' <<<"$RESP")
REQ_ID=$(python3 -c 'import json,sys; print(json.loads(sys.argv[1])["meta"]["requestID"])' "$BODY" 2>/dev/null)
# The API gives the usual 500 with a requestID. The log names the provider
# error for that request, and no line blames the model's reasoning.
if [ "$STATUS" = "HTTP 500" ] && grep -q '"success":false' <<<"$BODY" && [ -n "$REQ_ID" ] &&
    grep -q "$REQ_ID" "$LOG_FILE" && grep -q "503" "$LOG_FILE" && grep -q "high demand" "$LOG_FILE" &&
    ! grep -q "reasoning only" "$LOG_FILE" && ! grep -q "reasoning only" <<<"$BODY"; then
    test_passed "Provider stream error - a 500 with a requestID, and the log names the provider error"
else
    test_failed "Provider stream error - a 500 with a requestID, and the log names the provider error" \
        "status=$STATUS body=$(head -c 300 <<<"$BODY") log=$(grep -E '503|reasoning' "$LOG_FILE" | tail -3)"
fi
