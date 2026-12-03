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

# E2E: the computer_use component runs Agent S on a virtual screen (Xvfb).
# A mock model plans a click, grounds it to a point, then says done. The test
# checks that kdeps runs the click and returns both steps. The tool moves the
# real mouse, so the test runs only on Linux with xvfb-run. The first run
# installs gui-agents (about 1 GB).

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR" || exit 1

echo "Testing the computer_use component and tool..."

if [ "$(uname -s)" != "Linux" ] || ! command -v xvfb-run &> /dev/null; then
    test_skipped "Computer use - needs Linux and xvfb-run (the tool moves the real mouse)"
    return 0 2>/dev/null || exit 0
fi
if ! command -v python3 &> /dev/null || ! command -v uv &> /dev/null; then
    test_skipped "Computer use - python3 and uv are required"
    return 0 2>/dev/null || exit 0
fi

unset KDEPS_COMPONENT_DIR

free_port() {
    python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()'
}

C_DIR=$(mktemp -d)
MODEL_PID=""
API_PID=""
trap 'kill $MODEL_PID $API_PID 2>/dev/null; rm -rf "$C_DIR"' EXIT
mkdir -p "$C_DIR/app/resources"

# The mock model: a grounding query ("Query:") gets a point; any other call
# gets a click until the click is grounded, then done.
cat > "$C_DIR/model.py" <<'EOF'
import json, sys
from http.server import BaseHTTPRequestHandler, HTTPServer
state = {"grounded": False}
class H(BaseHTTPRequestHandler):
    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        text = json.dumps(body["messages"])
        if "Query:" in text:
            state["grounded"] = True
            reply = "(640, 360)"
            print("grounding model=%s" % body.get("model"), flush=True)
        elif not state["grounded"]:
            reply = "(Next Action)\nClick the OK button.\n\n(Grounded Action)\n```python\nagent.click(\"The OK button in the middle of the screen\", 1, \"left\")\n```"
            print("plan=click model=%s" % body.get("model"), flush=True)
        else:
            reply = "(Next Action)\nThe task is complete.\n\n(Grounded Action)\n```python\nagent.done()\n```"
            print("plan=done", flush=True)
        out = json.dumps({"id": "e2e", "object": "chat.completion", "created": 0, "model": body.get("model"),
                          "choices": [{"index": 0, "finish_reason": "stop",
                                       "message": {"role": "assistant", "content": reply}}],
                          "usage": {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(out)
    def log_message(self, *a):
        pass
HTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
EOF
MODEL_PORT=$(free_port)
python3 "$C_DIR/model.py" "$MODEL_PORT" > "$C_DIR/model.log" 2>&1 &
MODEL_PID=$!

API_PORT=$(free_port)
cat > "$C_DIR/app/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: computer-use-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${API_PORT}
    routes:
      - path: /run
        methods: [GET]
  scale:
    min: 1
    max: 1
EOF
cat > "$C_DIR/app/resources/agent.yaml" <<EOF
actionId: agent
name: Agent
component:
  name: computer_use
  with:
    task: Click the OK button
    model: plan-e2e
    modelUrl: http://127.0.0.1:${MODEL_PORT}/v1
    apiKey: e2e-key
    groundModel: ground-e2e
    groundUrl: http://127.0.0.1:${MODEL_PORT}/v1
    groundingWidth: 1280
    groundingHeight: 720
    maxSteps: 4
EOF
cat > "$C_DIR/app/resources/reply.yaml" <<'EOF'
actionId: reply
name: Reply
flow:
  requires: [agent]
apiResponse:
  success: true
  response:
    finished: "{{ get('agent').finished }}"
    steps: "{{ len(get('agent').steps) }}"
    first: "{{ get('agent').steps[0].code }}"
EOF
# A 1280x720 virtual screen, so the grounded point (640, 360) is its center.
xvfb-run -a -s "-screen 0 1280x720x24" "$KDEPS_BIN" run "$C_DIR/app/workflow.yaml" > "$C_DIR/app.log" 2>&1 &
API_PID=$!
if wait_for_kdeps_port "$API_PORT" 30 "$API_PID" "$C_DIR/app.log"; then
    RESP=$(curl -s --max-time 1800 "http://127.0.0.1:${KDEPS_BOUND_PORT}/run" 2>&1)
    if echo "$RESP" | grep -q '"finished":true' && echo "$RESP" | grep -q '"steps":2' \
        && echo "$RESP" | grep -q 'pyautogui.click(640, 360'; then
        test_passed "Computer use - Agent S plans a click, grounds it, runs it, and finishes"
    else
        test_failed "Computer use - Agent S plans a click, grounds it, runs it, and finishes" \
            "resp=$RESP log=$(tail -30 "$C_DIR/app.log") model=$(cat "$C_DIR/model.log")"
    fi
    if grep -q 'grounding model=ground-e2e' "$C_DIR/model.log" && grep -q 'plan=click model=plan-e2e' "$C_DIR/model.log"; then
        test_passed "Computer use - the planning and grounding calls use their own models"
    else
        test_failed "Computer use - the planning and grounding calls use their own models" \
            "model=$(cat "$C_DIR/model.log")"
    fi
else
    fail_server_startup "Computer use - the workflow failed to start" "$C_DIR/app.log"
fi
