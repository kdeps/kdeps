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

# E2E: fault injection. helpers/fault_server.py fails on purpose (503s,
# dropped connections, bodies that are not JSON, responses that never come)
# and these checks show what a workflow does then:
#   - http_request retries a 503 and a POST sends its body again
#   - a refused connection and a timeout reach onError (with or without failOnError)
#   - the API server keeps serving through failed requests, in parallel
#   - SIGTERM lets a request in flight finish; deploy.limits.drain and a
#     second signal end it (POSIX only)
#   - a chat retries a 503, a dropped connection and a body that is not JSON
#   - a chat that gets no answer stops at its timeout and falls back
# docs/v2/reference/reliability.md describes the same behavior.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing fault injection..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "reliability faults - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

RF_DIR=$(mktemp -d)
RF_FAULT_PID=""
RF_KDEPS_PID=""
rf_cleanup() {
    [ -n "$RF_KDEPS_PID" ] && kill "$RF_KDEPS_PID" > /dev/null 2>&1
    [ -n "$RF_FAULT_PID" ] && kill "$RF_FAULT_PID" > /dev/null 2>&1
    wait "$RF_KDEPS_PID" "$RF_FAULT_PID" 2> /dev/null
    rm -rf "$RF_DIR"
}
trap rf_cleanup EXIT

python3 "$SCRIPT_DIR/helpers/fault_server.py" "$(to_native_path "$RF_DIR/fault.port")" > /dev/null 2>&1 &
RF_FAULT_PID=$!
for _ in $(seq 1 50); do
    [ -s "$RF_DIR/fault.port" ] && break
    sleep 0.1
done
RF_FAULT="http://127.0.0.1:$(cat "$RF_DIR/fault.port" 2> /dev/null)"

rf_count() { command curl -s "$RF_FAULT/count/$1" | python3 -c 'import json,sys;print(json.load(sys.stdin)["count"])'; }

rf_now() { python3 -c 'import time;print(time.time())'; }
rf_since() { python3 -c "import time;print(round(time.time()-$1,1))"; }

# --- http_request, one run each ------------------------------------------

mkdir -p "$RF_DIR/http" "$RF_DIR/home"
cat > "$RF_DIR/http/workflow.yaml" << YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: reliability-http
  version: "1.0.0"
  targetActionId: done
resources:
  - actionId: flakyGet
    name: GET a 503 twice
    component:
      name: http_request
      with:
        url: "$RF_FAULT/flaky/2/get/x"
        failOnError: true
        retry: {maxAttempts: 3, backoff: 50ms, retryOn: [503]}
  - actionId: flakyPost
    name: POST a 503 once
    component:
      name: http_request
      with:
        method: POST
        url: "$RF_FAULT/flaky/1/post/x"
        data: {hello: world}
        failOnError: true
        retry: {maxAttempts: 3, backoff: 50ms, retryOn: [503]}
  - actionId: refused
    name: A port that refuses
    component:
      name: http_request
      with:
        url: "http://127.0.0.1:1/x"
        failOnError: true
    flow:
      onError: {action: continue, fallback: {status: degraded}}
  - actionId: refusedPlain
    name: A port that refuses, without failOnError
    component:
      name: http_request
      with:
        url: "http://127.0.0.1:1/x"
    flow:
      onError: {action: continue, fallback: {status: degraded}}
  - actionId: stalled
    name: An answer that never comes
    component:
      name: http_request
      with:
        url: "$RF_FAULT/hang/30/stall/x"
        timeout: 1s
        failOnError: true
    flow:
      onError: {action: continue, fallback: {status: timeout}}
  - actionId: done
    name: Report
    flow:
      requires: [flakyGet, flakyPost, refused, refusedPlain, stalled]
    component:
      name: exec
      with:
        command: >-
          echo "GET={{ output('flakyGet').statusCode }}
          POST={{ output('flakyPost').statusCode }}
          REFUSED={{ output('refused').status }}
          REFUSED_PLAIN={{ output('refusedPlain').status }}
          STALLED={{ output('stalled').status }}"
YAML

