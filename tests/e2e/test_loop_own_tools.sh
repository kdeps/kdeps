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

# E2E: a chat with loop: calls a step (tools.list), a component of the project
# (tools.components and loop.tools) and a built-in tool, and no other tool.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the project's own tools in a loop..."

TEST_DIR=$(mktemp -d)
trap 'rm -rf "$TEST_DIR"' EXIT
mkdir -p "$TEST_DIR/resources"

{
    cat <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: own-tools-e2e
  version: "1.0.0"
  targetActionId: agent
deploy:
  input:
    sources: [interactive]
evals:
YAML
    while IFS='|' read -r tool args want; do
        cat <<YAML
  - name: $tool
    input: {message: "x"}
    mock:
      agent:
        toolCalls: [{name: $tool, arguments: $args}]
    assert:
      $want
YAML
    done <<'CASES'
find_order|{id: 12345678}|body: {contains: "order 12345678 shipped"}
greet|{name: Ann}|body: {contains: "hello Ann"}
part|{name: Bo}|body: {contains: "hello Bo"}
calculator|{expression: "6*7"}|body: {contains: "42"}
find_order|{}|error: "id"
write_file|{file_path: made.txt, content: x}|error: "not found"
CASES
} > "$TEST_DIR/workflow.yaml"

for NAME in greet part; do
    mkdir -p "$TEST_DIR/components/$NAME"
    cat > "$TEST_DIR/components/$NAME/component.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Component
metadata: {name: $NAME, version: "1.0.0", description: Greets, targetActionId: out}
interface:
  inputs:
    - {name: name, type: string, required: true, description: who}
resources:
  - actionId: out
    apiResponse:
      response: "hello {{ get('name') }}"
YAML
done

cat > "$TEST_DIR/resources/find.yaml" <<'YAML'
actionId: findOrder
apiResponse:
  response: "order {{ get('id') }} shipped"
YAML

cat > "$TEST_DIR/resources/agent.yaml" <<'YAML'
actionId: agent
chat:
  context:
    prompt: "{{ input('message') }}"
  tools:
    components: [greet]
    list:
      - name: find_order
        description: Finds an order
        script: findOrder
        parameters:
          id: {type: integer, required: true, description: the number}
      - name: calculator
  loop:
    tools: [read_file, part]
YAML

OUT=$(cd "$TEST_DIR" && "$KDEPS_BIN" test . 2>&1)
if grep -q "6 passed, 0 failed" <<<"$OUT" && [ ! -e "$TEST_DIR/made.txt" ]; then
    test_passed "Loop - steps and components of the project are tools"
else
    test_failed "Loop - steps and components of the project are tools" "$OUT"
fi

OUT=$(cd "$TEST_DIR" && "$KDEPS_BIN" validate . 2>&1)
if ! grep -q "with loop: does not use" <<<"$OUT"; then
    test_passed "Loop - validate accepts tools: next to loop:"
else
    test_failed "Loop - validate accepts tools: next to loop:" "$OUT"
fi
