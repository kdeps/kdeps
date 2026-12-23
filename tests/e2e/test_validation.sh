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

# E2E tests for workflow validation

set -uo pipefail

# Source common functions
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing workflow validation..."

# Test validation helper
test_validate() {
    local workflow_path="$1"
    local test_name="$2"
    
    if [ ! -f "$workflow_path" ]; then
        test_skipped "$test_name (file not found: $workflow_path)"
        return 0
    fi
    
    local output
    output=$("$KDEPS_BIN" validate "$workflow_path" 2>&1)
    if output_grep_fixed "Validation successful" "$output"; then
        test_passed "$test_name"
        return 0
    else
        test_failed "$test_name" "Validation failed for $workflow_path: $output"
        return 0
    fi
}

# Test all example workflows
test_validate "$PROJECT_ROOT/examples/chatbot/workflow.yaml" "Validate chatbot workflow"
test_validate "$PROJECT_ROOT/examples/http-advanced/workflow.yaml" "Validate HTTP advanced workflow"
test_validate "$PROJECT_ROOT/examples/shell-exec/workflow.yaml" "Validate shell-exec workflow"
KDEPS_SQL_CONNECTIONS_ANALYTICS_CONNECTION="sqlite://./sql-advanced.db" \
    test_validate "$PROJECT_ROOT/examples/sql-advanced/workflow.yaml" "Validate SQL advanced workflow"

echo ""
echo "Testing component and agency directory validation..."

# Test: validate a component directory
COMP_DIR=$(mktemp -d)
cat > "$COMP_DIR/component.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: e2e-component
  version: "1.0.0"
EOF
if "$KDEPS_BIN" validate "$COMP_DIR" &> /dev/null; then
    test_passed "Validate component directory"
else
    test_failed "Validate component directory" "Expected success for valid component.yaml"
fi
rm -rf "$COMP_DIR"

# Test: validate an agency directory
AGENCY_DIR=$(mktemp -d)
mkdir -p "$AGENCY_DIR/agents/bot-a/resources"
cat > "$AGENCY_DIR/agency.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Agency
metadata:
  name: e2e-agency
  description: E2E test agency
  version: "1.0.0"
agents:
  - agents/bot-a
EOF
cat > "$AGENCY_DIR/agents/bot-a/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: bot-a
  version: "1.0.0"
  targetActionId: response
deploy:
  runtime:
    pythonVersion: "3.12"
EOF
cat > "$AGENCY_DIR/agents/bot-a/resources/response.yaml" << 'EOF'
actionId: response
name: Response
apiResponse:
  success: true
  response:
    data: "hello"
EOF
if "$KDEPS_BIN" validate "$AGENCY_DIR" &> /dev/null; then
    test_passed "Validate agency directory"
else
    test_failed "Validate agency directory" "Expected success for valid agency with agent"
fi
rm -rf "$AGENCY_DIR"

# Test: validate by passing workflow.yaml file directly
WFFILE_DIR=$(mktemp -d)
mkdir -p "$WFFILE_DIR/resources"
cat > "$WFFILE_DIR/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: e2e-direct-wf
  version: "1.0.0"
  targetActionId: act
deploy:
  runtime:
    pythonVersion: "3.12"
EOF
cat > "$WFFILE_DIR/resources/act.yaml" << 'EOF'
actionId: act
name: Act
apiResponse:
  success: true
  response:
    msg: "ok"
EOF
if "$KDEPS_BIN" validate "$WFFILE_DIR/workflow.yaml" &> /dev/null; then
    test_passed "Validate workflow.yaml file directly"
else
    test_failed "Validate workflow.yaml file directly" "Expected success for valid workflow file"
fi
rm -rf "$WFFILE_DIR"

# Test: empty directory gives an error
EMPTY_DIR=$(mktemp -d)
if "$KDEPS_BIN" validate "$EMPTY_DIR" &> /dev/null; then
    test_failed "Empty directory gives error" "Expected failure for empty directory"
else
    test_passed "Empty directory gives error"
fi
rm -rf "$EMPTY_DIR"

echo ""
echo "Testing enhanced error messages with available options..."

# Test validation error helper (for non-enum errors)
test_validation_error() {
    local workflow_path="$1"
    local test_name="$2"
    local expected_field="$3"
    
    if [ ! -f "$workflow_path" ]; then
        test_skipped "$test_name (file not found: $workflow_path)"
        return 0
    fi
    
    local output
    output=$("$KDEPS_BIN" run "$workflow_path" 2>&1 || true)
    
    # Check for expected field in error message
    local escaped_field=$(echo "$expected_field" | sed 's/\./\\./g')
    if ! output_grep "$escaped_field" "$output"; then
        test_failed "$test_name" "Error message missing expected field '$expected_field'"
        echo "Output: $output" | grep -E "(Error|validation)" | head -5
        return 1
    fi
    
    test_passed "$test_name"
    return 0
}

