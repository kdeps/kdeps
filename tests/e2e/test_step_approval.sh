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
# run, /reject fails it, and no answer in time fails it. With when: false,
# the step runs with no wait. info('ID') is the run id.
# The waiting run is saved: it survives a kill of kdeps, and an approve after
# the restart runs only the steps that did not run. A changed workflow cannot
# resume it.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing step approval..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "step approval - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

SA_DIR=$(mktemp -d)
SA_PID=""
trap 'kill $SA_PID 2>/dev/null; rm -rf "$SA_DIR"' EXIT
# A port below the range that the system hands out: the tests that run at the
# same time ask for free ports, and this one is free while kdeps is down.
HP=$(python3 - <<'PY'
import random, socket

while True:
    port = random.randint(20000, 32000)
    with socket.socket() as s:
        try:
            s.bind(("127.0.0.1", port))
        except OSError:
            continue
    print(port)
    break
PY
)
mkdir -p "$SA_DIR/proj/resources" "$SA_DIR/home" "$SA_DIR/data"
: > "$SA_DIR/prep.count"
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
cat > "$SA_DIR/proj/resources/prep.yaml" <<YAML
actionId: prep
name: Prep
component:
  name: exec
  with:
    command: "echo run >> $(to_native_path "$SA_DIR/prep.count")"
YAML
cat > "$SA_DIR/proj/resources/deploy.yaml" <<'YAML'
actionId: deploy
name: Deploy
flow: {requires: [prep]}
approval:
  name: deploy-prod
  message: "Deploy {{ input('version') }}?"
  when: "{{ input('version') != 'auto' }}"
  timeout: 8s
apiResponse:
  success: true
  response:
    deployed: "{{ input('version') }}"
    run: "{{ info('ID') }}"
YAML

B="http://127.0.0.1:${HP}"
start_kdeps() {
    (cd "$SA_DIR/proj" && HOME="$SA_DIR/home" USERPROFILE="$(to_native_path "$SA_DIR/home")" \
        KDEPS_DATA_DIR="$(to_native_path "$SA_DIR/data")" "$KDEPS_BIN" run workflow.yaml >> "$SA_DIR/run.log" 2>&1) &
    SA_PID=$!
    for _ in $(seq 1 100); do
        [ "$(command curl -s -o /dev/null -w '%{http_code}' --max-time 1 "$B/_kdeps/runs/none")" = "404" ] && return 0
        sleep 0.2
    done
    return 1
}
stop_kdeps() { # a kill -9 of kdeps and its children
    pkill -9 -P "$SA_PID" 2>/dev/null || true
    kill -9 "$SA_PID" 2>/dev/null || true
    wait "$SA_PID" 2>/dev/null || true
}
if ! start_kdeps; then
    test_failed "step approval - kdeps run starts" "$(tail -20 "$SA_DIR/run.log")"
    return 0 2>/dev/null || exit 0
