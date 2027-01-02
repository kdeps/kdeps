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

# E2E tests for examples/sort-email, with a small IMAP server

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing sort-email example..."

SE_DIR="$PROJECT_ROOT/examples/sort-email"
if SE_OUT=$(env -u EMAIL_ADDRESS -u EMAIL_PASSWORD "$KDEPS_BIN" test "$SE_DIR" 2>&1) &&
    grep -q "2 passed, 0 failed" <<< "$SE_OUT"; then
    test_passed "sort-email - its evals pass with no mailbox"
else
    test_failed "sort-email - its evals pass with no mailbox" "$(tail -5 <<< "$SE_OUT")"
fi

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "sort-email - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

SE_TMP=$(mktemp -d)
SE_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')
# One email with the id 7 in INBOX. It writes each command to its log.
python3 - "$SE_PORT" > "$SE_TMP/imap.log" 2>&1 <<'PY' &
import re, socketserver, sys
class H(socketserver.StreamRequestHandler):
    def handle(self):
        def say(t): self.wfile.write((t + "\r\n").encode())
        say("* OK ready")
        mail = "From: Power <bills@power.example>\r\nSubject: Your invoice\r\nMessage-ID: <7@power.example>\r\n\r\nYou pay 80 euros."
        for raw in self.rfile:
            line = raw.decode().strip()
            print(line, flush=True)
            tag, cmd = line.split(" ", 1)
            if cmd.startswith("CAPABILITY"): say("* CAPABILITY IMAP4rev1 MOVE")
            elif cmd.startswith("UID SEARCH"): say("* SEARCH 7")
            elif cmd.startswith("UID FETCH"):
                if "BODY" in cmd:
                    say("* 1 FETCH (UID 7 FLAGS () BODY[] {%d}" % len(mail)); self.wfile.write((mail + ")\r\n").encode())
                else: say("* 1 FETCH (UID 7 FLAGS ())")
            elif re.match("SELECT|EXAMINE", cmd): say("* 1 EXISTS")
            elif cmd.startswith("LOGOUT"): say("* BYE"); say(tag + " OK"); return
            say(tag + " OK done")
socketserver.ThreadingTCPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
PY
SE_PID=$!
cp -r "$SE_DIR" "$SE_TMP/my-email"
sleep 1
SE_OUT=$(cd "$SE_TMP/my-email" && EMAIL_ADDRESS=me@example.com EMAIL_PASSWORD=none IMAP_HOST=127.0.0.1 IMAP_PORT="$SE_PORT" \
    "$KDEPS_BIN" run --tick inbox 2>&1)
if grep -qF "Bills <- bills@power.example: Your invoice" <<< "$SE_OUT" && grep -q 'UID MOVE 7 "Bills"' "$SE_TMP/imap.log"; then
    test_passed "sort-email - moves the email to the folder that the model chooses"
else
    test_failed "sort-email - moves the email" "$(tail -5 <<< "$SE_OUT"; cat "$SE_TMP/imap.log")"
fi
kill "$SE_PID" 2>/dev/null
wait "$SE_PID" 2>/dev/null
rm -rf "$SE_TMP"
echo ""
