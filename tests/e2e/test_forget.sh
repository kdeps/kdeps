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

# E2E: kdeps forget finds and deletes what is kept about one person, and
# forgetChat() does it from a workflow.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps forget..."

if ! command -v python3 &> /dev/null; then
    test_skipped "forget - python3 not available"
    return 0 2>/dev/null || exit 0
fi

FG_DIR=$(mktemp -d)
FG_LOG=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$FG_DIR" "$FG_LOG"' EXIT

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
cat > "$FG_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: forget-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: $PORT
    routes:
      - {path: /chat, methods: [POST], public: true}
      - {path: /forget, methods: [POST], public: true}
resources:
  - actionId: ask
    name: Ask
    validations: {routes: [/chat]}
    chat:
      model: {name: gpt-4o-mini, backend: openai}
      context: {prompt: "{{ get('q') }}"}
      loop: {tools: none, session: "{{ get('who') }}", keep: 30d}
  - actionId: gone
    name: Gone
    validations: {routes: [/forget]}
    before: ["set('deleted', forgetChat(get('who')))"]
    apiResponse: {success: true, response: {deleted: "{{ get('deleted') }}"}}
  - actionId: response
    name: Response
    flow: {requires: [ask, gone]}
    apiResponse: {success: true, response: "{{ output('ask') }}{{ output('gone') }}"}
YAML

"$KDEPS_BIN" run "$FG_DIR" > "$FG_LOG" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$FG_LOG"; then
    fail_server_startup "forget - server failed to start" "$FG_LOG"
    return 0 2>/dev/null || exit 0
fi
fg_post() {
    curl -s --max-time 30 -X POST -H 'Content-Type: application/json' -d "$2" "http://127.0.0.1:${KDEPS_BOUND_PORT}$1" 2>&1
}
fg_post /chat '{"who": "e2e-1", "q": "I am zed.e2e@example.com"}' > /dev/null
fg_post /chat '{"who": "e2e-2", "q": "I am ned.e2e@example.com"}' > /dev/null
fg_post /chat '{"who": "e2e-3", "q": "It is Zed.E2E@example.com again"}' > /dev/null

FG_OUT=$("$KDEPS_BIN" forget zed.e2e@example.com --dry-run 2>&1)
if [[ "$FG_OUT" == *"chats/forget-e2e/e2e-1"*"chats/forget-e2e/e2e-3"* && "$FG_OUT" != *"e2e-2"* ]]; then
    test_passed "forget - lists the conversations of one person"
else
    test_failed "forget - lists the conversations of one person" "$FG_OUT"
fi

FG_OUT=$(fg_post /forget '{"who": "e2e-1"}')
if [[ "$FG_OUT" == *'"deleted":true'* ]]; then
    test_passed "forget - forgetChat() deletes a conversation"
else
    test_failed "forget - forgetChat() deletes a conversation" "$FG_OUT"
fi

FG_OUT=$("$KDEPS_BIN" forget zed.e2e@example.com --yes 2>&1)
FG_LEFT=$("$KDEPS_BIN" forget e2e@example.com --dry-run 2>&1)
if [[ "$FG_OUT" == *"e2e-3"*"Deleted 1 item"* && "$FG_LEFT" == *"e2e-2"* && "$FG_LEFT" != *"e2e-3"* ]]; then
    test_passed "forget - deletes while the agent runs, and only that person"
else
    test_failed "forget - deletes while the agent runs, and only that person" "$FG_OUT / $FG_LEFT"
fi
"$KDEPS_BIN" forget ned.e2e@example.com --yes > /dev/null 2>&1

FG_OUT=$("$KDEPS_BIN" forget ab 2>&1) && FG_CODE=0 || FG_CODE=$?
if [ "$FG_CODE" != 0 ] && [[ "$FG_OUT" == *"too short"* ]]; then
    test_passed "forget - refuses a text that many people have"
else
    test_failed "forget - refuses a text that many people have" "$FG_OUT"
fi
