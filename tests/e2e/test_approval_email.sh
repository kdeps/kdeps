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
# E2E: with approval email set (SMTP host and a recipient), a step that waits
# for approval emails the person: the approval name, kdeps approve/reject, and with
# link_url, a link to a page with Approve and Reject buttons. GET shows the
# question and answers nothing; the POST of a button answers it. A fake SMTP
# server on localhost receives the mail.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing approval email..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "approval email - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

AE_DIR=$(mktemp -d)
AE_PID=""
AE_SMTP=""
trap 'kill $AE_PID $AE_SMTP 2>/dev/null; [ -n "${AE_KEEP:-}" ] || rm -rf "$AE_DIR"' EXIT
free_port() { python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])'; }
HP=$(free_port)
SP=$(free_port)
mkdir -p "$AE_DIR/proj/resources" "$AE_DIR/home" "$AE_DIR/data" "$AE_DIR/mail"

# A fake SMTP server: each message goes to mail/<n>.eml.
cat > "$AE_DIR/smtp.py" <<'PY'
import socket, sys, os, threading
port, out = int(sys.argv[1]), sys.argv[2]
srv = socket.socket(); srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
srv.bind(("127.0.0.1", port)); srv.listen(5)
n = [0]
def serve(c):
    f = c.makefile("rb"); w = lambda s: c.sendall((s + "\r\n").encode())
    w("220 fake")
    while True:
        line = f.readline()
        if not line: return
        cmd = line.strip().upper()
        if cmd == b"DATA":
            w("354 go"); data = []
            while True:
                l = f.readline()
                if not l or l == b".\r\n": break
                data.append(l)
            n[0] += 1
            with open(os.path.join(out, "%d.eml" % n[0]), "wb") as fh: fh.write(b"".join(data))
            w("250 queued")
        elif cmd == b"QUIT":
            w("221 bye"); c.close(); return
        else:
            w("250 ok")
while True:
    c, _ = srv.accept(); threading.Thread(target=serve, args=(c,), daemon=True).start()
PY
python3 "$AE_DIR/smtp.py" "$SP" "$(to_native_path "$AE_DIR/mail")" > /dev/null 2>&1 &
AE_SMTP=$!

cat > "$AE_DIR/proj/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: deploy
  version: "1.0.0"
  targetActionId: deploy
deploy:
  input:
    listen:
      - id: hook
        webhook: {addr: "127.0.0.1:${HP}", path: /deploy}
  scale: {min: 1, max: 1}
YAML
cat > "$AE_DIR/proj/resources/deploy.yaml" <<'YAML'
actionId: deploy
name: Deploy
approval:
  name: deploy-prod
  message: "Deploy {{ input('version') }}?"
  timeout: 30s
apiResponse:
  success: true
  response:
    deployed: "{{ input('version') }}"
YAML
# approval_email in config.yaml: the same settings as KDEPS_SMTP_* env vars.
cat > "$AE_DIR/home/.kdeps-config.yaml" <<YAML
approval_email:
  to: ops@example.com
  from: kdeps@example.com
  link_url: http://127.0.0.1:${HP}
  smtp_host: 127.0.0.1
  smtp_port: ${SP}
YAML
mkdir -p "$AE_DIR/home/.kdeps"
mv "$AE_DIR/home/.kdeps-config.yaml" "$AE_DIR/home/.kdeps/config.yaml"

B="http://127.0.0.1:${HP}"
(cd "$AE_DIR/proj" && HOME="$AE_DIR/home" USERPROFILE="$(to_native_path "$AE_DIR/home")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$AE_DIR/home/.kdeps/config.yaml")" \
    KDEPS_DATA_DIR="$(to_native_path "$AE_DIR/data")" "$KDEPS_BIN" run workflow.yaml >> "$AE_DIR/run.log" 2>&1) &
AE_PID=$!
up=""
for _ in $(seq 1 100); do
    [ "$(command curl -s -o /dev/null -w '%{http_code}' --max-time 1 "$B/_kdeps/runs/none")" = "404" ] && up=1 && break
    sleep 0.2
done
if [ -z "$up" ]; then
    test_failed "approval email - kdeps run starts" "$(tail -20 "$AE_DIR/run.log")"
    return 0 2>/dev/null || exit 0
fi

