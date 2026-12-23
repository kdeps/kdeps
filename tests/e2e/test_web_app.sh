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

# E2E: a web app on top of an agent. HTTPS with the default scale to zero.

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing a web app on top of an agent..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Web app - python3 not available"
    return 0 2>/dev/null || exit 0
fi

WA_DIR=$(mktemp -d)
WA_PID=""
wa_port() { python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()'; }
wa_stop() {
    [ -n "$WA_PID" ] && { kill "$WA_PID" 2>/dev/null; wait "$WA_PID" 2>/dev/null; }
    WA_PID=""
}
# wa_start DIR PORT [flags]: run the workflow and wait for "Server ready!".
wa_start() {
    local dir="$1" port="$2"; shift 2
    "$KDEPS_BIN" run "$dir/workflow.yaml" "$@" > "$dir.log" 2>&1 &
    WA_PID=$!
    wait_for_kdeps_port "$port" 30
}
# wa_check NAME WANT GOT: GOT has the text WANT.
wa_check() {
    case "$3" in
        *"$2"*) test_passed "Web app - $1" ;;
        *) test_failed "Web app - $1" "want: $2, got: $3" ;;
    esac
}

# HTTPS: the port answers TLS, also when kdeps holds it to scale to zero.
if command -v openssl &> /dev/null; then
    WA_PORT=$(wa_port)
    mkdir -p "$WA_DIR/tls"
    # Relative file names: with no path conversion (for -subj), the openssl of
    # Windows does not know the /tmp of this shell.
    (cd "$WA_DIR/tls" && MSYS_NO_PATHCONV=1 openssl req -x509 -newkey rsa:2048 -nodes -days 2 \
        -subj /CN=localhost -keyout key.pem -out crt.pem 2>/dev/null)
    cat > "$WA_DIR/tls/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: web-app-tls, version: "1.0.0", targetActionId: a}
deploy:
  certFile: crt.pem
  keyFile: key.pem
  apiServer:
    hostIp: "127.0.0.1"
    portNum: $WA_PORT
    routes: [{path: /hi, methods: [GET], public: true}]
resources:
  - actionId: a
    apiResponse: {response: tls-ok}
EOF
    if wa_start "$WA_DIR/tls" "$WA_PORT"; then
        OUT=$(curl -sk -i -m 20 "https://127.0.0.1:$WA_PORT/hi")
        wa_check "HTTPS answers on the port that kdeps holds" "tls-ok" "$OUT"
        wa_check "the session cookie is Secure" "; Secure" "$OUT"
        wa_check "the printed address is https" "https://127.0.0.1:$WA_PORT/hi" "$(cat "$WA_DIR/tls.log")"
    else
        fail_server_startup "Web app - HTTPS server startup" "$WA_DIR/tls.log"
    fi
    wa_stop
    grep -v keyFile "$WA_DIR/tls/workflow.yaml" > "$WA_DIR/tls/w2" && mv "$WA_DIR/tls/w2" "$WA_DIR/tls/workflow.yaml"
    wa_check "validate refuses a certFile with no keyFile" "needs deploy.keyFile" \
        "$("$KDEPS_BIN" validate "$WA_DIR/tls" 2>&1)"
else
    test_skipped "Web app - HTTPS (openssl not available)"
fi

# --- end of the scenarios ---
rm -rf "$WA_DIR"
echo ""
