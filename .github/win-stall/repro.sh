#!/bin/bash
# Temporary: reproduces the 300 s stall at `kill $SERVER_PID; wait $SERVER_PID`.
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export KDEPS_BIN="$ROOT/kdeps.exe"
source "$ROOT/tests/e2e/common.sh"
N="${1:-120}"
MODE="${2:-plain}"
STATE=$(mktemp)
TEST_DIR=$(mktemp -d)
mkdir -p "$TEST_DIR/resources"
WORKFLOW_FILE="$TEST_DIR/workflow.yaml"
cat > "$WORKFLOW_FILE" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: error-handling-test
  version: "1.0.0"
  targetActionId: errorHandler
deploy:
  apiServer:
    hostIp: "0.0.0.0"
    portNum: 3040
    routes:
      - path: /api/v1/error
        methods: [POST]
    cors:
      allowOrigins: ["*"]
  runtime:
    pythonVersion: "3.12"
YAML
cat > "$TEST_DIR/resources/error-handler.yaml" <<'YAML'
actionId: errorHandler
name: Error Handler
validations:
  methods: [POST]
  routes: [/api/v1/error]
apiResponse:
  success: true
  response:
    message: "ok"
YAML

dump() {
    echo "=== STALL DUMP: $1"
    echo "--- ps -ef"; ps -ef
    echo "--- trace tail"; tail -40 "$2"
    echo "--- Win32_Process (30s limit)"
    /usr/bin/timeout -k 5 30 powershell -NoProfile -Command "Get-CimInstance Win32_Process | Where-Object { \$_.Name -match 'bash|kdeps|sleep|taskkill|timeout|python|conhost|cat|tr' } | Select-Object ProcessId,ParentProcessId,Name,CreationDate,CommandLine | Format-Table -AutoSize -Wrap | Out-String -Width 300"
    echo "--- powershell rc=$?"
    echo "=== END DUMP"
}
(
    last=""
    while sleep 3; do
        read -r it ph ts tr < "$STATE" 2>/dev/null || continue
        [ -n "${ts:-}" ] || continue
        if [ $((EPOCHSECONDS - ts)) -gt 15 ] && [ "$it" != "$last" ]; then
            last=$it
            dump "iter $it phase $ph" "$tr"
        fi
    done
) &
MON=$!

slow=0
for i in $(seq 1 "$N"); do
    TRACE=$(mktemp)
    SERVER_LOG=$(mktemp)
    exec 9>>"$TRACE"
    BASH_XTRACEFD=9
    PS4='+$EPOCHREALTIME $BASHPID '
    echo "$i start $EPOCHSECONDS $TRACE" > "$STATE"
    timeout 60 "$KDEPS_BIN" run "$WORKFLOW_FILE" > "$SERVER_LOG" 2>&1 &
    SERVER_PID=$!
    if ! wait_for_kdeps_port 3040 20; then
        echo "iter $i: server did not start"; cat "$SERVER_LOG"
    fi
    curl -s -o /dev/null -X POST -H "Content-Type: application/json" -d '{}' http://127.0.0.1:3040/api/v1/error
    if [ "$MODE" = busy ]; then
        for _ in 1 2 3 4 5 6; do curl -s -o /dev/null http://127.0.0.1:3040/api/v1/nonexistent; done
    fi
    t1=$EPOCHREALTIME
    echo "$i kill $EPOCHSECONDS $TRACE" > "$STATE"
    set -x
    kill $SERVER_PID 2>/dev/null || true
    { set +x; } 2>/dev/null
    t2=$EPOCHREALTIME
    echo "$i wait $EPOCHSECONDS $TRACE" > "$STATE"
    wait $SERVER_PID 2>/dev/null || true
    t3=$EPOCHREALTIME
    echo "$i rm $EPOCHSECONDS $TRACE" > "$STATE"
    rm -f "$SERVER_LOG.keep"; cp "$SERVER_LOG" "$SERVER_LOG.keep" 2>/dev/null
    rm -f "$SERVER_LOG"
    t4=$EPOCHREALTIME
    echo "$i idle $EPOCHSECONDS $TRACE" > "$STATE"
    exec 9>&-
    unset BASH_XTRACEFD
    line=$(awk -v a="$t1" -v b="$t2" -v c="$t3" -v d="$t4" 'BEGIN{printf "kill=%.2f wait=%.2f rm=%.2f", b-a, c-b, d-c}')
    echo "iter $i pid=$SERVER_PID $line"
    if awk -v a="$t1" -v d="$t4" 'BEGIN{exit !(d-a > 10)}'; then
        slow=$((slow + 1))
        echo "=== SLOW iter $i: full trace"; cat "$TRACE"
        echo "--- server log"; cat "$SERVER_LOG.keep"
    fi
    rm -f "$TRACE" "$SERVER_LOG.keep"
done
builtin kill "$MON" 2>/dev/null
echo "slow iterations: $slow of $N"
