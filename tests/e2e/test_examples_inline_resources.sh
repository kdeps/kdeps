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

# E2E test for inline-resources example

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing Inline Resources Example..."

_INLINE_DIR="$(find_example_dir inline-resources)"
WORKFLOW_PATH="$_INLINE_DIR/workflow.yaml"
[ ! -f "$WORKFLOW_PATH" ] && { test_skipped "Inline Resources (workflow not found)"; return 0; }

PORT=$(grep -E "portNum:\s*[0-9]+" "$WORKFLOW_PATH" | head -1 | sed 's/.*portNum:[[:space:]]*\([0-9]*\).*/\1/' || echo "16395")
ENDPOINT="/api/v1/process"

INLINE_DB_DIR=$(mktemp -d)
INLINE_DB="$(to_native_path "$INLINE_DB_DIR")/results.db"
export KDEPS_SQL_CONNECTIONS_RESULTS_CONNECTION="sqlite://$INLINE_DB"

if "$KDEPS_BIN" validate "$WORKFLOW_PATH" &> /dev/null; then
    test_passed "Inline Resources - Workflow validation"
else
    test_failed "Inline Resources - Workflow validation" "Validation failed"
    return 0
fi

RESOURCE_COUNT=0
for f in "$_INLINE_DIR/resources/"*.yaml; do
    [ -f "$f" ] && RESOURCE_COUNT=$((RESOURCE_COUNT + 1))
done
[ $RESOURCE_COUNT -gt 0 ] && test_passed "Inline Resources - Resource files exist ($RESOURCE_COUNT found)" || \
    test_skipped "Inline Resources - No separate resource files (may be inline)"

SERVER_LOG=$(mktemp)
timeout 90 "$KDEPS_BIN" run "$WORKFLOW_PATH" > "$SERVER_LOG" 2>&1 &
SERVER_PID=$!
if ! wait_for_kdeps_port "$PORT" 20; then SERVER_READY=false; else SERVER_READY=true; fi

if [ "$SERVER_READY" = false ]; then
    fail_server_startup "Inline Resources - Server startup (server did not start)" "$SERVER_LOG"
    kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
    return 0
fi
test_passed "Inline Resources - Server startup"

if command -v curl &> /dev/null; then
    RESP=$(curl -s --max-time 60 -w "\n%{http_code}" -X POST -H "Content-Type: application/json" \
        -d '{"data":"test"}' "http://127.0.0.1:$PORT$ENDPOINT" 2>/dev/null || echo -e "\n000")
    STATUS=$(echo "$RESP" | tail -n 1)
    if [ "$STATUS" = "200" ] && grep -q "Data processed with inline resources" <<<"$RESP"; then
        test_passed "Inline Resources - POST $ENDPOINT runs the before, main and after steps"
    else
        test_failed "Inline Resources - POST $ENDPOINT (status $STATUS)" "$(head -c 500 <<<"$RESP")"
        tail -n 20 "$SERVER_LOG"
    fi
    ROWS=$(python3 -c "import sqlite3, sys; print(sqlite3.connect(sys.argv[1]).execute('select data from results').fetchall())" "$INLINE_DB" 2>&1)
    if grep -q "'test'" <<<"$ROWS"; then
        test_passed "Inline Resources - the after: step stored the input"
    else
        test_failed "Inline Resources - the after: step stored the input" "$ROWS"
    fi
fi

kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
unset KDEPS_SQL_CONNECTIONS_RESULTS_CONNECTION
rm -rf "$INLINE_DB_DIR"
echo ""
