#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http:#www.apache.org/licenses/LICENSE-2.0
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

# E2E test for agents in languages other than English: search and recall find
# words of every script.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing other languages..."

TEST_DIR=$(mktemp -d)
trap 'rm -rf "$TEST_DIR"' EXIT
NATIVE_DIR=$(to_native_path "$TEST_DIR")

# contains NAME TEXT: the output of the run has TEXT.
contains() {
    if grep -qF -- "$2" <<< "$OUTPUT"; then
        test_passed "Languages - $1"
    else
        test_failed "Languages - $1" "no '$2' in: $OUTPUT"
    fi
}

mkdir -p "$TEST_DIR/docs" "$TEST_DIR/search"
echo '返品は購入後三十日以内に受け付けます。' > "$TEST_DIR/docs/returns-ja.md"
echo 'Возврат товара возможен.' > "$TEST_DIR/docs/returns-ru.md"
cat > "$TEST_DIR/search/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: language-search
  version: "1.0.0"
  targetActionId: result
deploy:
  input:
    sources: [file]
resources:
  - actionId: find
    component:
      name: search_local
      with:
        path: "$NATIVE_DIR/docs"
        query: "{{ input('fileContent') }}"
        index: true
        indexDBPath: "$NATIVE_DIR/index.db"
  - actionId: result
    flow:
      requires: [find]
    apiResponse:
      success: true
      response:
        names: "{{ map(output('find').results, .name) }}"
EOF

# search QUESTION: run the workflow with QUESTION from a file.
search() {
    printf '%s' "$1" > "$TEST_DIR/question.txt"
    OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/search" --file "$TEST_DIR/question.txt" 2>&1)
}
search '返品はできますか'
contains "indexed search finds Japanese" "returns-ja.md"
search 'ВОЗВРАТ'
contains "indexed search finds Russian" "returns-ru.md"
echo 'Remboursement: congés payés' > "$TEST_DIR/docs/conges-fr.md"
search 'conges'
contains "indexed search finds a new file, without accents" "conges-fr.md"

VAULT_HOME="$TEST_DIR/home"
mkdir -p "$VAULT_HOME"
OUTPUT=$(HOME="$VAULT_HOME" USERPROFILE="$(to_native_path "$VAULT_HOME")" bash -c '
    "$1" knowledge init && "$1" knowledge add "Refunds" "返品は購入後三十日以内に受け付けます。" &&
    "$1" knowledge recall "$2"' _ "$KDEPS_BIN" '返品はできますか' 2>&1)
contains "knowledge recall finds Japanese" "shared/Refunds.md"

rm -rf "$TEST_DIR"
trap - EXIT
