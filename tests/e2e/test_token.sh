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

# E2E tests for `kdeps allow`: allow a tool for some time, list it and remove it.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo ""
echo "Testing kdeps allow..."

KDEPS_BIN="${KDEPS_BIN:-kdeps}"
TOKEN_HOME=$(mktemp -d)
trap 'rm -rf "$TOKEN_HOME"' EXIT
tok() { env HOME="$TOKEN_HOME" USERPROFILE="$TOKEN_HOME" "$KDEPS_BIN" allow "$@" 2>&1; }

OUTPUT=$(tok stage:exec --ttl 1h --actor e2e) || true
TOKEN_ID=$(printf '%s\n' "$OUTPUT" | sed -n 's/^allowed stage:exec until .*(id \([0-9a-f]*\)).*/\1/p')
if [ -n "$TOKEN_ID" ] && output_grep_fixed "allowed stage:exec" "$OUTPUT"; then
    test_passed "[PASS] kdeps allow makes a token for a scope"
else
    test_failed "[FAIL] kdeps allow makes a token for a scope" "got: $OUTPUT"
fi

OUTPUT=$(tok) || true
if output_grep_fixed "$TOKEN_ID" "$OUTPUT" && output_grep_fixed "valid" "$OUTPUT"; then
    test_passed "[PASS] kdeps allow shows the token as valid"
else
    test_failed "[FAIL] kdeps allow shows the token as valid" "got: $OUTPUT"
fi

OUTPUT=$(tok --remove "$TOKEN_ID") || true
if output_grep_fixed "removed $TOKEN_ID" "$OUTPUT"; then
    test_passed "[PASS] kdeps allow --remove deletes the token"
else
    test_failed "[FAIL] kdeps allow --remove deletes the token" "got: $OUTPUT"
fi

OUTPUT=$(tok) || true
if ! output_grep_fixed "$TOKEN_ID" "$OUTPUT"; then
    test_passed "[PASS] a removed token is gone from the list"
else
    test_failed "[FAIL] a removed token is gone from the list" "got: $OUTPUT"
fi

mkdir -p "$TOKEN_HOME/.kdeps/policy"
printf 'tools:\n  bash_exec: T3\n' > "$TOKEN_HOME/.kdeps/policy/permission.yaml"
OUTPUT=$(tok bash_exec --ttl 7d) || true
TYPO=$(tok bash_exce) || true
if ! output_grep_fixed "Warning" "$OUTPUT" && output_grep_fixed 'did you mean "bash_exec"?' "$TYPO"; then
    test_passed "[PASS] kdeps allow warns about a scope that opens nothing"
else
    test_failed "[FAIL] kdeps allow warns about a scope that opens nothing" "got: $OUTPUT / $TYPO"
fi

echo ""
echo "kdeps allow E2E: done"
