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

# E2E: kdeps backup writes the settings and the agents of one home folder to a
# file, and kdeps restore puts them into another.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps backup and kdeps restore..."

BACK_DIR=$(mktemp -d)
trap 'rm -rf "$BACK_DIR"' EXIT
mkdir -p "$BACK_DIR/old/.kdeps/agents/hello" "$BACK_DIR/new"
export HOME="$BACK_DIR/old" USERPROFILE="$BACK_DIR/old"
cat > "$HOME/.kdeps/agents/hello/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: hello
  version: "1.0.0"
  targetActionId: hi
resources:
  - actionId: hi
    component: {name: exec, with: {command: "echo moved-agent-runs"}}
YAML

OUT=$(KDEPS_VAULT_PASSWORD=pass-e2e "$KDEPS_BIN" backup "$BACK_DIR/all.age" --encrypt 2>&1)
if [ -s "$BACK_DIR/all.age" ] && ! grep -aq "moved-agent-runs" "$BACK_DIR/all.age"; then
    test_passed "Backup - kdeps backup --encrypt writes a file"
else
    test_failed "Backup - kdeps backup --encrypt writes a file" "$OUT"
fi

export HOME="$BACK_DIR/new" USERPROFILE="$BACK_DIR/new"
if OUT=$(KDEPS_VAULT_PASSWORD=wrong "$KDEPS_BIN" restore "$BACK_DIR/all.age" 2>&1); then
    test_failed "Backup - a wrong password changes nothing" "$OUT"
elif [ -d "$HOME/.kdeps/agents/hello" ]; then
    test_failed "Backup - a wrong password changes nothing" "the agent is there"
else
    test_passed "Backup - a wrong password changes nothing"
fi

OUT=$(KDEPS_VAULT_PASSWORD=pass-e2e "$KDEPS_BIN" restore "$BACK_DIR/all.age" 2>&1)
RUN=$("$KDEPS_BIN" exec hello 2>&1)
if echo "$RUN" | grep -q "moved-agent-runs"; then
    test_passed "Backup - a restored agent runs in another home folder"
else
    test_failed "Backup - a restored agent runs in another home folder" "$OUT
$RUN"
fi

echo ""
