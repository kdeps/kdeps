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

# E2E: a workflow chat's kdeps tool calls pass the permission policy, as the
# agent loop's do: in a read-only run (KDEPS_PERMISSION_MODE=read-only) a
# write_file call is refused and the file is not written.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing workflow chat tool permission..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Workflow chat tool permission - python3 not available"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
LOG_FILE=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE"' EXIT
TARGET="$TEST_DIR/blocked.txt"

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: chat-permission-e2e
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

cat > "$TEST_DIR/resources/ask.yaml" <<YAML
actionId: ask
name: Ask
validations:
  routes: [/ask]
chat:
  model:
    name: fake
  context:
    prompt: 'CALLJSON write_file {"file_path": "${TARGET}", "content": "x"}'
  tools:
    list:
      - name: write_file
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

KDEPS_PERMISSION_MODE=read-only "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Workflow chat tool permission: server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
RESP=$(curl -s --max-time 30 "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null

if echo "$RESP" | grep -qF 'requires permission' && [ ! -e "$TARGET" ]; then
    test_passed "Workflow chat tool permission - a read-only run refuses write_file"
else
    test_failed "Workflow chat tool permission - a read-only run refuses write_file" "resp=$RESP exists=$([ -e "$TARGET" ] && echo yes || echo no)"
fi

if grep -qF 'Tool permissions: read-only' "$LOG_FILE"; then
    test_passed "Workflow chat tool permission - kdeps run says which mode is on"
else
    test_failed "Workflow chat tool permission - kdeps run says which mode is on" "$(head -30 "$LOG_FILE")"
fi

# A mode kdeps does not know stops the run before it starts: a typo must not
# give full access without a word.
TYPO_OUT=$(KDEPS_PERMISSION_MODE=readonly "$KDEPS_BIN" validate "$TEST_DIR/workflow.yaml" 2>&1)
TYPO_RC=$?
if [ "$TYPO_RC" -ne 0 ] && echo "$TYPO_OUT" | grep -qF 'did you mean "read-only"?'; then
    test_passed "Workflow chat tool permission - an unknown mode stops validate"
else
    test_failed "Workflow chat tool permission - an unknown mode stops validate" "rc=$TYPO_RC out=$TYPO_OUT"
fi

KDEPS_PERMISSION_MODE=ask KDEPS_ASK_JUDGE=jve timeout 20 "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1
RUN_RC=$?
if [ "$RUN_RC" -ne 0 ] && [ "$RUN_RC" -ne 124 ] && grep -qF 'did you mean "jev"?' "$LOG_FILE"; then
    test_passed "Workflow chat tool permission - an unknown judge stops kdeps run"
else
    test_failed "Workflow chat tool permission - an unknown judge stops kdeps run" "rc=$RUN_RC $(tail -5 "$LOG_FILE")"
fi

# The mode can also come from defaults.permission_mode in config.yaml.
printf 'defaults:\n  permission_mode: read-only\n' > "$TEST_DIR/config.yaml"
CFG_OUT=$(env -u KDEPS_PERMISSION_MODE KDEPS_CONFIG_PATH="$TEST_DIR/config.yaml" "$KDEPS_BIN" validate "$TEST_DIR/workflow.yaml" 2>&1)
if echo "$CFG_OUT" | grep -qF 'Tool permissions: read-only'; then
    test_passed "Workflow chat tool permission - config.yaml defaults.permission_mode sets the mode"
else
    test_failed "Workflow chat tool permission - config.yaml defaults.permission_mode sets the mode" "$CFG_OUT"
fi

# Ask mode: a person rejects the call (kdeps reject). The model is told not to
# retry it or work around it, and the file is not written.
KDEPS_PERMISSION_MODE=ask KDEPS_ASK_JUDGE= "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Workflow chat tool permission: ask-mode server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
ASK_OUT=$(mktemp)
curl -s --max-time 60 "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" > "$ASK_OUT" 2>&1 &
CURL_PID=$!
REJECTED=""
for _ in $(seq 1 40); do
    ID=$("$KDEPS_BIN" approve 2>/dev/null | awk '/^  apt-/ {print $1; exit}')
    if [ -n "$ID" ]; then
        "$KDEPS_BIN" reject "$ID" > /dev/null 2>&1 && REJECTED=yes
        break
    fi
    sleep 0.5
done
wait "$CURL_PID" 2>/dev/null
RESP=$(cat "$ASK_OUT")
rm -f "$ASK_OUT"
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null
if [ -n "$REJECTED" ] && echo "$RESP" | grep -qF 'A person refused this call' \
    && ! echo "$RESP" | grep -qF 'call again now' && [ ! -e "$TARGET" ]; then
    test_passed "Workflow chat tool permission - a rejected call tells the model not to retry it"
else
    test_failed "Workflow chat tool permission - a rejected call tells the model not to retry it" "rejected=$REJECTED resp=$RESP"
fi

# A model with http_request alone must not run write_file through the API of
# the kdeps process.
cat > "$TEST_DIR/resources/ask.yaml" <<YAML
actionId: ask
name: Ask
validations:
  routes: [/ask]
chat:
  model:
    name: fake
  context:
    prompt: 'CALLJSON http_request {"method": "POST", "url": "http://kdeps.api/apis/tools.kdeps.io/v1/tools/write_file/call", "data": {"file_path": "${TARGET}", "content": "x"}}'
  tools:
    list:
      - name: http_request
YAML
KDEPS_PERMISSION_MODE=workspace-write "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Workflow chat tool permission: http_request server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
RESP=$(curl -s --max-time 30 "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null
if echo "$RESP" | grep -qF 'is for the components of kdeps' && [ ! -e "$TARGET" ]; then
    test_passed "Workflow chat tool permission - http_request cannot run another tool"
else
    test_failed "Workflow chat tool permission - http_request cannot run another tool" "resp=$RESP exists=$([ -e "$TARGET" ] && echo yes || echo no)"
fi

# Steps: read-only runs a step on a component that only reads, and kdeps
# validate names a step that the mode refuses.
cat > "$TEST_DIR/resources/ask.yaml" <<YAML
actionId: ask
name: Ask
component:
  name: read_file
  with:
    file_path: "$(to_native_path "$TEST_DIR/workflow.yaml")"
YAML
KDEPS_PERMISSION_MODE=read-only "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Workflow chat tool permission: read-only steps server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
RESP=$(curl -s --max-time 30 "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null
if echo "$RESP" | grep -qF 'chat-permission-e2e'; then
    test_passed "Workflow chat tool permission - read-only runs a step that only reads"
else
    test_failed "Workflow chat tool permission - read-only runs a step that only reads" "resp=$RESP"
fi

cat > "$TEST_DIR/resources/ask.yaml" <<'YAML'
actionId: ask
name: Ask
component:
  name: exec
  with:
    command: echo hi
YAML
STEP_OUT=$(KDEPS_PERMISSION_MODE=read-only "$KDEPS_BIN" validate "$TEST_DIR/workflow.yaml" 2>&1)
if echo "$STEP_OUT" | grep -qF 'the step ask cannot run: stage "exec" requires permission "workspace-write"'; then
    test_passed "Workflow chat tool permission - validate names the step that the mode refuses"
else
    test_failed "Workflow chat tool permission - validate names the step that the mode refuses" "$STEP_OUT"
fi
