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

# E2E: long-term memory. A chat with loop.memory remembers a fact in a later
# run, and the memory functions work in a prompt and in before: with no flag.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing long-term memory of a chat..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Loop memory - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
# The folder name is the project name in the vault: a new one for each run.
PROJECT="loopmem-$(basename "$TEST_DIR" | tr -cd 'A-Za-z0-9')"
mkdir -p "$TEST_DIR/$PROJECT/resources"
LOG_FILE=$(mktemp)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$TEST_DIR" "$LOG_FILE"' EXIT

PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
cat > "$TEST_DIR/$PROJECT/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: loop-memory-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${PORT}
    routes:
      - path: /ask
        methods: [GET]
YAML

cat > "$TEST_DIR/$PROJECT/resources/ask.yaml" <<'YAML'
actionId: ask
name: Ask
chat:
  model:
    name: llama3.2:1b
  context:
    prompt: "{{ get('q') }}"
  loop:
    tools: none
    memory: true
YAML

cat > "$TEST_DIR/$PROJECT/resources/plain.yaml" <<'YAML'
actionId: plain
name: Plain
before:
  - "memory_save('visit', {'q': get('q')})"
chat:
  model:
    name: llama3.2:1b
  context:
    prompt: "PLAINMEM {{ memory_search('visit')[0].value }}"
YAML

cat > "$TEST_DIR/$PROJECT/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [ask, plain]
apiResponse:
  success: true
  response:
    answer: "{{ output('ask') }}"
    keys: "{{ map(memory_list(), .key) }}"
YAML

# ask_once <q>: one run of kdeps, one request; the answer is in RESP.
ask_once() {
    (cd "$TEST_DIR/$PROJECT" && exec "$KDEPS_BIN" run workflow.yaml) > "$LOG_FILE" 2>&1 &
    KDEPS_PID=$!
    if ! wait_for_kdeps_port "$PORT" 20 "" "$LOG_FILE"; then
        return 1
    fi
    RESP=$(curl -s --max-time 60 -G --data-urlencode "q=$1" "http://127.0.0.1:${KDEPS_BOUND_PORT}/ask" 2>&1)
    kill "$KDEPS_PID" 2>/dev/null
    wait "$KDEPS_PID" 2>/dev/null
    return 0
}

if ! ask_once "REMEMBER preference:color e2eteal"; then
    fail_server_startup "Loop memory: server failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
if grep -qF "NOTED" <<<"$RESP" && ! grep -qF "[MEMORY:" <<<"$RESP" && grep -qF "preference:color" <<<"$RESP"; then
    test_passed "Loop memory - the fact is saved and its marker is not in the answer"
else
    test_failed "Loop memory - the fact is saved and its marker is not in the answer" "resp=$RESP"
fi

if ! ask_once "LOOPMEM-SECOND"; then
    fail_server_startup "Loop memory: second run failed to start" "$LOG_FILE"
    return 1 2>/dev/null || exit 1
fi
if python3 - "$E2E_MOCK_LLM_LOG" <<'PY'
import json, sys
found = {"loop": False, "plain": False}
for line in open(sys.argv[1], encoding="utf-8"):
    try:
        body = json.dumps(json.loads(line).get("messages", []))
    except ValueError:
        continue
    if "LOOPMEM-SECOND" in body and "<memory>" in body and "e2eteal" in body:
        found["loop"] = "memory_query" not in body  # tools: none names no tool
    if "PLAINMEM" in body and "LOOPMEM-SECOND" in body:
        found["plain"] = True
sys.exit(0 if all(found.values()) else 1)
PY
then
    test_passed "Loop memory - a later run has the fact in its prompt, and a prompt can read the memory"
else
    test_failed "Loop memory - a later run has the fact in its prompt, and a prompt can read the memory" "resp=$RESP"
fi
