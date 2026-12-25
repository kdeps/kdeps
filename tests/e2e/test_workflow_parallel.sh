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

# E2E: independent workflow resources run in parallel. Three chat calls the
# mock LLM answers after 2s each finish in about 2s, and the response that
# requires them sees all three outputs. Three calls of a read-only component
# (named wikipedia, read-only in the permission policy) do the same.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing parallel workflow resources..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Parallel resources - python3 not available"
    return 0 2>/dev/null || exit 0
fi

free_port() {
    python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()'
}
API_PORT=$(free_port)

TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
LOG_FILE=$(mktemp)
KDEPS_PID=""
COMP_DIR=$(mktemp -d)
COMP_PID=""
trap 'kill $KDEPS_PID $COMP_PID 2>/dev/null; rm -rf "$TEST_DIR" "$COMP_DIR" "$LOG_FILE"' EXIT


cat > "$TEST_DIR/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: parallel-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${API_PORT}
    routes:
      - path: /par
        methods: [GET]
EOF

for id in a b c; do
cat > "$TEST_DIR/resources/$id.yaml" <<EOF
actionId: $id
name: Call $id
chat:
  model:
    name: fake
  context:
    prompt: "SLOW $id"
EOF
done

cat > "$TEST_DIR/resources/response.yaml" <<'EOF'
actionId: response
name: Response
flow:
  requires: [a, b, c]
apiResponse:
  success: true
  response:
    a: "{{ output('a') }}"
    b: "{{ output('b') }}"
    c: "{{ output('c') }}"
EOF

"$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!

if ! wait_for_kdeps_port "$API_PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Parallel resources - server failed to start" "$LOG_FILE"
    return 0 2>/dev/null || exit 0
fi
API_PORT="$KDEPS_BOUND_PORT"

START=$(python3 -c 'import time; print(time.time())')
RESP=$(curl -sf --max-time 15 "http://127.0.0.1:${API_PORT}/par" 2>&1)
ELAPSED=$(python3 -c "import time; print(round(time.time() - $START, 2))")

if echo "$RESP" | grep -q 'SLOW-DONE a' && echo "$RESP" | grep -q 'SLOW-DONE b' && echo "$RESP" | grep -q 'SLOW-DONE c'; then
    test_passed "Parallel resources - response sees every output"
else
    test_failed "Parallel resources - response sees every output" "resp=$RESP"
fi

if python3 -c "import sys; sys.exit(0 if $ELAPSED < 4.5 else 1)"; then
    test_passed "Parallel resources - three 2s model calls finish together (${ELAPSED}s)"
else
    test_failed "Parallel resources - three 2s model calls finish together" "elapsed=${ELAPSED}s"
fi

# Read-only component calls: each call gets its own q and they overlap.
COMP_PORT=$(free_port)
mkdir -p "$COMP_DIR/resources" "$COMP_DIR/components/wikipedia"
cat > "$COMP_DIR/components/wikipedia/component.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: wikipedia
  version: "1.0.0"
interface:
  inputs:
    - name: q
      type: string
      required: true
resources:
  - actionId: lookup
    name: Lookup
    chat:
      model:
        name: fake
      context:
        prompt: "SLOW {{ input('q') }}"
EOF
cat > "$COMP_DIR/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: parallel-components-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${COMP_PORT}
    routes:
      - path: /comp
        methods: [GET]
EOF
for id in x y z; do
cat > "$COMP_DIR/resources/$id.yaml" <<EOF
actionId: $id
name: Look up $id
component:
  name: wikipedia
  with:
    q: $id
EOF
done
cat > "$COMP_DIR/resources/response.yaml" <<'EOF'
actionId: response
name: Response
flow:
  requires: [x, y, z]
apiResponse:
  success: true
  response:
    x: "{{ output('x') }}"
    y: "{{ output('y') }}"
    z: "{{ output('z') }}"
EOF

"$KDEPS_BIN" run "$COMP_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
COMP_PID=$!

if ! wait_for_kdeps_port "$COMP_PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Parallel components - server failed to start" "$LOG_FILE"
    return 0 2>/dev/null || exit 0
