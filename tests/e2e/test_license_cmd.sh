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

# E2E tests for the commands of paid packages: kdeps store activate,
# deactivate, license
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

for c in "store activate" "store deactivate" "store license" "store buy"; do
    OUTPUT=$(run_license $c --help || true)
    if output_grep_fixed "kdeps $c" "$OUTPUT"; then
        test_passed "$c --help - shows the usage"
    else
        test_failed "$c --help - shows the usage" "Output: $OUTPUT"
    fi
done

OUTPUT=$(run_license store deactivate)
if [ $? -eq 0 ] && output_grep_fixed "No license key was saved" "$OUTPUT"; then
    test_passed "logout - says that no key was saved"
else
    test_failed "logout - says that no key was saved" "Output: $OUTPUT"
fi

OUTPUT=$(run_license store license)
if [ $? -ne 0 ] && output_grep_fixed "kdeps has no license key" "$OUTPUT"; then
    test_passed "license - with no key, says to use kdeps store activate"
else
    test_failed "license - with no key, says to use kdeps store activate" "Output: $OUTPUT"
fi

OUTPUT=$(run_license store activate --key kdeps_e2e)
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

OUTPUT=$(run_license store buy)
if [ $? -ne 0 ] && output_grep_i "buy needs NAME" "$OUTPUT"; then
    test_passed "buy - needs a package name"
else
    test_failed "buy - needs a package name" "Output: $OUTPUT"
fi

# ── An asset pack and one group of it: kdeps install --group ────────────────
# The pack is free here, so the test needs no marketplace: a formula in the
# local registry copy names an archive on a local web server.
if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "asset pack - python3 not on PATH"
else
    PACK_DIR=$(mktemp -d)
    mkdir -p "$PACK_DIR/www" "$PACK_DIR/src/harness"
    printf 'version: 1.0.0\nbody: ledger\n' > "$PACK_DIR/src/harness/ledger.yaml"
    (cd "$PACK_DIR/src" && tar -czf "$PACK_DIR/www/finance-pack-1.0.0.tar.gz" harness)
    PACK_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
    (cd "$PACK_DIR/www" && python3 -m http.server "$PACK_PORT" --bind 127.0.0.1 >/dev/null 2>&1) &
    PACK_PID=$!
    trap 'kill "$PACK_PID" 2>/dev/null' EXIT
    for _ in 1 2 3 4 5 6 7 8 9 10; do
        curl -s -o /dev/null "http://127.0.0.1:$PACK_PORT/" && break
        sleep 0.3
    done
    PACK_REG="$LICENSE_HOME/.kdeps/registries/kdeps/registry"
    mkdir -p "$PACK_REG/formulas"
    echo "now" > "$PACK_REG/.fetched"
    cat > "$PACK_REG/formulas/finance-pack.yaml" <<YEOF
name: finance-pack
version: 1.0.0
type: asset-group
seller: acme
description: Finance tools
tarball: http://127.0.0.1:$PACK_PORT/finance-pack-1.0.0.tar.gz
pricing:
  monthly: 15
  currency: USD
groups:
  - name: ledger
    items: [harness/ledger]
    monthly: 5
