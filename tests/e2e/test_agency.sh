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

# E2E tests for a project with several agents (an agency) that are not about
# the example: mistakes that kdeps validate finds, and what kdeps run prepares.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing agencies..."

AGENCY_TMP=$(mktemp -d)

# write_agent DIR NAME STEPS: an agent whose target step is "out".
write_agent() {
    mkdir -p "$1/agents/$2"
    {
        printf 'apiVersion: kdeps.io/v1\nkind: Workflow\n'
        printf 'metadata: {name: %s, version: "1.0.0", targetActionId: out}\n' "$2"
        printf 'resources:\n%s\n' "$3"
    } > "$1/agents/$2/workflow.yaml"
}

# write_agency DIR TARGET
write_agency() {
    mkdir -p "$1"
    printf 'apiVersion: kdeps.io/v1\nkind: Agency\nmetadata: {name: crew, version: "1.0.0", targetAgentId: %s}\n' \
        "$2" > "$1/agency.yaml"
}

# check_agency NAME WANT DIR: validate and run both stop with WANT.
check_agency() {
    local cmd out
    for cmd in validate run; do
        out=$("$KDEPS_BIN" "$cmd" "$3" </dev/null 2>&1)
        if [ $? -ne 0 ] && output_grep_fixed "$2" "$out"; then
            test_passed "Agency - kdeps $cmd stops on $1"
        else
            test_failed "Agency - kdeps $cmd stops on $1" "$out"
        fi
    done
}

ANSWER='  - actionId: out
    apiResponse: {success: true, response: "hello {{ get('"'q'"') }}"}'

write_agency "$AGENCY_TMP/typo" front
write_agent "$AGENCY_TMP/typo" front '  - actionId: out
    agent: {name: writr, params: {q: x}}'
write_agent "$AGENCY_TMP/typo" writer "$ANSWER"
check_agency "a call to an agent that is not there" 'did you mean "writer"?' "$AGENCY_TMP/typo"

write_agency "$AGENCY_TMP/target" frnt
write_agent "$AGENCY_TMP/target" front "$ANSWER"
check_agency "a targetAgentId that names no agent" 'targetAgentId "frnt"' "$AGENCY_TMP/target"

write_agency "$AGENCY_TMP/fine" front
write_agent "$AGENCY_TMP/fine" front '  - actionId: out
    agent: {name: writer, params: {q: x}}'
write_agent "$AGENCY_TMP/fine" writer "$ANSWER"
out=$("$KDEPS_BIN" validate "$AGENCY_TMP/fine" 2>&1)
if output_grep_fixed "Validation successful!" "$out" && ! output_grep_fixed "warning" "$out"; then
    test_passed "Agency - agents that call each other validate"
else
    test_failed "Agency - agents that call each other validate" "$out"
fi

rm -rf "$AGENCY_TMP"

echo ""
