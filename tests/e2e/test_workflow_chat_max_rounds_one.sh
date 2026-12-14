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

# E2E: a served workflow chat with loop: {maxRounds: 1}. The only model call
# is the forced final answer; it must carry the user's question together with
# the "Tool budget exhausted" directive, not the directive alone.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing workflow chat loop with maxRounds 1..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Workflow chat maxRounds 1 - needs python3 and the mock LLM"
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
  name: chat-max-rounds-one-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${PORT}
    routes:
      - path: /ask
        methods: [POST]
YAML

cat > "$TEST_DIR/resources/ask.yaml" <<'YAML'
actionId: ask
name: Ask
chat:
  model:
    name: llama3.2:1b
  context:
    prompt: "{{ get('q') }}"
  loop:
    tools: [read_file]
    maxRounds: 1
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

if ! "$KDEPS_BIN" validate "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1; then
    test_failed "Workflow chat maxRounds 1 - the workflow validates" "$(tail -5 "$LOG_FILE")"
    return 1 2>/dev/null || exit 1
fi

KDEPS_WORKSPACE_ROOT="$TEST_DIR" "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Workflow chat maxRounds 1: server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi

RESP=$(curl -s --max-time 60 -H "Content-Type: application/json" \
    -d '{"q": "MAXROUNDS1 what is the capital of France?"}' \
    "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null

if echo "$RESP" | grep -qF "MAXROUNDS1 ANSWER"; then
    test_passed "Workflow chat maxRounds 1 - the model answers the user's question"
else
    test_failed "Workflow chat maxRounds 1 - the model answers the user's question" "resp=$RESP"
fi

# The request the model got: its last message holds the question and the directive.
if python3 - "$E2E_MOCK_LLM_LOG" <<'PY'
import json, sys
for line in open(sys.argv[1], encoding="utf-8"):
    try:
        msgs = json.loads(line).get("messages", [])
    except ValueError:
        continue
    if not msgs:
        continue
    c = msgs[-1].get("content")
    last = c if isinstance(c, str) else json.dumps(c)
    if "MAXROUNDS1 what is the capital of France?" in last and "Tool budget exhausted" in last:
        sys.exit(0)
sys.exit(1)
PY
then
    test_passed "Workflow chat maxRounds 1 - the forced request carries the user's prompt"
else
    test_failed "Workflow chat maxRounds 1 - the forced request carries the user's prompt" "no request carried the prompt"
fi
