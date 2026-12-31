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

# E2E test for batch-processing example

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing Batch Processing Example..."

_BATCH_DIR="$(find_example_dir batch-processing)"
WORKFLOW_PATH="$_BATCH_DIR/workflow.yaml"
[ ! -f "$WORKFLOW_PATH" ] && { test_skipped "Batch Processing (workflow not found)"; return 0; }

# The example calls api.github.com. Run a copy that calls a local server, so
# the test can check the answer.
_GH_PORT=$(python3 -c "import socket; s=socket.socket(); s.bind(('127.0.0.1',0)); print(s.getsockname()[1])")
_BATCH_TMP=$(mktemp -d)
cat > "$_BATCH_TMP/github.py" <<'EOF'
import http.server, json, sys
class Repo(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        org, repo = self.path.split("/")[2:4]
        body = json.dumps({"name": repo, "stargazers_count": len(org)}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *args):
        pass
http.server.ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), Repo).serve_forever()
EOF
python3 "$_BATCH_TMP/github.py" "$_GH_PORT" >/dev/null 2>&1 &
_GH_PID=$!
sed "s#https://api.github.com#http://127.0.0.1:$_GH_PORT#" "$WORKFLOW_PATH" > "$_BATCH_TMP/workflow.yaml"
cp -r "$_BATCH_DIR/public" "$_BATCH_TMP/"

PORT=$(grep -E "portNum:\s*[0-9]+" "$WORKFLOW_PATH" | head -1 | sed 's/.*portNum:[[:space:]]*\([0-9]*\).*/\1/' || echo "16395")
ENDPOINT="/process"

if "$KDEPS_BIN" validate "$WORKFLOW_PATH" &> /dev/null; then
    test_passed "Batch Processing - Workflow validation"
else
    test_failed "Batch Processing - Workflow validation" "Validation failed"
    return 0
fi

[ -f "$_BATCH_DIR/test-request.json" ] && \
    test_passed "Batch Processing - Test request file exists"

SERVER_LOG=$(mktemp)
timeout 60 "$KDEPS_BIN" run "$_BATCH_TMP/workflow.yaml" > "$SERVER_LOG" 2>&1 &
SERVER_PID=$!
if ! wait_for_kdeps_port "$PORT" 20; then SERVER_READY=false; else SERVER_READY=true; fi

if [ "$SERVER_READY" = false ]; then
    fail_server_startup "Batch Processing - Server startup (server did not start)" "$SERVER_LOG"
    kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
    kill $_GH_PID 2>/dev/null || true; rm -rf "$_BATCH_TMP"
    return 0
fi
test_passed "Batch Processing - Server startup"

RESP=$(curl -s -X POST -H "Content-Type: application/json" \
    -d '{"items":[{"org":"golang","repo":"go"},{"org":"rust-lang","repo":"rust"}]}' \
    "http://127.0.0.1:$PORT$ENDPOINT" 2>/dev/null)
if output_grep_fixed '"results":["go has 6 stars","rust has 9 stars"]' "$RESP" && output_grep_fixed '"totalItems":2' "$RESP"; then
    test_passed "Batch Processing - one result for each item of the request"
else
    test_failed "Batch Processing - one result for each item of the request" "$RESP"
fi

RESP=$(curl -s -X POST -H "Content-Type: application/json" -d '{}' "http://127.0.0.1:$PORT$ENDPOINT" 2>/dev/null)
if output_grep_fixed '"results":[]' "$RESP" && output_grep_fixed '"totalItems":0' "$RESP"; then
    test_passed "Batch Processing - a request with no list has no results"
else
    test_failed "Batch Processing - a request with no list has no results" "$RESP"
fi

kill $SERVER_PID 2>/dev/null || true; wait $SERVER_PID 2>/dev/null || true; rm -f "$SERVER_LOG"
kill $_GH_PID 2>/dev/null || true; rm -rf "$_BATCH_TMP"
echo ""
