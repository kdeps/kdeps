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

# E2E: kdeps run scales a workflow to zero on one machine. The front holds
# the port, stops the workflow after deploy.scale.idle, and the next request
# starts it again within the cold start budget. A webhook listener wakes it
# too, and a stop finishes the events that got a 202. A schedule wakes it at
# each tick. A fixed count serves
# directly. kdeps validate rejects
# scale.min 0 when no request can wake the workflow.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing deploy.scale on one machine..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Run scale - python3 not available"
    return 0 2>/dev/null || exit 0
fi

free_port() {
    python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()'
}

# write_scale_wf DIR SCALE_BLOCK: an API workflow on a free port (SC_PORT).
write_scale_wf() {
    local dir="$1" scale="$2"
    SC_PORT=$(free_port)
    mkdir -p "$dir/resources"
    cat > "$dir/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: scale-e2e
  version: "1.0.0"
  targetActionId: a
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${SC_PORT}
    routes:
      - path: /hi
        methods: [GET]
${scale}
EOF
    cat > "$dir/resources/a.yaml" <<'EOF'
actionId: a
name: A
apiResponse:
  success: true
  response: scale-ok
EOF
}

# wait_log FILE TEXT COUNT SECONDS: wait until TEXT is in FILE COUNT times.
wait_log() {
    local i
    for i in $(seq 1 "$4"); do
        [ "$(grep -c "$2" "$1" 2>/dev/null)" -ge "$3" ] && return 0
        sleep 1
    done
    return 1
}

Z_DIR=$(mktemp -d)
F_DIR=$(mktemp -d)
V_DIR=$(mktemp -d)
H_DIR=$(mktemp -d)
M_DIR=$(mktemp -d)
J_DIR=$(mktemp -d)
S_DIR=$(mktemp -d)
S_PID=""
Z_PID=""
F_PID=""
H_PID=""
M_PID=""
J_PID=""
trap 'kill $Z_PID $F_PID $H_PID $M_PID $J_PID $S_PID 2>/dev/null; rm -rf "$Z_DIR" "$F_DIR" "$V_DIR" "$H_DIR" "$M_DIR" "$J_DIR" "$S_DIR"' EXIT

# Scale to zero: start, idle stop, wake again.
write_scale_wf "$Z_DIR" "  scale:
    idle: 2s"
