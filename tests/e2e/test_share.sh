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
# E2E tests for kdeps run --share: the link for other people, the token that it
# gives, and an API with no page.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps run --share..."

if ! command -v python3 &> /dev/null; then
    test_skipped "kdeps run --share - python3 not available"
    return 0 2>/dev/null || exit 0
fi

SHARE_DIR=$(mktemp -d)
SHARE_PID=""
trap '[ -n "$SHARE_PID" ] && kill "$SHARE_PID" 2>/dev/null; rm -rf "$SHARE_DIR"' EXIT
export KDEPS_ASSETS_SRC="${KDEPS_ASSETS_SRC:-$(cd "$SCRIPT_DIR/../.." && pwd)/assets}"
export HOME="$SHARE_DIR/home" USERPROFILE="$SHARE_DIR/home"
export KDEPS_API_AUTH_TOKEN="owner-token-of-the-test"
mkdir -p "$HOME" "$SHARE_DIR/hello"
cd "$SHARE_DIR/hello" || exit 1
SHARE_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')

cat > workflow.yaml <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: hello
  version: "1.0.0"
  targetActionId: hello
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: $SHARE_PORT
    routes:
      - path: /hello
        methods: [POST]
resources:
  - actionId: hello
    apiResponse:
      success: true
      response:
        who: "{{ info('client') }}"
EOF

# share_start ADDRESS: run the agent; its output is in run.log.
share_start() {
    "$KDEPS_BIN" run "--share=$1" > "$SHARE_DIR/run.log" 2>&1 </dev/null &
    SHARE_PID=$!
    wait_for_kdeps_port "$SHARE_PORT" 30
}

share_stop() {
    kill "$SHARE_PID" 2>/dev/null
    wait "$SHARE_PID" 2>/dev/null
    SHARE_PID=""
}

# share_call AUTHORIZATION [curl flags]: one request to the agent.
share_call() {
    local auth="$1"
    shift
    curl -s -X POST "http://127.0.0.1:$SHARE_PORT/hello" -H "Authorization: $auth" \
        -H "Content-Type: application/json" -d '{}' "$@"
}

# An agent with no page: a command with a token of its own.
share_start 127.0.0.1
output=$(cat "$SHARE_DIR/run.log")
token=$(grep -oE 'Bearer [0-9a-f]{64}' "$SHARE_DIR/run.log" | head -1)
if output_grep_fixed "http://127.0.0.1:$SHARE_PORT/hello" "$output" &&
    output_grep_fixed "kdeps add page" "$output" && [ -n "$token" ]; then
    test_passed "kdeps run --share - an agent with no page gets a command"
else
    test_failed "kdeps run --share - an agent with no page gets a command" "Output: $output"
fi
output=$(share_call "$token")
if output_grep_fixed '"who":"guest-1"' "$output"; then
    test_passed "kdeps run --share - the token of a guest works"
else
    test_failed "kdeps run --share - the token of a guest works" "Output: $output"
fi
share_stop

# With a page: a link with a code, which gives each person a token.
"$KDEPS_BIN" add page > /dev/null 2>&1 </dev/null
share_start https://my.tunnel.example
link=$(grep -oE 'https://my\.tunnel\.example/#code=[0-9a-f]{32}' "$SHARE_DIR/run.log")
if [ -n "$link" ]; then
    test_passed "kdeps run --share - the link of the page has a code"
else
    test_failed "kdeps run --share - the link of the page has a code" "Output: $(cat "$SHARE_DIR/run.log")"
fi
sign_in() {
    curl -s -X POST "http://127.0.0.1:$SHARE_PORT/_kdeps/sign-in" -H "X-Forwarded-For: 203.0.113.9" \
        -d "{\"code\":\"$1\"}"
}
first=$(sign_in "${link##*=}")
second=$(sign_in "${link##*=}")
wrong=$(sign_in 00000000000000000000000000000000)
token=$(echo "$second" | grep -oE '[0-9a-f]{64}')
if [ -n "$token" ] && [ "$first" != "$second" ] && output_grep_fixed "does not work" "$wrong"; then
    test_passed "kdeps run --share - each person gets a token, a wrong code gets none"
else
    test_failed "kdeps run --share - each person gets a token, a wrong code gets none" "Output: $first $second $wrong"
fi
output=$(share_call "Bearer $token")
if output_grep_fixed '"who":"guest-2"' "$output"; then
    test_passed "kdeps run --share - a step reads the name of the guest"
else
    test_failed "kdeps run --share - a step reads the name of the guest" "Output: $output"
fi
share_stop

# The token ends with the run.
share_start https://my.tunnel.example
status=$(share_call "Bearer $token" -o /dev/null -w '%{http_code}')
if [ "$status" = "401" ]; then
    test_passed "kdeps run --share - the token ends when kdeps stops"
else
    test_failed "kdeps run --share - the token ends when kdeps stops" "Status: $status"
fi
share_stop