start_run() {
    command curl -s --max-time 10 -H 'Content-Type: application/json' -d "{\"version\":\"$1\"}" "$B/deploy" \
        | python3 -c 'import json,sys;print(json.load(sys.stdin)["run"])' 2>/dev/null
}
field() { command curl -s --max-time 10 "$B/_kdeps/runs/$1" | python3 -c "import json,sys;d=json.load(sys.stdin);print($2)" 2>/dev/null; }
wait_state() {
    for _ in $(seq 1 75); do
        [ "$(field "$1" 'd["state"]')" = "$2" ] && return 0
        sleep 0.2
    done
    return 1
}
# mail_text N: the decoded body of the Nth email.
mail_text() {
    for _ in $(seq 1 50); do
        [ -s "$AE_DIR/mail/$1.eml" ] && break
        sleep 0.2
    done
    python3 -c 'import email,sys;m=email.message_from_binary_file(open(sys.argv[1],"rb"));print("Subject:",m["Subject"]);print(m.get_payload(decode=True).decode())' \
        "$AE_DIR/mail/$1.eml" 2>/dev/null
}

A=$(start_run v1)
wait_state "$A" waiting
MAIL=$(mail_text 1)
LINK=$(echo "$MAIL" | grep -o "http://127.0.0.1:${HP}/_kdeps/approvals/[^ ]*" | head -1)
if echo "$MAIL" | grep -q "Subject: kdeps deploy: approve deploy-prod?" && ! echo "$MAIL" | grep -q "Deploy v1?" \
    && echo "$MAIL" | grep -q "kdeps approve " && [ -n "$LINK" ]; then
    test_passed "approval email - the waiting step emails the approval, the commands and a link (not the request data)"
else
    test_failed "approval email - email" "mail=$MAIL $(tail -10 "$AE_DIR/run.log")"
fi

PAGE=$(command curl -s --max-time 10 "$LINK")
if echo "$PAGE" | grep -q "Deploy v1?" && echo "$PAGE" | grep -q 'value="approve"' \
    && [ "$(field "$A" 'd["state"]')" = "waiting" ]; then
    test_passed "approval email - the link shows the question and answers nothing"
else
    test_failed "approval email - page" "page=$PAGE state=$(field "$A" 'd["state"]')"
