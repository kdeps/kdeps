#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
# Licensed under the Apache License, Version 2.0
#
# Every kdeps new template does what its next steps say, with the mock LLM.
# api-service is test_golden_path.sh. component is made inside an api-service
# project and called from a resource. whatsapp-bot runs without its Meta
# credentials: the start must name each missing value.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the kdeps new templates..."

TP_DIR=$(mktemp -d)
TP_HOME="$TP_DIR/home"
mkdir -p "$TP_HOME"
TP_PID=""
tp_cleanup() {
    if [ -n "$TP_PID" ]; then
        kill "$TP_PID" 2>/dev/null || true
        wait "$TP_PID" 2>/dev/null || true
    fi
    rm -rf "$TP_DIR"
}
trap tp_cleanup EXIT

tp_python() {
    if command -v python3 >/dev/null 2>&1; then python3 "$@"; else python "$@"; fi
}

# tp_new TEMPLATE MANIFEST: kdeps new and kdeps validate. Leaves the shell in the project.
tp_new() {
    local tpl=$1 manifest=$2
    cd "$TP_DIR" || return 1
    if ! "$KDEPS_BIN" new "t-$tpl" --template "$tpl" </dev/null >"$TP_DIR/$tpl-new.log" 2>&1; then
        test_failed "templates - $tpl: kdeps new" "$(tail -5 "$TP_DIR/$tpl-new.log")"
        return 1
    fi
    cd "t-$tpl" || return 1
    if ! WHATSAPP_ACCESS_TOKEN=tpl-wa-token WHATSAPP_PHONE_NUMBER_ID=123 WHATSAPP_VERIFY_TOKEN=v WHATSAPP_APP_SECRET=s \
        "$KDEPS_BIN" validate "$manifest" </dev/null >"$TP_DIR/$tpl-validate.log" 2>&1; then
        test_failed "templates - $tpl: kdeps validate" "$(tail -5 "$TP_DIR/$tpl-validate.log")"
        return 1
    fi
    test_passed "templates - $tpl: kdeps new and kdeps validate"
}

tp_sql_agent() {
    local log="$TP_DIR/sql-run.log" data body code
    tp_new sql-agent workflow.yaml || return 0
    # The template has its own database: the evals and the run need nothing else.
    if env -u KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION -u KDEPS_API_AUTH_TOKEN "$KDEPS_BIN" test . \
        </dev/null >"$TP_DIR/sql-test.log" 2>&1 && grep -q "3 passed, 0 failed" "$TP_DIR/sql-test.log" &&
        [ ! -e data ]; then
        test_passed "templates - sql-agent: kdeps test passes on a database of its own"
    else
        test_failed "templates - sql-agent: kdeps test passes on a database of its own" "$(tail -5 "$TP_DIR/sql-test.log")"
    fi
    env -u KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION KDEPS_API_AUTH_TOKEN=tpl-token \
        "$KDEPS_BIN" run workflow.yaml </dev/null >"$log" 2>&1 &
    TP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$TP_PID" "$log"; then
        fail_server_startup "templates - sql-agent: kdeps run ready" "$log"
        return 0
    fi

    # The printed command must pass the template's own validation.
    data=$(grep -oE "\-d '[^']*'" "$log" | head -1 | sed "s/^-d '//; s/'\$//")
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/query" \
        -H "Authorization: Bearer tpl-token" -H "Content-Type: application/json" \
        -d "$data" --max-time 30)
    code=$(tail -1 <<<"$body")
    if [ "$data" = '{"status":"active"}' ] && [ "$code" = "200" ] && grep -q 'ada' <<<"$body"; then
        test_passed "templates - sql-agent: the printed curl command returns the rows"
    else
        test_failed "templates - sql-agent: the printed curl command returns the rows" "body $data: HTTP $code $(head -c 300 <<<"$body")"
    fi

    code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "http://127.0.0.1:16395/api/query" \
        -H "Authorization: Bearer tpl-token" -H "Content-Type: application/json" \
        -d '{"status":"nope"}' --max-time 30)
    if [ "$code" = "400" ]; then
        test_passed "templates - sql-agent: a status outside the enum is a 400"
    else
        test_failed "templates - sql-agent: a status outside the enum is a 400" "HTTP $code"
    fi
    kill "$TP_PID" 2>/dev/null
    wait "$TP_PID" 2>/dev/null
    TP_PID=""

    # Without databases:, validate exits non-zero and names the variable to set.
    sed '/^databases:/,/^$/d' workflow.yaml >workflow.tmp && mv workflow.tmp workflow.yaml
    if env -u KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION "$KDEPS_BIN" validate workflow.yaml \
        </dev/null >"$TP_DIR/sql-validate-missing.log" 2>&1; then
        test_failed "templates - sql-agent: validate fails without the connection" "exit 0"
    elif grep -q 'export KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION=' "$TP_DIR/sql-validate-missing.log" \
        && grep -q 'missing runtime configuration: sql connection "main"' "$TP_DIR/sql-validate-missing.log"; then
        test_passed "templates - sql-agent: validate fails without the connection and names it"
    else
        test_failed "templates - sql-agent: validate names the missing connection" \
            "$(tail -5 "$TP_DIR/sql-validate-missing.log")"
    fi

    # Under --dev, a failed request names its cause, not only "Internal server error".
    env -u KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION KDEPS_API_AUTH_TOKEN=tpl-token \
        "$KDEPS_BIN" run workflow.yaml --dev </dev/null >"$TP_DIR/sql-dev.log" 2>&1 &
    TP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$TP_PID" "$TP_DIR/sql-dev.log"; then
        fail_server_startup "templates - sql-agent: kdeps run --dev ready" "$TP_DIR/sql-dev.log"
        return 0
    fi
    body=$(curl -s -X POST "http://127.0.0.1:16395/api/query" \
        -H "Authorization: Bearer tpl-token" -H "Content-Type: application/json" \
        -d '{"status":"active"}' --max-time 30)
    if grep -q "KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION" <<<"$body"; then
        test_passed "templates - sql-agent: --dev names the missing connection in the response"
    else
        test_failed "templates - sql-agent: --dev names the missing connection in the response" "$(head -c 300 <<<"$body")"
    fi
    kill "$TP_PID" 2>/dev/null
    wait "$TP_PID" 2>/dev/null
    TP_PID=""
}