"$KDEPS_BIN" run "$Z_DIR/workflow.yaml" > "$Z_DIR/log" 2>&1 &
Z_PID=$!
if wait_for_kdeps_port "$SC_PORT" 30 "$Z_PID" "$Z_DIR/log"; then
    PORT="$KDEPS_BOUND_PORT"
    RESP=$(curl -s --max-time 30 "http://127.0.0.1:${PORT}/hi" 2>&1)
    if echo "$RESP" | grep -q 'scale-ok' && grep -q 'Scale to zero on' "$Z_DIR/log"; then
        test_passed "Run scale - the front serves the workflow"
    else
        test_failed "Run scale - the front serves the workflow" "resp=$RESP log=$(tail -20 "$Z_DIR/log")"
    fi
    if wait_log "$Z_DIR/log" 'No request for 2s: stopping the workflow' 1 20; then
        test_passed "Run scale - idle stops the workflow"
    else
        test_failed "Run scale - idle stops the workflow" "$(tail -20 "$Z_DIR/log")"
    fi
    HEALTH=$(curl -s --max-time 10 "http://127.0.0.1:${PORT}/health" 2>&1)
    sleep 1
    if echo "$HEALTH" | grep -q '"status":"ok"' && [ "$(grep -c 'Starting the workflow' "$Z_DIR/log")" = "1" ]; then
        test_passed "Run scale - a health check gets an answer and does not wake the workflow"
    else
        test_failed "Run scale - a health check does not wake the workflow" "resp=$HEALTH log=$(tail -20 "$Z_DIR/log")"
    fi
    OUT=$(curl -s --max-time 60 -w '\n%{time_total}' "http://127.0.0.1:${PORT}/hi" 2>&1)
    RESP=$(echo "$OUT" | head -n 1)
    WAKE_SECS=$(echo "$OUT" | tail -n 1)
    if echo "$RESP" | grep -q 'scale-ok' && wait_log "$Z_DIR/log" 'Starting the workflow' 2 5; then
        test_passed "Run scale - the next request starts the workflow again"
    else
        test_failed "Run scale - the next request starts the workflow again" "resp=$RESP log=$(tail -20 "$Z_DIR/log")"
    fi
    # Cold start guard: the request that wakes the workflow gets its reply
    # in COLD_START_MAX seconds (about 0.7s on a laptop).
    COLD_START_MAX="${KDEPS_E2E_COLD_START_MAX:-5}"
    echo "  Cold start: ${WAKE_SECS}s (max ${COLD_START_MAX}s)"
    if awk -v t="$WAKE_SECS" -v m="$COLD_START_MAX" 'BEGIN { exit !(t > 0 && t <= m) }' \
        && grep -q 'The workflow started in' "$Z_DIR/log"; then
        test_passed "Run scale - cold start is ${COLD_START_MAX}s or less"
    else
        test_failed "Run scale - cold start is ${COLD_START_MAX}s or less" "wake=${WAKE_SECS}s log=$(tail -20 "$Z_DIR/log")"
    fi
    # Requests that arrive together during a wake share one start, and each
    # gets its reply.
    if wait_log "$Z_DIR/log" 'No request for 2s: stopping the workflow' 2 20; then
        BURST=()
        for i in 1 2 3 4 5 6; do
            curl -s --max-time 60 "http://127.0.0.1:${PORT}/hi" >"$Z_DIR/burst.$i" 2>&1 &
            BURST+=("$!")
        done
        wait "${BURST[@]}"
        OK=$(grep -l 'scale-ok' "$Z_DIR"/burst.* | wc -l | tr -d ' ')
        STARTS=$(grep -c 'Starting the workflow' "$Z_DIR/log")
        if [ "$OK" = 6 ] && [ "$STARTS" = 3 ]; then
            test_passed "Run scale - overlapping requests during a wake share one start"
        else
            test_failed "Run scale - overlapping requests during a wake share one start" \
                "replies=$OK starts=$STARTS log=$(tail -20 "$Z_DIR/log")"
        fi
    else
        test_failed "Run scale - overlapping requests during a wake share one start" "no second idle stop: $(tail -20 "$Z_DIR/log")"
    fi
    kill "$Z_PID" 2>/dev/null
    wait "$Z_PID" 2>/dev/null
    Z_PID=""
    if command -v pgrep &> /dev/null && [[ "$(uname -s)" != MINGW* && "$(uname -s)" != MSYS* ]]; then
        sleep 2
        if pgrep -f "run $Z_DIR/workflow.yaml" > /dev/null; then
            test_failed "Run scale - stopping kdeps run stops the workflow" "$(pgrep -fl "run $Z_DIR/workflow.yaml")"
        else
            test_passed "Run scale - stopping kdeps run stops the workflow"
        fi
    fi
else
    fail_server_startup "Run scale - the front failed to start" "$Z_DIR/log"
fi

# A fixed count serves directly, with no front.
write_scale_wf "$F_DIR" "  scale:
    min: 1
    max: 1"
"$KDEPS_BIN" run "$F_DIR/workflow.yaml" > "$F_DIR/log" 2>&1 &
F_PID=$!
if wait_for_kdeps_port "$SC_PORT" 30 "$F_PID" "$F_DIR/log"; then
    RESP=$(curl -s --max-time 30 "http://127.0.0.1:${KDEPS_BOUND_PORT}/hi" 2>&1)
    if echo "$RESP" | grep -q 'scale-ok' && ! grep -q 'Scale to zero on' "$F_DIR/log"; then
        test_passed "Run scale - min equal to max serves with no front"
    else
        test_failed "Run scale - min equal to max serves with no front" "resp=$RESP log=$(tail -20 "$F_DIR/log")"
    fi
else
    fail_server_startup "Run scale - the fixed server failed to start" "$F_DIR/log"
fi