# Test enhanced error messages for enum fields
test_enhanced_error() {
    local workflow_path="$1"
    local test_name="$2"
    local expected_field="$3"
    local expected_option="$4"
    
    if [ ! -f "$workflow_path" ]; then
        test_skipped "$test_name (file not found: $workflow_path)"
        return 0
    fi
    
    local output
    output=$("$KDEPS_BIN" run "$workflow_path" 2>&1 || true)
    
    # Check for "Available options" in the error message
    if ! output_grep_fixed "Available options" "$output"; then
        test_failed "$test_name" "Error message missing 'Available options'"
        echo "Output: $output" | grep -E "(Error|validation|$expected_field)" | head -5
        return 1
    fi
    
    # Check for expected field (escape dots for grep, use -E for extended regex)
    local escaped_field=$(echo "$expected_field" | sed 's/\./\\./g')
    if ! output_grep "$escaped_field" "$output"; then
        test_failed "$test_name" "Error message missing expected field '$expected_field'"
        echo "Output: $output" | grep -E "(Error|validation|Available|$expected_field)" | head -5
        return 1
    fi
    
    # Check for expected option (case-insensitive, use -E for extended regex)
    if ! output_grep_i "$expected_option" "$output"; then
        test_failed "$test_name" "Error message missing expected option '$expected_option'"
        echo "Output: $output" | grep -E "(Error|validation|Available|$expected_option)" | head -5
        return 1
    fi
    
    test_passed "$test_name"
    return 0
}

# Create temporary test files with invalid enum values
# Each test will create its own temp directory to avoid conflicts

# Test 1: Invalid contextLength type (string instead of integer) - using resource file
TEMP_DIR1=$(mktemp -d)
mkdir -p "$TEMP_DIR1/resources"
cat > "$TEMP_DIR1/invalid-contextlength-type.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR1/resources/test.yaml" << 'EOF'
actionId: test
name: test
chat:
  context:
    contextLength: "invalid"
    prompt: test
EOF

test_enhanced_error "$TEMP_DIR1/invalid-contextlength-type.yaml" \
    "Enhanced error for invalid backend type" \
    "chat.context.contextLength" \
    "4096"
rm -rf "$TEMP_DIR1"

# Test 2: Invalid contextLength value (not in enum) - using resource file
TEMP_DIR2=$(mktemp -d)
mkdir -p "$TEMP_DIR2/resources"
cat > "$TEMP_DIR2/invalid-contextlength-value.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR2/resources/test.yaml" << 'EOF'
actionId: test
name: test
chat:
  context:
    contextLength: 999
    prompt: test
EOF

test_enhanced_error "$TEMP_DIR2/invalid-contextlength-value.yaml" \
    "Enhanced error for invalid backend value" \
    "chat.context.contextLength" \
    "4096"
rm -rf "$TEMP_DIR2"

# Test 3: Invalid HTTP method type - using resource file
TEMP_DIR3=$(mktemp -d)
mkdir -p "$TEMP_DIR3/resources"
cat > "$TEMP_DIR3/invalid-method-type.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR3/resources/test.yaml" << 'EOF'
actionId: test
name: test
httpClient:
  method: 123
  url: https://api.example.com
EOF

test_enhanced_error "$TEMP_DIR3/invalid-method-type.yaml" \
    "Enhanced error for invalid HTTP method type" \
    "httpClient.method" \
    "GET"
rm -rf "$TEMP_DIR3"

# Test 4: Invalid HTTP method value - using resource file
TEMP_DIR4=$(mktemp -d)
mkdir -p "$TEMP_DIR4/resources"
cat > "$TEMP_DIR4/invalid-method-value.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR4/resources/test.yaml" << 'EOF'
actionId: test
name: test
httpClient:
  method: INVALID
  url: https://api.example.com
EOF

test_enhanced_error "$TEMP_DIR4/invalid-method-value.yaml" \
    "Enhanced error for invalid HTTP method value" \
    "httpClient.method" \
    "GET"
rm -rf "$TEMP_DIR4"

# Test 5: Invalid contextLength value - using resource file
TEMP_DIR5=$(mktemp -d)
mkdir -p "$TEMP_DIR5/resources"
cat > "$TEMP_DIR5/invalid-contextlength.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR5/resources/test.yaml" << 'EOF'
actionId: test
name: test
chat:
  model:
    name: llama3.2
  context:
    contextLength: 5000
    prompt: test
