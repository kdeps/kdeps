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

# E2E tests for a chat that translates a text or a file: the file keeps its
# form, only new texts go to the model, a lost {name} is found, and a Word
# file keeps its look. The model is a stand-in on this computer.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing translations..."

WORK_DIR=$(mktemp -d)
SERVER_PID=""
trap '[ -n "$SERVER_PID" ] && kill "$SERVER_PID" 2>/dev/null; rm -rf "$WORK_DIR"' EXIT
mkdir -p "$WORK_DIR/project/resources"

# It writes the language and = before each text, changes {name} in one text
# to {naam}, and loses {day}. It writes down how many texts it got.
PYTHON=$(command -v python3 || command -v python)
"$PYTHON" -u -c '
import http.server, json, re, sys
class Model(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args): pass
    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        system, texts = body["messages"][0]["content"], json.loads(body["messages"][-1]["content"])
        language = re.search(r" into (\w+)", system).group(1)
        with open(sys.argv[1], "a") as log: log.write("%d\n" % len(texts))
        answer = {k: language + "=" + v.replace("{name}", "{naam}").replace("{day}", "") for k, v in texts.items()}
        out = json.dumps({"choices": [{"message": {"role": "assistant", "content": "Here:\n" + json.dumps(answer)}, "finish_reason": "stop"}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)
server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Model)
print(server.server_address[1], flush=True)
server.serve_forever()
' "$WORK_DIR/asked" > "$WORK_DIR/port" 2>/dev/null &
SERVER_PID=$!
for _ in $(seq 50); do [ -s "$WORK_DIR/port" ] && break; sleep 0.2; done
MODEL_URL="http://127.0.0.1:$(tr -d '\r\n' < "$WORK_DIR/port")"

cat > "$WORK_DIR/project/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: translations
  version: 1.0.0
  targetActionId: save
EOF
cat > "$WORK_DIR/project/en.json" <<'EOF'
{
  "title": "Shop",
  "a": {"hello": "Hi {name}", "count": 3}
}
EOF
cat > "$WORK_DIR/project/resources/translate.yaml" <<'EOF'
actionId: translate
flow:
  items: [nl, de]
chat:
  model: {name: test-model}
  context:
    prompt: "{{ file('en.json') }}"
  harness:
    output:
      translate:
        to: "{{ item }}"
        have: "{{ file(item + '.json') }}"
EOF
cat > "$WORK_DIR/project/resources/save.yaml" <<'EOF'
actionId: save
flow:
  requires: [translate]
  items: ["{{ get('translate') }}"]
component:
  name: write_file
  with:
    file_path: "{{ item.language }}.json"
    content: "{{ item.translation }}"
EOF
has() { # NAME TEXT OUTPUT
    if echo "$3" | tr -d '\r' | grep -qF -- "$2"; then
        test_passed "$1"
    else
        test_failed "$1" "$(echo "$3" | tail -12)"
    fi
}
run() { (cd "$WORK_DIR/project" && KDEPS_LLM_OVERRIDE_URL="$MODEL_URL" "$KDEPS_BIN" "$@" 2>&1); }

OUTPUT=$(run run)
WANT='{
  "title": "Dutch=Shop",
  "a": {"hello": "Dutch=Hi {name}", "count": 3}
}'
if [ "$(tr -d '\r' < "$WORK_DIR/project/nl.json")" = "$WANT" ] && grep -q "German=Shop" "$WORK_DIR/project/de.json"; then
    test_passed "Translate - two languages, and the file keeps its form"
else
    test_failed "Translate - two languages, and the file keeps its form" "$OUTPUT $(cat "$WORK_DIR/project/nl.json")"
fi

sed -i.bak 's/"title": "Shop",/"title": "Shop",\n  "new": "New",/' "$WORK_DIR/project/en.json"
: > "$WORK_DIR/asked"
run run > /dev/null
has "Translate - only the new text goes to the model" "1 1" "$(tr -d '\r' < "$WORK_DIR/asked" | tr '\n' ' ')"

cat > "$WORK_DIR/project/resources/save.yaml" <<'EOF'
actionId: save
apiResponse: {response: "{{ checkTranslation(file('en.json'), file('nl.json')) | pick('ok', 'texts') | toJSON }}"}
EOF
rm "$WORK_DIR/project/resources/translate.yaml"
has "checkTranslation - a file that is complete" '{"ok":true,"texts":3}' "$(run run)"

cat > "$WORK_DIR/project/resources/translate.yaml" <<'EOF'
actionId: translate
chat:
  model: {name: test-model}
  context:
    prompt: "# Open\n\nOn {day} we open, see [the page](/a/b).\n\n```\ncode\n```\n"
  harness: {output: {translate: nl}}
EOF
cat > "$WORK_DIR/project/resources/save.yaml" <<'EOF'
actionId: save
flow: {requires: [translate]}
apiResponse: {response: "{{ get('translate') | toJSON }}"}
EOF
OUTPUT=$(run run)
has "Translate - Markdown keeps its marks, its code and its links" '# Dutch=Open\n\nOn {day} we open, see [the page](/a/b).\n\n```\ncode\n```' "$OUTPUT"
has "Translate - check has a text that lost a name" '"reason":"it has no {day}"' "$OUTPUT"

cat > "$WORK_DIR/project/resources/make.yaml" <<'EOF'
actionId: make
component:
  name: word_write
  with: {file_path: a.docx, content: "# Offer\n\nA **big** bike"}
EOF
cat > "$WORK_DIR/project/resources/read.yaml" <<'EOF'
actionId: read
flow: {requires: [make]}
component:
  name: office_texts
  with: {file_path: a.docx}
EOF
cat > "$WORK_DIR/project/resources/translate.yaml" <<'EOF'
actionId: translate
flow: {requires: [read]}
chat:
  model: {name: test-model}
  context: {prompt: "{{ get('read').texts }}"}
  harness: {output: {translate: nl}}
EOF
cat > "$WORK_DIR/project/resources/write.yaml" <<'EOF'
actionId: write
flow: {requires: [translate]}
component:
  name: office_texts
  with:
    file_path: a.docx
    texts: "{{ fromJSON(get('translate').translation) }}"
    save_as: b.docx
EOF
cat > "$WORK_DIR/project/resources/save.yaml" <<'EOF'
actionId: save
flow: {requires: [write]}
component:
  name: office_texts
  with: {file_path: b.docx}
EOF
has "office_texts - a Word file in another language keeps its look" 'Dutch=A <1>big</1> bike' "$(run run)"

rm "$WORK_DIR/project/resources/"{make,read,write}.yaml
cat > "$WORK_DIR/project/resources/translate.yaml" <<'EOF'
actionId: translate
chat:
  model: {name: test-model}
  context: {prompt: Hello}
  harness: {output: {translate: {to: nl, format: jsn}, schema: {type: object}}}
EOF
OUTPUT=$(run validate workflow.yaml)
has "Translate - a format that is not there" 'there is no format "jsn"; did you mean "json"' "$OUTPUT"
has "Translate - translate and a schema" 'chat.harness.output.schema does not go with chat.harness.output.translate' "$OUTPUT"