# A webhook listener wakes the workflow. Each run takes 2s (the mock model
# sleeps on SLOW) and idle is 1s, so the idle stop comes while runs are in
# progress: kdeps finishes them before the worker exits.
H_PORT=$(free_port)
mkdir -p "$H_DIR/resources"
cat > "$H_DIR/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: scale-hook-e2e
  version: "1.0.0"
  targetActionId: slow
deploy:
  input:
    listen:
      - id: hook
        webhook:
          addr: "127.0.0.1:${H_PORT}"
          path: /in
  scale:
    idle: 1s
EOF
cat > "$H_DIR/resources/slow.yaml" <<'EOF'
actionId: slow
name: Slow
chat:
  model:
    name: fake
  context:
    prompt: "SLOW {{ input('n') }}"
EOF
post_hook() {
    curl -s -o /dev/null -w '%{http_code}' --max-time 30 -H 'Content-Type: application/json' \
        -d "{\"n\":\"$1\"}" "http://127.0.0.1:${H_PORT}/in" 2>&1
}
"$KDEPS_BIN" run "$H_DIR/workflow.yaml" > "$H_DIR/log" 2>&1 &
H_PID=$!
# The front starts the workflow once at boot, and idle stops it after 1s.
# Wait for that stop first, so the events below wake a stopped workflow and
# the stop they are checked against is theirs, not the boot one (a slow
# runner posts more than 1s after boot).
if wait_log "$H_DIR/log" 'Scale to zero on' 1 30 \
    && wait_log "$H_DIR/log" 'No request for 1s: stopping the workflow' 1 20; then
    CODES="$(post_hook a) $(post_hook b)"
    # The worker reports busy while the events run, so the idle stop comes
    # after both events finished. The worker writes each result line before it
    # reports idle, and the front writes the stop line at least 1s after that,
    # both to the same log: the result lines come first in it.
    STOP_RE='No request for 1s: stopping the workflow'
    if [ "$CODES" = "202 202" ] && wait_log "$H_DIR/log" 'SLOW-DONE' 2 20 \
        && wait_log "$H_DIR/log" "$STOP_RE" 2 20 \
        && [ "$(grep -n 'SLOW-DONE a' "$H_DIR/log" | head -n 1 | cut -d: -f1)" -lt \
            "$(grep -n "$STOP_RE" "$H_DIR/log" | sed -n 2p | cut -d: -f1)" ] \
        && [ "$(grep -n 'SLOW-DONE b' "$H_DIR/log" | head -n 1 | cut -d: -f1)" -lt \
            "$(grep -n "$STOP_RE" "$H_DIR/log" | sed -n 2p | cut -d: -f1)" ]; then
        test_passed "Run scale - a webhook wakes the workflow, and its events finish before the idle stop"
    else
        test_failed "Run scale - a webhook wakes the workflow, and its events finish before the idle stop" \
            "codes=$CODES log=$(tail -30 "$H_DIR/log")"
    fi
    # The worker exits after its events; the next webhook starts it again
    # (the third start: boot, events a and b, event c).
    sleep 1
    CODE=$(post_hook c)
    if [ "$CODE" = "202" ] && wait_log "$H_DIR/log" 'SLOW-DONE' 3 30 \
        && wait_log "$H_DIR/log" 'Starting the workflow' 3 5; then
        test_passed "Run scale - the next webhook starts the workflow again"
    else
        test_failed "Run scale - the next webhook starts the workflow again" "code=$CODE log=$(tail -30 "$H_DIR/log")"
    fi
    # A 202 names the run. After an idle stop, the next worker answers its
    # state from disk: GET /_kdeps/runs/<id> wakes the workflow.
    RUN_ID=$(curl -s --max-time 30 -H 'Content-Type: application/json' -d '{"n":"d"}' \
        "http://127.0.0.1:${H_PORT}/in" | python3 -c 'import json,sys;print(json.load(sys.stdin)["run"])' 2>/dev/null)
    STOPS=$(grep -c 'No request for 1s: stopping the workflow' "$H_DIR/log")
    STATE=""
    if [ -n "$RUN_ID" ] && wait_log "$H_DIR/log" 'No request for 1s: stopping the workflow' $((STOPS + 1)) 30; then
        sleep 1
        STATE=$(curl -s --max-time 30 "http://127.0.0.1:${H_PORT}/_kdeps/runs/${RUN_ID}" \
            | python3 -c 'import json,sys;print(json.load(sys.stdin)["state"])' 2>/dev/null)
    fi
    if [ "$STATE" = "done" ]; then
        test_passed "Run scale - a 202 names the run, and its state survives an idle stop"
    else
        test_failed "Run scale - a 202 names the run, and its state survives an idle stop" \
            "run=$RUN_ID state=$STATE log=$(tail -20 "$H_DIR/log")"
    fi
    # Accept: text/event-stream streams the run through the front: its step
    # events while it runs (the chat takes 2s), then its state.
    RUN_ID=$(curl -s --max-time 30 -H 'Content-Type: application/json' -d '{"n":"e"}' \
        "http://127.0.0.1:${H_PORT}/in" | python3 -c 'import json,sys;print(json.load(sys.stdin)["run"])' 2>/dev/null)
    curl -s -N --max-time 60 -H 'Accept: text/event-stream' \
        "http://127.0.0.1:${H_PORT}/_kdeps/runs/${RUN_ID}" > "$H_DIR/sse.txt" 2>&1
    if grep -q '^event: step' "$H_DIR/sse.txt" && grep -q '"event":"resource.completed"' "$H_DIR/sse.txt" \
        && tail -n 3 "$H_DIR/sse.txt" | grep -q '"state":"done"'; then
        test_passed "Run scale - a run streams its steps, then its state"
    else
        test_failed "Run scale - a run streams its steps, then its state" "run=$RUN_ID sse=$(cat "$H_DIR/sse.txt")"
    fi
    # A front that dies (SIGKILL) closes the stop connection: its worker stops.
    kill -9 "$H_PID" 2>/dev/null
    wait "$H_PID" 2>/dev/null
    H_PID=""
    if command -v pgrep &> /dev/null && [[ "$(uname -s)" != MINGW* && "$(uname -s)" != MSYS* ]]; then
        GONE=""
        for _ in $(seq 1 15); do
            if ! pgrep -f "run $H_DIR/workflow.yaml" > /dev/null; then GONE=1; break; fi
            sleep 1
        done
        if [ -n "$GONE" ]; then
            test_passed "Run scale - a killed front stops the workflow"
        else
            test_failed "Run scale - a killed front stops the workflow" "$(pgrep -fl "run $H_DIR/workflow.yaml")"
            pkill -f "run $H_DIR/workflow.yaml" 2>/dev/null
        fi
    fi
