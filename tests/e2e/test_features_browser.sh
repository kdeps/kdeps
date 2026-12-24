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

# Single runs of the component: what a step does, and what an error says.
cat > "$B_DIR/site/shop.html" <<'EOF'
<html><head><title>Shop</title></head><body>
<a id="tab" href="price.html" target="_blank">Price</a><input type="password" id="pw">
<button id="del" onclick="document.title = confirm('Delete?') ? 'deleted' : 'kept'">Delete</button>
<button class="twin">One</button><button class="twin">Two</button><button id="gone" style="display:none">x</button>
</body></html>
EOF
mkdir -p "$B_DIR/one"
# expect NAME TEXT WITH: a run of the component with WITH prints TEXT.
expect() {
    local out
    printf '%s\n' 'apiVersion: kdeps.io/v1' 'kind: Workflow' \
        'metadata: {name: browser-one, version: "1.0.0", targetActionId: page}' 'resources:' \
        '  - actionId: page' '    component:' '      name: browser' "      with: $3" > "$B_DIR/one/workflow.yaml"
    out=$(timeout 120 "$KDEPS_BIN" run "$B_DIR/one/workflow.yaml" 2>&1 | tr -s ' \n' ' ')
    if [[ "$out" == *"$2"* ]]; then
        test_passed "Browser - $1"
    else
        test_failed "Browser - $1" "want: $2 got: ${out: -600}"
    fi
}
SHOP="url: ${SITE}/shop.html, timeout: 2s"
expect "a missing page has status 404" '"status": 404' "{url: ${SITE}/nothing.html}"
expect "a tab step goes to the tab that a click opened" '"text": "10 EUR"' \
    "{$SHOP, extract: '#price', actions: [{action: click, selector: '#tab'}, {action: tab, value: last}]}"
expect "acceptDialogs presses OK" '"title": "deleted"' \
    "{$SHOP, acceptDialogs: true, actions: [{action: click, selector: '#del'}]}"
expect "a dialog is dismissed and shown in the output" '"message": "Delete?"' \
    "{$SHOP, actions: [{action: click, selector: '#del'}]}"
expect "a password is not in the output" '"value": "********"' \
    "{$SHOP, actions: [{action: fill, selector: '#pw', value: hunter2}]}"
expect "an error names a missing element" "no element matches '#nope' after 2s" \
    "{$SHOP, actions: [{action: click, selector: '#nope'}]}"
expect "an error names a hidden element" "element is not visible" \
    "{$SHOP, actions: [{action: click, selector: '#gone'}]}"
expect "an error counts the elements that match" "2 elements match '.twin'" \
    "{$SHOP, actions: [{action: click, selector: .twin}]}"
expect "a wrong step field is an error" "screenshot does not take 'file'" \
    "{$SHOP, actions: [{action: screenshot, file: a.png}]}"
expect "a wrong engine is an error" "engine: 'safari' is not one of" "{$SHOP, engine: safari}"
expect "a wrong timeout is an error" "timeout: 'soon' is not a duration" "{url: ${SITE}/shop.html, timeout: soon}"
expect "a call with no page is an error" "browser: url is required" "{}"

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