fi
start_run() { # version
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
RJ=$(decide -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$R/reject")
if wait_state "$R" failed && field "$R" 'd["error"]' | grep -q "rejected"; then
    test_passed "step approval - reject fails the run"
else
    test_failed "step approval - reject" "code=$RJ $(command curl -s "$B/_kdeps/runs/$R") $(grep -v '^$' "$SA_DIR/run.log" | tail -15)"
fi

O=$(start_run v3)
if wait_state "$O" waiting && sleep 6 && wait_state "$O" failed && field "$O" 'd["error"]' | grep -q "timed out"; then
    test_passed "step approval - no answer in time fails the run"
else
    test_failed "step approval - timeout" "$(command curl -s "$B/_kdeps/runs/$O")"
fi

# The saved run survives a kill of kdeps. The step before the approval ran
# once; after the restart, approve runs the rest with its saved output.
: > "$SA_DIR/prep.count"
S=$(start_run v4)
wait_state "$S" waiting
stop_kdeps
if start_kdeps && wait_state "$S" waiting \
    && [ "$(decide -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$S/approve")" = "200" ] \
    && wait_state "$S" "done" && [ "$(grep -c run "$SA_DIR/prep.count")" = "1" ]; then
    test_passed "step approval - a waiting run survives a kill of kdeps; approve runs only the rest"
else
    test_failed "step approval - restart" "prep=$(grep -c run "$SA_DIR/prep.count") $(command curl -s "$B/_kdeps/runs/$S") $(tail -10 "$SA_DIR/run.log")"
fi

# A deadline that passes while kdeps is down fails the run at the next start.
D=$(start_run v5)
wait_state "$D" waiting
stop_kdeps
sleep 9
if start_kdeps && wait_state "$D" failed && field "$D" 'd["error"]' | grep -q "timed out"; then
    test_passed "step approval - a deadline that passed while kdeps was down fails the run"
else
    test_failed "step approval - deadline after restart" "$(command curl -s "$B/_kdeps/runs/$D")"
fi

# Replay: a finished run starts again with its saved event, as a new run.
RP=$(command curl -s --max-time 10 -X POST -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$A/replay" \
    | python3 -c 'import json,sys;d=json.load(sys.stdin);print(d["run"] if d["replayOf"]==sys.argv[1] else "")' "$A" 2>/dev/null)
if [ -n "$RP" ] && [ "$RP" != "$A" ] && wait_state "$RP" waiting \
    && [ "$(field "$RP" 'd["replayOf"]')" = "$A" ] && [ "$(field "$RP" 'd["approval"]["message"]')" = "Deploy v1?" ]; then
    test_passed "step approval - replay starts a new run with the saved event"
else
    test_failed "step approval - replay" "new=$RP $(command curl -s "$B/_kdeps/runs/$RP")"
fi
decide -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$RP/cancel" > /dev/null

# Cancel: a waiting run ends as cancelled and cannot be approved after.
X=$(start_run v7)
wait_state "$X" waiting
CX=$(decide -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$X/cancel")
if [ "$CX" = "200" ] && wait_state "$X" cancelled \
    && [ "$(decide -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$X/approve")" = "409" ] \
    && [ "$(decide -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$X/cancel")" = "409" ]; then
    test_passed "step approval - cancel ends a waiting run; it cannot be approved or cancelled again"
else
    test_failed "step approval - cancel" "code=$CX $(command curl -s "$B/_kdeps/runs/$X")"
fi

# when: false runs the step with no wait.
W=$(start_run auto)
if wait_state "$W" "done" && [ "$(field "$W" 'd["result"]["deployed"]')" = "auto" ]; then
    test_passed "step approval - when: false runs the step with no wait"
else
    test_failed "step approval - when: false" "$(command curl -s "$B/_kdeps/runs/$W") $(tail -10 "$SA_DIR/run.log")"
fi

# A workflow that changed while the run waited cannot resume it: the saved
# outputs came from other steps.
C=$(start_run v6)
wait_state "$C" waiting
stop_kdeps
sed -i.bak 's/name: Prep$/name: Prep, changed/' "$SA_DIR/proj/resources/prep.yaml"
if start_kdeps && [ "$(decide -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$B/_kdeps/runs/$C/approve")" = "200" ] \
    && wait_state "$C" failed && field "$C" 'd["error"]' | grep -q "workflow changed"; then
    test_passed "step approval - a run cannot resume on a workflow that changed while it waited"
else
    test_failed "step approval - changed workflow" "$(command curl -s "$B/_kdeps/runs/$C")"
fi

# kdeps approve: lists what waits and answers it, with no token or URL to
# find. The killed kdeps above left a stale file in ~/.kdeps/run: it is skipped.
K=$(start_run v8)
wait_state "$K" waiting
kapprove() { (cd "$SA_DIR" && HOME="$SA_DIR/home" USERPROFILE="$(to_native_path "$SA_DIR/home")" "$KDEPS_BIN" "$@" 2>&1); }
LIST=""
for _ in $(seq 1 25); do
    LIST=$(kapprove approve)
    echo "$LIST" | grep -q "deploy-prod: Deploy v8?" && break
    sleep 0.2
done
KID=$(echo "$LIST" | awk '$2 == "deploy-prod:" {print $1; exit}')
if [ -n "$KID" ] && kapprove approve "$KID" | grep -q "Approved $KID" && wait_state "$K" "done" \
    && echo "$(kapprove approve)" | grep -q "Nothing waits"; then
    test_passed "step approval - kdeps approve lists the waiting step and approves it"
else
    test_failed "step approval - kdeps approve" "list=$LIST id=$KID $(command curl -s "$B/_kdeps/runs/$K")"
fi
J=$(start_run v9)
wait_state "$J" waiting
JID=""
for _ in $(seq 1 25); do
    JID=$(kapprove reject | awk '$2 == "deploy-prod:" {print $1; exit}')
    [ -n "$JID" ] && break
    sleep 0.2
done
if [ -n "$JID" ] && kapprove reject "$JID" | grep -q "Rejected $JID" && wait_state "$J" failed; then
    test_passed "step approval - kdeps reject fails the waiting run"
else
    test_failed "step approval - kdeps reject" "id=$JID $(command curl -s "$B/_kdeps/runs/$J")"
fi
stop_kdeps

echo ""
echo "step approval E2E tests complete."
