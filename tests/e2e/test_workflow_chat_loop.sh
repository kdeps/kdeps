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

# E2E: a workflow chat with a loop: block runs the agent loop. The model calls
# the read_file built-in tool, the reply reaches the next resource, and a
# second request with the same session id continues that conversation.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing workflow chat loop..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Workflow chat loop - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
LOG_FILE=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE"' EXIT
echo "LOOPSECRET 7" > "$TEST_DIR/note.txt"

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: chat-loop-e2e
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
    temperature: 0.7
  context:
    prompt: "{{ get('q') }}"
    messages: "{{ get('history') }}"
    scenario:
      - role: system
        prompt: "LOOPE2E-SYSTEM You are a pirate."
  loop:
    tools: [read_file]
    maxRounds: 4
    session: "{{ get('s') }}"
    compact: "{{ get('c') }}"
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
    test_failed "Workflow chat loop - chat.loop validates" "$(tail -5 "$LOG_FILE")"
    return 1 2>/dev/null || exit 1
fi
test_passed "Workflow chat loop - chat.loop validates"

# read_file is fenced to the workspace: the test folder.
KDEPS_WORKSPACE_ROOT="$TEST_DIR" "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Workflow chat loop: server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi

BODY=$(python3 -c 'import json,sys; print(json.dumps({"q": "LOOPE2E-FIRST CALLJSON read_file " + json.dumps({"file_path": sys.argv[1]}), "s": "one"}))' "$TEST_DIR/note.txt")
RESP=$(curl -s --max-time 60 -H "Content-Type: application/json" -d "$BODY" "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
if echo "$RESP" | grep -qF "TOOL RESULT" && echo "$RESP" | grep -qF "LOOPSECRET 7"; then
    test_passed "Workflow chat loop - the loop calls read_file and the reply reaches the next resource"
else
    test_failed "Workflow chat loop - the loop calls read_file and the reply reaches the next resource" "resp=$RESP"
fi

curl -s --max-time 60 -H "Content-Type: application/json" -d '{"q": "LOOPE2E-SECOND", "s": "one", "history": [{"role": "user", "content": "LOOPE2E-HISTORY"}]}' \
    "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" > /dev/null 2>&1
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null

# The second request carries the first one's conversation.
if python3 - "$E2E_MOCK_LLM_LOG" <<'PY'
import json, sys
for line in open(sys.argv[1], encoding="utf-8"):
    try:
        msgs = json.loads(line).get("messages", [])
    except ValueError:
        continue
    texts = [m.get("content") if isinstance(m.get("content"), str) else json.dumps(m.get("content")) for m in msgs]
    if texts and "LOOPE2E-SECOND" in texts[-1] and any("LOOPE2E-FIRST" in t for t in texts[:-1]):
        sys.exit(0)
sys.exit(1)
PY
then
    test_passed "Workflow chat loop - the same session id continues the conversation"
else
    test_failed "Workflow chat loop - the same session id continues the conversation" "no request carried the first turn"
fi

# The chat's own system prompt, messages and temperature reach the model.
if python3 - "$E2E_MOCK_LLM_LOG" <<'PY'
import json, sys
for line in open(sys.argv[1], encoding="utf-8"):
    try:
        req = json.loads(line)
    except ValueError:
        continue
    body = json.dumps(req.get("messages", []))
    if all(t in body for t in ("LOOPE2E-SECOND", "LOOPE2E-SYSTEM", "LOOPE2E-HISTORY")) and req.get("temperature") == 0.7:
        sys.exit(0)
sys.exit(1)
PY
then
    test_passed "Workflow chat loop - system prompt, messages and temperature reach the model"
else
    test_failed "Workflow chat loop - system prompt, messages and temperature reach the model" "no request carried them"
fi

# loop.tools: none keeps the conversation and offers the model no tools.
# Without a tools list, a public route gets a warning.
sed -i.bak -e 's/tools: \[read_file\]/tools: none/' "$TEST_DIR/resources/ask.yaml"
"$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Workflow chat loop: server with tools: none failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
for q in LOOPE2E-NONE1 LOOPE2E-NONE2; do
    curl -s --max-time 60 -H "Content-Type: application/json" -d "{\"q\": \"$q\", \"s\": \"two\"}" \
        "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" > /dev/null 2>&1
done
# loop.compact: a request for which it is true runs no turn. It replaces the
# older turns of the conversation with a summary and answers with it.
ask() {
    curl -s --max-time 60 -H "Content-Type: application/json" -d "$1" "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1
}
SHORT=$(ask '{"q": "", "s": "two", "c": true}')
for n in 1 2 3 4 5 6; do
    ask "{\"q\": \"LOOPE2E-COMPACT$n\", \"s\": \"three\"}" > /dev/null
done
COMPACTED=$(ask '{"q": "", "s": "three", "c": true}')
ask '{"q": "LOOPE2E-AFTERCOMPACT", "s": "three"}' > /dev/null
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null

if echo "$SHORT" | grep -q '"success":true' && ! echo "$SHORT" | grep -q "Ship the thing"; then
    test_passed "Workflow chat loop - compact leaves a short conversation as it is"
else
    test_failed "Workflow chat loop - compact leaves a short conversation as it is" "resp=$SHORT"
fi
if echo "$COMPACTED" | grep -q "Ship the thing"; then
    test_passed "Workflow chat loop - compact answers with the summary"
else
    test_failed "Workflow chat loop - compact answers with the summary" "resp=$COMPACTED"
fi
# The next turn has the summary and the last turns, not the first ones.
if python3 - "$E2E_MOCK_LLM_LOG" <<'PY'
import json, sys
for line in open(sys.argv[1], encoding="utf-8"):
    try:
        req = json.loads(line)
    except ValueError:
        continue
    msgs = req.get("messages", [])
    body = json.dumps(msgs)
    if msgs and "LOOPE2E-AFTERCOMPACT" in json.dumps(msgs[-1]):
        ok = "Ship the thing" in body and "LOOPE2E-COMPACT6" in body and "LOOPE2E-COMPACT1" not in body
        sys.exit(0 if ok else 1)
sys.exit(1)
PY
then
    test_passed "Workflow chat loop - the turn after compact has the summary and the last turns"
else
    test_failed "Workflow chat loop - the turn after compact has the summary and the last turns" "$(tail -5 "$LOG_FILE")"
fi

if python3 - "$E2E_MOCK_LLM_LOG" <<'PY'
import json, sys
for line in open(sys.argv[1], encoding="utf-8"):
    try:
        req = json.loads(line)
    except ValueError:
        continue
    body = json.dumps(req.get("messages", []))
    if "LOOPE2E-NONE1" in body and "LOOPE2E-NONE2" in body:
        sys.exit(1 if req.get("tools") or "bash_exec" in body else 0)
sys.exit(1)
PY
then
    test_passed "Workflow chat loop - tools: none keeps the conversation and offers no tools"
else
    test_failed "Workflow chat loop - tools: none keeps the conversation and offers no tools" "$(tail -5 "$LOG_FILE")"
fi

sed -i.bak -e '/tools: none/d' "$TEST_DIR/resources/ask.yaml"
sed -i.bak -e 's/methods: \[POST\]/methods: [POST]\
        public: true/' "$TEST_DIR/workflow.yaml"
# Keep the output first: with pipefail, grep -q can end the pipe while kdeps
# still writes, and the check then fails although the warning is there.
OUTPUT=$("$KDEPS_BIN" validate "$TEST_DIR/workflow.yaml" 2>&1)
if grep -q "route /ask is public" <<<"$OUTPUT"; then
    test_passed "Workflow chat loop - validate warns about every tool on a public route"
else
    test_failed "Workflow chat loop - validate warns about every tool on a public route" \
        "$(tail -5 <<<"$OUTPUT")"
fi
