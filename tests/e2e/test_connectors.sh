#!/usr/bin/env bash
# E2E: the connector components (GitHub, Slack, Notion, Airtable, Stripe, Jira). No network: the runs have
# no token, so each call stops before it reaches the service.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the connectors..."

GH_DIR=$(mktemp -d)
mkdir -p "$GH_DIR/home" "$GH_DIR/proj/resources"

cat > "$GH_DIR/proj/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: github-connector-e2e
  version: "1.0.0"
  targetActionId: response
YAML
cat > "$GH_DIR/proj/resources/issues.yaml" <<'YAML'
actionId: issues
name: Open issues
component:
  name: github_get
  with:
    path: repos/kdeps/kdeps/issues?state=open
YAML
cat > "$GH_DIR/proj/resources/comment.yaml" <<'YAML'
actionId: comment
name: Comment
flow:
  requires: [issues]
component:
  name: github_post
  with:
    path: repos/kdeps/kdeps/issues/1/comments
    body:
      body: "seen by kdeps"
YAML
cat > "$GH_DIR/proj/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [comment]
apiResponse:
  success: true
  response:
    issues: "{{ output('issues') }}"
YAML

# validate_with DIR VAR=value...: kdeps validate in DIR with only these values set.
validate_with() {
    local d=$1
    shift
    (cd "$GH_DIR/$d" && env HOME="$GH_DIR/home" USERPROFILE="$(to_native_path "$GH_DIR/home")" \
        KDEPS_VAULT_PASSWORD="" "$@" "$KDEPS_BIN" validate workflow.yaml 2>&1)
}

ghrun() {
    (cd "$GH_DIR/proj" && HOME="$GH_DIR/home" USERPROFILE="$(to_native_path "$GH_DIR/home")" \
        GITHUB_TOKEN="" GH_TOKEN="" KDEPS_VAULT_PASSWORD="" "$KDEPS_BIN" "$@")
}

OUT=$(ghrun validate workflow.yaml 2>&1)
if [ $? -ne 0 ] && output_grep "missing runtime configuration" "$OUT" && output_grep "GITHUB_TOKEN" "$OUT"; then
    test_passed "github connector - validate without credentials fails and names GITHUB_TOKEN"
else
    test_failed "github connector - validate without credentials" "$OUT"
fi
OUT=$(validate_with proj GITHUB_TOKEN=t)
if [ $? -eq 0 ]; then
    test_passed "github connector - a workflow with github_get and github_post validates when the credentials are set"
else
    test_failed "github connector - validate" "$OUT"
fi

OUT=$(ghrun run workflow.yaml </dev/null 2>&1)
if output_grep "GITHUB_TOKEN=.*# github_get, or set GH_TOKEN or the vault secret github_token" "$OUT"; then
    test_passed "github connector - no token names GITHUB_TOKEN, GH_TOKEN and the vault secret"
else
    test_failed "github connector - no token" "$OUT"
fi

mkdir -p "$GH_DIR/slack/resources"
cp "$GH_DIR/proj/workflow.yaml" "$GH_DIR/slack/workflow.yaml"
cat > "$GH_DIR/slack/resources/history.yaml" <<'YAML'
actionId: history
name: Channel history
component:
  name: slack_get
  with:
    path: conversations.history?channel=C0123&limit=5
YAML
cat > "$GH_DIR/slack/resources/notify.yaml" <<'YAML'
actionId: notify
name: Notify
flow:
  requires: [history]
component:
  name: slack_post
  with:
    path: chat.postMessage
    body:
      channel: C0123
      text: "seen by kdeps"
YAML
cat > "$GH_DIR/slack/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [notify]
apiResponse:
  success: true
  response:
    sent: "{{ output('notify') }}"
YAML

slackrun() {
    (cd "$GH_DIR/slack" && HOME="$GH_DIR/home" USERPROFILE="$(to_native_path "$GH_DIR/home")" \
        SLACK_BOT_TOKEN="" SLACK_TOKEN="" KDEPS_VAULT_PASSWORD="" "$KDEPS_BIN" "$@")
}

OUT=$(slackrun validate workflow.yaml 2>&1)
if [ $? -ne 0 ] && output_grep "missing runtime configuration" "$OUT" && output_grep "SLACK_BOT_TOKEN" "$OUT"; then
    test_passed "slack connector - validate without credentials fails and names SLACK_BOT_TOKEN"
else
    test_failed "slack connector - validate without credentials" "$OUT"
