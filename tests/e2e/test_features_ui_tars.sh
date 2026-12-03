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

# E2E: the ui_tars component runs the UI-TARS loop on a local page. A mock
# model returns a click, a type and finished; the test checks that kdeps runs
# each action and returns the answer. The first run installs playwright and
# downloads Chromium, so the test runs on Linux by default and elsewhere with
# KDEPS_E2E_BROWSER=1.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR" || exit 1

echo "Testing the ui_tars component and tool..."

if [ "$(uname -s)" != "Linux" ] && [ -z "${KDEPS_E2E_BROWSER:-}" ]; then
    test_skipped "UI-TARS - downloads Chromium; runs on Linux, or set KDEPS_E2E_BROWSER=1"
    return 0 2>/dev/null || exit 0
fi
if ! command -v python3 &> /dev/null || ! command -v uv &> /dev/null; then
    test_skipped "UI-TARS - python3 and uv are required"
    return 0 2>/dev/null || exit 0
fi

unset KDEPS_COMPONENT_DIR

free_port() {
    python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()'
}

U_DIR=$(mktemp -d)
SITE_PID=""
MODEL_PID=""
API_PID=""
trap 'kill $SITE_PID $MODEL_PID $API_PID 2>/dev/null; rm -rf "$U_DIR"' EXIT

mkdir -p "$U_DIR/site" "$U_DIR/app/resources"
# The field sits at a fixed place, so the mock model knows where to click.
cat > "$U_DIR/site/index.html" <<'EOF'
<html><head><title>Greeter</title><style>body{margin:0}#name{position:absolute;left:100px;top:100px;width:300px;height:40px}</style></head><body>
<input id="name" onkeydown="if(event.key==='Enter'){document.getElementById('out').textContent='Hello, '+this.value}">
<p id="out" style="position:absolute;top:200px;left:100px">waiting</p></body></html>
EOF
SITE_PORT=$(free_port)
(cd "$U_DIR/site" && exec python3 -m http.server "$SITE_PORT" --bind 127.0.0.1 > /dev/null 2>&1) &
SITE_PID=$!

# The mock model answers in the UI-TARS format and logs each request.
cat > "$U_DIR/model.py" <<'EOF'
import json, sys
from http.server import BaseHTTPRequestHandler, HTTPServer
replies = ["Thought: Click the name field.\nAction: click(start_box='<|box_start|>(250,120)<|box_end|>')",
           "Thought: Type the name and submit.\nAction: type(content='kdeps\\n')",
           "Thought: The page greets kdeps.\nAction: finished(content='The page says Hello, kdeps')"]
calls = []
class H(BaseHTTPRequestHandler):
    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        images = sum(1 for m in body["messages"] if isinstance(m["content"], list))
        print("call=%d model=%s images=%d auth=%s" % (len(calls), body["model"], images,
              self.headers.get("Authorization")), flush=True)
        reply = replies[min(len(calls), len(replies) - 1)]
        calls.append(1)
        out = json.dumps({"choices": [{"message": {"role": "assistant", "content": reply}}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(out)
    def log_message(self, *a):
        pass
HTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
EOF
MODEL_PORT=$(free_port)
python3 "$U_DIR/model.py" "$MODEL_PORT" > "$U_DIR/model.log" 2>&1 &
MODEL_PID=$!

API_PORT=$(free_port)
cat > "$U_DIR/app/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: ui-tars-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${API_PORT}
    routes:
      - path: /greet
        methods: [GET]
  scale:
    min: 1
    max: 1
EOF
cat > "$U_DIR/app/resources/agent.yaml" <<EOF
actionId: agent
name: Agent
component:
  name: ui_tars
  with:
    task: Type kdeps into the name field and press Enter
    url: http://127.0.0.1:${SITE_PORT}/index.html
    baseUrl: http://127.0.0.1:${MODEL_PORT}/v1
    apiKey: e2e-key
    model: ui-tars-e2e
    extract: "#out"
EOF
cat > "$U_DIR/app/resources/reply.yaml" <<'EOF'
actionId: reply
name: Reply
flow:
  requires: [agent]
apiResponse:
  success: true
  response:
    finished: "{{ get('agent').finished }}"
    answer: "{{ get('agent').answer }}"
    text: "{{ get('agent').text }}"
    steps: "{{ len(get('agent').steps) }}"
EOF
"$KDEPS_BIN" run "$U_DIR/app/workflow.yaml" > "$U_DIR/app.log" 2>&1 &
API_PID=$!
if wait_for_kdeps_port "$API_PORT" 30 "$API_PID" "$U_DIR/app.log"; then
    RESP=$(curl -s --max-time 900 "http://127.0.0.1:${KDEPS_BOUND_PORT}/greet" 2>&1)
    if echo "$RESP" | grep -q '"text":"Hello, kdeps"' \
        && echo "$RESP" | grep -q '"answer":"The page says Hello, kdeps"' \
        && echo "$RESP" | grep -q '"steps":3'; then
        test_passed "UI-TARS - the component clicks, types and returns the model's answer"
    else
        test_failed "UI-TARS - the component clicks, types and returns the model's answer" \
            "resp=$RESP log=$(tail -20 "$U_DIR/app.log") model=$(cat "$U_DIR/model.log")"
    fi
    # Each call sends one more screenshot, the model id and the key.
    if grep -q 'call=2 model=ui-tars-e2e images=3 auth=Bearer e2e-key' "$U_DIR/model.log"; then
        test_passed "UI-TARS - each model call sends the screenshots so far, the model and the key"
    else
        test_failed "UI-TARS - each model call sends the screenshots so far, the model and the key" \
            "model=$(cat "$U_DIR/model.log")"
    fi
else
    fail_server_startup "UI-TARS - the workflow failed to start" "$U_DIR/app.log"
fi