tp_assistant() {
    local out
    tp_new assistant workflow.yaml || return 0
    out=$(printf 'Say hello.\n' | "$KDEPS_BIN" run workflow.yaml 2>&1)
    if grep -q "MOCK REPLY" <<<"$out"; then
        test_passed "templates - assistant: a prompt line gets the model's reply"
    else
        test_failed "templates - assistant: a prompt line gets the model's reply" "$(tail -8 <<<"$out")"
    fi
}

tp_agency() {
    local log="$TP_DIR/agency-run.log" body code
    tp_new agency agency.yaml || return 0
    KDEPS_API_AUTH_TOKEN=tpl-token "$KDEPS_BIN" run agency.yaml </dev/null >"$log" 2>&1 &
    TP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$TP_PID" "$log"; then
        fail_server_startup "templates - agency: kdeps run agency.yaml ready" "$log"
        return 0
    fi
    # The entry agent asks the helper agent (agent: step); the helper's chat answers.
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer tpl-token" -H "Content-Type: application/json" \
        -d '{"q":"Hello!"}' --max-time 30)
    code=$(tail -1 <<<"$body")
    if [ "$code" = "200" ] && grep -q '"answer":"MOCK REPLY"' <<<"$body" && grep -q '"from":"helper"' <<<"$body"; then
        test_passed "templates - agency: the entry agent returns the helper agent's answer"
    else
        test_failed "templates - agency: the entry agent returns the helper agent's answer" "HTTP $code $(head -c 300 <<<"$body")"
    fi
    if grep -q '/api/v1/chat' "$log" && grep -q "d '{\"q\":\"Hello!\"}'" "$log"; then
        test_passed "templates - agency: kdeps run prints a Try it command for the entry agent"
    else
        test_failed "templates - agency: kdeps run prints a Try it command for the entry agent" "$(tail -8 "$log")"
    fi
    # A broken body, a wrong method and a wrong path get a JSON error that says what is wrong.
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer tpl-token" -d '{"q": Hello}' --max-time 30)
    if [ "$(tail -1 <<<"$body")" = "400" ] && grep -q '"code":"BAD_REQUEST"' <<<"$body" \
        && grep -q 'the request body is not valid JSON' <<<"$body"; then
        test_passed "templates - agency: a broken JSON body gets 400 'not valid JSON'"
    else
        test_failed "templates - agency: a broken JSON body gets 400 'not valid JSON'" "$(head -c 300 <<<"$body")"
    fi
    body=$(curl -s -w '\n%{http_code}' "http://127.0.0.1:16395/api/v1/chat" -H "Authorization: Bearer tpl-token" --max-time 30)
    if [ "$(tail -1 <<<"$body")" = "405" ] && grep -q '"code":"METHOD_NOT_ALLOWED"' <<<"$body" \
        && grep -q '/api/v1/chat takes POST, not GET' <<<"$body"; then
        test_passed "templates - agency: a wrong method gets a JSON 405 that names the method"
    else
        test_failed "templates - agency: a wrong method gets a JSON 405 that names the method" "$(head -c 300 <<<"$body")"
    fi
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chta" \
        -H "Authorization: Bearer tpl-token" --max-time 30)
    if [ "$(tail -1 <<<"$body")" = "404" ] && grep -q '"code":"NOT_FOUND"' <<<"$body" \
        && grep -q "routes: POST /api/v1/chat, GET /health" <<<"$body" && ! grep -q '_kdeps' <<<"$body"; then
        test_passed "templates - agency: a wrong path gets a JSON 404 that lists the routes"
    else
        test_failed "templates - agency: a wrong path gets a JSON 404 that lists the routes" "$(head -c 300 <<<"$body")"
    fi
    kill "$TP_PID" 2>/dev/null
    wait "$TP_PID" 2>/dev/null
    TP_PID=""
}

