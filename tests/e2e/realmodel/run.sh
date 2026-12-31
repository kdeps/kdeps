#!/usr/bin/env bash
# Follows the Quickstart and the five tutorials with the real local models, as
# a newcomer does: the released kdeps, the model downloads, each request of
# the page. It prints each answer, how long it took, and what kdeps showed
# while the person waited. It judges nothing: a person reads the log.
# Run it after a change to a model step of those pages, or to the models.
#
# Usage: [LEAN=1] run.sh REPO_ROOT [quickstart|page-summary|ticket-desk|news-digest|notes-helper|telegram-bot ...]
# With no name it runs all six. It needs kdeps on the PATH, curl, python3,
# script(1), 10 GB of free disk and the network.

ROOT=$(cd "$1" && pwd)
shift
PARTS=${*:-quickstart page-summary ticket-desk news-digest notes-helper telegram-bot}
HERE="$ROOT/tests/e2e/realmodel"
PAGES="$ROOT/docs/v2/tutorials"
WORK=$(mktemp -d)
PORT=16395
SERVER_PGID=""

title() { printf '\n\n########## %s ##########\n' "$*"; }
note() { printf -- '--- %s\n' "$*"; }
now() { date +%s.%N; }
since() { python3 -c "import sys; print('%.1f' % (float(sys.argv[2]) - float(sys.argv[1])))" "$1" "$(now)"; }

# run_logged LOG COMMAND...: the command in a terminal, its output in LOG with
# the seconds since its start.
run_logged() {
    local log=$1
    shift
    script -qefc "$*" /dev/null 2>&1 | python3 "$HERE/stamp.py" > "$log"
}

start_server() { # DIR [COMMAND]
    local dir=$1 cmd=${2:-kdeps run --dev} t0
    t0=$(now)
    : > "$WORK/server.log"
    (cd "$dir" && exec setsid bash -c "script -qefc '$cmd' /dev/null 2>&1 | python3 '$HERE/stamp.py' > '$WORK/server.log'") &
    SERVER_PGID=$!
    for _ in $(seq 1 1800); do
        grep -q "Server ready\|Ready!" "$WORK/server.log" && break
        kill -0 "$SERVER_PGID" 2>/dev/null || break
        sleep 1
    done
    note "'$cmd' was ready after $(since "$t0") s. The terminal showed:"
    cat "$WORK/server.log"
    SHOWN=$(wc -l < "$WORK/server.log")
}

server_log_since() { # prints what the server terminal showed since the last call
    tail -n +"$((SHOWN + 1))" "$WORK/server.log"
    SHOWN=$(wc -l < "$WORK/server.log")
}

stop_server() {
    [ -n "$SERVER_PGID" ] || return
    pkill -INT -g "$SERVER_PGID" -x kdeps 2>/dev/null
    sleep 3
    kill -- -"$SERVER_PGID" 2>/dev/null
    wait "$SERVER_PGID" 2>/dev/null
    SERVER_PGID=""
    for _ in $(seq 1 30); do
        curl -s -o /dev/null "http://localhost:$PORT/health" || break
        sleep 1
    done
}

