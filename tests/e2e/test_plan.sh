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

# E2E tests for kdeps model --dry-run and kdeps run --plan: each shows what the
# command does, changes no project file, starts nothing and downloads nothing.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo ""
echo "Testing kdeps model --dry-run and kdeps run --plan..."

KDEPS_BIN="${KDEPS_BIN:-kdeps}"
PLAN_DIR=$(mktemp -d)
PLAN_MODELS=$(mktemp -d)

# plan_sum is a checksum of every file of the project in the current folder.
plan_sum() { find . -type f -not -path './dist/*' | LC_ALL=C sort | xargs cat | cksum; }

# plan_kdeps runs kdeps for a plan with no token, no override URL and an empty
# models folder, so the output does not depend on the runner.
plan_kdeps() {
    env -u KDEPS_API_AUTH_TOKEN -u KDEPS_LLM_OVERRIDE_URL -u KDEPS_LLM_BASE_URL -u KDEPS_DEFAULT_BACKEND \
        -u ANTHROPIC_API_KEY KDEPS_MODELS_DIR="$PLAN_MODELS" "$KDEPS_BIN" "$@" </dev/null 2>&1
}

# plan_port_run starts kdeps run --port and checks that the server answers on
# that port.
plan_port_run() {
    local pid log="$PLAN_DIR/port.log"
    KDEPS_API_AUTH_TOKEN=plan-token KDEPS_MODELS_DIR="$PLAN_MODELS" \
        env -u KDEPS_BIND_PORT -u KDEPS_SCALE_DIRECT "$KDEPS_BIN" run workflow.yaml --port 16495 \
        </dev/null >"$log" 2>&1 &
    pid=$!
    if wait_for_kdeps_port 16495 30 "$pid" "$log" && [ "$KDEPS_BOUND_PORT" = "16495" ]; then
        test_passed "plan - kdeps run --port serves on the port of the flag"
    else
        test_failed "plan - kdeps run --port serves on the port of the flag" "$(tail -5 "$log")"
    fi
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
}

