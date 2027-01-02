#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
# Licensed under the Apache License, Version 2.0
#
# The README quickstart, end to end, with no manual input:
# kdeps new -> kdeps validate -> kdeps run -> the printed curl command -> 200.
# stdin is closed, so a prompt fails the test. Each step is timed.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the golden path (new, validate, run, first reply)..."

GP_DIR=$(mktemp -d)
GP_HOME="$GP_DIR/home"
mkdir -p "$GP_HOME"
GP_LOG="$GP_DIR/run.log"
GP_PID=""
gp_cleanup() {
    if [ -n "$GP_PID" ]; then
        kill "$GP_PID" 2>/dev/null || true
        wait "$GP_PID" 2>/dev/null || true
    fi
    docker rm -f kdeps-golden-path >/dev/null 2>&1 || true
    rm -rf "$GP_DIR"
}
trap gp_cleanup EXIT

gp_now() { date +%s; }

# gp_ascii_output LOG LABEL: the output has only ASCII text. A rocket or a
# check mark prints as boxes or mojibake on Windows consoles and in CI logs.
gp_ascii_output() {
    local bad
    bad=$(LC_ALL=C grep -n $'[\x80-\xff]' "$1" | head -3)
    if [ -z "$bad" ]; then
        test_passed "golden path - $2 prints only ASCII"
    else
        test_failed "golden path - $2 prints only ASCII" "$bad"
    fi
}

gp_run() {
    local t0 out rc url body code
    cd "$GP_DIR" || return 0
    export HOME="$GP_HOME" USERPROFILE="$GP_HOME" # source_isolated puts them back
    unset KDEPS_API_AUTH_TOKEN KDEPS_SCALE_DIRECT

    # No name: say what to type, not only the argument count.
    out=$("$KDEPS_BIN" new </dev/null 2>&1)
    rc=$?
    if [ "$rc" -ne 0 ] && grep -q "needs a project name" <<<"$out" &&
        grep -q "kdeps new my-agent" <<<"$out"; then
        test_passed "golden path - kdeps new with no name says what to type"
    else
        test_failed "golden path - kdeps new with no name says what to type" "exit $rc: $(tail -3 <<<"$out")"
    fi

    t0=$(gp_now)
    if "$KDEPS_BIN" new my-agent </dev/null >"$GP_DIR/new.log" 2>&1; then
        test_passed "golden path - kdeps new ($(($(gp_now) - t0))s)"
    else
        test_failed "golden path - kdeps new" "$(tail -5 "$GP_DIR/new.log")"
        return 0
    fi
    # No terminal: the asset download prints the first item, each tenth and
    # the last, not one line for each item.
    gp_lines=$(grep -c "downloaded [0-9]*/[0-9]*" "$GP_DIR/new.log" || true)
    if [ "$gp_lines" -le 12 ]; then
        test_passed "golden path - kdeps new prints at most 12 download lines ($gp_lines)"
    else
        test_failed "golden path - kdeps new prints at most 12 download lines" "$gp_lines lines"
    fi
    cd my-agent || return 0

    t0=$(gp_now)
    if "$KDEPS_BIN" validate workflow.yaml </dev/null >"$GP_DIR/validate.log" 2>&1; then
        test_passed "golden path - kdeps validate ($(($(gp_now) - t0))s)"
    else
        test_failed "golden path - kdeps validate" "$(tail -5 "$GP_DIR/validate.log")"
        return 0
    fi

    # kdeps test needs no token and no model: the template evals pass as is.
    # The engine log is off by default, so the expected 400 case prints no
    # ERROR line.
    t0=$(gp_now)
    if "$KDEPS_BIN" test . </dev/null >"$GP_DIR/test.log" 2>&1 &&
        grep -q "3 passed, 0 failed" "$GP_DIR/test.log" &&
        ! grep -q "\[ERROR\]" "$GP_DIR/test.log"; then
        test_passed "golden path - kdeps test ($(($(gp_now) - t0))s)"
    else
        test_failed "golden path - kdeps test" "$(tail -5 "$GP_DIR/test.log")"
    fi

    # No token and no terminal: one clear error, no worker started.
    out=$("$KDEPS_BIN" run workflow.yaml </dev/null 2>&1)
    rc=$?
    if [ "$rc" -ne 0 ] && [ "$(grep -c "requires KDEPS_API_AUTH_TOKEN" <<<"$out")" = 1 ] &&
        grep -q "kdeps run --dev makes a token.*set KDEPS_API_AUTH_TOKEN" <<<"$out" &&
        ! grep -q "Missing runtime configuration" <<<"$out" &&
        ! grep -q "scale to zero" <<<"$out"; then
        test_passed "golden path - no token gives one clear error"
    else
        test_failed "golden path - no token gives one clear error" "exit $rc: $(tail -5 <<<"$out")"
    fi

    t0=$(gp_now)
    KDEPS_API_AUTH_TOKEN=golden-token "$KDEPS_BIN" run workflow.yaml </dev/null >"$GP_LOG" 2>&1 &
    GP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$GP_PID" "$GP_LOG"; then
        fail_server_startup "golden path - kdeps run ready" "$GP_LOG"
        return 0
    fi
    test_passed "golden path - kdeps run ready ($(($(gp_now) - t0))s)"

    url=$(grep -oE 'curl -X POST http://[^ ]+' "$GP_LOG" | head -1 | sed 's/^curl -X POST //')
    if [ -n "$url" ] && grep -q 'Bearer \$KDEPS_API_AUTH_TOKEN' "$GP_LOG"; then
        test_passed "golden path - prints a curl command ($url)"
    else
        test_failed "golden path - prints a curl command" "no 'Try it' command in the run output"
        url="http://127.0.0.1:${KDEPS_BOUND_PORT}/api/v1/chat"
    fi
    # Send the printed body as-is: it must pass the template's validations.
    data=$(grep -oE "\-d '[^']*'" "$GP_LOG" | head -1 | sed "s/^-d '//; s/'\$//")
    if [ "$data" = '{"q":"Hello!"}' ]; then
        test_passed "golden path - the curl command sends the required fields"
    else
        test_failed "golden path - the curl command sends the required fields" "body: ${data:-none}"
        data='{"q":"Hello!"}'
    fi

    t0=$(gp_now)
    body=$(curl -s -w '\n%{http_code}' -X POST "$url" \
        -H "Authorization: Bearer golden-token" \
        -H "Content-Type: application/json" -d "$data" --max-time 60)
    code=$(tail -1 <<<"$body")
    if [ "$code" = "200" ] && grep -q '"answer":"' <<<"$body" && grep -q '"success":true' <<<"$body"; then
        test_passed "golden path - first reply 200 ($(($(gp_now) - t0))s)"
    else
        test_failed "golden path - first reply 200" "HTTP $code: $(head -c 300 <<<"$body")"
    fi
    # The page of the project: printed, served with no token. The API route
    # still needs the token.
    body=$(curl -s --max-time 10 "http://127.0.0.1:${KDEPS_BOUND_PORT}/")
    code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$url" \
        -H "Content-Type: application/json" -d "$data" --max-time 10)
    if grep -A1 "^Open in a browser:" "$GP_LOG" | grep -q "http://localhost:${KDEPS_BOUND_PORT}/" &&
        grep -q "<title>my-agent</title>" <<<"$body" && [ "$code" = "401" ]; then
        test_passed "golden path - the page opens with no token, the API route needs it"
    else
        test_failed "golden path - the page opens with no token, the API route needs it" \
            "API with no token: HTTP $code; page: $(head -c 200 <<<"$body")"
    fi
    kill "$GP_PID" 2>/dev/null
    wait "$GP_PID" 2>/dev/null
    GP_PID=""
    gp_ascii_output "$GP_DIR/new.log" "kdeps new"
    gp_ascii_output "$GP_LOG" "kdeps run"

    gp_bare_commands
    gp_printed_next_step
    gp_tryit_shell
    gp_sign_in_link
    gp_real_pybot
    gp_real_pybot_warm
    gp_deploy_binary
    gp_deploy_docker
}

