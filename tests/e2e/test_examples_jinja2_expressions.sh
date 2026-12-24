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

# E2E test for jinja2-expressions example

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing Jinja2 Expressions Example..."

EXAMPLE_DIR="$PROJECT_ROOT/examples/jinja2-expressions"
WORKFLOW_J2="$EXAMPLE_DIR/workflow.yaml.j2"

# The example uses a .j2 template; check at least the template exists
if [ ! -f "$WORKFLOW_J2" ]; then
    test_skipped "Jinja2 Expressions (workflow.yaml.j2 not found)"
    return 0
fi
test_passed "Jinja2 Expressions - Template file exists (workflow.yaml.j2)"

RESOURCE_COUNT=0
for f in "$EXAMPLE_DIR/resources/"*.yaml.j2 "$EXAMPLE_DIR/resources/"*.yaml; do
    [ -f "$f" ] && RESOURCE_COUNT=$((RESOURCE_COUNT + 1))
done
[ $RESOURCE_COUNT -gt 0 ] && test_passed "Jinja2 Expressions - Resource files exist ($RESOURCE_COUNT found)"

# Run kdeps directly against the .j2 workflow: no workflow.yaml is needed.
PORT=16397
SERVER_LOG=$(mktemp)
timeout 60 "$KDEPS_BIN" run "$WORKFLOW_J2" > "$SERVER_LOG" 2>&1 &
SERVER_PID=$!
if ! wait_for_kdeps_port "$PORT" 20; then SERVER_READY=false; else SERVER_READY=true; fi

if [ "$SERVER_READY" = false ]; then
    fail_server_startup "Jinja2 Expressions - Server startup (server did not start)" "$SERVER_LOG"
    kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
    return 0
fi
test_passed "Jinja2 Expressions - Server startup"

if command -v curl &> /dev/null; then
    RESP=$(curl -s -w "\n%{http_code}" -X GET "http://127.0.0.1:$PORT/api/demo" 2>/dev/null || echo -e "\n000")
    STATUS=$(echo "$RESP" | tail -n 1)
    if [ "$STATUS" = "200" ]; then
        test_passed "Jinja2 Expressions - GET /api/demo (200 OK)"
    else
        test_failed "Jinja2 Expressions - GET /api/demo (status $STATUS)"
    fi
fi

kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
if [ -e "$EXAMPLE_DIR/workflow.yaml" ] || [ -e "$EXAMPLE_DIR/resources/response.yaml" ]; then
    test_failed "Jinja2 Expressions - kdeps reads the templates itself" "it wrote a YAML file next to one"
    rm -f "$EXAMPLE_DIR/workflow.yaml" "$EXAMPLE_DIR/resources/response.yaml"
else
    test_passed "Jinja2 Expressions - kdeps reads the templates itself"
fi

echo ""
