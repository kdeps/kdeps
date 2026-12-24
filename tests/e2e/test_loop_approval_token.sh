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

# E2E: a loop in read-only mode. A denied call runs one time after a person
# grants a token with kdeps approve. A skill can be one file in .kdeps/skills.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing approval tokens of a chat with loop..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Loop approval token - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources" "$TEST_DIR/.kdeps/skills"
LOG_FILE=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE"' EXIT

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: loop-approval-e2e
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
    name: llama3.2:1b
  context:
    prompt: "{{ get('q') }}"
  loop:
    tools: [bash_exec, approval_request]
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
cat > "$TEST_DIR/.kdeps/skills/review.md" <<'MD'
---
description: How to review
---
FLATSKILL-BODY check the tests.
MD

(cd "$TEST_DIR" && KDEPS_PERMISSION_MODE=read-only exec "$KDEPS_BIN" run workflow.yaml) > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Loop approval token: server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
ask() {
    RESP=$(curl -s --max-time 60 -G --data-urlencode "q=$1" "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
}

CALL='CALLJSON bash_exec {"command": "echo TOKEN-$((40+2))"}'
ask "$CALL"
# The mock repeats a denied call until the loop ends the turn, so the denial is
# in the log of the requests.
if grep -F "TOKEN-" "$E2E_MOCK_LLM_LOG" | grep -F "call approval_request with tool_name" > /dev/null; then
    test_passed "Loop approval token - the denial tells the model how to ask"
else
    test_failed "Loop approval token - the denial tells the model how to ask" "resp=$RESP"
fi

ask 'CALLJSON approval_request {"tool_name": "bash_exec", "action": "echo TOKEN-$((40+2))"}'
TOKEN=$(grep -oE 'apt-[0-9]+' <<<"$RESP" | head -1)
OUTPUT=$("$KDEPS_BIN" approve "${TOKEN:-none}" 2>&1)
ask "$CALL"
FIRST=$RESP
ask "$CALL"
if grep -qF "TOKEN-42" <<<"$FIRST" && ! grep -qF "TOKEN-42" <<<"$RESP"; then
    test_passed "Loop approval token - kdeps approve lets the call run one time"
else
    test_failed "Loop approval token - kdeps approve lets the call run one time" \
        "token=$TOKEN approve=$OUTPUT first=$FIRST second=$RESP"
fi

ask "SKILLJSON review"
if grep -qF "FLATSKILL-BODY" <<<"$RESP"; then
    test_passed "Loop approval token - .kdeps/skills/review.md is a skill, also in read-only mode"
else
    test_failed "Loop approval token - .kdeps/skills/review.md is a skill, also in read-only mode" "resp=$RESP"
fi
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null
