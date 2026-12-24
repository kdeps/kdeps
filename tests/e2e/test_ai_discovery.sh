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
# E2E: AI discovery. With apiServer.mcp and apiServer.a2a, kdeps run serves
# the MCP server card and the A2A agent card with no API token, and the A2A
# endpoint runs the workflow for message/send with the token.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing AI discovery cards and A2A..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "ai discovery - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

AD_DIR=$(mktemp -d)
AD_PID=""
trap 'kill $AD_PID 2>/dev/null; rm -rf "$AD_DIR"' EXIT
PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
mkdir -p "$AD_DIR/resources"
cat > "$AD_DIR/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: triage
  version: "1.0.0"
  description: Triage a support ticket
  targetActionId: reply
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: ${PORT}
    routes:
      - path: /triage
        methods: [POST]
        description: Give a support ticket a priority
    mcp: {}
    a2a: {}
  scale: {min: 1, max: 1}
YAML
cat > "$AD_DIR/resources/reply.yaml" <<'YAML'
actionId: reply
name: Reply
apiResponse:
  success: true
  response:
    priority: high
    ticket: "{{ input('ticket') }}"
    note: "{{ input('message') }}"
YAML

(cd "$AD_DIR" && "$KDEPS_BIN" run workflow.yaml > "$AD_DIR/run.log" 2>&1) &
AD_PID=$!
B="http://127.0.0.1:${PORT}"
UP=""
for _ in $(seq 1 100); do
    command curl -s -o /dev/null --max-time 1 "$B/health" && UP=1 && break
    sleep 0.2
done
if [ -z "$UP" ]; then
    test_failed "ai discovery - kdeps run starts" "$(tail -20 "$AD_DIR/run.log")"
    return 0 2>/dev/null || exit 0
fi
field() { python3 -c "import json,sys;d=json.load(sys.stdin);print(eval(sys.argv[1]))" "$1" 2>/dev/null; }

# No token: the cards are public.
CARD=$(command curl -s --max-time 10 "$B/mcp/server-card")
ALIAS=$(command curl -s --max-time 10 "$B/.well-known/mcp/server-card.json")
if [ "$(echo "$CARD" | field 'd["name"]')" = "local.kdeps/triage" ] \
    && [ "$(echo "$CARD" | field 'd["remotes"][0]["url"]')" = "$B/mcp" ] && [ "$CARD" = "$ALIAS" ]; then
    test_passed "ai discovery - the MCP server card is public and names the MCP endpoint"
else
    test_failed "ai discovery - mcp card" "card=$CARD alias=$ALIAS"
fi

AGENT=$(command curl -s --max-time 10 "$B/.well-known/agent-card.json")
if [ "$(echo "$AGENT" | field 'd["protocolVersion"]')" = "0.3.0" ] \
    && [ "$(echo "$AGENT" | field 'd["url"]')" = "$B/a2a" ] \
    && [ "$(echo "$AGENT" | field 'd["skills"][0]["id"]')" = "triage" ]; then
    test_passed "ai discovery - the A2A agent card is public and lists the route as a skill"
else
    test_failed "ai discovery - agent card" "$AGENT"
fi

CODE=$(command curl -s -o /dev/null -w '%{http_code}' --max-time 10 -X POST -H 'Content-Type: application/json' \
    --data '{"jsonrpc":"2.0","id":1,"method":"message/send","params":{}}' "$B/a2a")
OUT=$(command curl -s --max-time 60 -X POST -H 'Content-Type: application/json' \
    -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" \
    --data '{"jsonrpc":"2.0","id":2,"method":"message/send","params":{"message":{"kind":"message","role":"user","messageId":"m1","parts":[{"kind":"text","text":"printer on fire"},{"kind":"data","data":{"ticket":"T-9"}}]}}}' \
    "$B/a2a")
if [ "$CODE" = "401" ] && [ "$(echo "$OUT" | field 'd["result"]["role"]')" = "agent" ] \
    && [ "$(echo "$OUT" | field 'd["result"]["parts"][0]["data"]["ticket"]')" = "T-9" ] \
    && [ "$(echo "$OUT" | field 'd["result"]["parts"][0]["data"]["note"]')" = "printer on fire" ]; then
    test_passed "ai discovery - A2A message/send needs the token and runs the workflow"
else
    test_failed "ai discovery - a2a" "no-token=$CODE out=$OUT $(tail -5 "$AD_DIR/run.log")"
fi

echo ""
echo "AI discovery E2E tests complete."
