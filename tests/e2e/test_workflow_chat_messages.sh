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

# E2E: what a chat step sends to the model. The scenario (instructions and an
# example conversation) goes before the prompt, in the order of the list. A
# request without the prompt's value gets a 400, not an answer to "<nil>".

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the messages of a workflow chat..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Workflow chat messages - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
LOG_FILE=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE"' EXIT

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')

cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: chat-messages-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${PORT}
    routes:
      - path: /ask
        methods: [POST]
resources:
  - actionId: ask
    chat:
      model:
        name: llama3.2:1b
      # Other scenarios leave notes in the default vault. A note that matches a
      # word of the prompt would add a system message.
      rag:
        knowledge: false
      context:
        prompt: "{{ get('q') }}"
        scenario:
          - role: system
            prompt: Be brief.
          - role: user
            prompt: What is a REST API?
          - role: assistant
            prompt: An interface over HTTP.
  - actionId: response
    flow:
      requires: [ask]
    apiResponse:
      success: true
      response:
        answer: "{{ output('ask').message.content }}"
YAML

KDEPS_WORKSPACE_ROOT="$TEST_DIR" "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Workflow chat messages: server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi

URL="http://127.0.0.1:${KDEPS_BOUND_PORT}/ask"
RESP=$(curl -s --max-time 60 -H "Content-Type: application/json" -d '{"q": "CHATMESSAGES and GraphQL?"}' "$URL" 2>&1)
EMPTY=$(curl -s --max-time 60 -w '\n%{http_code}' -H "Content-Type: application/json" -d '{}' "$URL" 2>&1)
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null

ORDER=$(python3 - "$E2E_MOCK_LLM_LOG" <<'PY'
import json, sys
for line in open(sys.argv[1], encoding="utf-8"):
    try:
        msgs = json.loads(line).get("messages", [])
    except ValueError:
        continue
    if any("CHATMESSAGES" in str(m.get("content")) for m in msgs):
        print(" ".join(m["role"] for m in msgs), "|", msgs[-1]["content"])
        break
PY
)
ORDER=${ORDER//$'\r'/}
if [ "$ORDER" = "system user assistant user | CHATMESSAGES and GraphQL?" ]; then
    test_passed "Workflow chat messages - the scenario goes before the prompt"
else
    test_failed "Workflow chat messages - the scenario goes before the prompt" "order=$ORDER resp=$RESP"
fi

if [ "${EMPTY##*$'\n'}" = 400 ] && grep -qF "the prompt is empty" <<<"$EMPTY"; then
    test_passed "Workflow chat messages - a request without the prompt's value gets a 400"
else
    test_failed "Workflow chat messages - a request without the prompt's value gets a 400" "resp=$EMPTY"
fi
