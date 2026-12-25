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

# E2E: what a run leaves on the disk. A chat with loop: is saved only when
# loop.session names a conversation, and the file with the API token of the
# run goes when the run ends. kdeps clean shows and removes the rest.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing what a run leaves on the disk..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Leftovers - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

LEFT_DIR=$(mktemp -d)
trap 'rm -rf "$LEFT_DIR"' EXIT
mkdir -p "$LEFT_DIR/home" "$LEFT_DIR/app"
export HOME="$LEFT_DIR/home" USERPROFILE="$LEFT_DIR/home"

left_workflow() { # SESSION-LINE
    cat > "$LEFT_DIR/app/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: leftovers-e2e
  version: "1.0.0"
  targetActionId: ask
resources:
  - actionId: ask
    chat:
      model: {name: "llama3.2:1b"}
      context: {prompt: "a private question"}
      loop:
        tools: none
        $1
YAML
}

left_saved() { # TEXT: whether a saved conversation holds TEXT
    grep -raqF "$1" "$HOME/.kdeps/sessions" 2>/dev/null
}

left_workflow "maxRounds: 2"
OUT=$("$KDEPS_BIN" run "$LEFT_DIR/app" 2>&1)
if ! echo "$OUT" | grep -q "MOCK"; then
    test_failed "Leftovers - a chat with loop: runs" "$OUT"
elif left_saved "a private question"; then
    test_failed "Leftovers - a chat that names no session is not saved" "$(ls -R "$HOME/.kdeps/sessions")"
else
    test_passed "Leftovers - a chat that names no session is not saved"
fi

if ls "$HOME"/.kdeps/run/api-*.json >/dev/null 2>&1; then
    test_failed "Leftovers - the API token file goes when the run ends" "$(ls "$HOME/.kdeps/run")"
else
    test_passed "Leftovers - the API token file goes when the run ends"
fi

left_workflow "session: ann"
"$KDEPS_BIN" run "$LEFT_DIR/app" >/dev/null 2>&1
if left_saved "a private question"; then
    test_passed "Leftovers - a chat with a session is saved"
else
    test_failed "Leftovers - a chat with a session is saved" "nothing in $HOME/.kdeps/sessions"
fi

OUT=$("$KDEPS_BIN" clean 2>&1)
if echo "$OUT" | grep -qE "chats +.*1 item"; then
    test_passed "Leftovers - kdeps clean shows the conversation"
else
    test_failed "Leftovers - kdeps clean shows the conversation" "$OUT"
fi

if "$KDEPS_BIN" clean chats </dev/null >/dev/null 2>&1; then
    test_failed "Leftovers - kdeps clean asks before a conversation goes" "it exited with 0"
elif ! left_saved "a private question"; then
    test_failed "Leftovers - kdeps clean asks before a conversation goes" "the conversation is gone"
else
    test_passed "Leftovers - kdeps clean asks before a conversation goes"
fi

OUT=$("$KDEPS_BIN" clean chats/leftovers-e2e --yes 2>&1)
if left_saved "a private question"; then
    test_failed "Leftovers - kdeps clean removes the text of a conversation" "$OUT"
else
    test_passed "Leftovers - kdeps clean removes the text of a conversation"
fi

echo ""
