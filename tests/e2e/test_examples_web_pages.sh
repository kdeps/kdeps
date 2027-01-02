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

# E2E: the web pages of the published examples. The server gives the page, the
# route of its form needs no token, kdeps refuses a form of another website, and
# it listens on this computer only. No two published examples use the same port.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing the web pages of the examples..."

# server_workflow DIR: the workflow with the server, in an agency that of its entry agent.
server_workflow() {
    if [ -f "$1/workflow.yaml" ]; then echo "$1/workflow.yaml"; else grep -l "portNum:" "$1"/agents/*/workflow.yaml; fi
}

WP_PORTS=$(sed -n 's/^[[:space:]]*"\([a-z0-9-]*\)",$/\1/p' "$PROJECT_ROOT/pkg/registry/publish/examples.go" |
    while read -r name; do sed -n 's/^ *portNum: *//p' "$(server_workflow "$PROJECT_ROOT/examples/$name")"; done)
WP_SAME=$(echo "$WP_PORTS" | sort | uniq -d)
if [ -n "$WP_PORTS" ] && [ -z "$WP_SAME" ]; then
    test_passed "Example pages - each published example has its own port"
else
    test_failed "Example pages - each published example has its own port" "used twice: $WP_SAME"
fi

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Example pages - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

WP_DIR=$(mktemp -d)
WP_LOG=$(mktemp)

free_port() {
    python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()'
}

# One server is the web page to summarize and the search engine.
WP_WEB=$(free_port)
python3 - "$WP_WEB" > /dev/null 2>&1 <<'PY' &
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer
class H(BaseHTTPRequestHandler):
    def do_GET(self):
        body = b'<html><body><p>Go is a language.</p><a class="result__a" href="https://example.com/go">Go</a><a class="result__snippet">Go is open source.</a></body></html>'
        self.send_response(200)
        self.send_header("Content-Type", "text/html")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    do_POST = do_GET
HTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
PY
WP_WEB_PID=$!

# check_page NAME ROUTE FIELD VALUE WANT: WANT is in the answer to the form.
# VALUE is a text, or a JSON list.
check_page() {
    local name="$1" route="$2" field="$3" value="$4" want="$5" port pid url out
    [[ "$value" == "["* ]] || value="\"$value\""
    port=$(free_port)
    url="http://127.0.0.1:$port"
    cp -r "$PROJECT_ROOT/examples/$name" "$WP_DIR/$name"
    sed -i.bak "s/portNum: .*/portNum: $port/" "$(server_workflow "$WP_DIR/$name")"
    KDEPS_WEB_SEARCH_URL="http://127.0.0.1:$WP_WEB/" \
        "$KDEPS_BIN" run "$WP_DIR/$name" --dev > "$WP_LOG" 2>&1 &
    pid=$!
    if ! wait_for_kdeps_port "$port" 40 "$pid"; then
        fail_server_startup "Example pages - $name" "$WP_LOG"
        kill "$pid" 2>/dev/null
        return
    fi

    out=$(command curl -s --max-time 20 "$url/" "$url/app.js") # app.js: only chatgpt-clone has one
    if grep -Eq "id=\"$field(-input)?\"" <<< "$out" && grep -q "'$route'" <<< "$out"; then
        test_passed "Example pages - $name serves its page"
    else
        test_failed "Example pages - $name serves its page" "$out"
    fi

    # command curl: the curl of common.sh adds the token.
    out=$(command curl -s -i --max-time 120 -H "Content-Type: application/json" -H "Origin: $url" \
        -d "{\"$field\": $value}" "$url$route" | tr -d '\0\r')
    # Not "echo | grep -q": grep stops at the match, and pipefail then reports
    # the broken pipe of a long answer (a sound) as no match.
    if grep -aq "$want" <<< "$out"; then
        test_passed "Example pages - $name answers its page without a token"
    else
        test_failed "Example pages - $name answers its page without a token" "${out:0:600}"
    fi
    # text/plain: a browser sends it to another website without asking first.
    out=$(command curl -s -i --max-time 120 -H "Content-Type: text/plain" -H "Origin: https://example.com" \
        -d "{\"$field\": $value}" "$url$route" | tr -d '\0\r')
    if grep -aq "^HTTP/1.1 403" <<< "$out" && ! grep -aqi "^access-control-allow-origin" <<< "$out"; then
        test_passed "Example pages - $name refuses other websites"
    else
        test_failed "Example pages - $name refuses other websites" "${out:0:600}"
    fi

    if grep -q "Starting .*server on 127\.0\.0\.1:$port" "$WP_LOG"; then
        test_passed "Example pages - $name listens on this computer only"
    else
        test_failed "Example pages - $name listens on this computer only" "$(grep 'Starting ' "$WP_LOG")"
    fi
    kill "$pid" 2>/dev/null
    wait "$pid" 2>/dev/null
}

# The components of tests/e2e/examples have an older embedding: use the real one.
KDEPS_COMPONENT_DIR="" check_page ask-documents /ask q "What may a hotel cost in Paris?" "travel-policy.pdf"
check_page batch-processing /process items "[]" '"totalItems":0'
check_page chatgpt-clone /api/v1/chat message "Hello" "MOCK REPLY"
check_page codeguard-agency /api/v1/review code "eval(input())" '"fix_first":\["Read the value with a parser'
check_page design-review /api/v1/review doc "Retries: TBD" '"passed":false'
check_page embedding-rag /index text "Go is a compiled language." '"indexed":true'
check_page mcp-tools /chat message "Hello" "MOCK REPLY"
check_page scraper-native /summarize url "http://127.0.0.1:$WP_WEB/" "MOCK REPLY"
check_page search-web-native /search query "What is Go?" "MOCK REPLY"
if command -v espeak-ng &> /dev/null; then
    check_page voice-assistant /api/v1/ask q "What is the capital of France?" "^Content-Type: audio/wav"
else
    test_skipped "Example pages - voice-assistant (espeak-ng not installed)"
fi

kill "$WP_WEB_PID" 2>/dev/null
wait "$WP_WEB_PID" 2>/dev/null
rm -rf "$WP_DIR" "$WP_LOG"