EOF

test_enhanced_error "$TEMP_DIR5/invalid-contextlength.yaml" \
    "Enhanced error for invalid contextLength value" \
    "chat.context.contextLength" \
    "4096"
rm -rf "$TEMP_DIR5"

# Test 6: Invalid apiVersion
TEMP_DIR6=$(mktemp -d)
cat > "$TEMP_DIR6/invalid-apiversion.yaml" << 'EOF'
apiVersion: invalid/v999
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF

test_enhanced_error "$TEMP_DIR6/invalid-apiversion.yaml" \
    "Enhanced error for invalid apiVersion" \
    "apiVersion" \
    "kdeps.io/v1"
rm -rf "$TEMP_DIR6"

# Test 7: Invalid kind
TEMP_DIR7=$(mktemp -d)
cat > "$TEMP_DIR7/invalid-kind.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: InvalidKind
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF

test_enhanced_error "$TEMP_DIR7/invalid-kind.yaml" \
    "Enhanced error for invalid kind" \
    "kind" \
    "Workflow"
rm -rf "$TEMP_DIR7"

# Test 10: Invalid API server route method value
TEMP_DIR10=$(mktemp -d)
cat > "$TEMP_DIR10/invalid-route-method.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  apiServer:
    hostIp: 0.0.0.0
    portNum: 16395
    routes:
      - path: /api/test
        methods:
          - INVALID
  runtime:
    timezone: UTC
EOF

test_enhanced_error "$TEMP_DIR10/invalid-route-method.yaml" \
    "Enhanced error for invalid API server route method" \
    "methods" \
    "GET"
rm -rf "$TEMP_DIR10"

echo ""
echo "Testing required fields and type errors for all resource types..."

# Test 11: Missing required fields - apiVersion
TEMP_DIR11=$(mktemp -d)
cat > "$TEMP_DIR11/missing-apiversion.yaml" << 'EOF'
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF

test_validation_error "$TEMP_DIR11/missing-apiversion.yaml" \
    "Missing apiVersion" \
    "apiVersion is required"
rm -rf "$TEMP_DIR11"

# Test 12: Missing required fields - metadata.actionId
TEMP_DIR12=$(mktemp -d)
mkdir -p "$TEMP_DIR12/resources"
cat > "$TEMP_DIR12/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR12/resources/test.yaml" << 'EOF'
name: test
chat:
  model:
    name: llama3.2
  context:
    prompt: test
EOF

test_validation_error "$TEMP_DIR12/workflow.yaml" \
    "Missing metadata.actionId" \
    "actionId is required"
rm -rf "$TEMP_DIR12"

# Test 13: Missing required fields - metadata.name
TEMP_DIR13=$(mktemp -d)
mkdir -p "$TEMP_DIR13/resources"
cat > "$TEMP_DIR13/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR13/resources/test.yaml" << 'EOF'
actionId: test
chat:
  model:
    name: llama3.2
  context:
    prompt: test
EOF

test_validation_error "$TEMP_DIR13/workflow.yaml" \
    "Missing metadata.name" \
    "name is required"
rm -rf "$TEMP_DIR13"

# Test 14: Type error - chat.prompt as integer (model moved to config.yaml)
TEMP_DIR14=$(mktemp -d)
mkdir -p "$TEMP_DIR14/resources"
cat > "$TEMP_DIR14/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR14/resources/test.yaml" << 'EOF'
actionId: test
name: test
chat:
  context:
    prompt: 123
EOF

test_validation_error "$TEMP_DIR14/workflow.yaml" \
    "Type error - chat.model as integer" \
    "chat.context.prompt"
rm -rf "$TEMP_DIR14"

# Test 15: Type error - httpClient.url as integer
TEMP_DIR15=$(mktemp -d)
mkdir -p "$TEMP_DIR15/resources"
cat > "$TEMP_DIR15/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR15/resources/test.yaml" << 'EOF'
actionId: test
name: test
httpClient:
  method: GET
  url: 123
EOF

test_validation_error "$TEMP_DIR15/workflow.yaml" \
    "Type error - httpClient.url as integer" \
    "httpClient.url"
rm -rf "$TEMP_DIR15"

# Test 17: Type error - python.script as integer
TEMP_DIR17=$(mktemp -d)
mkdir -p "$TEMP_DIR17/resources"
cat > "$TEMP_DIR17/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR17/resources/test.yaml" << 'EOF'
actionId: test
name: test
python:
  script: 123
EOF

test_validation_error "$TEMP_DIR17/workflow.yaml" \
    "Type error - python.script as integer" \
    "python.script"
