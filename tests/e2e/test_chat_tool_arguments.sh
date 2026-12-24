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

# E2E tests for kdeps doctor with a workflow: kdeps connects to each MCP
# server that a chat tool names and checks that the tools are there.


# E2E test: the arguments of a chat's tool call belong to that call. A later
# call or caller never reads them, and a call that misses a required argument
# does not run the tool.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the arguments of chat tool calls..."

if [ -z "${E2E_MOCK_LLM_LOG:-}" ] || [ ! -f "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "chat tool arguments - the shared mock LLM is not running"
    return 0 2>/dev/null || exit 0
fi

TA_DIR=$(mktemp -d)
TA_LOG="$TA_DIR/server.log"
TA_PID=""
trap 'kill $TA_PID 2>/dev/null; rm -rf "$TA_DIR"' EXIT
TA_PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')

cat > "$TA_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: tool-arguments
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: $TA_PORT
    routes:
      - path: /ask
        methods: [POST]
        public: true
resources:
  - actionId: search
    name: Search
    apiResponse:
      success: true
      response: "q=[{{ get('q') }}] category=[{{ get('category', 'memory') }}]"
  - actionId: chat
    name: Chat
    chat:
      model:
        name: fake
      context:
        prompt: "{{ get('q') }}"
      tools:
        list:
          - name: search
            description: Search the products
            script: search
            parameters:
              q: {type: string, required: true}
              category: {type: string}
  - actionId: answer
    name: Answer
    flow:
      requires: [chat]
    apiResponse:
      success: true
      response:
        asked: "{{ get('q') }}"
        reply: "{{ get('chat').message.content }}"
YAML

"$KDEPS_BIN" run "$TA_DIR" > "$TA_LOG" 2>&1 &
TA_PID=$!
if ! wait_for_kdeps_port "$TA_PORT" 30; then
    fail_server_startup "chat tool arguments - server startup" "$TA_LOG"
    return 0 2>/dev/null || exit 0
fi

# ta_ask TOOL_ARGS prints the reply to a prompt that makes the mock model call
# search with the JSON arguments.
ta_ask() {
    python3 -c 'import json,sys; print(json.dumps({"q": "CALLJSON search " + sys.argv[1]}))' "$1" |
        curl -s --max-time 30 -X POST -H "Content-Type: application/json" -d @- "http://127.0.0.1:$TA_PORT/ask" |
        python3 -c 'import json,sys; d=json.load(sys.stdin); print(json.dumps(d.get("data", d), ensure_ascii=False))'
}

# ta_has LABEL REPLY WANT / ta_not LABEL REPLY UNWANTED
ta_has() {
    case "$2" in *"$3"*) test_passed "chat tool arguments - $1" ;; *) test_failed "chat tool arguments - $1" "want $3 in: $2" ;; esac
}
ta_not() {
    case "$2" in *"$3"*) test_failed "chat tool arguments - $1" "unwanted $3 in: $2" ;; *) test_passed "chat tool arguments - $1" ;; esac
}

FIRST=$(ta_ask '{"q": "alice-secret", "category": "blue"}')
ta_has "the tool reads its arguments" "$FIRST" "q=[alice-secret] category=[blue]"
ta_has "an argument does not replace the request's field of that name" "$FIRST" '"asked": "CALLJSON'

SECOND=$(ta_ask '{"q": "bob"}')
ta_has "the next caller's tool reads their argument" "$SECOND" "q=[bob]"
ta_not "an omitted argument is not the previous caller's" "$SECOND" "blue"

THIRD=$(ta_ask '{"query": "carol"}')
ta_has "a missing required argument is an error for the model" "$THIRD" 'q\" is required'
ta_not "a call with no required argument does not run the tool" "$THIRD" "category=["

# Parallel callers: each reply holds the caller's own argument.
TA_BAD=0
TA_PIDS=()
for i in 1 2 3 4 5 6 7 8; do
    ta_ask "{\"q\": \"user-$i-\"}" > "$TA_DIR/par-$i" &
    TA_PIDS+=($!)
done
wait "${TA_PIDS[@]}"
for i in 1 2 3 4 5 6 7 8; do
    grep -qF "q=[user-$i-]" "$TA_DIR/par-$i" || TA_BAD=$((TA_BAD + 1))
done
if [ "$TA_BAD" -eq 0 ]; then
    test_passed "chat tool arguments - parallel callers get their own arguments"
else
    test_failed "chat tool arguments - parallel callers get their own arguments" "$TA_BAD of 8 wrong"
fi

# A component under tools.components gets the arguments as its with: values.
mkdir -p "$TA_DIR/comp/components/shipping"
cat > "$TA_DIR/comp/components/shipping/component.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: shipping
  version: "1.0.0"
  description: Shipping price for a country
  targetActionId: price
interface:
  inputs:
    - {name: country, type: string, required: true, description: Country code}
    - {name: weight, type: number, required: false, default: 1, description: Kilograms}
resources:
  - actionId: price
    name: Price
    apiResponse:
      success: true
      response: "country=[{{ get('shipping.country') }}] weight=[{{ get('shipping.weight') }}]"
YAML

# ta_component NAME TOOL_ARGS runs a chat that offers component NAME and calls
# shipping with the arguments.
ta_component() {
    cat > "$TA_DIR/comp/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: component-tool
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: chat
    name: Chat
    chat:
      model:
        name: fake
      context:
        prompt: "{{ env('TA_PROMPT') }}"
      tools:
        components: [$1]
  - actionId: answer
    name: Answer
    flow:
      requires: [chat]
    apiResponse:
      success: true
      response: "{{ get('chat').message.content }}"
YAML
    TA_PROMPT="CALLJSON shipping $2" "$KDEPS_BIN" run "$TA_DIR/comp" 2>&1
}

ta_has "a component tool gets the arguments and its defaults" \
    "$(ta_component shipping '{"country": "NL"}')" "country=[NL] weight=[1]"
ta_has "an expression in an argument is plain text" \
    "$(ta_component shipping '{"country": "{{ 40 + 2 }}"}')" "country=[{{ 40 + 2 }}]"
ta_has "a component that does not exist is an error" \
    "$(ta_component shiping '{}')" 'component "shiping" not found; did you mean "shipping"?'
