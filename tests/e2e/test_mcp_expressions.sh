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

# E2E tests for {{ }} expressions in the mcp: block of a chat tool: kdeps
# evaluates env() before it starts or calls the MCP server, in kdeps run and
# in kdeps doctor.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo ""
echo "Testing expressions in a chat tool's mcp: block..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "mcp expressions - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi
if [ -z "${KDEPS_LLM_OVERRIDE_URL:-}" ]; then
    test_skipped "mcp expressions - needs the mock LLM (KDEPS_LLM_OVERRIDE_URL)"
    return 0 2>/dev/null || exit 0
fi

ME_DIR=$(mktemp -d)
ME_PID=""
HTTP_PID=""
trap 'kill $ME_PID $HTTP_PID 2>/dev/null; rm -rf "$ME_DIR"' EXIT
free_port() { python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])'; }
PORT=$(free_port)
HTTP_PORT=$(free_port)
MOCK="$(to_native_path "$SCRIPT_DIR/helpers/mock_mcp.py")"
PY="$(to_native_path "$(command -v python3)")"

MOCK_MCP_TOKEN=e2e-token python3 "$SCRIPT_DIR/helpers/mock_mcp.py" --http "$HTTP_PORT" > /dev/null 2>&1 &
HTTP_PID=$!

mkdir -p "$ME_DIR/resources"
cat > "$ME_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: mcp-expressions
  version: "1.0.0"
  targetActionId: reply
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: ${PORT}
    routes: [{path: /stdio, methods: [GET]}, {path: /http, methods: [GET]}]
  scale: {min: 1, max: 1}
YAML
cat > "$ME_DIR/resources/stdio.yaml" <<YAML
actionId: stdio
name: MCP env from an expression
validations: {routes: [/stdio]}
chat:
  model: {name: fake}
  context:
    prompt: 'CALLJSON getenv {"name": "ME_VALUE"}'
  tools:
    list:
      - name: getenv
        description: Return an environment variable
        mcp:
          server: "${PY}"
          args: ["${MOCK}"]
          env:
            ME_VALUE: "{{ env('ME_SOURCE') }}"
        parameters:
          name: {type: string, description: The variable, required: true}
YAML
cat > "$ME_DIR/resources/http.yaml" <<YAML
actionId: http
name: MCP header from an expression
validations: {routes: [/http]}
chat:
  model: {name: fake}
  context:
    prompt: 'CALLJSON echo {"text": "authorized"}'
  tools:
    list:
      - name: echo
        description: Return the text argument
        mcp:
          url: "http://127.0.0.1:${HTTP_PORT}/mcp"
          headers:
            Authorization: "Bearer {{ env('ME_TOKEN') }}"
        parameters:
          text: {type: string, description: The text, required: true}
YAML
cat > "$ME_DIR/resources/reply.yaml" <<'YAML'
actionId: reply
name: Reply
flow: {requires: [stdio, http]}
apiResponse:
  success: true
  response:
    stdio: "{{ output('stdio') }}"
    http: "{{ output('http') }}"
YAML

me_main() {
    local out
    # kdeps doctor sends the evaluated values, as kdeps run does.
    out=$(ME_SOURCE=from-expression ME_TOKEN=e2e-token "$KDEPS_BIN" doctor "$ME_DIR" </dev/null 2>&1)
    if printf '%s\n' "$out" | grep -qF "[PASS] MCP server http://127.0.0.1:$HTTP_PORT/mcp: connected, has echo"; then
        test_passed "mcp expressions - kdeps doctor sends the header from env()"
    else
        test_failed "mcp expressions - kdeps doctor sends the header from env()" "$(printf '%s\n' "$out" | grep MCP)"
    fi
    out=$(ME_TOKEN=wrong "$KDEPS_BIN" doctor "$ME_DIR" </dev/null 2>&1)
    if printf '%s\n' "$out" | grep -qF "answered 401" && ! printf '%s\n' "$out" | grep -q "Bearer wrong"; then
        test_passed "mcp expressions - kdeps doctor fails a wrong token and does not show it"
    else
        test_failed "mcp expressions - kdeps doctor fails a wrong token and does not show it" "$(printf '%s\n' "$out" | grep MCP)"
    fi

    (cd "$ME_DIR" && ME_SOURCE=from-expression ME_TOKEN=e2e-token \
        "$KDEPS_BIN" run workflow.yaml > "$ME_DIR/run.log" 2>&1) &
    ME_PID=$!
    if ! wait_for_kdeps_port "$PORT" 60 "$ME_PID" "$ME_DIR/run.log"; then
        test_failed "mcp expressions - kdeps run starts" "$(tail -20 "$ME_DIR/run.log")"
        return
    fi
    out=$(curl -s --max-time 120 "http://127.0.0.1:${KDEPS_BOUND_PORT}/stdio")
    if printf '%s' "$out" | grep -q "TOOL RESULT from-expression"; then
        test_passed "mcp expressions - a local server gets the env value from env()"
    else
        test_failed "mcp expressions - a local server gets the env value from env()" "$out"
    fi
    out=$(curl -s --max-time 120 "http://127.0.0.1:${KDEPS_BOUND_PORT}/http")
    if printf '%s' "$out" | grep -q "TOOL RESULT authorized"; then
        test_passed "mcp expressions - a remote server gets the header from env()"
    else
        test_failed "mcp expressions - a remote server gets the header from env()" "$out"
    fi
}

me_main
