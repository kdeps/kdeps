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

# E2E: browser_session opens a long-lived Chromium with a CDP URL and a live
# view, the browser component drives its window, and close stops it and
# writes the MP4 replay. The
# first run installs playwright and downloads Chromium, so the test runs on
# Linux by default and elsewhere with KDEPS_E2E_BROWSER=1.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR" || exit 1

echo "Testing the browser_session component and tool..."

if [ "$(uname -s)" != "Linux" ] && [ -z "${KDEPS_E2E_BROWSER:-}" ]; then
    test_skipped "Browser session - downloads Chromium; runs on Linux, or set KDEPS_E2E_BROWSER=1"
    return 0 2>/dev/null || exit 0
fi
if ! command -v python3 &> /dev/null || ! command -v uv &> /dev/null; then
    test_skipped "Browser session - python3 and uv are required"
    return 0 2>/dev/null || exit 0
fi

unset KDEPS_COMPONENT_DIR

free_port() {
    python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()'
}

BS_DIR=$(mktemp -d)
SITE_PID=""
API_PID=""
CDP=""
cleanup() {
    [ -n "$CDP" ] && curl -s --max-time 5 "$CDP/kdeps/close" > /dev/null 2>&1
    kill $SITE_PID $API_PID 2>/dev/null
    rm -rf "$BS_DIR"
}
trap cleanup EXIT

mkdir -p "$BS_DIR/site" "$BS_DIR/open/resources" "$BS_DIR/close/resources"
cat > "$BS_DIR/site/form.html" <<'EOF'
<html><head><title>Form</title></head><body>
<input id="name"><button id="go" onclick="document.getElementById('out').textContent='Hello, '+document.getElementById('name').value">Go</button>
<p id="out">waiting</p></body></html>
EOF
SITE_PORT=$(free_port)
(cd "$BS_DIR/site" && exec python3 -m http.server "$SITE_PORT" --bind 127.0.0.1 > /dev/null 2>&1) &
SITE_PID=$!
SITE="http://127.0.0.1:${SITE_PORT}"

# One run opens the session and drives its window with the browser component.
API_PORT=$(free_port)
cat > "$BS_DIR/open/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: browser-session-e2e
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
cat > "$BS_DIR/open/resources/session.yaml" <<'EOF'
actionId: session
name: Session
component:
  name: browser_session
  with:
    sessionId: e2e
    record: true
    idleTimeout: 2m
EOF
cat > "$BS_DIR/open/resources/page.yaml" <<EOF
actionId: page
name: Page
flow:
  requires: [session]
component:
  name: browser
  with:
    sessionId: e2e
    url: ${SITE}/form.html
    actions:
      - {action: fill, selector: "#name", value: kdeps}
      - {action: click, selector: "#go"}
    extract: "#out"
EOF
cat > "$BS_DIR/open/resources/reply.yaml" <<'EOF'
actionId: reply
name: Reply
flow:
  requires: [page]
apiResponse:
  success: true
  response:
    cdpUrl: "{{ get('session').cdpUrl }}"
    liveViewUrl: "{{ get('session').liveViewUrl }}"
    text: "{{ get('page').text }}"
EOF
"$KDEPS_BIN" run "$BS_DIR/open/workflow.yaml" > "$BS_DIR/open.log" 2>&1 &
API_PID=$!
if wait_for_kdeps_port "$API_PORT" 30 "$API_PID" "$BS_DIR/open.log"; then
    RESP=$(curl -s --max-time 600 "http://127.0.0.1:${KDEPS_BOUND_PORT}/go" 2>&1)
    CDP=$(echo "$RESP" | grep -o '"cdpUrl":"[^"]*"' | head -1 | cut -d'"' -f4)
    if [ -n "$CDP" ] && echo "$RESP" | grep -q '"text":"Hello, kdeps"'; then
        test_passed "Browser session - the browser component drives the open session"
    else
        test_failed "Browser session - the browser component drives the open session" \
            "resp=$RESP log=$(tail -20 "$BS_DIR/open.log")"
    fi
else
    fail_server_startup "Browser session - the open workflow failed to start" "$BS_DIR/open.log"
fi
kill "$API_PID" 2>/dev/null
wait "$API_PID" 2>/dev/null
API_PID=""

# The session outlives the run: its CDP URL still shows the page, and the
# live view page streams the screen.
if [ -n "$CDP" ]; then
    LIST=$(curl -s --max-time 10 "$CDP/json/list")
    if echo "$LIST" | grep -q "${SITE}/form.html" && echo "$LIST" | grep -q "ws://${CDP#http://}/devtools/page/"; then
        test_passed "Browser session - the CDP URL outlives the run and proxies the page targets"
    else
        test_failed "Browser session - the CDP URL outlives the run and proxies the page targets" "list=$LIST"
    fi
    if curl -s --max-time 10 "$CDP/" | grep -q "Page.startScreencast"; then
        test_passed "Browser session - the live view page streams the screen"
    else
        test_failed "Browser session - the live view page streams the screen" "no screencast page at $CDP/"
    fi
fi

# A second workflow closes the session.
CLOSE_PORT=$(free_port)
cat > "$BS_DIR/close/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: browser-session-close-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${CLOSE_PORT}
    routes:
      - path: /close
        methods: [GET]
  scale:
    min: 1
    max: 1
EOF
cat > "$BS_DIR/close/resources/close.yaml" <<'EOF'
actionId: close
name: Close
component:
  name: browser_session
  with:
    action: close
    sessionId: e2e
EOF
cat > "$BS_DIR/close/resources/reply.yaml" <<'EOF'
actionId: reply
name: Reply
flow:
  requires: [close]
apiResponse:
  success: true
  response:
    closed: "{{ get('close').closed }}"
    replay: "{{ get('close').replay }}"
EOF
"$KDEPS_BIN" run "$BS_DIR/close/workflow.yaml" > "$BS_DIR/close.log" 2>&1 &
API_PID=$!
if wait_for_kdeps_port "$CLOSE_PORT" 30 "$API_PID" "$BS_DIR/close.log"; then
    OUT=$(curl -s --max-time 120 "http://127.0.0.1:${KDEPS_BOUND_PORT}/close" 2>&1)
    if echo "$OUT" | grep -Eq '"closed":"?true' && ! curl -s --max-time 5 "$CDP/json/version" > /dev/null 2>&1; then
        test_passed "Browser session - close stops the session"
        CDP=""
    else
        test_failed "Browser session - close stops the session" "out=$OUT log=$(tail -10 "$BS_DIR/close.log")"
    fi
    REPLAY=$(echo "$OUT" | grep -o '"replay":"[^"]*"' | head -1 | cut -d'"' -f4)
    if [ -n "$REPLAY" ] && [ -s "$REPLAY" ] && [ "${REPLAY##*.}" = "mp4" ]; then
        test_passed "Browser session - a recorded session writes an MP4 replay at close"
        rm -f "$REPLAY"
    else
        test_failed "Browser session - a recorded session writes an MP4 replay at close" "out=$OUT"
    fi
else
    fail_server_startup "Browser session - the close workflow failed to start" "$BS_DIR/close.log"
fi
