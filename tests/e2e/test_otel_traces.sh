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
# E2E: OpenTelemetry traces. With OTEL_EXPORTER_OTLP_ENDPOINT set, kdeps run
# posts the run trace (OTLP over HTTP) with the workflow and step spans.
# Without it, kdeps posts nothing.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing OpenTelemetry traces..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "otel traces - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

OT_DIR=$(mktemp -d)
RX_PID=""
trap 'kill $RX_PID 2>/dev/null; rm -rf "$OT_DIR"' EXIT
mkdir -p "$OT_DIR/proj/resources" "$OT_DIR/home"
PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
# A minimal OTLP receiver: it saves every POST body to traces.bin.
python3 - "$PORT" "$OT_DIR/traces.bin" <<'PY' &
import http.server, sys
port, out = int(sys.argv[1]), sys.argv[2]
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with open(out, "ab") as f:
            f.write(body)
        self.send_response(200)
        self.send_header("Content-Type", "application/x-protobuf")
        self.end_headers()
    def log_message(self, *a):
        pass
http.server.HTTPServer(("127.0.0.1", port), H).serve_forever()
PY
RX_PID=$!
cat > "$OT_DIR/proj/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: traced-flow
  version: "1.0.0"
  targetActionId: greet
YAML
cat > "$OT_DIR/proj/resources/greet.yaml" <<'YAML'
actionId: greet
name: Greet
component:
  name: exec
  with:
    command: "echo hi"
YAML
sleep 0.5

(cd "$OT_DIR/proj" && HOME="$OT_DIR/home" USERPROFILE="$(to_native_path "$OT_DIR/home")" \
    "$KDEPS_BIN" run workflow.yaml > "$OT_DIR/off.log" 2>&1)
if [ ! -s "$OT_DIR/traces.bin" ]; then
    test_passed "otel traces - no OTLP endpoint: kdeps posts no trace"
else
    test_failed "otel traces - off" "a trace was posted without an endpoint"
fi

(cd "$OT_DIR/proj" && HOME="$OT_DIR/home" USERPROFILE="$(to_native_path "$OT_DIR/home")" \
    OTEL_EXPORTER_OTLP_ENDPOINT="http://127.0.0.1:$PORT" OTEL_SERVICE_NAME=e2e-agent \
    "$KDEPS_BIN" run workflow.yaml > "$OT_DIR/on.log" 2>&1)
if grep -qa "workflow traced-flow" "$OT_DIR/traces.bin" && grep -qa "step greet" "$OT_DIR/traces.bin" \
    && grep -qa "e2e-agent" "$OT_DIR/traces.bin"; then
    test_passed "otel traces - kdeps run posts the workflow and step spans"
else
    test_failed "otel traces - on" "bytes=$(wc -c < "$OT_DIR/traces.bin" 2>/dev/null) $(tail -10 "$OT_DIR/on.log")"
fi

echo ""
echo "OpenTelemetry traces E2E tests complete."
