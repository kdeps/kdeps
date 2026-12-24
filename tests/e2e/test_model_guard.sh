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

# E2E: a local model server never outlives kdeps. It runs under a model
# guard, and stops models.linger (10s) after the last kdeps process that
# uses it exits: a normal exit, a kill -9, idle, and a kill -9 of the guard. A fake bot package stands in
# for PyBot, the model of a chat with no model.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the model guard..."
without_llm_override

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "model guard - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

MG_DIR=$(mktemp -d)
MG_PID=""
trap 'kill -9 $MG_PID 2>/dev/null; rm -rf "$MG_DIR"' EXIT
PB_DIRNAME=$(sed -n 's/^  dir: "\(.*\)"/\1/p' "$SCRIPT_DIR/../../assets/models/pybot.yaml")
mkdir -p "$MG_DIR/models/$PB_DIRNAME/bot" "$MG_DIR/repl/resources" "$MG_DIR/api/resources"
: > "$MG_DIR/models/$PB_DIRNAME/bot/__init__.py"
: > "$MG_DIR/models/$PB_DIRNAME/.kdeps-complete" # a full install
printf "def turn(text, memory):\n    return {'reply': 'PYBOT ' + text}\n" > "$MG_DIR/models/$PB_DIRNAME/bot/runtime.py"
PB_PORTFILE="$MG_DIR/models/$PB_DIRNAME.port"
PB_LOG="$MG_DIR/models/$PB_DIRNAME.server.log"
export KDEPS_MODELS_DIR="$MG_DIR/models" KDEPS_DEFAULT_BACKEND='' KDEPS_LLM_MODELS=''

# port_file_goes: wait up to 30s for the guard to remove its port file. It
# sends no request, so it does not reset the guard idle time.
port_file_goes() {
    for _ in $(seq 1 30); do
        [ -f "$PB_PORTFILE" ] || return 0
        sleep 1
    done
    return 1
}

