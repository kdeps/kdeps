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

# E2E: kdeps worker. The subagents of a chat run on two workers ("computers"
# with their own folder and home), and their files come back to the project.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps worker..."

if ! command -v python3 &> /dev/null || ! command -v git &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Worker - needs python3, git and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

ROOT=$(mktemp -d)
TEST_DIR="$ROOT/project"
mkdir -p "$TEST_DIR/resources" "$ROOT/one/home" "$ROOT/two/home"
LOG_FILE="$ROOT/run.log"
PIDS=""
trap 'kill $PIDS 2>/dev/null; rm -rf "$ROOT"' EXIT

free_port() { python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()'; }
PORT=$(free_port)
ONE=$(free_port)
TWO=$(free_port)

if env -u KDEPS_WORKER_KEY "$KDEPS_BIN" worker -p "$ONE" > "$LOG_FILE" 2>&1; then
    test_failed "Worker - it does not start without a key" "$(tail -3 "$LOG_FILE")"
elif grep -q "set KDEPS_WORKER_KEY" "$LOG_FILE"; then
    test_passed "Worker - it does not start without a key"
else
    test_failed "Worker - it does not start without a key" "$(tail -3 "$LOG_FILE")"
fi

for n in one two; do
    port=$ONE
    [ "$n" = two ] && port=$TWO
    (cd "$ROOT/$n" && HOME="$ROOT/$n/home" MACHINE=$n KDEPS_WORKER_KEY=e2e exec "$KDEPS_BIN" worker -p "$port") > "$ROOT/$n.log" 2>&1 &
    PIDS="$PIDS $!"
done
for port in "$ONE" "$TWO"; do
    for _ in $(seq 1 100); do
        curl -s --max-time 2 "http://127.0.0.1:$port/health" > /dev/null 2>&1 && break
        sleep 0.1
    done
done

cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: worker-e2e
  version: "1.0.0"
  targetActionId: work
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${PORT}
    routes:
      - path: /work
        methods: [POST]
YAML

cat > "$TEST_DIR/resources/work.yaml" <<YAML
actionId: work
name: Subagents on workers
chat:
  model:
    name: fake
  context:
    prompt: "{{ get('q') }}"
  loop:
    tools: [bash_exec]
    subagents:
      tools: all
      workers: ["http://127.0.0.1:${ONE}", "http://127.0.0.1:${TWO}"]
YAML

if "$KDEPS_BIN" validate "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1; then
    test_passed "Worker - loop.subagents.workers validates"
else
    test_failed "Worker - loop.subagents.workers validates" "$(tail -5 "$LOG_FILE")"
fi

echo "here" > "$TEST_DIR/input.txt"
git -C "$TEST_DIR" init --quiet
git -C "$TEST_DIR" add -A
git -C "$TEST_DIR" -c user.name=t -c user.email=t@example.com commit --quiet -m first
echo "changed, not committed" > "$TEST_DIR/input.txt"

(cd "$TEST_DIR" && KDEPS_WORKER_KEY=e2e exec "$KDEPS_BIN" run "$TEST_DIR/workflow.yaml") > "$LOG_FILE" 2>&1 &
PIDS="$PIDS $!"
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Worker - server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi

ask() {
    python3 - "$1" "$2" <<'PY' | curl -s --max-time 60 -H "Content-Type: application/json" -d @- "http://127.0.0.1:${KDEPS_BOUND_PORT}/work" 2>&1
import json, sys
command = "echo $MACHINE $(cat input.txt) > %s.txt; sleep %s" % (sys.argv[1], sys.argv[2])
task = "CALLJSON bash_exec " + json.dumps({"command": command})
print(json.dumps({"q": "CALLJSON subagent " + json.dumps({"task": task})}))
PY
}

RESP=$(ask first 0)
if grep -qE "^(one|two) changed, not committed$" "$TEST_DIR/first.txt" 2>/dev/null; then
    test_passed "Worker - the subagent runs on a worker and its file comes back"
else
    test_failed "Worker - the subagent runs on a worker and its file comes back" "resp=$RESP $(tail -3 "$ROOT/one.log")"
fi
if echo "$RESP" | grep -q "in the working directory now, not committed: first.txt"; then
    test_passed "Worker - the chat reads which files changed"
else
    test_failed "Worker - the chat reads which files changed" "resp=$RESP"
fi

# Two at the same time go to two workers.
ask second 2 > /dev/null &
A=$!
ask third 2 > /dev/null &
wait "$A" $!
if [ -s "$TEST_DIR/second.txt" ] && [ -s "$TEST_DIR/third.txt" ]; then
    test_passed "Worker - two subagents at the same time bring back their files"
else
    test_failed "Worker - two subagents at the same time bring back their files" "$(ls "$TEST_DIR") $(tail -3 "$LOG_FILE")"
fi

# One worker stops: the other one takes the task.
kill "$(echo "$PIDS" | awk '{print $1}')" 2>/dev/null
sleep 1
RESP=$(ask fourth 0)
if grep -q "^two changed" "$TEST_DIR/fourth.txt" 2>/dev/null; then
    test_passed "Worker - when a worker is off, another one takes the task"
else
    test_failed "Worker - when a worker is off, another one takes the task" "resp=$RESP"
fi
if [ -z "$(git -C "$TEST_DIR" for-each-ref refs/kdeps 'refs/heads/kdeps/*')" ]; then
    test_passed "Worker - nothing is left in the repository"
else
    test_failed "Worker - nothing is left in the repository" "$(git -C "$TEST_DIR" for-each-ref)"
fi