RF_START=$(rf_now)
(cd "$RF_DIR/http" && HOME="$RF_DIR/home" USERPROFILE="$(to_native_path "$RF_DIR/home")" \
    timeout 120 "$KDEPS_BIN" run workflow.yaml > "$RF_DIR/http.log" 2>&1)
RF_TOOK=$(rf_since "$RF_START")
RF_LOG=$(tr -d '\r' < "$RF_DIR/http.log")

if echo "$RF_LOG" | grep -q "GET=200" && [ "$(rf_count get)" = "3" ]; then
    test_passed "reliability faults - http_request retries two 503s and gets the 200"
else
    test_failed "reliability faults - http_request 503 retry" "count=$(rf_count get) $(echo "$RF_LOG" | tail -8)"
fi
if echo "$RF_LOG" | grep -q "POST=200" && [ "$(rf_count post)" = "2" ]; then
    test_passed "reliability faults - a retried POST sends its body again"
else
    test_failed "reliability faults - POST retry" "count=$(rf_count post) $(echo "$RF_LOG" | tail -8)"
fi
if echo "$RF_LOG" | grep -q "REFUSED=degraded"; then
    test_passed "reliability faults - a refused connection reaches onError and falls back"
else
    test_failed "reliability faults - refused connection" "$(echo "$RF_LOG" | tail -8)"
fi
# No response is a failure even without failOnError (that flag is for 4xx/5xx).
if echo "$RF_LOG" | grep -q "REFUSED_PLAIN=degraded"; then
    test_passed "reliability faults - a refused connection fails the step without failOnError"
else
    test_failed "reliability faults - refused connection without failOnError" "$(echo "$RF_LOG" | tail -8)"
fi
if echo "$RF_LOG" | grep -q "STALLED=timeout" && python3 -c "import sys;sys.exit(0 if $RF_TOOK < 30 else 1)"; then
    test_passed "reliability faults - a stalled upstream stops at its timeout and falls back (${RF_TOOK}s)"
else
    test_failed "reliability faults - stalled upstream" "took=${RF_TOOK}s $(echo "$RF_LOG" | tail -8)"
fi

# --- the API server under failures ----------------------------------------

RF_PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
mkdir -p "$RF_DIR/api"
cat > "$RF_DIR/api/workflow.yaml" << YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: reliability-api
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: $RF_PORT
    routes:
      - path: /ok
        methods: [GET]
      - path: /broken
        methods: [GET]
      - path: /slow
        methods: [GET]
resources:
  - actionId: broken
    name: Broken upstream
    validations:
      routes: [/broken]
    component:
      name: http_request
      with:
        url: "http://127.0.0.1:1/x"
        failOnError: true
  - actionId: slow
    name: Slow upstream
    validations:
      routes: [/slow]
    component:
      name: http_request
      with:
        url: "$RF_FAULT/hang/2/inflight/x"
        timeout: 20s
  - actionId: response
    name: Response
    flow:
      requires: [broken, slow]
    apiResponse:
      success: true
      response:
        slow: "{{ output('slow')?.statusCode }}"
YAML

(cd "$RF_DIR/api" && HOME="$RF_DIR/home" USERPROFILE="$(to_native_path "$RF_DIR/home")" \
    exec "$KDEPS_BIN" run workflow.yaml) > "$RF_DIR/api.log" 2>&1 &
RF_KDEPS_PID=$!

