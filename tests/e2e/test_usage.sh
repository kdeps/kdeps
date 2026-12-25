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

# E2E: the tokens of a run. The log, usage(), a chat with loop: and a JSON
# answer say what the model calls took. The mock model reports 1 token in and 1
# token out for each call.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing token usage..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Usage - python3 not available"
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
  name: usage-e2e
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
cat > "$TEST_DIR/resources/json.yaml" <<'YAML'
actionId: json
chat:
  model: {name: fake}
  context: {prompt: "give a JSON answer"}
  harness: {output: {json: true, keys: [answer]}}
YAML
cat > "$TEST_DIR/resources/looped.yaml" <<'YAML'
actionId: looped
chat:
  model: {name: fake}
  context: {prompt: 'CALLJSON calculator {"expression": "6*7"}'}
  loop: {tools: [calculator], maxRounds: 4}
YAML
cat > "$TEST_DIR/resources/response.yaml" <<'YAML'
actionId: response
flow:
  requires: [json, looped]
apiResponse:
  response:
    json: usage('json')
    looped: get('looped').usage.totalTokens
    all: "{{ usage().totalTokens }} tokens"
YAML

"$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Usage - server failed to start" "$LOG_FILE"
    return 0 2>/dev/null || exit 0
fi

ANSWER=$(curl -s --max-time 30 "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask")
if echo "$ANSWER" | tr -d ' \n' | grep -q '"all":"6tokens","json":{"cachedTokens":0,"calls":1,"completionTokens":1,"promptTokens":1,"totalTokens":2},"looped":4'; then
    test_passed "Usage - usage() counts a JSON answer and a loop"
else
    test_failed "Usage - usage() counts a JSON answer and a loop" "answer=$ANSWER"
fi

if grep -A1 "Run completed" "$LOG_FILE" | grep -q "input_tokens: 3  output_tokens: 3"; then
    test_passed "Usage - the log has the tokens of the run"
else
    test_failed "Usage - the log has the tokens of the run" "$(grep -A1 completed "$LOG_FILE" | tail -8)"
fi
