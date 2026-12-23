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

# E2E: chat bots against a fake Telegram and Slack (helpers/chat_services.py).
# The connector and listener assets of this checkout are used, with only the
# host of the service replaced.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing chat bots..."

if ! command -v python3 &> /dev/null || [ -z "${E2E_MOCK_LLM_LOG:-}" ]; then
    test_skipped "Chat bots - needs python3 and the mock LLM"
    return 0 2>/dev/null || exit 0
fi

BOT_DIR=$(mktemp -d)
BOT_PIDS=""
trap 'kill $BOT_PIDS 2>/dev/null; rm -rf "$BOT_DIR"' EXIT
CALLS="$BOT_DIR/calls.log"
: > "$CALLS"

SVC_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
SVC="http://127.0.0.1:$SVC_PORT"
python3 "$SCRIPT_DIR/helpers/chat_services.py" "$SVC_PORT" "$(to_native_path "$CALLS")" \
    > "$BOT_DIR/services.log" 2>&1 </dev/null &
BOT_PIDS=$!

cp -R "$KDEPS_ASSETS_SRC" "$BOT_DIR/assets"
for f in "$BOT_DIR"/assets/tools/telegram_*.yaml "$BOT_DIR"/assets/tools/slack_*.yaml; do
    sed -e "s#https://api.telegram.org#$SVC/telegram#" -e "s#https://slack.com/api#$SVC/slack#" "$f" > "$f.new" &&
        mv "$f.new" "$f"
done

# until_true COMMAND...: waits up to 30s for the command to work.
until_true() {
    for _ in $(seq 1 150); do
        "$@" > /dev/null 2>&1 && return 0
        sleep 0.2
    done
    return 1
}

push() { # <service> <json>
    command curl -s -X POST -H "Content-Type: application/json" -d "$2" "$SVC/push/$1" > /dev/null
}

# start_bot DIR LOG VAR=value...: kdeps run in DIR with its own home.
start_bot() {
    local dir=$1 log=$2
    shift 2
    (cd "$dir" && exec env HOME="$BOT_DIR/home" USERPROFILE="$(to_native_path "$BOT_DIR/home")" \
        KDEPS_ASSETS_SRC="$(to_native_path "$BOT_DIR/assets")" TELEGRAM_BOT_TOKEN="" TELEGRAM_TOKEN="" \
        "$@" "$KDEPS_BIN" run workflow.yaml) > "$log" 2>&1 </dev/null &
    BOT_PID=$!
    BOT_PIDS="$BOT_PIDS $BOT_PID"
}

stop_bot() {
    kill "$BOT_PID" 2>/dev/null
    wait "$BOT_PID" 2>/dev/null
}

mkdir -p "$BOT_DIR/home" "$BOT_DIR/telegram" "$BOT_DIR/slack"
until_true command curl -s "$SVC/ready"

cat > "$BOT_DIR/telegram/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: telegram-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  input:
    listen:
      - listener: telegram_updates
resources:
  - actionId: reply
    component:
      name: telegram_post
      with:
        path: sendMessage
        body:
          chat_id: "{{ input('message').chat.id }}"
          text: "you said {{ input('message').text }}"
YAML

# A wrong token: one clear line, not one for each poll.
start_bot "$BOT_DIR/telegram" "$BOT_DIR/bad.log" TELEGRAM_BOT_TOKEN=wrong
until_true grep -q "poll failed" "$BOT_DIR/bad.log"
sleep 5
stop_bot
if grep -qF "the service refused the credentials: check TELEGRAM_BOT_TOKEN" "$BOT_DIR/bad.log" &&
    [ "$(grep -c "poll failed" "$BOT_DIR/bad.log")" = 1 ]; then
    test_passed "Chat bots - a wrong Telegram token is logged once and names its variable"
else
    test_failed "Chat bots - a wrong Telegram token is logged once and names its variable" "$(tail -8 "$BOT_DIR/bad.log")"
fi

push telegram '{"update_id":5,"message":{"message_id":1,"chat":{"id":42},"text":"hi"}}'
start_bot "$BOT_DIR/telegram" "$BOT_DIR/telegram.log" TELEGRAM_BOT_TOKEN=good
if until_true grep -qF 'telegram/sendMessage {"chat_id":42,"text":"you said hi"}' "$CALLS"; then
    test_passed "Chat bots - Telegram: the bot answers a message in its chat"
else
    test_failed "Chat bots - Telegram: the bot answers a message in its chat" "$(tail -8 "$BOT_DIR/telegram.log")"
fi
LONG=$(python3 -c 'print("word " * 1000)')
push telegram "{\"update_id\":6,\"message\":{\"message_id\":2,\"chat\":{\"id\":43},\"text\":\"$LONG end.\"}}"
until_true grep -q '"chat_id":43.* end\.' "$CALLS"
if [ "$(grep -c '"chat_id":43' "$CALLS")" = 2 ]; then
    test_passed "Chat bots - Telegram: a long answer goes out in two messages"
else
    test_failed "Chat bots - Telegram: a long answer goes out in two messages" "$(tail -8 "$BOT_DIR/telegram.log" | cut -c1-300)"
fi
stop_bot


# One event from the command line, and evals with no token and no service.
bot() {
    (cd "$BOT_DIR/telegram" && env HOME="$BOT_DIR/home" USERPROFILE="$(to_native_path "$BOT_DIR/home")" \
        KDEPS_ASSETS_SRC="$(to_native_path "$BOT_DIR/assets")" TELEGRAM_BOT_TOKEN="${TOKEN:-}" TELEGRAM_TOKEN="" \
        "$KDEPS_BIN" "$@" 2>&1 </dev/null)
}
OUT=$(TOKEN=good bot run workflow.yaml --event '{"message":{"chat":{"id":44},"text":"try"}}')
if grep -qF '{"chat_id":44,"text":"you said try"}' "$CALLS"; then
    test_passed "Chat bots - kdeps run --event runs the bot once with an event"