tp_whatsapp_bot() {
    local out
    tp_new whatsapp-bot workflow.yaml || return 0
    # Without the reply values, validate exits non-zero and names both.
    out=$(env -u WHATSAPP_ACCESS_TOKEN -u WHATSAPP_PHONE_NUMBER_ID "$KDEPS_BIN" validate workflow.yaml </dev/null 2>&1)
    if [ $? -ne 0 ] && grep -q "export WHATSAPP_PHONE_NUMBER_ID=" <<<"$out" \
        && grep -q "WHATSAPP_ACCESS_TOKEN=.*, or set the vault secret whatsapp_access_token" <<<"$out"; then
        test_passed "templates - whatsapp-bot: validate names the missing reply values"
    else
        test_failed "templates - whatsapp-bot: validate names the missing reply values" "$(tail -8 <<<"$out")"
    fi
    out=$(env -u WHATSAPP_VERIFY_TOKEN -u WHATSAPP_APP_SECRET WHATSAPP_ACCESS_TOKEN=t WHATSAPP_PHONE_NUMBER_ID=123 \
        "$KDEPS_BIN" run workflow.yaml </dev/null 2>&1)
    if grep -q "WHATSAPP_VERIFY_TOKEN" <<<"$out" && grep -q "WHATSAPP_APP_SECRET" <<<"$out" \
        && ! grep -q "Ready!" <<<"$out"; then
        test_passed "templates - whatsapp-bot: no credentials names both values and prints no Ready"
    else
        test_failed "templates - whatsapp-bot: no credentials names both values and prints no Ready" "$(tail -8 <<<"$out")"
    fi
}

# The component template, used as its next steps say: made inside a project,
# found in components/<name>/ and called from a resource. It starts on PyBot
# like every template, so the first call downloads no 1.1 GB model.
tp_component() {
    local log="$TP_DIR/component-run.log" out body code
    tp_new api-service workflow.yaml || return 0
    out=$("$KDEPS_BIN" new greeter --template component </dev/null 2>&1)
    # Windows prints the native separator: components\greeter.
    if grep -qE 'kdeps validate components[/\\]greeter' <<<"$out" \
        && "$KDEPS_BIN" validate components/greeter </dev/null >/dev/null 2>&1; then
        test_passed "templates - component: kdeps new in a project, then its kdeps validate step"
    else
        test_failed "templates - component: kdeps new in a project, then its kdeps validate step" "$(tail -8 <<<"$out")"
        return 0
    fi
    if grep -qE '^        name: pybot$' components/greeter/component.yaml \
        && ! grep -qE '^        name: llama' components/greeter/component.yaml; then
        test_passed "templates - component: the new component starts on PyBot"
    else
        test_failed "templates - component: the new component starts on PyBot" "$(grep -n 'name:' components/greeter/component.yaml)"
    fi

    printf 'actionId: ask\nname: Ask\ncomponent:\n  name: greeter\n  with:\n    question: "Say hello."\n' >resources/ask.yaml
    tp_python - <<'PY'
p = "resources/response.yaml"
s = open(p).read()
s = s.replace("    - llm\n", "    - llm\n    - ask\n", 1)
s = s.rstrip("\n") + "\n    asked: get('ask')\n"
open(p, "w").write(s)
PY
    KDEPS_API_AUTH_TOKEN=tpl-token "$KDEPS_BIN" run workflow.yaml </dev/null >"$log" 2>&1 &
    TP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$TP_PID" "$log"; then
        fail_server_startup "templates - component: kdeps run ready" "$log"
        return 0
    fi
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer tpl-token" -H "Content-Type: application/json" \
        -d '{"q":"hi"}' --max-time 60)
    code=$(tail -1 <<<"$body")
    if [ "$code" = "200" ] && grep -q '"asked":' <<<"$body" && grep -q "MOCK REPLY" <<<"$body"; then
        test_passed "templates - component: a resource that calls it gets its answer"
    else
        test_failed "templates - component: a resource that calls it gets its answer" "HTTP $code $(head -c 300 <<<"$body")"
    fi
    kill "$TP_PID" 2>/dev/null
    wait "$TP_PID" 2>/dev/null
    TP_PID=""
}