plan_main() {
    local out rc before
    cd "$PLAN_DIR" || return 0
    if ! "$KDEPS_BIN" new my-agent </dev/null >"$PLAN_DIR/new.log" 2>&1; then
        test_failed "plan - kdeps new" "$(tail -3 "$PLAN_DIR/new.log")"
        return 0
    fi
    cd my-agent || return 0
    before=$(plan_sum)

    # kdeps run --plan on a new project: the server, PyBot, the token, no change.
    out=$(plan_kdeps run workflow.yaml --plan)
    rc=$?
    if [ "$rc" -eq 0 ] && grep -qF "Plan for my-agent v1.0.0, nothing is started:" <<<"$out" &&
        grep -qE "^  Runs: a server on [0-9.]+:[0-9]+" <<<"$out" &&
        grep -qF "    llm: pybot, PyBot" <<<"$out" &&
        grep -qF "  API token: not set." <<<"$out" &&
        grep -qF "  Configuration: complete" <<<"$out" &&
        grep -qF "Next: kdeps run workflow.yaml without --plan starts it" <<<"$out" &&
        [ "$(plan_sum)" = "$before" ]; then
        test_passed "plan - kdeps run --plan shows the server, the model and the token, and changes no file"
    else
        test_failed "plan - kdeps run --plan shows the server, the model and the token, and changes no file" \
            "exit $rc: $out"
    fi

    # --port takes the place of the port in workflow.yaml, in the plan and in
    # the run.
    out=$(plan_kdeps run workflow.yaml --plan --port 16495)
    rc=$?
    if [ "$rc" -eq 0 ] && grep -qE "^  Runs: a server on [0-9.]+:16495[ ,]" <<<"$out"; then
        test_passed "plan - kdeps run --plan --port shows the port of the flag"
    else
        test_failed "plan - kdeps run --plan --port shows the port of the flag" "exit $rc: $out"
    fi
    out=$(plan_kdeps run workflow.yaml --plan --port 70000)
    rc=$?
    if [ "$rc" -eq 1 ] && grep -qF -- "--port must be from 1 to 65535, not 70000" <<<"$out"; then
        test_passed "plan - kdeps run --port refuses a port out of range"
    else
        test_failed "plan - kdeps run --port refuses a port out of range" "exit $rc: $out"
    fi
    plan_port_run

    # kdeps model --dry-run: the disk and RAM lines, and no change.
    out=$(plan_kdeps model llama3.2 --dry-run)
    rc=$?
    if [ "$rc" -eq 0 ] && grep -qF "Model: llama3.2, a local llamafile, 1.1 GB, kdeps downloads it on the first run" <<<"$out" &&
        grep -qE "^Disk: (.* free in .*|not checked .*)" <<<"$out" &&
        grep -qE "^Memory: " <<<"$out" &&
        grep -qF "Plan, nothing is written:" <<<"$out" &&
        [ "$(plan_sum)" = "$before" ] && [ -z "$(ls -A "$PLAN_MODELS")" ]; then
        test_passed "plan - kdeps model --dry-run shows the disk and RAM check, writes nothing, downloads nothing"
    else
        test_failed "plan - kdeps model --dry-run shows the disk and RAM check, writes nothing, downloads nothing" \
            "exit $rc: $out"
    fi

    # A cloud model: no disk or RAM line. With no key, kdeps run --plan names it.
    out=$(plan_kdeps model claude-sonnet-4-6)
    if grep -qF "a cloud model on anthropic" <<<"$out" && ! grep -qE "^(Disk|Memory):" <<<"$out"; then
        test_passed "plan - kdeps model with a cloud model has no disk or RAM check"
    else
        test_failed "plan - kdeps model with a cloud model has no disk or RAM check" "$out"
    fi
    out=$(plan_kdeps run workflow.yaml --plan)
    rc=$?
    if [ "$rc" -eq 0 ] && grep -qF "    llm: claude-sonnet-4-6, a cloud model on anthropic" <<<"$out" &&
        grep -qF "  Configuration: missing runtime configuration: anthropic API key" <<<"$out"; then
        test_passed "plan - kdeps run --plan names a missing cloud key"
    else
        test_failed "plan - kdeps run --plan names a missing cloud key" "exit $rc: $out"
    fi
    plan_kdeps model pybot >/dev/null

    # A project with a mistake has no plan, but its steps are shown above the
    # error: a new step of kdeps add has an input to fill in.
    cp -r resources "$PLAN_DIR/resources.bak"
    plan_kdeps add http_request fetch >/dev/null
    out=$(plan_kdeps run workflow.yaml --plan)
    rc=$?
    if [ "$rc" -ne 0 ] && grep -qF "Steps of my-agent, in the order they run:" <<<"$out" &&
        grep -qE "^  fetch +calls http_request; no step reads its result$" <<<"$out" &&
        grep -qE "^  response +gives the answer; reads llm; runs after fetch$" <<<"$out" &&
        grep -qF 'requires input "url" but it is empty' <<<"$out" &&
        ! grep -qF "Plan for my-agent" <<<"$out"; then
        test_passed "plan - kdeps run --plan shows the steps of a project with a mistake, then the error"
    else
        test_failed "plan - kdeps run --plan shows the steps of a project with a mistake, then the error" \
            "exit $rc: $out"
    fi
    rm -rf resources && mv "$PLAN_DIR/resources.bak" resources

    # A package: extracted to a temp folder, planned, removed.
    if plan_kdeps build --to package . --output dist >"$PLAN_DIR/package.log"; then
        out=$(plan_kdeps run dist/my-agent-1.0.0.kdeps --plan)
        rc=$?
        if [ "$rc" -eq 0 ] && grep -qF "Plan for my-agent v1.0.0, nothing is started:" <<<"$out" &&
            grep -qF "Next: kdeps run dist/my-agent-1.0.0.kdeps without --plan starts it" <<<"$out"; then
            test_passed "plan - kdeps run --plan reads a package"
        else
            test_failed "plan - kdeps run --plan reads a package" "exit $rc: $out"
        fi
    else
        test_failed "plan - kdeps run --plan reads a package" "bundle package: $(tail -3 "$PLAN_DIR/package.log")"
    fi

    # An invalid workflow fails the plan with the validation error.
    cp workflow.yaml "$PLAN_DIR/workflow.bak"
    sed 's/targetActionId: response/targetActionId: no-such-step/' "$PLAN_DIR/workflow.bak" >workflow.yaml
    out=$(plan_kdeps run workflow.yaml --plan)
    rc=$?
    cp "$PLAN_DIR/workflow.bak" workflow.yaml
    if [ "$rc" -eq 1 ] && grep -qF "target action 'no-such-step' not found" <<<"$out" && ! grep -qF "Plan for" <<<"$out"; then
        test_passed "plan - kdeps run --plan stops on an invalid workflow"
    else
        test_failed "plan - kdeps run --plan stops on an invalid workflow" "exit $rc: $out"
    fi

    # An agency shows its entry agent and the needs of the others.
    cd "$PLAN_DIR" || return 0
    if "$KDEPS_BIN" new my-agency --template agency </dev/null >"$PLAN_DIR/agency.log" 2>&1; then
        out=$(plan_kdeps run my-agency/agency.yaml --plan)
        rc=$?
        if [ "$rc" -eq 0 ] && grep -qF "Agency my-agency v1.0.0:" <<<"$out" \
            && grep -qF "helper/llm:" <<<"$out" && grep -qF "nothing is started" <<<"$out"; then
            test_passed "plan - kdeps run --plan shows the plan of an agency"
        else
            test_failed "plan - kdeps run --plan shows the plan of an agency" "exit $rc: $out"
        fi
    else
        test_failed "plan - kdeps run --plan shows the plan of an agency" "kdeps new: $(tail -3 "$PLAN_DIR/agency.log")"
    fi
}

plan_main
cd / || true
rm -rf "$PLAN_DIR" "$PLAN_MODELS"