rm -rf "$TEMP_DIR17"

# Test 18: Type error - apiResponse.success as integer
TEMP_DIR18=$(mktemp -d)
mkdir -p "$TEMP_DIR18/resources"
cat > "$TEMP_DIR18/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR18/resources/test.yaml" << 'EOF'
actionId: test
name: test
apiResponse:
  success: 5
  response: {}
EOF

test_validation_error "$TEMP_DIR18/workflow.yaml" \
    "Type error - apiResponse.success as integer" \
    "apiResponse.success"
rm -rf "$TEMP_DIR18"

# Test 19: Invalid validations.methods value (formerly restrictToHttpMethods)
TEMP_DIR19=$(mktemp -d)
mkdir -p "$TEMP_DIR19/resources"
cat > "$TEMP_DIR19/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /api/test
        methods: [POST]
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR19/resources/test.yaml" << 'EOF'
actionId: test
name: test
validations:
  methods:
    - INVALID
chat:
  model:
    name: llama3.2
  context:
    prompt: test
EOF

test_enhanced_error "$TEMP_DIR19/workflow.yaml" \
    "Enhanced error for invalid validations.methods" \
    "methods" \
    "GET"
rm -rf "$TEMP_DIR19"

echo ""
echo "Testing error suggestions for all config keys..."

# Test 20: Type error suggestions - chat.prompt (model moved to config.yaml)
TEMP_DIR20=$(mktemp -d)
mkdir -p "$TEMP_DIR20/resources"
cat > "$TEMP_DIR20/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
EOF
cat > "$TEMP_DIR20/resources/test.yaml" << 'EOF'
actionId: test
name: test
chat:
  context:
    prompt: 123
EOF

test_validation_error "$TEMP_DIR20/workflow.yaml" \
    "Type error suggestion for chat.model" \
    "Example:"
rm -rf "$TEMP_DIR20"

# Test 21: Range error suggestions - apiServer portNum
TEMP_DIR21=$(mktemp -d)
mkdir -p "$TEMP_DIR21/resources"
cat > "$TEMP_DIR21/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  runtime:
    timezone: UTC
  apiServer:
    portNum: 70000
EOF

test_validation_error "$TEMP_DIR21/workflow.yaml" \
    "Range error suggestion for portNum" \
    "between 1 and 65535"
rm -rf "$TEMP_DIR21"

# Test 22: Pattern error suggestions - route path
TEMP_DIR22=$(mktemp -d)
cat > "$TEMP_DIR22/test.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  apiServer:
    hostIp: 0.0.0.0
    portNum: 16395
    routes:
      - path: api/test
        methods:
          - GET
  runtime:
    timezone: UTC
EOF

test_validation_error "$TEMP_DIR22/test.yaml" \
    "Pattern error suggestion for route path" \
    "Must start with"
rm -rf "$TEMP_DIR22"

# Test 23: a missing block is reported once, plainly, with no borrowed example
TEMP_DIR23=$(mktemp -d)
cat > "$TEMP_DIR23/test.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
resources: []
EOF
V23_OUT=$("$KDEPS_BIN" validate "$TEMP_DIR23/test.yaml" 2>&1 || true)
V23_COUNT=$(printf '%s\n' "$V23_OUT" | grep -c "metadata is required")
if [ "$V23_COUNT" = "1" ] && output_grep "^Error: " "$V23_OUT" \
    && ! output_grep_fixed "/api/users" "$V23_OUT" && ! output_grep_fixed '\n' "$V23_OUT"; then
    test_passed "Missing metadata block reported once, plainly, without a route example"
else
    test_failed "Missing metadata block error" "$V23_OUT"
fi
rm -rf "$TEMP_DIR23"

# Test 24: moved and unknown resource keys pass validate with a warning naming the replacement
check_resource_key() {
    local key_line="$1" expected="$2" test_name="$3"
    local dir
    dir=$(mktemp -d)
    mkdir -p "$dir/resources"
    cat > "$dir/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  apiServer:
    portNum: 16396
    routes:
      - path: /api/test
        methods: [GET]
EOF
    printf 'actionId: test\nname: test\n%s\napiResponse:\n  success: true\n  response: {}\n' \
        "$key_line" > "$dir/resources/test.yaml"
    local out rc
    out=$("$KDEPS_BIN" validate "$dir/workflow.yaml" 2>&1)
    rc=$?
    if [ "$rc" -eq 0 ] && output_grep_fixed "$expected" "$out"; then
        test_passed "$test_name"
    else
        test_failed "$test_name" "exit $rc, expected '$expected' in: $out"
    fi
    rm -rf "$dir"
}
check_resource_key "restrictToRoutes: [/api/test]" \
    "resource.restrictToRoutes moved to resource.validations.routes" \
    "validate warns restrictToRoutes moved to validations.routes"
