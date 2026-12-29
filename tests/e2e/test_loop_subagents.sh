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

# E2E: loop.subagents. With tools: all, a subagent of a chat with loop: runs a
# command in its own copy of the git repository, and its file comes back to the
# project. Without it, a subagent cannot run a command.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing loop.subagents..."

if ! command -v python3 &> /dev/null || ! command -v git &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Loop subagents - needs python3, git and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
LOG_FILE=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE"' EXIT

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
cat > "$TEST_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: loop-subagents-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${PORT}
    routes:
      - path: /work
        methods: [GET]
      - path: /read
        methods: [GET]
YAML

cat > "$TEST_DIR/resources/work.yaml" <<'YAML'
actionId: work
name: A subagent with every tool
validations:
  routes: [/work]
chat:
  model:
    name: fake
  context:
    prompt: 'CALLJSON subagent {"task": "CALLJSON bash_exec {\"command\": \"pwd > where.txt\"}"}'
  loop:
    tools: [bash_exec]
    subagents:
      tools: all
      parallel: 29
YAML

cat > "$TEST_DIR/resources/read.yaml" <<'YAML'
actionId: read
name: A subagent that only reads
validations:
  routes: [/read]
chat:
  model:
    name: fake
  context:
    prompt: 'CALLJSON subagent {"task": "pwd > no.txt", "tools": "bash_exec"}'
  loop:
    tools: [bash_exec]
YAML

cat > "$TEST_DIR/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [work, read]
apiResponse:
  success: true
  response:
    work: "{{ output('work') }}"
    read: "{{ output('read') }}"
YAML

if "$KDEPS_BIN" validate "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1; then
    test_passed "Loop subagents - loop.subagents validates"
else
    test_failed "Loop subagents - loop.subagents validates" "$(tail -5 "$LOG_FILE")"
fi

cp "$TEST_DIR/resources/work.yaml" "$TEST_DIR/work.good"
sed 's/tools: all/tools: some/' "$TEST_DIR/work.good" > "$TEST_DIR/resources/work.yaml"
if "$KDEPS_BIN" validate "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1; then
    test_failed "Loop subagents - an unknown value is refused" "$(tail -5 "$LOG_FILE")"
else
    test_passed "Loop subagents - an unknown value is refused"
fi
mv "$TEST_DIR/work.good" "$TEST_DIR/resources/work.yaml"

git -C "$TEST_DIR" init --quiet
git -C "$TEST_DIR" add -A
git -C "$TEST_DIR" -c user.name=t -c user.email=t@example.com commit --quiet -m first

cd "$TEST_DIR" || exit 1
"$KDEPS_BIN" run "$TEST_DIR/workflow.yaml" > "$LOG_FILE" 2>&1 &
KDEPS_PID=$!
cd - > /dev/null || exit 1
if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
    fail_server_startup "Loop subagents - server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi

RESP=$(curl -s --max-time 60 "http://127.0.0.1:${KDEPS_BOUND_PORT}/work" 2>&1)
if grep -q "kdeps-subagent-" "$TEST_DIR/where.txt" 2>/dev/null; then
    test_passed "Loop subagents - the subagent works in a copy and its file comes back"
else
    test_failed "Loop subagents - the subagent works in a copy and its file comes back" "resp=$RESP"
fi
if echo "$RESP" | grep -q "in the working directory now, not committed: where.txt"; then
    test_passed "Loop subagents - the chat reads which files changed"
else
    test_failed "Loop subagents - the chat reads which files changed" "resp=$RESP"
fi
if [ "$(git -C "$TEST_DIR" worktree list | wc -l)" -eq 1 ] && [ -z "$(git -C "$TEST_DIR" branch --list 'kdeps/*')" ]; then
    test_passed "Loop subagents - no copy and no branch is left"
else
    test_failed "Loop subagents - no copy and no branch is left" "$(git -C "$TEST_DIR" worktree list)"
fi

RESP=$(curl -s --max-time 60 "http://127.0.0.1:${KDEPS_BOUND_PORT}/read" 2>&1)
# The chat reads the refusal as the result of its call.
if grep -q "not a read-only tool here: bash_exec" "$E2E_MOCK_LLM_LOG" && [ ! -e "$TEST_DIR/no.txt" ]; then
    test_passed "Loop subagents - without tools: all, a subagent runs no command"
else
    test_failed "Loop subagents - without tools: all, a subagent runs no command" "resp=$RESP"
fi
