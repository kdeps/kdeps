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

# E2E test: the replies that the example READMEs show

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

# Makes the call of an example's README and compares the reply with the one
# that the README shows, so that the README and the project stay the same.
# The other test_examples_*.sh scripts check that an example starts and
# answers; this one checks the values that a reader sees.
echo "Testing the replies that the example READMEs show..."

# readme_reply NAME METHOD PATH BODY CHECK
# CHECK is a Python expression over d (the data of the reply) that must be true.
readme_reply() {
    local name="$1" method="$2" path="$3" body="$4" check="$5"
    local dir port log pid reply
    dir="$(find_example_dir "$name")"
    if [ ! -f "$dir/workflow.yaml" ]; then
        test_skipped "$name README reply (example not found)"
        return 0
    fi
    port=$(grep -E "portNum:\s*[0-9]+" "$dir/workflow.yaml" | head -1 | sed 's/.*portNum:[[:space:]]*\([0-9]*\).*/\1/')
    log=$(mktemp)
    timeout 90 "$KDEPS_BIN" run "$dir/workflow.yaml" >"$log" 2>&1 &
    pid=$!
    if ! wait_for_kdeps_port "$port" 30 "$pid" "$log"; then
        fail_server_startup "$name README reply (server did not start)" "$log"
        kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; rm -f "$log"
        return 0
    fi
    reply=$(curl -s --max-time 60 -X "$method" "http://127.0.0.1:${KDEPS_BOUND_PORT}${path}" \
        -H "Content-Type: application/json" -d "$body" 2>/dev/null)
    if echo "$reply" | python3 -c "import json,sys
d = json.load(sys.stdin)['data']
sys.exit(0 if ($check) else 1)" 2>/dev/null; then
        test_passed "$name - the reply is the one of the README"
    else
        test_failed "$name - the reply is the one of the README" "expected: $check; got: $reply"
    fi
    kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; rm -f "$log"
}

if ! command -v python3 &>/dev/null || ! command -v curl &>/dev/null; then
    test_skipped "README replies (needs python3 and curl)"
else
    readme_reply hybrid-expressions GET /api/demo '' \
        "d['doubled'] == 42 and d['total_price'] == 150 and d['passed'] == 'Pass' and d['label'] == 'default-label'"
    readme_reply shell-exec GET /api/v1/exec '' \
        "d['system_info']['exitCode'] == 0 and d['system_info']['stdout'].startswith('System Info:') and d['workflow'] == 'shell-exec'"
    readme_reply config-namespace GET /api/v1/config '' \
        "d['workflow_name'] == 'config-namespace' and d['timezone'] == 'UTC' and d['model_from_exec']['exitCode'] == 0"
    # The model is the mock of common.sh: the check is that answer is text, not the chat object.
    readme_reply docker-config POST '/api/v1/chat?q=Hello' '' \
        "isinstance(d['answer'], str) and d['answer'] != ''"
    readme_reply k8s-deployment POST /api/v1/ask '{"q": "How do I scale a deployment?"}' \
        "isinstance(d['answer'], str) and d['answer'] != ''"
fi
echo ""
