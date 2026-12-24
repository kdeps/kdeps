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
# E2E: onError retry with backoff. A step that always fails runs maxRetries
# times, and the wait grows by backoff (200ms, then 400ms). kdeps validate
# rejects a backoff below 1.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing onError retry backoff..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "retry backoff - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

RB_DIR=$(mktemp -d)
trap 'rm -rf "$RB_DIR"' EXIT
mkdir -p "$RB_DIR/proj/resources" "$RB_DIR/home"
: > "$RB_DIR/count"
cat > "$RB_DIR/proj/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: retry-backoff
  version: "1.0.0"
  targetActionId: flaky
YAML
cat > "$RB_DIR/proj/resources/flaky.yaml" <<YAML
actionId: flaky
name: Flaky
component:
  name: exec
  with:
    command: "echo x>> $(to_native_path "$RB_DIR/count") && exit 1"
flow:
  onError:
    action: retry
    maxRetries: 3
    retryDelay: 200ms
    backoff: 2
YAML

START=$(python3 -c 'import time;print(time.time())')
(cd "$RB_DIR/proj" && HOME="$RB_DIR/home" USERPROFILE="$(to_native_path "$RB_DIR/home")" \
    "$KDEPS_BIN" run workflow.yaml > "$RB_DIR/run.log" 2>&1)
ELAPSED=$(python3 -c "import time;print(round(time.time()-$START,2))")
RUNS=$(grep -c x "$RB_DIR/count")
if [ "$RUNS" = "3" ] && python3 -c "import sys;sys.exit(0 if $ELAPSED >= 0.6 else 1)"; then
    test_passed "retry backoff - three attempts, the wait grows (${ELAPSED}s)"
else
    test_failed "retry backoff - attempts" "runs=$RUNS elapsed=$ELAPSED $(tail -10 "$RB_DIR/run.log")"
fi

sed -i.bak 's/backoff: 2/backoff: 0.5/' "$RB_DIR/proj/resources/flaky.yaml"
OUT=$(cd "$RB_DIR/proj" && HOME="$RB_DIR/home" "$KDEPS_BIN" validate workflow.yaml 2>&1)
if [ $? -ne 0 ] && echo "$OUT" | grep -q "onError.backoff"; then
    test_passed "retry backoff - validate rejects a backoff below 1"
else
    test_failed "retry backoff - validate" "$OUT"
fi

echo ""
echo "retry backoff E2E tests complete."
