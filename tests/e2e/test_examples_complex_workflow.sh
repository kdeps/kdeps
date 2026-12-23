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

# E2E test for complex-workflow example

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing Complex Workflow Example..."

WORKFLOW_PATH="$(find_example_dir complex-workflow)/workflow.yaml"
[ ! -f "$WORKFLOW_PATH" ] && { test_skipped "Complex Workflow (workflow not found)"; return 0; }

PORT=$(grep -E "portNum:\s*[0-9]+" "$WORKFLOW_PATH" | head -1 | sed 's/.*portNum:[[:space:]]*\([0-9]*\).*/\1/' || echo "16395")
ENDPOINT="/analyze"

if "$KDEPS_BIN" validate "$WORKFLOW_PATH" &> /dev/null; then
    test_passed "Complex Workflow - Workflow validation"
else
    test_failed "Complex Workflow - Workflow validation" "Validation failed"
    return 0
fi

SERVER_LOG=$(mktemp)
# The workflow writes its report to output/ in the folder it is started from.
COMPLEX_RUN_DIR=$(mktemp -d)
pushd "$COMPLEX_RUN_DIR" >/dev/null || return 0
# 150s, not 30s: one POST /analyze fans out to 4 GitHub API calls plus two
# sequential llama3.2:1b calls (60s timeout each). 30s SIGTERM'd the server
# mid-request and the test saw status 000.
timeout 150 "$KDEPS_BIN" run "$WORKFLOW_PATH" > "$SERVER_LOG" 2>&1 &
SERVER_PID=$!
popd >/dev/null
if ! wait_for_kdeps_port "$PORT" 20; then SERVER_READY=false; else SERVER_READY=true; fi

if [ "$SERVER_READY" = false ]; then
    fail_server_startup "Complex Workflow - Server startup (server did not start)" "$SERVER_LOG"
    kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
    rm -rf "$COMPLEX_RUN_DIR"
    return 0
fi
test_passed "Complex Workflow - Server startup"

if command -v curl &> /dev/null; then
    STATUS=$(curl -s -o /dev/null --max-time 60 -w "%{http_code}" -X POST -H "Content-Type: application/json" \
        -d '{"text":"test input"}' "http://127.0.0.1:$PORT$ENDPOINT" 2>/dev/null || true)
    if [ "$STATUS" = "400" ]; then
        test_passed "Complex Workflow - POST $ENDPOINT without owner and repo is a 400"
    else
        test_failed "Complex Workflow - POST $ENDPOINT without owner and repo is a 400" "status $STATUS"
    fi

    RESP=$(curl -s --max-time 120 -w "\n%{http_code}" -X POST -H "Content-Type: application/json" \
        -d '{"owner":"kdeps","repo":"kdeps"}' "http://127.0.0.1:$PORT$ENDPOINT" 2>/dev/null || echo -e "\n000")
    STATUS=$(echo "$RESP" | tail -n 1)
    if [ "$STATUS" = "200" ] && grep -q '"saved_to":"[^"]*kdeps_kdeps_' <<<"$RESP"; then
        test_passed "Complex Workflow - POST $ENDPOINT saves the report"
    elif [ "$STATUS" = "000" ] || grep -q '"step":"fetch-' <<<"$RESP"; then
        # The GitHub API did not answer: it is rate-limited on shared CI IPs.
        tail -n 20 "$SERVER_LOG" 2>/dev/null
        test_skipped "Complex Workflow - POST $ENDPOINT (no answer from the GitHub API)"
    else
        test_failed "Complex Workflow - POST $ENDPOINT saves the report" "$(head -c 500 <<<"$RESP")"
    fi
fi

kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
rm -rf "$COMPLEX_RUN_DIR"
echo ""