# In the project folder the path is optional: kdeps validate and kdeps run
# work on the current folder, and the run answers its printed command.
gp_bare_commands() {
    local log="$GP_DIR/bare.log" out body
    [ -f workflow.yaml ] || return 0
    gp_cleanup_server
    if out=$("$KDEPS_BIN" validate </dev/null 2>&1) && grep -q "Validation successful" <<<"$out" &&
        grep -qx "Next: kdeps run --dev" <<<"$out"; then
        test_passed "golden path - kdeps validate with no path checks the current folder and names the next step"
    else
        test_failed "golden path - kdeps validate with no path checks the current folder and names the next step" "$(tail -3 <<<"$out")"
    fi
    KDEPS_API_AUTH_TOKEN=golden-token "$KDEPS_BIN" run </dev/null >"$log" 2>&1 &
    GP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$GP_PID" "$log"; then
        fail_server_startup "golden path - kdeps run with no path ready" "$log"
        return 0
    fi
    body=$(curl -s -X POST "http://127.0.0.1:16395/api/v1/chat" -H "Authorization: Bearer golden-token" \
        -H "Content-Type: application/json" -d '{"q":"Hello!"}' --max-time 60)
    if grep -q "Try it:" "$log" && grep -q '"answer":"' <<<"$body"; then
        test_passed "golden path - kdeps run with no path serves the current folder"
    else
        test_failed "golden path - kdeps run with no path serves the current folder" "$(head -c 300 <<<"$body")"
    fi
    # curl -d with no Content-Type header sends the JSON as a form: kdeps reads it as JSON.
    body=$(curl -s -X POST "http://127.0.0.1:16395/api/v1/chat" -H "Authorization: Bearer golden-token" \
        -d '{"q":"Hello!"}' --max-time 60)
    if grep -q '"answer":"' <<<"$body"; then
        test_passed "golden path - a JSON body sent with no Content-Type header is read as JSON"
    else
        test_failed "golden path - a JSON body sent with no Content-Type header is read as JSON" "$(head -c 300 <<<"$body")"
    fi
    gp_cleanup_server
}

# kdeps new prints the command that runs the project. Typed as printed in the
# project folder, with no token and no terminal (a new user, or a coding
# agent), it makes a token, starts the server, and the printed Try it
# command answers as pasted: it reads the token with kdeps config --token.
gp_printed_next_step() {
    local log="$GP_DIR/next.log" script="$GP_DIR/next-tryit" line out bin_dir cfg tok
    [ -f workflow.yaml ] || return 0
    gp_cleanup_server
    line=$(sed -n 's/^  kdeps \(run.*\)$/\1/p' "$GP_DIR/new.log" | head -1)
    if [ "$line" = "run --dev" ] && ! grep -q "workflow.yaml --dev" "$GP_DIR/new.log"; then
        test_passed "golden path - kdeps new prints the next step: kdeps run --dev"
    else
        test_failed "golden path - kdeps new prints the next step: kdeps run --dev" "$(grep -A3 "Next steps" "$GP_DIR/new.log")"
        [ -n "$line" ] || return 0
    fi
    # A config.yaml with no token, so the run must make one.
    cfg="$GP_DIR/next-config.yaml"
    : >"$cfg"
    # shellcheck disable=SC2086 # the printed line splits into its arguments
    env -u KDEPS_API_AUTH_TOKEN KDEPS_CONFIG_PATH="$cfg" SHELL= MSYSTEM= \
        "$KDEPS_BIN" $line </dev/null >"$log" 2>&1 &
    GP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$GP_PID" "$log"; then
        fail_server_startup "golden path - the printed next step starts with no token" "$log"
        return 0
    fi
    for _ in $(seq 60); do
        grep -q "Server ready!" "$log" && break
        kill -0 "$GP_PID" 2>/dev/null || break
        sleep 0.5
    done
    tok=$(sed -n 's/^api_auth_token: *"\{0,1\}\([0-9a-f]*\).*/\1/p' "$cfg")
    if grep -q "Server ready!" "$log" && grep -q "Made an API auth token" "$log" &&
        [ "${#tok}" -eq 32 ] && ! grep -q "API auth token (blank" "$log"; then
        test_passed "golden path - the printed next step makes a token with no question and starts"
    else
        test_failed "golden path - the printed next step makes a token with no question and starts" "$(tail -5 "$log")"
        gp_cleanup_server
        return 0
    fi
    if grep -qF "$tok" "$log"; then
        test_failed "golden path - the run output never shows the token" "token found in the log"
    else
        test_passed "golden path - the run output never shows the token"
    fi
    awk '/^Try it:/ {on=1; next} on && /^  / {sub(/^  /, ""); print; next} on {exit}' "$log" >"$script.cmd"
    if grep -qF 'Bearer $(kdeps config --token)' "$script.cmd"; then
        test_passed "golden path - Try it reads the saved token with kdeps config --token"
    else
        test_failed "golden path - Try it reads the saved token with kdeps config --token" "$(cat "$script.cmd")"
    fi
    # Paste it with kdeps on PATH and no token in the shell.
    bin_dir=$(cd "$(dirname "$KDEPS_BIN")" && pwd)
    case "$(uname -s)" in
        MINGW* | MSYS* | CYGWIN*)
            cp "$script.cmd" "$script.ps1"
            out=$(env -u KDEPS_API_AUTH_TOKEN KDEPS_CONFIG_PATH="$(cygpath -w "$cfg")" PATH="$bin_dir:$PATH" \
                powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -w "$script.ps1")" 2>&1)
            ;;
        *)
            out=$(env -u KDEPS_API_AUTH_TOKEN KDEPS_CONFIG_PATH="$cfg" PATH="$bin_dir:$PATH" bash "$script.cmd" 2>&1)
            ;;
    esac
    if grep -q '"answer":"' <<<"$out" && grep -q '"success":true' <<<"$out"; then
        test_passed "golden path - the printed next step answers its Try it command as pasted"
    else
        test_failed "golden path - the printed next step answers its Try it command as pasted" "$(head -c 300 <<<"$out")"
    fi
    gp_cleanup_server
}

