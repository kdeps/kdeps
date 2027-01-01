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

# E2E test for tools example

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing Tools Example..."

WORKFLOW_PATH="$PROJECT_ROOT/examples/tools/workflow.yaml"
[ ! -f "$WORKFLOW_PATH" ] && { test_skipped "Tools (workflow not found)"; return 0; }

PORT=$(grep -E "portNum:\s*[0-9]+" "$WORKFLOW_PATH" | head -1 | sed 's/.*portNum:[[:space:]]*\([0-9]*\).*/\1/' || echo "16395")

if "$KDEPS_BIN" validate "$WORKFLOW_PATH" &> /dev/null; then
    test_passed "Tools - Workflow validation"
else
    test_failed "Tools - Workflow validation" "Validation failed"
    return 0
fi

RESOURCE_COUNT=0
for f in "$PROJECT_ROOT/examples/tools/resources/"*.yaml; do
    [ -f "$f" ] && RESOURCE_COUNT=$((RESOURCE_COUNT + 1))
done
[ $RESOURCE_COUNT -gt 0 ] && test_passed "Tools - Resource files exist ($RESOURCE_COUNT found)"

# The mock LLM stands in for the model, so the tool call is the same each time.
TOOLS_DIR=$(mktemp -d)
cp -r "$PROJECT_ROOT/examples/tools/." "$TOOLS_DIR/"
sed -i.bak 's/name: ministral3 .*$/name: fake/' "$TOOLS_DIR/resources/llm-with-tools.yaml"
rm -f "$TOOLS_DIR/resources/"*.bak
SERVER_LOG=$(mktemp)
# The example uses the calculator component that kdeps ships, not the one of the tests.
env -u KDEPS_COMPONENT_DIR timeout 120 "$KDEPS_BIN" run "$TOOLS_DIR" > "$SERVER_LOG" 2>&1 &
SERVER_PID=$!

tools_stop() {
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
    rm -rf "$SERVER_LOG" "$TOOLS_DIR"
}

if ! wait_for_kdeps_port "$PORT" 20; then
    fail_server_startup "Tools - Server startup (server did not start)" "$SERVER_LOG"
    tools_stop
    return 0
fi
test_passed "Tools - Server startup"

# tools_ask NAME PROMPT WANT asks the example and expects 200 with WANT in the answer.
tools_ask() {
    local resp
    resp=$(curl -s --max-time 60 -w '\n%{http_code}' -X POST -H "Content-Type: application/json" \
        -d "$(printf '{"q": "%s"}' "$2")" "http://127.0.0.1:$PORT/api/v1/tools" 2>/dev/null || true)
    if [ "${resp##*$'\n'}" = 200 ] && [[ "$resp" == *"$3"* ]]; then
        test_passed "Tools - $1"
    else
        test_failed "Tools - $1" "$resp"
        tail -n 20 "$SERVER_LOG" 2>/dev/null || true
    fi
}

tools_ask "the answer of the model is in the response" 'hello' '"tools_available":true'
tools_ask "calculate runs calcTool" \
    'CALLJSON calculate {\"expression\": \"sqrt(144)\"}' '12.0'
tools_ask "search_database runs dbSearchTool" \
    'CALLJSON search_database {\"query\": \"widgets\", \"category\": \"blue\"}' 'widgets'

tools_stop
echo ""
