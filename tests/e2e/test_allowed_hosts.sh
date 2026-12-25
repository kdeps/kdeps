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

# E2E: deploy.allowedHosts and KDEPS_ALLOWED_HOSTS. A step cannot connect to a
# host that is not in the list, and kdeps run --plan shows where data goes.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing allowed hosts..."

if ! command -v python3 &> /dev/null; then
    test_skipped "allowed hosts - python3 not available"
    return 0 2>/dev/null || exit 0
fi

AH_DIR=$(mktemp -d)
AH_PID=""
trap 'kill $AH_PID 2>/dev/null; rm -rf "$AH_DIR"' EXIT

mkdir -p "$AH_DIR/www" "$AH_DIR/app"
echo "local page" > "$AH_DIR/www/page.txt"
AH_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')
python3 -m http.server "$AH_PORT" --bind 127.0.0.1 --directory "$AH_DIR/www" >/dev/null 2>&1 &
AH_PID=$!
for _ in $(seq 1 50); do
    curl -s --max-time 1 "http://127.0.0.1:$AH_PORT/page.txt" >/dev/null && break
    sleep 0.1
done

cat > "$AH_DIR/app/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: allowed-hosts-e2e
  version: "1.0.0"
  targetActionId: response
deploy:
  allowedHosts: [api.example.com]
resources:
  - actionId: near
    name: Near
    component: {name: http_request, with: {url: "http://127.0.0.1:$AH_PORT/page.txt"}}
  - actionId: far
    name: Far
    flow: {onError: {action: continue}}
    component: {name: http_request, with: {url: "https://other.example/x"}}
  - actionId: response
    name: Response
    flow: {requires: [near, far]}
    apiResponse:
      success: true
      response: {near: "{{ output('near') }}", far: "{{ output('far') }}"}
YAML

AH_OUT=$("$KDEPS_BIN" run "$AH_DIR/app" 2>&1)
if [[ "$AH_OUT" == *"local page"* ]]; then
    test_passed "allowed hosts - this computer is always allowed"
else
    test_failed "allowed hosts - this computer is always allowed" "$AH_OUT"
fi
if [[ "$AH_OUT" == *"does not connect to other.example"*"deploy.allowedHosts of allowed-hosts-e2e"* ]]; then
    test_passed "allowed hosts - a host that is not in the list is refused"
else
    test_failed "allowed hosts - a host that is not in the list is refused" "$AH_OUT"
fi

AH_OUT=$("$KDEPS_BIN" run --plan "$AH_DIR/app" 2>&1)
if [[ "$AH_OUT" == *"127.0.0.1 (near), this computer"* && "$AH_OUT" == *"other.example (far), REFUSED"* ]]; then
    test_passed "allowed hosts - the plan shows where the data goes"
else
    test_failed "allowed hosts - the plan shows where the data goes" "$AH_OUT"
fi

AH_OUT=$("$KDEPS_BIN" validate "$AH_DIR/app" 2>&1)
if [[ "$AH_OUT" == *"warning"*"other.example"* ]]; then
    test_passed "allowed hosts - validate names the step that is refused"
else
    test_failed "allowed hosts - validate names the step that is refused" "$AH_OUT"
fi

sed -i.bak '/^deploy:/d; /allowedHosts/d' "$AH_DIR/app/workflow.yaml"
AH_OUT=$(KDEPS_ALLOWED_HOSTS=localhost "$KDEPS_BIN" run "$AH_DIR/app" 2>&1)
if [[ "$AH_OUT" == *"does not connect to other.example"*"KDEPS_ALLOWED_HOSTS"* ]]; then
    test_passed "allowed hosts - the list of the computer"
else
    test_failed "allowed hosts - the list of the computer" "$AH_OUT"
fi
AH_OUT=$(KDEPS_ALLOWED_HOSTS=https://api.example.com "$KDEPS_BIN" run "$AH_DIR/app" 2>&1) && AH_CODE=0 || AH_CODE=$?
if [ "$AH_CODE" != 0 ] && [[ "$AH_OUT" == *"write only the host, such as api.example.com"* ]]; then
    test_passed "allowed hosts - a mistake in the list stops the start"
else
    test_failed "allowed hosts - a mistake in the list stops the start" "$AH_OUT"
fi