# The Try it command runs as pasted in a terminal that sets no SHELL and no
# MSYSTEM: PowerShell (curl.exe, $env:) on Windows, the POSIX form elsewhere.
gp_tryit_shell() {
    local log="$GP_DIR/shell.log" script="$GP_DIR/tryit" out
    [ -f workflow.yaml ] || return 0
    gp_cleanup_server
    # Empty, not unset: on the Windows runner, env -u under Git Bash did not keep them from kdeps.exe.
    SHELL= MSYSTEM= KDEPS_API_AUTH_TOKEN=golden-token "$KDEPS_BIN" run workflow.yaml </dev/null >"$log" 2>&1 &
    GP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$GP_PID" "$log"; then
        fail_server_startup "golden path - no SHELL: kdeps run ready" "$log"
        return 0
    fi
    # The command: the indented lines after "Try it:".
    awk '/^Try it:/ {on=1; next} on && /^  / {sub(/^  /, ""); print; next} on {exit}' "$log" >"$script.cmd"
    case "$(uname -s)" in
        MINGW* | MSYS* | CYGWIN*)
            if grep -qF "' | curl.exe -X POST http://localhost:16395/api/v1/chat \`" "$script.cmd" &&
                grep -qF 'Bearer $env:KDEPS_API_AUTH_TOKEN' "$script.cmd"; then
                test_passed "golden path - Windows with no SHELL prints a PowerShell command"
            else
                test_failed "golden path - Windows with no SHELL prints a PowerShell command" "$(cat "$script.cmd")"
            fi
            { echo '$env:KDEPS_API_AUTH_TOKEN = "golden-token"'; cat "$script.cmd"; } >"$script.ps1"
            out=$(powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -w "$script.ps1")" 2>&1)
            ;;
        *)
            if grep -qF 'curl -X POST http://localhost:16395/api/v1/chat \' "$script.cmd" &&
                grep -qF 'Bearer $KDEPS_API_AUTH_TOKEN' "$script.cmd"; then
                test_passed "golden path - no SHELL prints the POSIX command"
            else
                test_failed "golden path - no SHELL prints the POSIX command" "$(cat "$script.cmd")"
            fi
            out=$(KDEPS_API_AUTH_TOKEN=golden-token bash "$script.cmd" 2>&1)
            ;;
    esac
    if grep -q '"answer":"' <<<"$out" && grep -q '"success":true' <<<"$out"; then
        test_passed "golden path - the Try it command answers as pasted"
    else
        test_failed "golden path - the Try it command answers as pasted" "$(head -c 300 <<<"$out")"
    fi
    gp_cleanup_server
}

# At a terminal, kdeps run --dev prints a link that opens the page signed in.
# Its code gets the token once, for the page of this server only. The link is
# not in output that goes to a file, and the token is in neither.
gp_sign_in_link() {
    local log="$GP_DIR/signin.log" base="http://localhost:16395" code out again other
    [ -f workflow.yaml ] || return 0
    if grep -q "#code=" "$GP_DIR/next.log"; then
        test_failed "golden path - output to a file has no sign-in link" "$(grep "#code=" "$GP_DIR/next.log")"
    else
        test_passed "golden path - output to a file has no sign-in link"
    fi
    if [ "$(uname -s)" != Linux ] || ! command -v script >/dev/null 2>&1; then
        test_skipped "golden path - the sign-in link (needs script(1) of Linux)"
        return 0
    fi
    gp_cleanup_server
    KDEPS_API_AUTH_TOKEN=golden-token script -qefc "'$KDEPS_BIN' run --dev" "$log" </dev/null >/dev/null 2>&1 &
    GP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$GP_PID" "$log"; then
        fail_server_startup "golden path - kdeps run --dev at a terminal" "$log"
        return 0
    fi
    code=$(sed -n 's/.*#code=\([0-9a-f]\{32\}\).*/\1/p' "$log" | head -1)
    other=$(curl -s -X POST "$base/_kdeps/sign-in" -H "Origin: https://evil.example" -d "{\"code\":\"$code\"}" --max-time 10)
    out=$(curl -s -X POST "$base/_kdeps/sign-in" -H "Origin: $base" -d "{\"code\":\"$code\"}" --max-time 10)
    again=$(curl -s -X POST "$base/_kdeps/sign-in" -H "Origin: $base" -d "{\"code\":\"$code\"}" --max-time 10)
    if [ -n "$code" ] && grep -q '"token":"golden-token"' <<<"$out" &&
        ! grep -q golden-token <<<"$other$again" && ! grep -q golden-token "$log"; then
        test_passed "golden path - the sign-in link works once, for this page only"
    else
        test_failed "golden path - the sign-in link works once, for this page only" \
            "code: ${code:-none}; first: $out; again: $again; another website: $other"
    fi
    gp_cleanup_server
}