fi
BAD=$(command curl -s -o /dev/null -w '%{http_code}' --max-time 10 -X POST -d "sig=00&decision=approve" "${LINK%%\?*}")
SIG=${LINK##*sig=}
OK=$(command curl -s -o /dev/null -w '%{http_code}' --max-time 10 -X POST -d "sig=${SIG}&decision=approve" "$LINK")
if [ "$BAD" = "404" ] && [ "$OK" = "200" ] && wait_state "$A" "done" \
    && [ "$(field "$A" 'd["result"]["deployed"]')" = "v1" ]; then
    test_passed "approval email - Approve on the page runs the step; a bad signature does nothing"
else
    test_failed "approval email - approve" "bad=$BAD ok=$OK $(command curl -s "$B/_kdeps/runs/$A")"
fi

R=$(start_run v2)
wait_state "$R" waiting
RLINK=$(mail_text 2 | grep -o "http://127.0.0.1:${HP}/_kdeps/approvals/[^ ]*" | head -1)
RSIG=${RLINK##*sig=}
RJ=$(command curl -s -o /dev/null -w '%{http_code}' --max-time 10 -X POST -d "sig=${RSIG}&decision=reject" "$RLINK")
AGAIN=$(command curl -s -o /dev/null -w '%{http_code}' --max-time 10 -X POST -d "sig=${RSIG}&decision=approve" "$RLINK")
if [ "$RJ" = "200" ] && wait_state "$R" failed && field "$R" 'd["error"]' | grep -q "rejected" && [ "$AGAIN" = "409" ]; then
    test_passed "approval email - Reject on the page fails the run, and it cannot be answered twice"
else
    test_failed "approval email - reject" "rj=$RJ again=$AGAIN $(command curl -s "$B/_kdeps/runs/$R")"
fi

kill "$AE_PID" 2>/dev/null
pkill -P "$AE_PID" 2>/dev/null || true
wait "$AE_PID" 2>/dev/null || true

# The same on an API route (deploy.apiServer), with the settings from env
# vars only: the API router must serve the page as HTML, not escaped text.
# link_url holds {port}: the email links to the port this workflow serves.
AP=$(free_port)
mkdir -p "$AE_DIR/api/resources"
cat > "$AE_DIR/api/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: ship
  version: "1.0.0"
  targetActionId: ship
deploy:
  apiServer:
    hostIp: 127.0.0.1
    portNum: ${AP}
    routes:
      - {path: /ship, methods: [POST]}
YAML
cat > "$AE_DIR/api/resources/ship.yaml" <<'YAML'
actionId: ship
name: Ship
approval:
  name: ship-it
  message: "Ship 2+2 <now>?"
  timeout: 30s
apiResponse:
  success: true
  response:
    shipped: true
YAML
A="http://127.0.0.1:${AP}"
(cd "$AE_DIR/api" && HOME="$AE_DIR/home" USERPROFILE="$(to_native_path "$AE_DIR/home")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$AE_DIR/none.yaml")" \
    KDEPS_SMTP_HOST=127.0.0.1 KDEPS_SMTP_PORT="$SP" KDEPS_APPROVAL_EMAIL_TO=ops@example.com \
    KDEPS_APPROVAL_EMAIL_LINK_URL="http://127.0.0.1:{port}" \
    KDEPS_DATA_DIR="$(to_native_path "$AE_DIR/data")" "$KDEPS_BIN" run workflow.yaml >> "$AE_DIR/api.log" 2>&1) &
AE_PID=$!
up=""
for _ in $(seq 1 100); do
    [ "$(command curl -s -o /dev/null -w '%{http_code}' --max-time 1 "$A/health")" = "200" ] && up=1 && break
    sleep 0.2
done
command curl -s --max-time 30 -H "Authorization: Bearer ${KDEPS_API_AUTH_TOKEN:-}" -H 'Content-Type: application/json' \
    -X POST -d '{}' "$A/ship" > "$AE_DIR/ship.json" 2>/dev/null &
SHIP=$!
ALINK=$(mail_text 3 | grep -o "http://127.0.0.1:${AP}/_kdeps/approvals/[^ ]*" | head -1)
APAGE=$(command curl -s --max-time 10 -D "$AE_DIR/page.h" "$ALINK")
if [ -n "$up" ] && echo "$APAGE" | grep -q '<!DOCTYPE html>' && echo "$APAGE" | grep -q 'Ship 2&#43;2 &lt;now&gt;?' \
    && ! echo "$APAGE" | grep -q '&amp;' \
    && grep -qi "form-action 'self'" "$AE_DIR/page.h"; then
    test_passed "approval email - on an API route the page is HTML that the browser can post"
else
    test_failed "approval email - API route page" "up=$up link=$ALINK page=$(echo "$APAGE" | head -5) $(tail -10 "$AE_DIR/api.log")"
fi
if mail_text 3 | grep -q '^Workflow: ship' && mail_text 3 | grep -q '^Machine: ' \
    && mail_text 3 | grep -q '^Subject: kdeps ship: approve ship-it?'; then
    test_passed "approval email - the email names the workflow and the machine"
else
    test_failed "approval email - workflow and machine" "$(mail_text 3 | head -20)"
fi
if grep -qF "Approval email: to ops@example.com" "$AE_DIR/api.log" \
    && grep -qF "links to http://127.0.0.1:${AP}" "$AE_DIR/api.log"; then
    test_passed "approval email - kdeps run says where approval emails go"
else
    test_failed "approval email - kdeps run line" "$(head -30 "$AE_DIR/api.log")"
fi
ASIG=${ALINK##*sig=}
AOK=$(command curl -s -o /dev/null -w '%{http_code}' --max-time 10 -X POST -d "sig=${ASIG}&decision=approve" "$ALINK")
wait "$SHIP" 2>/dev/null
if [ "$AOK" = "200" ] && grep -q '"shipped":true' "$AE_DIR/ship.json"; then
    test_passed "approval email - Approve on the page answers the waiting API call"
else
    test_failed "approval email - API route approve" "ok=$AOK resp=$(cat "$AE_DIR/ship.json")"
fi
kill "$AE_PID" 2>/dev/null
pkill -P "$AE_PID" 2>/dev/null || true
wait "$AE_PID" 2>/dev/null || true

# A link_url on this machine with another port warns at start: the links
# would reach another kdeps, or nothing.
(cd "$AE_DIR/api" && HOME="$AE_DIR/home" USERPROFILE="$(to_native_path "$AE_DIR/home")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$AE_DIR/none.yaml")" \
    KDEPS_SMTP_HOST=127.0.0.1 KDEPS_SMTP_PORT="$SP" KDEPS_APPROVAL_EMAIL_TO=ops@example.com \
    KDEPS_APPROVAL_EMAIL_LINK_URL="http://localhost:1" \
    KDEPS_DATA_DIR="$(to_native_path "$AE_DIR/data")" timeout 15 "$KDEPS_BIN" run workflow.yaml > "$AE_DIR/warn.log" 2>&1) &
AE_PID=$!
for _ in $(seq 1 60); do
    grep -q 'Server ready\|serves on port' "$AE_DIR/warn.log" 2>/dev/null && break
    sleep 0.2
done
if grep -qF "serves on port ${AP}" "$AE_DIR/warn.log" && grep -qF '{port}' "$AE_DIR/warn.log"; then
    test_passed "approval email - a link_url with another local port warns at start"
else
    test_failed "approval email - link_url port warning" "$(head -30 "$AE_DIR/warn.log")"
fi
if grep -qF 'has no from address' "$AE_DIR/warn.log" && grep -qF 'approval_email.from' "$AE_DIR/warn.log"; then
    test_passed "approval email - no from address warns at start"
else
    test_failed "approval email - from warning" "$(head -30 "$AE_DIR/warn.log")"
fi
kill "$AE_PID" 2>/dev/null
pkill -P "$AE_PID" 2>/dev/null || true
wait "$AE_PID" 2>/dev/null || true

# kdeps doctor connects to the SMTP server and sends nothing; a server that
# is not there fails the check with the fix.
DOC_OK=$(HOME="$AE_DIR/home" USERPROFILE="$(to_native_path "$AE_DIR/home")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$AE_DIR/none.yaml")" \
    KDEPS_SMTP_HOST=127.0.0.1 KDEPS_SMTP_PORT="$SP" KDEPS_APPROVAL_EMAIL_TO=ops@example.com \
    KDEPS_APPROVAL_EMAIL_FROM=kdeps@example.com "$KDEPS_BIN" doctor --verbose 2>&1)
DOC_WARN=$(HOME="$AE_DIR/home" USERPROFILE="$(to_native_path "$AE_DIR/home")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$AE_DIR/none.yaml")" \
    KDEPS_SMTP_HOST=127.0.0.1 KDEPS_SMTP_PORT="$SP" KDEPS_APPROVAL_EMAIL_TO=ops@example.com \
    "$KDEPS_BIN" doctor 2>&1)
BADP=$(free_port)
DOC_BAD=$(HOME="$AE_DIR/home" USERPROFILE="$(to_native_path "$AE_DIR/home")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$AE_DIR/none.yaml")" \
    KDEPS_SMTP_HOST=127.0.0.1 KDEPS_SMTP_PORT="$BADP" KDEPS_APPROVAL_EMAIL_TO=ops@example.com \
    "$KDEPS_BIN" doctor 2>&1)
MAILS=$(ls "$AE_DIR/mail" | wc -l)
if echo "$DOC_OK" | grep -q 'PASS.*Approval email.*no mail sent' && echo "$DOC_BAD" | grep -q 'FAIL.*Approval email' \
    && echo "$DOC_BAD" | grep -qF 'approval_email'; then
    test_passed "approval email - kdeps doctor checks the SMTP server and sends no mail ($MAILS mails)"
else
    test_failed "approval email - kdeps doctor" "ok=$(echo "$DOC_OK" | grep -i approval) bad=$(echo "$DOC_BAD" | grep -i -A1 approval)"
fi
if echo "$DOC_WARN" | grep -q 'WARN.*Approval email.*no from address' \
    && echo "$DOC_WARN" | grep -qF 'approval_email: from'; then
    test_passed "approval email - kdeps doctor warns when there is no from address"
else
    test_failed "approval email - kdeps doctor from warning" "$(echo "$DOC_WARN" | grep -i -A1 approval)"
fi

echo ""
echo "approval email E2E tests complete."
