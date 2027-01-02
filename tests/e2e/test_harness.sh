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


# E2E tests for the e2e harness itself: common.sh keeps a KDEPS_BIN that is
# set, so a scenario can run against another binary, and refuses one that
# cannot run.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo ""
echo "Testing the e2e harness..."

harness_main() {
    local dir out rc
    dir=$(mktemp -d)
    printf '#!/bin/sh\necho other-kdeps\n' >"$dir/other-kdeps"
    chmod +x "$dir/other-kdeps"

    out=$(KDEPS_BIN="$dir/other-kdeps" bash -c 'source "$1/common.sh" >/dev/null; "$KDEPS_BIN"' _ "$SCRIPT_DIR" 2>&1)
    if [ "$out" = "other-kdeps" ]; then
        test_passed "harness - a KDEPS_BIN that is set is the binary the scenarios run"
    else
        test_failed "harness - a KDEPS_BIN that is set is the binary the scenarios run" "$out"
    fi

    out=$(KDEPS_BIN="$dir/missing-kdeps" bash -c 'source "$1/common.sh"' _ "$SCRIPT_DIR" 2>&1)
    rc=$?
    if [ "$rc" -eq 1 ] && grep -qF "KDEPS_BIN=$dir/missing-kdeps is not a kdeps binary that can run" <<<"$out"; then
        test_passed "harness - a KDEPS_BIN that cannot run stops with an error"
    else
        test_failed "harness - a KDEPS_BIN that cannot run stops with an error" "exit $rc: $out"
    fi

    out=$(env -u KDEPS_BIN bash -c 'source "$1/common.sh" >/dev/null; printf %s "$KDEPS_BIN"' _ "$SCRIPT_DIR" 2>&1)
    if [ "$out" = "$KDEPS_BIN" ]; then
        test_passed "harness - with no KDEPS_BIN the scenarios run ./kdeps"
    else
        test_failed "harness - with no KDEPS_BIN the scenarios run ./kdeps" "got $out, want $KDEPS_BIN"
    fi
    rm -rf "$dir"
}

harness_main
