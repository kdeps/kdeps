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

# E2E: what a newcomer is told when a run fails: a mistyped name, an agent that
# is not installed, broken YAML, and a model download that stops halfway.

# Starts servers on port 16395, the default of kdeps (e2e.sh reads this line).
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo ""
echo "Testing error messages..."

KDEPS_BIN="${KDEPS_BIN:-kdeps}"
WORK=$(mktemp -d)
SERVER_PID=""
trap '[ -n "$SERVER_PID" ] && kill "$SERVER_PID" 2>/dev/null; rm -rf "$WORK"' EXIT
cd "$WORK" || exit 1

# says NAME TEXT COMMAND...: the output of COMMAND has TEXT.
says() {
    local name="$1" text="$2" output
    shift 2
    output=$("$@" 2>&1 </dev/null) || true
    if output_grep_fixed "$text" "$output"; then
        test_passed "error messages - $name"
    else
        test_failed "error messages - $name" "want: $text; got: $output"
    fi
}

"$KDEPS_BIN" new my-agent >/dev/null 2>&1

says "mistyped project folder" 'did you mean "my-agent"?' "$KDEPS_BIN" run my-agnt
says "mistyped workflow file" 'did you mean "my-agent/workflow.yaml"?' "$KDEPS_BIN" run my-agent/workflw.yaml
says "agent that is not installed" "kdeps install chatgpt-clone" "$KDEPS_BIN" run chatgpt-clone

cp -r my-agent broken
printf '\tfoo: bar\n' >> broken/resources/llm.yaml
says "tab in a YAML file" "the line starts with a tab; indent with spaces" "$KDEPS_BIN" validate broken

if command -v python3 >/dev/null 2>&1; then
    cat > server.py <<'PY'
import http.server

class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        self.send_response(200)
        self.send_header("Content-Length", "1000000")
        self.end_headers()
        self.wfile.write(b"x" * 1000)

server = http.server.HTTPServer(("127.0.0.1", 0), Handler)
with open("port", "w") as f:
    f.write(str(server.server_port))
server.serve_forever()
PY
    python3 server.py & SERVER_PID=$!
    for _ in $(seq 50); do [ -s port ] && break; sleep 0.1; done
    cp -r my-agent dropped
    sed "s#name: pybot#name: http://127.0.0.1:$(cat port)/big.llamafile#" my-agent/resources/llm.yaml > dropped/resources/llm.yaml
    env -u KDEPS_LLM_OVERRIDE_URL KDEPS_ARIA2C_FLAGS="--max-tries=1" KDEPS_MODELS_DIR="$WORK/models" \
        "$KDEPS_BIN" run dropped --dev > run.log 2>&1 </dev/null & RUN_PID=$!
    for _ in $(seq 150); do grep -q "did not start" run.log && break; sleep 0.2; done
    sleep 0.5
    kill "$RUN_PID" 2>/dev/null; wait "$RUN_PID" 2>/dev/null
    says "model download that stops" "Run again: the download starts from the beginning" cat run.log
else
    test_skipped "error messages - model download that stops (no python3)"
fi