YEOF
    pack() { (cd "$PACK_DIR" && HOME="$LICENSE_HOME" USERPROFILE="$LICENSE_HOME" KDEPS_KEY="" \
        KDEPS_MARKET_URL="http://127.0.0.1:9" KDEPS_CONFIG_PATH="$LICENSE_HOME/config.yaml" \
        KDEPS_ASSETS_DIR="$PACK_DIR/assets" "$KDEPS_BIN" "$@" 2>&1); }

    OUTPUT=$(pack search finance)
    if output_grep_fixed "Packs of tools" "$OUTPUT" && output_grep_fixed '$15 a month' "$OUTPUT"; then
        test_passed "search - shows the price of a paid package"
    else
        test_failed "search - shows the price of a paid package" "Output: $OUTPUT"
    fi

    OUTPUT=$(pack info finance-pack)
    if output_grep_fixed 'ledger, $5 a month (harness/ledger)' "$OUTPUT" && output_grep_fixed "kdeps store buy finance-pack" "$OUTPUT"; then
        test_passed "info - shows the groups, their prices and how to buy"
    else
        test_failed "info - shows the groups, their prices and how to buy" "Output: $OUTPUT"
    fi

    OUTPUT=$(pack store buy finance-pack)
    if output_grep_fixed 'finance-pack costs $15 a month' "$OUTPUT" && output_grep_fixed "/packages/finance-pack" "$OUTPUT"; then
        test_passed "buy - prints the price and the page to pay"
    else
        test_failed "buy - prints the price and the page to pay" "Output: $OUTPUT"
    fi

    OUTPUT=$(pack install finance-pack --group nope)
    if output_grep_fixed "finance-pack has no group nope" "$OUTPUT"; then
        test_passed "install --group - refuses a group that the pack does not have"
    else
        test_failed "install --group - refuses a group that the pack does not have" "Output: $OUTPUT"
    fi

    OUTPUT=$(pack install finance-pack --group ledger)
    if output_grep_fixed "Installed finance-pack (ledger) 1.0.0: 1 asset" "$OUTPUT" && [ -f "$PACK_DIR/assets/harness/ledger.yaml" ]; then
        test_passed "install --group - installs the items of one group into the asset store"
    else
        test_failed "install --group - installs the items of one group into the asset store" "Output: $OUTPUT"
    fi

    if grep -q '"source": *"finance-pack"' "$PACK_DIR/assets/lock.json" 2>/dev/null; then
        test_passed "install --group - the lock records the pack that the item came from"
    else
        test_failed "install --group - the lock records the pack that the item came from" "$(cat "$PACK_DIR/assets/lock.json" 2>&1)"
    fi
    kill "$PACK_PID" 2>/dev/null
fi

# ── Sellers: kdeps store seller and kdeps publish, with no marketplace ────────────
run_seller() {
    HOME="$LICENSE_HOME" USERPROFILE="$LICENSE_HOME" KDEPS_SELLER_TOKEN="" \
        KDEPS_MARKET_URL="http://127.0.0.1:9" "$KDEPS_BIN" "$@" 2>&1
}

OUTPUT=$(run_seller store seller --help)
if output_grep_fixed "Sign in as a seller" "$OUTPUT" && output_grep_fixed "payouts" "$OUTPUT"; then
    test_passed "seller --help - names login and payouts"
else
    test_failed "seller --help - names login and payouts" "Output: $OUTPUT"
fi

OUTPUT=$(run_seller store seller)
if [ $? -ne 0 ] && output_grep_fixed "kdeps store seller login" "$OUTPUT"; then
    test_passed "seller - with no sign-in, says to use kdeps store seller login"
else
    test_failed "seller - with no sign-in, says to use kdeps store seller login" "Output: $OUTPUT"
fi

OUTPUT=$(run_seller store seller payouts)
if [ $? -ne 0 ] && output_grep_fixed "kdeps store seller login" "$OUTPUT"; then
    test_passed "seller payouts - needs a sign-in"
else
    test_failed "seller payouts - needs a sign-in" "Output: $OUTPUT"
fi

OUTPUT=$(run_seller store seller logout)
if [ $? -eq 0 ] && output_grep_fixed "You were not signed in as a seller" "$OUTPUT"; then
    test_passed "seller logout - says that nobody was signed in"
else
    test_failed "seller logout - says that nobody was signed in" "Output: $OUTPUT"
fi

OUTPUT=$(run_seller store seller login)
if [ $? -ne 0 ] && output_grep_fixed "reach the marketplace" "$OUTPUT"; then
    test_passed "seller login - fails when the marketplace is not reachable"
else
    test_failed "seller login - fails when the marketplace is not reachable" "Output: $OUTPUT"
fi