else
    test_failed "Chat bots - kdeps run --event runs the bot once with an event" "$(echo "$OUT" | tail -8)"
fi
cat >> "$BOT_DIR/telegram/workflow.yaml" <<'YAML'
evals:
  - name: answers
    event: {message: {chat: {id: 45}, text: hi}}
    mock: {reply: {ok: true}}
    assert:
      steps:
        reply: {with: {body: {chat_id: 45, text: "you said hi"}}}
YAML
OUT=$(bot test workflow.yaml)
if echo "$OUT" | grep -qF "1 passed, 0 failed" && ! grep -qF '"chat_id":45' "$CALLS"; then
    test_passed "Chat bots - kdeps test runs an event with no token and sends nothing"
else
    test_failed "Chat bots - kdeps test runs an event with no token and sends nothing" "$(echo "$OUT" | tail -8)"
fi

# The telegram-bot template: it remembers a chat, and skips a photo. A chat
# without tools gets no note about a resumed session.
(cd "$BOT_DIR" && "$KDEPS_BIN" new tpl --template telegram-bot > /dev/null 2>&1 </dev/null)
start_bot "$BOT_DIR/tpl" "$BOT_DIR/tpl.log" TELEGRAM_BOT_TOKEN=good
push telegram '{"update_id":20,"message":{"message_id":20,"chat":{"id":50},"text":"BOT-FIRST"}}'
push telegram '{"update_id":21,"message":{"message_id":21,"chat":{"id":50},"photo":[]}}'
push telegram '{"update_id":22,"message":{"message_id":22,"chat":{"id":50},"text":"BOT-SECOND"}}'
until_true grep -q "skipped" "$BOT_DIR/tpl.log"
for _ in $(seq 1 150); do [ "$(grep -c '"chat_id":50' "$CALLS")" = 2 ] && break; sleep 0.2; done
if [ "$(grep -c '"chat_id":50' "$CALLS")" = 2 ] && grep -qF "[listen telegram_updates] skipped" "$BOT_DIR/tpl.log" &&
    grep "BOT-SECOND" "$E2E_MOCK_LLM_LOG" | grep "BOT-FIRST" | grep -vq "resumed from a saved session"; then
    test_passed "Chat bots - the telegram-bot template remembers the chat and skips a photo"
else
    test_failed "Chat bots - the telegram-bot template remembers the chat and skips a photo" "$(tail -8 "$BOT_DIR/tpl.log")"
fi
stop_bot

cat > "$BOT_DIR/slack/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: slack-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  input:
    listen:
      - listener: slack_events
resources:
  - actionId: wait
    component:
      name: python
      with:
        script: |
          import time
          time.sleep(4)
          print("ok")
  - actionId: reply
    flow:
      requires: [wait]
    component:
      name: slack_post
      with:
        path: chat.postMessage
        body:
          channel: "{{ input('channel') }}"
          text: "you said {{ input('text') }}"
YAML

slack_event() { # <envelope> <event fields>
    push slack "{\"envelope_id\":\"$1\",\"type\":\"events_api\",\"payload\":{\"event\":{$2}}}"
}

start_bot "$BOT_DIR/slack" "$BOT_DIR/slack.log" SLACK_APP_TOKEN=xapp-good SLACK_BOT_TOKEN=xoxb-good
until_true grep -q "socket/open" "$CALLS"
slack_event e1 '"type":"message","channel":"C1","ts":"1","user":"U1","text":"one"'
slack_event e2 '"type":"message","channel":"C1","ts":"2","subtype":"message_changed","message":{"text":"edited"}'
slack_event e3 '"type":"app_mention","channel":"C1","ts":"3","user":"U1","text":"two"'
until_true grep -qF '"envelope_id":"e3"' "$CALLS"
if grep -qF '"envelope_id":"e3"' "$CALLS" && ! grep -q "slack/chat.postMessage" "$CALLS"; then
    test_passed "Chat bots - Slack: messages are acknowledged while a run is in progress"
else
    test_failed "Chat bots - Slack: messages are acknowledged while a run is in progress" "$(cat "$CALLS")"
fi
until_true grep -qF '"text":"you said two"' "$CALLS"
if [ "$(grep "slack/chat.postMessage" "$CALLS" | tr -d '\r' | sed 's/.*"text":"\([^"]*\)".*/\1/' | tr '\n' ,)" = "you said one,you said two," ]; then
    test_passed "Chat bots - Slack: a message and a mention get an answer, an edit does not"
else
    test_failed "Chat bots - Slack: a message and a mention get an answer, an edit does not" "$(grep postMessage "$CALLS")"
fi
stop_bot

start_bot "$BOT_DIR/slack" "$BOT_DIR/slack-bad.log" SLACK_APP_TOKEN=xapp-bad SLACK_BOT_TOKEN=xoxb-good
if until_true grep -qF "Slack refused the call: invalid_auth (check SLACK_APP_TOKEN" "$BOT_DIR/slack-bad.log"; then
    test_passed "Chat bots - Slack: a wrong app token is named in the log"
else
    test_failed "Chat bots - Slack: a wrong app token is named in the log" "$(tail -8 "$BOT_DIR/slack-bad.log")"
fi
stop_bot