model_up() { [ "$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 "http://127.0.0.1:$1/" 2>/dev/null)" != "000" ]; }

# model_stops PORT [any]: wait up to 30s for the server on PORT and its port
# file to go. With "any", only the server must go: on Windows a kill -9 can
# end the whole process tree, guard included, and a killed guard leaves its
# port file. kdeps tests a saved port before it uses it.
model_stops() {
    for _ in $(seq 1 30); do
        if ! model_up "$1" && { [ "${2:-}" = any ] || [ ! -f "$PB_PORTFILE" ]; }; then
            return 0
        fi
        sleep 1
    done
    return 1
}

cat > "$MG_DIR/chat.yaml" <<'EOF'
actionId: llm
name: Chat
chat:
  context:
    prompt: "{{ input('message') }}"
EOF

# 1. A normal exit: the prompt ends with /quit.
cp "$MG_DIR/chat.yaml" "$MG_DIR/repl/resources/llm.yaml"
cat > "$MG_DIR/repl/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: guard-repl
  version: "1.0.0"
  targetActionId: llm
deploy:
  input:
    sources: [interactive]
EOF
OUT=$(cd "$MG_DIR/repl" && printf 'hello\n/quit\n' | timeout 120 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
PORT=$(cat "$PB_PORTFILE" 2>/dev/null)
if ! echo "$OUT" | grep -q "PYBOT hello"; then
    test_failed "model guard - a chat answers from the guarded model" "$(echo "$OUT" | tail -15) server log: $(tail -20 "$PB_LOG" 2>/dev/null)"
elif [ -z "$PORT" ]; then
    test_passed "model guard - the model server stops after a normal exit"
elif model_stops "$PORT"; then
    test_passed "model guard - the model server stops after a normal exit"
else
    test_failed "model guard - the model server stops after a normal exit" "port $PORT still answers"
fi

# 2. kill -9: kdeps gets no chance to stop anything.
API_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
sed "s/input('message')/get('q')/" "$MG_DIR/chat.yaml" > "$MG_DIR/api/resources/llm.yaml"
cat > "$MG_DIR/api/resources/resp.yaml" <<'EOF'
actionId: resp
name: Reply
flow:
  requires: [llm]
apiResponse:
  success: true
  response: "{{ get('llm') }}"
EOF
cat > "$MG_DIR/api/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: guard-api
  version: "1.0.0"
  targetActionId: resp
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: ${API_PORT}
    routes:
      - path: /hi
        methods: [GET]
  scale:
    min: 1
    max: 1
EOF
"$KDEPS_BIN" run "$MG_DIR/api/workflow.yaml" > "$MG_DIR/api.log" 2>&1 &
MG_PID=$!
if wait_for_kdeps_port "$API_PORT" 60 "$MG_PID" "$MG_DIR/api.log"; then
    RESP=$(curl -s --max-time 60 "http://127.0.0.1:${API_PORT}/hi?q=hello" 2>&1)
    PORT=$(cat "$PB_PORTFILE" 2>/dev/null)
    kill -9 "$MG_PID" 2>/dev/null
    wait "$MG_PID" 2>/dev/null
    MG_PID=""
    if ! echo "$RESP" | grep -q 'PYBOT hello' || [ -z "$PORT" ]; then
        test_failed "model guard - the model server stops after kill -9" "resp=$RESP port=$PORT log=$(tail -15 "$MG_DIR/api.log") server log: $(tail -20 "$PB_LOG" 2>/dev/null)"
    elif model_stops "$PORT" any; then
        test_passed "model guard - the model server stops after kill -9"
    else
        test_failed "model guard - the model server stops after kill -9" \
            "port $PORT still answers; log=$(tail -15 "$MG_DIR/api.log")"
    fi
else
    fail_server_startup "model guard - the API failed to start" "$MG_DIR/api.log"
fi

# 3. models.idle: the server stops with no request while kdeps still runs,
#    and the next request loads it again.
IDLE_ASSETS="$MG_DIR/assets"
mkdir -p "$IDLE_ASSETS"
for f in "$KDEPS_ASSETS_SRC"/*; do [ "$(basename "$f")" = defaults ] || ln -s "$f" "$IDLE_ASSETS/"; done
cp -R "$KDEPS_ASSETS_SRC/defaults" "$IDLE_ASSETS/defaults"
sed -i.bak 's/^  idle: "30m"/  idle: "3s"/' "$IDLE_ASSETS/defaults/executors.yaml"
KDEPS_ASSETS_DIR="$MG_DIR/store" KDEPS_ASSETS_SRC="$IDLE_ASSETS" "$KDEPS_BIN" run "$MG_DIR/api/workflow.yaml" > "$MG_DIR/idle.log" 2>&1 &
MG_PID=$!
if wait_for_kdeps_port "$API_PORT" 60 "$MG_PID" "$MG_DIR/idle.log"; then
    RESP=$(curl -s --max-time 60 "http://127.0.0.1:${API_PORT}/hi?q=one" 2>&1)
    PORT=$(cat "$PB_PORTFILE" 2>/dev/null)
    if [ -n "$PORT" ] && echo "$RESP" | grep -q 'PYBOT one' && port_file_goes && ! model_up "$PORT"; then
        RESP=$(curl -s --max-time 60 "http://127.0.0.1:${API_PORT}/hi?q=two" 2>&1)
        if echo "$RESP" | grep -q 'PYBOT two'; then
            test_passed "model guard - idle stops the server, and the next request loads it again"
        else
            test_failed "model guard - idle stops the server, and the next request loads it again" "resp=$RESP log=$(tail -15 "$MG_DIR/idle.log")"
        fi
    else
        test_failed "model guard - idle stops the server, and the next request loads it again" "resp=$RESP port=$PORT log=$(tail -15 "$MG_DIR/idle.log")"
    fi
    kill "$MG_PID" 2>/dev/null
    wait "$MG_PID" 2>/dev/null
    MG_PID=""
else
    fail_server_startup "model guard - the idle API failed to start" "$MG_DIR/idle.log"
fi

# 4. kill -9 of the guard itself: its server and every child stop.
case "$(uname -s)" in
MINGW* | MSYS* | CYGWIN*)
    # Git Bash has no pgrep; the job object stops the server on Windows.
    test_skipped "model guard - the server stops when its guard is killed - no pgrep"
    ;;
*)
    "$KDEPS_BIN" run "$MG_DIR/api/workflow.yaml" > "$MG_DIR/guard.log" 2>&1 &
    MG_PID=$!
    if wait_for_kdeps_port "$API_PORT" 60 "$MG_PID" "$MG_DIR/guard.log"; then
        RESP=$(curl -s --max-time 60 "http://127.0.0.1:${API_PORT}/hi?q=hello" 2>&1)
        PORT=$(cat "$PB_PORTFILE" 2>/dev/null)
        GUARD=$(pgrep -f "model-guard --listen 127.0.0.1:${PORT}" | head -n 1)
        KIDS=$(pgrep -P "$GUARD" 2>/dev/null | tr '\n' ' ')
        kill -9 "$GUARD" 2>/dev/null
        LEFT="$KIDS"
        for _ in $(seq 1 20); do
            LEFT=""
            for k in $KIDS; do kill -0 "$k" 2>/dev/null && LEFT="$LEFT $k"; done
            [ -z "$LEFT" ] && break
            sleep 0.5
        done
        if [ -z "$GUARD" ] || [ -z "$KIDS" ]; then
            test_failed "model guard - the server stops when its guard is killed" "resp=$RESP port=$PORT guard=$GUARD kids=$KIDS"
        elif [ -z "$LEFT" ]; then
            test_passed "model guard - the server stops when its guard is killed"
        else
            test_failed "model guard - the server stops when its guard is killed" "still up: $LEFT"
            # shellcheck disable=SC2086 # one PID per word
            kill -9 $LEFT 2>/dev/null
        fi
        kill "$MG_PID" 2>/dev/null
        wait "$MG_PID" 2>/dev/null
        MG_PID=""
    else
        fail_server_startup "model guard - the guard API failed to start" "$MG_DIR/guard.log"
    fi
    ;;
esac

restore_llm_override
echo ""
echo "model guard E2E tests complete."
