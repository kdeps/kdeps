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

# E2E test: a step that a model calls as a tool: kdeps test can mock the call, the call
# is in the log, and requires:, check and approval: of the step count.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing steps as chat tools..."

TS_DIR=$(mktemp -d)
cat > "$TS_DIR/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: tool-steps
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16477
    routes:
      - {path: /ask, methods: [GET], public: true}
resources:
  - actionId: rates
    name: Rates
    apiResponse:
      success: true
      response: {EUR: 2}
  - actionId: convert
    name: Convert
    flow:
      requires: [rates]
    validations:
      check: ["get('amount') < 100"]
      error: {code: 400, message: "amount is too high"}
    apiResponse:
      success: true
      response: "total={{ get('amount') * get('rates').data.EUR }}"
  - actionId: pay
    name: Pay
    approval:
      name: pay-out
      message: "Pay?"
    apiResponse:
      success: true
      response: "paid"
  - actionId: chat
    name: Chat
    chat:
      model:
        name: fake
      context:
        prompt: "hi"
      tools:
        list:
          - name: convert_money
            description: Convert an amount
            script: convert
            parameters:
              amount: {type: number, required: true, description: Amount}
          - name: pay_out
            description: Pay
            script: pay
  - actionId: answer
    name: Answer
    flow:
      requires: [chat]
    apiResponse:
      success: true
      response: "{{ get('chat').message.content }}"
evals:
  - name: result of the tool
    request: {path: /ask}
    mock:
      chat:
        toolCalls: [{name: convert_money, arguments: {amount: 21}}]
    assert: {status: 200, body: {contains: "total=42"}}
  - name: fixed reply
    request: {path: /ask}
    mock:
      chat:
        toolCalls: [{name: convert_money, arguments: {amount: 21}}]
        reply: "It is 42."
    assert: {status: 200, body: {contains: "It is 42."}}
  - name: mocked tool step
    request: {path: /ask}
    mock:
      convert: "mocked total"
      chat:
        toolCalls: [{name: convert_money, arguments: {amount: 21}}]
    assert: {status: 200, body: {contains: "mocked total"}}
  - name: check of the tool step
    request: {path: /ask}
    mock:
      chat:
        toolCalls: [{name: convert_money, arguments: {amount: 500}}]
        reply: "never sent"
    assert: {status: 500}
  - name: approved
    request: {path: /ask}
    approve: true
    mock:
      chat:
        toolCalls: [{name: pay_out}]
    assert: {status: 200, approvals: [pay-out], body: {contains: "paid"}}
  - name: rejected
    request: {path: /ask}
    approve: false
    mock:
      chat:
        toolCalls: [{name: pay_out}]
    assert: {status: 500, approvals: [pay-out]}
YAML

TS_OUT=$("$KDEPS_BIN" test "$TS_DIR" --verbose 2>&1) || true
for TS_CASE in "result of the tool" "fixed reply" "mocked tool step" "check of the tool step" "approved" "rejected"; do
    if [[ "$TS_OUT" == *"PASS  $TS_CASE"* ]]; then
        test_passed "tool steps - $TS_CASE"
    else
        test_failed "tool steps - $TS_CASE" "$TS_OUT"
    fi
done

# ts_log NAME WANT expects WANT in the log.
ts_log() {
    if [[ "$TS_OUT" == *"$2"* ]]; then
        test_passed "tool steps - $1"
    else
        test_failed "tool steps - $1" "$TS_OUT"
    fi
}
ts_log "the log has a tool call" "Tool call completed"
ts_log "the log has a failed tool call" "Tool call failed"

sed 's/arguments: {amount: 500}/args: {amount: 500}/' "$TS_DIR/workflow.yaml" > "$TS_DIR/w2" && mv "$TS_DIR/w2" "$TS_DIR/workflow.yaml"
TS_OUT=$("$KDEPS_BIN" validate "$TS_DIR" 2>&1) || true
ts_log "a mistake in a mocked call fails validate" 'unknown field "args"'

rm -rf "$TS_DIR"
echo ""
