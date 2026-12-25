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

# E2E: an agent starts a server and goes on, in the background and with &. It
# reads the output of the job and stops it. No job stays behind when kdeps ends.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing background jobs of bash_exec..."

TEST_DIR=$(mktemp -d)
trap 'rm -rf "$TEST_DIR"' EXIT
mkdir -p "$TEST_DIR/resources"

cat > "$TEST_DIR/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: bash-jobs-e2e
  version: "1.0.0"
  targetActionId: agent
deploy:
  input:
    sources: [interactive]
evals:
  - name: start, look, stop
    input: {message: "go"}
    mock:
      agent:
        toolCalls:
          - {name: bash_exec, arguments: {command: "echo serving; sleep 100", background: true}}
          - {name: bash_job_wait, arguments: {job_id: 1, timeout: 0.1}}
          - {name: bash_job_stop, arguments: {job_id: 1}}
    assert:
      body: {contains: "serving"}
  - name: a server started with an ampersand
    input: {message: "go"}
    mock:
      agent:
        toolCalls:
          - {name: bash_exec, arguments: {command: "sleep 100 & echo started"}}
    assert:
      body: {contains: "still running: job 2"}
YAML

cat > "$TEST_DIR/resources/agent.yaml" <<'YAML'
actionId: agent
chat:
  context:
    prompt: "{{ input('message') }}"
  loop:
    tools: [bash_exec, bash_job_list, bash_job_wait, bash_job_stop]
YAML

START=$(date +%s)
OUT=$(cd "$TEST_DIR" && "$KDEPS_BIN" test . 2>&1)
TOOK=$(($(date +%s) - START))
if grep -q "2 passed, 0 failed" <<<"$OUT" && [ "$TOOK" -lt 90 ]; then
    test_passed "bash_exec - a server runs as a job and does not hold the agent"
else
    test_failed "bash_exec - a server runs as a job and does not hold the agent" "${TOOK}s: $OUT"
fi
