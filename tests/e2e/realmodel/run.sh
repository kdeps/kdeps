#!/usr/bin/env bash
# Follows the Quickstart and the five tutorials with a real local model, as a
# newcomer does: the released kdeps, the model download, each request of the
# page. It prints each answer, how long it took, and what kdeps showed while
# the person waited. It judges nothing: a person reads the log.
#
# Usage: run.sh REPO_ROOT [quickstart|page-summary|ticket-desk|news-digest|notes-helper|telegram-bot ...]
# With no name it runs all six. It needs kdeps on the PATH, curl, python3,
# script(1), 6 GB of free disk and the network.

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

notes_helper() {
    title "Tutorial: notes helper"
    project notes-helper 2
    kdeps validate
    note "step 2 with ministral3, as the page says"
    start_server .
    ask POST /ask '{"question":"What is the wifi password of the office?"}'
    ask POST /ask '{"question":"How much can a hotel night cost?"}'
    ask POST /ask '{"question":"What is the phone number of the office?"}'
    server_log_since
    stop_server

    note "step 3: write_file in read-only mode"
    project notes-helper 3
    printf '# .env\nKDEPS_PERMISSION_MODE=read-only\n' > .env
    start_server .
    ask POST /ask '{"question":"Add a note that visitors park in row C."}'
    server_log_since
    ls notes
    stop_server
    note "step 3: workspace-write"
    project notes-helper 3
    start_server .
    ask POST /ask '{"question":"Add a note that visitors park in row C."}'
    server_log_since
    ls notes
    tail -n +1 notes/*.md
    stop_server

    note "step 4: one conversation for each user"
    project notes-helper 4
    start_server .
    ask POST /ask '{"user":"ann","question":"What is the wifi password of the office?"}'
    ask POST /ask '{"user":"ann","question":"And the network?"}'
    ask POST /ask '{"user":"ben","question":"And the network?"}'
    server_log_since
    stop_server

    note "the same step 2 with llama3.2: does the small model call the tools?"
    sed -i 's/name: ministral3/name: llama3.2/' resources/helper.yaml
    start_server .
    ask POST /ask '{"user":"cat","question":"What is the wifi password of the office?"}'
    ask POST /ask '{"user":"dan","question":"How much can a hotel night cost?"}'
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

# ---- One-off experiments: other prompts and other models -------------------

x_page_summary() {
    title "Experiment: a long page, cut to N words"
    project page-summary 3
    for words in 1500 4000; do
        sed -i "s/{{ .*toMarkdown(get('fetch').body).* }}/{{ truncateWords(toMarkdown(get('fetch').body), $words) }}/" resources/summary.yaml
        grep -n toMarkdown resources/summary.yaml
        start_server .
        ask POST /summary '{"url":"https://en.wikipedia.org/wiki/Tea"}'
        ask POST /summary '{"url":"https://kdeps.com/workflow/resources/llm"}'
        server_log_since | grep -i "warn\|error\|tokens" | cut -c1-300 | head -20
        stop_server
    done
}

tickets() {
    while IFS='|' read -r want message; do
        ask POST /tickets "$(python3 -c 'import json,sys; print(json.dumps({"message": sys.argv[1]}))' "$message")" > "$WORK/t.out"
        printf '%-22s -> %s | %s | %s\n' "$want" \
            "$(grep -o '"category": "[a-z]*"' "$WORK/t.out" | cut -d'"' -f4)" \
            "$(grep -o '"urgent": [0-9]' "$WORK/t.out")" \
            "$(head -1 "$WORK/t.out" | grep -o 'HTTP.*') $(grep -o '"summary": ".*"' "$WORK/t.out" | cut -c1-110)"
    done <<'TICKETS'
bug, urgent|The export button gives an error and I cannot send my invoices.
bug, urgent|The export button gives an error and I cannot send my invoices.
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
question|Is there a discount for schools?
bug|I get a blank page after I log in.
billing|Please cancel my subscription and send the last invoice.
TICKETS
}

x_ticket_desk() {
    title "Experiment: ticket sorter, the page as it is (${MODEL:-llama3.2})"
    project ticket-desk 4
    [ -n "${MODEL:-}" ] && sed -i "s/name: llama3.2/name: $MODEL/" resources/sort.yaml
    start_server .
    tickets
    server_log_since | grep -i "warn\|error" | cut -c1-300 | head
    stop_server
    title "Experiment: ticket sorter, a prompt that says what each category is"
    rm -rf data
    python3 - <<'PY'
import re
p = "resources/sort.yaml"
s = open(p).read()
new = """    prompt: |
      Sort this message from a customer.
      category:
      - billing: about money. A payment, an invoice, a refund, a price, a subscription.
      - bug: something in the product does not work or gives an error.
      - question: the customer asks how to do something, or asks for information.
      urgent is true only if the customer cannot work.
      summary is the message in one short sentence, in your own words.

      Message: {{ get('message') }}
"""
s = re.sub(r"    prompt: \|\n.*?Message: \{\{ get\('message'\) \}\}\n", new, s, flags=re.S)
open(p, "w").write(s)
PY
    cat resources/sort.yaml
    start_server .
    tickets
    server_log_since | grep -i "warn\|error" | cut -c1-300 | head
    stop_server
}

x_news_digest() {
    title "Experiment: news digest with a short text for each item (${MODEL:-llama3.2})"
    project news-digest 3
    [ -n "${MODEL:-}" ] && sed -i "s/name: llama3.2/name: $MODEL/" resources/digest.yaml
    sed -i "s/text: .summary/text: truncateWords(.summary, 60)/" resources/digest.yaml
    run_logged "$WORK/tick.log" "kdeps run --tick morning"
    grep -A40 "Output:" "$WORK/tick.log" | cut -c1-2500
    grep "duration_ms" "$WORK/tick.log" | tail -1
    title "Experiment: news digest, a short text and a prompt with the count"
    python3 - <<'PY'
p = "resources/digest.yaml"
s = open(p).read()
a = s.index("    prompt: |")
s = s[:a] + """    prompt: |
      Here are {{ len(get('news').data) }} news items as JSON.
      Write a digest for a busy reader: one line for each item, {{ len(get('news').data) }} lines in total.
      Each line starts with the title of the item, then says in one sentence what is new.
      Write only these lines.

      {{ toJSON(map(get('news').data, {title: .title, text: truncateWords(.summary, 60)})) }}
"""
open(p, "w").write(s)
PY
    cat resources/digest.yaml
    kdeps validate | tail -2
    run_logged "$WORK/tick.log" "kdeps run --tick morning"
    grep -A40 "Output:" "$WORK/tick.log" | cut -c1-2500
    grep "duration_ms" "$WORK/tick.log" | tail -1
}

x_notes_helper() {
    title "Experiment: notes helper with ${MODEL:-ministral3}, prompt: ${PROMPT:-page}"
    project notes-helper 3
    sed -i "s/name: ministral3/name: ${MODEL:-ministral3}/" resources/helper.yaml
    if [ "${PROMPT:-page}" = better ]; then
        python3 - <<'PY'
p = "resources/helper.yaml"
s = open(p).read()
old = s[s.index("          You answer"):s.index("\n    prompt:") + 1]
new = """          You answer questions from the notes in the folder notes/.
          Never answer from what you know: the answer is in the notes or you say that the notes do not have it.
          First call list_files with the path notes. Then call read_file for each file that can have the answer, with a path such as notes/office.md.
          To add a note, call write_file with a path such as notes/parking.md.
"""
open(p, "w").write(s.replace(old, new))
PY
    fi
    cat resources/helper.yaml
    start_server .
    ask POST /ask '{"question":"What is the wifi password of the office?"}'
    server_log_since | grep "Tool call\|tool:\|input_tokens" | cut -c1-260
    ask POST /ask '{"question":"How much can a hotel night cost?"}'
    server_log_since | grep "Tool call\|tool:\|input_tokens" | cut -c1-260
    ask POST /ask '{"question":"Add a note that visitors park in row C."}'
    server_log_since | grep "Tool call\|tool:\|input_tokens" | cut -c1-260
    ls notes
    tail -n +1 notes/*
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
        page-summary) page_summary ;;
        ticket-desk) ticket_desk ;;
        news-digest) news_digest ;;
        notes-helper) notes_helper ;;
        telegram-bot) telegram_bot ;;
        x-page-summary) x_page_summary ;;
        x-ticket-desk) x_ticket_desk ;;
        x-news-digest) x_news_digest ;;
        x-notes-helper) x_notes_helper ;;
        *) echo "unknown part: $part" ;;
    esac
    stop_server
done
title "Done"
