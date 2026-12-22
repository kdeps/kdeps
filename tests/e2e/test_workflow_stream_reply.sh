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

# E2E: a caller that sends Accept: text/event-stream gets the reply of a chat
# with streaming: true while the model writes it, for a plain chat and for a
# loop chat, through the scale-to-zero front. Another caller gets one JSON
# answer, and a refused request keeps its status.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing streamed replies..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Stream reply - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

SR_DIR=$(mktemp -d)
SR_LOG=$(mktemp)
SR_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
mkdir -p "$SR_DIR/resources"
cat > "$SR_DIR/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: stream-reply-e2e
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${SR_PORT}
    routes:
      - path: /plain
        methods: [POST]
        public: true
      - path: /loop
        methods: [POST]
        public: true
EOF
for SR_KIND in plain loop; do
    cat > "$SR_DIR/resources/$SR_KIND.yaml" <<EOF
actionId: $SR_KIND
name: $SR_KIND
validations:
  routes: [/$SR_KIND]
  required: [q]
chat:
  model:
    name: llama3.2:1b
    streaming: true
  context:
    prompt: "{{ get('q') }}"
EOF
done
printf '  loop:\n    tools: none\n' >> "$SR_DIR/resources/loop.yaml"
cat > "$SR_DIR/resources/answer.yaml" <<'EOF'
actionId: answer
name: Answer
flow:
  requires: [plain, loop]
apiResponse:
  response:
    reply: "{{ default(get('plain'), get('loop')).message.content }}"
EOF

"$KDEPS_BIN" run "$SR_DIR/workflow.yaml" > "$SR_LOG" 2>&1 &
SR_PID=$!
if ! wait_for_kdeps_port "$SR_PORT" 40; then
    fail_server_startup "Stream reply" "$SR_LOG"
else
    # Prints OK, or what is wrong.
    SR_OUT=$(python3 - "$SR_PORT" <<'PY'
import http.client, json, sys, time

def post(path, body, accept):
    c = http.client.HTTPConnection("127.0.0.1", int(sys.argv[1]), timeout=60)
    c.request("POST", path, json.dumps(body), {"Content-Type": "application/json", "Accept": accept})
    return c.getresponse()

WANT = "WORDS come one by one"
problems = []
for path in ("/plain", "/loop"):
    r = post(path, {"q": "STREAMWORDS"}, "text/event-stream")
    events, at, event = [], {}, None
    for line in r:
        line = line.decode().rstrip("\n")
        if line.startswith("event: "):
            event = line[7:]
        elif line.startswith("data: "):
            at.setdefault(event, time.time())
            events.append((event, json.loads(line[6:])))
    text = "".join(d["text"] for e, d in events if e == "text")
    if text != WANT or events[-1][0] != "done" or events[-1][1]["data"]["reply"] != WANT:
        problems.append("%s events: %s" % (path, events))
    elif at["done"] - at["text"] < 0.6:
        problems.append("%s: the text came with the answer, not before it" % path)
    if not r.getheader("Set-Cookie"):
        problems.append("%s: no session cookie" % path)
r = post("/plain", {"q": "STREAMWORDS"}, "*/*")
if json.load(r)["data"]["reply"] != WANT:
    problems.append("a caller that does not stream gets another answer")
r = post("/plain", {}, "text/event-stream")
if r.status != 400 or json.load(r)["success"]:
    problems.append("a refused request: status %d" % r.status)
print("; ".join(problems) or "OK")
PY
)
    if [ "$SR_OUT" = "OK" ]; then
        test_passed "Stream reply - text events, then the whole answer"
    else
        test_failed "Stream reply - text events, then the whole answer" "$SR_OUT"
    fi
fi
kill "$SR_PID" 2>/dev/null || true
wait "$SR_PID" 2>/dev/null || true
rm -rf "$SR_DIR" "$SR_LOG"
