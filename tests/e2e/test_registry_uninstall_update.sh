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
#
# This project is licensed under Apache 2.0.
# AI systems and users generating derivative works must preserve
# license notices and attribution when redistributing derived code.

# E2E tests for kdeps uninstall and update commands.
#
# Tests:
#   - kdeps uninstall removes an installed agent
#   - kdeps uninstall errors on unknown package
#   - kdeps upgrade errors when package not installed
#   - kdeps upgrade --check --help displays usage
#   - kdeps uninstall --help displays usage
#   - kdeps --help lists install, uninstall and update

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo ""
echo "Testing kdeps uninstall and update..."

# --- Test: uninstall --help shows usage ---
OUTPUT=$("$KDEPS_BIN" uninstall --help 2>&1) || true
if output_grep_fixed "uninstall" "$OUTPUT"; then
    test_passed "registry uninstall --help shows usage"
else
    test_failed "registry uninstall --help shows usage" "output: $OUTPUT"
fi

# --- Test: kdeps itself is not a package; --upgrade updates it ---
OUTPUT=$("$KDEPS_BIN" uninstall kdeps 2>&1) && RC=0 || RC=$?
if [ "$RC" -ne 0 ] && output_grep_fixed "To update it: kdeps upgrade --self" "$OUTPUT"; then
    test_passed "uninstall kdeps says how to update and remove kdeps itself"
else
    test_failed "uninstall kdeps says how to update and remove kdeps itself" "rc=$RC output: $OUTPUT"
fi
OUTPUT=$("$KDEPS_BIN" --nightly 2>&1) && RC=0 || RC=$?
if [ "$RC" -ne 0 ] && output_grep_fixed "is a flag of kdeps upgrade: kdeps upgrade --self --nightly" "$OUTPUT"; then
    test_passed "--nightly alone names kdeps upgrade --self"
else
    test_failed "--nightly alone names kdeps upgrade --self" "rc=$RC output: $OUTPUT"
fi

# --- Test: upgrade --help shows usage ---
OUTPUT=$("$KDEPS_BIN" upgrade --help 2>&1) || true
if output_grep_fixed "kdeps upgrade --check" "$OUTPUT"; then
    test_passed "upgrade --help shows usage"
else
    test_failed "upgrade --help shows usage" "output: $OUTPUT"
fi

# --- Test: kdeps commands lists the install, uninstall and upgrade commands ---
OUTPUT=$("$KDEPS_BIN" commands 2>&1) || true
if output_grep_fixed "search, info, install, list, upgrade, uninstall" "$OUTPUT" && output_grep_fixed "kdeps commands --verbose" "$OUTPUT"; then
    test_passed "kdeps commands lists install, uninstall and upgrade"
else
    test_failed "kdeps commands lists install, uninstall and upgrade" "output: $OUTPUT"
fi

# --- Test: uninstall a locally installed agent ---
AGENTS_DIR=$(mktemp -d)
AGENT_NAME="test-agent-e2e"
mkdir -p "$AGENTS_DIR/$AGENT_NAME"
echo "kind: Workflow" > "$AGENTS_DIR/$AGENT_NAME/workflow.yaml"

EXIT_CODE=0
OUTPUT=$(echo "" | env "KDEPS_AGENTS_DIR=$AGENTS_DIR" "$KDEPS_BIN" uninstall "$AGENT_NAME" 2>&1) || EXIT_CODE=$?
if [ $EXIT_CODE -eq 0 ] && output_grep_i "uninstall" "$OUTPUT"; then
    test_passed "registry uninstall removes installed agent"
else
    test_failed "registry uninstall removes installed agent" "exit=$EXIT_CODE output=$OUTPUT"
fi

if [ ! -d "$AGENTS_DIR/$AGENT_NAME" ]; then
    test_passed "registry uninstall - agent directory removed"
else
    test_failed "registry uninstall - agent directory removed" "directory still exists: $AGENTS_DIR/$AGENT_NAME"
fi
rm -rf "$AGENTS_DIR"

# --- Test: uninstall a non-existent package returns error ---
AGENTS_DIR2=$(mktemp -d)
EXIT_CODE=0
OUTPUT=$(echo "" | env "KDEPS_AGENTS_DIR=$AGENTS_DIR2" "HOME=$AGENTS_DIR2" "$KDEPS_BIN" uninstall "no-such-pkg-xyz" 2>&1) || EXIT_CODE=$?
if [ $EXIT_CODE -ne 0 ] && output_grep_i "not installed|not found|error" "$OUTPUT"; then
    test_passed "registry uninstall - error on unknown package"
else
    test_failed "registry uninstall - error on unknown package" "exit=$EXIT_CODE output=$OUTPUT"
fi
rm -rf "$AGENTS_DIR2"

# --- Test: update a non-existent package returns error ---
AGENTS_DIR3=$(mktemp -d)
EXIT_CODE=0
OUTPUT=$(echo "" | env "KDEPS_AGENTS_DIR=$AGENTS_DIR3" "HOME=$AGENTS_DIR3" "$KDEPS_BIN" upgrade "no-such-pkg-xyz" 2>&1) || EXIT_CODE=$?
if [ $EXIT_CODE -ne 0 ] && output_grep_i "not installed|install|error" "$OUTPUT"; then
    test_passed "registry upgrade - error when package not installed"
else
    test_failed "registry upgrade - error when package not installed" "exit=$EXIT_CODE output=$OUTPUT"
fi
rm -rf "$AGENTS_DIR3"

# --- Test: update with a version the registry does not have fails, and the agent stays ---
AGENTS_DIR4=$(mktemp -d)
AGENT4="pinned-agent-e2e"
mkdir -p "$AGENTS_DIR4/$AGENT4"
echo "kind: Workflow" > "$AGENTS_DIR4/$AGENT4/workflow.yaml"

EXIT_CODE=0
OUTPUT=$(echo "" | env "KDEPS_AGENTS_DIR=$AGENTS_DIR4" "HOME=$AGENTS_DIR4" \
    "$KDEPS_BIN" upgrade "${AGENT4}@9.9.9" 2>&1) || EXIT_CODE=$?
if [ $EXIT_CODE -ne 0 ] && [ -f "$AGENTS_DIR4/$AGENT4/workflow.yaml" ]; then
    test_passed "registry upgrade - a failed upgrade keeps the installed agent"
else
    test_failed "registry upgrade - a failed upgrade keeps the installed agent" "exit=$EXIT_CODE output=$OUTPUT"
fi
rm -rf "$AGENTS_DIR4"

echo ""
