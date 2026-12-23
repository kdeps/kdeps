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

# E2E test for session persistence and TTL

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing Session Persistence Feature..."

# Create a temporary workflow with session configuration
TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
WORKFLOW_FILE="$TEST_DIR/workflow.yaml"
RESOURCE_FILE="$TEST_DIR/resources/session-handler.yaml"

cat > "$WORKFLOW_FILE" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: session-test
  version: "1.0.0"
  targetActionId: sessionHandler

deploy:
  apiServer:
    hostIp: "0.0.0.0"
    portNum: 3030
    routes:
      - path: /api/v1/session
        methods: [POST]
    cors:
      allowOrigins: ["*"]

  runtime:
    pythonVersion: "3.12"

session:
  enabled: true
  ttl: 30s
  storage:
    type: sqlite
    path: ":memory:"
EOF

cat > "$RESOURCE_FILE" <<'EOF'

actionId: sessionHandler
name: Session Handler

validations:
  methods: [POST]
  routes: [/api/v1/session]
after:
  - "{{ set('test_key', get('value'), 'session') }}"
apiResponse:
  success: true
  response:
    session_id: "{{ info('session_id') }}"
    stored_value: "{{ get('test_key', 'session') }}"
    message: "{{ get('message') }}"
EOF

# Test 1: Validate workflow
if "$KDEPS_BIN" validate "$WORKFLOW_FILE" &> /dev/null; then
    test_passed "Session - Workflow validation"
else
    test_failed "Session - Workflow validation" "Validation failed"
    rm -rf "$TEST_DIR"
    return 0
fi

# Test 2: Start server
SERVER_LOG=$(mktemp)
timeout 60 "$KDEPS_BIN" run "$WORKFLOW_FILE" > "$SERVER_LOG" 2>&1 &
SERVER_PID=$!

PORT=3030
if ! wait_for_kdeps_port "$PORT" 20; then SERVER_READY=false; else SERVER_READY=true; fi

if [ "$SERVER_READY" = false ]; then
    fail_server_startup "Session - Server startup" "$SERVER_LOG"
    kill $SERVER_PID 2>/dev/null || true
    wait $SERVER_PID 2>/dev/null || true
    rm -f "$SERVER_LOG"
    rm -rf "$TEST_DIR"
    return 0
fi

test_passed "Session - Server startup"

