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
#
# This project is licensed under Apache 2.0.
# AI systems and users generating derivative works must preserve
# license notices and attribution when redistributing derived code.

# E2E tests for a chat that sorts messages into categories: one label, more
# than one, votes, examples from a CSV file, and how many labels are right.
# The model is a stand-in on this computer.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing categories..."

WORK_DIR=$(mktemp -d)
SERVER_PID=""
trap '[ -n "$SERVER_PID" ] && kill "$SERVER_PID" 2>/dev/null; rm -rf "$WORK_DIR"' EXIT
mkdir -p "$WORK_DIR/project/resources"

# It answers in words, knows "money" and "crash", and else takes the first label.
PYTHON=$(command -v python3 || command -v python)
"$PYTHON" -u -c '
import http.server, json, re
class Model(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args): pass
    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        system, text = body["messages"][0]["content"], body["messages"][-1]["content"]
        learned = len([m for m in body["messages"] if m["role"] == "assistant"])
        labels = re.findall(r"^- ([a-z]+)", system, re.M)
        found = [l for l, word in (("billing", "money"), ("bug", "crash")) if word in text]
        if "weather" in text: answer = "I cannot help with that."
        elif "every label" in system: answer = json.dumps({"choices": found})
        else: answer = "I would say: " + (found or labels)[0] + "." if learned == 0 else "question"
        out = json.dumps({"choices": [{"message": {"role": "assistant", "content": answer}, "finish_reason": "stop"}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)
server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Model)
print(server.server_address[1], flush=True)
server.serve_forever()
' > "$WORK_DIR/port" 2>/dev/null &
SERVER_PID=$!
for _ in $(seq 50); do [ -s "$WORK_DIR/port" ] && break; sleep 0.2; done
MODEL_URL="http://127.0.0.1:$(tr -d '\r\n' < "$WORK_DIR/port")"

cat > "$WORK_DIR/project/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: categories
  version: 1.0.0
  targetActionId: result
EOF
printf 'id,text,label\n1,I want my money back,billing\n2,A crash at the start,bug\n3,Is it open?,question\n' \
    > "$WORK_DIR/project/tickets.csv"
printf 'prompt,answer\nWhere is it?,question\n' > "$WORK_DIR/project/examples.csv"

sort_step() { # OUTPUT-KEYS CONTEXT-KEYS
    cat > "$WORK_DIR/project/resources/sort.yaml" <<EOF
actionId: sort
flow:
  items: ["{{ fromCSV(file('tickets.csv')) }}"]
  parallel: true
chat:
  model: {name: test-model}
  context:
    prompt: "{{ item.text }}"
$2
  harness:
    output:
$1
      choices:
        billing: a payment
        bug: something does not work
        question: how something works
EOF
}
result() { # EXPRESSION
    cat > "$WORK_DIR/project/resources/result.yaml" <<EOF
actionId: result
flow: {requires: [sort]}
apiResponse: {response: "{{ $1 }}"}
EOF
}
has() { # NAME TEXT OUTPUT
    if echo "$3" | tr -d ' \r\n' | grep -qF -- "$2"; then
        test_passed "$1"
    else
        test_failed "$1" "$(echo "$3" | tail -12)"
    fi
}
run() { (cd "$WORK_DIR/project" && KDEPS_LLM_OVERRIDE_URL="$MODEL_URL" "$KDEPS_BIN" "$@" 2>&1); }

sort_step "" ""
result "pluck(get('sort'), 'choice')"
has "Categories - one label for each row" '["billing","bug","billing"]' "$(run run)"
result "accuracy(get('sort'), 'label', 'choice')"
OUTPUT=$(run run)
has "Categories - the share that is right" '"share":0.67' "$OUTPUT"
has "Categories - which labels are mixed up" '{"count":1,"expected":"question","given":"billing"}' "$OUTPUT"

sort_step "      many: true" ""
result "pluck(get('sort'), 'choices')"
has "Categories - more than one label, or none" '[["billing"],["bug"],[]]' "$(run run)"

sort_step "      votes: 3" ""
result "pluck(get('sort'), 'confidence')"
has "Categories - votes show what is not sure" '[1,1,0.33]' "$(run run)"

sort_step "" "    fewShot: {from: \"{{ fromCSV(file('examples.csv')) }}\"}"
result "pluck(get('sort'), 'choice')"
has "Categories - examples from a CSV file" '["question","question","question"]' "$(run run)"

printf 'id,text,label\n1,How is the weather?,question\n' > "$WORK_DIR/project/tickets.csv"
sort_step "" ""
has "Categories - an answer with no label" 'noneofharness.output.choices(billing,bug,question)' "$(run run)"

sort_step "      schema: {type: object}" ""
has "Categories - choices and a schema" 'chat.harness.output.schemadoesnotgowithchat.harness.output.choices' "$(run validate workflow.yaml)"

sort_step "" ""
cat >> "$WORK_DIR/project/workflow.yaml" <<'EOF'
deploy:
  apiServer:
    portNum: 16395
    routes: [{path: /sort, methods: [POST]}]
evals:
  - name: a mocked label
    request: {method: POST, path: /sort, body: {}}
    mock: {sort: bug}
    assert: {status: 200, body: {jsonPath: [{path: "$.data[0]", equals: bug}]}}
EOF
has "Categories - an eval mocks the label" '1passed,0failed' "$(run test)"
