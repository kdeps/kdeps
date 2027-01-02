---
title: Listeners reference
description: Every key of deploy.input.listen - a run for each event, such as a message, a new file, a web address that changes, or a schedule.
searchWords: listener listen event schedule cron poll watch folder websocket webhook
---

# Listeners reference

A listener starts one run for each event: a chat message, a new email, a new file, a value that changes, or a time on a schedule. You set listeners under `deploy.input.listen` in `workflow.yaml`. The guide pages are [Chat bots](/workflow/chat-bots) and [Watch for changes](/workflow/watch). The other ways to start a run are on [Input sources](/reference/workflow/input-sources).

## Find it on this page

| You want to | Go to |
|---|---|
| Write a listener and see each key | [The keys](#the-keys) |
| Use a listener for Telegram, Slack, Discord, WhatsApp or a browser | [Ready-made listeners](#ready-made-listeners) |
| Listen on a websocket | [Websocket](#websocket) |
| Run only when a polled value changes | [Watch](#watch) |
| Run for each new file in a folder | [Folder](#folder) |
| Run what a step or a chat planned, such as a reminder | [Reminders and follow-ups](/workflow/later) |
| Run a schedule or an event now, to test it | [Try a schedule](#try-a-schedule) and [Try an event](#try-an-event) |
| Skip an event, or see what each run did | [Skip an event](#skip-an-event) and [Run status](#run-status) |
| Send one event to more than one workflow | [Fan-out](#fan-out) |

## The keys

`listen:` starts one workflow run for each event. The event is the run's input. `kdeps run` keeps running until you stop it. With `apiServer:` or `webServer:`, the listeners run next to the server.

When kdeps stops, the listeners take no new event. The queued and running events get 60s to finish ([`deploy.limits.drain`](/reference/workflow/configuration#run-limits)). A second Ctrl+C stops kdeps at once. A webhook, a schedule or a job for later can wake a stopped workflow: see [Scale](/reference/workflow/configuration#scale).

```d2
direction: right
file: "file: new line" {shape: oval}
fifo: "fifo: line in a named pipe" {shape: oval}
poll: "poll: tool reply item" {shape: oval}
sched: "schedule: a time or an interval" {shape: oval}
later: "later: a job that a run made" {shape: oval}
hook: "webhook: signed POST" {shape: oval}
ws: "websocket: message a rule emits" {shape: oval}
q: "queue per key"
run: "one workflow run\ninput('line'), input('id')"
file -> q
fifo -> q
poll -> q
sched -> q
later -> q
hook -> q
ws -> q
q -> run
```

<div v-pre>

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - id: inbox                      # names the listener in logs and its saved position
        file:
          path: /data/inbox.ndjson     # followed like tail -f; each new line is one run
          framing: json                # line (default): input('line'); json: the object's fields
      - id: pipe
        fifo:
          path: /run/kdeps/in          # named pipe, created when missing (Linux and macOS)
      - id: notifications
        key: "{{.event.repository.full_name}}"   # same key: in order; other keys: in parallel
        idempotency:
          key: "{{.event.id}}"         # an event with a key that ran in the last 24h does not run again
        ttl: 10m                       # an event that waits in the queue longer does not run (state expired)
        debounce: 30s                  # same key within 30s: the newer event replaces the held one (state cancelled)
        delay: 5s                      # hold each event 5s before it runs; ttl counts after delay and debounce
        poll:
          tool: github_get             # any kdeps API tool
          with:
            path: "notifications?since={{.cursor}}"
          every: 60s                   # default 30s, minimum 1s
          items: ""                    # dotted path to the list in the reply; empty: the reply
          cursor: "{{.item.updated_at}}"   # saved after each item, read back as .cursor
          start: "2026-01-01T00:00:00Z"    # .cursor before anything is saved
      - id: weekly-scan
        schedule:
          at: "9:00"                   # or cron: "0 9 * * 1", or every: 15m
          days: monday
          timezone: Europe/Amsterdam   # IANA zone for at and cron; default deploy.runtime.timezone
          event: {task: scan}          # merged into each run input; input('time') is the tick time
      - id: reminders
        later: {}                      # runs the jobs of later_add, each at its time; or {tries: 1}
      - id: github
        webhook:
          addr: ":8090"                # default :16396; webhooks on one addr share a server
          path: /hooks/github
          wait: false                  # true: run first, answer with the result (200)
          verify:                      # a POST without a matching HMAC gets 401
            secret: [GITHUB_WEBHOOK_SECRET, "secret:github_webhook_secret"]
            message: "{{.body}}"       # default
            signature: '{{trimPrefix (index .headers "X-Hub-Signature-256") "sha256="}}'
```

</div>

| Key | Meaning |
|---|---|
| `id` | Listener name. Default `listen-<index>`. Letters, digits, `_`, `.` and `-`. |
| `key` | A template over `.event`. Events with the same key run in order; different keys run in parallel. Empty: every event of the listener runs in order. |
| `idempotency.key`, `idempotency.ttl` | A template over `.event`. An event whose key ran before gets that run's result and does not run again. A failed run frees its key. The key survives a restart. Default `ttl`: 24h. |
| `with` | Goes with `listener:`: changes arguments of the tool that it calls, such as `folder: Support` for `email_inbox`. After 3.50.0. |
| `when` | A template over `.event`. An event starts a run only when it gives text other than `false`. It replaces the `when` of a ready-made listener. Not for `webhook` (it has its own) and `later`. After 3.50.0. |
| `file.path`, `fifo.path` | The file to follow, or the named pipe to read. |
| `framing` | `line` (default): the event is `{"line": "..."}`. `json`: each line is a JSON object, and its fields are the event. |
| `folder.path` | The folder to look in. `~/` is your home folder. Each new or changed file is an event: [Folder](#folder). |
| `poll.tool` | A kdeps API tool, such as `http_request` or a [connector](/reference/resources/connectors). kdeps installs it on first use. It can also be a tool in `~/.kdeps/tools`, but not a connector in `components/` of the project. A reply that is text and not JSON is the event `{"text": "..."}`. |
| `poll.with` | The tool arguments. Each string is a template over `.cursor`. |
| `poll.items` | A dotted path to the event list in the reply (`result`, `data.items`). A single object is one event. A path that leads nowhere is a warning in the log. |
| `poll.cursor`, `poll.start` | The next cursor, a template over `.item` and `.cursor`, and the first cursor. In a release after 3.50.0, `start` is a template over `.now`: with <span v-pre>`{{.now}}`</span>, the listener takes what comes after its first start. |
| `poll.tries` | How often an item runs that fails, 1 by default. The next look tries it again, before the items after it. It counts only without `key`, `delay` and `debounce`, and does not go with `watch`, which tries 3 times. After 3.50.0. |
| `poll.watch` | Start a run only for what is new or changed: [Watch](#watch). |
| `schedule.at` | A time of the day (`"9:00"`, `5pm`), or one date with its time (`"2027-01-05 09:00"`), or a list of them. A date comes one time. |
| `schedule.days` | The days for a time in `at`: `monday`, `mon-fri`, `weekdays`, `weekend`, a day of the month (`1`, `15`), `last` (the last day of the month), or a list. Default: each day. |
| `schedule.cron` | In place of `at`, a five-field cron expression (minute, hour, day of the month, month, day of the week), or `@daily`, `@hourly`, `@weekly`. |
| `schedule.every` | A fixed interval in place of `at`: a Go duration of 1s or more (`15m`). |
| `schedule.timezone`, `schedule.event` | The zone for `at` and `cron` (default: the [time zone of the workflow](/reference/workflow/configuration#runtime)), and fields to merge into each run input. The run input always has `time`, the tick time in RFC 3339. |
| `later`, `later.tries` | Run the jobs that a step or a chat made with `later_add`: [Reminders and follow-ups](/workflow/later). Write `later: {}`. `tries` is how often a job runs that fails, 3 by default. `ttl` of the listener drops a job that is later than that. |
| `webhook.path`, `webhook.addr` | The URL path and the listen address. A JSON body is the event; a form body is its fields; another body is `{"body": "..."}`. JSON sent as a form (`curl -d` with no `Content-Type` header) is read as JSON. JSON that kdeps cannot read gets `400` and starts no run. |
| `webhook.items` | A dotted path to a list in the body: one run per item ([Fan-out](#fan-out)). |
| `webhook.wait` | `false` (default): answer `202` at once and run after; the answer names the run (see [Run status](#run-status)). `true`: run, then answer with the result, or `500` and the error. |
| `webhook.env` | Names for `.env`: each lists environment variables and `secret:NAME` vault entries. The listener does not start without them. `kdeps run` names every missing value in one error, before `Ready!`. |
| `webhook.handshake` | A template over `.event`, `.body`, `.headers`, `.query`, `.method` and `.env`. When it renders text, kdeps answers with that text and starts no run. |
| `webhook.when` | A template over the same data. A POST runs only when it renders text other than `false`; any other POST gets `200` and starts no run. |
| `webhook.verify` | An HMAC check: `secret` (env names and `secret:NAME` entries), `algorithm` (`sha256` or `sha1`), `encoding` (`hex` or `base64`), `message` and `signature` templates. Without it, any request that reaches the address can start a run, and kdeps logs a warning at start. |

### Ready-made listeners

To make a bot from the start, see [Chat bots](/workflow/chat-bots), and for a mailbox, [Answer emails](/workflow/answer-emails). `listener:` names a listener asset: one transport block in YAML, installed on first use. Reply with the service's connector in a step.

<div v-pre>

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - listener: telegram_updates     # or slack_events, discord_gateway
        key: '{{get .event "message" "chat" "id"}}'   # one chat in order, other chats in parallel
```

```yaml
# resources/reply.yaml
actionId: reply
flow:
  requires: [answer]               # the chat that writes the reply
component:
  name: telegram_post
  with:
    path: sendMessage
    body:
      chat_id: "{{ input('message').chat.id }}"
      text: "{{ get('answer').message.content }}"
```

</div>

| Listener | Transport | Token | The event | Reply with |
|---|---|---|---|---|
| `telegram_updates` | poll `getUpdates` every 2s | `TELEGRAM_BOT_TOKEN`, `TELEGRAM_TOKEN`, vault `telegram_bot_token` | the update: `input('message').text`, `input('message').chat.id` | `telegram_post` (`sendMessage`) |
| `email_inbox` (after 3.50.0) | poll `email_read` every 60s | `EMAIL_ADDRESS`, `EMAIL_PASSWORD`, vault `email_address`, `email_password` | the email: `input('from')`, `input('subject')`, `input('text')` | `email_send` with `answer` ([Answer emails](/workflow/answer-emails)) |
| `google_sheet_rows` (after 3.50.0) | poll `google_sheet_read` every 60s | `GOOGLE_SERVICE_ACCOUNT`, vault `google_service_account`; none for a public sheet | the row: `input('Email')` is the column Email, `input('rowNumber')` its number | `google_sheet_write` with `key: rowNumber` ([Google Sheets](/workflow/google-sheets#answer-a-google-form)) |
| `github_inbox` (after 3.51.0) | poll `github_read` every 60s | `GITHUB_TOKEN`, `GH_TOKEN`, vault `github_token`; none for a public repository. The repository: `GITHUB_REPOSITORY`, or `with: {of: OWNER/REPO}` | the issue, pull request or comment: `input('title')`, `input('text')`, `input('author')`, `input('number')` | `github_answer` with `to` ([GitHub issues and pull requests](/workflow/github)) |
| `slack_events` | Socket Mode websocket, no public URL | `SLACK_APP_TOKEN` (`xapp-`), vault `slack_app_token` | the message or mention: `input('text')`, `input('channel')`, `input('user')` | `slack_post` (`chat.postMessage`) |
| `discord_gateway` | Gateway websocket, heartbeat and identify | `DISCORD_BOT_TOKEN`, vault `discord_bot_token` | the message: `input('content')`, `input('channel_id')`, `input('author').username` | `discord_post` (`channels/ID/messages`) |
| `whatsapp_webhook` | webhook `POST /whatsapp` on `:16396`, Meta handshake and signature | `WHATSAPP_VERIFY_TOKEN`, `WHATSAPP_APP_SECRET`, vault `whatsapp_verify_token`, `whatsapp_app_secret` | the notification: `input('entry')[0].changes[0].value.messages[0]` | `whatsapp_post` (`v23.0/PHONE_NUMBER_ID/messages`) |
| `browser_cdp` | DevTools websocket of a running Chrome (`--remote-debugging-port=9222`) | none; `KDEPS_BROWSER_CDP_URL` sets another address | a tab that opened or changed its URL or title: `input('url')`, `input('title')`, `input('targetId')` | the `browser` component |

`slack_events`, `discord_gateway`, `telegram_updates` and `whatsapp_webhook` set `idempotency.key` to the message or update id, so a message that the service sends again runs once. Set `idempotency.ttl` in the workflow to change how long kdeps keeps the ids.

Messages from bots start no run, so a reply does not start a loop. `slack_events` acknowledges every envelope, also while a run is in progress. Edits, deletes and joins start no run on Slack and Discord. `discord_gateway` needs the Message Content intent turned on for the bot. `whatsapp_webhook` runs only for notifications with messages; status callbacks get `200`. Meta calls only HTTPS URLs, so put a TLS proxy or tunnel in front of port 16396. `browser_cdp` sees pages only, not workers or extensions; one navigation can start a run for the URL and another for the title. To watch the text of a page, use a `poll:` listener on the `browser` tool: see [Watch a page](/reference/resources/browser#watch-a-page). Each asset is a plain listener block: copy it into `listen:` to change it.

### Websocket

A `websocket` listener keeps one connection open and connects again after a failure (wait 1s, doubling up to 1m). `on:` rules describe the service's protocol in YAML: kdeps checks every rule for each message, in order. A rule matches when `when` renders text other than `false`.

<div v-pre>

```yaml
# a gateway that says hello, wants an identify, and a heartbeat with the last sequence
- id: gateway
  websocket:
    env:
      TOKEN: [BOT_TOKEN, "secret:bot_token"]     # .env.TOKEN; the listener does not start without it
    url: "wss://gateway.example.com/?v=10"     # ws:// or wss:// only; another scheme stops the connection with an error
    headers: { User-Agent: kdeps }
    heartbeat:
      send: '{"op":1,"d":{{or .state.seq "null"}}}'   # starts when a rule sets every:
    on:
      - when: '{{if eq (int .msg.op) 10}}y{{end}}'     # hello
        every: '{{.msg.d.heartbeat_interval}}ms'
        send: '{"op":2,"d":{"token":"{{.env.TOKEN}}"}}'
      - when: '{{.msg.s}}'
        set: { seq: '{{.msg.s}}' }                     # kept in .state across messages and reconnects
      - when: '{{if eq .msg.t "MESSAGE_CREATE"}}y{{end}}'
        emit: '{{json .msg.d}}'                        # one run; JSON gives the event fields
      - when: '{{if eq (int .msg.op) 7}}y{{end}}'
        reconnect: true

# a service that hands out the URL and wants each envelope acknowledged
- id: socket
  websocket:
    open: { tool: socket_open }                        # any kdeps API tool; its JSON reply is .open
    url: "{{.open.url}}"
    on:
      - when: '{{.msg.envelope_id}}'
        send: '{"envelope_id":"{{.msg.envelope_id}}"}'
      - when: '{{if eq .msg.type "events_api"}}y{{end}}'
        emit: '{{json .msg.payload.event}}'
```

</div>

| Key | Meaning |
|---|---|
| `env` | Names for `.env`: each lists environment variables and `secret:NAME` vault entries. |
| `open` | A kdeps API tool called before each connect; its JSON reply is `.open`. |
| `url`, `headers` | The `ws://` or `wss://` address and the connect headers. |
| `send` | Messages sent after each connect. |
| `heartbeat` | `send` on a timer; `every` sets the first interval, and a rule's `every` sets or changes it. |
| `on[].when` | The rule matches when this renders text other than `false`. Templates see `.msg` (JSON), `.raw` (text), `.state`, `.env` and `.open`. |
| `on[].set`, `every`, `send`, `emit`, `reconnect` | Run in this order: store values in `.state`, set the heartbeat, send a message, start one run, connect again. |
| `closeHelp` | Text for a close code of the service (`4014: Turn on the Message Content intent`). kdeps adds it to the log line of the closed connection. |

The connection reads on while a run is in progress. Without a `key:`, the events wait in one queue and run in order.

Listener templates use the same helpers as tool `http:` blocks (`json`, `get`, `add`, `int`, `urlquery`, `kv`, ...), not the `input()` expressions of a resource.

A handshake answers a service's URL check. Only a POST can start a run, and `verify` applies to each POST:

<div v-pre>

```yaml
handshake: '{{if eq .event.type "url_verification"}}{{.event.challenge}}{{end}}'   # Slack Events API
handshake: '{{index .query "hub.challenge"}}'                                       # a GET check, such as Meta
verify:                                                                             # Stripe
  secret: ["secret:stripe_webhook_secret"]
  message: '{{kv (index .headers "Stripe-Signature") "t"}}.{{.body}}'
  signature: '{{kv (index .headers "Stripe-Signature") "v1"}}'
```

</div>

A `schedule` tick that comes while a run is busy waits in the queue, and runs after it. kdeps does not run the ticks it missed while it was stopped. With `deploy.scale.min: 0`, `kdeps run` keeps the timer and each tick starts the stopped workflow.

### Watch

`watch:` in a `poll:` compares each reply with the last one. See [Watch for changes](/workflow/watch) for examples.

| Key | Meaning |
|---|---|
| `watch.id` | For a list: the dotted path to the field that names an item (`id`, `guid`). An item with a new id starts a run. Empty: the whole item is its id. |
| `watch.value` | The dotted path to what kdeps compares (`data.price`). Empty: for one object, all of it but its `headers`; for a list, only the id counts. |
| `watch.selector` | A CSS selector. The value is HTML, and kdeps compares the text of the elements that match. No match is a failed poll. |
| `watch.first` | `skip` (default): the first look starts no run. `run`: it starts one for each thing it finds, with the change `new`. |
| `watch.failures` | After this number of failed polls in a row, one run starts with the change `failed`. The first poll that works again starts one with `works`. Default `0`: never. |

The event is the item with a field `watch`: `change` (`new`, `changed`, `failed`, `works`), `before` and `now`, and for an outage `error` and `since`. A run that fails starts again at the next poll, at most three times in total; with `key`, `delay` or `debounce` it does not. kdeps keeps the last values under `~/.kdeps/projects/`. Another tool, argument or path is another watch, and starts with a first look. An id that leaves the list and comes back is not new.

### Folder

`folder:` looks in a folder and starts one run for each file that is new or that changed, the oldest first.

```yaml
# workflow.yaml (part)
- id: inbox
  folder:
    path: /data/inbox
    match: ["*.pdf", "*.docx"]   # optional: names with * and ?, in upper or lower case
    subfolders: true             # also the folders below; default false
    every: 5s                    # default 2s, minimum 1s
    first: skip                  # the files of the first look start no run; default run
```

| `input('...')` | Value |
|---|---|
| `path`, `name` | The whole path, and the path from the folder (`invoice.pdf`, `2026/invoice.pdf`) |
| `size`, `modified` | The size in bytes, and the time of the last change (UTC) |
| `watch` | `change` is `new` or `changed`. `before` and `now` have the `size` and `modified` of the last run and of this one |

- A file runs when two looks after each other see the same size and time. A program that writes slowly has its file read one time, at the end.
- Hidden files, office lock files (`~$...`) and names that end with `.part`, `.partial`, `.crdownload`, `.download`, `.tmp`, `.swp` or `~` do not count.
- A run that fails starts again at the next look, three times at most, unless the listener has `key:`, `delay:` or `debounce:`.
- A folder that does not exist yet is a warning in the log. kdeps waits for it.
- In a container, mount the folder: `docker run -v /data/inbox:/data/inbox ...`.

### Try a schedule

To run a schedule, a poll or a folder listener now, give its name to `--tick`. For a folder, kdeps runs the workflow for the oldest file. For a poll, kdeps calls the tool, and runs the workflow for the first item that it finds; it does not use or save the cursor and the last look. For a [`later`](/workflow/later) listener, kdeps runs the workflow for the next job, which stays in the list. For a schedule, kdeps runs the workflow one time, with the same input as a real tick, prints the result, and stops. `input('time')` is the current time.

```bash
kdeps run workflow.yaml --plan               # shows each listener and the next tick
kdeps run workflow.yaml --tick weekly-scan   # runs one tick now
```

The run is real: the steps send their messages and write their files. The timer of a `kdeps run` that is already in progress does not change. `--tick` does not use the `idempotency` keys of the listener.

### Try an event

To run a listener workflow with no message from the service, give the event to `--event`. kdeps runs the workflow one time, as the listener does, prints the result, and stops.

```bash
kdeps run . --event '{"message": {"chat": {"id": 42}, "text": "Hello"}}'
kdeps run . --event @event.json                       # the event is in a file
kdeps run . --event @event.json --listener orders     # the workflow has more than one listener
```

The event is what the workflow gets: `input('message')` is the `message` field. A listener can take the event from a part of the data that the service sends (`items:`, `emit:`). Give only that part: the description of the listener shows its fields. kdeps does not use the `when`, `key`, and `idempotency` settings of the listener.

The run is real: the steps send their messages, so they need their tokens. To replace steps and to send nothing, write an eval with an [`event:`](/reference/workflow/testing#test-a-listener).

### Skip an event

A workflow can skip an event: put [`validations.skip`](/reference/workflow/validation) in the target step. The run is then complete and has no output. It is not an error. kdeps writes `[listen orders] skipped` on the terminal.

### Run status

A webhook that answers `202` names the run, so the sender can ask for its result later. This example is a webhook on the default address with no `verify`. A webhook with `verify` answers `401` to this call, because it has no signature. The default address `:16396` is every network interface of the computer: write `addr: "127.0.0.1:16396"` when a proxy on the same computer takes the calls. An `addr` with no host takes the host of `KDEPS_BIND_HOST`, when that is set:

```bash
$ curl -s -X POST localhost:16396/hooks/github -d '{"action":"opened"}'
{"run":"3f9c...","status":"/_kdeps/runs/3f9c..."}     # Location: /_kdeps/runs/3f9c...
$ curl -s localhost:16396/_kdeps/runs/3f9c...
{"id":"3f9c...","listener":"github","state":"done","queued":"...","started":"...","finished":"...","result":{...}}
```

`state` is `queued`, `running`, `waiting` (a step waits for an [approval](/reference/workflow/resources#approval)), `done` (with `result`), `failed` (with `error`), `cancelled`, or `expired` (it waited in the queue longer than the listener `ttl`).

`POST /_kdeps/runs/<id>/cancel`, with `Authorization: Bearer $KDEPS_API_AUTH_TOKEN`, cancels a run that is not finished: a queued run does not start, a running run stops, and a waiting run ends. A finished run gets `409`.

`POST /_kdeps/runs/<id>/replay`, with the same token, starts a new run on the same listener with the event of run `<id>`. kdeps saves the event of each webhook run for this, and `GET` does not show it. The answer is `202` with the new `run` and `replayOf`; the new run record has `replayOf` too. A replay works in any state, for as long as kdeps keeps the run.

With `Accept: text/event-stream`, the same URL streams the run: one `step` event for each resource that starts, ends, fails or is skipped, and the progress of a list of [`items`](/workflow/items#see-how-far-a-list-is), then one `state` event with the run, and the stream ends. A finished run gets only its `state` event. In a silence of 15 seconds, kdeps sends a `ping` event, so that a proxy does not close the stream. `GET` with `?wait=30s` (55s at most) and no such header answers when the run ends, or after that time.

```bash
$ curl -N -H 'Accept: text/event-stream' localhost:16396/_kdeps/runs/3f9c...
event: step
data: {"event":"resource.started","workflowId":"triage","actionId":"llm","resourceType":"chat",...}
event: step
data: {"event":"resource.completed","workflowId":"triage","actionId":"llm","resourceType":"chat",...}
event: state
data: {"id":"3f9c...","state":"done","result":{...},...}
```

The rest of this section applies to both forms. The id is random: only the sender that got the `202` knows it. kdeps keeps each run for 24h (`runs.ttl` in the executor defaults), under `~/.kdeps/projects/`, so the state survives a restart and a scale to zero. A run that was in progress when kdeps stopped is `failed`. An unknown or expired id gets `404`.

### Fan-out

`webhook.items` starts one run for each item of a list in the POST body. Each item is the input of its run. The `202` answer names every run and the batch.

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - id: jobs
        key: "{{.event.customer}}"   # optional: items with different keys run in parallel
        webhook:
          path: /jobs
          items: jobs              # dotted path to the list; "value" for a body that is a list
```

```bash
$ curl -s -X POST localhost:16396/jobs -d '{"jobs":[{"id":"a"},{"id":"b"}]}'
{"batch":"9c1e...","status":"/_kdeps/batches/9c1e...","runs":["41f0...","a77b..."]}
$ curl -s localhost:16396/_kdeps/batches/9c1e...
{"id":"9c1e...","total":2,"finished":true,"counts":{"done":2},"runs":[{"id":"41f0...","state":"done"},...]}
```

Each run has its own [run status](#run-status). The items run in order, unless `key:` puts them in different queues. A body with no value at `items` gets `400`. An empty list gets `202` and starts no run. A list larger than `listen.batch_max` (1000 in the executor defaults) gets `413`. `items` cannot go with `wait: true`.

When a poll fails, kdeps logs the error once and tries again. The wait doubles from `every` to at most 1m, until a poll works.

kdeps saves the read position of a `file` listener, the files that a `folder` listener saw, and the cursor and the last look of a `poll` listener, under `~/.kdeps/projects/`, never in the project. A restart goes on after the last event that ran. Each finished run prints `[listen ID] RESULT`; a failed run prints the error, and the listener goes on.

A `file` listener keeps the line of each failed run in a file, and prints its path. kdeps does not run these lines again by itself, because a part of the run can be done already. To run them again, correct the cause, then put them back in the followed file:

```bash
mv ~/.kdeps/projects/.../listen/inbox.failed retry.txt   # the path that kdeps printed
cat retry.txt >> inbox.txt
```

## See also

- [Input sources](/reference/workflow/input-sources) - the API, a file, the terminal
- [Chat bots](/workflow/chat-bots) - a bot for Telegram, Slack, Discord or WhatsApp
- [Watch for changes](/workflow/watch) - a schedule, a page, a feed or a folder
