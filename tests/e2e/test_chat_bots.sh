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

# E2E: chat bots against a fake Telegram, Slack and Discord (helpers/chat_services.py).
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
for f in "$BOT_DIR"/assets/tools/telegram_*.yaml "$BOT_DIR"/assets/tools/slack_*.yaml "$BOT_DIR"/assets/tools/discord_*.yaml; do
    sed -e "s#https://api.telegram.org#$SVC/telegram#" -e "s#https://slack.com/api#$SVC/slack#" \
        -e "s#https://discord.com/api/v10#$SVC/discord#" "$f" > "$f.new" &&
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
# A photo that a user sends: telegram_file saves the largest size of it.
mkdir -p "$BOT_DIR/photo"
cat > "$BOT_DIR/photo/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: telegram-photo-e2e
  version: "1.0.0"
  targetActionId: reply
deploy:
  input:
    listen:
      - listener: telegram_updates
resources:
  - actionId: photo
    validations:
      skip:
        - "len(input('message')?.photo ?? []) == 0"
    component:
      name: telegram_file
      with:
        file_id: "{{ last(input('message').photo).file_id }}"
        outputFile: got/photo.jpg
  - actionId: llm
    flow:
      requires: [photo]
    chat:
      model: {name: llama3.2:1b}
      context:
        prompt: "{{ input('message')?.caption ?? input('message')?.text ?? 'PHOTO-E2E what is in this picture?' }}"
        files:
          - "{{ get('photo') ?? '' }}"
  - actionId: reply
    flow:
      requires: [llm]
    component:
      name: telegram_post
      with:
        path: sendMessage
        body:
          chat_id: "{{ input('message').chat.id }}"
          text: "{{ get('llm').message.content }} for {{ get('photo') ?? 'no photo' }}"
YAML
photo_bot() {
    (cd "$BOT_DIR/photo" && env HOME="$BOT_DIR/home" USERPROFILE="$(to_native_path "$BOT_DIR/home")" \
        KDEPS_ASSETS_SRC="$(to_native_path "$BOT_DIR/assets")" TELEGRAM_BOT_TOKEN=good TELEGRAM_TOKEN="" \
        "$KDEPS_BIN" run workflow.yaml --event "$1" 2>&1 </dev/null)
}
OUT=$(photo_bot '{"message":{"chat":{"id":46},"photo":[{"file_id":"SMALL","width":90},{"file_id":"BIG","width":1280}]}}')
if grep -qF 'telegram/file photos/BIG.jpg' "$CALLS" && grep -qF '{"chat_id":46,"text":"MOCK REPLY for got/photo.jpg"}' "$CALLS" &&
    grep -q 'JPEG of photos/BIG.jpg' "$BOT_DIR/photo/got/photo.jpg" &&
    grep 'PHOTO-E2E' "$E2E_MOCK_LLM_LOG" | grep -q 'data:image/jpeg;base64,'; then
    test_passed "Chat bots - Telegram: telegram_file saves the photo that a user sent"
else
    test_failed "Chat bots - Telegram: telegram_file saves the photo that a user sent" "$(echo "$OUT" | tail -8)"
fi
OUT=$(photo_bot '{"message":{"chat":{"id":48},"text":"PHOTO-E2E only text"}}')
if grep -qF '{"chat_id":48,"text":"MOCK REPLY for no photo"}' "$CALLS"; then
    test_passed "Chat bots - Telegram: the same bot answers a message without a photo"
else
    test_failed "Chat bots - Telegram: the same bot answers a message without a photo" "$(echo "$OUT" | tail -8)"
fi
# A bot that answers with a chart: chart_write makes the picture, and
# telegram_send_file sends it as a photo (a .pdf goes as a document).
mkdir -p "$BOT_DIR/chart"
cat > "$BOT_DIR/chart/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: telegram-chart-e2e
  version: "1.0.0"
  targetActionId: document
deploy:
  input:
    listen:
      - listener: telegram_updates
resources:
  - actionId: chart
    component:
      name: chart_write
      with:
        file_path: out/sales.png
        type: bar
        title: Sales
        labels: [Jan, Feb, Mar]
        values: [120, 150, 90]
  - actionId: send
    flow:
      requires: [chart]
    component:
      name: telegram_send_file
      with:
        chat_id: "{{ input('message').chat.id }}"
        file_path: "{{ get('chart').file_path }}"
        caption: "Sales by month"
        reply_to: "{{ input('message').message_id }}"
  - actionId: document
    flow:
      requires: [send]
    component:
      name: telegram_send_file
      with:
        chat_id: "{{ input('message').chat.id }}"
        file_path: "{{ get('chart').file_path }}"
        as: document
YAML
OUT=$(cd "$BOT_DIR/chart" && env HOME="$BOT_DIR/home" USERPROFILE="$(to_native_path "$BOT_DIR/home")" \
    KDEPS_ASSETS_SRC="$(to_native_path "$BOT_DIR/assets")" TELEGRAM_BOT_TOKEN=good TELEGRAM_TOKEN="" \
    "$KDEPS_BIN" run workflow.yaml --event '{"message":{"message_id":5,"chat":{"id":52},"text":"chart"}}' 2>&1 </dev/null)
if grep -qF 'telegram/sendPhoto caption=Sales by month chat_id=52 reply_parameters={"message_id": 5} photo=@sales.png' "$CALLS" &&
    grep -qF 'telegram/sendDocument chat_id=52 document=@sales.png' "$CALLS"; then
    test_passed "Chat bots - Telegram: telegram_send_file sends a chart as a photo and as a document"
else
    test_failed "Chat bots - Telegram: telegram_send_file sends a chart as a photo and as a document" "$(echo "$OUT" | tail -8; grep 'telegram/send[PD]' "$CALLS" | tail -3)"
