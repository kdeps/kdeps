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

# E2E: an API that keeps its data in SQLite. One row or a 404, a duplicate as a
# 409, and transactions of many requests at the same time.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing an API that stores data..."

TEST_DIR=$(mktemp -d)
STORE_PID=""
trap '[ -n "$STORE_PID" ] && kill "$STORE_PID" 2>/dev/null; rm -rf "$TEST_DIR"' EXIT
mkdir -p "$TEST_DIR/resources"
STORE_PORT=$(python3 -c "import socket; s=socket.socket(); s.bind(('',0)); print(s.getsockname()[1]); s.close()")
python3 - "$(to_native_path "$TEST_DIR/store.db")" <<'PY'
import sqlite3, sys
c = sqlite3.connect(sys.argv[1])
c.executescript("""CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE);
CREATE TABLE stock (n INTEGER); INSERT INTO stock VALUES (100);""")
c.close()
PY

cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: store-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: $STORE_PORT
    routes:
      - {path: /items, methods: [POST]}
      - {path: "/items/:id", methods: [GET]}
      - {path: /take, methods: [POST]}
YAML
cat > "$TEST_DIR/resources/add.yaml" <<'YAML'
actionId: add
validations: {routes: [/items]}
flow:
  onError:
    action: continue
    when: ["error.type == 'CONFLICT'"]
    fallback: {duplicate: true, status: "{{ error.statusCode }}"}
component:
  name: sql
  with:
    connectionName: store
    query: "INSERT INTO items (name) VALUES ($1) RETURNING id"
    params: ["{{ get('name') }}"]
    format: row
YAML
cat > "$TEST_DIR/resources/find.yaml" <<'YAML'
actionId: find
validations: {routes: ["/items/:id"]}
component:
  name: sql
  with:
    connectionName: store
    query: "SELECT * FROM items WHERE id = $1"
    params: ["{{ get('id') }}"]
    format: row
YAML
cat > "$TEST_DIR/resources/item.yaml" <<'YAML'
actionId: item
flow: {requires: [find]}
validations:
  routes: ["/items/:id"]
  check: ["get('find') != nil"]
  error: {code: 404, message: no such item}
apiResponse:
  response: "{{ get('find') }}"
YAML
cat > "$TEST_DIR/resources/take.yaml" <<'YAML'
actionId: take
validations: {routes: [/take]}
component:
  name: sql
  with:
    connectionName: store
    queries:
      - query: "SELECT n FROM stock"
      - query: "UPDATE stock SET n = n - 1 RETURNING n"
YAML
cat > "$TEST_DIR/resources/response.yaml" <<'YAML'
actionId: response
flow: {requires: [add, item, take]}
apiResponse:
  statusCode: "{{ get('add')?.duplicate ? get('add').status : 200 }}"
  response: {add: "{{ get('add') }}", item: "{{ get('item') }}", take: "{{ get('take') }}"}
YAML

(cd "$TEST_DIR" && KDEPS_SQL_CONNECTIONS_STORE_CONNECTION="sqlite://./store.db" \
    exec "$KDEPS_BIN" run . >server.log 2>&1 </dev/null) &
STORE_PID=$!

store_call() { # METHOD PATH [BODY]: the body, then the status
    curl -s --max-time 30 -w ' %{http_code}' -X "$1" "http://127.0.0.1:$STORE_PORT$2" \
        -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -H "Content-Type: application/json" -d "${3:-{\}}" | tr -d '\n'
}

if wait_for_kdeps_port "$STORE_PORT" 30; then
    OUT="$(store_call POST /items '{"name":"pen"}') $(store_call POST /items '{"name":"pen"}')"
    if grep -q '"add":{"id":1}.* 200 .*"duplicate":true.* 409$' <<<"$OUT"; then
        test_passed "SQL store - a duplicate is a CONFLICT that a step can answer"
    else
        test_failed "SQL store - a duplicate is a CONFLICT that a step can answer" "$OUT"
    fi
    OUT="$(store_call GET /items/1) $(store_call GET /items/99)"
    if grep -q '"name":"pen".* 200 .*no such item.* 404$' <<<"$OUT"; then
        test_passed "SQL store - format: row gives one row, or null"
    else
        test_failed "SQL store - format: row gives one row, or null" "$OUT"
    fi
    TAKE_PIDS=()
    for i in $(seq 30); do
        store_call POST /take > "$TEST_DIR/take.$i" &
        TAKE_PIDS+=($!)
    done
    wait "${TAKE_PIDS[@]}"
    OK=$(cat "$TEST_DIR"/take.* | grep -o ' 200' | wc -l | tr -d ' ')
    if [ "$OK" = 30 ]; then
        test_passed "SQL store - 30 transactions at the same time all run"
    else
        test_failed "SQL store - 30 transactions at the same time all run" "$OK of 30: $(tail -5 "$TEST_DIR/server.log")"
    fi
else
    fail_server_startup "SQL store - server" "$TEST_DIR/server.log"
fi
