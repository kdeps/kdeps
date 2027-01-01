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

# E2E tests for a chat that answers questions about tables: the model writes a
# query, kdeps runs it, and a wrong one goes back. The model is a stand-in.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing a chat that answers questions about tables..."

PYTHON=$(command -v python3 || command -v python)
EX_DIR=$(mktemp -d)
MODEL_PID=""
stop_model() {
    [ -n "$MODEL_PID" ] && kill "$MODEL_PID" 2>/dev/null
    rm -rf "$EX_DIR"
}
trap stop_model EXIT
mkdir -p "$EX_DIR/home" "$EX_DIR/project"

# The first query looks for the city in the wrong table. The first answer has a
# number that the rows do not have.
"$PYTHON" -u -c '
import http.server, json
said = 0
class Model(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args): pass
    def do_POST(self):
        global said
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        text = body["messages"][-1]["content"]
        join = "FROM orders JOIN customers ON orders.klant_id = customers.klant_id WHERE customers.city = "
        if "phone number" in text:
            answer = "NONE"
        elif "Its result" in text and "Berlin" in text:
            said += 1
            answer = "We sold for 99 euros." if said == 1 else "We sold for 1250.5 euros in Berlin."
        elif "Its result" in text:
            answer = "There are none."
        elif "Poland" in text:
            answer = "SELECT COUNT(*) AS n FROM customers WHERE city = \u0027Poland\u0027"
        elif "no such column" in text:
            answer = "```sql\nSELECT SUM(orders.bedrag) AS total " + join + "\u0027berlin\u0027;\n```"
        else:
            answer = "SELECT SUM(bedrag) AS total FROM orders WHERE city = \u0027Berlin\u0027"
        out = json.dumps({"choices": [{"message": {"role": "assistant", "content": answer}, "finish_reason": "stop"}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)
server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Model)
print(server.server_address[1], flush=True)
server.serve_forever()
' > "$EX_DIR/port" 2>/dev/null &
MODEL_PID=$!
for _ in $(seq 50); do [ -s "$EX_DIR/port" ] && break; sleep 0.2; done
MODEL_URL="http://127.0.0.1:$(tr -d '\r\n' < "$EX_DIR/port")"

printf 'Klant_id;Bedrag;Datum;E-mail\n1;1.200,50;3-12-2026;a@example.com\n1;50,00;13-12-2026;a@example.com\n2;7,25;1-1-2026;b@example.com\n' \
    > "$EX_DIR/project/orders.csv"
printf 'Klant_id,City\n1,Berlin\n2,Paris\n' > "$EX_DIR/project/customers.csv"

workflow() { # QUERY MORE
    cat > "$EX_DIR/project/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: ask-tables-e2e, version: 1.0.0, targetActionId: result}
$2
resources:
  - actionId: ask
    flow: {items: ["What did we sell in Berlin?", "How many customers are in Poland?", "What is the phone number of Ann?"]}
    chat:
      model: {name: test-model}
      context: {prompt: "{{ item }}"}
      harness: {output: {query: $1}}
  - actionId: result
    flow: {requires: [ask]}
    apiResponse:
      response: "{{ map(get('ask'), pick(#, 'answer', 'check', 'found', 'tries')) }}"
EOF
}
in_project() {
    (cd "$EX_DIR/project" && HOME="$EX_DIR/home" USERPROFILE="$(to_native_path "$EX_DIR/home")" \
        KDEPS_LLM_OVERRIDE_URL="$MODEL_URL" "$KDEPS_BIN" "$@" 2>&1)
}
has() { # NAME TEXT OUTPUT
    if echo "$3" | tr -d '\r\n' | tr -s ' ' | grep -qF -- "$2"; then
        test_passed "$1"
    else
        test_failed "$1" "$(echo "$3" | tail -40)"
    fi
}

QUERY="{files: [orders.csv, customers.csv], hide: e_mail, notFound: Ask the sales team.}"
workflow "$QUERY" ""
OUTPUT=$(in_project run workflow.yaml)
has "Ask tables - a wrong query goes back, and the answer has the right number" \
    '{ "answer": "We sold for 1250.5 euros in Berlin.", "check": [], "found": true, "tries": 2 }' "$OUTPUT"
has "Ask tables - the log says why there is another query" 'city is the name of this column: add JOIN customers' "$OUTPUT"
has "Ask tables - a text that no row has" "\"check\": [ \"No row has city = 'Poland'.\" ]" "$OUTPUT"
has "Ask tables - no answer in the tables" '{ "answer": "Ask the sales team.", "check": [], "found": false, "tries": 2 }' "$OUTPUT"

workflow "$QUERY" 'deploy:
  apiServer: {routes: [{path: /, methods: [POST]}]}
evals:
  - name: the query of a mock runs over the files
    request: {method: POST, path: /}
    mock: {ask: "SELECT MAX(datum) AS day FROM orders"}
    assert: {body: {contains: "2026-12-13"}}'
has "Ask tables - an eval runs the query of its mock" '1 passed, 0 failed' "$(in_project test)"

workflow "{files: orders.csv, connection: main}" ""
has "Ask tables - validate finds files with a connection" 'a query reads one database or files' \
    "$(in_project validate workflow.yaml)"