# The first answer of a new project comes from the real PyBot, not the mock
# LLM: kdeps downloads it (pinned commit, sha256), starts it before "Server
# ready!", and the printed curl command gets its answer.
gp_real_pybot() {
    local t0 t_ready t_answer calls body code ready start limit
    if ! command -v python3 >/dev/null 2>&1; then
        test_skipped "golden path - the real PyBot answers (python3 not on PATH)"
        return 0
    fi
    calls=$(wc -l <"${E2E_MOCK_LLM_LOG:-/dev/null}" 2>/dev/null || echo 0)
    # A first start stopped during the PyBot extract leaves bot/ in part.
    # kdeps must replace that folder, not run it.
    local pybot_dir
    pybot_dir=$(sed -n 's/^ *dir: *"\(pybot-[0-9a-f]*\)".*/\1/p' "$KDEPS_ASSETS_SRC/models/pybot.yaml" 2>/dev/null)
    if [ -n "$pybot_dir" ]; then
        mkdir -p "$GP_HOME/.kdeps/models/$pybot_dir/bot"
        : >"$GP_HOME/.kdeps/models/$pybot_dir/bot/__init__.py"
    fi
    t0=$(gp_now)
    env -u KDEPS_LLM_OVERRIDE_URL KDEPS_API_AUTH_TOKEN=golden-token \
        "$KDEPS_BIN" run workflow.yaml </dev/null >"$GP_DIR/pybot.log" 2>&1 &
    GP_PID=$!
    if ! wait_for_kdeps_port 16395 180 "$GP_PID" "$GP_DIR/pybot.log"; then
        fail_server_startup "golden path - the real PyBot answers" "$GP_DIR/pybot.log"
        return 0
    fi
    # Scale to zero holds the port first: wait for the workflow itself.
    for _ in $(seq 360); do
        grep -q "Server ready!" "$GP_DIR/pybot.log" && break
        kill -0 "$GP_PID" 2>/dev/null || break
        sleep 0.5
    done
    start=$(grep -n "Starting pybot" "$GP_DIR/pybot.log" | head -1 | cut -d: -f1)
    ready=$(grep -n "Server ready!" "$GP_DIR/pybot.log" | head -1 | cut -d: -f1)
    if [ -n "$start" ] && [ -n "$ready" ] && [ "$start" -lt "$ready" ] &&
        grep -q "pybot is running" "$GP_DIR/pybot.log" &&
        grep -qF "PyBot is a rule-based chatbot. For a language model, run: kdeps model llama3.2 (1.1 GB)" "$GP_DIR/pybot.log"; then
        t_ready=$(($(gp_now) - t0))
        test_passed "golden path - PyBot starts before Server ready (${t_ready}s)"
    else
        test_failed "golden path - PyBot starts before Server ready" \
            "$(grep -E "pybot|Server ready" "$GP_DIR/pybot.log" | head -5)"
    fi

    # The real download (codeload) sends no Content-Length: the size in
    # models/pybot gives the percent. The lines go to the CI log, so a wrong
    # size shows there.
    grep "Downloading PyBot" "$GP_DIR/pybot.log" | tail -3
    if grep -q "Downloading PyBot.*(100%)" "$GP_DIR/pybot.log"; then
        test_passed "golden path - the real PyBot download shows the percent"
    else
        test_failed "golden path - the real PyBot download shows the percent" \
            "$(grep "PyBot" "$GP_DIR/pybot.log" | tail -3)"
    fi

    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer golden-token" \
        -H "Content-Type: application/json" -d '{"q":"Hello!"}' --max-time 60)
    code=$(tail -1 <<<"$body")
    t_answer=$(($(gp_now) - t0))
    # The pinned PyBot greets with "Hi there". The mock LLM got no call.
    if [ "$code" = "200" ] && grep -q '"answer":"Hi there' <<<"$body" &&
        [ "$(wc -l <"${E2E_MOCK_LLM_LOG:-/dev/null}" 2>/dev/null || echo 0)" = "$calls" ]; then
        test_passed "golden path - the real PyBot answers the printed curl command"
    else
        test_failed "golden path - the real PyBot answers the printed curl command" \
            "HTTP $code: $(head -c 300 <<<"$body")"
    fi

    # Time to first answer, cold: kdeps run with an empty HOME, so it includes
    # the PyBot download and start. A slower first answer is a regression.
    limit="${GP_FIRST_ANSWER_LIMIT:-120}"
    if [ "$code" = "200" ] && [ "$t_answer" -le "$limit" ]; then
        test_passed "golden path - time to first answer ${t_answer}s (limit ${limit}s)"
    else
        test_failed "golden path - time to first answer ${t_answer}s (limit ${limit}s)" \
            "Server ready after ${t_ready:-?}s, HTTP $code"
    fi
    if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
        {
            echo "### Time to first answer (${RUNNER_OS:-$(uname -s)})"
            echo ""
            echo "| Step | Seconds |"
            echo "|---|---|"
            echo "| kdeps run to Server ready (PyBot download and start) | ${t_ready:-?} |"
            echo "| kdeps run to the first answer | ${t_answer} |"
            echo "| Limit | ${limit} |"
        } >>"$GITHUB_STEP_SUMMARY"
    fi
    kill "$GP_PID" 2>/dev/null
    wait "$GP_PID" 2>/dev/null
    GP_PID=""
    [ "$code" = "200" ] && GP_COLD_ANSWER=$t_answer
}

# Time to first answer, warm: the second kdeps run reuses the installed PyBot
# and assets. The network is blocked, so a new download fails the run. The
# warm answer must come within its limit and not be slower than the cold one.
gp_real_pybot_warm() {
    local t0 t_answer body code limit
    if [ -z "${GP_COLD_ANSWER:-}" ]; then
        test_skipped "golden path - warm time to first answer (no cold answer)"
        return 0
    fi
    t0=$(gp_now)
    env -u KDEPS_LLM_OVERRIDE_URL KDEPS_API_AUTH_TOKEN=golden-token \
        HTTPS_PROXY=http://127.0.0.1:9 HTTP_PROXY=http://127.0.0.1:9 NO_PROXY= \
        https_proxy=http://127.0.0.1:9 http_proxy=http://127.0.0.1:9 no_proxy= \
        "$KDEPS_BIN" run workflow.yaml </dev/null >"$GP_DIR/pybot-warm.log" 2>&1 &
    GP_PID=$!
    if ! wait_for_kdeps_port 16395 120 "$GP_PID" "$GP_DIR/pybot-warm.log"; then
        fail_server_startup "golden path - warm time to first answer" "$GP_DIR/pybot-warm.log"
        return 0
    fi
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer golden-token" \
        -H "Content-Type: application/json" -d '{"q":"Hello!"}' --max-time 60)
    code=$(tail -1 <<<"$body")
    t_answer=$(($(gp_now) - t0))
    limit="${GP_WARM_ANSWER_LIMIT:-30}"
    if [ "$code" = "200" ] && grep -q '"answer":"Hi there' <<<"$body"; then
        test_passed "golden path - a second run answers with the network blocked"
    else
        test_failed "golden path - a second run answers with the network blocked" \
            "HTTP $code: $(head -c 300 <<<"$body") $(grep -iE "error|download" "$GP_DIR/pybot-warm.log" | head -3)"
    fi
    if [ "$code" = "200" ] && [ "$t_answer" -le "$limit" ] && [ "$t_answer" -le "$GP_COLD_ANSWER" ]; then
        test_passed "golden path - warm time to first answer ${t_answer}s (limit ${limit}s, cold ${GP_COLD_ANSWER}s)"
    else
        test_failed "golden path - warm time to first answer ${t_answer}s (limit ${limit}s, cold ${GP_COLD_ANSWER}s)" \
            "HTTP $code"
    fi
    if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
        echo "| Warm: second kdeps run to the first answer | ${t_answer} (limit ${limit}) |" >>"$GITHUB_STEP_SUMMARY"
    fi
    kill "$GP_PID" 2>/dev/null
    wait "$GP_PID" 2>/dev/null
    GP_PID=""
}