if wait_for_kdeps_port "$RF_PORT" 60 "$RF_KDEPS_PID" "$RF_DIR/api.log"; then
    RF_PORT="$KDEPS_BOUND_PORT"
    RF_API="http://127.0.0.1:$RF_PORT"
    RF_BROKEN=$(curl -s -o /dev/null -w '%{http_code}' --max-time 20 "$RF_API/broken")
    if [ "$RF_BROKEN" -ge 500 ] 2> /dev/null && [ "$(curl -s -o /dev/null -w '%{http_code}' --max-time 20 "$RF_API/ok")" = "200" ]; then
        test_passed "reliability faults - a failed request is a $RF_BROKEN and the next one is a 200"
    else
        test_failed "reliability faults - server after a failure" "broken=$RF_BROKEN $(tail -8 "$RF_DIR/api.log")"
    fi

    # Thirty requests at once, half of them failing.
    # One file for each request: appends from parallel writers can mix on Windows.
    mkdir -p "$RF_DIR/codes.d"
    RF_CURLS=()
    for i in $(seq 1 30); do
        if [ $((i % 2)) -eq 0 ]; then RF_PATH=broken; else RF_PATH=ok; fi
        (curl -s -o /dev/null -w "$RF_PATH %{http_code}\n" --max-time 30 "$RF_API/$RF_PATH" > "$RF_DIR/codes.d/$i") &
        RF_CURLS+=($!)
    done
    wait "${RF_CURLS[@]}" 2> /dev/null
    cat "$RF_DIR"/codes.d/* | tr -d '\r' > "$RF_DIR/codes"
    RF_OK=$(grep -c "^ok 200$" "$RF_DIR/codes")
    RF_BAD=$(grep -cE "^broken 5[0-9][0-9]$" "$RF_DIR/codes")
    if [ "$RF_OK" = "15" ] && [ "$RF_BAD" = "15" ] && [ "$(curl -s -o /dev/null -w '%{http_code}' "$RF_API/ok")" = "200" ]; then
        test_passed "reliability faults - 30 parallel requests, 15 failing: every answer is right, the server stays up"
    else
        test_failed "reliability faults - parallel requests" "ok=$RF_OK broken=$RF_BAD $(sort "$RF_DIR/codes" | uniq -c | tr '\n' ' ')
$(grep -vF 'workflow execution failed' "$RF_DIR/api.log" | grep -vF 'resource execution failed for broken' | tail -25)
first panic in the server log (empty if none):
$(grep -m1 -A40 -E 'panic|fatal error' "$RF_DIR/api.log")"
    fi

    case "$(uname -s 2> /dev/null)" in
        MINGW* | MSYS* | CYGWIN*)
            test_skipped "reliability faults - SIGTERM drains a request in flight (no SIGTERM on Windows)"
            ;;
        *)
            (curl -s -w ' %{http_code}' --max-time 30 "$RF_API/slow" > "$RF_DIR/inflight") &
            RF_CURL=$!
            sleep 0.7
            kill -TERM "$RF_KDEPS_PID" 2> /dev/null
            wait "$RF_CURL" 2> /dev/null
            RF_EXITED=no
            for _ in $(seq 1 20); do
                kill -0 "$RF_KDEPS_PID" 2> /dev/null || { RF_EXITED=yes; break; }
                sleep 0.5
            done
            if grep -q '"slow":200' "$RF_DIR/inflight" && grep -q ' 200$' "$RF_DIR/inflight" && [ "$RF_EXITED" = "yes" ]; then
                test_passed "reliability faults - SIGTERM lets the request in flight finish, then the server exits"
                RF_KDEPS_PID=""
            else
                test_failed "reliability faults - SIGTERM drain" "exited=$RF_EXITED reply=$(cat "$RF_DIR/inflight")"
            fi

            # A command of 37s: one signal and deploy.limits.drain, or a second
            # signal, ends it. The caller gets a 503 and no command stays.
            for RF_CASE in drain:3s:1 second:60s:2; do
                IFS=: read -r RF_NAME RF_DRAIN RF_SIGNALS <<< "$RF_CASE"
                RF_STOP_PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
                mkdir -p "$RF_DIR/$RF_NAME"
                cat > "$RF_DIR/$RF_NAME/workflow.yaml" << YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: stop-$RF_NAME
  version: "1.0.0"
  targetActionId: work
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: $RF_STOP_PORT
    routes:
      - {path: /work, methods: [GET], public: true}
  limits: {drain: $RF_DRAIN}
resources:
  - actionId: work
    component:
      name: exec
      with: {command: "sleep 37.$RF_STOP_PORT", timeout: 60s}
YAML
                "$KDEPS_BIN" run "$RF_DIR/$RF_NAME/workflow.yaml" > "$RF_DIR/$RF_NAME.log" 2>&1 &
                RF_KDEPS_PID=$!
                wait_for_kdeps_port "$RF_STOP_PORT" 30 "$RF_KDEPS_PID" "$RF_DIR/$RF_NAME.log"
                (command curl -s -w ' %{http_code}' --max-time 30 "http://127.0.0.1:$KDEPS_BOUND_PORT/work" > "$RF_DIR/$RF_NAME.out") &
                RF_CURL=$!
                sleep 1
                RF_START=$(rf_now)
                kill -TERM "$RF_KDEPS_PID"
                [ "$RF_SIGNALS" = "2" ] && sleep 1 && kill -TERM "$RF_KDEPS_PID"
                wait "$RF_KDEPS_PID" 2> /dev/null
                RF_TOOK=$(rf_since "$RF_START")
                wait "$RF_CURL" 2> /dev/null
                RF_KDEPS_PID=""
                if grep -q 'kdeps is stopping.* 503$' <(tr -d '\n' < "$RF_DIR/$RF_NAME.out") &&
                    ! pgrep -f "sleep 37.$RF_STOP_PORT" > /dev/null &&
                    python3 -c "import sys;sys.exit(0 if $RF_TOOK < 20 else 1)"; then
                    test_passed "reliability faults - stop ($RF_NAME) ends a long run with a 503 and its command (${RF_TOOK}s)"
                else
                    test_failed "reliability faults - stop ($RF_NAME)" "took=${RF_TOOK}s reply=$(cat "$RF_DIR/$RF_NAME.out") left=$(pgrep -af "sleep 37.$RF_STOP_PORT") log=$(tail -12 "$RF_DIR/$RF_NAME.log")"
                fi
            done
            ;;
    esac
else
    test_failed "reliability faults - API server start" "$(tail -15 "$RF_DIR/api.log")"
fi

# --- chat against a model server that fails --------------------------------

mkdir -p "$RF_DIR/chat"
rf_chat_workflow() {
    cat > "$RF_DIR/chat/workflow.yaml" << YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: reliability-chat
  version: "1.0.0"
  targetActionId: report
resources:
  - actionId: ask
    name: Ask
    chat:
      model:
        name: fault-model
        timeout: $1
        retries: $2
      context:
        prompt: "hello"
    flow:
      onError: {action: continue, fallback: "FELL BACK"}
  - actionId: report
    name: Report
    flow:
      requires: [ask]
    component:
      name: exec
      with:
        command: echo "ANSWER={{ output('ask') }}"
YAML
}

without_llm_override
rf_chat_workflow 10s 3
for RF_MODE in flaky drop garbage; do
    RF_LOG=$(cd "$RF_DIR/chat" && HOME="$RF_DIR/home" USERPROFILE="$(to_native_path "$RF_DIR/home")" \
        KDEPS_LLM_OVERRIDE_URL="$RF_FAULT/$RF_MODE/1/chat-$RF_MODE" timeout 120 "$KDEPS_BIN" run workflow.yaml 2>&1 | tr -d '\r')
    if echo "$RF_LOG" | grep -q "FAULT OK 2"; then
        test_passed "reliability faults - a chat retries after a $RF_MODE reply and gets the answer"
    else
        test_failed "reliability faults - chat $RF_MODE" "count=$(rf_count "chat-$RF_MODE") $(echo "$RF_LOG" | tail -6)"
    fi
done

rf_chat_workflow 1s 0
RF_START=$(rf_now)
RF_LOG=$(cd "$RF_DIR/chat" && HOME="$RF_DIR/home" USERPROFILE="$(to_native_path "$RF_DIR/home")" \
    KDEPS_LLM_OVERRIDE_URL="$RF_FAULT/hang/30/chat-hang" timeout 120 "$KDEPS_BIN" run workflow.yaml 2>&1 | tr -d '\r')
RF_TOOK=$(rf_since "$RF_START")
if echo "$RF_LOG" | grep -q "ANSWER=FELL BACK" && python3 -c "import sys;sys.exit(0 if $RF_TOOK < 30 else 1)"; then
    test_passed "reliability faults - a chat with no answer stops at its timeout and falls back (${RF_TOOK}s)"
else
    test_failed "reliability faults - chat timeout" "took=${RF_TOOK}s $(echo "$RF_LOG" | tail -6)"
fi
restore_llm_override

echo ""
echo "reliability faults E2E tests complete."