else
    fail_server_startup "Run scale - the webhook front failed to start" "$H_DIR/log"
fi

# A job finishes before an idle stop. A webhook starts a run that works for
# 5s (longer than idle: 1s), then commits to a git repo, as an agent loop
# commits at the end of its last round. kdeps stops the worker only after
# the commit.
J_PORT=$(free_port)
J_REPO="$J_DIR/repo"
mkdir -p "$J_DIR/wf/resources" "$J_REPO"
git -C "$J_REPO" init -q
cat > "$J_DIR/wf/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: scale-job-e2e
  version: "1.0.0"
  targetActionId: job
deploy:
  input:
    listen:
      - id: hook
        webhook:
          addr: "127.0.0.1:${J_PORT}"
          path: /job
  scale:
    min: 0
    idle: 1s
EOF
cat > "$J_DIR/wf/resources/job.yaml" <<EOF
actionId: job
name: Job
component:
  name: exec
  with:
    # No quotes: Windows runs the command with cmd /C, which keeps single quotes.
    command: "sleep 5 && git -C $(to_native_path "$J_REPO") -c user.name=e2e -c user.email=e2e@example.invalid commit -q --allow-empty -m job-done"
    timeout: 60s
EOF
"$KDEPS_BIN" run "$J_DIR/wf/workflow.yaml" > "$J_DIR/log" 2>&1 &
J_PID=$!
# The first idle stop follows the start check; the webhook then wakes a new worker.
if wait_log "$J_DIR/log" 'Scale to zero on' 1 30 && wait_log "$J_DIR/log" 'No request for 1s: stopping the workflow' 1 30; then
    sleep 1
    CODE=$(curl -s -o /dev/null -w '%{http_code}' --max-time 30 -H 'Content-Type: application/json' \
        -d '{"task":"scan"}' "http://127.0.0.1:${J_PORT}/job" 2>&1)
    COMMITTED_AT_STOP=""
    for _ in $(seq 1 150); do
        if [ "$(grep -c 'No request for 1s: stopping the workflow' "$J_DIR/log")" -ge 2 ]; then
            COMMITTED_AT_STOP=$(git -C "$J_REPO" log --format=%s 2>/dev/null | head -n 1)
            break
        fi
        sleep 0.2
    done
    if [ "$CODE" = "202" ] && [ "$COMMITTED_AT_STOP" = "job-done" ]; then
        test_passed "Run scale - an idle stop waits for the job to finish (the commit is in)"
    else
        test_failed "Run scale - an idle stop waits for the job to finish (the commit is in)" \
            "code=$CODE commit at stop='$COMMITTED_AT_STOP' log=$(tail -20 "$J_DIR/log")"
    fi
    kill "$J_PID" 2>/dev/null
    wait "$J_PID" 2>/dev/null
    J_PID=""
