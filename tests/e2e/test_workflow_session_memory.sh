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

# E2E: a session kept in memory lasts from one request to the next, with
# session: type: memory and with no session: block. Each visitor has their own.
# A list in the session grows with +, from after: of the step that made the item.
# Two workflows with type: sqlite and no path run at the same time.
# The cookie lives as long as the ttl ("7d"), and validate refuses a ttl that
# is not a duration.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing sessions kept in memory..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Session memory - python3 not available"
    return 0 2>/dev/null || exit 0
fi

# write_visits_project DIR PORT SESSION: one route that counts the visits of
# its caller in the session.
write_visits_project() {
    local dir="$1" port="$2" session="$3"
    mkdir -p "$dir/resources"
    cat > "$dir/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: visits-e2e-${port}
  version: "1.0.0"
  targetActionId: visits
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${port}
    routes:
      - path: /visits
        methods: [GET]
        public: true
${session}
EOF
    # The step before keeps its own output in after:; the cart starts missing.
    cat > "$dir/resources/total.yaml" <<'EOF'
actionId: total
name: Total
component:
  name: python
  with:
    script: print("total 7")
after:
  - set('cart', get('cart', 'session') + [trim(get('total'))], 'session')
EOF
    cat > "$dir/resources/visits.yaml" <<'EOF'
actionId: visits
name: Visits
flow:
  requires: [total]
before:
  - set('visits', default(get('visits', 'session'), 0) + 1, 'session')
apiResponse:
  response:
    visits: "{{ get('visits', 'session') }}"
    cart: "{{ get('cart', 'session') }}"
EOF
}

# visits_of JAR: one request of the visitor with this cookie jar; prints the
# count in the reply, or the whole reply when the cart has another size.
visits_of() {
    curl -s --max-time 20 -b "$1" -c "$1" -D "$1.headers" "http://127.0.0.1:${SM_PORT}/visits" |
        python3 -c 'import json,sys; d=json.load(sys.stdin)["data"]; print(d["visits"] if d["cart"] == ["total 7"] * d["visits"] else d)' 2>/dev/null
}

# check_visits NAME SESSION MAX_AGE
check_visits() {
    local name="$1" dir log counts
    dir=$(mktemp -d)
    log=$(mktemp)
    SM_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
    write_visits_project "$dir" "$SM_PORT" "$2"
    "$KDEPS_BIN" run "$dir/workflow.yaml" > "$log" 2>&1 &
    local pid=$!
    if ! wait_for_kdeps_port "$SM_PORT" 40; then
        fail_server_startup "Session memory - $name" "$log"
    else
        counts="$(visits_of "$dir/ana") $(visits_of "$dir/ana") $(visits_of "$dir/ben") $(visits_of "$dir/ana")"
        if [ "$counts" = "1 2 1 3" ]; then
            test_passed "Session memory - $name keeps each visitor's values"
        else
            test_failed "Session memory - $name keeps each visitor's values" "want 1 2 1 3, got: $counts"
        fi
        if grep -qi "^set-cookie: kdeps_session_id=.*Max-Age=$3;" "$dir/ana.headers"; then
            test_passed "Session memory - $name cookie lives as long as the ttl"
        else
            test_failed "Session memory - $name cookie lives as long as the ttl" "$(grep -i set-cookie "$dir/ana.headers")"
        fi
    fi
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
    rm -rf "$dir" "$log"
}

check_visits "no session block" "" 1800
check_visits "type memory" "session:
  type: memory
  ttl: 7d" 604800

# A second workflow holds its own default session file during this check.
OTHER_DIR=$(mktemp -d)
SM_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
write_visits_project "$OTHER_DIR" "$SM_PORT" "session:
  type: sqlite"
"$KDEPS_BIN" run "$OTHER_DIR/workflow.yaml" > "$OTHER_DIR/log" 2>&1 &
OTHER_PID=$!
if wait_for_kdeps_port "$SM_PORT" 40 && [ "$(visits_of "$OTHER_DIR/jar")" = "1" ]; then
    check_visits "type sqlite next to another workflow" "session:
  type: sqlite" 1800
else
    fail_server_startup "Session memory - other workflow" "$OTHER_DIR/log"
fi
kill "$OTHER_PID" 2>/dev/null || true
wait "$OTHER_PID" 2>/dev/null || true
rm -rf "$OTHER_DIR"

BAD_DIR=$(mktemp -d)
write_visits_project "$BAD_DIR" 16395 "session:
  ttl: one week"
if BAD_OUT=$("$KDEPS_BIN" validate "$BAD_DIR/workflow.yaml" 2>&1); then
    test_failed "Session memory - validate refuses a bad ttl" "$BAD_OUT"
elif echo "$BAD_OUT" | grep -q "session.ttl"; then
    test_passed "Session memory - validate refuses a bad ttl"
else
    test_failed "Session memory - validate refuses a bad ttl" "$BAD_OUT"
fi
rm -rf "$BAD_DIR"
