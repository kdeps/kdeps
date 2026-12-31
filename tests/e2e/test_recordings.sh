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

# E2E tests for recordings: the times and the subtitles that kdeps makes from
# the answer of a speech service (a stand-in on this computer), the transcript
# of a meeting, and the errors for a file that cannot be read.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing recordings and transcripts..."

WORK_DIR=$(mktemp -d)
SERVER_PID=""
trap '[ -n "$SERVER_PID" ] && kill "$SERVER_PID" 2>/dev/null; rm -rf "$WORK_DIR"' EXIT
mkdir -p "$WORK_DIR/project/resources"

PYTHON=$(command -v python3 || command -v python)
"$PYTHON" -u -c '
import http.server, json
class Speech(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args): pass
    def do_POST(self):
        body = self.rfile.read(int(self.headers["Content-Length"]))
        timed = b"verbose_json" in body or b"\r\nsrt\r\n" in body
        answer = {"text": "Good morning. The site is ready."}
        if timed:
            answer["segments"] = [{"start": 0, "end": 2, "text": " Good morning. The site"},
                                  {"start": 2, "end": 3, "text": " is ready."}]
        out = json.dumps(answer).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)
server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Speech)
print(server.server_address[1], flush=True)
server.serve_forever()
' > "$WORK_DIR/port" 2> /dev/null &
SERVER_PID=$!
for _ in $(seq 50); do [ -s "$WORK_DIR/port" ] && break; sleep 0.2; done
SERVICE="http://127.0.0.1:$(tr -d '\r\n' < "$WORK_DIR/port")/v1"

echo "RIFF" > "$WORK_DIR/project/talk.wav"
printf 'WEBVTT\n\n1\n00:00:01.000 --> 00:00:04.000\nAnn Lee: Hello.\n\n2\n00:01:20.000 --> 00:01:22.000\nBo: Bye.\n' \
    > "$WORK_DIR/project/meeting.vtt"
cat > "$WORK_DIR/project/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: recordings
  version: 1.0.0
  targetActionId: result
EOF
step() { # NAME COMPONENT WITH
    cat > "$WORK_DIR/project/resources/$1.yaml" <<EOF
actionId: $1
component:
  name: $2
  with: $3
EOF
}
step words transcribe_audio "{file: talk.wav, backend: local, baseURL: '$SERVICE'}"
step times transcribe_audio "{file: talk.wav, backend: local, baseURL: '$SERVICE', responseFormat: segments}"
step srt transcribe_audio "{file: talk.wav, backend: local, baseURL: '$SERVICE', responseFormat: srt}"
step meeting load_document "{source: meeting.vtt, sections: true}"
cat > "$WORK_DIR/project/resources/result.yaml" <<'EOF'
actionId: result
flow:
  requires: [words, times, srt, meeting]
apiResponse:
  response:
    words: "{{ output('words') }}"
    second: "{{ output('times')[1].text }} at {{ round(output('times')[1].start, 1) }}"
    srt: "{{ output('srt') }}"
    minute: "{{ fromJSON(output('meeting')).documents[1].metadata.time }}"
    meeting: "{{ transcriptText(transcript(file('meeting.vtt'))) }}"
    earlier: "{{ subtitles(transcript(file('meeting.vtt')), 'vtt', {shift: -1}) }}"
EOF

has() { # NAME TEXT OUTPUT
    if echo "$3" | grep -qF -- "$2"; then
        test_passed "$1"
    else
        test_failed "$1" "$(echo "$3" | tail -12)"
    fi
}
run() { (cd "$WORK_DIR/project" && KDEPS_COMPONENT_DIR= "$KDEPS_BIN" run 2>&1); }

OUTPUT=$(run)
has "Recordings - the text" '"words": "Good morning. The site is ready."' "$OUTPUT"
has "Recordings - a segment is a sentence" '"The site is ready. at 1.2"' "$OUTPUT"
has "Recordings - subtitles" '00:00:00,000 --> 00:00:01,' "$OUTPUT"
has "Recordings - each minute of a meeting" '"1:20"' "$OUTPUT"
has "Recordings - who said what when" '[0:01] Ann Lee: Hello.\n[1:20] Bo: Bye.' "$OUTPUT"
has "Recordings - move the times" '00:00:00.000 --> 00:00:03.000\n<v Ann Lee>Hello.</v>' "$OUTPUT"

step words transcribe_audio "{file: gone.wav, backend: local, baseURL: '$SERVICE'}"
has "Recordings - a file that is not there" 'there is no file' "$(run)"
