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

# E2E: a project that several people share: what it needs is easy to see, and
# its files can be checked where there are no keys.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=common.sh
source "$SCRIPT_DIR/common.sh"

echo "Testing a shared project"

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

mkdir -p "$TMP/shop/resources"
cat >"$TMP/shop/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: shop
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    routes:
      - path: /api/where
        methods: [GET]
evals:
  - name: with a value
    env: {TEAM_STOCK_URL: "http://stock.test"}
    request: {path: /api/where}
    assert:
      status: 200
      body: {contains: "http://stock.test/items"}
  - name: without a value
    request: {path: /api/where}
    assert:
      status: 200
      body: {contains: "http://"}
YAML
cat >"$TMP/shop/resources/answer.yaml" <<'YAML'
actionId: answer
name: Answer
apiResponse:
  success: true
  response:
    url: "{{ env('TEAM_STOCK_URL') }}/items"
YAML

# check NAME WANTED_EXIT_CODE WANTED_TEXT COMMAND... : run kdeps in the folder of the test
check() {
    local name="$1" want_rc="$2" want="$3" out rc
    shift 3
    out=$(cd "$TMP" && "$KDEPS_BIN" "$@" 2>&1)
    rc=$?
    if [ "$rc" -eq "$want_rc" ] && printf '%s' "$out" | grep -qF -- "$want"; then
        test_passed "team - $name"
    else
        test_failed "team - $name" "rc=$rc, wanted $want_rc and: $want. Output: $out"
    fi
}

check "validate names the variable" 1 "TEAM_STOCK_URL" validate shop
check "validate --skip-env checks only the files" 0 "warning: missing runtime configuration" validate --skip-env shop
check "env exports the variable" 0 "export TEAM_STOCK_URL=" env shop
check "env --example names the variable" 0 "TEAM_STOCK_URL=" env --example shop
check "a case sets its own variable" 0 "1 passed, 0 failed" test shop --run "with a value"
check "test names the variable that is not set" 1 "Not set here: TEAM_STOCK_URL" test shop

# A second .env file, for staging.
printf 'TEAM_STOCK_URL=http://local.test\n' >"$TMP/shop/.env"
printf 'TEAM_OTHER=1\n' >"$TMP/shop/.env.staging"
check "validate reads .env" 0 "Validation successful" validate shop
check "--env-file takes the place of .env" 1 "TEAM_STOCK_URL" validate shop --env-file shop/.env.staging
printf 'TEAM_STOCK_URL=http://staging.test\n' >"$TMP/shop/.env.staging"
check "--env-file gives the variable" 0 "Validation successful" validate shop --env-file shop/.env.staging
check "a missing --env-file stops the command" 1 "--env-file" validate shop --env-file shop/.env.prod
git -C "$TMP/shop" init -q
printf '.env\n' >"$TMP/shop/.gitignore"
check "verify finds .env.staging" 1 "add .env.staging to .gitignore" verify shop

# Several projects in one repository.
cp -r "$TMP/shop" "$TMP/shop2"
rm "$TMP/shop2/.env" "$TMP/shop2/.env.staging"
mkdir -p "$TMP/empty"
check "validate checks every project below a folder" 1 "shop2: missing runtime configuration" validate .
check "test runs every project below a folder" 1 "1 project(s) passed, 1 failed" test .
check "test takes several projects" 0 "2 project(s) passed, 0 failed" test shop shop2 --run "with a value" --junit "$TMP/results.xml"
if [ "$(grep -c '<testsuite ' "$TMP/results.xml")" -eq 2 ]; then
    test_passed "team - one JUnit file for all projects"
else
    test_failed "team - one JUnit file for all projects" "$(cat "$TMP/results.xml" 2>&1)"
fi
check "a folder with no project" 1 "found in empty" validate empty
printf '<<<<<<< HEAD\nname: A\n=======\nname: B\n>>>>>>> feature\n' >>"$TMP/shop2/resources/answer.yaml"
check "a merge conflict" 1 "git left both sides of a merge conflict here" validate shop2

# The commands of the CI file pass for a new project, with no key and no .env.
mkdir -p "$TMP/repo"
git -C "$TMP/repo" init -q
(cd "$TMP/repo" && "$KDEPS_BIN" new fresh >/dev/null 2>&1)
check "export ci writes the file" 0 "kdeps test repo" export ci repo
if grep -qF "run: kdeps test ." "$TMP/repo/.github/workflows/kdeps.yml"; then
    test_passed "team - the CI file is in the top folder of the repository"
else
    test_failed "team - the CI file is in the top folder of the repository" "$(ls -a "$TMP/repo")"
fi
check "the CI check passes for a new project" 0 "Validation successful" validate --skip-env repo
check "the CI tests pass for a new project" 0 "1 project(s) passed, 0 failed" test repo