fi
OUT=$(validate_with slack SLACK_BOT_TOKEN=t)
if [ $? -eq 0 ]; then
    test_passed "slack connector - a workflow with slack_get and slack_post validates when the credentials are set"
else
    test_failed "slack connector - validate" "$OUT"
fi

OUT=$(slackrun run workflow.yaml </dev/null 2>&1)
if output_grep "SLACK_BOT_TOKEN=.*# slack_get, or set SLACK_TOKEN or the vault secret slack_token" "$OUT"; then
    test_passed "slack connector - no token names SLACK_BOT_TOKEN, SLACK_TOKEN and the vault secret"
else
    test_failed "slack connector - no token" "$OUT"
fi

mkdir -p "$GH_DIR/notion/resources"
cp "$GH_DIR/proj/workflow.yaml" "$GH_DIR/notion/workflow.yaml"
cat > "$GH_DIR/notion/resources/find.yaml" <<'YAML'
actionId: find
name: Search
component:
  name: notion_post
  with:
    path: search
    body:
      query: roadmap
YAML
cat > "$GH_DIR/notion/resources/page.yaml" <<'YAML'
actionId: page
name: Read the page
flow:
  requires: [find]
component:
  name: notion_get
  with:
    path: pages/PAGE_ID
YAML
cat > "$GH_DIR/notion/resources/archive.yaml" <<'YAML'
actionId: archive
name: Archive the page
flow:
  requires: [page]
component:
  name: notion_patch
  with:
    path: pages/PAGE_ID
    body:
      archived: true
YAML
cat > "$GH_DIR/notion/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [archive]
apiResponse:
  success: true
  response:
    page: "{{ output('archive') }}"
YAML

notionrun() {
    (cd "$GH_DIR/notion" && HOME="$GH_DIR/home" USERPROFILE="$(to_native_path "$GH_DIR/home")" \
        NOTION_TOKEN="" NOTION_API_KEY="" KDEPS_VAULT_PASSWORD="" "$KDEPS_BIN" "$@")
}

OUT=$(notionrun validate workflow.yaml 2>&1)
if [ $? -ne 0 ] && output_grep "missing runtime configuration" "$OUT" && output_grep "NOTION_TOKEN" "$OUT"; then
    test_passed "notion connector - validate without credentials fails and names NOTION_TOKEN"
else
    test_failed "notion connector - validate without credentials" "$OUT"
fi
OUT=$(validate_with notion NOTION_TOKEN=t)
if [ $? -eq 0 ]; then
    test_passed "notion connector - a workflow with notion_post, notion_get and notion_patch validates when the credentials are set"
else
    test_failed "notion connector - validate" "$OUT"
fi

OUT=$(notionrun run workflow.yaml </dev/null 2>&1)
if output_grep "NOTION_TOKEN=.*# notion_post, or set NOTION_API_KEY or the vault secret notion_token" "$OUT"; then
    test_passed "notion connector - no token names NOTION_TOKEN, NOTION_API_KEY and the vault secret"
else
    test_failed "notion connector - no token" "$OUT"
fi

mkdir -p "$GH_DIR/batch/resources"
cp "$GH_DIR/proj/workflow.yaml" "$GH_DIR/batch/workflow.yaml"
cat > "$GH_DIR/batch/resources/rows.yaml" <<'YAML'
actionId: rows
name: Airtable rows
component:
  name: airtable_get
  with:
    path: appX/Tasks?maxRecords=5
YAML
cat > "$GH_DIR/batch/resources/customer.yaml" <<'YAML'
actionId: customer
name: Stripe customer
flow:
  requires: [rows]
component:
  name: stripe_post
  with:
    path: customers
    body:
      email: a@example.com
      metadata:
        plan: pro
YAML
cat > "$GH_DIR/batch/resources/issue.yaml" <<'YAML'
actionId: issue
name: Jira issue
flow:
  requires: [customer]
component:
  name: jira_put
  with:
    path: issue/KEY-1
    body:
      fields:
        summary: Updated by kdeps
YAML
cat > "$GH_DIR/batch/resources/response.yaml" <<'YAML'
actionId: response
name: Response
flow:
  requires: [issue]
apiResponse:
  success: true
  response:
    rows: "{{ output('rows') }}"
YAML

