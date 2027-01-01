#!/usr/bin/env bash
# E2E: deploy.input.listen. kdeps run follows a file, reads a named pipe (Linux
# and macOS), takes signed webhook POSTs and keeps a websocket open; each event
# runs the workflow once. A schedule starts a run at each tick. A webhook with
# items starts one run per item of a list.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing input.listen..."

LDIR=$(mktemp -d)
mkdir -p "$LDIR/home" "$LDIR/data" "$LDIR/proj/resources"
IS_WINDOWS=false
case "$(uname -s)" in MINGW* | MSYS* | CYGWIN*) IS_WINDOWS=true ;; esac

FIFO_BLOCK=""
if [ "$IS_WINDOWS" = false ]; then
    FIFO_BLOCK="      - id: pipe
        fifo:
          path: $LDIR/in.fifo"
fi
cat > "$LDIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: listen-e2e
  version: "1.0.0"
  targetActionId: echo
deploy:
  input:
    listen:
      - id: inbox
        file:
          path: $(to_native_path "$LDIR/inbox.txt")
$FIFO_BLOCK
YAML
cat > "$LDIR/proj/resources/echo.yaml" <<'YAML'
actionId: echo
name: Echo
apiResponse:
  success: true
  response:
    got: "{{ input('line') }}"
YAML

lrun() {
    (cd "$LDIR/proj" && HOME="$LDIR/home" USERPROFILE="$(to_native_path "$LDIR/home")" \
        KDEPS_DATA_DIR="$(to_native_path "$LDIR/data")" "$KDEPS_BIN" "$@")
}

OUT=$(lrun validate workflow.yaml 2>&1)
if [ $? -eq 0 ]; then
    test_passed "listen - a workflow with input.listen validates"
else
    test_failed "listen - validate" "$OUT"
fi

printf 'first\n' > "$LDIR/inbox.txt"
lrun run workflow.yaml > "$LDIR/out.log" 2>&1 &
PID=$!

wait_for_line() {
    local want="$1"
    for _ in $(seq 1 100); do
        grep -qF "$want" "$LDIR/out.log" 2>/dev/null && return 0
        sleep 0.2
    done
    return 1
}

if wait_for_line '[listen inbox] {"got":"first"}'; then
    test_passed "listen - a line already in the file runs the workflow"
else
    test_failed "listen - existing line" "$(tail -20 "$LDIR/out.log")"
fi

printf 'second\n' >> "$LDIR/inbox.txt"
if wait_for_line '"got":"second"'; then
    test_passed "listen - a new line in the followed file runs the workflow"
else
    test_failed "listen - new line" "$(tail -20 "$LDIR/out.log")"
fi

if [ "$IS_WINDOWS" = false ]; then
    for _ in $(seq 1 50); do [ -p "$LDIR/in.fifo" ] && break; sleep 0.2; done
    printf 'piped\n' > "$LDIR/in.fifo"
    if wait_for_line '[listen pipe] {"got":"piped"}'; then
        test_passed "listen - a line written to the named pipe runs the workflow"
    else
        test_failed "listen - fifo" "$(tail -20 "$LDIR/out.log")"
    fi
fi

pkill -P "$PID" 2>/dev/null || true
kill "$PID" 2>/dev/null || true
wait "$PID" 2>/dev/null || true

# A line whose run fails is kept in a file, so it can go back.
cp "$LDIR/proj/resources/echo.yaml" "$LDIR/echo.bak"
sed -i.bak "s/{{ input('line') }}/{{ int(input('line')) }}/" "$LDIR/proj/resources/echo.yaml"
printf 'broken\n42\n' >> "$LDIR/inbox.txt"
lrun run workflow.yaml > "$LDIR/out.log" 2>&1 &
PID=$!
if wait_for_line '"got":42' && wait_for_line 'the line of the failed run is kept in' &&
    [ "$(find "$LDIR" -name inbox.failed -exec cat {} +)" = "broken" ]; then
    test_passed "listen - the line of a failed run is kept"
