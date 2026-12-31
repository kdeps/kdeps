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

# E2E: a chat that names no model runs on pybot. kdeps serves it from the
# models folder (a fake bot package stands in for PyBot here). A chat with
# loop: on pybot logs a warning, because pybot does not call tools.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the pybot default model..."
without_llm_override   # pybot is the model under test, not the mock

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "pybot default - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

PB_DIR=$(mktemp -d)
trap 'rm -rf "$PB_DIR"' EXIT
PB_DIRNAME=$(python3 -c 'import sys,yaml; print(yaml.safe_load(open(sys.argv[1]))["pybot"]["dir"])' \
    "$SCRIPT_DIR/../../assets/models/pybot.yaml" 2>/dev/null \
    || sed -n 's/^  dir: "\(.*\)"/\1/p' "$SCRIPT_DIR/../../assets/models/pybot.yaml")
mkdir -p "$PB_DIR/models/$PB_DIRNAME/bot" "$PB_DIR/proj/resources"
: > "$PB_DIR/models/$PB_DIRNAME/bot/__init__.py"
: > "$PB_DIR/models/$PB_DIRNAME/.kdeps-complete" # a full install
printf "def turn(text, memory):\n    return {'reply': 'PYBOT ' + text}\n" > "$PB_DIR/models/$PB_DIRNAME/bot/runtime.py"

cat > "$PB_DIR/proj/workflow.yaml" <<'WFEOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: pybot-default
  version: "1.0.0"
  targetActionId: llm
deploy:
  input:
    sources: [interactive]
WFEOF

run_pybot() {
    (cd "$PB_DIR/proj" && printf 'hello\n/quit\n' | KDEPS_MODELS_DIR="$PB_DIR/models" \
        KDEPS_DEFAULT_BACKEND= KDEPS_LLM_MODELS= timeout 120 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
}

cat > "$PB_DIR/proj/resources/llm.yaml" <<'REOF'
actionId: llm
name: Chat
chat:
  context:
    prompt: "{{ input('message') }}"
REOF
OUT=$(run_pybot)
if echo "$OUT" | grep -q "PYBOT hello"; then
    test_passed "pybot default - a chat with no model answers from pybot"
else
    test_failed "pybot default - a chat with no model answers from pybot" "$(echo "$OUT" | tail -15)"
fi

cat >> "$PB_DIR/proj/resources/llm.yaml" <<'REOF'
  loop:
    tools: [read_file]
    maxRounds: 2
REOF
OUT=$(run_pybot)
if echo "$OUT" | grep -q "PYBOT hello" && echo "$OUT" | grep -q "does not call tools"; then
    test_passed "pybot default - a chat with loop: answers and warns that pybot does not call tools"
else
    test_failed "pybot default - a chat with loop: answers and warns that pybot does not call tools" "$(echo "$OUT" | tail -15)"
fi

# Golden path: kdeps run starts PyBot before "Server ready!", and the printed
# curl command gets PyBot's answer.
pb_warm() {
    local log="$PB_DIR/warm.log" pid ready running code body
    if ! (cd "$PB_DIR" && "$KDEPS_BIN" new warm --template api-service </dev/null >"$PB_DIR/warm-new.log" 2>&1); then
        test_failed "pybot warm-up - kdeps new" "$(tail -5 "$PB_DIR/warm-new.log")"
        return
    fi
    (cd "$PB_DIR/warm" && KDEPS_MODELS_DIR="$PB_DIR/models" KDEPS_API_AUTH_TOKEN=warm-token \
        KDEPS_DEFAULT_BACKEND= KDEPS_LLM_MODELS= exec "$KDEPS_BIN" run workflow.yaml </dev/null >"$log" 2>&1) &
    pid=$!
    if ! wait_for_kdeps_port 16395 60 "$pid" "$log"; then
        fail_server_startup "pybot warm-up - kdeps run ready" "$log"
        kill "$pid" 2>/dev/null; wait "$pid" 2>/dev/null
        return
    fi
    running=$(grep -n "pybot is running" "$log" | head -1 | cut -d: -f1)
    ready=$(grep -n "Server ready!" "$log" | head -1 | cut -d: -f1)
    if [ -n "$running" ] && [ -n "$ready" ] && [ "$running" -lt "$ready" ]; then
        test_passed "pybot warm-up - pybot is running before Server ready!"
    else
        test_failed "pybot warm-up - pybot is running before Server ready!" "$(grep -E "pybot|Server ready" "$log" | head -5)"
    fi
    if grep -qE "\[[1-5]/5\]|Schema valid|starting HTTP server" "$log"; then
        test_failed "start output - no step details without --verbose" "$(head -30 "$log")"
    else
        test_passed "start output - no step details without --verbose"
    fi
    body=$(curl -s -w '\n%{http_code}' -X POST "http://127.0.0.1:16395/api/v1/chat" \
        -H "Authorization: Bearer warm-token" -H "Content-Type: application/json" \
        -d "$(grep -oE "\-d '[^']*'" "$log" | head -1 | sed "s/^-d '//; s/'\$//")" --max-time 30)
    code=$(tail -1 <<<"$body")
    if [ "$code" = "200" ] && grep -q "PYBOT Hello!" <<<"$body"; then
        test_passed "pybot warm-up - the printed curl command gets the pybot answer"
    else
        test_failed "pybot warm-up - the printed curl command gets the pybot answer" "HTTP $code $(head -c 300 <<<"$body")"
    fi
    kill "$pid" 2>/dev/null
    wait "$pid" 2>/dev/null
}
pb_warm

restore_llm_override
echo ""
echo "pybot default E2E tests complete."
