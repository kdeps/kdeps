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

# E2E: the browser component drives a real browser (Playwright) on a local
# page, and a poll listener on the browser tool watches a page for changes.
# The first run installs playwright and downloads Chromium, so the test runs
# on Linux by default and elsewhere with KDEPS_E2E_BROWSER=1.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR" || exit 1

echo "Testing the browser component and tool..."

if [ "$(uname -s)" != "Linux" ] && [ -z "${KDEPS_E2E_BROWSER:-}" ]; then
    test_skipped "Browser - downloads Chromium; runs on Linux, or set KDEPS_E2E_BROWSER=1"
    return 0 2>/dev/null || exit 0
fi
if ! command -v python3 &> /dev/null || ! command -v uv &> /dev/null; then
    test_skipped "Browser - python3 and uv are required"
    return 0 2>/dev/null || exit 0
fi

# The example components (KDEPS_COMPONENT_DIR) hold an older browser
# example; this test uses the shipped one.
unset KDEPS_COMPONENT_DIR

free_port() {
    python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()'
}

B_DIR=$(mktemp -d)
SITE_PID=""
API_PID=""
WATCH_PID=""
trap 'kill $SITE_PID $API_PID $WATCH_PID 2>/dev/null; rm -rf "$B_DIR"' EXIT

mkdir -p "$B_DIR/site" "$B_DIR/form/resources" "$B_DIR/watch/resources"
cat > "$B_DIR/site/form.html" <<'EOF'
<html><head><title>Form</title></head><body>
<input id="name"><button id="go" onclick="document.getElementById('out').textContent='Hello, '+document.getElementById('name').value">Go</button>
<p id="out">waiting</p><a id="get" href="report.csv" download>Report</a></body></html>
EOF
printf 'id,name\n1,kdeps\n' > "$B_DIR/site/report.csv"
echo '<html><body><p id="price">10 EUR</p></body></html>' > "$B_DIR/site/price.html"
SITE_PORT=$(free_port)
(cd "$B_DIR/site" && exec python3 -m http.server "$SITE_PORT" --bind 127.0.0.1 > /dev/null 2>&1) &
SITE_PID=$!
SITE="http://127.0.0.1:${SITE_PORT}"

# The component fills a field, clicks a button, saves a download, and returns
# the new text.
API_PORT=$(free_port)
cat > "$B_DIR/form/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: browser-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${API_PORT}
    routes:
      - path: /go
        methods: [GET]
  scale:
    min: 1
    max: 1
EOF
cat > "$B_DIR/form/resources/page.yaml" <<EOF
actionId: page
name: Page
component:
  name: browser
  with:
    url: ${SITE}/form.html
    actions:
      - {action: fill, selector: "#name", value: kdeps}
      - {action: click, selector: "#go"}
      - {action: download, selector: "#get", outputFile: "${B_DIR}/report.csv"}
    extract: "#out"
EOF
cat > "$B_DIR/form/resources/reply.yaml" <<'EOF'
actionId: reply
name: Reply
flow:
  requires: [page]
apiResponse:
  success: true
  response:
    title: "{{ get('page').title }}"
    text: "{{ get('page').text }}"
EOF
"$KDEPS_BIN" run "$B_DIR/form/workflow.yaml" > "$B_DIR/form.log" 2>&1 &
API_PID=$!
if wait_for_kdeps_port "$API_PORT" 30 "$API_PID" "$B_DIR/form.log"; then
    RESP=$(curl -s --max-time 600 "http://127.0.0.1:${KDEPS_BOUND_PORT}/go" 2>&1)
    if echo "$RESP" | grep -q '"text":"Hello, kdeps"' && echo "$RESP" | grep -q '"title":"Form"'; then
        test_passed "Browser - the component fills a form, clicks, and returns the page text"
    else
        test_failed "Browser - the component fills a form, clicks, and returns the page text" \
            "resp=$RESP log=$(tail -20 "$B_DIR/form.log")"
    fi
    if grep -q "1,kdeps" "$B_DIR/report.csv" 2>/dev/null; then
        test_passed "Browser - a download step saves the file to outputFile"
    else
        test_failed "Browser - a download step saves the file to outputFile" "resp=$RESP"
    fi
else
    fail_server_startup "Browser - the form workflow failed to start" "$B_DIR/form.log"
fi
kill "$API_PID" 2>/dev/null
wait "$API_PID" 2>/dev/null
API_PID=""

# A poll listener on the browser tool starts one run for each page change.
cat > "$B_DIR/watch/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: browser-watch-e2e
  version: "1.0.0"
  targetActionId: seen
deploy:
  input:
    listen:
      - id: price
        poll:
          tool: browser
          every: 2s
          with:
            url: ${SITE}/price.html
            extract: "#price"
            since: "{{.cursor}}"
          items: changed
          cursor: "{{.item.hash}}"
EOF
cat > "$B_DIR/watch/resources/seen.yaml" <<'EOF'
actionId: seen
name: Seen
apiResponse:
  success: true
  response:
    price: "{{ input('text') }}"
EOF
"$KDEPS_BIN" run "$B_DIR/watch/workflow.yaml" > "$B_DIR/watch.log" 2>&1 &
WATCH_PID=$!
seen() { grep -c '\[listen price\]' "$B_DIR/watch.log" 2>/dev/null; }
for _ in $(seq 1 60); do [ "$(seen)" -ge 1 ] && break; sleep 1; done
sleep 5 # unchanged polls start no run
FIRST=$(seen)
echo '<html><body><p id="price">8 EUR</p></body></html>' > "$B_DIR/site/price.html"
for _ in $(seq 1 30); do [ "$(seen)" -ge 2 ] && break; sleep 1; done
if [ "$FIRST" = "1" ] && grep -q '"price":"10 EUR"' "$B_DIR/watch.log" \
    && grep -q '"price":"8 EUR"' "$B_DIR/watch.log" && [ "$(seen)" = "2" ]; then
    test_passed "Browser - a poll listener starts one run for each page change"
else
    test_failed "Browser - a poll listener starts one run for each page change" \
        "first=$FIRST runs=$(seen) log=$(tail -20 "$B_DIR/watch.log")"
fi
