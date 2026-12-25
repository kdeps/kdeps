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

# E2E: a workflow chat whose tool round overflows the model's context is
# compacted with the compaction harness and retried once; the model resumes
# from the summary and the original request. A chat longer than the context goes
# on too: with loop.session over many requests, and with context.messages.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing workflow chat overflow compaction..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Workflow overflow compaction - python3 not available"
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
  name: overflow-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${PORT}
    routes:
      - path: /ask
        methods: [GET]
      - path: /session
        methods: [POST]
        public: true
      - path: /messages
        methods: [POST]
        public: true
      - path: /document
        methods: [POST]
        public: true
      - path: /too-long
        methods: [POST]
        public: true
YAML

cat > "$TEST_DIR/resources/ask.yaml" <<'YAML'
actionId: ask
name: Ask
validations:
  routes: [/ask]
chat:
  model:
    name: fake
  context:
    prompt: 'OVERFLOWJSON calculator {"expression": "1 + 1"}'
  tools:
    list:
      - name: calculator
YAML

# A model with a context of 4000 tokens: each question below has about 1000.
cat > "$TEST_DIR/resources/session.yaml" <<YAML
actionId: session
name: Session
validations:
  routes: [/session]
chat:
  model:
    name: window-4000
  context:
    prompt: "{{ get('q') }}"
  loop:
    tools: none
    session: overflow-e2e-$$-$RANDOM
YAML

cat > "$TEST_DIR/resources/messages.yaml" <<'YAML'
actionId: messages
name: Messages
validations:
  routes: [/messages]
chat:
  model:
    name: window-4000
  context:
    prompt: "{{ get('q') }}"
    messages: "{{ get('history') }}"
YAML

cat > "$TEST_DIR/resources/document.yaml" <<'YAML'
actionId: document
name: Document
validations:
  routes: [/document]
chat:
  model:
    name: window-4000
  context:
    prompt: Summarize the text.
  rag:
    chunk:
      text: "{{ get('q') }}"
      combine: true
YAML

cat > "$TEST_DIR/resources/toolong.yaml" <<'YAML'
actionId: toolong
name: Too long
validations:
  routes: [/too-long]
chat:
  model:
    name: window-4000
  context:
    prompt: "{{ get('q') }}"
YAML

cat > "$TEST_DIR/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [ask, session, messages, document, toolong]
apiResponse:
  success: true
  response:
    answer: "{{ output('ask') }}"
    session: "{{ output('session') }}"
    messages: "{{ output('messages') }}"
    document: "{{ output('document') }}"
YAML

"$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Workflow overflow compaction: server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
RESP=$(curl -s --max-time 30 "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
# Ten questions in one session: 10000 tokens, 4000 fit.
SESSION=""
for n in 1 2 3 4 5 6 7 8 9 10; do
    SESSION="$SESSION
$(python3 -c 'import json,sys; print(json.dumps({"q": "turn%s " % sys.argv[1] + "blah " * 800}))' "$n" |
        curl -s --max-time 30 -H 'Content-Type: application/json' -d @- "http://127.0.0.1:${KDEPS_BOUND_PORT}/session")"
done
MESSAGES=$(python3 -c 'import json; print(json.dumps({"q": "Question now", "history": [
    {"role": "user" if i % 2 == 0 else "assistant", "content": "message %d " % i + "blah " * 200} for i in range(60)]}))' |
    curl -s --max-time 30 -H 'Content-Type: application/json' -d @- "http://127.0.0.1:${KDEPS_BOUND_PORT}/messages")
# A document of 10000 tokens.
document() {
    python3 -c 'import json; print(json.dumps({"q": "blah " * 8000}))' |
        curl -s --max-time 30 -H 'Content-Type: application/json' -d @- "http://127.0.0.1:${KDEPS_BOUND_PORT}/$1"
}
DOCUMENT=$(document document)
TOO_LONG=$(document too-long)
kill "$KDEPS_PID" 2>/dev/null
wait "$KDEPS_PID" 2>/dev/null

if echo "$RESP" | grep -q "RECOVERED WITH SUMMARY"; then
    test_passed "Workflow overflow compaction - an overflowing tool round resumes from a summary"
else
    test_failed "Workflow overflow compaction - an overflowing tool round resumes from a summary" "resp=$RESP"
fi

if [ "$(echo "$SESSION" | grep -c 'turn[0-9]* SUMMARY')" -eq 10 ] && echo "$SESSION" | grep -q "turn10 SUMMARY True"; then
    test_passed "Workflow overflow compaction - a session goes on after its history is longer than the context"
else
    test_failed "Workflow overflow compaction - a session goes on after its history is longer than the context" "resp=$SESSION"
fi

if echo "$MESSAGES" | grep -q "Question SUMMARY True"; then
    test_passed "Workflow overflow compaction - context.messages longer than the context become a summary"
else
    test_failed "Workflow overflow compaction - context.messages longer than the context become a summary" "resp=$MESSAGES"
fi

if [ "$(echo "$DOCUMENT" | grep -o "Summarize SUMMARY" | wc -l)" -eq 1 ]; then
    test_passed "Workflow overflow compaction - a long document goes in parts and gets one answer"
else
    test_failed "Workflow overflow compaction - a long document goes in parts and gets one answer" "resp=$DOCUMENT"
fi

if echo "$TOO_LONG" | grep -q "MODEL_CONTEXT_TOO_LONG" && echo "$TOO_LONG" | grep -q "rag.chunk"; then
    test_passed "Workflow overflow compaction - a prompt that is too long has its own code and a next step"
else
    test_failed "Workflow overflow compaction - a prompt that is too long has its own code and a next step" "resp=$TOO_LONG"
fi
