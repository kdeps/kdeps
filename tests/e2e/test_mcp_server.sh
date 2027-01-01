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
# E2E: apiServer.mcp serves each POST route as an MCP tool on /mcp. An MCP
# client lists the tools and calls one; the call runs the workflow. The API
# auth token guards the path. kdeps run --mcp serves the same tools on stdin
# and stdout, with nothing else on stdout.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing apiServer.mcp..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "mcp server - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

MS_DIR=$(mktemp -d)
MS_PID=""
trap 'kill $MS_PID 2>/dev/null; rm -rf "$MS_DIR"' EXIT
PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
mkdir -p "$MS_DIR/resources" "$MS_DIR/public"
echo "<h1>Triage</h1>" > "$MS_DIR/public/index.html"
cat > "$MS_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: triage
  version: "1.0.0"
  description: Triage a support ticket
  targetActionId: reply
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: ${PORT}
    routes:
      - path: /triage
        methods: [POST]
        description: Give a support ticket a priority
    mcp: {}
    a2a: {}
  webServer:
    routes:
      - {path: /, serverType: static, publicPath: ./public}
  scale: {min: 1, max: 1}
YAML
cat > "$MS_DIR/resources/reply.yaml" <<'YAML'
actionId: reply
name: Reply
validations:
  required: [ticket]
  rules:
    - {field: ticket, type: string}
apiResponse:
  success: true
  response:
    priority: high
    ticket: "{{ input('ticket') }}"
YAML

(cd "$MS_DIR" && "$KDEPS_BIN" run workflow.yaml > "$MS_DIR/run.log" 2>&1) &
MS_PID=$!
UP=""
for _ in $(seq 1 100); do
    curl -s -o /dev/null --max-time 1 "http://127.0.0.1:${PORT}/health" && UP=1 && break
    sleep 0.2
done
if [ -z "$UP" ]; then
    test_failed "mcp server - kdeps run starts" "$(tail -20 "$MS_DIR/run.log")"
    return 0 2>/dev/null || exit 0
fi
rpc() { # body -> answer; common.sh adds the API token for localhost
    curl -s --max-time 60 -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' \
        -X POST --data "$1" "http://127.0.0.1:${PORT}/mcp"
}
field() { python3 -c "import json,sys;d=json.load(sys.stdin);print(eval(sys.argv[1]))" "$1" 2>/dev/null; }

OUT=$(rpc '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"e2e","version":"1"}}}')
if [ "$(echo "$OUT" | field 'd["result"]["serverInfo"]["name"]')" = "triage" ] \
    && [ "$(echo "$OUT" | field '"tools" in d["result"]["capabilities"]')" = "True" ]; then
    test_passed "mcp server - initialize names the workflow and offers tools"
else
    test_failed "mcp server - initialize" "$OUT"
fi

OUT=$(rpc '{"jsonrpc":"2.0","id":2,"method":"tools/list"}')
if [ "$(echo "$OUT" | field 'd["result"]["tools"][0]["name"]')" = "triage" ] \
    && [ "$(echo "$OUT" | field 'd["result"]["tools"][0]["inputSchema"]["required"]')" = "['ticket']" ] \
    && [ "$(echo "$OUT" | field 'd["result"]["tools"][0]["description"]')" = "Give a support ticket a priority" ]; then
    test_passed "mcp server - tools/list has one tool per POST route, with its input schema"
else
    test_failed "mcp server - tools/list" "$OUT"
fi

OUT=$(rpc '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"triage","arguments":{"ticket":"T-42"}}}')
if [ "$(echo "$OUT" | field 'd["result"]["structuredContent"]["ticket"]')" = "T-42" ] \
    && [ "$(echo "$OUT" | field 'd["result"]["isError"]')" = "False" ]; then
    test_passed "mcp server - tools/call runs the workflow and returns its result"
else
    test_failed "mcp server - tools/call" "$OUT $(tail -10 "$MS_DIR/run.log")"
fi

# The page on / is open to everyone. The two paths that run each route are not.
for MS_PATH in mcp a2a; do
    CODE=$(command curl -s -o /dev/null -w '%{http_code}' --max-time 10 -X POST \
        --data '{"jsonrpc":"2.0","id":4,"method":"tools/list"}' "http://127.0.0.1:${PORT}/${MS_PATH}")
    if [ "$CODE" = "401" ]; then
        test_passed "mcp server - /$MS_PATH needs the API auth token next to a web page"
    else
        test_failed "mcp server - auth of /$MS_PATH" "code $CODE"
    fi
done
CODE=$(command curl -s -o /dev/null -w '%{http_code}' --max-time 10 "http://127.0.0.1:${PORT}/")
if [ "$CODE" = "200" ]; then
    test_passed "mcp server - the web page needs no token"
else
    test_failed "mcp server - the web page" "code $CODE"
fi

kill "$MS_PID" 2>/dev/null
wait "$MS_PID" 2>/dev/null
MS_PID=""

# stdio: an MCP client starts kdeps run --mcp and writes JSON-RPC lines.
printf '%s\n' \
    '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}' \
    '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
    '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"triage","arguments":{"ticket":"T-7"}}}' \
    | (cd "$MS_DIR" && "$KDEPS_BIN" run workflow.yaml --mcp > "$MS_DIR/stdio.out" 2> "$MS_DIR/stdio.err")