else
    test_failed "listen - the line of a failed run is kept" "$(tail -20 "$LDIR/out.log")"
fi
pkill -P "$PID" 2>/dev/null || true
kill "$PID" 2>/dev/null || true
wait "$PID" 2>/dev/null || true
cp "$LDIR/echo.bak" "$LDIR/proj/resources/echo.yaml"
rm -f "$LDIR/proj/resources/echo.yaml.bak"

# A restart does not run old lines again: the read position was saved.
printf 'third\n' >> "$LDIR/inbox.txt"
lrun run workflow.yaml > "$LDIR/out.log" 2>&1 &
PID=$!
if wait_for_line '"got":"third"' && ! grep -qF '"got":"first"' "$LDIR/out.log"; then
    test_passed "listen - a restart runs only the lines added since the last run"
else
    test_failed "listen - restart" "$(tail -20 "$LDIR/out.log")"
fi
pkill -P "$PID" 2>/dev/null || true
kill "$PID" 2>/dev/null || true
wait "$PID" 2>/dev/null || true

# Webhook: a signed POST runs the workflow and gets the result back (wait: true).
HDIR=$(mktemp -d)
mkdir -p "$HDIR/home" "$HDIR/data" "$HDIR/proj/resources"
# Below 32768, where Linux starts to hand ports to outgoing connections.
HPORT=$((20000 + RANDOM % 12000))
cat > "$HDIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: webhook-e2e
  version: "1.0.0"
  targetActionId: echo
deploy:
  input:
    listen:
      - id: hook
        webhook:
          addr: "127.0.0.1:$HPORT"
          path: /hooks/github
          wait: true
          verify:
            secret: [KDEPS_E2E_HOOK_SECRET]
            signature: '{{trimPrefix (index .headers "X-Hub-Signature-256") "sha256="}}'
YAML
cat > "$HDIR/proj/resources/echo.yaml" <<'YAML'
actionId: echo
name: Echo
apiResponse:
  success: true
  response:
    action: "{{ input('action') }}"
YAML
(cd "$HDIR/proj" && HOME="$HDIR/home" USERPROFILE="$(to_native_path "$HDIR/home")" \
    KDEPS_DATA_DIR="$(to_native_path "$HDIR/data")" KDEPS_E2E_HOOK_SECRET=shh \
    "$KDEPS_BIN" run workflow.yaml > "$HDIR/out.log" 2>&1) &
HPID=$!
BODY='{"action":"opened"}'
SIG=sha256=$(printf '%s' "$BODY" | openssl dgst -sha256 -hmac shh | awk '{print $NF}')
REPLY=""
for _ in $(seq 1 100); do
    REPLY=$(curl -s -X POST -H 'Content-Type: application/json' -H "X-Hub-Signature-256: $SIG" \
        --data "$BODY" "http://127.0.0.1:$HPORT/hooks/github" 2>/dev/null) && [ -n "$REPLY" ] && break
    sleep 0.2
done
if printf '%s' "$REPLY" | grep -qF '"action":"opened"'; then
    test_passed "listen - a signed webhook POST answers with the run result"
else
    test_failed "listen - signed webhook" "reply=$REPLY $(tail -20 "$HDIR/out.log")"
fi
CODE=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Content-Type: application/json' \
    -H 'X-Hub-Signature-256: sha256=00' --data "$BODY" "http://127.0.0.1:$HPORT/hooks/github")
if [ "$CODE" = "401" ]; then
    test_passed "listen - a webhook POST with a wrong signature gets 401"
else
    test_failed "listen - wrong signature" "status $CODE"
fi
pkill -P "$HPID" 2>/dev/null || true
kill "$HPID" 2>/dev/null || true
wait "$HPID" 2>/dev/null || true
rm -rf "$HDIR"

