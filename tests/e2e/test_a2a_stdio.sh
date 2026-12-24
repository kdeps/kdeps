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
# E2E: kdeps run --a2a serves each POST route as an A2A skill on stdin and
# stdout. agent/getCard returns the card. message/send runs the workflow.
# Nothing else is written to stdout. It opens no port and needs no token
# beyond what the parent process can already write to stdin.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps run --a2a..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "a2a stdio - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

A2A_DIR=$(mktemp -d)
trap 'rm -rf "$A2A_DIR"' EXIT
mkdir -p "$A2A_DIR/resources"
cat > "$A2A_DIR/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: triage
  version: "1.0.0"
  description: Triage a support ticket
  targetActionId: reply
deploy:
  apiServer:
    routes:
      - path: /triage
        methods: [POST]
        description: Give a support ticket a priority
YAML
cat > "$A2A_DIR/resources/reply.yaml" <<'YAML'
actionId: reply
name: Reply
validations:
  required: [ticket]
  rules:
    - {field: ticket, type: string}
apiResponse:
  success: true
  response:
    priority: high
    ticket: "{{ input('ticket') }}"
YAML

printf '%s\n' \
    '{"jsonrpc":"2.0","id":1,"method":"agent/getCard"}' \
    '{"jsonrpc":"2.0","method":"notifications/ignored"}' \
    '{"jsonrpc":"2.0","id":2,"method":"message/send","params":{"metadata":{"skill":"triage"},"message":{"role":"user","messageId":"m","parts":[{"kind":"data","data":{"ticket":"T-7"}}]}}}' \
    | (cd "$A2A_DIR" && "$KDEPS_BIN" run workflow.yaml --a2a > "$A2A_DIR/stdio.out" 2> "$A2A_DIR/stdio.err")

python3 - "$A2A_DIR/stdio.out" <<'PY'
import json, sys
lines = [l.strip() for l in open(sys.argv[1]) if l.strip()]
bad = 0
msgs = []
for l in lines:
    try:
        msgs.append(json.loads(l))
    except ValueError:
        bad += 1
if bad or len(msgs) != 2:
    sys.exit(f"lines={len(msgs)} bad={bad}")
by = {m.get("id"): m for m in msgs}
card = by[1]["result"]
skill = card["skills"][0]
send = by[2]["result"]
part = send["parts"][0]
if card.get("protocolVersion") != "0.3.0" or "url" in card:
    sys.exit("card " + json.dumps(card)[:300])
if skill.get("id") != "triage" or skill.get("description") != "Give a support ticket a priority":
    sys.exit("skill " + json.dumps(skill))
if part.get("kind") != "data" or part.get("data", {}).get("ticket") != "T-7":
    sys.exit("send " + json.dumps(send)[:300])
PY
if [ $? -eq 0 ]; then
    test_passed "a2a stdio - agent/getCard and message/send, stdout is only JSON"
else
    test_failed "a2a stdio" "out=$(head -c 500 "$A2A_DIR/stdio.out") err=$(tail -20 "$A2A_DIR/stdio.err")"
fi

echo ""
echo "a2a stdio E2E tests complete."