ask() { # METHOD PATH [JSON]
    local t0 code
    t0=$(now)
    if [ -n "${3:-}" ]; then
        code=$(curl -s -o "$WORK/reply" -w '%{http_code}' -m 1500 -X "$1" "http://localhost:$PORT$2" \
            -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" -d "$3")
    else
        code=$(curl -s -o "$WORK/reply" -w '%{http_code}' -m 1500 -X "$1" "http://localhost:$PORT$2" \
            -H "Authorization: Bearer $(kdeps config --token)")
    fi
    note "$1 $2 ${3:-} -> HTTP $code in $(since "$t0") s"
    python3 -m json.tool --no-ensure-ascii < "$WORK/reply" 2>/dev/null || cat "$WORK/reply"
    echo
}

project() { # PAGE LAST_STEP -> DIR
    DIR="$WORK/$1"
    mkdir -p "$DIR"
    python3 "$HERE/page_project.py" "$PAGES/$1.md" "$DIR" "$2"
    cd "$DIR" || exit 1
}

quickstart() {
    title "Quickstart"
    cd "$WORK" || exit 1
    kdeps new my-agent
    cd my-agent || return
    note "step 3: kdeps run --dev with PyBot"
    start_server .
    ask POST /api/v1/chat '{"q":"Hello!"}'
    stop_server
    note "step 9: kdeps model llama3.2"
    kdeps model llama3.2
    start_server .
    for q in "Hello!" "What is the capital of France?" "What is 17 times 23?" \
        "Give me three ideas for a team lunch." "Explain what an API is in two sentences."; do
        ask POST /api/v1/chat "$(python3 -c 'import json,sys; print(json.dumps({"q": sys.argv[1]}))' "$q")"
    done
    stop_server
    note "a second start, with the model on disk"
    start_server .
    ask POST /api/v1/chat '{"q":"Hello again!"}'
    stop_server
}

page_summary() {
    title "Tutorial: page summarizer"
    project page-summary 3
    kdeps validate
    start_server .
    for url in https://kdeps.com/start/why-kdeps https://example.com https://en.wikipedia.org/wiki/Tea; do
        ask POST /summary "{\"url\":\"$url\"}"
        server_log_since | grep -i "warn\|error\|context\|truncat" | head -20
    done
    stop_server
}

ticket_desk() {
    title "Tutorial: ticket sorter"
    project ticket-desk 4
    kdeps validate
    start_server .
    while IFS='|' read -r want message; do
        note "expected: $want"
        ask POST /tickets "$(python3 -c 'import json,sys; print(json.dumps({"message": sys.argv[1]}))' "$message")"
    done <<'TICKETS'
bug, urgent|The export button gives an error and I cannot send my invoices.
billing|I paid twice this month, please refund one payment.
question|How do I change my password?
bug|Your app crashes when I open the settings page.
billing or question|Can I get an invoice with our VAT number?
bug, urgent|Nothing loads since this morning, our whole team is blocked!
question|Do you have a dark mode?
billing|My card was charged but my account still says unpaid.
question|What are your opening hours?
bug|The search gives no results for words with an accent.
TICKETS
    ask GET /tickets
    server_log_since | grep -i "warn\|error" | head -30
    stop_server
}

news_digest() {
    title "Tutorial: news digest"
    project news-digest 2
    note "step 2: the feed"
    run_logged "$WORK/tick.log" "kdeps run --tick morning"
    cat "$WORK/tick.log" | cut -c1-600
    project news-digest 3
    if grep -q '^ *[0-9.]*s  \[\]$' "$WORK/tick.log"; then
        note "the feed has no item of the last day: 30d, as the page says"
        sed -i "s/'1d'/'30d'/" resources/news.yaml
    fi
    kdeps validate
    local t0
    t0=$(now)
    run_logged "$WORK/tick.log" "kdeps run --tick morning"
    note "step 3: kdeps run --tick morning took $(since "$t0") s and showed:"
    cat "$WORK/tick.log"
    t0=$(now)
    run_logged "$WORK/tick.log" "kdeps run --tick morning"
    note "a second run took $(since "$t0") s and showed:"
    cat "$WORK/tick.log"
}

# lean: with LEAN=1, the project has the files of "Make the answers faster" of
# the notes helper page, which turn off built-in instruction sections.
lean() {
    [ -n "${LEAN:-}" ] || return 0
    mkdir -p harness
    for n in accuracy autonomy code edit-workflow errors honesty internals narration output safety scope use-kdeps-tools; do
        printf 'name: %s\nkind: preamble-section\ndisabled: true\n' "$n" > "harness/$n.yaml"
    done
}

notes_helper() {
    title "Tutorial: notes helper"
    project notes-helper 2
    lean
    kdeps validate
    note "step 2, as the page says"
    start_server .
    ask POST /ask '{"question":"What is the wifi password of the office?"}'
    ask POST /ask '{"question":"How much can a hotel night cost?"}'
    ask POST /ask '{"question":"What is the phone number of the office?"}'
    server_log_since
    stop_server

    note "step 3: write_file in read-only mode"
    project notes-helper 3
    lean
    printf '# .env\nKDEPS_PERMISSION_MODE=read-only\n' > .env
    start_server .
    ask POST /ask '{"question":"Add a note that visitors park in row C."}'
    server_log_since
    ls notes
    stop_server
    note "step 3: workspace-write"
    project notes-helper 3
    lean
    start_server .
    ask POST /ask '{"question":"Add a note that visitors park in row C."}'
    server_log_since
    ls notes
    tail -n +1 notes/*.md
    stop_server

    note "step 4: one conversation for each user"
    project notes-helper 4
    lean
    start_server .
    ask POST /ask '{"user":"ann","question":"What is the wifi password of the office?"}'
    ask POST /ask '{"user":"ann","question":"And the network?"}'
    ask POST /ask '{"user":"ben","question":"And the network?"}'
    server_log_since
    stop_server

}

# x_timeout: what the local model server does after a caller gave up (one-off).
x_timeout() {
    title "A model call that the caller gave up"
    cd "$WORK" || exit 1
    kdeps new slow
    cd slow || return
    kdeps model llama3.2
    start_server .
    ask POST /api/v1/chat '{"q":"Say hi."}'
    ps -eo pid,args | grep -i "llamafile\|llama-server" | grep -v grep | cut -c1-400
    LPORT=$(ps -eo args | grep -o -- "--port [0-9]*" | head -1 | cut -d' ' -f2)
    note "model server port: $LPORT"
    python3 - "$LPORT" <<'PY'
import json, sys, time, threading, urllib.request, socket, http.client
port = int(sys.argv[1])
def words(seed, n):
    return " ".join("%s%d went to the market and bought item %d." % (seed, i, i * 7) for i in range(n))
def tiny(label):
    t = time.time()
    try:
        c = http.client.HTTPConnection("127.0.0.1", port, timeout=900)
        c.request("POST", "/v1/chat/completions", json.dumps({"model": "x", "max_tokens": 5,
            "messages": [{"role": "user", "content": "Say hi."}]}), {"Content-Type": "application/json"})
        r = c.getresponse(); r.read()
        print("--- %s: a small request was answered (HTTP %d) after %.1f s" % (label, r.status, time.time() - t), flush=True)
    except Exception as e:
        print("--- %s: small request failed after %.1f s: %s" % (label, time.time() - t, e), flush=True)
def slots(label):
    try:
        d = json.load(urllib.request.urlopen("http://127.0.0.1:%d/slots" % port, timeout=5))
        print("--- %s: slots %s" % (label, [(s.get("id"), s.get("is_processing")) for s in d]), flush=True)
    except Exception as e:
        print("--- %s: /slots: %s" % (label, e), flush=True)
def give_up(label, seed, stream, after):
    body = json.dumps({"model": "x", "max_tokens": 400, "stream": stream,
        "messages": [{"role": "user", "content": "Summarize in 10 sentences:\n" + words(seed, 1500)}]})
    c = http.client.HTTPConnection("127.0.0.1", port, timeout=after)
    t = time.time()
    try:
        c.request("POST", "/v1/chat/completions", body, {"Content-Type": "application/json"})
        r = c.getresponse(); r.read()
        print("--- %s: answered in %.1f s (no give-up)" % (label, time.time() - t), flush=True)
    except Exception as e:
        print("--- %s: caller gave up after %.1f s (%s)" % (label, time.time() - t, type(e).__name__), flush=True)
    c.close()
    slots(label + ", right after")
    tiny(label + ", right after the give-up")
    slots(label + ", then")
tiny("baseline")
slots("baseline")
t = time.time()
body = json.dumps({"model": "x", "max_tokens": 400, "messages": [{"role": "user", "content": "Summarize in 10 sentences:\n" + words("Full", 1500)}]})
c = http.client.HTTPConnection("127.0.0.1", port, timeout=1500)
c.request("POST", "/v1/chat/completions", body, {"Content-Type": "application/json"})
r = c.getresponse(); d = json.loads(r.read())
print("--- the long request, waited for: %.1f s, usage %s, timings %s" % (time.time() - t, d.get("usage"), d.get("timings")), flush=True)
give_up("no stream, gave up at 20 s", "Ann", False, 20)
give_up("stream, gave up at 20 s", "Ben", True, 20)
give_up("no stream, gave up at 90 s", "Cid", False, 90)
give_up("stream, gave up at 90 s", "Dee", True, 90)
PY
    server_log_since | tail -40
    stop_server
}

# x_owntools: what the four tools that the loop adds cost in reading time (one-off).
x_owntools() {
    title "The four tools that the loop adds"
    LEAN=1
    project notes-helper 2
    lean
    start_server .
    ask POST /ask '{"question":"How much can a hotel night cost?"}'
    LPORT=$(ps -eo args | grep -o -- "--port [0-9]*" | head -1 | cut -d' ' -f2)
    python3 - "$LPORT" "$HERE/x_request.json" <<'PY'
import json, sys, time, http.client
port = int(sys.argv[1]); req = json.load(open(sys.argv[2]))
req.pop("stream_options", None); req["stream"] = False; req["cache_prompt"] = False; req["max_tokens"] = 200
def run(label, tools, salt):
    r = dict(req); r["tools"] = tools
    r["messages"] = [dict(req["messages"][0], content=salt + req["messages"][0]["content"])] + req["messages"][1:]
    t = time.time()
    c = http.client.HTTPConnection("127.0.0.1", port, timeout=1500)
    c.request("POST", "/v1/chat/completions", json.dumps(r), {"Content-Type": "application/json"})
    d = json.loads(c.getresponse().read())
    m = d["choices"][0]["message"]
    print("--- %s: %.1f s, usage %s, timings %s, calls %s" % (label, time.time() - t, d.get("usage"), d.get("timings"),
        [(x["function"]["name"], x["function"]["arguments"]) for x in m.get("tool_calls") or []] or m.get("content")), flush=True)
own = ("ask_question", "identity_get", "load_tools", "subagent")
two = [t for t in req["tools"] if t["function"]["name"] not in own]
for i in range(3):
    run("6 tools, try %d" % i, req["tools"], "Run %da. " % i)
    run("2 tools, try %d" % i, two, "Run %db. " % i)
PY
    stop_server
}

# x_restart: a kdeps call that timed out, the next call, and the same after a restart (one-off).
x_restart() {
    title "After MODEL_TIMEOUT: the next request, then a restart"
    mkdir -p "$WORK/slowp/resources"
    cd "$WORK/slowp" || exit 1
    cat > workflow.yaml <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: slow
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /ask
        methods: [POST]
YAML
    cat > resources/answer.yaml <<'YAML'
actionId: answer
chat:
  model:
    name: llama3.2
    timeout: 20s
  context:
    prompt: "{{ get('q') }}"
YAML
    kdeps validate
    start_server .
    ask POST /ask '{"q":"Say hi."}'
    python3 -c "
import json
print(json.dumps({'q': 'Summarize in 10 sentences: ' + ' '.join('Eve%d went to the market and bought item %d.' % (i, i * 7) for i in range(1500))}))" > "$WORK/long.json"
    ask POST /ask "$(cat "$WORK/long.json")"
    ask POST /ask '{"q":"Say hi."}'
    ask POST /ask '{"q":"Say hi again."}'
    server_log_since | tail -30
    note "a second timeout, then stop kdeps, wait 15 s, start again"
    sed -i 's/Eve/Fay/g' "$WORK/long.json"
    ask POST /ask "$(cat "$WORK/long.json")"
    stop_server
    sleep 15
    ps -eo pid,args | grep -i "llamafile" | grep -v grep | cut -c1-200
    start_server .
    ask POST /ask '{"q":"Say hi."}'
    stop_server
}

telegram_bot() {
    title "Tutorial: Telegram bot (the Telegram servers are a stand-in)"
    project telegram-bot 3
    cp -r "$ROOT/assets" "$WORK/assets"
    grep -rl "https://api.telegram.org" "$WORK/assets" | xargs sed -i 's#https://api.telegram.org#http://127.0.0.1:18084#g'
    python3 "$HERE/telegram_standin.py" 18084 2> "$WORK/telegram.log" &
    local standin=$! t0
    export KDEPS_ASSETS_SRC="$WORK/assets" TELEGRAM_BOT_TOKEN=test
    kdeps validate
    for text in "/start" "When are you open?" "And on Sunday?" "Do you sell bicycles?" "¿A qué hora cierran?"; do
        t0=$(now)
        event=$(python3 -c 'import json,sys; print(json.dumps({"message": {"chat": {"id": 42}, "text": sys.argv[1]}}))' "$text")
        kdeps run . --event "$event" > "$WORK/event.log" 2>&1
        note "message '$text': the run took $(since "$t0") s"
        tail -5 "$WORK/event.log" | cut -c1-400
    done
    unset KDEPS_ASSETS_SRC TELEGRAM_BOT_TOKEN
    note "what the bot sent:"
    cat "$WORK/telegram.log"
    kill "$standin" 2>/dev/null
}

title "The computer"
kdeps --version
echo "CPUs: $(nproc)"
free -g | head -2
df -h "$HOME" | tail -1

for part in $PARTS; do
    case $part in
        quickstart) quickstart ;;
        page-summary) page_summary ;;
        ticket-desk) ticket_desk ;;
        news-digest) news_digest ;;
        notes-helper) notes_helper ;;
        telegram-bot) telegram_bot ;;
        x-timeout) x_timeout ;;
        x-restart) x_restart ;;
        x-owntools) x_owntools ;;
        *) echo "unknown part: $part" ;;
    esac
    stop_server
done
title "Done"