fi
# The same chart goes to Slack (three calls: ask for an address, send the file
# there, share it in the thread) and to Discord (one call).
mkdir -p "$BOT_DIR/sendfile"
cat > "$BOT_DIR/sendfile/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: send-file-e2e
  version: "1.0.0"
  targetActionId: discord
deploy:
  input:
    listen:
      - listener: slack_events
resources:
  - actionId: chart
    component:
      name: chart_write
      with:
        file_path: out/sales.png
        type: bar
        labels: [Jan, Feb, Mar]
        values: [120, 150, 90]
  - actionId: slack
    flow:
      requires: [chart]
    component:
      name: slack_send_file
      with:
        channel: "{{ input('channel') }}"
        file_path: "{{ get('chart').file_path }}"
        comment: "Sales by month"
        thread_ts: "{{ input('thread_ts') ?? input('ts') }}"
  - actionId: discord
    flow:
      requires: [slack]
    component:
      name: discord_send_file
      with:
        channel_id: "77"
        file_path: "{{ get('chart').file_path }}"
        content: "Sales by month"
        reply_to: "55"
YAML
send_file_bot() { # <event json>
    (cd "$BOT_DIR/sendfile" && env HOME="$BOT_DIR/home" USERPROFILE="$(to_native_path "$BOT_DIR/home")" \
        KDEPS_ASSETS_SRC="$(to_native_path "$BOT_DIR/assets")" SLACK_BOT_TOKEN=xoxb-good SLACK_TOKEN="" \
        DISCORD_BOT_TOKEN=good "$KDEPS_BIN" run workflow.yaml --event "$1" 2>&1 </dev/null)
}
OUT=$(send_file_bot '{"channel":"C1","ts":"4.5","text":"chart"}')
SIZE=$(wc -c < "$BOT_DIR/sendfile/out/sales.png" 2>/dev/null | tr -d ' ')
if grep -qF "slack/files.getUploadURLExternal filename=sales.png&length=$SIZE" "$CALLS" &&
    grep -qF 'slack/upload/F9 file=@sales.png' "$CALLS" &&
    grep -qF 'slack/files.completeUploadExternal files=%5B%7B%22id%22%3A%22F9%22%2C%22title%22%3A%22sales.png%22%7D%5D&channel_id=C1&initial_comment=Sales+by+month&thread_ts=4.5' "$CALLS"; then
    test_passed "Chat bots - Slack: slack_send_file sends a chart to the thread in three calls"
else
    test_failed "Chat bots - Slack: slack_send_file sends a chart to the thread in three calls" "$(echo "$OUT" | tail -8; grep 'slack/\(files\|upload\)' "$CALLS" | tail -4)"
fi
if grep -qF 'discord/channels/77/messages payload_json={"content": "Sales by month", "message_reference": {"message_id": "55"}} files[0]=@sales.png' "$CALLS"; then
    test_passed "Chat bots - Discord: discord_send_file sends a chart with its text in one call"
else
    test_failed "Chat bots - Discord: discord_send_file sends a chart with its text in one call" "$(echo "$OUT" | tail -8; grep 'discord/' "$CALLS" | tail -3)"
fi
OUT=$(send_file_bot '{"channel":"general","ts":"4.6","text":"chart"}')
if echo "$OUT" | grep -qF "Slack refused the call: channel_not_found (channel is the ID of the channel"; then
    test_passed "Chat bots - Slack: a channel name in slack_send_file is an error that asks for the ID"
else
    test_failed "Chat bots - Slack: a channel name in slack_send_file is an error that asks for the ID" "$(echo "$OUT" | tail -8)"
fi
OUT=$(photo_bot '{"message":{"chat":{"id":47},"photo":[{"file_id":"gone"}]}}')
if echo "$OUT" | grep -qF "wrong file_id or the file is temporarily unavailable" && ! grep -qF '"chat_id":47' "$CALLS"; then
    test_passed "Chat bots - Telegram: a file that Telegram no longer has is an error with its reason"
else
    test_failed "Chat bots - Telegram: a file that Telegram no longer has is an error with its reason" "$(echo "$OUT" | tail -8)"
fi


# A file of a Slack message: an http_request step with the token saves it.
mkdir -p "$BOT_DIR/slackfile"
cat > "$BOT_DIR/slackfile/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: slack-file-e2e
  version: "1.0.0"
  targetActionId: answer
deploy:
  input:
    listen:
      - listener: slack_events
resources:
  - actionId: photo
    component:
      name: http_request
      with:
        method: GET
        url: "{{ input('files')[0].url_private }}"
        headers:
          Authorization: "Bearer {{ secret('slack_token') }}"
        saveTo: "photos/{{ input('files')[0].id }}.jpg"
  - actionId: answer
    flow:
      requires: [photo]
    apiResponse:
      response:
        saved: "{{ get('photo').savedTo }}"
YAML
OUT=$(cd "$BOT_DIR/slackfile" && env HOME="$BOT_DIR/home" USERPROFILE="$(to_native_path "$BOT_DIR/home")" \
    KDEPS_SECRET_SLACK_TOKEN=xoxb-good "$KDEPS_BIN" run workflow.yaml \
    --event "{\"channel\":\"C1\",\"files\":[{\"id\":\"F7\",\"url_private\":\"$SVC/slack/files-pri/F7\"}]}" 2>&1 </dev/null)
if echo "$OUT" | grep -q '"saved": ".*F7.jpg"' && grep -q '"ok": true' "$BOT_DIR/slackfile/photos/F7.jpg"; then
    test_passed "Chat bots - Slack: an http_request step with the token saves a file of a message"
else
    test_failed "Chat bots - Slack: an http_request step with the token saves a file of a message" "$(echo "$OUT" | tail -8)"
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
