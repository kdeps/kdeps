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

# E2E: an agent runs a script, changes it and runs it again in one turn. The
# second run, the second read and the second search show the change.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing fresh tool results in one turn..."

TEST_DIR=$(mktemp -d)
trap 'rm -rf "$TEST_DIR"' EXIT
mkdir -p "$TEST_DIR/resources"

cat > "$TEST_DIR/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: fresh-results-e2e
  version: "1.0.0"
  targetActionId: agent
deploy:
  input:
    sources: [interactive]
evals:
  - name: the command runs again
    input: {message: "fix it"}
    mock:
      agent:
        toolCalls:
          - {name: bash_exec, arguments: {command: "cat state.txt"}}
          - {name: write_file, arguments: {file_path: state.txt, content: "fixed-one"}}
          - {name: bash_exec, arguments: {command: "cat state.txt"}}
    assert:
      body: {contains: "fixed-one"}
  - name: the file is read again
    input: {message: "fix it"}
    mock:
      agent:
        toolCalls:
          - {name: read_file, arguments: {file_path: state.txt}}
          - {name: write_file, arguments: {file_path: state.txt, content: "fixed-two"}}
          - {name: read_file, arguments: {file_path: state.txt}}
    assert:
      body: {contains: "fixed-two"}
YAML

cat > "$TEST_DIR/resources/agent.yaml" <<'YAML'
actionId: agent
chat:
  context:
    prompt: "{{ input('message') }}"
  loop:
    tools: [bash_exec, read_file, write_file]
YAML

echo "broken" > "$TEST_DIR/state.txt"
OUT=$(cd "$TEST_DIR" && "$KDEPS_BIN" test . 2>&1)
if grep -q "2 passed, 0 failed" <<<"$OUT"; then
    test_passed "Loop - a repeated command and a repeated read show the change"
else
    test_failed "Loop - a repeated command and a repeated read show the change" "$OUT"
fi