# Websocket: a fake gateway sends hello; kdeps identifies, sends heartbeats
# with the last sequence, and runs the workflow for MESSAGE_CREATE.
if command -v python3 >/dev/null 2>&1; then
    WDIR=$(mktemp -d)
    mkdir -p "$WDIR/home" "$WDIR/data" "$WDIR/proj/resources"
    WPORT=$((20000 + RANDOM % 12000))
    python3 "$SCRIPT_DIR/helpers/ws_gateway.py" "$WPORT" "$WDIR/gw.log" &
    GWPID=$!
    cat > "$WDIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: websocket-e2e
  version: "1.0.0"
  targetActionId: echo
deploy:
  input:
    listen:
      - id: gw
        websocket:
          env:
            TOKEN: [KDEPS_E2E_WS_TOKEN]
          url: "ws://127.0.0.1:$WPORT/gateway"
          heartbeat:
            send: '{"op":1,"d":{{or .state.seq "null"}}}'
          on:
            - when: '{{if eq (int .msg.op) 10}}y{{end}}'
              every: '{{.msg.d.heartbeat_interval}}ms'
              send: '{"op":2,"d":{"token":"{{.env.TOKEN}}"}}'
            - when: '{{.msg.s}}'
              set:
                seq: '{{.msg.s}}'
            - when: '{{if eq .msg.t "MESSAGE_CREATE"}}y{{end}}'
              emit: '{{json .msg.d}}'
YAML
    cat > "$WDIR/proj/resources/echo.yaml" <<'YAML'
actionId: echo
name: Echo
apiResponse:
  success: true
  response:
    got: "{{ input('content') }}"
YAML
    (cd "$WDIR/proj" && HOME="$WDIR/home" USERPROFILE="$(to_native_path "$WDIR/home")" \
        KDEPS_DATA_DIR="$(to_native_path "$WDIR/data")" KDEPS_E2E_WS_TOKEN=tok \
        "$KDEPS_BIN" run workflow.yaml > "$WDIR/out.log" 2>&1) &
    WPID=$!
    OK=false
    for _ in $(seq 1 100); do
        if grep -qF '[listen gw] {"got":"hello from the gateway"}' "$WDIR/out.log" 2>/dev/null \
            && grep -qF '{"op":1,"d":1}' "$WDIR/gw.log" 2>/dev/null; then
            OK=true
            break
        fi
        sleep 0.2
    done
    if [ "$OK" = true ] && grep -qF '{"op":2,"d":{"token":"tok"}}' "$WDIR/gw.log"; then
        test_passed "listen - a websocket listener identifies, sends heartbeats and runs the workflow per event"
    else
        test_failed "listen - websocket" "$(tail -10 "$WDIR/out.log"; cat "$WDIR/gw.log" 2>/dev/null)"
    fi
    pkill -P "$WPID" 2>/dev/null || true
    kill "$WPID" "$GWPID" 2>/dev/null || true
    wait "$WPID" "$GWPID" 2>/dev/null || true
    rm -rf "$WDIR"
else
    echo "  (skip websocket: python3 not found)"
fi

# A listener asset: telegram_updates without a token logs which variables
# and vault secret it needs, and keeps running.
TDIR=$(mktemp -d)
mkdir -p "$TDIR/home" "$TDIR/data" "$TDIR/proj/resources"
cat > "$TDIR/proj/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: telegram-listener-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  input:
    listen:
      - listener: telegram_updates
YAML
cat > "$TDIR/proj/resources/reply.yaml" <<'YAML'
actionId: reply
name: Reply
component:
  name: telegram_post
  with:
    path: sendMessage
    body:
      chat_id: "{{ input('message').chat.id }}"
      text: "pong"
