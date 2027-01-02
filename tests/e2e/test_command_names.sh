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

# E2E tests for the names of commands: the new names do the work, and an old
# name fails with the new name.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the command names..."

NAMES_DIR=$(mktemp -d)
trap 'rm -rf "$NAMES_DIR"' EXIT
export KDEPS_ASSETS_SRC="${KDEPS_ASSETS_SRC:-$(cd "$SCRIPT_DIR/../.." && pwd)/assets}"

# names_run ARGS runs kdeps in the project, with a home of its own.
names_run() {
    (cd "$NAMES_DIR/shop" && HOME="$NAMES_DIR/home" USERPROFILE="$NAMES_DIR/home" \
        KDEPS_MARKET_URL="http://127.0.0.1:9" KDEPS_EDITOR=echo "$KDEPS_BIN" "$@" 2>&1 </dev/null)
}

# names_expect TITLE EXIT TEXT ARGS checks the exit code and the text.
names_expect() {
    local title="$1" want="$2" text="$3" output code
    shift 3
    output=$(names_run "$@")
    code=$?
    if [ "$code" -eq "$want" ] && output_grep_fixed "$text" "$output"; then
        test_passed "$title"
    else
        test_failed "$title" "exit $code. Output: $output"
    fi
}

mkdir -p "$NAMES_DIR/home"
(cd "$NAMES_DIR" && HOME="$NAMES_DIR/home" USERPROFILE="$NAMES_DIR/home" "$KDEPS_BIN" new shop >/dev/null 2>&1 </dev/null)

names_expect "build --to package writes the package" 0 "shop-1.0.0.kdeps" build --to package -o dist
# An everyday word that is no name leads to the command that helps.
names_expect "an everyday word is no command, and names the steps" 1 "Steps for email: email_send, email_read" email
names_expect "kdeps model with a family names its models" 1 "Local models: llama3" model llama
names_expect "kdeps edit opens the workflow" 0 "workflow.yaml" edit
names_expect "kdeps edit STEP opens the file of the step" 0 "resources/llm.yaml" edit llm
names_expect "kdeps edit with a wrong step names the nearest" 1 "did you mean llm?" edit lmm

names_expect "bundle package fails with build --to package" 1 "kdeps bundle package is now kdeps build --to package" bundle package --output dist2
if [ ! -e "$NAMES_DIR/shop/dist2" ]; then
    test_passed "an old name does nothing"
else
    test_failed "an old name does nothing" "bundle package wrote dist2"
fi
names_expect "build --to k8s prints the files" 0 "kind: Service" build --to k8s
names_expect "a command with no argument shows an example" 1 "  kdeps add http_request fetch" add
names_expect "a command names an argument that it does not use" 1 "kdeps doctor does not use \"b\"" doctor a b
names_expect "a wrong target is named" 1 "did you mean \"docker\"?" build --to dockre
names_expect "a flag of another target is an error" 1 "--gpu does nothing with --to package" build --to package --gpu cuda
names_expect "model-server engines lists the engines" 0 "llama-server" model-server engines
names_expect "llm list fails with model-server engines" 1 "kdeps llm list is now kdeps model-server engines" llm list
names_expect "exec fails with run, flags and all" 1 "kdeps exec is now kdeps run" exec helper --dev
names_expect "an old group lists the new names" 1 "kdeps bundle export k8s      kdeps build --to k8s" bundle
names_expect "--upgrade fails with upgrade --self" 1 "kdeps --upgrade is now kdeps upgrade --self" --upgrade
names_expect "model --list lists the models" 0 "qwen" model --list
names_expect "store license needs a key" 1 "kdeps store activate" store license
names_expect "publish prints a free formula" 0 "name: invoice-bot" publish --no-fetch acme/invoice-bot@v1.2.0
names_expect "create fails with publish" 1 "kdeps create is now kdeps publish" create --no-fetch acme/invoice-bot@v1.2.0
names_expect "upgrade refuses --self with a name" 1 "give no package names" upgrade --self shop
names_expect "run --help has headings for its flags" 0 "Run one task, then stop:" run --help
names_expect "help run is short and names the full help" 0 "All flags and examples: kdeps run --help" help run
names_expect "run -h is the same short help" 0 "All flags and examples: kdeps run --help" run -h

mkdir -p "$NAMES_DIR/home/.kdeps/agents"
cp -R "$NAMES_DIR/shop" "$NAMES_DIR/home/.kdeps/agents/helper"
names_expect "run NAME finds an installed agent" 0 "agents" run helper --plan
names_expect "run names a close agent" 1 "did you mean \"helper\"?" run helpre
