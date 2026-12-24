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
# E2E: the mcp component calls one tool of an MCP server as a workflow step,
# over stdio (kdeps starts the server) and over Streamable HTTP. A chat tool
# with mcp: calls the same server through the mock LLM.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the mcp connector..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "mcp connector - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

MC_DIR=$(mktemp -d)
MC_PID=""
HTTP_PID=""
trap 'kill $MC_PID $HTTP_PID 2>/dev/null; rm -rf "$MC_DIR"' EXIT
free_port() { python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])'; }
PORT=$(free_port)
HTTP_PORT=$(free_port)
MOCK="$(to_native_path "$SCRIPT_DIR/helpers/mock_mcp.py")"
# The path as Windows knows it: kdeps starts this program without a shell.
PY=$(to_native_path "$(python3 -c 'import sys; print(sys.executable)')")

python3 "$SCRIPT_DIR/helpers/mock_mcp.py" --http "$HTTP_PORT" > /dev/null 2>&1 &
HTTP_PID=$!

mkdir -p "$MC_DIR/resources"
cat > "$MC_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: mcp-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: ${PORT}
    routes: [{path: /stdio, methods: [GET]}, {path: /http, methods: [GET]}, {path: /list, methods: [GET]}, {path: /chat, methods: [GET]}]
  scale: {min: 1, max: 1}
YAML
cat > "$MC_DIR/resources/stdio.yaml" <<YAML
actionId: stdio
name: MCP over stdio
validations: {routes: [/stdio]}
component:
  name: mcp
  with:
    server: "${PY}"
    args: ["${MOCK}"]
    env: {MC_VALUE: from-env}
    tool: getenv
    arguments: {name: MC_VALUE}
YAML
cat > "$MC_DIR/resources/http.yaml" <<YAML
actionId: http
name: MCP over HTTP
validations: {routes: [/http]}
component:
  name: mcp
  with:
    url: "http://127.0.0.1:${HTTP_PORT}/mcp"
    tool: echo
    arguments: {text: "{{ input('t') }}"}
YAML
cat > "$MC_DIR/resources/list.yaml" <<YAML
actionId: list
name: MCP list
validations: {routes: [/list]}
component:
  name: mcp
  with:
    url: "http://127.0.0.1:${HTTP_PORT}/mcp"
    operation: list
YAML
cat > "$MC_DIR/resources/chat.yaml" <<YAML
actionId: chat
name: Chat with an MCP tool
validations: {routes: [/chat]}
chat:
  model: {name: fake}
  context:
    prompt: "{{ input('q') }}"
  tools:
    list:
      - name: echo
        description: Return the text argument
        mcp:
          server: "${PY}"
          args: ["${MOCK}"]
        parameters:
          text: {type: string, description: The text, required: true}
YAML
cat > "$MC_DIR/resources/reply.yaml" <<'YAML'
actionId: reply
name: Reply
flow: {requires: [stdio, http, list, chat]}
apiResponse:
  success: true
  response:
    stdio: "{{ output('stdio') }}"
    http: "{{ output('http') }}"
    list: "{{ output('list') }}"
    chat: "{{ output('chat') }}"
YAML

(cd "$MC_DIR" && "$KDEPS_BIN" run workflow.yaml > "$MC_DIR/run.log" 2>&1) &
MC_PID=$!
UP=""
for _ in $(seq 1 100); do
    curl -s -o /dev/null --max-time 1 "http://127.0.0.1:${PORT}/health" && UP=1 && break
    sleep 0.2
done
if [ -z "$UP" ]; then
    test_failed "mcp connector - kdeps run starts" "$(tail -20 "$MC_DIR/run.log")"
    return 0 2>/dev/null || exit 0
fi
ask() { curl -s --max-time 120 "http://127.0.0.1:${PORT}$1"; }

OUT=$(ask /stdio)
if echo "$OUT" | grep -q '"text":"from-env"'; then
    test_passed "mcp connector - a step calls a local MCP server, with env"
else
    test_failed "mcp connector - stdio" "$OUT $(tail -10 "$MC_DIR/run.log")"
fi

OUT=$(ask "/http?t=hello")
if echo "$OUT" | grep -q '"text":"hello"'; then
    test_passed "mcp connector - a step calls a remote MCP server over HTTP"
else
    test_failed "mcp connector - http" "$OUT"
fi

OUT=$(ask /list)
if echo "$OUT" | grep -q '"name":"echo"' && echo "$OUT" | grep -q '"name":"getenv"'; then
    test_passed "mcp connector - operation list returns the server's tools"
else
    test_failed "mcp connector - list" "$OUT"
fi

Q=$(python3 -c 'import urllib.parse;print(urllib.parse.quote("CALLJSON echo {\"text\":\"via-chat\"}"))')
OUT=$(ask "/chat?q=${Q}")
if echo "$OUT" | grep -q 'TOOL RESULT via-chat'; then
    test_passed "mcp connector - a chat tool with mcp: calls the server through mcp_call"
else
    test_failed "mcp connector - chat tool" "$OUT $(tail -10 "$MC_DIR/run.log")"
fi

echo ""
echo "mcp connector E2E tests complete."
