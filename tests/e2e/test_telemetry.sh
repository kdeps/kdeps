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

# E2E: the anonymous usage reports. kdeps sends none until kdeps telemetry on,
# then one for each command, with the command name and the step types and no
# name of the workflow. DO_NOT_TRACK, a CI server and kdeps telemetry off stop
# them.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing usage reports..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "usage reports - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

TM_DIR=$(mktemp -d)
RX_PID=""
trap 'kill $RX_PID 2>/dev/null; rm -rf "$TM_DIR"' EXIT
mkdir -p "$TM_DIR/proj/resources" "$TM_DIR/home"
PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')

# The reports address: it saves each POST body as one line of reports.jsonl.
python3 - "$PORT" "$TM_DIR/reports.jsonl" <<'PY' &
import http.server, sys
port, out = int(sys.argv[1]), sys.argv[2]
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with open(out, "ab") as f:
            f.write(body + b"\n")
        self.send_response(204)
        self.end_headers()
    def log_message(self, *a):
        pass
http.server.HTTPServer(("127.0.0.1", port), H).serve_forever()
PY
RX_PID=$!

cat > "$TM_DIR/proj/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: secret-flow-name
  version: "1.0.0"
  targetActionId: greet
YAML
cat > "$TM_DIR/proj/resources/greet.yaml" <<'YAML'
actionId: greet
name: Greet
component:
  name: exec
  with:
    command: "echo hi"
YAML
sleep 0.5

# kd runs kdeps with a home of its own, the reports address of this test, and
# no variable of the caller that decides about the reports.
kd() {
    (cd "$TM_DIR/proj" && env -u CI -u DO_NOT_TRACK -u KDEPS_TELEMETRY -u KDEPS_OFFLINE_MODE \
        HOME="$TM_DIR/home" USERPROFILE="$(to_native_path "$TM_DIR/home")" \
        KDEPS_TELEMETRY_URL="http://127.0.0.1:$PORT/api/v1/telemetry" "$@")
}
count() { [ -f "$TM_DIR/reports.jsonl" ] && wc -l < "$TM_DIR/reports.jsonl" | tr -d ' ' || echo 0; }

kd "$KDEPS_BIN" run workflow.yaml > "$TM_DIR/off.log" 2>&1
if [ "$(count)" = "0" ] && ! grep -q "Send the reports" "$TM_DIR/off.log"; then
    test_passed "usage reports - nobody said yes: kdeps sends none, and asks nothing without a terminal"
else
    test_failed "usage reports - off" "reports=$(count) $(tail -5 "$TM_DIR/off.log")"
fi

# The output goes to a variable first: with pipefail, grep -q ends at the first
# match and kdeps then fails on a closed pipe (seen on Windows).
TM_STATE=$(kd "$KDEPS_BIN" telemetry 2>&1 || true)
if printf '%s\n' "$TM_STATE" | grep -q "Usage reports: off (nobody turned it on)"; then
    test_passed "usage reports - kdeps telemetry shows that they are off"
else
    test_failed "usage reports - state" "$(printf '%s\n' "$TM_STATE" | head -3)"
fi

kd "$KDEPS_BIN" telemetry on > "$TM_DIR/on.log" 2>&1
kd "$KDEPS_BIN" run workflow.yaml > "$TM_DIR/run.log" 2>&1
if [ "$(count)" = "1" ] && python3 - "$TM_DIR/reports.jsonl" "$TM_DIR/home/.kdeps/telemetry.json" <<'PY'
import json, sys
r = json.loads(open(sys.argv[1]).readline())
saved = json.load(open(sys.argv[2]))
assert r["schema"] == 1 and r["command"] == "run" and r["outcome"] == "ok", r
assert r["install"] == saved["install"] and len(r["install"]) == 32, r
assert r["runs"] == 1 and r["steps"].get("component", 0) >= 1, r
assert set(r) <= {"schema", "install", "version", "os", "arch", "command", "duration_ms",
                  "outcome", "failure", "runs", "failed_runs", "steps"}, r
PY
then
    test_passed "usage reports - after kdeps telemetry on, kdeps run sends one report with the named fields"
else
    test_failed "usage reports - on" "reports=$(count) $(cat "$TM_DIR/reports.jsonl" 2>/dev/null) $(tail -5 "$TM_DIR/run.log")"
fi

if ! grep -q -e "secret-flow-name" -e "greet" -e "$TM_DIR" "$TM_DIR/reports.jsonl"; then
    test_passed "usage reports - a report has no workflow name, step name or path"
else
    test_failed "usage reports - content" "$(cat "$TM_DIR/reports.jsonl")"
fi

BEFORE=$(count)
kd env DO_NOT_TRACK=1 "$KDEPS_BIN" run workflow.yaml > /dev/null 2>&1
kd env CI=true "$KDEPS_BIN" run workflow.yaml > /dev/null 2>&1
kd env KDEPS_TELEMETRY=off "$KDEPS_BIN" run workflow.yaml > /dev/null 2>&1
if [ "$(count)" = "$BEFORE" ]; then
    test_passed "usage reports - DO_NOT_TRACK, a CI server and KDEPS_TELEMETRY=off send none"
else
    test_failed "usage reports - environment" "reports went from $BEFORE to $(count)"
fi

kd "$KDEPS_BIN" telemetry off > /dev/null 2>&1
kd "$KDEPS_BIN" run workflow.yaml > /dev/null 2>&1
if [ "$(count)" = "$BEFORE" ] && ! grep -q '"install"' "$TM_DIR/home/.kdeps/telemetry.json"; then
    test_passed "usage reports - kdeps telemetry off stops them and deletes the install number"
else
    test_failed "usage reports - off again" "reports went from $BEFORE to $(count)"
fi

echo ""
echo "Usage reports E2E tests complete."
