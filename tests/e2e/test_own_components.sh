#!/usr/bin/env bash
# E2E: a component of the project itself, in components/. No network.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the components of a project..."

OC_DIR=$(mktemp -d)
mkdir -p "$OC_DIR/home" "$OC_DIR/none"

# oc_kdeps DIR ARG...: kdeps in the project DIR, without installed components.
oc_kdeps() {
    local d=$1
    shift
    (cd "$OC_DIR/$d" && HOME="$OC_DIR/home" USERPROFILE="$(to_native_path "$OC_DIR/home")" \
        KDEPS_COMPONENT_DIR="$(to_native_path "$OC_DIR/none")" "$KDEPS_BIN" "$@" </dev/null 2>&1)
}

# oc_check NAME PATTERN OUTPUT
oc_check() {
    if output_grep "$2" "$3"; then
        test_passed "own components - $1"
    else
        test_failed "own components - $1" "want $2 in: $3"
    fi
}

# oc_project NAME WITH: a workflow that calls the component NAME once.
oc_project() {
    mkdir -p "$OC_DIR/$1/components/$1" "$OC_DIR/$1/resources"
    cat > "$OC_DIR/$1/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: $1-project, version: "1.0.0", targetActionId: response}
YAML
    cat > "$OC_DIR/$1/resources/call.yaml" <<YAML
actionId: call
name: Call
before:
  - "set('words', ['a', 'b'])"
component:
  name: $1
  with: $2
YAML
    cat > "$OC_DIR/$1/resources/response.yaml" <<YAML
actionId: response
name: Response
flow: {requires: [call]}
apiResponse: {success: true, response: {answer: "{{ output('call') }}"}}
YAML
}

oc_project counter "{tags: \"{{ get('words') }}\", limit: \"{{ get('nothing') }}\"}"
cat > "$OC_DIR/counter/components/counter/component.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Component
metadata: {name: counter, version: "1.0.0"}
interface:
  inputs:
    - {name: tags, type: array, required: true}
    - {name: limit, type: integer, default: 7}
  output: "{{ 'tags=' + string(len(input('tags'))) + ' limit=' + string(input('limit')) }}"
resources:
  - {actionId: count, name: Count, apiResponse: {success: true, response: ok}}
YAML
oc_check "a list stays a list, and an expression with no value uses the default" "tags=2 limit=7" \
    "$(oc_kdeps counter run workflow.yaml)"

oc_project again "{}"
cat > "$OC_DIR/again/components/again/component.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Component
metadata: {name: again, version: "1.0.0"}
resources:
  - {actionId: self, name: Self, component: {name: again}}
YAML
oc_check "a component that calls itself is an error, not a crash" "components call each other with no end" \
    "$(oc_kdeps again run workflow.yaml)"

oc_project find "{}"
cat > "$OC_DIR/find/components/find/component.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Component
metadata: {name: find, version: "1.0.0"}
resources:
  - {actionId: none, name: None, apiResponse: {success: false, statusCode: 404, response: {error: no such order}}}
YAML
oc_check "success: false fails the step that calls the component" "no such order" \
    "$(oc_kdeps find run workflow.yaml)"

oc_project outer "{}"
mkdir -p "$OC_DIR/outer/components/outer/components/inner" "$OC_DIR/outer/components/outer/data"
echo "rates-of-the-component" > "$OC_DIR/outer/components/outer/data/rates.txt"
cat > "$OC_DIR/outer/components/outer/component.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Component
metadata: {name: outer, version: "1.0.0"}
resources:
  - {actionId: shown, name: Shown, component: {name: inner, with: {text: "{{ file('data/rates.txt') }}"}}}
YAML
cat > "$OC_DIR/outer/components/outer/components/inner/component.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Component
metadata: {name: inner, version: "1.0.0"}
interface: {inputs: [{name: text, type: string, required: true}]}
resources:
  - {actionId: said, name: Said, apiResponse: {success: true, response: "inner said {{ input('text') }}"}}
YAML
oc_check "a component has its own files and components" "inner said rates-of-the-component" \
    "$(oc_kdeps outer run workflow.yaml)"

cat > "$OC_DIR/outer/components/outer/component.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Component
metadata: {name: outer, version: "1.0.0", targetActionId: missing}
interface: {inputs: [{name: who, type: string}]}
resources:
  - {actionId: shown, name: Shown, apiResponse: {success: true, response: "{{ input('whoo') }} {{ get('who') }}"}}
YAML
for OC_PATH in workflow.yaml components/outer; do
    OC_OUT=$(oc_kdeps outer validate "$OC_PATH")
    oc_check "validate $OC_PATH finds a misspelled input" "is no input of the component" "$OC_OUT"
    oc_check "validate $OC_PATH finds get() of an input" "does not read the input" "$OC_OUT"
    oc_check "validate $OC_PATH finds a wrong targetActionId" "names no resource of the component" "$OC_OUT"
done

rm -rf "$OC_DIR"
