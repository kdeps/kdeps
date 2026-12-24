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

# E2E tests for kdeps doctor with a workflow: kdeps connects to each MCP
# server that a chat tool names and checks that the tools are there.


# E2E test: a chat tool with a2a: calls a skill of another agent, here a
# kdeps workflow that serves A2A on stdin and stdout.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing an A2A agent as a chat tool..."

if [ -z "${E2E_MOCK_LLM_LOG:-}" ] || [ ! -f "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "chat a2a tool - the shared mock LLM is not running"
    return 0 2>/dev/null || exit 0
fi

AT_DIR=$(mktemp -d)
trap 'rm -rf "$AT_DIR"' EXIT
mkdir -p "$AT_DIR/triage" "$AT_DIR/main"
AT_BIN="$(to_native_path "$KDEPS_BIN")"
AT_AGENT="$(to_native_path "$AT_DIR/triage/workflow.yaml")"

cat > "$AT_DIR/triage/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: triage
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    routes:
      - path: /triage
        methods: [POST]
resources:
  - actionId: answer
    name: Answer
    apiResponse:
      success: true
      response:
        priority: high
        ticket: "{{ get('ticket') }}"
YAML

cat > "$AT_DIR/main/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: a2a-tool
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: chat
    name: Chat
    chat:
      model:
        name: fake
      context:
        prompt: 'CALLJSON triage {"ticket": "T-1"}'
      tools:
        list:
          - name: triage
            description: Give a support ticket a priority
            a2a:
              server: '$AT_BIN'
              args: [run, '$AT_AGENT', --a2a]
            parameters:
              ticket: {type: string, required: true}
  - actionId: answer
    name: Answer
    flow:
      requires: [chat]
    apiResponse:
      success: true
      response: "{{ get('chat').message.content }}"
YAML

OUT=$("$KDEPS_BIN" run "$AT_DIR/main" 2> "$AT_DIR/run.err")
if [[ "$OUT" == *"TOOL RESULT"* && "$OUT" == *priority* && "$OUT" == *T-1* ]]; then
    test_passed "chat a2a tool - the model gets the agent's answer"
else
    test_failed "chat a2a tool - the model gets the agent's answer" "out=$OUT err=$(tail -5 "$AT_DIR/run.err")"
fi

# The other doctor checks depend on this computer, so only this line counts.
DOC=$("$KDEPS_BIN" doctor "$AT_DIR/main" < /dev/null 2>&1)
if [[ "$DOC" == *"[PASS] A2A agent "*"connected, has triage (1 skill(s) in all)"* ]]; then
    test_passed "chat a2a tool - kdeps doctor finds the skill"
else
    test_failed "chat a2a tool - kdeps doctor finds the skill" "$(printf '%s\n' "$DOC" | grep -i 'a2a\|error' | head -5)"
fi

sed 's/name: triage$/name: triag/' "$AT_DIR/main/workflow.yaml" > "$AT_DIR/w" && mv "$AT_DIR/w" "$AT_DIR/main/workflow.yaml"
DOC=$("$KDEPS_BIN" doctor "$AT_DIR/main" < /dev/null 2>&1)
if [[ "$DOC" == *"connected, but it has no skill triag (it has: triage)"* ]]; then
    test_passed "chat a2a tool - kdeps doctor names a skill the agent does not have"
else
    test_failed "chat a2a tool - kdeps doctor names a skill the agent does not have" "$(printf '%s\n' "$DOC" | grep -i 'a2a\|error' | head -5)"
fi
