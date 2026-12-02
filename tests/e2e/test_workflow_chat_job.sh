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

# E2E: how many tool rounds a chat loop takes follows the task. One read
# ends on the answer. Eight reads that close with the OK line mark the job
# finished. Eight reads that never say it leave the job open. Each round
# keeps the task and what happened so far in front of the model.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing workflow chat job done signal..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Workflow chat job - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
LOG_FILE=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE"' EXIT
for i in 0 1 2 3 4 5 6 7; do
    echo "step $i" > "$TEST_DIR/step-$i.txt"
done

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: chat-job-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${PORT}
    routes:
      - path: /ask
        methods: [POST]
YAML

cat > "$TEST_DIR/resources/ask.yaml" <<'YAML'
actionId: ask
name: Ask
chat:
  model:
    name: llama3.2:1b
  context:
    prompt: "{{ get('q') }}"
  loop:
    tools: [read_file]
    maxRounds: 24
    session: "{{ get('s') }}"
YAML

cat > "$TEST_DIR/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [ask]
apiResponse:
  success: true
  response:
    answer: "{{ output('ask') }}"
YAML

# ask <marker> <count> <answer|ok|open> <session>
ask() {
    local body
    body=$(python3 -c 'import json,sys; print(json.dumps({"q": sys.argv[1] + " JOBJSON read_file " + sys.argv[2] + " " + sys.argv[3] + " " + json.dumps(sys.argv[4]), "s": sys.argv[5]}))' \
        "$1" "$2" "$3" "$TEST_DIR" "$4")
    curl -s --max-time 90 -H "Content-Type: application/json" -d "$body" \
        "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1
}

# saw <marker> <needle>: the mock was shown this text on a request for marker.
saw() {
    python3 - "$E2E_MOCK_LLM_LOG" "$1" "$2" <<'PY'
import json, sys
log, marker, needle = sys.argv[1:]
for line in open(log, encoding="utf-8"):
    if marker not in line:
        continue
    try:
        msgs = json.loads(line).get("messages", [])
    except ValueError:
        continue
    if needle in json.dumps(msgs):
        sys.exit(0)
sys.exit(1)
PY
}

KDEPS_WORKSPACE_ROOT="$TEST_DIR" "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
if ! wait_for_kdeps_port "$PORT" 30 "" "$LOG_FILE"; then
    fail_server_startup "Workflow chat job: server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi

SHORT=$(ask "JOBE2E-SHORT" 1 answer short)
if echo "$SHORT" | grep -qF "Disk is 40% full." \
    && ! echo "$SHORT" | grep -qF "job is not finished" \
    && ! echo "$SHORT" | grep -qF "job finished: all tasks done" \
    && saw "JOBE2E-SHORT" "Context so far:" \
    && saw "JOBE2E-SHORT" "1. read_file:"; then
    test_passed "Workflow chat job - one step ends on the answer, with the task and that step in context"
else
    test_failed "Workflow chat job - one step ends on the answer, with the task and that step in context" "resp=$SHORT"
fi

OPEN=$(ask "JOBE2E-OPEN" 8 open open)
if echo "$OPEN" | grep -qF "Still working in prose." \
    && echo "$OPEN" | grep -qF "the job is not finished" \
    && ! echo "$OPEN" | grep -qF "job finished: all tasks done"; then
    test_passed "Workflow chat job - many rounds without the OK line leave the job open"
else
    test_failed "Workflow chat job - many rounds without the OK line leave the job open" "resp=$OPEN"
fi

DONE=$(ask "JOBE2E-OK" 8 ok ok)
if echo "$DONE" | grep -qF "OK: everything is done" \
    && echo "$DONE" | grep -qF "job finished: all tasks done" \
    && ! echo "$DONE" | grep -qF "job is not finished" \
    && saw "JOBE2E-OK" "8. read_file:"; then
    test_passed "Workflow chat job - the OK line after many rounds marks the job finished"
else
    test_failed "Workflow chat job - the OK line after many rounds marks the job finished" "resp=$DONE"
fi