# gp_host_arch prints the prepackage --arch value for this machine (GOOS-GOARCH).
gp_host_arch() {
    local os arch
    os=$(go env GOOS 2>/dev/null) || os=""
    arch=$(go env GOARCH 2>/dev/null) || arch=""
    if [ -z "$os" ]; then
        case "$(uname -s)" in
            Darwin) os=darwin ;; Linux) os=linux ;; MINGW* | MSYS* | CYGWIN*) os=windows ;;
        esac
    fi
    if [ -z "$arch" ]; then
        case "$(uname -m)" in
            x86_64 | amd64) arch=amd64 ;; arm64 | aarch64) arch=arm64 ;;
        esac
    fi
    echo "$os-$arch"
}

# Deploy as one binary: package, prepackage for this machine, start it, send
# the curl command it prints.
gp_deploy_binary() {
    local out bin data url body code t0
    t0=$(gp_now)
    if ! out=$("$KDEPS_BIN" build --to package . --output "$GP_DIR/dist" </dev/null 2>&1); then
        test_failed "golden path deploy - kdeps build --to package" "$(tail -5 <<<"$out")"
        return 0
    fi
    if grep -q "kdeps build .*my-agent-1.0.0.kdeps" <<<"$out" &&
        grep -q "kdeps build --to binary .*my-agent-1.0.0.kdeps" <<<"$out" &&
        ! grep -q "kdeps bundle" <<<"$out"; then
        test_passed "golden path deploy - package prints the bundle next steps"
    else
        test_failed "golden path deploy - package prints the bundle next steps" "$(tail -4 <<<"$out")"
    fi

    if ! out=$("$KDEPS_BIN" build --to binary "$GP_DIR/dist/my-agent-1.0.0.kdeps" \
        --arch "$(gp_host_arch)" --output "$GP_DIR/bin" </dev/null 2>&1); then
        test_failed "golden path deploy - kdeps build --to binary" "$(tail -5 <<<"$out")"
        return 0
    fi
    bin=$(find "$GP_DIR/bin" -type f -name 'my-agent-1.0.0-*' | head -1)
    if [ -z "$bin" ]; then
        test_failed "golden path deploy - kdeps build --to binary" "no binary: $(tail -3 <<<"$out")"
        return 0
    fi
    test_passed "golden path deploy - one binary ($(($(gp_now) - t0))s)"

    # The binary runs from any folder: the workflow is inside it.
    mkdir -p "$GP_DIR/elsewhere"
    (cd "$GP_DIR/elsewhere" && KDEPS_API_AUTH_TOKEN=deploy-token exec "$bin" </dev/null >"$GP_DIR/bin.log" 2>&1) &
    GP_PID=$!
    if ! wait_for_kdeps_port 16395 60 "$GP_PID" "$GP_DIR/bin.log"; then
        fail_server_startup "golden path deploy - the binary is ready" "$GP_DIR/bin.log"
        return 0
    fi
    url=$(grep -oE 'curl -X POST http://[^ ]+' "$GP_DIR/bin.log" | head -1 | sed 's/^curl -X POST //')
    data=$(grep -oE "\-d '[^']*'" "$GP_DIR/bin.log" | head -1 | sed "s/^-d '//; s/'\$//")
    body=$(curl -s -w '\n%{http_code}' -X POST "${url:-http://127.0.0.1:16395/api/v1/chat}" \
        -H "Authorization: Bearer deploy-token" \
        -H "Content-Type: application/json" -d "${data:-{\}}" --max-time 60)
    code=$(tail -1 <<<"$body")
    if [ -n "$url" ] && [ "$data" = '{"q":"Hello!"}' ] && [ "$code" = "200" ] &&
        grep -q '"answer":"' <<<"$body" && grep -q '"success":true' <<<"$body"; then
        test_passed "golden path deploy - the binary answers its printed curl command"
    else
        test_failed "golden path deploy - the binary answers its printed curl command" \
            "url ${url:-none} body ${data:-none}: HTTP $code $(head -c 300 <<<"$body")"
    fi
    kill "$GP_PID" 2>/dev/null
    wait "$GP_PID" 2>/dev/null
    GP_PID=""
}