else
    fail_server_startup "Run scale - the job front failed to start" "$J_DIR/log"
fi

# The model server outlives an idle stop: the next worker reuses it, so a
# wake does not load the model again. Stopping kdeps run stops it. A fake
# bot package stands in for PyBot, the model of a chat with no model.
without_llm_override
PB_DIRNAME=$(sed -n 's/^  dir: "\(.*\)"/\1/p' "$SCRIPT_DIR/../../assets/models/pybot.yaml")
mkdir -p "$M_DIR/models/$PB_DIRNAME/bot"
: > "$M_DIR/models/$PB_DIRNAME/bot/__init__.py"
: > "$M_DIR/models/$PB_DIRNAME/.kdeps-complete" # a full install
printf "def turn(text, memory):\n    return {'reply': 'PYBOT ' + text}\n" > "$M_DIR/models/$PB_DIRNAME/bot/runtime.py"
PB_PORTFILE="$M_DIR/models/$PB_DIRNAME.port"
write_scale_wf "$M_DIR/wf" "  scale:
    idle: 2s"
sed -i.bak 's/^  targetActionId: a$/  targetActionId: resp/' "$M_DIR/wf/workflow.yaml"
cat > "$M_DIR/wf/resources/a.yaml" <<'EOF'
actionId: a
name: Chat
chat:
  context:
    prompt: "{{ get('q') }}"
EOF
cat > "$M_DIR/wf/resources/resp.yaml" <<'EOF'
actionId: resp
name: Reply
flow:
  requires: [a]
apiResponse:
  success: true
  response: "{{ get('a') }}"
