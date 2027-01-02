#!/usr/bin/env bash
# Follows the Quickstart, Make your first agent your own and the five tutorials with the real local models, as
# a newcomer does: the released kdeps, the model downloads, each request of
# the page. It prints each answer, how long it took, and what kdeps showed
# while the person waited. It judges nothing: a person reads the log.
# Run it after a change to a model step of those pages, or to the models.
#
# Usage: [LEAN=1] run.sh REPO_ROOT [quickstart|customize|page-summary|ticket-desk|news-digest|notes-helper|telegram-bot|examples ...]
# With no name it runs the first seven; "examples" runs the chat examples that
# call tools, and needs uv. It needs kdeps on the PATH, curl, python3,
# script(1), 10 GB of free disk and the network.

ROOT=$(cd "$1" && pwd)
shift
PARTS=${*:-quickstart customize page-summary ticket-desk news-digest notes-helper telegram-bot}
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
    : > "$WORK/reply"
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

customize() {
    title "Make your first agent your own"
    cd "$WORK" || exit 1
    rm -rf nora
    kdeps new nora
    cd nora || return
    kdeps model llama3.2
    python3 "$HERE/customize.py" "$ROOT/docs/v2/workflow/customize.md" role
    kdeps validate
    start_server .
    for q in "What can I make with eggs and spinach?" "Who are you?" "A quick dinner for two?"; do
        ask POST /api/v1/chat "{\"q\":\"$q\"}"
    done
    stop_server
    note "a step that looks something up"
    kdeps add http_request weather --before llm \
        --with "url=https://api.open-meteo.com/v1/forecast?latitude=52.37&longitude=4.89&current=temperature_2m,rain"
    python3 "$HERE/customize.py" "$ROOT/docs/v2/workflow/customize.md" prompt
    kdeps validate
    start_server .
    for q in "What can I cook in this weather?" "What is the temperature in Amsterdam now?"; do
        ask POST /api/v1/chat "{\"q\":\"$q\"}"
    done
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

examples() {
    title "examples/tools"
    cp -r "$ROOT/examples/tools" "$WORK/tools"
    start_server "$WORK/tools"
    ask POST /api/v1/tools '{"q": "Calculate 15 percent of 847. Use the tool."}'
    ask POST /api/v1/tools '{"q": "What is the square root of 1521, plus 2 to the power of 10?"}'
    ask POST /api/v1/tools '{"q": "Find shoes in the product database."}'
    server_log_since
    stop_server

    title "examples/llm-chat-tools"
    cp -r "$ROOT/examples/llm-chat-tools" "$WORK/chat-tools"
    local q t0
    for q in "What is 12 * (3 + 4)?" "Format this JSON: {\"b\":1,\"a\":[1,2]}" "Convert the color #ff8800 to RGB" "Make a random password of 16 characters"; do
        t0=$(now)
        (cd "$WORK/chat-tools" && printf '%s\n' "$q" | timeout 900 kdeps run > "$WORK/chat.log" 2>&1)
        note "'$q' took $(since "$t0") s"
        tail -25 "$WORK/chat.log"
    done

    title "Agencies: a chat selects the agent"
    local a="$WORK/desk" name
    mkdir -p "$a/agents/desk/resources"
    printf 'apiVersion: kdeps.io/v1\nkind: Agency\nmetadata:\n  name: desk\n  version: "1.0.0"\n  targetAgentId: desk\nagents:\n  - agents/desk\n  - agents/billing-agent\n  - agents/support-agent\n' > "$a/agency.yaml"
    printf 'apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: desk\n  version: "1.0.0"\n  targetActionId: answer\ndeploy:\n  apiServer:\n    portNum: %s\n    routes:\n      - path: /api/v1/desk\n        methods: [POST]\n' "$PORT" > "$a/agents/desk/workflow.yaml"
    printf 'actionId: answer\nflow:\n  requires: [route]\napiResponse:\n  success: true\n  response: "{{ get('"'route'"') }}"\n' > "$a/agents/desk/resources/answer.yaml"
    python3 - "$ROOT/docs/v2/agencies/agent-resource.md" "$a/agents/desk/resources" <<'PY'
import re, sys
page = open(sys.argv[1], encoding="utf-8").read()
block = re.search(r"```yaml\n(# resources/classify\.yaml.*?)```", page, re.S).group(1)
for part in block.split("---\n"):
    name = re.match(r"# resources/(\S+)", part).group(1)
    open(f"{sys.argv[2]}/{name}", "w", encoding="utf-8").write(part)
PY
    for name in billing-agent support-agent; do
        mkdir -p "$a/agents/$name"
        printf 'apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: %s\n  version: "1.0.0"\n  targetActionId: answer\ndeploy:\n  runtime:\n    timezone: UTC\nresources:\n  - actionId: answer\n    apiResponse:\n      success: true\n      response: {agent: %s}\n' "$name" "$name" > "$a/agents/$name/workflow.yaml"
    done
    kdeps validate "$a"
    start_server "$a"
    for q in "I was charged two times this month" "The app crashes when I open it" "Where is my invoice?" "I see error 500 after the login"; do
        ask POST /api/v1/desk "{\"q\": \"$q\"}"
    done
    server_log_since
    stop_server
}

title "The computer"
kdeps --version
echo "CPUs: $(nproc)"
free -g | head -2
df -h "$HOME" | tail -1

for part in $PARTS; do
    case $part in
        quickstart) quickstart ;;
        customize) customize ;;
        page-summary) page_summary ;;
        ticket-desk) ticket_desk ;;
        news-digest) news_digest ;;
        notes-helper) notes_helper ;;
        telegram-bot) telegram_bot ;;
        examples) examples ;;
        *) echo "unknown part: $part"; exit 2 ;;
    esac
    stop_server
done
title "Done"
