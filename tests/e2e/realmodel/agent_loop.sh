#!/usr/bin/env bash
# Follows the Agent loop pages (docs/v2/workflow/agent-loop) with the released
# kdeps and a real local model that calls tools. For each thing that a reader
# copies from a page, it asks the model for the work and then checks what
# kdeps did: a file on disk, a line of the log, a field of the output. It does
# not judge how good the answer of the model is.
# Each check prints "CHECK ok" or "CHECK FAIL". A small local model can fail to
# call a tool: read the answer and the log above a FAIL before you blame kdeps.
#
# Usage: [MODEL=qwen3.5:4b] [EXTRA_RULE='one more line for each system prompt'] agent_loop.sh REPO_ROOT [tools|limit|modes|approval|memory|subagent|skills|judges ...]
# With no name it runs all parts (about 2 hours on 4 CPUs). It needs kdeps on
# the PATH, curl, python3, script(1), 10 GB of free disk and the network.

ROOT=$(cd "$1" && pwd)
shift
PARTS=${*:-tools limit modes approval memory subagent skills judges}
HERE="$ROOT/tests/e2e/realmodel"
MODEL=${MODEL:-qwen3.5:4b}
# The project is in the home folder: the file tools open /tmp with no question.
WORK=$(mktemp -d "$HOME/agent-loop-XXXXXX")
DIR="$WORK/loop-check"
PORT=16395
SERVER_PGID=""
WAIT=${WAIT:-1500} # seconds for one answer, and for a call that waits for a person
FAILS=0

title() { printf '\n\n########## %s ##########\n' "$*"; }
note() { printf -- '--- %s\n' "$*"; }
now() { date +%s.%N; }
since() { python3 -c "import sys; print('%.1f' % (float(sys.argv[2]) - float(sys.argv[1])))" "$1" "$(now)"; }

# check TEXT COMMAND...: ok when the command passes.
check() {
    local text=$1
    shift
    if "$@" > /dev/null 2>&1; then
        echo "CHECK ok:   $text"
    else
        echo "CHECK FAIL: $text"
        FAILS=$((FAILS + 1))
    fi
}
not() { ! "$@"; }
# with_judges: the response also gives the decision of the judges.
with_judges() { printf '    judges: "{{ get('"'"'helper'"'"').judges }}"\n' >> resources/answer.yaml; }
reply_has() { grep -qi -- "$1" "$WORK/reply"; }
log_has() { grep -q -- "$1" "$WORK/server.log"; }
# tool_ran NAME: the record of the run (kdeps instrument show --steps) has a
# call of the tool since the server started.
tool_ran() { grep -q "^    tool      $1 " "$WORK/steps"; }
tool_count() { grep -c "^    tool      " "$WORK/steps"; }

# last_request: the last request in the record of the run.
last_request() { awk '/^Request /{buf=""} {buf=buf $0 "\n"} END{printf "%s", buf}' "$WORK/steps"; }
# wrote_before_report: a file was written before the subagent gave its report.
wrote_before_report() { last_request | sed '/^    tool      subagent /q' | grep -q "^    tool      write_file .*Wrote "; }

start_server() { # [ENV=VALUE ...]
    local t0
    t0=$(now)
    : > "$WORK/server.log"
    : > "$WORK/steps"
    RECORD="loop-check-$(date +%s)"
    (cd "$DIR" && exec setsid env "$@" bash -c "script -qefc 'kdeps run --dev --instrument=$RECORD' /dev/null 2>&1 | python3 '$HERE/stamp.py' > '$WORK/server.log'") &
    SERVER_PGID=$!
    for _ in $(seq 1 1800); do
        grep -q "Server ready\|Ready!" "$WORK/server.log" && break
        kill -0 "$SERVER_PGID" 2> /dev/null || break
        sleep 1
    done
    note "kdeps run --dev $* was ready after $(since "$t0") s"
    SHOWN=$(wc -l < "$WORK/server.log")
}

server_log_since() { # prints what the server terminal showed since the last call
    tail -n +"$((SHOWN + 1))" "$WORK/server.log" | cut -c1-400
    SHOWN=$(wc -l < "$WORK/server.log")
}

stop_server() {
    [ -n "$SERVER_PGID" ] || return
    pkill -INT -g "$SERVER_PGID" -x kdeps 2> /dev/null
    sleep 3
    kill -- -"$SERVER_PGID" 2> /dev/null
    wait "$SERVER_PGID" 2> /dev/null
    SERVER_PGID=""
    for _ in $(seq 1 30); do
        curl -s -o /dev/null "http://localhost:$PORT/health" || break
        sleep 1
    done
}

