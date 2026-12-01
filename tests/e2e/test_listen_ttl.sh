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
# E2E: listener ttl. A slow run holds the webhook queue; a run queued behind
# it longer than the ttl expires and does not run. A run that starts in time
# is done.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing listener ttl..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "listen ttl - python3 not on PATH"
    exit 0
fi

TT_DIR=$(mktemp -d)
TT_PID=""
trap 'kill $TT_PID 2>/dev/null; rm -rf "$TT_DIR"' EXIT
HP=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
mkdir -p "$TT_DIR/proj/resources" "$TT_DIR/home" "$TT_DIR/data"
: > "$TT_DIR/ran"
cat > "$TT_DIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: ttl
  version: "1.0.0"
  targetActionId: work
deploy:
  input:
    listen:
      - id: hook
        ttl: 1s
        webhook: {addr: "127.0.0.1:${HP}", path: /work}
YAML
cat > "$TT_DIR/proj/resources/work.yaml" <<YAML
actionId: work
name: Work
component:
  name: exec
  with:
    command: "echo {{ input('n') }} >> $(to_native_path "$TT_DIR/ran") && sleep {{ input('sleep') }}"
YAML

B="http://127.0.0.1:${HP}"
(cd "$TT_DIR/proj" && HOME="$TT_DIR/home" USERPROFILE="$(to_native_path "$TT_DIR/home")" \
    KDEPS_DATA_DIR="$(to_native_path "$TT_DIR/data")" "$KDEPS_BIN" run workflow.yaml > "$TT_DIR/run.log" 2>&1) &
TT_PID=$!
for _ in $(seq 1 100); do
    [ "$(command curl -s -o /dev/null -w '%{http_code}' --max-time 1 "$B/_kdeps/runs/none")" = "404" ] && break
    sleep 0.2
done
start_run() { # n sleep
    command curl -s --max-time 10 -H 'Content-Type: application/json' -d "{\"n\":$1,\"sleep\":$2}" "$B/work" \
        | python3 -c 'import json,sys;print(json.load(sys.stdin)["run"])' 2>/dev/null
}
state() { command curl -s --max-time 10 "$B/_kdeps/runs/$1" | python3 -c 'import json,sys;print(json.load(sys.stdin)["state"])' 2>/dev/null; }
wait_state() { # id state
    for _ in $(seq 1 60); do
        [ "$(state "$1")" = "$2" ] && return 0
        sleep 0.2
    done
    return 1
}

SLOW=$(start_run 1 3)
LATE=$(start_run 2 0)
if wait_state "$LATE" expired && wait_state "$SLOW" "done" && ! grep -qx 2 "$TT_DIR/ran"; then
    test_passed "listen ttl - a run that waits in the queue longer than the ttl expires and does not run"
else
    test_failed "listen ttl - expired" "late=$(state "$LATE") slow=$(state "$SLOW") ran=$(tr '\n' ' ' < "$TT_DIR/ran") $(tail -10 "$TT_DIR/run.log")"
fi
FRESH=$(start_run 3 0)
if wait_state "$FRESH" "done"; then
    test_passed "listen ttl - a run that starts in time is done"
else
    test_failed "listen ttl - fresh" "state=$(state "$FRESH") $(tail -10 "$TT_DIR/run.log")"
fi

echo ""
echo "listener ttl E2E tests complete."