YAML
trun() {
    (cd "$TDIR/proj" && HOME="$TDIR/home" USERPROFILE="$(to_native_path "$TDIR/home")" \
        KDEPS_DATA_DIR="$(to_native_path "$TDIR/data")" TELEGRAM_BOT_TOKEN="" TELEGRAM_TOKEN="" \
        KDEPS_VAULT_PASSWORD="" "$KDEPS_BIN" "$@")
}
OUT=$(trun validate workflow.yaml 2>&1)
if [ $? -ne 0 ] && output_grep "TELEGRAM_BOT_TOKEN" "$OUT"; then
    test_passed "listen - telegram validate without a token fails and names TELEGRAM_BOT_TOKEN"
else
    test_failed "listen - telegram validate without a token" "$OUT"
fi
OUT=$(cd "$TDIR/proj" && HOME="$TDIR/home" USERPROFILE="$(to_native_path "$TDIR/home")" \
    KDEPS_DATA_DIR="$(to_native_path "$TDIR/data")" TELEGRAM_BOT_TOKEN=t KDEPS_VAULT_PASSWORD="" \
    "$KDEPS_BIN" validate workflow.yaml 2>&1)
if [ $? -eq 0 ]; then
    test_passed "listen - a workflow with listener: telegram_updates and a telegram_post reply validates"
else
    test_failed "listen - telegram validate" "$OUT"
fi
# No token: kdeps run stops before it starts (the reply tool needs it) and
# names its sources, as validate does.
OUT=$(trun run workflow.yaml </dev/null 2>&1)
if [ $? -ne 0 ] && output_grep "missing runtime configuration" "$OUT" \
    && output_grep "TELEGRAM_BOT_TOKEN=.*, or set TELEGRAM_TOKEN or the vault secret telegram_bot_token" "$OUT"; then
    test_passed "listen - telegram without a token: kdeps run stops before it starts and names its sources"
else
    test_failed "listen - telegram no token" "$(echo "$OUT" | tail -20)"
fi
rm -rf "$TDIR"

# Schedule: every: 2s starts a run at each tick; a bad cron fails validate.
SDIR=$(mktemp -d)
mkdir -p "$SDIR/home" "$SDIR/data" "$SDIR/proj/resources"
cat > "$SDIR/proj/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: listen-schedule-e2e
  version: "1.0.0"
  targetActionId: echo
deploy:
  input:
    listen:
      - id: tick
        schedule:
          every: 2s
          event: {task: scan}
YAML
cat > "$SDIR/proj/resources/echo.yaml" <<'YAML'
actionId: echo
name: Echo
apiResponse:
  success: true
  response:
    task: "{{ input('task') }}"
    tick: "{{ input('time') }}"
YAML
srun() {
    (cd "$SDIR/proj" && HOME="$SDIR/home" USERPROFILE="$(to_native_path "$SDIR/home")" \
        KDEPS_DATA_DIR="$(to_native_path "$SDIR/data")" "$KDEPS_BIN" "$@")
}
OUT=$(srun validate workflow.yaml 2>&1)
if [ $? -eq 0 ]; then
    test_passed "listen - a workflow with a schedule validates"
else
    test_failed "listen - schedule validate" "$OUT"
fi
srun run workflow.yaml > "$SDIR/out.log" 2>&1 &
SPID=$!
TICKS=0
for _ in $(seq 1 75); do
    TICKS=$(grep -c '\[listen tick\] {"task":"scan","tick":"20' "$SDIR/out.log" 2>/dev/null)
    [ "${TICKS:-0}" -ge 2 ] && break
    sleep 0.2
done
if [ "${TICKS:-0}" -ge 2 ]; then
    test_passed "listen - schedule.every starts a run at each tick, with the tick time and event"
else
    test_failed "listen - schedule ticks" "$(tail -20 "$SDIR/out.log")"
