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

# E2E: `kdeps test` gives a subagent, and any other tool, a fixed result; a
# subagent without one says what is missing. model.subagent is a valid key.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing subagents in kdeps test..."

TEST_DIR=$(mktemp -d)
trap 'rm -rf "$TEST_DIR"' EXIT
mkdir -p "$TEST_DIR/resources"

cat > "$TEST_DIR/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: subagent-mock-e2e
  version: "1.0.0"
  targetActionId: agent
deploy:
  input:
    sources: [interactive]
evals:
  - name: the report is the result
    input: {message: "review"}
    mock:
      agent:
        toolCalls:
          - {name: subagent, arguments: {task: "look"}, result: "two bugs found"}
    assert:
      body: {contains: "two bugs found"}
  - name: a tool does not run
    input: {message: "write"}
    mock:
      agent:
        toolCalls:
          - {name: write_file, arguments: {file_path: made.txt, content: "x"}, result: "written, says the mock"}
    assert:
      body: {contains: "says the mock"}
  - name: no result
    input: {message: "review"}
    mock:
      agent:
        toolCalls:
          - {name: subagent, arguments: {task: "look"}}
    assert:
      error: "give its report as result"
YAML

for KIND in loop chat; do
    if [ "$KIND" = loop ]; then
        TOOLS=$'  loop:\n    tools: [subagent, write_file]'
    else
        TOOLS=$'  tools:\n    list:\n      - name: subagent\n      - name: write_file'
    fi
    cat > "$TEST_DIR/resources/agent.yaml" <<YAML
actionId: agent
chat:
  model:
    name: gpt-4o
    subagent: gpt-4o-mini
  context:
    prompt: "{{ input('message') }}"
$TOOLS
YAML
    OUT=$(cd "$TEST_DIR" && "$KDEPS_BIN" test . 2>&1)
    if grep -q "3 passed, 0 failed" <<<"$OUT" && [ ! -e "$TEST_DIR/made.txt" ]; then
        test_passed "Subagent in kdeps test - result: stands for the tool ($KIND)"
    else
        test_failed "Subagent in kdeps test - result: stands for the tool ($KIND)" "$OUT"
    fi
done