fi
COMP_PORT="$KDEPS_BOUND_PORT"

START=$(python3 -c 'import time; print(time.time())')
RESP=$(curl -sf --max-time 15 "http://127.0.0.1:${COMP_PORT}/comp" 2>&1)
ELAPSED=$(python3 -c "import time; print(round(time.time() - $START, 2))")

if echo "$RESP" | grep -q 'SLOW-DONE x' && echo "$RESP" | grep -q 'SLOW-DONE y' && echo "$RESP" | grep -q 'SLOW-DONE z'; then
    test_passed "Parallel components - each call gets its own input"
else
    test_failed "Parallel components - each call gets its own input" "resp=$RESP log=$(tail -5 "$LOG_FILE")"
fi

if python3 -c "import sys; sys.exit(0 if $ELAPSED < 4.5 else 1)"; then
    test_passed "Parallel components - three read-only calls finish together (${ELAPSED}s)"
else
    test_failed "Parallel components - three read-only calls finish together" "elapsed=${ELAPSED}s"
fi

# A list with flow.parallel: the items overlap, the answers keep the order of the
# list, set() of one item is not read by another, and skip counts for each item.
ITEMS_DIR=$(mktemp -d)
trap 'kill $KDEPS_PID $COMP_PID 2>/dev/null; rm -rf "$TEST_DIR" "$COMP_DIR" "$ITEMS_DIR" "$LOG_FILE"' EXIT
mkdir -p "$ITEMS_DIR/components/pair"
cat > "$ITEMS_DIR/components/pair/component.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: pair
  version: "1.0.0"
interface:
  inputs:
    - name: word
      type: string
      required: true
resources:
  - actionId: both
    name: Both
    flow:
      items: ["1", "2"]
    apiResponse:
      success: true
      response:
        got: "{{ input('word') }}{{ item }}"
EOF
cat > "$ITEMS_DIR/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: parallel-items-e2e
  version: "1.0.0"
  targetActionId: response
resources:
  - actionId: list
    flow:
      items: [a, leave-out, b, c]
      parallel: true
    validations:
      skip:
        - get('current') == 'leave-out'
    before:
      - set('mine', item)
    chat:
      model:
        name: fake
      context:
        prompt: "SLOW {{ get('mine') }}"
  - actionId: chain
    flow:
      items: [x, y]
    chat:
      model:
        name: fake
      context:
        prompt: "{{ get('lastAnswer') ? 'SLOW after_' + get('lastAnswer') : 'SLOW first' }}"
    after:
      - set('lastAnswer', item)
  - actionId: nested
    flow:
      items: [p, q]
      parallel: 2
    component:
      name: pair
      with:
        word: "{{ item }}"
  - actionId: response
    flow:
      requires: [list, chain, nested]
    apiResponse:
      success: true
      response:
        list: "{{ map(get('list'), .message.content) }}"
        chain: "{{ map(get('chain'), .message.content) }}"
        nested: "{{ toJSON(get('nested')) }}"
EOF
START=$(python3 -c 'import time; print(time.time())')
RESP=$("$KDEPS_BIN" run "$ITEMS_DIR/workflow.yaml" 2> "$LOG_FILE" | tr -d ' \n')
ELAPSED=$(python3 -c "import time; print(round(time.time() - $START, 2))")

if echo "$RESP" | grep -qF '"list":["SLOW-DONEa","SLOW-DONEb","SLOW-DONEc"]'; then
    test_passed "Parallel items - the answers keep the order, without the skipped item"
else
    test_failed "Parallel items - the answers keep the order, without the skipped item" "resp=$RESP log=$(tail -5 "$LOG_FILE")"
fi
if echo "$RESP" | grep -qF '"chain":["SLOW-DONEfirst","SLOW-DONEafter_x"]'; then
    test_passed "Items - an item reads what the item before saved"
else
    test_failed "Items - an item reads what the item before saved" "resp=$RESP"
fi
if echo "$RESP" | grep -q 'p1.*p2.*q1.*q2'; then
    test_passed "Items - a component that an item calls runs its own list"