PUB_DIR=$(mktemp -d)
printf 'name: invoice-bot\nversion: 1.0.0\ntype: workflow\ndescription: Reads invoices\n' > "$PUB_DIR/kdeps.pkg.yaml"
printf 'apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: invoice-bot\n' > "$PUB_DIR/workflow.yaml"
(cd "$PUB_DIR" && tar -czf invoice-bot-1.0.0.kdeps kdeps.pkg.yaml workflow.yaml)
PUB_FILE="$PUB_DIR/invoice-bot-1.0.0.kdeps"

OUTPUT=$(run_seller publish "$PUB_FILE")
if [ $? -ne 0 ] && output_grep_fixed "add a price: --monthly PRICE or --one-time PRICE" "$OUTPUT"; then
    test_passed "publish - needs a price"
else
    test_failed "publish - needs a price" "Output: $OUTPUT"
fi

OUTPUT=$(run_seller publish "$PUB_FILE" --monthly 15 --one-time 49)
if [ $? -ne 0 ] && output_grep_fixed "give one price" "$OUTPUT"; then
    test_passed "publish - refuses --monthly with --one-time"
else
    test_failed "publish - refuses --monthly with --one-time" "Output: $OUTPUT"
fi

OUTPUT=$(run_seller publish "$PUB_FILE" --one-time 2)
if [ $? -ne 0 ] && output_grep_fixed "the lowest price is 5 US dollars" "$OUTPUT"; then
    test_passed "publish - refuses a price under the lowest price"
else
    test_failed "publish - refuses a price under the lowest price" "Output: $OUTPUT"
fi

OUTPUT=$(run_seller publish "$PUB_FILE" --monthly 15)
if [ $? -ne 0 ] && output_grep_fixed "kdeps store seller login" "$OUTPUT"; then
    test_passed "publish - needs a seller sign-in"
else
    test_failed "publish - needs a seller sign-in" "Output: $OUTPUT"
fi

OUTPUT=$(HOME="$LICENSE_HOME" USERPROFILE="$LICENSE_HOME" KDEPS_SELLER_TOKEN="kdeps_seller_e2e" \
    KDEPS_MARKET_URL="http://127.0.0.1:9" "$KDEPS_BIN" publish "$PUB_FILE" --monthly 15 --type workflow 2>&1)
if [ $? -ne 0 ] && output_grep_fixed "is not an asset pack type" "$OUTPUT"; then
    test_passed "publish --type - takes only an asset pack type"
else
    test_failed "publish --type - takes only an asset pack type" "Output: $OUTPUT"
fi

OUTPUT=$(HOME="$LICENSE_HOME" USERPROFILE="$LICENSE_HOME" KDEPS_SELLER_TOKEN="kdeps_seller_e2e" \
    KDEPS_MARKET_URL="http://127.0.0.1:9" "$KDEPS_BIN" publish "$PUB_FILE" --monthly 5 --group ledger 2>&1)
if [ $? -ne 0 ] && output_grep_fixed "give --name and --version" "$OUTPUT"; then
    test_passed "publish --group - needs --name and --version"
else
    test_failed "publish --group - needs --name and --version" "Output: $OUTPUT"
fi

OUTPUT=$(HOME="$LICENSE_HOME" USERPROFILE="$LICENSE_HOME" KDEPS_SELLER_TOKEN="kdeps_seller_e2e" \
    KDEPS_MARKET_URL="http://127.0.0.1:9" "$KDEPS_BIN" publish "$PUB_FILE" --monthly 15 --name invoice-pro --version 2.0.0 2>&1)
if [ $? -ne 0 ] && output_grep_fixed "Uploading invoice-pro 2.0.0" "$OUTPUT" && output_grep_fixed "reach the marketplace" "$OUTPUT"; then
    test_passed "publish --name --version - reads the archive and starts the upload"
else
    test_failed "publish --name --version - reads the archive and starts the upload" "Output: $OUTPUT"
fi
rm -rf "$PUB_DIR"

echo ""
echo "login, logout, license and buy E2E tests complete."