EOF
ask_model() { curl -s --max-time 60 "http://127.0.0.1:${SC_PORT}/hi?q=$1" 2>&1; }
model_up() { [ "$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 "http://127.0.0.1:$1/" 2>/dev/null)" != "000" ]; }
KDEPS_MODELS_DIR="$M_DIR/models" KDEPS_DEFAULT_BACKEND= KDEPS_LLM_MODELS= \
    "$KDEPS_BIN" run "$M_DIR/wf/workflow.yaml" > "$M_DIR/log" 2>&1 &
M_PID=$!
if wait_for_kdeps_port "$SC_PORT" 60 "$M_PID" "$M_DIR/log"; then
    RESP=$(ask_model hello)
    MP1=$(cat "$PB_PORTFILE" 2>/dev/null)
    if echo "$RESP" | grep -q 'PYBOT hello' && wait_log "$M_DIR/log" 'the model server stays up' 1 20 \
        && sleep 1 && [ -n "$MP1" ] && model_up "$MP1"; then
        RESP=$(ask_model again)
        MP2=$(cat "$PB_PORTFILE" 2>/dev/null)
        if echo "$RESP" | grep -q 'PYBOT again' && [ "$MP1" = "$MP2" ] \
            && wait_log "$M_DIR/log" 'Starting the workflow' 2 5; then
            test_passed "Run scale - the next worker reuses the model server"
        else
            test_failed "Run scale - the next worker reuses the model server" \
                "resp=$RESP port1=$MP1 port2=$MP2 log=$(tail -20 "$M_DIR/log")"
        fi
    else
        test_failed "Run scale - the model server stays up after an idle stop" \
            "resp=$RESP port=$MP1 log=$(tail -20 "$M_DIR/log")"
    fi
    kill "$M_PID" 2>/dev/null
    wait "$M_PID" 2>/dev/null
    M_PID=""
    # On Windows, kill is a hard kill: the model guard then stops the server
    # after models.linger (10s), when the front's lease is gone.
    for _ in $(seq 1 30); do
        { [ -n "$MP1" ] && model_up "$MP1"; } || break
        sleep 1
    done
    if [ -n "$MP1" ] && ! model_up "$MP1" && [ ! -f "$PB_PORTFILE" ]; then
        test_passed "Run scale - stopping kdeps run stops the model server"
    else
        test_failed "Run scale - stopping kdeps run stops the model server" \
            "port=$MP1 portfile=$(cat "$PB_PORTFILE" 2>/dev/null) log=$(tail -20 "$M_DIR/log")"
    fi
else
    fail_server_startup "Run scale - the model front failed to start" "$M_DIR/log"
fi
restore_llm_override

# A schedule wakes the workflow from zero. The front keeps the timer.
# The interval is 12s and idle is 1s, so a slow tick still ends more than
# one idle period before the next tick. The worker stops, and the next tick
# starts it again.
mkdir -p "$S_DIR/resources"
cat > "$S_DIR/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: scale-schedule-e2e
  version: "1.0.0"
  targetActionId: tick
deploy:
  input:
    listen:
      - id: tick
        schedule:
          every: 12s
          event: {task: scan}
  scale:
    min: 0
    max: 1
    idle: 1s
EOF
cat > "$S_DIR/resources/tick.yaml" <<'EOF'
actionId: tick
name: Tick
apiResponse:
  success: true
  response:
    task: "{{ input('task') }}"
EOF
"$KDEPS_BIN" run "$S_DIR/workflow.yaml" > "$S_DIR/log" 2>&1 &
S_PID=$!
if wait_log "$S_DIR/log" 'Scale to zero:' 1 30; then
    if wait_log "$S_DIR/log" '\[listen tick\] {"task":"scan"}' 2 45 \
        && [ "$(grep -c 'Starting the workflow' "$S_DIR/log")" -ge 3 ] \
        && wait_log "$S_DIR/log" 'No request for 1s: stopping the workflow' 2 10; then
        test_passed "Run scale - a schedule wakes the stopped workflow at each tick"
    else
        test_failed "Run scale - a schedule wakes the stopped workflow at each tick" "$(tail -30 "$S_DIR/log")"
    fi
else
    fail_server_startup "Run scale - the schedule front failed to start" "$S_DIR/log"
fi
kill "$S_PID" 2>/dev/null
wait "$S_PID" 2>/dev/null
S_PID=""

# kdeps validate rejects scale.min 0 with no HTTP server.
mkdir -p "$V_DIR/resources"
cat > "$V_DIR/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: scale-validate
  version: "1.0.0"
  targetActionId: a
deploy:
  scale:
    max: 3
EOF
cat > "$V_DIR/resources/a.yaml" <<'EOF'
actionId: a
name: A
apiResponse:
  success: true
  response: ok
EOF
if OUT=$("$KDEPS_BIN" validate "$V_DIR/workflow.yaml" 2>&1); then
    test_failed "Run scale - validate rejects scale.min 0 with no server" "validate passed: $OUT"
elif echo "$OUT" | grep -q 'scale to zero needs apiServer or webServer'; then
    test_passed "Run scale - validate rejects scale.min 0 with no server"
else
    test_failed "Run scale - validate rejects scale.min 0 with no server" "$OUT"
fi
