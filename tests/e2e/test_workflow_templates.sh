#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
# Licensed under the Apache License, Version 2.0
#
# Templates in workflow files: {{ env.X }}, {% if %} and {% for %} next to
# kdeps expressions, values from .env, and errors with the line of the file.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing templates in workflow files..."

YT_DIR=$(mktemp -d)
YT_PID=""
yt_stop() {
    if [ -n "$YT_PID" ]; then
        kill "$YT_PID" 2>/dev/null || true
        wait "$YT_PID" 2>/dev/null || true
        YT_PID=""
    fi
}
yt_cleanup() {
    yt_stop
    rm -rf "$YT_DIR"
}
trap yt_cleanup EXIT

# yt_start PORT ARGS...: kdeps run in the background, with its output in run.log.
yt_start() {
    local port=$1
    shift
    timeout 60 "$KDEPS_BIN" run "$@" </dev/null >"$YT_DIR/run.log" 2>&1 &
    YT_PID=$!
    wait_for_kdeps_port "$port" 40
}

# yt_check NAME BODY TEXT: BODY has TEXT.
yt_check() {
    if [[ "$2" == *"$3"* ]]; then
        test_passed "workflow templates - $1"
    else
        test_failed "workflow templates - $1" "want: $3 got: $2"
    fi
}

mkdir -p "$YT_DIR/app/resources" "$YT_DIR/app/parts"
cd "$YT_DIR/app" || exit 1
cat >workflow.yaml <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: templated
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    portNum: {{ env.YT_PORT | default(16471) }}
    routes: [{path: /api, methods: [GET]}]
YAML
cat >parts/fixed.yaml <<'YAML'
    from_part: "{{ upper(get('q')) }}"
YAML
cat >resources/response.yaml <<'YAML'
{# a comment must not change the expressions of the file #}
actionId: response
before:
  - set('greeting_en', 'hello')
  - set('greeting_nl', 'hallo')
flow: {requires: [plain]}
apiResponse:
  response:
    upper: "{{ upper(get('q')) }}"
    call: "{{ env('YT_ABOUT') }}"
    plain: "{{ get('plain_value') }}"
    text: "{{ env.YT_ABOUT }}"
    literal: "a ${#b} and {% c"
{% if env.YT_EXTRA %}
    extra: true
{% endif %}
{% for lang in "en, nl" | split(",") %}
    {{ lang }}: "{{ get('greeting_' + lang) }}"
{% endfor %}
{% include "../parts/fixed.yaml" %}
YAML
# A file with no tag and no comment.
cat >resources/plain.yaml <<'YAML'
actionId: plain
before:
  - set('plain_value', '{{ env.YT_PORT }}')
YAML
# A value with quotes and a colon.
printf 'YT_PORT=16472\nYT_ABOUT=say "hi": now\n' >.env

if "$KDEPS_BIN" validate . </dev/null >"$YT_DIR/validate.log" 2>&1; then
    test_passed "workflow templates - kdeps validate"
else
    test_failed "workflow templates - kdeps validate" "$(tail -5 "$YT_DIR/validate.log")"
fi

# From another folder: the include is relative to the file.
cd "$YT_DIR" || exit 1
if yt_start 16472 app; then
    YT_BODY=$(curl -s "http://127.0.0.1:16472/api?q=bob")
    yt_check "a function of kdeps stays an expression" "$YT_BODY" '"upper":"BOB"'
    yt_check "env() stays an expression" "$YT_BODY" '"call":"say \"hi\": now"'
    yt_check "a value in a file with no tag" "$YT_BODY" '"plain":"16472"'
    yt_check "a value with quotes" "$YT_BODY" '"text":"say \"hi\": now"'
    yt_check "text that looks like a comment" "$YT_BODY" '"literal":"a ${#b} and {% c"'
    yt_check "a loop with an expression" "$YT_BODY" '"nl":"hallo"'
    yt_check "an included file" "$YT_BODY" '"from_part":"BOB"'
    if [[ "$YT_BODY" == *'"extra"'* ]]; then
        test_failed "workflow templates - a condition that is false" "$YT_BODY"
    else
        test_passed "workflow templates - a condition that is false"
    fi
else
    fail_server_startup "workflow templates - the port of .env" "$YT_DIR/run.log"
fi
yt_stop

# Errors name the line of the file.
cd "$YT_DIR/app" || exit 1
printf 'actionId: other\napiResponse:\n  response:\n    n: {{ get("n") }}\n' >resources/other.yaml
yt_check "an expression with no quotes" "$("$KDEPS_BIN" validate . </dev/null 2>&1)" \
    "other.yaml:4: failed to parse YAML: put quotes around {{ get(\"n\") }}, as in '{{ get(\"n\") }}'"
printf 'actionId: other\n{%% if env.X %%}\napiResponse:\n  response: {}\n' >resources/other.yaml
yt_check "a tag with no end" "$("$KDEPS_BIN" validate . </dev/null 2>&1)" "other.yaml:2: failed to preprocess resource Jinja2 template: {% if %} has no {% endif %}"

rm resources/other.yaml

# A variable that is not set, and has no default.
printf 'actionId: other\napiResponse:\n  response:\n    n: "{{ env.YT_TYPO }}"\n' >resources/other.yaml
yt_check "a variable that is not set" "$("$KDEPS_BIN" validate . </dev/null 2>&1)" \
    "other.yaml:4: {{ env.YT_TYPO }} is empty, because YT_TYPO is not set"
"$KDEPS_BIN" build --to package . </dev/null >"$YT_DIR/package.log" 2>&1
yt_check "docker-compose.yml asks for it" "$(cat docker-compose.yml)" "YT_TYPO=\${YT_TYPO:?set YT_TYPO}"
yt_check "kdeps publish --check reads the name" "$("$KDEPS_BIN" publish --check . </dev/null 2>&1)" "templated 1.0.0 (workflow)"

# .j2 files: a changed variable counts at the next start, and a package has no
# value of this computer.
rm resources/other.yaml
mv workflow.yaml workflow.yaml.j2
mkdir -p public
echo '<h1>{{ env.YT_TITLE }}</h1>' >public/index.html.j2
if YT_TITLE=one YT_PORT=16473 yt_start 16473 .; then
    yt_check "a page from a .j2 file" "$(cat public/index.html)" "<h1>one</h1>"
fi
yt_stop
if YT_TITLE=two YT_PORT=16474 yt_start 16474 .; then
    test_passed "workflow templates - workflow.yaml.j2 takes a new port"
    yt_check "a page is made again" "$(cat public/index.html)" "<h1>two</h1>"
else
    fail_server_startup "workflow templates - workflow.yaml.j2 takes a new port" "$YT_DIR/run.log"
fi
yt_stop
"$KDEPS_BIN" build --to package . </dev/null >"$YT_DIR/package.log" 2>&1
YT_FILES=$(tar tzf templated-1.0.0.kdeps 2>&1)
yt_check "a package has the template" "$YT_FILES" "public/index.html.j2"
if <<<"$YT_FILES" grep -q 'index.html$'; then
    test_failed "workflow templates - a package leaves out the rendered page" "$YT_FILES"
else
    test_passed "workflow templates - a package leaves out the rendered page"
fi

echo ""