else
    test_failed "Items - a component that an item calls runs its own list" "resp=$RESP log=$(tail -5 "$LOG_FILE")"
fi
# list: 2s, and chain: 2s + 2s. One item at a time, the list alone needs 6s.
if python3 -c "import sys; sys.exit(0 if $ELAPSED < 9 else 1)"; then
    test_passed "Parallel items - three 2s model calls finish together (${ELAPSED}s)"
else
    test_failed "Parallel items - three 2s model calls finish together" "elapsed=${ELAPSED}s"
fi

# Steps that run commands or get a URL: GET requests overlap by themselves, a
# script with flow.parallel does too, and a step of another route holds none back.
STEPS_DIR=$(mktemp -d)
SLOW_PORT=$(free_port)
STEPS_PORT=$(free_port)
cat > "$STEPS_DIR/slow.py" <<'EOF'
import http.server, sys, time
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        time.sleep(2)
        self.send_response(200); self.end_headers(); self.wfile.write(self.path.encode())
http.server.ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
EOF
python3 "$STEPS_DIR/slow.py" "$SLOW_PORT" > /dev/null 2>&1 &
SLOW_PID=$!
STEPS_PID=""
trap 'kill $KDEPS_PID $COMP_PID $SLOW_PID $STEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$COMP_DIR" "$ITEMS_DIR" "$STEPS_DIR" "$LOG_FILE"' EXIT
{
cat <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: parallel-steps-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${STEPS_PORT}
    routes:
      - path: /steps
        methods: [GET]
      - path: /other
        methods: [GET]
resources:
EOF
for id in x y; do
cat <<EOF
  - actionId: get_$id
    validations: {routes: [/steps]}
    component:
      name: http_request
      with: {url: "http://127.0.0.1:${SLOW_PORT}/$id"}
  - actionId: other_$id
    validations: {routes: [/other]}
    component:
      name: exec
      with: {command: "echo never"}
  - actionId: script_$id
    flow: {parallel: true}
    validations: {routes: [/steps]}
    component:
      name: python
      with: {script: "import time; time.sleep(2); print('script-$id')"}
EOF
done
cat <<'EOF'
  - actionId: response
    flow:
      requires: [get_x, other_x, script_x, get_y, other_y, script_y]
    apiResponse:
      success: true
      response:
        gets: "{{ output('get_x').body + output('get_y').body }}"
        scripts: "{{ output('script_x') + output('script_y') }}"
EOF
} > "$STEPS_DIR/workflow.yaml"
"$KDEPS_BIN" run "$STEPS_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
STEPS_PID=$!
if ! wait_for_kdeps_port "$STEPS_PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Parallel steps - server failed to start" "$LOG_FILE"
    return 0 2>/dev/null || exit 0
fi
STEPS_PORT="$KDEPS_BOUND_PORT"
START=$(python3 -c 'import time; print(time.time())')
RESP=$(curl -s --max-time 30 "http://127.0.0.1:${STEPS_PORT}/steps" 2>&1)
ELAPSED=$(python3 -c "import time; print(round(time.time() - $START, 2))")
if echo "$RESP" | grep -qF '/x/y' && echo "$RESP" | grep -q 'script-x.*script-y'; then
    test_passed "Parallel steps - the response has the output of each step"
else
    test_failed "Parallel steps - the response has the output of each step" "resp=$RESP log=$(tail -5 "$LOG_FILE")"
fi
# One after the other, the four steps need 8s.
if python3 -c "import sys; sys.exit(0 if $ELAPSED < 6.5 else 1)"; then
    test_passed "Parallel steps - two GET requests and two scripts of 2s finish together (${ELAPSED}s)"
else
    test_failed "Parallel steps - two GET requests and two scripts of 2s finish together" "elapsed=${ELAPSED}s"
fi
if output_grep_fixed "Run completed" "$(cat "$LOG_FILE")" && grep -q 'slowest: ' "$LOG_FILE"; then
    test_passed "Parallel steps - the log names the slowest steps of the run"
else
    test_failed "Parallel steps - the log names the slowest steps of the run" "$(tail -5 "$LOG_FILE")"
fi