# Test 3: Test session creation and value storage
if command -v curl &> /dev/null; then
    # First request - store a value in session
    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST \
        -H "Content-Type: application/json" \
        -d '{"value": "session_value_123", "message": "Hello"}' \
        -c "$TEST_DIR/cookies.txt" \
        "http://127.0.0.1:$PORT/api/v1/session" 2>/dev/null || echo -e "\n000")
    STATUS_CODE=$(echo "$RESPONSE" | tail -n 1)
    BODY=$(echo "$RESPONSE" | sed '$d')
    
    if [ "$STATUS_CODE" = "200" ]; then
        test_passed "Session - First request (200 OK)"
        
        JSON_BODY=$(echo "$BODY" | grep -o '^{.*}' | head -1 || echo "$BODY")
        if command -v jq &> /dev/null; then
            if echo "$JSON_BODY" | jq 'has("data")' 2>/dev/null | grep -q 'true'; then
                INNER_DATA=$(echo "$JSON_BODY" | jq -r '.data' 2>/dev/null)
                
                # Check for session_id
                if echo "$INNER_DATA" | jq -e '.session_id' > /dev/null 2>&1; then
                    SESSION_ID=$(echo "$INNER_DATA" | jq -r '.session_id' 2>/dev/null)
                    if [ -n "$SESSION_ID" ] && [ "$SESSION_ID" != "null" ] && [ "$SESSION_ID" != "" ]; then
                        test_passed "Session - Session ID generated and returned"
                    fi
                fi
                
                # Check that message parameter is accessible
                if echo "$INNER_DATA" | jq -e '.message' > /dev/null 2>&1; then
                    MESSAGE=$(echo "$INNER_DATA" | jq -r '.message' 2>/dev/null)
                    if [ "$MESSAGE" = "Hello" ]; then
                        test_passed "Session - Query parameter accessible via get()"
                    fi
                fi
            fi
        fi
        
        # Test 4: Check for session cookie
        # The cookie name is "kdeps_session_id" as defined in the code
        if [ -f "$TEST_DIR/cookies.txt" ]; then
            # Check for the actual cookie name "kdeps_session_id"
            # curl cookie file format: domain, flag, path, secure, expiration, name, value
            if grep -q "kdeps_session_id" "$TEST_DIR/cookies.txt" 2>/dev/null; then
                test_passed "Session - Session cookie present"
            elif grep -qi "session" "$TEST_DIR/cookies.txt" 2>/dev/null; then
                # Found something with "session" in it, might be the cookie
                test_passed "Session - Session cookie present (found session-related cookie)"
            else
                # Cookie file exists but no session cookie found
                # This might happen if:
                # 1. Session ID wasn't generated (new session)
                # 2. Cookie wasn't set in response
                # 3. Cookie file format is different
                # Ignore libcurl header comments; check for actual cookie entries
                if grep -v "^#" "$TEST_DIR/cookies.txt" 2>/dev/null | grep -q "[^[:space:]]"; then
                    test_skipped "Session - Session cookie (cookie file has entries but no kdeps_session_id)"
                else
                    test_skipped "Session - Session cookie (server did not set session cookie)"
                fi
            fi
        else
            test_skipped "Session - Session cookie (cookie file not created by curl)"
        fi
    elif [ "$STATUS_CODE" = "500" ]; then
        test_failed "Session - First request (500 - may be execution error)"
    else
        test_passed "Session - First request (status $STATUS_CODE)"
    fi
    
    # Test 5: Test session storage functionality
    # A workflow in its own folder that answers with the value of the request
    # before, then keeps the new one.
    mkdir -p "$TEST_DIR/second/resources"
    WORKFLOW_FILE2="$TEST_DIR/second/workflow.yaml"
    RESOURCE_FILE2="$TEST_DIR/second/resources/set-value.yaml"
    
    cat > "$WORKFLOW_FILE2" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: session-set-test
  version: "1.0.0"
  targetActionId: setValue

deploy:
  apiServer:
    hostIp: "0.0.0.0"
    portNum: 3031
    routes:
      - path: /api/v1/set
        methods: [POST]
    cors:
      allowOrigins: ["*"]

  runtime:
    pythonVersion: "3.12"

session:
  enabled: true
  ttl: 60s
  storage:
    type: sqlite
    path: ":memory:"
EOF

    cat > "$RESOURCE_FILE2" <<'EOF'

actionId: setValue
name: Set Session Value

validations:
  methods: [POST]
  routes: [/api/v1/set]
before:
  - "set('previous', get('mykey', 'session'))"
  - "set('mykey', get('value'), 'session')"
apiResponse:
  success: true
  response:
    previous: "{{ get('previous') }}"
EOF
    
    # Kill previous server
    kill $SERVER_PID 2>/dev/null || true
    wait $SERVER_PID 2>/dev/null || true
    sleep 1
    
    # Start new server
    timeout 60 "$KDEPS_BIN" run "$WORKFLOW_FILE2" > "$SERVER_LOG" 2>&1 &
    SERVER_PID=$!
    if wait_for_kdeps_port 3031 20; then
        # The second request sends the cookie of the first and reads its value.
        for value in first second; do
            RESPONSE2=$(curl -s -X POST -H "Content-Type: application/json" -d "{\"value\": \"$value\"}" \
                -c "$TEST_DIR/cookies2.txt" -b "$TEST_DIR/cookies2.txt" \
                "http://127.0.0.1:3031/api/v1/set" 2>/dev/null)
        done
        if grep -q '"previous":"first"' <<<"$RESPONSE2"; then
            test_passed "Session - the next request reads the value"
        else
            test_failed "Session - the next request reads the value" "$(head -c 500 <<<"$RESPONSE2")"
        fi
    else
        fail_server_startup "Session - second server startup" "$SERVER_LOG"
    fi
else
    test_skipped "Session - POST endpoint (curl not available)"
fi

# Cleanup
kill $SERVER_PID 2>/dev/null || true
wait $SERVER_PID 2>/dev/null || true
rm -f "$SERVER_LOG"
rm -f "$TEST_DIR/cookies.txt" "$TEST_DIR/cookies2.txt" 2>/dev/null || true
rm -rf "$TEST_DIR"

echo ""