check_resource_key "restrictToHttpMethods: [GET]" \
    "resource.restrictToHttpMethods moved to resource.validations.methods" \
    "validate warns restrictToHttpMethods moved to validations.methods"
check_resource_key "notAResourceKey: true" \
    "unknown key resource.notAResourceKey" \
    "validate warns on an unknown resource key"

# An unknown key in the server settings gets the same warning.
ROUTE_KEY_DIR=$(mktemp -d)
cat > "$ROUTE_KEY_DIR/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: test
  targetActionId: test
deploy:
  apiServer:
    routes:
      - path: /api/test
        methods: [GET]
        rateLimit: {requestsPerMinute: 1}
resources:
  - actionId: test
    apiResponse:
      success: true
EOF
ROUTE_KEY_OUT=$("$KDEPS_BIN" validate "$ROUTE_KEY_DIR/workflow.yaml" 2>&1)
if output_grep_fixed "line 11: unknown key deploy.apiServer.routes.rateLimit" "$ROUTE_KEY_OUT"; then
    test_passed "validate warns on an unknown route key"
else
    test_failed "validate warns on an unknown route key" "$ROUTE_KEY_OUT"
fi
rm -rf "$ROUTE_KEY_DIR"

echo ""

# An invalid workflow: kdeps validate and kdeps run print the same error once,
# with exit 1, no internal code like "[3]" and no stacked "failed to" prefix.
check_invalid_workflow() {
    local name="$1" content="$2" want="$3" want2="${4:-}" dir out rc sub
    dir=$(mktemp -d)
    printf '%s' "$content" > "$dir/workflow.yaml"
    for sub in validate run; do
        out=$(KDEPS_API_AUTH_TOKEN=t "$KDEPS_BIN" "$sub" "$dir/workflow.yaml" </dev/null 2>&1)
        rc=$?
        if [ "$rc" -eq 1 ] && output_grep_fixed "Error: $want" "$out" &&
            { [ -z "$want2" ] || output_grep_fixed "$want2" "$out"; } &&
            ! grep -qE '\[[0-9]\] |schema validation failed|failed to parse workflow|This field is required' <<<"$out"; then
            test_passed "kdeps $sub: $name"
        else
            test_failed "kdeps $sub: $name" "exit $rc: $(tail -4 <<<"$out")"
        fi
    done
    rm -rf "$dir"
}
check_invalid_workflow "a missing key is said once" $'apiVersion: kdeps.io/v1\nkind: Workflow\n' \
    "workflow validation failed:" "  - (root): metadata is required"
check_invalid_workflow "a YAML syntax error names the line" $'not: [valid\n' \
    "failed to parse YAML: yaml: line 1: did not find expected ',' or ']'"

# Expression mistakes are found by kdeps validate, before the first request.
expression_workflow() {
    printf 'apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata: {name: demo, version: "1.0.0", targetActionId: out}\n'
    printf 'resources:\n  - actionId: out\n    name: Out\n    before:\n      - %s\n' "$1"
    printf '    apiResponse: {response: "%s"}\n' "{{ get('v') }}"
}
check_invalid_workflow "an expression that is not finished" "$(expression_workflow "\"set('v', 5 +)\"")" \
    "" "the expression \"set('v', 5 +)\" is not valid"
check_invalid_workflow "a name kdeps does not know" "$(expression_workflow "\"set('v', nam)\"")" \
    "" "reads nam, which is not a name kdeps knows"
check_invalid_workflow "a before: entry without an action" "$(expression_workflow "expr: \"set('v', 1)\"")" \
    "" "entry 1 of before: has no action that kdeps knows"

# name: and while: are optional: the step runs under its actionId, three times.
loop_dir=$(mktemp -d)
cat > "$loop_dir/workflow.yaml" << 'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: demo, version: "1.0.0", targetActionId: out}
resources:
  - actionId: out
    flow: {loop: {maxIterations: 3, every: 10ms}}
    apiResponse: {success: "{{ 1 == 1 }}", response: "run {{ loop.count() }}"}
EOF
out=$("$KDEPS_BIN" run "$loop_dir/workflow.yaml" </dev/null 2>/dev/null)
if output_grep_fixed '"run 3"' "$out" && ! output_grep_fixed '"run 4"' "$out"; then
    test_passed "a step without name: and a loop without while: run"
else
    test_failed "a step without name: and a loop without while: run" "$out"
fi
rm -rf "$loop_dir"
