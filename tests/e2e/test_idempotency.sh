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
# E2E: apiServer.idempotency. A repeated Idempotency-Key gets the first answer
# with no new run, the key with another body gets 422, and the key survives a
# restart of kdeps.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing apiServer.idempotency..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "idempotency - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

ID_DIR=$(mktemp -d)
trap 'rm -rf "$ID_DIR"' EXIT
mkdir -p "$ID_DIR/home" "$ID_DIR/data" "$ID_DIR/proj/resources"
PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
COUNT="$ID_DIR/runs.txt"
: > "$COUNT"
cat > "$ID_DIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: idempotency-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: $PORT
    routes: [{path: /charge, methods: [POST]}]
    idempotency: {ttl: 1h}
  scale: {min: 1, max: 1}
YAML
cat > "$ID_DIR/proj/resources/count.yaml" <<YAML
actionId: count
name: Count
component:
  name: exec
  with:
    command: "echo run >> $(to_native_path "$COUNT")"
YAML
cat > "$ID_DIR/proj/resources/reply.yaml" <<'YAML'
actionId: reply
name: Reply
flow: {requires: [count]}
apiResponse:
  success: true
  response:
    amount: "{{ get('amount') }}"
YAML

start_kdeps() {
    (cd "$ID_DIR/proj" && HOME="$ID_DIR/home" USERPROFILE="$(to_native_path "$ID_DIR/home")" \
        KDEPS_DATA_DIR="$(to_native_path "$ID_DIR/data")" "$KDEPS_BIN" run workflow.yaml > "$ID_DIR/run.log" 2>&1) &
    KPID=$!
    # kdeps moves to the next port when the chosen one is busy. Follow that port.
    if ! wait_for_kdeps_port "$PORT" 30 "$KPID" "$ID_DIR/run.log"; then
        return 1
    fi
    PORT="$KDEPS_BOUND_PORT"
    return 0
}
stop_kdeps() {
    pkill -P "$KPID" 2>/dev/null || true
    kill "$KPID" 2>/dev/null || true
    wait "$KPID" 2>/dev/null || true
}
charge() { # key body -> "code body" ; headers in $ID_DIR/h.txt
    curl -s -D "$ID_DIR/h.txt" -o "$ID_DIR/b.txt" -w '%{http_code}' --max-time 30 \
        -H "Idempotency-Key: $1" -H 'Content-Type: application/json' \
        -X POST --data "$2" "http://127.0.0.1:${PORT}/charge"
}
runs() { grep -c run "$COUNT" 2>/dev/null || echo 0; }

if ! start_kdeps; then
    test_failed "idempotency - kdeps run starts" "$(tail -20 "$ID_DIR/run.log")"
    return 0 2>/dev/null || exit 0
fi

C1=$(charge order-1 '{"amount":5}'); B1=$(cat "$ID_DIR/b.txt")
C2=$(charge order-1 '{"amount":5}'); B2=$(cat "$ID_DIR/b.txt")
if [ "$C1" = 200 ] && [ "$C2" = 200 ] && [ "$(runs)" = 1 ] && grep -qi '^Idempotent-Replayed: true' "$ID_DIR/h.txt" \
    && [ "$(echo "$B1" | python3 -c 'import json,sys;print(json.load(sys.stdin)["data"])')" = \
         "$(echo "$B2" | python3 -c 'import json,sys;print(json.load(sys.stdin)["data"])')" ]; then
    test_passed "idempotency - a repeated key gets the first answer and does not run again"
else
    test_failed "idempotency - replay" "codes $C1 $C2, runs $(runs), first $B1, second $B2"
fi

C3=$(charge order-1 '{"amount":9}')
if [ "$C3" = 422 ] && [ "$(runs)" = 1 ]; then
    test_passed "idempotency - the same key with another body gets 422"
else
    test_failed "idempotency - mismatch" "code $C3, runs $(runs), $(cat "$ID_DIR/b.txt")"
fi

C4=$(curl -s -o /dev/null -w '%{http_code}' --max-time 30 -H 'Content-Type: application/json' \
    -X POST --data '{"amount":5}' "http://127.0.0.1:${PORT}/charge")
if [ "$C4" = 200 ] && [ "$(runs)" = 2 ]; then
    test_passed "idempotency - a request with no key runs as usual"
else
    test_failed "idempotency - no key" "code $C4, runs $(runs)"
fi

stop_kdeps
if start_kdeps; then
    C5=$(charge order-1 '{"amount":5}')
    if [ "$C5" = 200 ] && [ "$(runs)" = 2 ]; then
        test_passed "idempotency - the key survives a restart of kdeps"
    else
        test_failed "idempotency - restart" "code $C5, runs $(runs), $(tail -10 "$ID_DIR/run.log")"
    fi
    stop_kdeps
else
    test_failed "idempotency - restart" "$(tail -20 "$ID_DIR/run.log")"
fi

echo ""
echo "idempotency E2E tests complete."
