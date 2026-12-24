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

# E2E tests for native scraper executor

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing native scraper executor..."

# Skip if kdeps binary not available
if [ -z "${KDEPS_BIN:-}" ] || [ ! -x "${KDEPS_BIN}" ]; then
    test_skipped "scraper component - kdeps binary not found"
    return 0 2>/dev/null || exit 0
fi

# Skip if Python not available (used to spin up a test HTTP server)
if ! command -v python3 &>/dev/null; then
    test_skipped "scraper component - python3 not available for test server"
    return 0 2>/dev/null || exit 0
fi

WORK_DIR=$(mktemp -d -t kdeps-scraper-e2e-XXXXXX 2>/dev/null || mktemp -d)
cleanup() { rm -rf "$WORK_DIR"; }
trap cleanup EXIT

# Start a minimal HTTP server on a random port
SERVER_PORT=18741
SERVER_PID=""

start_server() {
    python3 -c "
import http.server, threading, sys
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header('Content-Type', 'text/html')
        self.end_headers()
        self.wfile.write(b'<html><body><p class=\"result\">scraper-ok</p></body></html>')
    def log_message(self, *a): pass
s = http.server.HTTPServer(('127.0.0.1', $SERVER_PORT), H)
s.serve_forever()
" &
    SERVER_PID=$!
    sleep 1
}

stop_server() {
    if [ -n "$SERVER_PID" ]; then
        kill "$SERVER_PID" 2>/dev/null || true
    fi
}

# Test: scraper fetches content from a local HTTP server
test_scraper_plain_text() {
    start_server

    local pkg_dir="$WORK_DIR/scraper-plain"
    mkdir -p "$pkg_dir"

    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: scraper-plain-test
  version: "1.0.0"
  targetActionId: fetch-page
YAML

    mkdir -p "$pkg_dir/resources"
    cat > "$pkg_dir/resources/fetch-page.yaml" <<YAML
actionId: fetch-page
name: Fetch Page
component:
  name: scraper
  with:
    url: "http://127.0.0.1:${SERVER_PORT}/"
apiResponse:
  success: true
  response:
    content: "{{ output('fetch-page').content }}"
YAML

    local result
    if result=$(timeout 30 "$KDEPS_BIN" run "$pkg_dir" 2>&1); then
        if output_grep_fixed "scraper-ok" "$result"; then
            test_passed "scraper component - plain text fetch"
        else
            test_failed "scraper component - plain text fetch (output format mismatch, may need server mode)"
        fi
    else
        test_failed "scraper component - plain text fetch (run failed, may need full server environment)" "${result:-}"
    fi

    stop_server
}

# Test: scraper with CSS selector
test_scraper_css_selector() {
    start_server

    local pkg_dir="$WORK_DIR/scraper-css"
    mkdir -p "$pkg_dir/resources"

    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: scraper-css-test
  version: "1.0.0"
  targetActionId: fetch-with-selector
YAML

    cat > "$pkg_dir/resources/fetch-with-selector.yaml" <<YAML
actionId: fetch-with-selector
name: Fetch With Selector
component:
  name: scraper
  with:
    url: "http://127.0.0.1:${SERVER_PORT}/"
    selector: "p.result"
apiResponse:
  success: true
  response:
    content: "{{ output('fetch-with-selector').content }}"
YAML

    local result
    if result=$(timeout 30 "$KDEPS_BIN" run "$pkg_dir" 2>&1); then
        if output_grep_fixed "scraper-ok" "$result"; then
            test_passed "scraper component - CSS selector"
        else
            test_failed "scraper component - CSS selector (output format mismatch)"
        fi
    else
        test_failed "scraper component - CSS selector (run failed)" "${result:-}"
    fi

    stop_server
}

# Test: the scraper: resource key is gone (the scraper is a component)
test_scraper_key_rejected() {
    local pkg_dir="$WORK_DIR/scraper-key"
    mkdir -p "$pkg_dir/resources"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: scraper-key-test
  version: "1.0.0"
  targetActionId: old
YAML
    cat > "$pkg_dir/resources/old.yaml" <<'YAML'
actionId: old
name: Old
scraper:
  url: "http://127.0.0.1:1/"
YAML
    local result
    if result=$("$KDEPS_BIN" validate "$pkg_dir" 2>&1); then
        test_failed "scraper component - scraper: resource key rejected" "validate passed: $result"
    else
        test_passed "scraper component - scraper: resource key rejected"
    fi
}

test_scraper_plain_text
test_scraper_css_selector
test_scraper_key_rejected
