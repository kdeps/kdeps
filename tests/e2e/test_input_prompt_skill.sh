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
# E2E: kdeps run --prompt and --skill render a prompt template or a skill
# into input('message') and run the workflow once. No LLM.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing prompt and skill input..."

DIR=$(mktemp -d)
trap 'rm -rf "$DIR"' EXIT
export HOME="$DIR"
export USERPROFILE="$DIR"
mkdir -p "$DIR/.kdeps/prompts" "$DIR/.kdeps/skills/ghost-review"

cat > "$DIR/.kdeps/prompts/review.md" <<'EOF'
Review $1 now.
EOF
cat > "$DIR/.kdeps/skills/ghost-review/SKILL.md" <<'EOF'
---
name: ghost-review
prompt: review
---
Follow the skill.
EOF
cat > "$DIR/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: task-input-e2e
  version: "1.0.0"
  targetActionId: show
resources:
  - actionId: show
    name: Show
    apiResponse:
      success: true
      response:
        task: "{{ input('message') }}"
EOF

cd "$DIR"
prompt_out=$("$KDEPS_BIN" run workflow.yaml --prompt "review chapter" 2>&1) || true
if [[ "$prompt_out" == *"Review chapter now."* ]]; then
    test_passed "prompt renders"
else
    test_failed "prompt renders" "$prompt_out"
fi

skill_out=$("$KDEPS_BIN" run workflow.yaml --skill "ghost-review chapter" 2>&1) || true
if [[ "$skill_out" == *"Follow the skill."* && "$skill_out" == *"Review chapter now."* ]]; then
    test_passed "skill composes its prompt"
else
    test_failed "skill composes its prompt" "$skill_out"
fi

if "$KDEPS_BIN" run workflow.yaml --prompt "missing-name" >"$DIR/missing.log" 2>&1; then
    test_failed "missing prompt errors" "exit 0"
else
    test_passed "missing prompt errors"
fi

if "$KDEPS_BIN" run workflow.yaml --prompt "review chapter" --mcp >"$DIR/mcp.log" 2>&1; then
    test_failed "prompt with mcp errors" "exit 0"
else
    if grep -q "must not be set with --mcp" "$DIR/mcp.log"; then
        test_passed "prompt with mcp errors"
    else
        test_failed "prompt with mcp errors" "$(cat "$DIR/mcp.log")"
    fi
fi

# A Telegram update has a message object that names no prompt and no skill.
mkdir -p "$DIR/update"
cat > "$DIR/update/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: message-object-e2e
  version: "1.0.0"
  targetActionId: show
deploy:
  apiServer:
    routes:
      - path: /webhook
        methods: [POST]
resources:
  - actionId: show
    apiResponse:
      success: true
      response:
        text: "{{ input('message').text }} from {{ input('message').chat.id }}"
evals:
  - name: a message object stays as data
    request:
      method: POST
      path: /webhook
      body: {message: {text: hey, chat: {id: 42}}}
    assert:
      status: 200
      body:
        contains: "hey from 42"
EOF
if update_out=$("$KDEPS_BIN" test "$DIR/update" 2>&1); then
    test_passed "a message object stays as data"
else
    test_failed "a message object stays as data" "$update_out"
fi

# skill: and github: under input.sources are the message of a run that has none.
mkdir -p "$DIR/hub/acme/handbook/tar.gz" "$DIR/src/handbook-main/review"
echo "Check the tests." > "$DIR/src/handbook-main/review/list.md"
tar -czf "$DIR/hub/acme/handbook/tar.gz/HEAD" -C "$DIR/src" handbook-main
HUB="$(to_native_path "$DIR/hub")"
HUB="file:///${HUB#/}"
sed 's|^resources:|deploy:\n  input:\n    sources: ["skill:ghost-review", "github:acme/handbook/review/list.md"]\nresources:|' \
    workflow.yaml > sources.yaml
sources_out=$(KDEPS_REGISTRY_ARCHIVE_URL="$HUB" "$KDEPS_BIN" run sources.yaml 2>&1) || true
if [[ "$sources_out" == *"Follow the skill."* && "$sources_out" == *"Check the tests."* ]]; then
    test_passed "skill: and github: sources are the message"
else
    test_failed "skill: and github: sources are the message" "$sources_out"
fi

own_out=$(KDEPS_REGISTRY_ARCHIVE_URL="$HUB" "$KDEPS_BIN" run sources.yaml --prompt "review chapter" 2>&1) || true
if [[ "$own_out" == *"Review chapter now."* && "$own_out" != *"Check the tests."* ]]; then
    test_passed "a run's own message wins over the sources"
else
    test_failed "a run's own message wins over the sources" "$own_out"
fi

return 0 2>/dev/null || exit 0
