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

# E2E test for session-auth example

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing Session Auth Example..."

WORKFLOW_PATH="$PROJECT_ROOT/examples/session-auth/workflow.yaml"
[ ! -f "$WORKFLOW_PATH" ] && { test_skipped "Session Auth (workflow not found)"; return 0; }

PORT=$(grep -E "portNum:\s*[0-9]+" "$WORKFLOW_PATH" | head -1 | sed 's/.*portNum:[[:space:]]*\([0-9]*\).*/\1/' || echo "16395")

if "$KDEPS_BIN" validate "$WORKFLOW_PATH" &> /dev/null; then
    test_passed "Session Auth - Workflow validation"
else
    test_failed "Session Auth - Workflow validation" "Validation failed"
    return 0
fi

RESOURCE_COUNT=0
for f in "$PROJECT_ROOT/examples/session-auth/resources/"*.yaml; do
    [ -f "$f" ] && RESOURCE_COUNT=$((RESOURCE_COUNT + 1))
done
[ $RESOURCE_COUNT -gt 0 ] && test_passed "Session Auth - Resource files exist ($RESOURCE_COUNT found)"

SERVER_LOG=$(mktemp)
timeout 60 "$KDEPS_BIN" run "$WORKFLOW_PATH" > "$SERVER_LOG" 2>&1 &
SERVER_PID=$!
if ! wait_for_kdeps_port "$PORT" 20; then SERVER_READY=false; else SERVER_READY=true; fi

if [ "$SERVER_READY" = false ]; then
    fail_server_startup "Session Auth - Server startup (server did not start)" "$SERVER_LOG"
    kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
    return 0
fi
test_passed "Session Auth - Server startup"

if command -v curl &> /dev/null; then
    # Test login endpoint
    RESP=$(curl -s -w "\n%{http_code}" -X POST -H "Content-Type: application/json" \
        -d '{"username":"test","password":"test"}' \
        "http://127.0.0.1:$PORT/api/v1/login" 2>/dev/null || echo -e "\n000")
    STATUS=$(echo "$RESP" | tail -n 1)
    if [ "$STATUS" = "401" ] && grep -q "Invalid credentials" <<<"$RESP"; then
        test_passed "Session Auth - a wrong login is a 401"
    else
        test_failed "Session Auth - a wrong login is a 401" "$(head -c 300 <<<"$RESP")"
    fi

    # The script reads the request in env:, not pasted into the code with
    # {{ }}: the demo login works, and a password that closes the quote and
    # adds Python does not log in.
    COOKIES=$(mktemp)
    RESP=$(curl -s -c "$COOKIES" -X POST -H "Content-Type: application/json" \
        -d '{"username":"admin","password":"secret"}' "http://127.0.0.1:$PORT/api/v1/login" 2>/dev/null)
    if grep -q '"Login successful"' <<<"$RESP"; then
        test_passed "Session Auth - admin/secret logs in"
    else
        test_failed "Session Auth - admin/secret logs in" "$(head -c 300 <<<"$RESP")"
    fi
    RESP=$(curl -s -X POST -H "Content-Type: application/json" \
        -d '{"username":"admin","password":"x\" if 0 else \"secret"}' "http://127.0.0.1:$PORT/api/v1/login" 2>/dev/null)
    if grep -q '"Login successful"' <<<"$RESP"; then
        test_failed "Session Auth - a password with Python in it does not log in" "$(head -c 300 <<<"$RESP")"
    else
        test_passed "Session Auth - a password with Python in it does not log in"
    fi

    # Test session endpoint
    RESP2=$(curl -s -w "\n%{http_code}" -X GET \
        "http://127.0.0.1:$PORT/api/v1/session" 2>/dev/null || echo -e "\n000")
    STATUS2=$(echo "$RESP2" | tail -n 1)
    if [ "$STATUS2" = "401" ]; then
        test_passed "Session Auth - GET /api/v1/session without a login is a 401"
    else
        test_failed "Session Auth - GET /api/v1/session without a login is a 401" "status $STATUS2"
    fi
    RESP2=$(curl -s -b "$COOKIES" "http://127.0.0.1:$PORT/api/v1/session" 2>/dev/null)
    if grep -q '"user_id":"admin"' <<<"$RESP2"; then
        test_passed "Session Auth - GET /api/v1/session with the login cookie"
    else
        test_failed "Session Auth - GET /api/v1/session with the login cookie" "$(head -c 300 <<<"$RESP2")"
    fi

    # A login gets a new session ID, and a logout ends the session.
    RESP3=$(curl -s -i -H "Cookie: kdeps_session_id=planted" -X POST -H "Content-Type: application/json" \
        -d '{"username":"admin","password":"secret"}' "http://127.0.0.1:$PORT/api/v1/login" 2>/dev/null)
    PLANTED=$(curl -s -H "Cookie: kdeps_session_id=planted" "http://127.0.0.1:$PORT/api/v1/session" 2>/dev/null)
    if grep -qi "set-cookie: kdeps_session_id=" <<<"$RESP3" && ! grep -q "kdeps_session_id=planted" <<<"$RESP3" &&
        grep -q "Not logged in" <<<"$PLANTED"; then
        test_passed "Session Auth - a login gets a new session ID"
    else
        test_failed "Session Auth - a login gets a new session ID" "$(head -c 600 <<<"$RESP3 $PLANTED")"
    fi
    curl -s -b "$COOKIES" -X POST "http://127.0.0.1:$PORT/api/v1/logout" > /dev/null 2>&1
    RESP3=$(curl -s -b "$COOKIES" "http://127.0.0.1:$PORT/api/v1/session" 2>/dev/null)
    if grep -q "Not logged in" <<<"$RESP3"; then
        test_passed "Session Auth - a logout ends the session"
    else
        test_failed "Session Auth - a logout ends the session" "$(head -c 300 <<<"$RESP3")"
    fi
    rm -f "$COOKIES"
fi

kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
echo ""