# kdeps test works in every new project with no token, no model start and
# no setup: api-service runs its evals (mock: answers its chat step), agency
# runs example-agent's, the bots give an event to theirs, the assistant has no route and gives an input.
# No mock LLM: a model start would show as "Starting pybot".
tp_test_every_template() {
    local tpl dir log want
    for tpl in api-service agency assistant email-bot github-bot telegram-bot whatsapp-bot; do
        dir="$TP_DIR/kt-$tpl"
        log="$TP_DIR/kt-$tpl.log"
        (cd "$TP_DIR" && "$KDEPS_BIN" new "kt-$tpl" --template "$tpl" </dev/null >/dev/null 2>&1) || {
            test_failed "templates - $tpl: kdeps test" "kdeps new failed"
            continue
        }
        case "$tpl" in
            api-service) want="3 passed, 0 failed" ;; # the answer case is mocked: no model
            agency) want="3 passed, 0 failed" ;;      # example-agent's evals
            telegram-bot | whatsapp-bot) want="2 passed, 0 failed" ;; # an event and mocks: no token
            *) want="1 passed, 0 failed" ;; # assistant: input: and a mocked tool call; email-bot, github-bot: an event and mocks
        esac
        if (cd "$dir" && env -u KDEPS_API_AUTH_TOKEN -u KDEPS_LLM_OVERRIDE_URL -u WHATSAPP_ACCESS_TOKEN -u WHATSAPP_PHONE_NUMBER_ID \
            -u TELEGRAM_BOT_TOKEN -u TELEGRAM_TOKEN -u EMAIL_ADDRESS -u EMAIL_PASSWORD -u GITHUB_TOKEN -u GH_TOKEN -u GITHUB_REPOSITORY "$KDEPS_BIN" test </dev/null >"$log" 2>&1) && grep -q "$want" "$log" &&
            ! grep -q "Starting pybot" "$log"; then
            test_passed "templates - $tpl: kdeps test exits 0 ($want) and starts no model"
        else
            test_failed "templates - $tpl: kdeps test exits 0 ($want) and starts no model" "$(tail -5 "$log")"
        fi
    done
}

# A template that needs setup prints kdeps env with each variable between "cd"
# and "kdeps run --dev". Set to any value, exactly those variables make
# kdeps validate pass.
tp_setup_lines() {
    local tpl dir log vars v envs
    for tpl in email-bot github-bot telegram-bot whatsapp-bot; do
        dir="$TP_DIR/ks-$tpl"
        log="$TP_DIR/ks-$tpl-new.log"
        (cd "$TP_DIR" && SHELL=/bin/bash "$KDEPS_BIN" new "ks-$tpl" --template "$tpl" </dev/null >"$log" 2>&1) || {
            test_failed "templates - $tpl: kdeps new prints the setup lines" "kdeps new failed"
            continue
        }
        vars=$(awk '/^Next steps:/ {on=1; next} on && /^  kdeps env / {sub(/.* asks for /, ""); gsub(/, /, "\n"); print} on && /^$/ {exit}' "$log")
        if [ -n "$vars" ] && awk '/^  cd /{c=NR} /^  kdeps env /{e=NR} /^  kdeps run --dev/{r=NR} END{exit !(c && e>c && r>e)}' "$log"; then
            test_passed "templates - $tpl: kdeps new prints the setup lines before the run line ($(echo $vars))"
        else
            test_failed "templates - $tpl: kdeps new prints the setup lines before the run line" "$(grep -A8 'Next steps' "$log")"
            continue
        fi
        envs=()
        for v in $vars; do envs+=("$v=e2e-value"); done
        if (cd "$dir" && env -u KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION -u WHATSAPP_ACCESS_TOKEN -u WHATSAPP_PHONE_NUMBER_ID \
            -u TELEGRAM_BOT_TOKEN -u TELEGRAM_TOKEN -u EMAIL_ADDRESS -u EMAIL_PASSWORD -u GITHUB_TOKEN -u GH_TOKEN -u GITHUB_REPOSITORY "${envs[@]}" "$KDEPS_BIN" validate </dev/null >"$TP_DIR/ks-$tpl-validate.log" 2>&1); then
            test_passed "templates - $tpl: the printed variables are all kdeps validate needs"
        else
            test_failed "templates - $tpl: the printed variables are all kdeps validate needs" "$(tail -5 "$TP_DIR/ks-$tpl-validate.log")"
        fi
    done
}

tp_run() {
    export HOME="$TP_HOME" USERPROFILE="$TP_HOME" # source_isolated puts them back
    unset KDEPS_SCALE_DIRECT
    tp_test_every_template
    tp_setup_lines
    tp_sql_agent
    tp_assistant
    tp_agency
    tp_whatsapp_bot
    tp_component
}

tp_run
cd "$SCRIPT_DIR" || true