fi
pkill -P "$SPID" 2>/dev/null || true
kill "$SPID" 2>/dev/null || true
wait "$SPID" 2>/dev/null || true
# schedule.at is a time of the day on some days, with no cron expression.
ADIR="$SDIR/at"
mkdir -p "$ADIR"
sed -e 's/every: 2s/at: "9:00"/' -e 's/event: {task: scan}/days: weekdays/' "$SDIR/proj/workflow.yaml" > "$ADIR/workflow.yaml"
cp -R "$SDIR/proj/resources" "$ADIR/"
OUT=$(cd "$ADIR" && "$KDEPS_BIN" run workflow.yaml --plan 2>&1)
if output_grep_fixed '09:00:00' "$OUT" && output_grep_fixed 'next tick' "$OUT"; then
    test_passed "listen - schedule.at with days shows its next tick"
else
    test_failed "listen - schedule.at with days shows its next tick" "$OUT"
fi
sed -i.bak 's/at: "9:00"/at: "tomorrow"/' "$ADIR/workflow.yaml"
OUT=$(cd "$ADIR" && "$KDEPS_BIN" validate workflow.yaml 2>&1)
if [ $? -ne 0 ] && output_grep_fixed 'write a time of the day such as "9:00"' "$OUT"; then
    test_passed "listen - validate explains a wrong schedule.at"
else
    test_failed "listen - validate explains a wrong schedule.at" "$OUT"
fi

# --tick runs one tick now, prints only the result on stdout and stops.
sed -i.bak 's/every: 2s/cron: "0 9 1 1 *"/' "$SDIR/proj/workflow.yaml"
OUT=$(srun run workflow.yaml --tick tick 2> "$SDIR/tick.err")
if [ $? -eq 0 ] && python3 -c 'import json,sys; d=json.loads(sys.argv[1]); sys.exit(d["task"]!="scan" or d["tick"][:2]!="20")' "$OUT"; then
    test_passed "listen - kdeps run --tick runs a schedule now and prints its result"
else
    test_failed "listen - kdeps run --tick runs a schedule now and prints its result" "$OUT $(tail -5 "$SDIR/tick.err")"
fi
OUT=$(srun run workflow.yaml --tick nosuch 2>&1)
if [ $? -ne 0 ] && output_grep_fixed 'no schedule, poll, folder or later listener "nosuch"; the workflow has: tick' "$OUT"; then
    test_passed "listen - kdeps run --tick names the schedules for a wrong name"
else
    test_failed "listen - kdeps run --tick names the schedules for a wrong name" "$OUT"
fi
OUT=$(srun run workflow.yaml --plan 2>&1)
if [ $? -eq 0 ] && output_grep_fixed "    tick: schedule, next tick " "$OUT"; then
    test_passed "listen - kdeps run --plan shows each listener and the next tick"
else
    test_failed "listen - kdeps run --plan shows each listener and the next tick" "$OUT"
fi
sed -i.bak 's/cron: "0 9 1 1 \*"/cron: "61 * * * *"/' "$SDIR/proj/workflow.yaml"
OUT=$(srun validate workflow.yaml 2>&1)
if [ $? -ne 0 ] && echo "$OUT" | grep -qF 'schedule.cron "61 * * * *"'; then
    test_passed "listen - a bad schedule.cron fails validate"
else
    test_failed "listen - bad cron" "$OUT"
fi
rm -rf "$SDIR"

# Fan-out: webhook.items starts one run per item; the batch URL counts them.
FDIR=$(mktemp -d)
mkdir -p "$FDIR/home" "$FDIR/data" "$FDIR/proj/resources"
FPORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
cat > "$FDIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: listen-fanout-e2e
  version: "1.0.0"
  targetActionId: echo
deploy:
  input:
    listen:
      - id: jobs
        webhook:
          addr: "127.0.0.1:${FPORT}"
          path: /jobs
          items: jobs
YAML
cat > "$FDIR/proj/resources/echo.yaml" <<'YAML'
actionId: echo
name: Echo
apiResponse:
  success: true
  response:
    job: "{{ input('id') }}"