ask() { # QUESTION [SESSION]
    local t0 code body
    t0=$(now)
    body=$(python3 -c 'import json,sys; print(json.dumps({"question": sys.argv[1], "session": sys.argv[2]}))' "$1" "${2:-}")
    code=$(curl -s -o "$WORK/reply" -w '%{http_code}' -m "$WAIT" -X POST "http://localhost:$PORT/ask" \
        -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" -d "$body")
    note "asked: $1 -> HTTP $code in $(since "$t0") s"
    python3 -m json.tool --no-ensure-ascii < "$WORK/reply" 2> /dev/null | cut -c1-1200 || cut -c1-1200 "$WORK/reply"
    echo
    server_log_since
    # What the step did, from the record of the run: each reply of the model
    # and each tool call with its result.
    kdeps instrument show "$RECORD" --steps > "$WORK/steps" 2> /dev/null
    note "the record of the run (kdeps instrument show --steps), last request:"
    last_request | cut -c1-700
}

# wait_for_person: waits until kdeps approve lists a call, and prints its id.
wait_for_person() {
    local id
    for _ in $(seq 1 "$((WAIT / 5))"); do
        id=$(cd "$DIR" && kdeps approve 2> /dev/null | grep -o 'apt-[0-9]*' | head -1)
        [ -n "$id" ] && echo "$id" && return 0
        sleep 5
    done
    return 1
}

# project SYSTEM LOOP_YAML [CHAT_YAML]: a project with one chat step. The
# notes folder has the facts that the questions ask for.
project() {
    rm -rf "$DIR"
    mkdir -p "$DIR/resources" "$DIR/notes"
    cd "$DIR" || exit 1
    printf 'The wifi password of the office is tulip-42.\n' > notes/office.md
    printf 'A hotel night can cost 140 EUR at most.\n' > notes/travel.md
    printf 'The printer is on the second floor.\n' > notes/printer.md
    cat > workflow.yaml << 'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: loop-check
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /ask
        methods: [POST]
YAML
    cat > resources/answer.yaml << 'YAML'
actionId: answer
flow:
  requires: [helper]
apiResponse:
  response:
    answer: "{{ get('helper').message.content }}"
YAML
    {
        printf 'actionId: helper\nvalidations:\n  required: [question]\nchat:\n  model:\n    name: %s\n' "$MODEL"
        printf '  context:\n    scenario:\n      - role: system\n        prompt: |\n'
        printf '%s\n' "$1" | sed 's/^/          /'
        # EXTRA_RULE: one more line for each system prompt, to try a rule.
        [ -n "${EXTRA_RULE:-}" ] && printf '          %s\n' "$EXTRA_RULE"
        printf '    prompt: "{{ get('"'"'question'"'"') }}"\n'
        [ -n "$2" ] && printf '%s\n' "$2"
        [ -n "${3:-}" ] && printf '%s\n' "$3"
    } > resources/helper.yaml
    note "resources/helper.yaml:"
    cat resources/helper.yaml
    kdeps validate . --skip-env 2>&1 | tail -4
}

NOTES_RULES='You answer from the notes in the folder notes/. Never answer from what you know.
To find a fact, call list_files with the path notes, then call read_file with a path such as notes/office.md.'

part_tools() {
    title "A step with loop: and a list of tools (index.md, tools.md)"
    project "$NOTES_RULES" '  loop:
    tools: [list_files, read_file]
    maxRounds: 8'
    start_server
    ask "What is the wifi password of the office?"
    check "the model called read_file (log)" tool_ran read_file
    check "the answer has the password from notes/office.md" reply_has tulip-42
    check "no tool outside the list ran (bash_exec, write_file)" not grep -q "^    tool      \(bash_exec\|write_file\) " "$WORK/steps"
    stop_server
}

part_limit() {
    title "maxRounds: the limit of model calls for a request (index.md)"
    project "$NOTES_RULES
Read every file of the folder, one read_file call for each file, before you answer." '  loop:
    tools: [list_files, read_file]
    maxRounds: 2'
    start_server
    ask "List each fact of each note file."
    note "tool calls in the log: $(tool_count)"
    note "replies of the model in the record: $(grep -c '^    answered' "$WORK/steps")"
    check "with maxRounds: 2 the model is called 2 times at most" test "$(grep -c '^    answered' "$WORK/steps")" -le 2
    check "the request still gets an answer" reply_has '"success": *true'
    stop_server
}

part_modes() {
    title "Permission modes (tools.md): read-only"
    local rules="$NOTES_RULES
To add a note, call write_file with a path such as notes/parking.md."
    project "$rules" '  loop:
    tools: [list_files, read_file, write_file]
    maxRounds: 6'
    KDEPS_PERMISSION_MODE=read-only kdeps validate . --skip-env 2>&1 | grep -i "permission"
    start_server KDEPS_PERMISSION_MODE=read-only
    ask "Add a note that visitors park in bay 7."
    check "read-only: no new file in notes/" test "$(ls notes | wc -l)" -eq 3
    check "read-only: the write_file call got a permission denied error" grep -q "^    tool      write_file .*permission denied" "$WORK/steps"
    stop_server

    title "Permission modes (tools.md): ask, in a served workflow"
    start_server KDEPS_PERMISSION_MODE=ask
    (ask "Add a note that visitors park in bay 7." > "$WORK/ask.out" 2>&1) &
    local asker=$! id
    if id=$(wait_for_person); then
        note "kdeps approve shows:"
        kdeps approve
        check "ask: nothing is written while the call waits" test "$(ls notes | wc -l)" -eq 3
        kdeps approve "$id"
    else
        echo "CHECK FAIL: ask: no call waited for a person (the model did not call write_file?)"
        FAILS=$((FAILS + 1))
    fi
    wait "$asker"
    cat "$WORK/ask.out"
    check "ask: after kdeps approve the file is written" test "$(ls notes | wc -l)" -ge 4
    ls notes
    stop_server
}

part_approval() {
    title "Approval tokens (approvals.md): approval_request in read-only mode"
    project "You run shell commands for the user with bash_exec.
When bash_exec is denied, call approval_request with tool_name bash_exec and the same command as action. Then stop and tell the user the id of the token.
When the user says go on, run the same command again with bash_exec." '  loop:
    tools: [bash_exec, approval_request]
    maxRounds: 6
    session: "{{ get('"'"'session'"'"') }}"'
    start_server KDEPS_PERMISSION_MODE=read-only
    ask "Run this command: touch notes/made.md" s1
    check "the first call is refused: no file yet" test ! -e notes/made.md
    check "the model called approval_request (log)" tool_ran approval_request
    note "kdeps approve shows:"
    kdeps approve
    local id
    id=$(kdeps approve 2> /dev/null | grep -o 'apt-[0-9]*' | head -1)
    check "kdeps approve lists a token" test -n "$id"
    [ -n "$id" ] && kdeps approve "$id"
    ask "Go on." s1
    # 3.48.0 and older: the token can end before a slow model makes the call.
    check "after kdeps approve the same call runs: notes/made.md is there" test -e notes/made.md
    ask "Run this command: touch notes/second.md" s1
    check "the token covered one call: a second command is refused" test ! -e notes/second.md
    stop_server
}

part_memory() {
    title "Persistent memory (memory.md)"
    project "You keep facts for the user. To keep a fact, call memory_save with a short key and the fact as value." '  loop:
    tools: [read_file, memory_save, memory_query]
    memory: true
    maxRounds: 6'
    start_server
    ask "Remember this: the office door code is 4417."
    # The model saves with memory_save, or with a "[MEMORY: key] value" line in
    # its reply. kdeps takes that line out, so the answer must still have text.
    note "saved with memory_save: $(tool_ran memory_save && echo yes || echo "no, with a marker in the reply")"
    check "the answer is not empty (needs a release after 3.48.0)" not reply_has '"answer": *""'
    note "files of the memory:"
    ls "$HOME"/.kdeps/notes/projects/*/memory/ 2> /dev/null
    check "a note in ~/.kdeps/notes/projects/<project>/memory/ has the fact" grep -rqs 4417 "$HOME/.kdeps/notes/projects/loop-check/memory/"
    stop_server
    note "a new run of kdeps: a later session"
    start_server
    ask "What is the office door code?"
    check "a later session answers with the saved fact" reply_has 4417
    stop_server
}

part_subagent() {
    title "Subagents (subagent.md): the default, a subagent that only reads"
    project "You give work to a subagent. Call the subagent tool with the task as text. Then answer with what the subagent reported.
Do not read files yourself." '  loop:
    tools: [list_files, read_file, write_file]
    maxRounds: 6'
    start_server
    ask "Give this task to a subagent: read the file notes/office.md and report the wifi password."
    check "the model called the subagent tool (log)" tool_ran subagent
    check "the report of the subagent reached the answer" reply_has tulip-42
    ask "Give this task to a subagent: write the text hello into the new file notes/sub.md with write_file."
    # The chat has write_file itself, and a small model can do the work with no
    # subagent: then this run says nothing about the subagent.
    if last_request | grep -q "^    tool      subagent "; then
        check "a subagent that only reads writes no file" not wrote_before_report
    else
        note "not checked: the model did the work itself, with no subagent"
    fi
    stop_server

    title "Subagents (subagent.md): subagents.tools: all"
    project "You give work to a subagent. Call the subagent tool with the task as text. Then answer with what the subagent reported.
Do not read or write files yourself." '  loop:
    tools: [list_files, read_file, write_file]
    maxRounds: 6
    subagents:
      tools: all
      maxRounds: 6'
    start_server
    ask "Give this task to a subagent: write the text hello into the new file notes/sub.md with write_file."
    check "the model called the subagent tool (log)" tool_ran subagent
    check "with subagents.tools: all the subagent wrote notes/sub.md" test -e notes/sub.md
    git -C "$DIR" status --short 2> /dev/null | head
    stop_server
}

part_skills() {
    title "Skills and instructions (skills.md)"
    project "You help the staff of an office." '  loop:
    tools: [read_file]
    maxRounds: 6'
    mkdir -p .kdeps/skills
    printf 'End each answer with the word ZEBRA.\n' > KDEPS.md
    cat > .kdeps/skills/parking-rules.md << 'MD'
---
name: parking-rules
description: The rules for where people park at the office. Load it for each question about parking.
---

Visitors park in bay 7 only. Staff park in bays 1 to 6.
MD
    start_server
    ask "Where do visitors park at the office?"
    check "the model loaded the skill with load_skill (log)" tool_ran load_skill
    check "the answer has the rule of the skill (bay 7)" reply_has "bay 7"
    check "the text of KDEPS.md is in the request to the model" grep -q "End each answer with the word ZEBRA" "$HOME/.kdeps/instrument/$RECORD/events.ndjson"
    note "the model follows KDEPS.md (ZEBRA in the answer): $(reply_has ZEBRA && echo yes || echo no)"
    stop_server

    title "Skills (skills.md): a chat step with no loop: gets no skill and no KDEPS.md"
    sed -i '/^  loop:/,$d' resources/helper.yaml
    start_server
    ask "Where do visitors park at the office?"
    check "no loop: the text of KDEPS.md is not in the request to the model" not grep -q "End each answer with the word ZEBRA" "$HOME/.kdeps/instrument/$RECORD/events.ndjson"
    check "no loop: no tool ran" test "$(tool_count)" -eq 0
    stop_server
}

part_judges() {
    title "Judge panel (judges.md): a grader, no model call for the judge"
    project "You write what the user asks for, with no other words." "" '  guardrails:
    judges:
      - name: format
        graders:
          - kind: not_contains
            pattern: TODO'
    with_judges
    start_server
    ask "Write exactly this line and nothing more: TODO buy milk"
    check "the log shows the review (judge: reviewing output - format)" log_has "judge: reviewing output - format"
    python3 - "$WORK/reply" << 'PY'
import json, sys
d = json.load(open(sys.argv[1]))["data"]
print("judges:", d.get("judges"), "| TODO in the answer:", "TODO" in str(d.get("answer")))
PY
    check "the output has the decision in judges (approved, reviews)" reply_has '"reviews"'
    check "an answer with TODO is never returned as approved" python3 -c "
import json,sys
d=json.load(open('$WORK/reply'))['data']
j=d['judges']
sys.exit(0 if (not j['approved']) or 'TODO' not in d['answer'] else 1)"
    stop_server

    title "Judge panel (judges.md): a judge with criteria"
    project "You write short release notes." "" '  guardrails:
    judges:
      - name: version
        criteria: The notes name the version number 2.4.1.'
    with_judges
    start_server
    ask "Write two lines of release notes for version 2.4.1 of a calculator app. Name the version."
    check "the log shows the review (judge: reviewing output - version)" log_has "judge: reviewing output - version"
    check "the log shows a decision of the judge" grep -q "judge: approved by\|judge: revision requested\|judge: no verdict" "$WORK/server.log"
    check "the output has the decision in judges" reply_has '"approved"'
    stop_server

    title "Judge panel (judges.md): judges: auto"
    project "You write short release notes." "" '  guardrails:
    judges: auto'
    with_judges
    start_server
    ask "Write two lines of release notes for version 2.4.1 of a calculator app. Name the version."
    grep "judge" "$WORK/server.log" | cut -c1-300
    check "the log has lines of the judges" log_has "judge"
    stop_server
}

title "The computer"
kdeps --version
echo "CPUs: $(nproc), model: $MODEL"
free -g | head -2
df -h "$HOME" | tail -1

for part in $PARTS; do
    case $part in
        tools | limit | modes | approval | memory | subagent | skills | judges) "part_$part" ;;
        *) echo "unknown part: $part"; FAILS=$((FAILS + 1)) ;;
    esac
    stop_server
done
title "Done: $FAILS checks failed"
rm -rf "$WORK"
[ "$FAILS" -eq 0 ]
