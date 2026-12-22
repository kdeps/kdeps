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

# E2E: the chat web app of the tutorial (its own code blocks, taken from the
# docs page) and the chatgpt-clone example remember the conversation of each
# visitor. The clone also uses the model that the visitor picks, refuses one
# that is not in its list, and starts over for a new chat id.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing chat web apps..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Chat web app - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

CW_DIR=$(mktemp -d)
CW_LOG=$(mktemp)
CW_PID=""

# start_chat_app PROJECT: run PROJECT on a free port; sets CW_PORT and CW_PID.
start_chat_app() {
    CW_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
    sed -i.bak "s/portNum: 16395/portNum: $CW_PORT/" "$1/workflow.yaml"
    "$KDEPS_BIN" run "$1/workflow.yaml" > "$CW_LOG" 2>&1 &
    CW_PID=$!
    wait_for_kdeps_port "$CW_PORT" 40
}

stop_chat_app() {
    kill "$CW_PID" 2>/dev/null || true
    wait "$CW_PID" 2>/dev/null || true
}

# say JAR JSON: post one chat message as the visitor with this cookie jar.
say() {
    curl -s --max-time 60 -b "$CW_DIR/$1" -c "$CW_DIR/$1" -H "Content-Type: application/json" \
        -d "$2" "http://127.0.0.1:$CW_PORT/api/v1/chat"
}

# asked: the model and the user messages of the last model request.
asked() {
    python3 - "$E2E_MOCK_LLM_LOG" <<'PY'
import json, sys
body = json.loads(open(sys.argv[1], encoding="utf-8").read().splitlines()[-1])
said = [m["content"] for m in body["messages"] if m["role"] == "user"]
said = [c if isinstance(c, str) else "".join(p.get("text", "") for p in c) for c in said]
print(body["model"], "|", " / ".join(said), "| tools:", len(body.get("tools") or []))
PY
}

# expect NAME WANT GOT
expect() {
    if [ "$2" = "$3" ]; then
        test_passed "Chat web app - $1"
    else
        test_failed "Chat web app - $1" "want: $2, got: $3"
    fi
}

# The tutorial: write each code block that names its file.
python3 - "$PROJECT_ROOT/docs/v2/reference/examples/chat-web-app.md" "$CW_DIR/tutorial" <<'PY'
import os, re, sys
text = open(sys.argv[1], encoding="utf-8").read()
for name in ("workflow.yaml", "resources/chat.yaml", "public/index.html"):
    block = re.search(r"Create `%s`:.*?```\w+\n(.*?)```" % re.escape(name), text, re.S).group(1)
    path = os.path.join(sys.argv[2], name)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    open(path, "w", encoding="utf-8").write(block)
PY
if start_chat_app "$CW_DIR/tutorial"; then
    say ana '{"message": "My name is Ana."}' > /dev/null
    REPLY=$(say ana '{"message": "What is my name?"}')
    expect "tutorial remembers the conversation" \
        "llama3.2:1b | My name is Ana. / What is my name? | tools: 0" "$(asked)"
    expect "tutorial answers with the reply" "MOCK REPLY" \
        "$(echo "$REPLY" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["reply"])' 2>&1)"
    say ben '{"message": "What is my name?"}' > /dev/null
    expect "tutorial keeps visitors apart" "llama3.2:1b | What is my name? | tools: 0" "$(asked)"
    expect "tutorial names the cause of an error" "message cannot be empty" \
        "$(say ana '{"message": ""}' | python3 -c 'import json,sys; b=json.load(sys.stdin); print("message cannot be empty" if not b["success"] and "message cannot be empty" in json.dumps(b["error"]) else b)' 2>&1)"
else
    fail_server_startup "Chat web app - tutorial" "$CW_LOG"
fi
stop_chat_app

cp -r "$PROJECT_ROOT/examples/chatgpt-clone" "$CW_DIR/clone"
if start_chat_app "$CW_DIR/clone"; then
    say cho '{"message": "My name is Cho.", "chatId": "one"}' > /dev/null
    say cho '{"message": "What is my name?", "chatId": "one", "model": "qwen3.5:2b"}' > /dev/null
    expect "clone remembers and uses the picked model" \
        "qwen3.5:2b | My name is Cho. / What is my name? | tools: 0" "$(asked)"
    say cho '{"message": "What is my name?", "chatId": "two"}' > /dev/null
    expect "clone starts over for a new chat" "llama3.2:1b | What is my name? | tools: 0" "$(asked)"
    expect "clone refuses a model outside its list" "400" \
        "$(curl -s -o /dev/null -w '%{http_code}' --max-time 20 -H "Content-Type: application/json" \
            -d '{"message": "hi", "model": "http://example.com/x"}' "http://127.0.0.1:$CW_PORT/api/v1/chat")"
else
    fail_server_startup "Chat web app - clone" "$CW_LOG"
fi
stop_chat_app
rm -rf "$CW_DIR" "$CW_LOG"
