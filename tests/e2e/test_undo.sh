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
# E2E tests for kdeps undo and kdeps history: a change that broke a project
# under kdeps run --dev is taken back while the server runs.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps undo..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "undo - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

UN_DIR=$(mktemp -d)
KPID=""
stop_undo() {
    [ -n "$KPID" ] && { pkill -P "$KPID" 2>/dev/null; kill "$KPID" 2>/dev/null; wait "$KPID" 2>/dev/null; }
    KPID=""
}
trap 'stop_undo; rm -rf "$UN_DIR"' EXIT
mkdir -p "$UN_DIR/home" "$UN_DIR/data" "$UN_DIR/proj/resources"
PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
cat > "$UN_DIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: undo-e2e, version: "1.0.0", targetActionId: answer}
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: $PORT
    routes: [{path: /shop, methods: [POST]}]
  scale: {min: 1, max: 1}
YAML
cat > "$UN_DIR/proj/resources/total.yaml" <<'YAML'
actionId: total
component: {name: exec, with: {command: "echo seven"}}
YAML
cat > "$UN_DIR/proj/resources/answer.yaml" <<'YAML'
actionId: answer
flow: {requires: [total]}
apiResponse:
  response: "the total is {{ trim(get('total').stdout) }}"
YAML

un() { # kdeps in the project; OUT gets stdout, ERR stderr
    OUT=$(cd "$UN_DIR/proj" && HOME="$UN_DIR/home" USERPROFILE="$(to_native_path "$UN_DIR/home")" \
        KDEPS_DATA_DIR="$(to_native_path "$UN_DIR/data")" "$KDEPS_BIN" "$@" 2> "$UN_DIR/err.log")
    ERR=$(cat "$UN_DIR/err.log")
}

ask() { # the answer of the running server
    curl -s --max-time 30 -H 'Content-Type: application/json' -X POST --data '{}' \
        "http://127.0.0.1:${KDEPS_BOUND_PORT}/shop"
}

wait_log() { # TEXT: wait until the server printed it
    local i
    for i in $(seq 1 100); do
        grep -qF "$1" "$UN_DIR/run.log" && return 0
        sleep 0.2
    done
    return 1
}

un undo
if output_grep_fixed "There is no earlier version" "$ERR"; then
    test_passed "undo - with no earlier version it says so"
else
    test_failed "undo - with no earlier version" "$OUT $ERR"
fi

(cd "$UN_DIR/proj" && HOME="$UN_DIR/home" USERPROFILE="$(to_native_path "$UN_DIR/home")" \
    KDEPS_DATA_DIR="$(to_native_path "$UN_DIR/data")" "$KDEPS_BIN" run --dev > "$UN_DIR/run.log" 2>&1) &
KPID=$!
if ! wait_for_kdeps_port "$PORT" 30 "$KPID" "$UN_DIR/run.log"; then
    test_failed "undo - kdeps run --dev starts" "$(tail -20 "$UN_DIR/run.log")"
    return 0 2>/dev/null || exit 0
fi
FIRST=$(ask)
cp "$UN_DIR/proj/resources/answer.yaml" "$UN_DIR/before.yaml"

un rename total sum
if output_grep_fixed "Take it back: kdeps undo" "$OUT" && wait_log "workflow reloaded successfully"; then
    test_passed "undo - a command that changes the project names it"
else
    test_failed "undo - a command that changes the project names it" "$OUT $ERR $(tail -20 "$UN_DIR/run.log")"
fi

echo 'flow: {requirs: [sum]}' >> "$UN_DIR/proj/resources/sum.yaml"
if wait_log "which loaded: kdeps undo"; then
    test_passed "undo - a save that does not load names it"
else
    test_failed "undo - a save that does not load names it" "$(tail -20 "$UN_DIR/run.log")"
fi

un undo --working
if output_grep_fixed "  back     resources/total.yaml" "$OUT" && output_grep_fixed "  removed  resources/sum.yaml" "$OUT" \
    && cmp -s "$UN_DIR/before.yaml" "$UN_DIR/proj/resources/answer.yaml"; then
    test_passed "undo --working - the files of the version that answered are back"
else
    test_failed "undo --working" "$OUT $ERR"
fi
if wait_log "the last save loads again" && output_grep_fixed "the total is seven" "$FIRST" \
    && output_grep_fixed "the total is seven" "$(ask)"; then
    test_passed "undo - the running server answers with the version that is back"
else
    test_failed "undo - the running server" "$FIRST $(tail -20 "$UN_DIR/run.log")"
fi
stop_undo

un history
if output_grep_fixed "kdeps rename total sum" "$OUT" && output_grep_fixed "answered" "$OUT"; then
    test_passed "history - lists the versions, and which one answered"
else
    test_failed "history" "$OUT $ERR"
fi

un history --save "good one"
un remove total
un undo "good one"
if [ -f "$UN_DIR/proj/resources/total.yaml" ] && output_grep_fixed "good one" "$OUT"; then
    test_passed "undo NAME - goes to the version with that name"
else
    test_failed "undo NAME" "$OUT $ERR"
fi

un clean versions --yes
un undo
if output_grep_fixed "There is no earlier version" "$ERR"; then
    test_passed "clean versions - deletes them"
else
    test_failed "clean versions" "$OUT $ERR"
fi