# Deploy as a Docker image: build it from the package, then run the printed
# docker run command. Needs a Linux Docker daemon (the Linux CI runner has one).
GP_CTR=kdeps-golden-path
gp_deploy_docker() {
    local out cmd status body code url data
    # The image is Linux: a Windows runner's daemon runs Windows containers.
    if [ "$(docker info --format '{{.OSType}}' 2>/dev/null)" != "linux" ]; then
        test_skipped "golden path deploy - Docker image (no Linux Docker daemon)"
        return 0
    fi
    [ -f "$GP_DIR/dist/my-agent-1.0.0.kdeps" ] || return 0
    # A new user has no global components: the E2E test components add OS packages.
    if ! out=$(env -u KDEPS_COMPONENT_DIR "$KDEPS_BIN" build "$GP_DIR/dist/my-agent-1.0.0.kdeps" \
        </dev/null 2>&1); then
        test_failed "golden path deploy - kdeps build" "$(tail -8 <<<"$out")"
        return 0
    fi
    # The image must hold the binary under test, not a release: a new release
    # that changes behavior would then fail this scenario for every change.
    # kdeps build falls back to the latest release when its own binary is
    # dynamically linked (a plain `make build`); CI builds with STATIC=1.
    local release_binary=1 own img_ver
    own=$("$KDEPS_BIN" --version 2>/dev/null | sed 's/^kdeps version //') # "<version> (commit: <sha>)"
    img_ver=$(docker run --rm --entrypoint /usr/local/bin/kdeps my-agent:1.0.0 --version 2>&1)
    [ -n "$own" ] && grep -qF "kdeps $own" <<<"$img_ver" && release_binary=0
    if [ "$release_binary" = 0 ]; then
        test_passed "golden path deploy - the image holds the kdeps binary under test"
    elif [ -n "${CI:-}" ]; then
        test_failed "golden path deploy - the image holds the kdeps binary under test" \
            "the image has: $(tail -1 <<<"$img_ver"); under test: ${own:-unknown}. Build with make build STATIC=1"
    else
        test_skipped "golden path deploy - the image holds the kdeps binary under test (not a static build: make build STATIC=1)"
    fi
    cmd=$(grep -E '^  docker run ' <<<"$out" | head -1 | sed 's/^  //')
    if [ "$cmd" = "docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN my-agent:1.0.0" ] &&
        grep -qF "$cmd" README.md; then
        test_passed "golden path deploy - bundle build prints the README docker run command"
    else
        test_failed "golden path deploy - bundle build prints the README docker run command" "printed: ${cmd:-none}"
        cmd="docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN my-agent:1.0.0"
    fi

    # No token: kdeps does not start. The container stops with exit 1, and
    # docker logs says to set the variable. An image with a release binary
    # (a local dynamic build) is only checked for the name of the variable,
    # since the text of another version can differ.
    local want="set KDEPS_API_AUTH_TOKEN"
    [ "$release_binary" = 1 ] && want="KDEPS_API_AUTH_TOKEN"
    docker rm -f "$GP_CTR" >/dev/null 2>&1
    (unset KDEPS_API_AUTH_TOKEN; docker run -d --name "$GP_CTR" -p 16395:16395 my-agent:1.0.0 >/dev/null)
    status=""
    for _ in $(seq 1 120); do # a slow runner needs about 30s for two starts
        status=$(docker inspect -f '{{.State.Status}} {{.State.ExitCode}}' "$GP_CTR" 2>/dev/null)
        [ "${status%% *}" = "exited" ] && break
        sleep 1
    done
    out=$(docker logs "$GP_CTR" 2>&1)
    if [ "$status" = "exited 1" ] && grep -qF "$want" <<<"$out"; then
        test_passed "golden path deploy - no token: the container exits 1 and docker logs names the token"
    else
        test_failed "golden path deploy - no token: the container exits 1 and docker logs names the token" \
            "status ${status:-none}: $(tail -5 <<<"$out")"
    fi
    docker rm -f "$GP_CTR" >/dev/null 2>&1

    # The printed command, with a token: the Try it command in docker logs answers.
    (export KDEPS_API_AUTH_TOKEN=deploy-token; eval "${cmd/docker run/docker run -d --name $GP_CTR}" >/dev/null)
    for _ in $(seq 1 90); do
        docker logs "$GP_CTR" 2>&1 | grep -q "Server ready" && break
        sleep 1
    done
    out=$(docker logs "$GP_CTR" 2>&1)
    url=$(grep -oE 'curl -X POST http://[^ ]+' <<<"$out" | head -1 | sed 's/^curl -X POST //')
    data=$(grep -oE "\-d '[^']*'" <<<"$out" | head -1 | sed "s/^-d '//; s/'\$//")
    body=$(curl -s -w '\n%{http_code}' -X POST "${url:-http://127.0.0.1:16395/api/v1/chat}" \
        -H "Authorization: Bearer deploy-token" \
        -H "Content-Type: application/json" -d "${data:-{\}}" --max-time 60)
    code=$(tail -1 <<<"$body")
    if [ -n "$url" ] && [ "$code" = "200" ] && grep -q '"answer":"' <<<"$body"; then
        test_passed "golden path deploy - the container answers the Try it command in docker logs"
    else
        test_failed "golden path deploy - the container answers the Try it command in docker logs" \
            "url ${url:-none}: HTTP $code $(head -c 200 <<<"$body") | $(tail -5 <<<"$out")"
    fi
    docker stop "$GP_CTR" >/dev/null 2>&1
    status=$(docker inspect -f '{{.State.Status}} {{.State.ExitCode}}' "$GP_CTR" 2>/dev/null)
    if [ "$status" = "exited 0" ]; then
        test_passed "golden path deploy - docker stop stops the container with exit 0"
    else
        test_failed "golden path deploy - docker stop stops the container with exit 0" "status ${status:-none}"
    fi
    docker rm -f "$GP_CTR" >/dev/null 2>&1
    docker rmi my-agent:1.0.0 >/dev/null 2>&1
}

# Without --dev, a request whose model host is down answers 503
# MODEL_UNREACHABLE with a requestID and a next step, and names no host or
# port. The run log line for the failure must name the same ID.
gp_failed_request() {
    local body id log="$GP_DIR/fail.log"
    [ -f workflow.yaml ] || return 0
    gp_cleanup_server
    KDEPS_API_AUTH_TOKEN=golden-token KDEPS_LLM_OVERRIDE_URL=http://127.0.0.1:9 \
        "$KDEPS_BIN" run workflow.yaml </dev/null >"$log" 2>&1 &
    GP_PID=$!
    if ! wait_for_kdeps_port 16395 30 "$GP_PID" "$log"; then
        fail_server_startup "golden path - failed request: kdeps run ready" "$log"
        return 0
    fi
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer golden-token" \
        -H "Content-Type: application/json" -d '{"q":"Hello!"}' --max-time 90)
    id=$(grep -oE '"requestID":"[^"]+"' <<<"$body" | head -1 | cut -d'"' -f4)
    if [ "$(tail -1 <<<"$body")" = "503" ] && grep -q '"code":"MODEL_UNREACHABLE"' <<<"$body" &&
        grep -q '"nextStep":"[^"]*kdeps doctor' <<<"$body" && ! grep -q '127.0.0.1:9' <<<"$body" &&
        [ -n "$id" ]; then
        test_passed "golden path - a failed model call is a 503 MODEL_UNREACHABLE with a requestID"
    else
        test_failed "golden path - a failed model call is a 503 MODEL_UNREACHABLE with a requestID" "$(head -c 300 <<<"$body")"
        return 0
    fi
    sleep 1
    if grep -q "$id" "$log" && grep -q "workflow execution failed" "$log"; then
        test_passed "golden path - the run log names the requestID of the failure"
    else
        test_failed "golden path - the run log names the requestID of the failure" "$(tail -6 "$log")"
    fi
}

gp_cleanup_server() {
    if [ -n "$GP_PID" ]; then
        kill "$GP_PID" 2>/dev/null || true
        wait "$GP_PID" 2>/dev/null || true
        GP_PID=""
    fi
}