YAML
(cd "$FDIR/proj" && HOME="$FDIR/home" USERPROFILE="$(to_native_path "$FDIR/home")" \
    KDEPS_DATA_DIR="$(to_native_path "$FDIR/data")" "$KDEPS_BIN" run workflow.yaml > "$FDIR/out.log" 2>&1) &
FPID=$!
FB="http://127.0.0.1:${FPORT}"
for _ in $(seq 1 100); do
    [ "$(command curl -s -o /dev/null -w '%{http_code}' --max-time 1 "$FB/_kdeps/batches/none")" = "404" ] && break
    sleep 0.2
done
REFUSED=$(command curl -s -w ' %{http_code}' --max-time 10 -H 'Content-Type: application/json' -d '{"jobs":[' "$FB/jobs")
if output_grep_fixed "not valid JSON" "$REFUSED" && output_grep_fixed " 400" "$REFUSED"; then
    test_passed "listen - a webhook refuses JSON it cannot read"
else
    test_failed "listen - a webhook refuses JSON it cannot read" "$REFUSED"
fi
# No Content-Type header: curl -d sends JSON as a form, as in the docs.
BATCH=$(command curl -s --max-time 10 \
    -d '{"jobs":[{"id":"a"},{"id":"b"},{"id":"c"}]}' "$FB/jobs" \
    | python3 -c 'import json,sys;d=json.load(sys.stdin);print(d["batch"] if len(d["runs"])==3 else "")' 2>/dev/null)
FINISHED=""
for _ in $(seq 1 75); do
    FINISHED=$(command curl -s --max-time 5 "$FB/_kdeps/batches/$BATCH" \
        | python3 -c 'import json,sys;d=json.load(sys.stdin);print(d["finished"] and d["counts"]=={"done":3})' 2>/dev/null)
    [ "$FINISHED" = "True" ] && break
    sleep 0.2
done
# A run is counted in the batch a moment before its line is printed.
for _ in $(seq 1 25); do
    [ "$(grep -c '\[listen jobs\] {"job":' "$FDIR/out.log")" -ge 3 ] && break
    sleep 0.2
done
if [ -n "$BATCH" ] && [ "$FINISHED" = "True" ] && [ "$(grep -c '\[listen jobs\] {"job":' "$FDIR/out.log")" = "3" ]; then
    test_passed "listen - webhook.items starts one run per item; the batch URL counts them"
else
    test_failed "listen - fan-out" "batch=$BATCH finished=$FINISHED $(tail -10 "$FDIR/out.log")"
fi
pkill -P "$FPID" 2>/dev/null || true
kill "$FPID" 2>/dev/null || true
wait "$FPID" 2>/dev/null || true
rm -rf "$FDIR"

# poll with watch: a run only when the price in a page changed, one when the
# page is gone, and one when it is back.
WDIR=$(mktemp -d)
mkdir -p "$WDIR/home" "$WDIR/data" "$WDIR/www" "$WDIR/proj/resources"
WPORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')
echo '<p class="price">$20</p><i>1</i>' > "$WDIR/www/shop.html"
(cd "$WDIR/www" && exec python3 -m http.server "$WPORT" --bind 127.0.0.1 >/dev/null 2>&1) &
WSRV=$!
cat > "$WDIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: watch-e2e
  version: "1.0.0"
  targetActionId: tell
deploy:
  input:
    listen:
      - id: price
        poll:
          tool: http_request
          every: 1s
          with:
            url: "http://127.0.0.1:${WPORT}/shop.html"
            failOnError: true
          watch:
            value: body
            selector: .price
            failures: 2
YAML
cat > "$WDIR/proj/resources/tell.yaml" <<'YAML'
actionId: tell
apiResponse:
  response: "{{ input('watch').change }} {{ input('watch').before }} > {{ input('watch').now }}"
