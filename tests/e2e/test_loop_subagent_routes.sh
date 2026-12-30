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

# E2E: a chat with model: router and the round_robin strategy gives its
# subagent the next route of llm.models. Two model servers show which requests
# each of them got.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the routes of subagents..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Subagent routes - needs python3"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
LOG_FILE=$(mktemp)
KDEPS_PID=""
MODEL_PIDS=""
trap 'kill $KDEPS_PID $MODEL_PIDS 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE"' EXIT

free_port() {
    python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()'
}

# Two model servers. Each one writes the requests that it gets to its own log.
for name in a b; do
    port=$(free_port)
    python3 "$SCRIPT_DIR/helpers/mock_llm.py" "$port" "$TEST_DIR/model-$name.log" > /dev/null 2>&1 < /dev/null &
    MODEL_PIDS="$MODEL_PIDS $!"
    for _ in $(seq 1 50); do
        python3 -c "import socket;socket.create_connection(('127.0.0.1',$port),1)" 2> /dev/null && break
        sleep 0.1
    done
    eval "PORT_$name=$port"
    : > "$TEST_DIR/model-$name.log"
done

PORT=$(free_port)
cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: subagent-routes-e2e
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
name: A chat that starts a subagent
chat:
  model:
    name: router
  context:
    prompt: 'CALLJSON subagent {"task": "Say the word."}'
  loop:
    tools: [read_file]
YAML

cat > "$TEST_DIR/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [ask]
apiResponse:
  success: true
  response:
    ask: "{{ output('ask') }}"
YAML

ROUTES="{\"strategy\":\"STRATEGY\",\"models\":[
  {\"model\":\"qwen-a\",\"backend\":\"openai\",\"base_url\":\"http://127.0.0.1:${PORT_a}/v1\",\"priority\":1},
  {\"model\":\"qwen-b\",\"backend\":\"openai\",\"base_url\":\"http://127.0.0.1:${PORT_b}/v1\",\"priority\":2}]}"

# start_kdeps <strategy>: the routes above with that strategy, and no override
# of the model address, so that each route goes to its own server.
start_kdeps() {
    if [ -n "$KDEPS_PID" ]; then
        kill "$KDEPS_PID" 2> /dev/null
        wait "$KDEPS_PID" 2> /dev/null
    fi
    : > "$TEST_DIR/model-a.log"
    : > "$TEST_DIR/model-b.log"
    (
        unset KDEPS_LLM_OVERRIDE_URL
        cd "$TEST_DIR" || exit 1
        KDEPS_LLM_ROUTER="${ROUTES/STRATEGY/$1}" OPENAI_API_KEY=e2e \
            exec "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1
    ) &
    KDEPS_PID=$!
    wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"
}

if ! start_kdeps round_robin; then
    fail_server_startup "Subagent routes - server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi

RESP=$(curl -s --max-time 60 "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
if echo "$RESP" | grep -q "TOOL RESULT"; then
    test_passed "Subagent routes - the chat gets the report of its subagent"
else
    test_failed "Subagent routes - the chat gets the report of its subagent" "resp=$RESP log=$(tail -5 "$LOG_FILE")"
fi
if grep -q "CALLJSON subagent" "$TEST_DIR/model-a.log" && ! grep -q "You are a subagent" "$TEST_DIR/model-a.log"; then
    test_passed "Subagent routes - the chat uses the first route"
else
    test_failed "Subagent routes - the chat uses the first route" "$(head -c 400 "$TEST_DIR/model-a.log")"
fi
if grep "You are a subagent" "$TEST_DIR/model-b.log" | grep -q '"model": *"qwen-b"'; then
    test_passed "Subagent routes - round_robin gives the subagent the next route"
else
    test_failed "Subagent routes - round_robin gives the subagent the next route" "$(head -c 400 "$TEST_DIR/model-b.log")"
fi

# With another strategy, a subagent uses the model of its chat.
if ! start_kdeps fallback; then
    fail_server_startup "Subagent routes - server failed to start again" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
RESP=$(curl -s --max-time 60 "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
if grep -q "You are a subagent" "$TEST_DIR/model-a.log" && [ ! -s "$TEST_DIR/model-b.log" ]; then
    test_passed "Subagent routes - with another strategy, the subagent uses the model of the chat"
else
    test_failed "Subagent routes - with another strategy, the subagent uses the model of the chat" "resp=$RESP"
fi
