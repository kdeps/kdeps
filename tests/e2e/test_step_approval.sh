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
# E2E: a step with approval: waits for a person. A webhook run waits with
# state waiting; POST /_kdeps/runs/<id>/approve (with the API token) lets it
# run, /reject fails it, and no answer in time fails it. info('ID') is the run id.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing step approval..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "step approval - python3 not on PATH"
    exit 0
fi

SA_DIR=$(mktemp -d)
SA_PID=""
trap 'kill $SA_PID 2>/dev/null; rm -rf "$SA_DIR"' EXIT
HP=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
mkdir -p "$SA_DIR/proj/resources" "$SA_DIR/home" "$SA_DIR/data"
cat > "$SA_DIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: deploy
  version: "1.0.0"
  targetActionId: deploy
deploy:
  input:
    listen:
      - id: hook
        webhook: {addr: "127.0.0.1:${HP}", path: /deploy}
  scale: {min: 1, max: 1}
YAML
cat > "$SA_DIR/proj/resources/deploy.yaml" <<'YAML'
actionId: deploy
name: Deploy
approval:
  name: deploy-prod
  message: "Deploy {{ input('version') }}?"
  timeout: 4s
apiResponse:
  success: true
  response:
    deployed: "{{ input('version') }}"
    run: "{{ info('ID') }}"
YAML

(cd "$SA_DIR/proj" && HOME="$SA_DIR/home" USERPROFILE="$(to_native_path "$SA_DIR/home")" \
    KDEPS_DATA_DIR="$(to_native_path "$SA_DIR/data")" "$KDEPS_BIN" run workflow.yaml > "$SA_DIR/run.log" 2>&1) &
SA_PID=$!
B="http://127.0.0.1:${HP}"
UP=""
for _ in $(seq 1 100); do
    [ "$(command curl -s -o /dev/null -w '%{http_code}' --max-time 1 "$B/_kdeps/runs/none")" = "404" ] && UP=1 && break
    sleep 0.2
done
if [ -z "$UP" ]; then
    test_failed "step approval - kdeps run starts" "$(tail -20 "$SA_DIR/run.log")"
    exit 0
fi
start_run() {
    command curl -s --max-time 10 -H 'Content-Type: application/json' -d "{\"version\":\"$1\"}" "$B/deploy" \
        | python3 -c 'import json,sys;print(json.load(sys.stdin)["run"])' 2>/dev/null
}
field() { command curl -s --max-time 10 "$B/_kdeps/runs/$1" | python3 -c "import json,sys;d=json.load(sys.stdin);print($2)" 2>/dev/null; }
wait_state() { # id state
    for _ in $(seq 1 50); do
        [ "$(field "$1" 'd["state"]')" = "$2" ] && return 0
        sleep 0.2
    done
    return 1
}
decide() { command curl -s -o /dev/null -w '%{http_code}' --max-time 10 -X POST "$@"; }

A=$(start_run v1)
if wait_state "$A" waiting && [ "$(field "$A" 'd["approval"]["message"]')" = "Deploy v1?" ]; then
    test_passed "step approval - the run waits, with the approval name and message"
else
    test_failed "step approval - waiting" "run=$A $(command curl -s "$B/_kdeps/runs/$A") $(tail -10 "$SA_DIR/run.log")"
fi
NOAUTH=$(decide "$B/_kdeps/runs/$A/approve")
OK=$(decide -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$A/approve")
if [ "$NOAUTH" = "401" ] && [ "$OK" = "200" ] && wait_state "$A" "done" \
    && [ "$(field "$A" 'd["result"]["run"]')" = "$A" ]; then
    test_passed "step approval - approve with the API token runs the step; info('ID') is the run id"
else
    test_failed "step approval - approve" "noauth=$NOAUTH ok=$OK $(command curl -s "$B/_kdeps/runs/$A")"
fi

R=$(start_run v2)
wait_state "$R" waiting
decide -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$R/reject" > /dev/null
if wait_state "$R" failed && field "$R" 'd["error"]' | grep -q "rejected"; then
    test_passed "step approval - reject fails the run"
else
    test_failed "step approval - reject" "$(command curl -s "$B/_kdeps/runs/$R")"
fi

O=$(start_run v3)
if wait_state "$O" waiting && sleep 4 && wait_state "$O" failed && field "$O" 'd["error"]' | grep -q "timed out"; then
    test_passed "step approval - no answer in time fails the run"
else
    test_failed "step approval - timeout" "$(command curl -s "$B/_kdeps/runs/$O")"
fi

echo ""
echo "step approval E2E tests complete."
