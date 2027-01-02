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

# E2E: a chat with memory in a folder that moved. kdeps run brings the memory
# along. When kdeps has no record of the agent (an older kdeps ran it), it says
# which project was there before, and kdeps knowledge move brings the memory.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps knowledge move..."

if [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Knowledge move - needs the mock LLM"
    return 0 2>/dev/null || exit 0
fi

MOVE_DIR=$(mktemp -d)
trap 'rm -rf "$MOVE_DIR"' EXIT
mkdir -p "$MOVE_DIR/home" "$MOVE_DIR/old/shop" "$MOVE_DIR/new"
export HOME="$MOVE_DIR/home" USERPROFILE="$MOVE_DIR/home"
VAULT="$HOME/.kdeps/notes"
cat > "$MOVE_DIR/old/shop/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: shop
  version: "1.0.0"
  targetActionId: ask
resources:
  - actionId: ask
    name: Ask
    chat:
      model: {name: llama3.2:1b}
      loop: {tools: none, memory: true}
      context:
        prompt: "{{ env('SAY') }}"
YAML

OUT=$(cd "$MOVE_DIR/old/shop" && SAY="REMEMBER preference:color e2eteal" "$KDEPS_BIN" run workflow.yaml 2>&1 </dev/null)
if grep -rqs "e2eteal" "$VAULT/projects/shop/memory"; then
    test_passed "Knowledge move - the chat saves a fact"
else
    test_failed "Knowledge move - the chat saves a fact" "$OUT"
fi

mkdir -p "$MOVE_DIR/between"
mv "$MOVE_DIR/old/shop" "$MOVE_DIR/between/shop"
: > "$E2E_MOCK_LLM_LOG"
OUT=$(cd "$MOVE_DIR/between/shop" && SAY="which color" "$KDEPS_BIN" run workflow.yaml 2>&1 </dev/null)
if <<<"$OUT" grep -q "Came along: the memory of its chats" && grep -q "e2eteal" "$E2E_MOCK_LLM_LOG"; then
    test_passed "Knowledge move - kdeps run brings the memory of a moved folder"
else
    test_failed "Knowledge move - kdeps run brings the memory of a moved folder" "$OUT"
fi

# An older kdeps wrote no agent.json.
find "$HOME/.kdeps" -name agent.json -delete
mv "$MOVE_DIR/between/shop" "$MOVE_DIR/new/shop"
OUT=$(cd "$MOVE_DIR/new/shop" && SAY="hello" "$KDEPS_BIN" run workflow.yaml 2>&1 </dev/null)
if <<<"$OUT" grep -q "kdeps knowledge move shop"; then
    test_passed "Knowledge move - kdeps names the project of the old folder"
else
    test_failed "Knowledge move - kdeps names the project of the old folder" "$OUT"
fi

OUT=$(cd "$MOVE_DIR/new/shop" && "$KDEPS_BIN" knowledge move shop 2>&1)
: > "$E2E_MOCK_LLM_LOG"
RUN=$(cd "$MOVE_DIR/new/shop" && SAY="which color" "$KDEPS_BIN" run workflow.yaml 2>&1 </dev/null)
if grep -q "e2eteal" "$E2E_MOCK_LLM_LOG" && [ "$(ls "$VAULT/projects")" = "shop" ]; then
    test_passed "Knowledge move - the chat has its memory in the new folder"
else
    test_failed "Knowledge move - the chat has its memory in the new folder" "$OUT $RUN $(ls "$VAULT/projects")"
fi