# The step from PyBot to a real model: kdeps model switches each chat step
# in place, keeps the comments, and kdeps validate reports a missing cloud key.
gp_model_switch() {
    local out val
    mkdir -p "$GP_DIR/ms" && cd "$GP_DIR/ms" || return 0
    if ! "$KDEPS_BIN" new my-agent </dev/null >"$GP_DIR/ms-new.log" 2>&1; then
        test_failed "golden path - kdeps model" "kdeps new: $(tail -3 "$GP_DIR/ms-new.log")"
        return 0
    fi
    cd my-agent || return 0
    out=$("$KDEPS_BIN" model </dev/null 2>&1)
    if grep -qF "resources/llm.yaml: pybot" <<<"$out" && grep -qF "kdeps model ministral3" <<<"$out"; then
        test_passed "golden path - kdeps model shows pybot and the choices"
    else
        test_failed "golden path - kdeps model shows pybot and the choices" "$out"
    fi
    # The free OpenRouter choice it prints is a model kdeps model accepts as is.
    local free plan
    free=$(sed -n 's/^  kdeps model \([^ ]*\) .*free on OpenRouter.*/\1/p' <<<"$out")
    plan=$("$KDEPS_BIN" model "$free" --dry-run </dev/null 2>&1)
    if [ -n "$free" ] && grep -q "a cloud model on openrouter" <<<"$plan"; then
        test_passed "golden path - kdeps model names a free OpenRouter model it accepts ($free)"
    else
        test_failed "golden path - kdeps model names a free OpenRouter model it accepts" "${free:-none}: $out"
    fi
    local sum_before
    sum_before=$(find . -type f -exec cat {} + | cksum)
    out=$(env -u KDEPS_API_AUTH_TOKEN -u KDEPS_LLM_OVERRIDE_URL "$KDEPS_BIN" run workflow.yaml --plan </dev/null 2>&1)
    if grep -qF "Plan for my-agent v1.0.0, nothing is started:" <<<"$out" && grep -qF "  Runs: a server on " <<<"$out" &&
        grep -qF "    llm: pybot, PyBot" <<<"$out" && [ "$(find . -type f -exec cat {} + | cksum)" = "$sum_before" ]; then
        test_passed "golden path - kdeps run --plan shows the server and the model, and changes no file"
    else
        test_failed "golden path - kdeps run --plan shows the server and the model, and changes no file" "$out"
    fi
    out=$("$KDEPS_BIN" model llama3.2 --dry-run </dev/null 2>&1)
    if grep -qF "Plan, nothing is written:" <<<"$out" && grep -qE "^Memory: " <<<"$out" &&
        grep -qF "resources/llm.yaml: pybot -> llama3.2" <<<"$out" && grep -q "^    name: pybot$" resources/llm.yaml; then
        test_passed "golden path - kdeps model --dry-run shows the change and the RAM check, and writes nothing"
    else
        test_failed "golden path - kdeps model --dry-run shows the change and the RAM check, and writes nothing" "$out"
    fi
    out=$("$KDEPS_BIN" model llama3.2 </dev/null 2>&1)
    if grep -qF "Model: llama3.2, a local llamafile, 1.1 GB" <<<"$out" &&
        grep -qF "resources/llm.yaml: pybot -> llama3.2" <<<"$out" &&
        grep -qx "Next: kdeps validate, then kdeps run --dev" <<<"$out" &&
        grep -q "^    name: llama3.2$" resources/llm.yaml && grep -qF "# PyBot: a rule-based chatbot" resources/llm.yaml &&
        KDEPS_API_AUTH_TOKEN=t "$KDEPS_BIN" validate workflow.yaml </dev/null >/dev/null 2>&1; then
        test_passed "golden path - kdeps model ministral3 switches the chat step"
    else
        test_failed "golden path - kdeps model ministral3 switches the chat step" "$out $(grep -n "name:" resources/llm.yaml)"
    fi
    out=$(env -u ANTHROPIC_API_KEY "$KDEPS_BIN" model claude-sonnet-4-6 </dev/null 2>&1)
    # validate fails on purpose here: capture its output, then search it.
    val=$(env -u ANTHROPIC_API_KEY KDEPS_API_AUTH_TOKEN=t "$KDEPS_BIN" validate workflow.yaml </dev/null 2>&1)
    if grep -qF "Set ANTHROPIC_API_KEY in the shell or in .env next to workflow.yaml before kdeps run" <<<"$out" && grep -q "^    backend: anthropic$" resources/llm.yaml &&
        grep -qF "missing runtime configuration: anthropic API key" <<<"$val"; then
        test_passed "golden path - kdeps model with a cloud model names the key"
    else
        test_failed "golden path - kdeps model with a cloud model names the key" "$out | $(tail -2 <<<"$val")"
    fi
    cd "$GP_DIR" || true
}

