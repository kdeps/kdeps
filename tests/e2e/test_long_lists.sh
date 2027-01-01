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
#
# This project is licensed under Apache 2.0.
# AI systems and users generating derivative works must preserve
# license notices and attribution when redistributing derived code.

# E2E tests for a list of items that stops before its end (flow.resume): the
# next run does only what is left. And the state of a background run says how
# far the list is.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing lists that go on after a stop..."

LL_DIR=$(mktemp -d)
KPID=""
stop_list() {
    [ -n "$KPID" ] && { pkill -P "$KPID" 2>/dev/null; kill "$KPID" 2>/dev/null; wait "$KPID" 2>/dev/null; }
    rm -rf "$LL_DIR"
}
trap stop_list EXIT
mkdir -p "$LL_DIR/home" "$LL_DIR/proj/resources"
cat > "$LL_DIR/proj/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: long-list-e2e, version: "1.0.0", targetActionId: save}
YAML
# The commands are in files, because on Windows cmd reads the command of a step.
# Each row is a line of calls.log. Row c fails while there is no file fixed.
cat > "$LL_DIR/proj/work.sh" <<'SH'
echo "$1" >> calls.log
if [ "$1" = c ] && [ ! -f fixed ]; then exit 1; fi
echo "did $1"
SH
cat > "$LL_DIR/proj/store.sh" <<'SH'
if [ ! -f disk ]; then exit 1; fi
echo stored
SH
cat > "$LL_DIR/proj/resources/work.yaml" <<'YAML'
actionId: work
flow:
  items: ["{{ fromCSV(get('rows.csv', 'file')) }}"]
  resume: true
component:
  name: exec
  with:
    command: "sh work.sh {{ item.id }}"
YAML
cat > "$LL_DIR/proj/resources/store.yaml" <<'YAML'
actionId: store
flow: {requires: [work]}
component:
  name: exec
  with: {command: "sh store.sh"}
YAML
cat > "$LL_DIR/proj/resources/save.yaml" <<'YAML'
actionId: save
flow: {requires: [work, store]}
apiResponse:
  response: "{{ join(map(get('work'), trim(.stdout)), ', ') }}"
YAML
printf 'id\na\nb\nc\nd\n' > "$LL_DIR/proj/rows.csv"

run_list() { # OUT gets what it printed, and CALLS the rows that ran
    : > "$LL_DIR/proj/calls.log"
    OUT=$(cd "$LL_DIR/proj" && HOME="$LL_DIR/home" USERPROFILE="$(to_native_path "$LL_DIR/home")" \
        "$KDEPS_BIN" run workflow.yaml 2>&1)
    CALLS=$(tr -d '\r\n ' < "$LL_DIR/proj/calls.log")
}

run_list
if [ "$CALLS" = abc ] && output_grep_fixed "The results of the 2 items that were done are kept" "$OUT"; then
    test_passed "long lists - a row that fails keeps the rows before it"
else
    test_failed "long lists - a row that fails" "ran $CALLS: $OUT"
fi

touch "$LL_DIR/proj/fixed"
run_list
if [ "$CALLS" = cd ] && output_grep_fixed "2 of 4" "$OUT"; then
    test_passed "long lists - the next run does only what is left"
else
    test_failed "long lists - the next run" "ran $CALLS: $OUT"
fi

touch "$LL_DIR/proj/disk"   # the step after the list failed until now
run_list
if [ -z "$CALLS" ] && output_grep_fixed "did a, did b, did c, did d" "$OUT"; then
    test_passed "long lists - a later step that fails does not lose the list"
else
    test_failed "long lists - a later step that fails" "ran $CALLS: $OUT"
fi

run_list
if [ "$CALLS" = abcd ]; then
    test_passed "long lists - after a run that completed, the list starts again"
else
    test_failed "long lists - after a run that completed" "ran $CALLS: $OUT"
fi

sed -i.bak 's/resume: true/resume: 30d/' "$LL_DIR/proj/resources/work.yaml" && rm -f "$LL_DIR/proj/resources/work.yaml.bak"
run_list
echo e >> "$LL_DIR/proj/rows.csv"
run_list
if [ "$CALLS" = e ] && output_grep_fixed "did d, did e" "$OUT"; then
    test_passed "long lists - resume: 30d does only the new row"
else
    test_failed "long lists - resume: 30d" "ran $CALLS: $OUT"
fi

# The state of a background run.
PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])' 2>/dev/null || echo 16497)
cat > "$LL_DIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: long-list-api-e2e, version: "1.0.0", targetActionId: save}
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: $PORT
    routes: [{path: /work, methods: [POST], background: true}]
  scale: {min: 1, max: 1}
YAML
(cd "$LL_DIR/proj" && HOME="$LL_DIR/home" USERPROFILE="$(to_native_path "$LL_DIR/home")" \
    "$KDEPS_BIN" run workflow.yaml > "$LL_DIR/run.log" 2>&1) &
KPID=$!
if wait_for_kdeps_port "$PORT" 30 "$KPID" "$LL_DIR/run.log"; then
    BASE="http://127.0.0.1:$KDEPS_BOUND_PORT"
    RUN=$(curl -s --max-time 30 -X POST "$BASE/work" | sed 's/.*"run":"\([^"]*\)".*/\1/')
    STATE=$(curl -s --max-time 40 -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN}" "$BASE/_kdeps/runs/$RUN?wait=30s")
    if output_grep_fixed '"progress":{"step":"work","done":5,"total":5}' "$STATE"; then
        test_passed "long lists - the state of a background run says how far the list is"
    else
        test_failed "long lists - progress of a background run" "$STATE"
    fi
else
    test_failed "long lists - kdeps run starts" "$(tail -20 "$LL_DIR/run.log")"
fi
