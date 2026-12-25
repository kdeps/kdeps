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

# E2E: kdeps approve reaches an installed agent that runs with kdeps exec.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps approve with kdeps exec..."

EXAP_DIR=$(mktemp -d)
KDEPS_PID=""
trap 'kill $KDEPS_PID 2>/dev/null; rm -rf "$EXAP_DIR"' EXIT
mkdir -p "$EXAP_DIR/home/.kdeps/agents/waits"
export HOME="$EXAP_DIR/home" USERPROFILE="$EXAP_DIR/home"
cat > "$HOME/.kdeps/agents/waits/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: waits
  version: "1.0.0"
  targetActionId: deploy
resources:
  - actionId: deploy
    approval: {name: deploy, message: "Deploy now?", timeout: 1m}
    component: {name: exec, with: {command: "echo deployed-it"}}
YAML

"$KDEPS_BIN" exec waits > "$EXAP_DIR/out.log" 2>&1 &
KDEPS_PID=$!
ID=""
for _ in $(seq 1 60); do
    ID=$("$KDEPS_BIN" approve 2>/dev/null | grep -oE 'apt-[A-Za-z0-9]+' | head -1)
    [ -n "$ID" ] && break
    kill -0 "$KDEPS_PID" 2>/dev/null || break
    sleep 0.5
done
if [ -n "$ID" ] && "$KDEPS_BIN" approve "$ID" >/dev/null 2>&1 && wait "$KDEPS_PID" &&
    grep -q "deployed-it" "$EXAP_DIR/out.log"; then
    test_passed "Exec - kdeps approve lets a step of an installed agent go on"
else
    test_failed "Exec - kdeps approve lets a step of an installed agent go on" "$(tail -15 "$EXAP_DIR/out.log")"
fi

echo ""
