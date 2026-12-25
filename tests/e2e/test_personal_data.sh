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

# E2E: guardrails.mask of a chat. The model gets placeholders, a tool gets the
# values, and so does the caller.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing personal data..."

if ! command -v python3 &> /dev/null; then
    test_skipped "personal data - python3 not available"
    return 0 2>/dev/null || exit 0
fi

PD_DIR=$(mktemp -d)
PD_LOG=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$PD_DIR" "$PD_LOG"' EXIT

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
cat > "$PD_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: personal-data-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${PORT}
    routes:
      - {path: /ask, methods: [POST], public: true}
resources:
YAML
cat >> "$PD_DIR/workflow.yaml" <<'YAML'
  - actionId: lookup
    apiResponse:
      success: true
      response: "found {{ get('who') }} with {{ len(get('who')) }} characters"
  - actionId: chat
    chat:
      model:
        name: fake
      context:
        prompt: "{{ get('q') }}"
      tools:
        list:
          - name: lookup
            description: Find a customer
            script: lookup
            parameters:
              who: {type: string, required: true, description: Email address}
      guardrails:
        mask:
          words: ["{{ get('name') }}"]
  - actionId: response
    flow:
      requires: [chat]
    apiResponse:
      success: true
      response:
        answer: "{{ get('chat').message.content }}"
        log: "{{ mask(get('q'), 'email') }}"
evals:
  - name: the model does not get the address
    request: {method: POST, path: /ask, body: {q: "I am Ann, ann@example.com", name: Ann}}
    mock: {chat: "ok"}
    assert:
      status: 200
      steps:
        chat: {prompt: "I am [PRIVATE_1], [EMAIL_1]"}
YAML

"$KDEPS_BIN" run "$PD_DIR/workflow.yaml" > "$PD_LOG" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 20 "" "$PD_LOG"; then
    fail_server_startup "personal data - server failed to start" "$PD_LOG"
    return 0 2>/dev/null || exit 0
fi

BODY='{"name": "Zoe Privacy", "q": "Zoe Privacy asks: CALLJSON lookup {\"who\": \"zoe.e2e@example.com\"}"}'
REPLY=$(curl -s --max-time 30 -X POST -H 'Content-Type: application/json' -d "$BODY" \
    "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)

if [[ "$REPLY" == *"found zoe.e2e@example.com with 19 characters"* ]]; then
    test_passed "personal data - the tool and the caller get the value"
else
    test_failed "personal data - the tool and the caller get the value" "$REPLY"
fi
if [[ "$REPLY" == *'asks: CALLJSON lookup {\"who\": \"[EMAIL]\"}'* ]]; then
    test_passed "personal data - mask() hides the value in a text"
else
    test_failed "personal data - mask() hides the value in a text" "$REPLY"
fi
if grep -q "PRIVATE_1" "$E2E_MOCK_LLM_LOG" && ! grep -qE "zoe.e2e|Zoe Privacy" "$E2E_MOCK_LLM_LOG"; then
    test_passed "personal data - the model gets placeholders"
else
    test_failed "personal data - the model gets placeholders" "$(grep -E "zoe.e2e|Zoe Privacy" "$E2E_MOCK_LLM_LOG" | cut -c1-600)"
fi

PD_OUT=$("$KDEPS_BIN" test "$PD_DIR" 2>&1) && PD_CODE=0 || PD_CODE=$?
if [ "$PD_CODE" = 0 ]; then
    test_passed "personal data - an eval checks what the model gets"
else
    test_failed "personal data - an eval checks what the model gets" "$PD_OUT"
fi

sed -i.bak 's/^        mask:/        mask: {kinds: [emails]}/; /^          words:/d' "$PD_DIR/workflow.yaml"
PD_OUT=$("$KDEPS_BIN" validate "$PD_DIR" 2>&1) && PD_CODE=0 || PD_CODE=$?
if [ "$PD_CODE" != 0 ] && [[ "$PD_OUT" == *"mask"*"email"* ]]; then
    test_passed "personal data - validate names a kind that does not exist"
else
    test_failed "personal data - validate names a kind that does not exist" "$PD_OUT"
fi