# A model that kdeps downloads, served by a local file server (no 1.1 GB
# download in CI). A download that stops halfway is named on the startup line
# and in the run log. The next request downloads it again and gets its answer.
gp_model_download() {
    local log="$GP_DIR/md.log" mode="$GP_DIR/md.mode" srv=18779 body ready="" files="$SCRIPT_DIR/fixtures"
    if ! command -v python3 >/dev/null 2>&1; then
        test_skipped "golden path - model download (python3 not on PATH)"
        return 0
    fi
    # Windows runs a llamafile as an .exe, not through sh: serve the Go build
    # of the fake in place of the shell script.
    case "$(uname -s)" in MINGW* | MSYS* | CYGWIN*)
        files="$GP_DIR/md-files"
        if ! command -v go >/dev/null 2>&1 ||
            ! (cd "$PROJECT_ROOT" && go build -o "$files/fake.llamafile" ./tests/e2e/fixtures/fakellamafile); then
            test_failed "golden path - model download" "go build of the Windows fake llamafile failed"
            return 0
        fi
        ;;
    esac
    gp_cleanup_server
    echo cut >"$mode"
    python3 "$SCRIPT_DIR/fixtures/model_server.py" "$files" "$srv" "$mode" &
    GP_SRV_PID=$!
    mkdir -p "$GP_DIR/md" && cd "$GP_DIR/md" || return 0
    "$KDEPS_BIN" new my-agent </dev/null >/dev/null 2>&1 && cd my-agent || return 0
    sed -i.bak "s#^    name: pybot\$#    name: http://127.0.0.1:$srv/fake.llamafile#" resources/llm.yaml
    env -u KDEPS_LLM_OVERRIDE_URL KDEPS_API_AUTH_TOKEN=golden-token \
        "$KDEPS_BIN" run workflow.yaml </dev/null >"$log" 2>&1 &
    GP_PID=$!
    for _ in $(seq 240); do
        grep -q "Server ready!" "$log" && ready=1 && break
        kill -0 "$GP_PID" 2>/dev/null || break
        sleep 0.5
    done
    # The cause is there one time, with the next step and the line that the
    # server starts all the same; no log entry repeats it.
    if [ -n "$ready" ] && grep -q "fake.llamafile did not start: the download stopped" "$log" &&
        grep -q "The connection to 127.0.0.1:$srv broke. Run again" "$log" &&
        grep -q "The server starts without it. The first chat request tries again." "$log" &&
        grep -q "fake.llamafile is not running, so chat requests fail until it starts" "$log" &&
        ! grep -q "model download failed or skipped" "$log"; then
        test_passed "golden path - a download that stops halfway is named at startup"
    else
        test_failed "golden path - a download that stops halfway is named at startup" \
            "$(grep -E "did not start|Server ready|Error" "$log" | head -4)"
    fi
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer golden-token" \
        -H "Content-Type: application/json" -d '{"q":"Hello!"}' --max-time 90)
    sleep 1
    # A local model that could not be downloaded answers 503
    # MODEL_NOT_STARTED, not a plain 500.
    if [ "$(tail -1 <<<"$body")" = "503" ] && grep -q '"MODEL_NOT_STARTED"' <<<"$body" &&
        grep -q 'error: "step llm failed: model http://127.0.0.1:[0-9]*/fake.llamafile: .*the download stopped' "$log" &&
        ! grep -q "failed to reach API server" "$log"; then
        test_passed "golden path - the run log names the stopped download of a failed request"
    else
        test_failed "golden path - the run log names the stopped download of a failed request" \
            "$(head -c 300 <<<"$body") | $(grep -E 'error: ' "$log" | tail -2)"
    fi
    echo ok >"$mode"
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer golden-token" \
        -H "Content-Type: application/json" -d '{"q":"Hello!"}' --max-time 90)
    # The fake gives back what it got: the date (a chat with loop: gets it),
    # the text of scenario: in the new project, then the question.
    if [ "$(tail -1 <<<"$body")" = "200" ] &&
        grep -qE '"answer":"fake model: .*You are a helpful assistant\..*Hello!"' <<<"$body"; then
        test_passed "golden path - the next request downloads the model and answers"
    else
        test_failed "golden path - the next request downloads the model and answers" \
            "$(head -c 200 <<<"$body") | log: $(grep -E 'error|ERROR|did not start|llamafile' "$log" | tail -6)"
    fi
    gp_cleanup_server
    kill "$GP_SRV_PID" 2>/dev/null
    wait "$GP_SRV_PID" 2>/dev/null
    cd "$GP_DIR" || true
}

# A first user mistypes a command or a file name. Each one is named, with
# exit 1, and a command name from another group points to it.
gp_bad_input() {
    cd "$GP_DIR" || return 0
    gp_expect_error "a mistyped command is named" "\"nosuchcommand\" is not a kdeps command or a file" nosuchcommand
    gp_expect_error "a missing workflow file is named" "nosuch.yaml does not exist: give a workflow.yaml or its folder" \
        run nosuch.yaml
    gp_expect_error "kdeps package points to kdeps build --to" \
        "\"package\" is not a kdeps command or a file. To ship a project: kdeps build (a Docker image)" package my-agent
    gp_expect_error "an unknown subcommand fails" "\"nosuch\" is not a kdeps store command" store nosuch
    gp_expect_error "an unknown help topic fails" "\"nosuch\" is not a kdeps command or a file" help nosuch
    gp_expect_error "an extra argument is named" "kdeps doctor does not use \"b\"" doctor a b
    gp_expect_error "a bad flag value is named" "--port needs a whole number, not \"abc\"" run --port abc workflow.yaml
}

# gp_expect_error NAME TEXT ARGS...: kdeps ARGS exits 1 and prints TEXT, and
# not the old stat or argument-count error.
# Help is plain ASCII text: the --instrument default reads [="auto"], and
# kdeps new --help names each template.
gp_help_text() {
    local out
    out=$("$KDEPS_BIN" run --help 2>&1; "$KDEPS_BIN" new --help 2>&1)
    if ! LC_ALL=C grep -q '[^ -~]' <<<"$out" && grep -qF -- '--instrument string[="auto"]' <<<"$out" &&
        grep -qF "Project template: api-service (default), agency, assistant, component, email-bot, github-bot, sql-agent, telegram-bot, whatsapp-bot" <<<"$out"; then
        test_passed "golden path - help is plain text and names the templates"
    else
        test_failed "golden path - help is plain text and names the templates" \
            "$(LC_ALL=C grep -n '[^ -~]' <<<"$out" | head -3) $(grep -E 'instrument|template' <<<"$out" | head -3)"
    fi
}

# The page of a new project shows the Markdown of an answer, and the answer
# cannot add a script, a picture or any other element of its own. Needs node.
gp_page_markdown() {
    local name="golden path - the page shows Markdown, and an answer cannot add elements of its own" out
    if ! command -v node >/dev/null 2>&1; then
        test_skipped "$name (node is not installed)"
        return 0
    fi
    if out=$(node "$SCRIPT_DIR/helpers/starter_page_markdown.js" \
        "$PROJECT_ROOT/assets/templates/api-service/public/index.html.j2" 2>&1); then
        test_passed "$name"
    else
        test_failed "$name" "$(head -c 600 <<<"$out")"
    fi
}

gp_expect_error() {
    local name="golden path - $1" want="$2" out rc
    shift 2
    out=$("$KDEPS_BIN" "$@" </dev/null 2>&1)
    rc=$?
    if [ "$rc" -eq 1 ] && grep -qF "Error: $want" <<<"$out" &&
        ! grep -qE "failed to stat path|accepts at most|strconv" <<<"$out"; then
        test_passed "$name"
    else
        test_failed "$name" "exit $rc: $(tail -3 <<<"$out")"
    fi
}

_gp_token="${KDEPS_API_AUTH_TOKEN-__unset__}"
gp_run
gp_failed_request
gp_model_switch
gp_model_download
gp_bad_input
gp_help_text
gp_page_markdown
if [ "$_gp_token" != "__unset__" ]; then export KDEPS_API_AUTH_TOKEN="$_gp_token"; fi
unset _gp_token
