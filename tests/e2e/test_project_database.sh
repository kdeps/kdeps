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

# E2E: a database that belongs to the project (databases: in workflow.yaml).
# kdeps makes it, keeps the data over a restart, and runs new setup files.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing a database of the project..."

TEST_DIR=$(mktemp -d)
DB_PID=""
trap '[ -n "$DB_PID" ] && kill "$DB_PID" 2>/dev/null; rm -rf "$TEST_DIR"' EXIT
mkdir -p "$TEST_DIR/shop/resources" "$TEST_DIR/shop/db" "$TEST_DIR/elsewhere"
DB_PORT=$(python3 -c "import socket; s=socket.socket(); s.bind(('',0)); print(s.getsockname()[1]); s.close()")

cat > "$TEST_DIR/shop/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: shop-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: $DB_PORT
    routes:
      - {path: /orders, methods: [POST]}
databases:
  main:
    setup: db/
evals:
  - name: the first order has number 1
    request: {method: POST, path: /orders, body: {item: pen}}
    assert: {status: 200, body: {contains: '"id":1'}}
YAML
cat > "$TEST_DIR/shop/db/001-orders.sql" <<'SQL'
CREATE TABLE orders (id INTEGER PRIMARY KEY, item TEXT NOT NULL, quantity INTEGER NOT NULL);
SQL
cat > "$TEST_DIR/shop/resources/add.yaml" <<'YAML'
actionId: add
component:
  name: sql
  with:
    connectionName: main
    query: "INSERT INTO orders (item, quantity) VALUES ($1, $2) RETURNING *"
    params: ["{{ get('item') }}", "{{ get('quantity', 1) }}"]
    format: row
YAML
cat > "$TEST_DIR/shop/resources/response.yaml" <<'YAML'
actionId: response
flow: {requires: [add]}
apiResponse:
  response: "{{ get('add') }}"
YAML

db_start() { # FOLDER WHAT: runs WHAT from FOLDER
    (cd "$1" && exec "$KDEPS_BIN" run "$2" >"$TEST_DIR/server.log" 2>&1 </dev/null) &
    DB_PID=$!
    wait_for_kdeps_port "$DB_PORT" 30
}

db_stop() {
    kill "$DB_PID" 2>/dev/null
    wait "$DB_PID" 2>/dev/null
    DB_PID=""
}

db_order() { # ITEM
    curl -s --max-time 30 -X POST "http://127.0.0.1:$DB_PORT/orders" -H "Content-Type: application/json" \
        -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -d "{\"item\":\"$1\"}"
}

OUT="$(cd "$TEST_DIR/shop" && "$KDEPS_BIN" validate 2>&1 && "$KDEPS_BIN" test 2>&1)"
if [ $? -eq 0 ] && grep -q "1 passed, 0 failed" <<<"$OUT" && [ ! -e "$TEST_DIR/shop/data" ]; then
    test_passed "Project database - validate and test need no database and leave none"
else
    test_failed "Project database - validate and test need no database and leave none" "$OUT"
fi

if db_start "$TEST_DIR/shop" .; then
    OUT="$(db_order pen)"
    db_stop
    # A new setup file runs at the next start, and the data stays. The folder
    # where kdeps starts makes no difference.
    echo "ALTER TABLE orders ADD COLUMN note TEXT DEFAULT 'none';" > "$TEST_DIR/shop/db/002-note.sql"
    db_start "$TEST_DIR/elsewhere" ../shop
    OUT="$OUT $(db_order ink)"
    db_stop
    if grep -q '"id":1.*"id":2,"item":"ink","note":"none"' <<<"$OUT" && [ -f "$TEST_DIR/shop/data/main.db" ]; then
        test_passed "Project database - keeps the data over a restart and runs a new setup file"
    else
        test_failed "Project database - keeps the data over a restart and runs a new setup file" \
            "$OUT $(tail -5 "$TEST_DIR/server.log")"
    fi
else
    fail_server_startup "Project database - server" "$TEST_DIR/server.log"
fi

if (cd "$TEST_DIR" && "$KDEPS_BIN" build --to package shop --output elsewhere >package.log 2>&1) &&
    PKG="$(cd "$TEST_DIR/elsewhere" && ls *.kdeps)" && db_start "$TEST_DIR/elsewhere" "$PKG"; then
    OUT="$(db_order cup)"
    db_stop
    if grep -q '"id":1' <<<"$OUT" && [ -f "$TEST_DIR/elsewhere/data/main.db" ] &&
        grep -q "Left out" "$TEST_DIR/package.log" && grep -q "/app/data" "$TEST_DIR/elsewhere/docker-compose.yml"; then
        test_passed "Project database - a package has no data and keeps its own in the working directory"
    else
        test_failed "Project database - a package has no data and keeps its own in the working directory" \
            "$OUT $(tail -5 "$TEST_DIR/server.log")"
    fi
else
    test_failed "Project database - a package has no data and keeps its own in the working directory" \
        "$(cat "$TEST_DIR/package.log" "$TEST_DIR/server.log" 2>/dev/null)"
fi
