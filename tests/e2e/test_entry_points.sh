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

# E2E: bare kdeps runs ./workflow.yaml. The assistant template is that
# workflow: an interactive prompt whose chat loop: calls built-in tools.
# With no workflow.yaml, bare kdeps prints help. The agent REPL is removed, so
# --agent-loop is an unknown flag.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps entry points..."

EP_DIR=$(mktemp -d)
trap 'rm -rf "$EP_DIR"' EXIT

# --- the assistant template scaffolds a workflow that validates -------------
if (cd "$EP_DIR" && "$KDEPS_BIN" new asst --template assistant > /dev/null 2>&1) \
    && [ -f "$EP_DIR/asst/workflow.yaml" ] && [ -f "$EP_DIR/asst/resources/assistant.yaml" ] \
    && "$KDEPS_BIN" validate "$EP_DIR/asst/workflow.yaml" > /dev/null 2>&1; then
    test_passed "entry points - the assistant template scaffolds a valid workflow"
else
    test_failed "entry points - the assistant template scaffolds a valid workflow" "$(ls -R "$EP_DIR" 2>&1 | head -20)"
fi

# A 1B model does not call tools; the agent template starts on a 3B model.
if grep -q 'name: ministral3 ' "$EP_DIR/asst/resources/assistant.yaml" 2>/dev/null; then
    test_passed "entry points - the assistant template uses a model that calls tools"
else
    test_failed "entry points - the assistant template uses a model that calls tools" "$(cat "$EP_DIR/asst/resources/assistant.yaml" 2>&1 | head -10)"
fi

# --- bare kdeps in the project runs it: the prompt drives the chat loop -----
if [ -n "${E2E_MOCK_LLM_LOG:-}" ] && [ -f "$EP_DIR/asst/workflow.yaml" ]; then
    echo "ENTRYSECRET 9" > "$EP_DIR/asst/note.txt"
    LINE=$(python3 -c 'import json,sys; print("CALLJSON read_file " + json.dumps({"file_path": sys.argv[1]}))' "$EP_DIR/asst/note.txt")
    OUT=$(cd "$EP_DIR/asst" && printf '%s\n/quit\n' "$LINE" | timeout 120 "$KDEPS_BIN" 2>&1 || true)
    if output_grep_fixed "TOOL RESULT" "$OUT" && output_grep_fixed "ENTRYSECRET 9" "$OUT"; then
        test_passed "entry points - bare kdeps runs workflow.yaml and the assistant reads a file"
    else
        test_failed "entry points - bare kdeps runs workflow.yaml and the assistant reads a file" "$(printf '%s' "$OUT" | tail -c 800)"
    fi
else
    test_skipped "entry points - bare kdeps runs the assistant (needs the mock LLM)"
fi

# --- a fresh machine: asset-free commands print no asset errors ------------
mkdir -p "$EP_DIR/fresh"
OUT=$(cd "$EP_DIR" && HOME="$EP_DIR/fresh" USERPROFILE="$EP_DIR/fresh" KDEPS_ASSETS_SRC= KDEPS_ASSETS_URL=off \
    "$KDEPS_BIN" --version 2>&1)
if output_grep "kdeps version" "$OUT" && ! output_grep "file does not exist" "$OUT"; then
    test_passed "entry points - kdeps --version on a fresh machine prints only the version"
else
    test_failed "entry points - kdeps --version on a fresh machine" "$OUT"
fi

# --- no workflow.yaml: help -------------------------------------------------
mkdir -p "$EP_DIR/empty"
OUT=$(cd "$EP_DIR/empty" && "$KDEPS_BIN" < /dev/null 2>&1)
if output_grep_fixed "Start here:" "$OUT"; then
    test_passed "entry points - bare kdeps with no workflow.yaml prints help"
else
    test_failed "entry points - bare kdeps with no workflow.yaml prints help" "$(printf '%s' "$OUT" | tail -c 400)"
fi

# --- a wrong guess names the command to run ---------------------------------
ep_guess() {
    local want="$1"; shift
    OUT=$(cd "$EP_DIR/empty" && "$KDEPS_BIN" "$@" < /dev/null 2>&1)
    if output_grep_fixed "$want" "$OUT"; then
        test_passed "entry points - kdeps $* says: $want"
    else
        test_failed "entry points - kdeps $* says: $want" "$(printf '%s' "$OUT" | tail -c 400)"
    fi
}
ep_guess "kdeps new my-agent" init
ep_guess "Did you mean --port?" run --prot 3
ep_guess "To make a project: kdeps new my-agent" run

# --- the agent REPL is gone: --agent-loop is an unknown flag ------------------
OUT=$(cd "$EP_DIR/empty" && "$KDEPS_BIN" --agent-loop < /dev/null 2>&1)
if output_grep_fixed "unknown flag: --agent-loop" "$OUT"; then
    test_passed "entry points - --agent-loop is an unknown flag"
else
    test_failed "entry points - --agent-loop is an unknown flag" "$(printf '%s' "$OUT" | tail -c 400)"
fi

rm -rf "$EP_DIR"
trap - EXIT
