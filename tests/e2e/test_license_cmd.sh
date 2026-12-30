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

# E2E tests for the commands of paid packages: kdeps login, logout, license
# and buy. They run with no marketplace: KDEPS_MARKET_URL names a closed
# port, so no test reaches kdeps.io.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing login, logout, license and buy..."

LICENSE_HOME=$(mktemp -d)
run_license() {
    HOME="$LICENSE_HOME" USERPROFILE="$LICENSE_HOME" KDEPS_KEY="" \
        KDEPS_MARKET_URL="http://127.0.0.1:9" "$KDEPS_BIN" "$@" 2>&1
}

for c in login logout license buy; do
    OUTPUT=$(run_license "$c" --help || true)
    if output_grep_fixed "kdeps $c" "$OUTPUT"; then
        test_passed "$c --help - shows the usage"
    else
        test_failed "$c --help - shows the usage" "Output: $OUTPUT"
    fi
done

OUTPUT=$(run_license logout)
if [ $? -eq 0 ] && output_grep_fixed "No license key was saved" "$OUTPUT"; then
    test_passed "logout - says that no key was saved"
else
    test_failed "logout - says that no key was saved" "Output: $OUTPUT"
fi

OUTPUT=$(run_license license)
if [ $? -ne 0 ] && output_grep_fixed "kdeps has no license key" "$OUTPUT"; then
    test_passed "license - with no key, says to use kdeps login"
else
    test_failed "license - with no key, says to use kdeps login" "Output: $OUTPUT"
fi

OUTPUT=$(run_license login --key kdeps_e2e)
if [ $? -ne 0 ] && output_grep_fixed "reach the marketplace" "$OUTPUT"; then
    test_passed "login - fails when the marketplace is not reachable"
else
    test_failed "login - fails when the marketplace is not reachable" "Output: $OUTPUT"
fi

if [ ! -e "$LICENSE_HOME/.kdeps/license.key" ]; then
    test_passed "login - saves no key that it could not check"
else
    test_failed "login - saves no key that it could not check" "The key file exists"
fi

OUTPUT=$(run_license buy)
if [ $? -ne 0 ] && output_grep_i "accepts 1 arg|usage" "$OUTPUT"; then
    test_passed "buy - needs a package name"
else
    test_failed "buy - needs a package name" "Output: $OUTPUT"
fi

echo ""
echo "login, logout, license and buy E2E tests complete."
