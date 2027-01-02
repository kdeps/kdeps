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

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing scaffolding commands..."

WORK_DIR=$(mktemp -d)
trap 'rm -rf "$WORK_DIR"' EXIT

cd "$WORK_DIR"

AGENT="scaffold-test-agent"

# --- kdeps new creates the project ---
NEW_OUT=$("$KDEPS_BIN" new "$AGENT" --template api-service 2>/dev/null)
if [ $? -eq 0 ]; then
    test_passed "kdeps new - exits 0"
else
    test_failed "kdeps new - exits 0" "command failed"
fi

# --- kdeps new prints the folder, the two commands and one line of pointers;
# --verbose adds the file list and the coding-agent lines ---
WANT_NEW="Created $AGENT/

Next steps:
  cd $AGENT
  kdeps run --dev

More: $AGENT/README.md (for a coding agent: $AGENT/AGENTS.md)"
if [ "$NEW_OUT" = "$WANT_NEW" ]; then
    test_passed "kdeps new - prints the folder, the two commands and where to read more"
else
    test_failed "kdeps new - prints the folder, the two commands and where to read more" "$NEW_OUT"
fi
NEW_OUT=$("$KDEPS_BIN" new verbose-agent --verbose 2>/dev/null)
if <<<"$NEW_OUT" grep -q "^  workflow.yaml$" && <<<"$NEW_OUT" grep -qF "npx skills add" \
    && <<<"$NEW_OUT" grep -qF "kdeps add http_request fetch --with url=https://example.com"; then
    test_passed "kdeps new --verbose - lists the files and says how to build on the project"
else
    test_failed "kdeps new --verbose - lists the files and says how to build on the project" "$NEW_OUT"
fi
rm -rf verbose-agent

AGENT_DIR="$WORK_DIR/$AGENT"
WF="$AGENT_DIR/workflow.yaml"
LLM_RES="$AGENT_DIR/resources/llm.yaml"
RESP_RES="$AGENT_DIR/resources/response.yaml"
README="$AGENT_DIR/README.md"

# --- file structure ---
if [ -d "$AGENT_DIR" ]; then
    test_passed "kdeps new - output directory created"
else
    test_failed "kdeps new - output directory created" "not found: $AGENT_DIR"
fi

if [ -f "$WF" ]; then
    test_passed "kdeps new - workflow.yaml created"
else
    test_failed "kdeps new - workflow.yaml created" "not found: $WF"
fi

if [ -d "$AGENT_DIR/resources" ]; then
    test_passed "kdeps new - resources/ directory created"
else
    test_failed "kdeps new - resources/ directory created" "not found: $AGENT_DIR/resources"
fi

if [ -f "$LLM_RES" ]; then
    test_passed "kdeps new - resources/llm.yaml created"
else
    test_failed "kdeps new - resources/llm.yaml created" "not found: $LLM_RES"
fi

if [ -f "$RESP_RES" ]; then
    test_passed "kdeps new - resources/response.yaml created"
else
    test_failed "kdeps new - resources/response.yaml created" "not found: $RESP_RES"
fi

if [ -f "$README" ]; then
    test_passed "kdeps new - README.md created"
else
    test_failed "kdeps new - README.md created" "not found: $README"
fi

# --- workflow.yaml schema ---
if grep -q "apiVersion: kdeps.io/v1" "$WF" 2>/dev/null; then
    test_passed "kdeps new - workflow.yaml uses apiVersion: kdeps.io/v1"
else
    test_failed "kdeps new - workflow.yaml uses apiVersion: kdeps.io/v1" "not found in $WF"
fi

if grep -q "kind: Workflow" "$WF" 2>/dev/null; then
    test_passed "kdeps new - workflow.yaml has kind: Workflow"
else
    test_failed "kdeps new - workflow.yaml has kind: Workflow" "not found in $WF"
fi

if grep -q "targetActionId: response" "$WF" 2>/dev/null; then
    test_passed "kdeps new - workflow.yaml has targetActionId: response"
else
    test_failed "kdeps new - workflow.yaml has targetActionId: response" "not found in $WF"
fi

if grep -q "portNum:" "$WF" 2>/dev/null; then
    test_passed "kdeps new - workflow.yaml has portNum"