batchrun() {
    (cd "$GH_DIR/batch" && HOME="$GH_DIR/home" USERPROFILE="$(to_native_path "$GH_DIR/home")" \
        AIRTABLE_TOKEN="" AIRTABLE_API_KEY="" STRIPE_SECRET_KEY="" STRIPE_API_KEY="" \
        JIRA_URL="" JIRA_EMAIL="" JIRA_API_TOKEN="" KDEPS_VAULT_PASSWORD="" "$KDEPS_BIN" "$@")
}

OUT=$(batchrun validate workflow.yaml 2>&1)
if [ $? -ne 0 ] && output_grep "missing runtime configuration" "$OUT" && output_grep "STRIPE_SECRET_KEY" "$OUT"; then
    test_passed "airtable, stripe and jira connectors - validate without credentials fails and names STRIPE_SECRET_KEY"
else
    test_failed "airtable, stripe and jira connectors - validate without credentials" "$OUT"
fi
OUT=$(validate_with batch AIRTABLE_TOKEN=t STRIPE_SECRET_KEY=t JIRA_URL=https://example.atlassian.net JIRA_EMAIL=a@example.com JIRA_API_TOKEN=t)
if [ $? -eq 0 ]; then
    test_passed "airtable, stripe and jira connectors - a workflow with all three validates when the credentials are set"
else
    test_failed "airtable, stripe and jira connectors - validate" "$OUT"
fi

OUT=$(batchrun run workflow.yaml </dev/null 2>&1)
if output_grep "AIRTABLE_TOKEN=.*# airtable_get, or set AIRTABLE_API_KEY or the vault secret airtable_token" "$OUT"; then
    test_passed "airtable connector - no token names AIRTABLE_TOKEN, AIRTABLE_API_KEY and the vault secret"
else
    test_failed "airtable connector - no token" "$OUT"
fi

# A connector of the project's own: kdeps add connector writes it, validate
# checks it, a step gets the parsed answer, and docker-compose.yml passes its
# token.
OWN="$GH_DIR/own"
mkdir -p "$OWN/resources"
cat > "$OWN/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: own
  version: "1.0.0"
  targetActionId: response
YAML
cat > "$OWN/resources/response.yaml" <<'YAML'
actionId: response
name: Response
apiResponse:
  success: true
  response: ok
YAML
own() {
    (cd "$OWN" && HOME="$GH_DIR/home" USERPROFILE="$(to_native_path "$GH_DIR/home")" KDEPS_VAULT_PASSWORD="" "$KDEPS_BIN" "$@")
}
OUT=$(CRM_TOKEN="" own add connector crm 2>&1)
if [ -f "$OWN/components/crm/tool.yaml" ] && [ -f "$OWN/resources/crm.yaml" ] && output_grep "set CRM_TOKEN or the vault secret crm_token" "$OUT"; then
    test_passed "own connector - kdeps add connector writes tool.yaml and a step, and names the token"
else
    test_failed "own connector - kdeps add connector" "$OUT"
fi
sed -i.bak 's/path: ""/path: contacts/' "$OWN/resources/crm.yaml" && rm -f "$OWN/resources/crm.yaml.bak"
OUT=$(CRM_TOKEN="" own build --to package . 2>&1)
if grep -q 'CRM_TOKEN=${CRM_TOKEN:?set CRM_TOKEN}' "$OWN/docker-compose.yml"; then
    test_passed "own connector - docker-compose.yml asks for its token"
else
    test_failed "own connector - docker-compose.yml" "$OUT $(cat "$OWN/docker-compose.yml" 2>/dev/null)"
fi
sed -i.bak 's/^http:/htp:/' "$OWN/components/crm/tool.yaml" && rm -f "$OWN/components/crm/tool.yaml.bak"
OUT=$(CRM_TOKEN=t own validate 2>&1)
if [ $? -ne 0 ] && output_grep "htp is not a key here; did you mean" "$OUT"; then
    test_passed "own connector - validate names a misspelled key"
else
    test_failed "own connector - validate names a misspelled key" "$OUT"
fi
rm -rf "$OWN/components/crm" "$OWN/resources/crm.yaml"
printf '%s\n' 'actionId: response' 'name: Response' 'apiResponse:' '  success: true' '  response: ok' > "$OWN/resources/response.yaml"

# kdeps add curl: a step from the curl command of an API, with the key in .env.
OUT=$(own add curl -X POST "https://api.acme.example/v1/contacts?notify=1" -H "Authorization: Bearer sk-e2e-123456" \
    -d '{"name":"Ann"}' 2>&1)
if grep -q "Bearer {{ env('ACME_TOKEN') }}" "$OWN/resources/contacts.yaml" && grep -q "name: Ann" "$OWN/resources/contacts.yaml" &&
    ! grep -q "sk-e2e" "$OWN/resources/contacts.yaml" && grep -q "^ACME_TOKEN=sk-e2e-123456" "$OWN/.env"; then
    test_passed "kdeps add curl - writes a step, and the key goes to .env"
else
    test_failed "kdeps add curl" "$OUT $(cat "$OWN/resources/contacts.yaml" 2>/dev/null)"
fi
cat > "$OWN/acme.yaml" <<'YAML'
openapi: 3.0.3
info: {title: Acme API, version: "1"}
servers: [{url: https://api.acme.example/v1}]
security: [{bearer: []}]
paths:
  /contacts/{id}:
    get:
      operationId: getContact
      summary: Get a contact
      parameters: [{name: id, in: path, required: true, schema: {type: integer}}]
components: {securitySchemes: {bearer: {type: http, scheme: bearer}}}
YAML
OUT=$(own add openapi acme.yaml 2>&1)
if output_grep "get_contact  GET" "$OUT"; then
    test_passed "kdeps add openapi - lists the calls of the file"
else
    test_failed "kdeps add openapi - list" "$OUT"
fi
OUT=$(own add openapi acme.yaml get_contact 2>&1)
sed -i.bak 's/id: 0/id: 7/' "$OWN/resources/acme_get_contact.yaml" && rm -f "$OWN/resources/acme_get_contact.yaml.bak"
VAL=$(own validate 2>&1)
if [ $? -eq 0 ] && ! output_grep "set ACME_TOKEN" "$OUT" && [ -f "$OWN/components/acme_get_contact/tool.yaml" ]; then
    test_passed "kdeps add openapi - the component and the step of a call validate, with the key that kdeps add curl saved"
else
    test_failed "kdeps add openapi - a call" "$OUT $VAL"
fi
rm -rf "$OWN/components/acme_get_contact" "$OWN/resources/acme_get_contact.yaml" "$OWN/resources/contacts.yaml" \
    "$OWN/acme.yaml" "$OWN/.env"
printf '%s\n' 'actionId: response' 'name: Response' 'flow: {requires: [adder]}' 'apiResponse:' '  success: true' \
    '  response: {sum: "{{ get('"'"'adder'"'"').sum }}"}' > "$OWN/resources/response.yaml"
mkdir -p "$OWN/components/adder"
cat > "$OWN/components/adder/tool.yaml" <<'YAML'
version: 1.0.0
description: Add two numbers
parameters:
  a: {type: number, required: true}
  b: {type: number, default: 5}
python:
  script: |
    import json, sys
    args = json.loads(sys.argv[1])
    print(json.dumps({"sum": args["a"] + args["b"]}))
YAML
printf 'actionId: adder\ncomponent:\n  name: adder\n  with: {a: 2}\n' > "$OWN/resources/adder.yaml"
OUT=$(own run . </dev/null 2>&1)
if output_grep '"sum": 7' "$OUT"; then
    test_passed "own connector - a python tool.yaml gives the step a parsed answer"
else
    test_failed "own connector - a python tool.yaml" "$OUT"
fi

# Email: with no account, validate names the variables; with one that kdeps
# knows no server for, the step says what to set.
rm -f "$OWN/resources/adder.yaml"
printf '%s\n' 'actionId: response' 'name: Mail' 'component:' '  name: email_send' \
    '  with: {to: a@example.com, subject: Hi, text: Hello}' > "$OWN/resources/response.yaml"
OUT=$(EMAIL_ADDRESS="" EMAIL_PASSWORD="" own validate 2>&1)
if [ $? -ne 0 ] && output_grep "EMAIL_ADDRESS=.*# .*, or set the vault secret email_address" "$OUT"; then
    test_passed "email_send - validate without an account names EMAIL_ADDRESS"
else
    test_failed "email_send - validate without an account" "$OUT"
fi
OUT=$(EMAIL_ADDRESS=me@example.com EMAIL_PASSWORD=x SMTP_HOST="" own run . </dev/null 2>&1)
if output_grep "set SMTP_HOST to the SMTP server of example.com" "$OUT"; then
    test_passed "email_send - an unknown mail provider names SMTP_HOST"
else
    test_failed "email_send - an unknown mail provider" "$OUT"
fi

rm -rf "$GH_DIR"
echo ""