YAML
wrun() {
    (cd "$WDIR/proj" && HOME="$WDIR/home" USERPROFILE="$(to_native_path "$WDIR/home")" \
        KDEPS_DATA_DIR="$(to_native_path "$WDIR/data")" "$KDEPS_BIN" "$@")
}
wait_watch() {
    for _ in $(seq 1 100); do
        grep -qF "$1" "$WDIR/out.log" 2>/dev/null && return 0
        sleep 0.2
    done
    return 1
}
for _ in $(seq 1 50); do
    command curl -s -o /dev/null --max-time 1 "http://127.0.0.1:${WPORT}/shop.html" && break
    sleep 0.2
done
TICK=$(wrun run workflow.yaml --tick price 2>/dev/null)
if output_grep_fixed 'new  > $20' "$TICK"; then
    test_passed "listen - --tick runs a poll listener now"
else
    test_failed "listen - --tick of a poll" "$TICK"
fi
wrun run workflow.yaml > "$WDIR/out.log" 2>&1 &
WPID=$!
wait_watch 'first look: $20' || true
echo '<p class="price">$20</p><i>2</i>' > "$WDIR/www/shop.html"
sleep 2.5
echo '<p class="price">$15</p><i>3</i>' > "$WDIR/www/shop.html"
if wait_watch '[listen price] "changed $20 > $15"' && [ "$(grep -c '^\[listen price\] "' "$WDIR/out.log")" = "1" ]; then
    test_passed "listen - watch starts a run only for a changed value"
else
    test_failed "listen - watch of a value" "$(tail -20 "$WDIR/out.log")"
fi
mv "$WDIR/www/shop.html" "$WDIR/www/gone.html"
if wait_watch '[listen price] "failed ' && mv "$WDIR/www/gone.html" "$WDIR/www/shop.html" &&
    wait_watch '[listen price] "works '; then
    test_passed "listen - watch.failures tells when a page is gone and when it is back"
else
    test_failed "listen - watch of an outage" "$(tail -20 "$WDIR/out.log")"
fi
pkill -P "$WPID" 2>/dev/null || true
kill "$WPID" "$WSRV" 2>/dev/null || true
wait "$WPID" "$WSRV" 2>/dev/null || true
sed -i.bak 's/tool: http_request/tool: http_requst/' "$WDIR/proj/workflow.yaml"
OUT=$(wrun run workflow.yaml 2>&1 </dev/null)
if [ $? -ne 0 ] && output_grep_fixed 'did you mean "http_request"' "$OUT"; then
    test_passed "listen - a poll tool that does not exist stops the start"
else
    test_failed "listen - a wrong poll tool" "$OUT"
fi
rm -rf "$WDIR"

# A value with 'saved' lasts from one run of a schedule to the next.
SDIR=$(mktemp -d)
mkdir -p "$SDIR/proj/resources" "$SDIR/home"
cat > "$SDIR/proj/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: saved-e2e, version: "1.0.0", targetActionId: count}
deploy:
  input:
    listen:
      - id: daily
        schedule: {every: 24h}
evals:
  - name: counts on
    event: {}
    saved: {runs: 41}
    assert: {body: {contains: run 42 after 41}}
YAML
cat > "$SDIR/proj/resources/count.yaml" <<'YAML'
actionId: count
before:
  - set('before', get('runs', 'saved', 0))
  - set('runs', get('before') + 1, 'saved')
apiResponse:
  response: "run {{ get('runs', 'saved') }} after {{ get('before') }}"
YAML
srun() {
    (cd "$SDIR/proj" && HOME="$SDIR/home" USERPROFILE="$(to_native_path "$SDIR/home")" "$KDEPS_BIN" "$@")
}
srun run workflow.yaml --tick daily >/dev/null 2>&1
TICK=$(srun run workflow.yaml --tick daily 2>/dev/null)
if output_grep_fixed 'run 2 after 1' "$TICK"; then
    test_passed "listen - set(..., 'saved') lasts to the next run"
else
    test_failed "listen - set(..., 'saved')" "$TICK"
fi
OUT=$(srun test . 2>&1)
TICK=$(srun run workflow.yaml --tick daily 2>/dev/null)
if output_grep_fixed '1 passed, 0 failed' "$OUT" && output_grep_fixed 'run 3 after 2' "$TICK"; then
    test_passed "listen - a case has its own saved values"
else
    test_failed "listen - saved values of a case" "$OUT $TICK"
fi
sed -i.bak "s/1, 'saved')/1, 'save')/" "$SDIR/proj/resources/count.yaml"
OUT=$(srun validate . 2>&1)
if [ $? -ne 0 ] && output_grep_fixed 'did you mean "saved"' "$OUT"; then
    test_passed "listen - validate finds a storage that does not exist"
else
    test_failed "listen - an unknown storage" "$OUT"
fi
rm -rf "$SDIR"

# A folder listener runs for each complete file, and a feed gives its items.
FDIR=$(mktemp -d)
mkdir -p "$FDIR/proj/resources" "$FDIR/home" "$FDIR/inbox" "$FDIR/www"
FPORT=$((20000 + RANDOM % 20000))
cat > "$FDIR/www/feed.xml" <<'XML'
<rss version="2.0"><channel><title>Shop</title>
<item><title>Pens are here</title><link>/pens</link><guid>7</guid></item></channel></rss>
XML
(cd "$FDIR/www" && exec python3 -m http.server "$FPORT" --bind 127.0.0.1 >/dev/null 2>&1) &
FSRV=$!
cat > "$FDIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: folder-e2e, version: "1.0.0", targetActionId: tell}
deploy:
  input:
    listen:
      - id: inbox
        folder: {path: "$(to_native_path "$FDIR/inbox")", match: "*.txt", every: 1s}
      - id: news
        poll:
          tool: feed_read
          every: 1h
          with: {url: "http://127.0.0.1:${FPORT}/feed.xml"}
          items: items
          watch: {id: id}
YAML
cat > "$FDIR/proj/resources/tell.yaml" <<'YAML'
actionId: tell
apiResponse:
  response: "{{ input('watch').change }} {{ default(input('name'), input('title')) }}"
YAML
frun() {
    (cd "$FDIR/proj" && HOME="$FDIR/home" USERPROFILE="$(to_native_path "$FDIR/home")" "$KDEPS_BIN" "$@")
}
for _ in $(seq 1 50); do
    command curl -s -o /dev/null --max-time 1 "http://127.0.0.1:${FPORT}/feed.xml" && break
    sleep 0.2
done
TICK=$(frun run workflow.yaml --tick news 2>&1)
if output_grep_fixed 'new Pens are here' "$TICK"; then
    test_passed "listen - a poll of feed_read runs for an item of a feed"
else
    test_failed "listen - a poll of feed_read" "$TICK"
fi
echo a > "$FDIR/inbox/first.txt"
frun run workflow.yaml > "$FDIR/out.log" 2>&1 &
FPID=$!
wait_folder() {
    for _ in $(seq 1 150); do
        grep -qF "$1" "$FDIR/out.log" 2>/dev/null && return 0
        sleep 0.2
    done
    return 1
}
wait_folder '[listen inbox] "new first.txt"' || true
echo b > "$FDIR/inbox/photo.jpg"
echo b > "$FDIR/inbox/second.txt"
if wait_folder '[listen inbox] "new second.txt"' && ! grep -q 'photo.jpg' "$FDIR/out.log" &&
    [ "$(grep -c '^\[listen inbox\] "new' "$FDIR/out.log")" = "2" ]; then
    test_passed "listen - a folder listener runs for each new file that matches"
else
    test_failed "listen - a folder listener" "$(tail -20 "$FDIR/out.log")"
fi
pkill -P "$FPID" 2>/dev/null || true
kill "$FPID" "$FSRV" 2>/dev/null || true
wait "$FPID" "$FSRV" 2>/dev/null || true
rm -rf "$FDIR"

rm -rf "$LDIR"
echo ""