LINES=$(grep -c . "$MS_DIR/stdio.out")
NOT_JSON=$(python3 -c 'import json,sys
bad=0
for l in open(sys.argv[1]):
    l=l.strip()
    if not l: continue
    try: json.loads(l)
    except ValueError: bad+=1
print(bad)' "$MS_DIR/stdio.out")
if [ "$LINES" = "2" ] && [ "$NOT_JSON" = "0" ] && grep -q '"ticket":"T-7"' "$MS_DIR/stdio.out"; then
    test_passed "mcp server - kdeps run --mcp answers on stdout with nothing else on it"
else
    test_failed "mcp server - stdio" "lines=$LINES not_json=$NOT_JSON out=$(head -c 400 "$MS_DIR/stdio.out") err=$(tail -5 "$MS_DIR/stdio.err")"
fi

# The tools say what each field takes, a value of the path is a field, the steps
# run in the project folder, and one client keeps one session.
mkdir -p "$MS_DIR/shop/resources"
cat > "$MS_DIR/shop/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: shop, version: "1.0.0", targetActionId: reply}
deploy:
  apiServer:
    routes:
      - {path: "/orders/:id", methods: [POST], description: Look up an order}
YAML
cat > "$MS_DIR/shop/resources/reply.yaml" <<'YAML'
actionId: reply
validations:
  rules:
    - {field: count, type: integer, min: 1, max: 5, description: How many}
before:
  - component: {name: python, with: {script: "print(open('stock.txt').read().strip())"}}
  - set('calls', default(get('calls', 'session'), 0) + 1, 'session')
apiResponse:
  success: true
  response:
    id: "{{ get('id') }}"
    calls: "{{ get('calls', 'session') }}"
YAML
echo 12 > "$MS_DIR/shop/stock.txt"
call() { printf '{"jsonrpc":"2.0","id":%s,"method":"tools/call","params":{"name":"orders_id","arguments":%s}}\n' "$1" "$2"; }
{
    echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
    call 2 '{"id":"A1"}'; sleep 6
    call 3 '{"id":"A2","count":99}'
    call 4 '{"id":"A3"}'
} | (cd / && "$KDEPS_BIN" run "$MS_DIR/shop" --mcp > "$MS_DIR/shop.out" 2> "$MS_DIR/shop.err")
if grep -q '"count":{"type":"integer","description":"How many","minimum":1,"maximum":5}' "$MS_DIR/shop.out" \
    && grep -q '"required":\["id"\]' "$MS_DIR/shop.out"; then
    test_passed "mcp server - a tool describes its fields and the values of its path"
else
    test_failed "mcp server - input schema" "$(head -c 600 "$MS_DIR/shop.out")"
fi
if grep '"id":2' "$MS_DIR/shop.out" | grep -q '"id":"A1"' && grep '"id":4' "$MS_DIR/shop.out" | grep -q '"calls":2'; then
    test_passed "mcp server - steps run in the project folder, and calls share a session"
else
    test_failed "mcp server - project folder and session" "$(cat "$MS_DIR/shop.out") $(tail -5 "$MS_DIR/shop.err")"
fi
if grep '"id":3' "$MS_DIR/shop.out" | grep -q 'count: must be at most 5'; then
    test_passed "mcp server - an error names the wrong field"
else
    test_failed "mcp server - field error" "$(cat "$MS_DIR/shop.out")"
fi

# The version without a handshake, over stdin.
NEW='"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}'
printf '%s\n' "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"server/discover\",\"params\":{$NEW}}" \
    "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/call\",\"params\":{\"name\":\"triage\",\"arguments\":{\"ticket\":\"T-8\"},$NEW}}" \
    | "$KDEPS_BIN" run "$MS_DIR/workflow.yaml" --mcp > "$MS_DIR/new.out" 2> "$MS_DIR/new.err"
if grep -q '"supportedVersions":\["2026-07-28"\]' "$MS_DIR/new.out" \
    && grep '"id":2' "$MS_DIR/new.out" | grep '"resultType":"complete"' | grep -q 'T-8'; then
    test_passed "mcp server - answers the MCP version without a handshake"
else
    test_failed "mcp server - 2026-07-28" "$(cat "$MS_DIR/new.out") $(tail -5 "$MS_DIR/new.err")"
fi

# A workflow with a mistake: the client hears why.
mkdir -p "$MS_DIR/bad"
printf 'apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata: [\n' > "$MS_DIR/bad/workflow.yaml"
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
    | "$KDEPS_BIN" run "$MS_DIR/bad" --mcp > "$MS_DIR/bad.out" 2> /dev/null
CODE=$?
if [ "$CODE" != "0" ] && grep -q 'kdeps did not start: .*workflow.yaml' "$MS_DIR/bad.out"; then
    test_passed "mcp server - a start error reaches the client"
else
    test_failed "mcp server - start error" "exit $CODE: $(cat "$MS_DIR/bad.out")"
fi

# kdeps export mcp: an app starts the agent as the settings say, in a folder of its own.
"$KDEPS_BIN" export mcp "$MS_DIR" > "$MS_DIR/app.json" 2> "$MS_DIR/app.err"
OUT=$(python3 - "$MS_DIR/app.json" <<'PY'
import json, subprocess, sys, tempfile
entry = json.load(open(sys.argv[1]))["mcpServers"]["triage"]
call = {"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "triage", "arguments": {"ticket": "T-9"}}}
run = subprocess.run([entry["command"], *entry["args"]], input=json.dumps(call) + "\n",
                     capture_output=True, text=True, timeout=120, cwd=tempfile.gettempdir())
print(run.stdout)
PY
)
if echo "$OUT" | grep -q '"ticket":"T-9"' && grep -q 'triage (ticket): Give a support ticket a priority' "$MS_DIR/app.err"; then
    test_passed "mcp server - kdeps export mcp prints settings that start the agent"
else
    test_failed "mcp server - export mcp" "$OUT $(cat "$MS_DIR/app.json" "$MS_DIR/app.err")"
fi

echo ""
echo "mcp server E2E tests complete."