else
    test_failed "kdeps new - workflow.yaml has portNum" "not found in $WF"
fi

# --- resources/llm.yaml schema ---
if grep -q "actionId: llm" "$LLM_RES" 2>/dev/null; then
    test_passed "kdeps new - llm.yaml has actionId: llm"
else
    test_failed "kdeps new - llm.yaml has actionId: llm" "not found in $LLM_RES"
fi

if grep -q "chat:" "$LLM_RES" 2>/dev/null; then
    test_passed "kdeps new - llm.yaml has chat: executor"
else
    test_failed "kdeps new - llm.yaml has chat: executor" "not found in $LLM_RES"
fi

if grep -q "get('q')" "$LLM_RES" 2>/dev/null; then
    test_passed "kdeps new - llm.yaml prompt uses get('q')"
else
    test_failed "kdeps new - llm.yaml prompt uses get('q')" "not found in $LLM_RES"
fi

if grep -q "validations:" "$LLM_RES" 2>/dev/null; then
    test_passed "kdeps new - llm.yaml has validations"
else
    test_failed "kdeps new - llm.yaml has validations" "not found in $LLM_RES"
fi

# --- resources/response.yaml schema ---
if grep -q "actionId: response" "$RESP_RES" 2>/dev/null; then
    test_passed "kdeps new - response.yaml has actionId: response"
else
    test_failed "kdeps new - response.yaml has actionId: response" "not found in $RESP_RES"
fi

if grep -q "requires:" "$RESP_RES" 2>/dev/null; then
    test_passed "kdeps new - response.yaml has requires:"
else
    test_failed "kdeps new - response.yaml has requires:" "not found in $RESP_RES"
fi

if grep -q "apiResponse:" "$RESP_RES" 2>/dev/null; then
    test_passed "kdeps new - response.yaml has apiResponse:"
else
    test_failed "kdeps new - response.yaml has apiResponse:" "not found in $RESP_RES"
fi

if grep -q "get('llm')" "$RESP_RES" 2>/dev/null; then
    test_passed "kdeps new - response.yaml references get('llm')"
else
    test_failed "kdeps new - response.yaml references get('llm')" "not found in $RESP_RES"
fi

# --- validate passes on the generated workflow ---
if "$KDEPS_BIN" validate "$WF" &>/dev/null; then
    test_passed "kdeps new - generated workflow.yaml passes validate"
else
    test_failed "kdeps new - generated workflow.yaml passes validate" "validation failed for $WF"
fi

# --- kdeps add writes a step, wires it into response, and the project validates ---
ADD_OUT=$(cd "$AGENT" && "$KDEPS_BIN" add http_request fetch 2>&1 </dev/null)
if <<<"$ADD_OUT" grep -q "Created resources/fetch.yaml (calls the http_request component)" \
    && grep -q "    - fetch" "$RESP_RES" \
    && grep -q 'url: ""  # required' "$AGENT/resources/fetch.yaml"; then
    test_passed "kdeps add - writes resources/fetch.yaml and adds it to response's requires"
else
    test_failed "kdeps add - writes resources/fetch.yaml and adds it to response's requires" "$ADD_OUT"
fi
if <<<"$ADD_OUT" grep -qF "or give it to the model, in the prompt of llm: {{ get('fetch').body }}"; then
    test_passed "kdeps add - says how the model reads the new step"
else
    test_failed "kdeps add - says how the model reads the new step" "$ADD_OUT"
fi
# The blank url: kdeps add writes fails validate, naming the file and the input.
BLANK_OUT=$("$KDEPS_BIN" validate "$WF" 2>&1)
if ! "$KDEPS_BIN" validate "$WF" &>/dev/null \
    && <<<"$BLANK_OUT" grep -q 'resources[^a-z]fetch.yaml:[0-9]*:[0-9]*: component "http_request" requires input "url" but it is empty'; then
    test_passed "kdeps add - validate fails on the blank url until it is set"
else
    test_failed "kdeps add - validate fails on the blank url until it is set" "$(echo "$BLANK_OUT" | tail -3)"
fi
sed -i.bak 's|url: ""|url: "https://example.com"|' "$AGENT/resources/fetch.yaml" && rm -f "$AGENT/resources/fetch.yaml.bak"
if "$KDEPS_BIN" validate "$WF" &>/dev/null; then
    test_passed "kdeps add - the project validates once url is set"
