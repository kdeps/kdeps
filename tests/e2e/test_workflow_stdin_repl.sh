# shellcheck shell=bash
# E2E: a workflow with the interactive input source is a prompt under kdeps
# run: each stdin line runs the target with it as the message and the repl
# session id as get('session'), the result prints as JSON (not a Go map
# dump), and the workflow is not also run once in the background with no
# message. Step logs are off at the prompt (--verbose shows them). The removed repl.executionType fails validation.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the workflow stdin REPL..."

SR_DIR=$(mktemp -d)
trap 'rm -rf "$SR_DIR"' EXIT
mkdir -p "$SR_DIR/resources"
cat > "$SR_DIR/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: stdin-repl
  version: "1.0.0"
  targetActionId: echo
deploy:
  input:
    sources: [interactive]   # kdeps run reads messages from stdin
repl:
  prompt: "You: "
  sessionId: e2e-sess
EOF
cat > "$SR_DIR/resources/echo.yaml" << 'EOF'
actionId: echo
name: Echo
component:
  name: exec
  with:
    command: echo "got {{ input('message') }} s={{ get('session') }}"
EOF

OUT=$(cd "$SR_DIR" && printf 'first line\nsecond line\n/quit\n' | timeout 120 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)

# Windows' echo keeps the quotes, so match the text anywhere in stdout.
if output_grep '"stdout": .*got first line' "$OUT" && output_grep '"stdout": .*got second line' "$OUT"; then
    test_passed "stdin REPL - each line runs the target and prints JSON"
else
    test_failed "stdin REPL - lines" "$(printf '%s' "$OUT" | tail -c 800)"
fi

if output_grep_fixed "s=e2e-sess" "$OUT"; then
    test_passed "stdin REPL - each line carries the repl session id"
else
    test_failed "stdin REPL - session id" "$(printf '%s' "$OUT" | tail -c 800)"
fi

if output_grep '"stdout": "\\?"?got \\?"?(\\r)?\\n"' "$OUT" || output_grep_fixed "running in background" "$OUT" \
    || output_grep_fixed "map[" "$OUT"; then
    test_failed "stdin REPL - no background run, no map dump" "$(printf '%s' "$OUT" | tail -c 800)"
else
    test_passed "stdin REPL - no empty background run and no Go map dump"
fi

# Step logs (INFO lines) print over the conversation before each answer:
# off at the prompt, back with --verbose.
if output_grep_fixed "Building execution graph" "$OUT" || output_grep_fixed "Executing resource" "$OUT"; then
    test_failed "stdin REPL - no step logs between answers" "$(printf '%s' "$OUT" | tail -c 800)"
else
    test_passed "stdin REPL - no step logs between answers"
fi

# In a pipe, stdout holds only the answers, and a failed line is exit code 1.
POUT=$(cd "$SR_DIR" && printf 'only this\n' | timeout 120 "$KDEPS_BIN" run workflow.yaml 2>/dev/null)
if printf '%s' "$POUT" | python3 -c 'import json,sys; assert "only this" in json.load(sys.stdin)["stdout"]' 2>/dev/null; then
    test_passed "stdin REPL - a pipe gets only the answer on stdout"
else
    test_failed "stdin REPL - a pipe gets only the answer on stdout" "$(printf '%s' "$POUT" | tail -c 800)"
fi

VOUT=$(cd "$SR_DIR" && printf 'first line\n/quit\n' | timeout 120 "$KDEPS_BIN" run workflow.yaml --verbose 2>&1 || true)
if output_grep_fixed "Executing resource" "$VOUT"; then
    test_passed "stdin REPL - --verbose shows the step logs"
else
    test_failed "stdin REPL - --verbose shows the step logs" "$(printf '%s' "$VOUT" | tail -c 800)"
fi

# At a terminal, Ctrl+C stops one answer and keeps the chat.
if python3 -c 'import pty' 2>/dev/null; then
    cat > "$SR_DIR/resources/echo.yaml" << 'EOF'
actionId: echo
name: Echo
component:
  name: exec
  with:
    command: "{{ input('message') }}"
EOF
    TOUT=$(cd "$SR_DIR" && printf '%s\t%s\n' 'You: ' 'sleep 60\r' 'Working' '\x03' 'You: ' 'echo still-here\r' '"stdout"' '/hlep\r' 'Did you mean /help?' '/quit\r' \
        | python3 "$SCRIPT_DIR/helpers/at_terminal.py" 100 "$KDEPS_BIN" run workflow.yaml 2>&1)
    CODE=$?
    if [ "$CODE" = 0 ] && output_grep_fixed "Stopped. The chat goes on." "$TOUT" \
        && output_grep_fixed "kdeps run --verbose shows them" "$TOUT" && output_grep '"stdout": .*still-here' "$TOUT"; then
        test_passed "stdin REPL - Ctrl+C stops the answer, and the chat goes on"
    else
        test_failed "stdin REPL - Ctrl+C at a terminal (exit $CODE)" "$(printf '%s' "$TOUT" | tail -c 800)"
    fi

    # The up key gets a line of the run before.
    TOUT=$(cd "$SR_DIR" && printf '%s\t%s\n' 'You: ' '\x1b[A\x1b[A\x1b[A\r' '"stdout"' '\x04' \
        | python3 "$SCRIPT_DIR/helpers/at_terminal.py" 60 "$KDEPS_BIN" run workflow.yaml 2>&1)
    if output_grep '"stdout": .*still-here' "$TOUT"; then
        test_passed "stdin REPL - the up key repeats a line of the last run"
    else
        test_failed "stdin REPL - the up key repeats a line of the last run" "$(printf '%s' "$TOUT" | tail -c 800)"
    fi
fi

sed -i.bak 's/^  sessionId: e2e-sess$/  executionType: stdin/' "$SR_DIR/workflow.yaml"
if "$KDEPS_BIN" validate "$SR_DIR/workflow.yaml" > /dev/null 2>&1; then
    test_failed "stdin REPL - repl.executionType is rejected" "validate accepted the removed key"
else
    test_passed "stdin REPL - repl.executionType is rejected"
fi

# A line at the prompt of an agent with an API is a request to its route.
SR_API="$SR_DIR/api"
mkdir -p "$SR_API/resources"
cat > "$SR_API/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: prompt-api
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 16471
    routes:
      - path: /api/v1/ask
        methods: [POST]
EOF
cat > "$SR_API/resources/answer.yaml" << 'EOF'
actionId: answer
name: Answer
validations:
  methods: [POST]
  routes: [/api/v1/ask]
  required: [q]
apiResponse:
  success: true
  response:
    answer: "got {{ get('q') }}"
EOF
AOUT=$(cd "$SR_API" && printf 'one\n{"q":"two"}\n' | KDEPS_API_AUTH_TOKEN=e2e-token timeout 120 "$KDEPS_BIN" run workflow.yaml --interactive 2>"$SR_DIR/api.err")
CODE=$?
if [ "$CODE" = 0 ] && output_grep_fixed '"answer": "got one"' "$AOUT" && output_grep_fixed '"answer": "got two"' "$AOUT"; then
    test_passed "stdin REPL - a line is a request to the route of an API"
else
    test_failed "stdin REPL - a line is a request to the route of an API (exit $CODE)" \
        "$(printf '%s' "$AOUT" | tail -c 400) $(tail -c 400 "$SR_DIR/api.err")"
fi

rm -rf "$SR_DIR"
trap - EXIT
