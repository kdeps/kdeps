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
# E2E: an http_request step on an oauth2 connection with tokenUrl. kdeps
# gets the token with the client_credentials grant and sends it as Bearer.
# The connection comes from KDEPS_HTTP_CONNECTIONS_API_AUTH_* variables.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing OAuth2 token refresh..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "oauth2 - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

OA_DIR=$(mktemp -d)
SV_PID=""
trap 'kill $SV_PID 2>/dev/null; rm -rf "$OA_DIR"' EXIT
mkdir -p "$OA_DIR/proj/resources" "$OA_DIR/home"
PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
# A fake service: /token gives a token for the right client; /api needs it.
python3 - "$PORT" "$OA_DIR/log" <<'PY' &
import http.server, json, sys, urllib.parse
port, log = int(sys.argv[1]), sys.argv[2]
class H(http.server.BaseHTTPRequestHandler):
    def reply(self, code, body):
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(body).encode())
    def do_POST(self):
        form = urllib.parse.parse_qs(self.rfile.read(int(self.headers.get("Content-Length", 0))).decode())
        auth = self.headers.get("Authorization", "")
        with open(log, "a") as f:
            f.write("token %s %s\n" % (form.get("grant_type", [""])[0], auth[:6]))
        self.reply(200, {"access_token": "e2e-token", "token_type": "Bearer", "expires_in": 3600})
    def do_GET(self):
        with open(log, "a") as f:
            f.write("api %s\n" % self.headers.get("Authorization", ""))
        if self.headers.get("Authorization") != "Bearer e2e-token":
            self.reply(401, {"error": "no token"})
        else:
            self.reply(200, {"orders": 3})
    def log_message(self, *a):
        pass
http.server.HTTPServer(("127.0.0.1", port), H).serve_forever()
PY
SV_PID=$!
cat > "$OA_DIR/proj/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: oauth2-e2e
  version: "1.0.0"
  targetActionId: orders
YAML
cat > "$OA_DIR/proj/resources/orders.yaml" <<YAML
actionId: orders
name: Orders
component:
  name: http_request
  with:
    url: "http://127.0.0.1:${PORT}/api/orders"
    connectionName: api
YAML
sleep 0.5

OUT=$(cd "$OA_DIR/proj" && HOME="$OA_DIR/home" USERPROFILE="$(to_native_path "$OA_DIR/home")" \
    KDEPS_HTTP_CONNECTIONS_API_AUTH_TYPE=oauth2 \
    KDEPS_HTTP_CONNECTIONS_API_AUTH_TOKEN_URL="http://127.0.0.1:${PORT}/token" \
    KDEPS_HTTP_CONNECTIONS_API_AUTH_CLIENT_ID=e2e-client \
    KDEPS_HTTP_CONNECTIONS_API_AUTH_CLIENT_SECRET=e2e-secret \
    "$KDEPS_BIN" run workflow.yaml 2>&1)
if grep -q "token client_credentials Basic" "$OA_DIR/log" && grep -q "api Bearer e2e-token" "$OA_DIR/log" \
    && ! grep -q "api Bearer e2e-token" <(grep -v e2e-token "$OA_DIR/log") && echo "$OUT" | grep -q "orders"; then
    test_passed "oauth2 - the connection gets the token from tokenUrl and calls the API with it"
else
    test_failed "oauth2 - token" "log=$(tr '\n' '|' < "$OA_DIR/log" 2>/dev/null) $(echo "$OUT" | tail -8)"
fi

echo ""
echo "OAuth2 E2E tests complete."
