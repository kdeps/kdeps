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

# E2E: model.cache keeps the answer of a chat. The same question calls the
# model once, another question calls it again, and so does the same question
# when the time is over.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing model.cache..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Model cache - python3 not available"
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
  name: chat-cache-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${PORT}
    routes:
      - path: /long
        methods: [GET]
      - path: /short
        methods: [GET]
YAML

for name in long:1h short:1s; do
cat > "$TEST_DIR/resources/${name%%:*}.yaml" <<YAML
actionId: ${name%%:*}
name: Chat
validations:
  routes: [/${name%%:*}]
chat:
  model:
    name: fake
    cache: ${name##*:}
  context:
    prompt: "CACHE-${name%%:*} {{ get('q') }}"
YAML
done

cat > "$TEST_DIR/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [long, short]
apiResponse:
  response:
    long: "{{ output('long') }}"
    short: "{{ output('short') }}"
YAML

"$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Model cache - server failed to start" "$LOG_FILE"
    return 0 2>/dev/null || exit 0
fi

ask() { curl -s --max-time 30 "http://127.0.0.1:${KDEPS_BOUND_PORT}/$1?q=$2" 2>&1; }
# asked <text>: how many requests to the model hold text.
asked() { grep -c -- "$1" "$E2E_MOCK_LLM_LOG"; }

FIRST=$(ask long red)
SECOND=$(ask long red)
if [ "$(asked "CACHE-long red")" = 1 ] && ! echo "$FIRST" | grep -q '"cached"' &&
    echo "$SECOND" | grep -Eq '"cached": *true' && echo "$SECOND" | grep -Eq '"totalTokens": *0'; then
    test_passed "Model cache - the same question calls the model once"
else
    test_failed "Model cache - the same question calls the model once" "first=$FIRST second=$SECOND"
fi

ask long blue > /dev/null
if [ "$(asked "CACHE-long blue")" = 1 ]; then
    test_passed "Model cache - another question calls the model"
else
    test_failed "Model cache - another question calls the model" "calls=$(asked "CACHE-long blue")"
fi

ask short red > /dev/null
sleep 1.2
LATER=$(ask short red)
if [ "$(asked "CACHE-short red")" = 2 ] && ! echo "$LATER" | grep -q '"cached"'; then
    test_passed "Model cache - the model answers again when the time is over"
else
    test_failed "Model cache - the model answers again when the time is over" "later=$LATER"
fi