else
    test_failed "kdeps add - the project validates once url is set" "$("$KDEPS_BIN" validate "$WF" 2>&1 | tail -3)"
fi
# --with sets the input: the project validates with no edit, and a wrong
# input name is refused before a file is written.
ADD_OUT=$(cd "$AGENT" && "$KDEPS_BIN" add http_request page --with url=https://example.com --with method=GET 2>&1 </dev/null)
if grep -q '    url: "https://example.com"' "$AGENT/resources/page.yaml" \
    && grep -q '^    method: GET' "$AGENT/resources/page.yaml" \
    && ! <<<"$ADD_OUT" grep -q "fill in the required inputs" \
    && "$KDEPS_BIN" validate "$WF" &>/dev/null; then
    test_passed "kdeps add --with - sets the inputs, and the project validates with no edit"
else
    test_failed "kdeps add --with - sets the inputs, and the project validates with no edit" "$ADD_OUT"
fi
ADD_OUT=$(cd "$AGENT" && "$KDEPS_BIN" add http_request other --with ur=https://example.com 2>&1 </dev/null)
if [ $? -ne 0 ] && <<<"$ADD_OUT" grep -q 'has no input "ur" (did you mean "url"?)' \
    && [ ! -e "$AGENT/resources/other.yaml" ]; then
    test_passed "kdeps add --with - a wrong input name names the closest one and writes no file"
else
    test_failed "kdeps add --with - a wrong input name names the closest one and writes no file" "$ADD_OUT"
fi
ADD_OUT=$(cd "$AGENT" && "$KDEPS_BIN" add http_requst 2>&1)
if [ $? -ne 0 ] && <<<"$ADD_OUT" grep -q 'did you mean "http_request"'; then
    test_passed "kdeps add - a misspelled component names the closest one"
else
    test_failed "kdeps add - a misspelled component names the closest one" "$ADD_OUT"
fi

# --- kdeps add --before, kdeps rename and kdeps remove change a project that works ---
LLM_RES="$AGENT/resources/llm.yaml"
ADD_OUT=$(cd "$AGENT" && "$KDEPS_BIN" add http_request lookup --with url=https://example.com --before llm 2>&1 </dev/null)
if <<<"$ADD_OUT" grep -q "Added lookup to the requires: of llm (resources/llm.yaml)" \
    && grep -q "    - lookup" "$LLM_RES" && ! grep -q "lookup" "$RESP_RES" \
    && "$KDEPS_BIN" validate "$WF" &>/dev/null; then
    test_passed "kdeps add --before - the named step requires the new step, and the last step does not"
else
    test_failed "kdeps add --before - the named step requires the new step, and the last step does not" "$ADD_OUT"
fi
ADD_OUT=$(cd "$AGENT" && "$KDEPS_BIN" add http_request other --before lmm 2>&1 </dev/null)
if [ $? -ne 0 ] && <<<"$ADD_OUT" grep -q "did you mean llm?" && [ ! -e "$AGENT/resources/other.yaml" ]; then
    test_passed "kdeps add --before - a wrong step names the closest one and writes no file"
else
    test_failed "kdeps add --before - a wrong step names the closest one and writes no file" "$ADD_OUT"
fi
REN_OUT=$(cd "$AGENT" && "$KDEPS_BIN" rename lookup source 2>&1 </dev/null)
if <<<"$REN_OUT" grep -q "Renamed the step lookup to source in 2 files" \
    && grep -q "^actionId: source" "$AGENT/resources/source.yaml" && [ ! -e "$AGENT/resources/lookup.yaml" ] \
    && grep -q "    - source" "$LLM_RES" && "$KDEPS_BIN" validate "$WF" &>/dev/null; then
    test_passed "kdeps rename - the step has its new name in every file, and the project validates"
else
    test_failed "kdeps rename - the step has its new name in every file, and the project validates" "$REN_OUT"
fi
REN_OUT=$(cd "$AGENT" && "$KDEPS_BIN" rename llm answer 2>&1 </dev/null)
if grep -q "get('answer').message.content" "$RESP_RES" && grep -q "      answer: \"Hi there!\"" "$WF" \
    && grep -q "^actionId: answer" "$AGENT/resources/answer.yaml" && "$KDEPS_BIN" validate "$WF" &>/dev/null; then
    test_passed "kdeps rename - expressions and the mock of a test follow"
else
    test_failed "kdeps rename - expressions and the mock of a test follow" "$REN_OUT"
fi
(cd "$AGENT" && "$KDEPS_BIN" rename answer llm >/dev/null 2>&1 </dev/null)
REM_OUT=$(cd "$AGENT" && "$KDEPS_BIN" remove source 2>&1 </dev/null)
if <<<"$REM_OUT" grep -q "Removed the step source (resources/source.yaml)" \
    && <<<"$REM_OUT" grep -q "Took source out of the requires: in resources/llm.yaml" \
    && [ ! -e "$AGENT/resources/source.yaml" ] && ! grep -q -- "- source" "$LLM_RES" \
    && "$KDEPS_BIN" validate "$WF" &>/dev/null; then
    test_passed "kdeps remove - the file and the requires: entry go, and the project validates"
else
    test_failed "kdeps remove - the file and the requires: entry go, and the project validates" "$REM_OUT"
fi
rm -f "$AGENT/resources/source.yaml.bak"
REM_OUT=$(cd "$AGENT" && "$KDEPS_BIN" remove response 2>&1 </dev/null)
if [ $? -ne 0 ] && <<<"$REM_OUT" grep -q "response is the step that gives the answer" && [ -e "$RESP_RES" ]; then
    test_passed "kdeps remove - the step that gives the answer stays"
else
    test_failed "kdeps remove - the step that gives the answer stays" "$REM_OUT"
fi

# --- kdeps copy makes a second agent, and takes a step from another project ---
COPY="$(dirname "$AGENT")/copied-agent"
COPY_OUT=$("$KDEPS_BIN" copy "$AGENT" "$COPY" 2>&1 </dev/null)
if <<<"$COPY_OUT" grep -q "an agent of its own with the name copied-agent" \
    && grep -q 'name: "copied-agent"' "$COPY/workflow.yaml" \
    && [ "$(grep portNum "$COPY/workflow.yaml")" != "$(grep portNum "$WF")" ] \
    && "$KDEPS_BIN" test "$COPY" &>/dev/null; then
    test_passed "kdeps copy - the copy has its own name and port, and its tests pass"
else
    test_failed "kdeps copy - the copy has its own name and port, and its tests pass" "$COPY_OUT"
fi
(cd "$COPY" && "$KDEPS_BIN" add http_request facts --with url=https://example.com --before llm &>/dev/null </dev/null)
COPY_OUT=$(cd "$AGENT" && "$KDEPS_BIN" copy facts --from "../$(basename "$COPY")" 2>&1 </dev/null)
if grep -q "^actionId: facts" "$AGENT/resources/facts.yaml" && grep -q -- "- facts" "$RESP_RES" \
    && "$KDEPS_BIN" validate "$WF" &>/dev/null; then
    test_passed "kdeps copy --from - the step comes from the other project, and the project validates"
else
    test_failed "kdeps copy --from - the step comes from the other project, and the project validates" "$COPY_OUT"
fi
(cd "$AGENT" && "$KDEPS_BIN" remove facts &>/dev/null </dev/null)
rm -rf "$COPY" "$AGENT/resources/facts.yaml.bak"

# --- kdeps rename gives an agent another name, and its data comes along ---
RENAMES=$(mktemp -d)
FIRST="e2e-first-$$"; SECOND="e2e-second-$$"; THIRD="e2e-third-$$"   # kdeps keeps data by the name
mkdir -p "$RENAMES/$FIRST/resources"
cat > "$RENAMES/$FIRST/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: $FIRST
  version: "1.0.0"
  targetActionId: count
YAML
cat > "$RENAMES/$FIRST/resources/count.yaml" <<'YAML'
actionId: count
before:
  - set('runs', (get('runs', 'saved') || 0) + 1, 'saved')
apiResponse:
  response: "runs: {{ get('runs', 'saved') }}"
YAML
"$KDEPS_BIN" run "$RENAMES/$FIRST" &>/dev/null </dev/null
REN_OUT=$(cd "$RENAMES" && "$KDEPS_BIN" rename $FIRST $SECOND 2>&1 </dev/null)
REN_RUN=$("$KDEPS_BIN" run "$RENAMES/$SECOND" 2>&1 </dev/null)
if <<<"$REN_OUT" grep -q "Came along: saved values" && <<<"$REN_RUN" grep -q "runs: 2"; then
    test_passed "kdeps rename - an agent has its new name, and what it saved"
else
    test_failed "kdeps rename - an agent has its new name, and what it saved" "$REN_OUT $REN_RUN"
fi
sed -i.bak "s|name: $SECOND|name: $THIRD|" "$RENAMES/$SECOND/workflow.yaml"
REN_RUN=$("$KDEPS_BIN" run "$RENAMES/$SECOND" 2>&1 </dev/null)
REN_OUT=$(cd "$RENAMES/$SECOND" && "$KDEPS_BIN" rename --from $SECOND 2>&1 </dev/null)
REN_RUN2=$("$KDEPS_BIN" run "$RENAMES/$SECOND" 2>&1 </dev/null)
if <<<"$REN_RUN" grep -q "this agent was $SECOND before" && <<<"$REN_RUN2" grep -q "runs: 3"; then
    test_passed "kdeps rename --from - an agent that got a new name by hand gets its data back"
else
    test_failed "kdeps rename --from - an agent that got a new name by hand gets its data back" "$REN_RUN $REN_OUT $REN_RUN2"
fi
"$KDEPS_BIN" clean "values/$THIRD.json" --yes &>/dev/null </dev/null
rm -rf "$RENAMES" "$HOME"/.kdeps/projects/e2e-{first,second}-$$-* "$HOME"/.kdeps/before-rename-*/saved/"$THIRD.json"

# --- kdeps validate finds a wrong field on the reply of a chat step ---
cp "$RESP_RES" "$RESP_RES.keep"
sed -i.bak "s|get('llm').message.content|get('llm').message.contnt|" "$RESP_RES" && rm -f "$RESP_RES.bak"
FIELD_OUT=$("$KDEPS_BIN" validate "$WF" 2>&1)
if [ $? -ne 0 ] && <<<"$FIELD_OUT" grep -qF "has no field contnt; did you mean get('llm').message.content?"; then
    test_passed "kdeps validate - a wrong field on the reply of a chat step names the correct read"
else
    test_failed "kdeps validate - a wrong field on the reply of a chat step names the correct read" "$(echo "$FIELD_OUT" | tail -3)"
fi
mv "$RESP_RES.keep" "$RESP_RES"

# --- kdeps add http_request: a new step stops the run on an answer such as 404 ---
if grep -q "^    failOnError: true  # " "$AGENT/resources/fetch.yaml"; then
    test_passed "kdeps add http_request - the new step has failOnError: true"
else
    test_failed "kdeps add http_request - the new step has failOnError: true" "$(cat "$AGENT/resources/fetch.yaml")"
fi

# --- kdeps validate finds a wrong field on the result of http_request, and a read of a step that is gone ---
cp "$RESP_RES" "$RESP_RES.keep"
sed -i.bak "s|get('llm').model|get('fetch').boddy|" "$RESP_RES" && rm -f "$RESP_RES.bak"
FIELD_OUT=$("$KDEPS_BIN" validate "$WF" 2>&1)
if [ $? -ne 0 ] && echo "$FIELD_OUT" \
    | grep -qF "the output of the step fetch (http_request) has no field boddy; did you mean get('fetch').body?"; then
    test_passed "kdeps validate - a wrong field on the result of http_request names the field"
else
    test_failed "kdeps validate - a wrong field on the result of http_request names the field" "$(echo "$FIELD_OUT" | tail -3)"
fi
sed -i.bak "s|get('fetch').boddy|get('summarize').message.content|" "$RESP_RES" && rm -f "$RESP_RES.bak"
FIELD_OUT=$("$KDEPS_BIN" validate "$WF" 2>&1)
if [ $? -eq 0 ] && <<<"$FIELD_OUT" grep -qF "get('summarize'): the project has no step summarize (steps: "; then
    test_passed "kdeps validate - a read of a step that the project does not have gets a warning with the steps"
else
    test_failed "kdeps validate - a read of a step that the project does not have gets a warning with the steps" "$(echo "$FIELD_OUT" | tail -3)"
fi
mv "$RESP_RES.keep" "$RESP_RES"

# --- kdeps add python: request data goes in env:, and {{ }} inside the code warns ---
ADD_OUT=$(cd "$AGENT" && "$KDEPS_BIN" add python transform 2>&1 </dev/null)
if <<<"$ADD_OUT" grep -qF "pass request data in env: (Q: \"{{ get('q') }}\") and read os.environ['Q']"; then
    test_passed "kdeps add python - next steps say to pass request data in env:"
else
    test_failed "kdeps add python - next steps say to pass request data in env:" "$ADD_OUT"
fi
cat > "$AGENT/resources/transform.yaml" <<'PYEOF'
actionId: transform
name: Transform
component:
  name: python
  with:
    script: print('{{ get("q") }}')
PYEOF
WARN_OUT=$("$KDEPS_BIN" validate "$WF" 2>&1)
if <<<"$WARN_OUT" grep -q "warning: .*resources[^a-z]transform.yaml:[0-9]*:[0-9]*: script: (python component) puts request data into the code"; then
    test_passed "kdeps validate - warns when request data is pasted into a python script"
else
    test_failed "kdeps validate - warns when request data is pasted into a python script" "$(echo "$WARN_OUT" | tail -4)"
fi
cat > "$AGENT/resources/transform.yaml" <<'PYEOF'
actionId: transform
name: Transform
component:
  name: python
  with:
    script: import os; print(os.environ['Q'])
    env:
      Q: "{{ get('q') }}"
PYEOF
WARN_OUT=$("$KDEPS_BIN" validate "$WF" 2>&1)
if [ $? -eq 0 ] && ! <<<"$WARN_OUT" grep -q "puts request data"; then
    test_passed "kdeps validate - no warning once the script reads env:"
else
    test_failed "kdeps validate - no warning once the script reads env:" "$(echo "$WARN_OUT" | tail -4)"
fi

# --- a component written with kdeps new: kdeps add FOLDER copies it in and calls it ---
COMP_SRC=$(mktemp -d)
( cd "$COMP_SRC" && "$KDEPS_BIN" new asker --template component >/dev/null 2>&1 )
ADD_OUT=$(cd "$AGENT" && "$KDEPS_BIN" add "$COMP_SRC/asker" ask 2>&1 </dev/null)
sed -i.bak "s|question: \"\"|question: \"{{ get('q') }}\"|" "$AGENT/resources/ask.yaml" 2>/dev/null && rm -f "$AGENT/resources/ask.yaml.bak"
if <<<"$ADD_OUT" grep -q "to components/asker" && [ -f "$AGENT/components/asker/component.yaml" ] \
    && grep -q "name: asker" "$AGENT/resources/ask.yaml" && "$KDEPS_BIN" validate "$WF" &>/dev/null; then
    test_passed "kdeps add FOLDER - copies a component you wrote into components/ and calls it"
else
    test_failed "kdeps add FOLDER - copies a component you wrote into components/ and calls it" "$ADD_OUT $("$KDEPS_BIN" validate "$WF" 2>&1 | tail -3)"
fi
INSTALL_OUT=$("$KDEPS_BIN" install "$COMP_SRC/asker" 2>&1)
if <<<"$INSTALL_OUT" grep -q "is a component folder: to use it in a project, run kdeps add"; then
    test_passed "kdeps install FOLDER - points a component folder at kdeps add"
else
    test_failed "kdeps install FOLDER - points a component folder at kdeps add" "$INSTALL_OUT"
fi
rm -rf "$COMP_SRC"

# --- agency: kdeps add agent, and kdeps add in an agent wires its inline target ---
AG_DIR=$(mktemp -d)
( cd "$AG_DIR" && "$KDEPS_BIN" new crew --template agency >/dev/null 2>&1 )
ROOT_OUT=$(cd "$AG_DIR/crew" && "$KDEPS_BIN" add chat ask 2>&1)
AGENT_OUT=$(cd "$AG_DIR/crew" && "$KDEPS_BIN" add agent writer 2>&1)
STEP_OUT=$(cd "$AG_DIR/crew" && "$KDEPS_BIN" add chat think --dir agents/example-agent 2>&1)
if <<<"$ROOT_OUT" grep -q "this folder is an agency" \
    && [ -f "$AG_DIR/crew/agents/writer/workflow.yaml" ] && grep -q "agents/writer" "$AG_DIR/crew/agency.yaml" \
    && <<<"$AGENT_OUT" grep -q "name: Ask writer" \
    && <<<"$STEP_OUT" grep -q "Added think to the requires: of response (workflow.yaml)" \
    && grep -q "requires: \[askHelper, think\]" "$AG_DIR/crew/agents/example-agent/workflow.yaml" \
    && "$KDEPS_BIN" validate "$AG_DIR/crew/agency.yaml" &>/dev/null; then
    test_passed "kdeps add agent / kdeps add --dir agents/NAME - the agency grows and validates"
else
    test_failed "kdeps add agent / kdeps add --dir agents/NAME - the agency grows and validates" \
        "$ROOT_OUT | $AGENT_OUT | $STEP_OUT | $("$KDEPS_BIN" validate "$AG_DIR/crew/agency.yaml" 2>&1 | tail -3)"
fi
rm -rf "$AG_DIR"

# --- every template generates a project that validates ---
TPL_DIR=$(mktemp -d)
for tpl in api-service sql-agent agency assistant email-bot github-bot telegram-bot whatsapp-bot component; do
    if ( cd "$TPL_DIR" && "$KDEPS_BIN" new "tpl-$tpl" --template "$tpl" >/dev/null 2>&1 ) \
        && TELEGRAM_BOT_TOKEN=x GITHUB_TOKEN=x GITHUB_REPOSITORY=ann/shop EMAIL_ADDRESS=me@example.com EMAIL_PASSWORD=x WHATSAPP_ACCESS_TOKEN=x WHATSAPP_PHONE_NUMBER_ID=1 WHATSAPP_VERIFY_TOKEN=x WHATSAPP_APP_SECRET=x \
            "$KDEPS_BIN" validate "$TPL_DIR/tpl-$tpl" >/dev/null 2>&1; then
        if [ -f "$TPL_DIR/tpl-$tpl/AGENTS.md" ]; then
            test_passed "kdeps new --template $tpl - generated project validates and has AGENTS.md"
        else
            test_failed "kdeps new --template $tpl - generated project has AGENTS.md" "no AGENTS.md"
        fi
    else
        test_failed "kdeps new --template $tpl - generated project validates" \
            "$("$KDEPS_BIN" validate "$TPL_DIR/tpl-$tpl" 2>&1 | grep -m1 error)"
    fi
done
rm -rf "$TPL_DIR"

# --- --force makes a new project and keeps the old folder ---
echo mine > "$AGENT/mine.txt"
if "$KDEPS_BIN" new "$AGENT" --force >/dev/null 2>&1 && [ -f "$AGENT/workflow.yaml" ] \
    && [ ! -e "$AGENT/mine.txt" ] && [ -f "$AGENT.bak/mine.txt" ]; then
    test_passed "kdeps new --force - new project, and the old folder is NAME.bak"
else
    test_failed "kdeps new --force - new project, and the old folder is NAME.bak" "$(ls -d "$AGENT"* 2>&1)"
fi
rm -rf "$AGENT.bak"

# --- fails without --force on existing directory ---
if ! "$KDEPS_BIN" new "$AGENT" 2>/dev/null; then
    test_passed "kdeps new - fails without --force on existing directory"
else
    test_failed "kdeps new - fails without --force on existing directory" "should have exited non-zero"
fi

# --- a template that is not a project scaffold fails before it writes ---
for tpl in knowledge resources no-such-template; do
    out=$("$KDEPS_BIN" new "scaffold-$tpl" --template "$tpl" 2>&1)
    if [ $? -ne 0 ] && <<<"$out" grep -q "unknown template \"$tpl\": use one of agency, api-service" \
        && [ ! -e "scaffold-$tpl" ]; then
        test_passed "kdeps new --template $tpl - unknown template, nothing written"
    else
        test_failed "kdeps new --template $tpl - unknown template, nothing written" "$out"
    fi
done

echo ""
