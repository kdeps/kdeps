# Input sources reference

This page lists every field and option. The [overview](/workflow/input-sources) shows what it does and a first example.


A workflow gets input from an HTTP server (`apiServer:` under `deploy:`), one file, a terminal prompt, or listeners. You set the file and interactive sources and `listen:` under `input:` in `deploy:`. A chat bot is a listener in and a connector out: see [Ready-made listeners](#ready-made-listeners).

This sets how a run gets its input. `interactive` is one of the sources.

## Find it on this page

| You want to | Go to |
|---|---|
| Serve the workflow as an HTTP API | [API source](#api-source) |
| Let Claude, Cursor or another MCP client call it | [MCP server](#mcp-server) |
| Let another agent call it | [A2A agent](#a2a-agent) |
| Run it one time on a file or on piped text | [File source](#file-source) |
| Talk to it in the terminal | [Interactive source](#interactive-source) |
| Run it for each new email, row, message or file | [Listeners](#listeners) and [Ready-made listeners](#ready-made-listeners) |
| Run it on a schedule | [Listeners](#listeners) |
| Run it for each new file in a folder | [Folder](#folder) |
| Run it only when a polled value changes | [Watch](#watch) |
| Run a schedule or an event now, to test it | [Try a schedule](#try-a-schedule) and [Try an event](#try-an-event) |
| Start a run from a prompt template or a skill | [Prompt and skill](#prompt-and-skill) |

## Overview

| Source | Use Case |
|--------|----------|
| `api` | Valid source name. Does not open a port. |
| `file` | File content from stdin, env var, or configured path (single-shot) |
| `interactive` | A terminal prompt: each line you type runs the workflow |
| `skill:<name>` | The skill is the message of a run that has none |
| `github:<user/repo>` | The text of a GitHub file or folder is the message of a run that has none |
| `apiServer.mcp`, `kdeps run --mcp` | MCP server: each POST route is a tool that an MCP client calls, over HTTP or stdin and stdout |
| `apiServer.a2a`, `kdeps run --a2a` | A2A agent: each POST route is a skill that another agent calls with `message/send`, over HTTP or stdin and stdout |
| prompt, `kdeps run --prompt` | A prompt template. The rendered text is `input('message')` |
| skill, `kdeps run --skill` | A skill, which can name a prompt template. The rendered text is `input('message')` |
| `listen:` | Listeners: one run for each new line in a file or a named pipe, each item a polled tool returns, each webhook POST, or each websocket message a rule emits |

An HTTP server starts only when you set `apiServer:` under `deploy:`. If you do not set `portNum`, it listens on port 16395. The server needs no `input:` block. With no `apiServer`, no `webServer`, no file source and no `listen:`, `kdeps run` runs the workflow one time and stops.

## API source

`apiServer:` under `deploy:` starts the HTTP server. `sources: [api]` does not.

```yaml
# workflow.yaml
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 16395
    routes:
      - path: /api/v1/chat
        methods: [POST]
```

Requests are JSON and routed to resources by `targetActionId:` under the workflow's `metadata:`.

Use `validations.methods` and `validations.routes` in individual resources to scope them to specific routes.

### MCP server

`apiServer.mcp` makes the workflow an MCP server for an MCP client (Claude Desktop, an IDE, another agent). Each route that takes `POST` is one tool. A `tools/call` runs the workflow as a `POST` to that route, with the arguments as the body.

```yaml
# workflow.yaml
deploy:
  apiServer:
    routes:
      - path: /triage
        methods: [POST]
        description: Give a support ticket a priority   # the tool description; default metadata.description
    mcp:
      path: /mcp       # default; the client posts JSON-RPC here (Streamable HTTP)
```

| MCP | kdeps |
|---|---|
| tool name | the route path with `/` as `_` (`/v1/triage` is `v1_triage`) |
| `inputSchema` | `validations.rules` (type, limits, `enum`, `description`) and `validations.required` of the resources on the route, and the values of the path: `/orders/:id` has a required `id`. Other fields are allowed |
| `tools/call` result | the `response:` as text (JSON, unless it is text), and as `structuredContent` when it is an object |
| `apiResponse.file` | a picture or a sound that the client can show, the text of a text file, or a resource for other types; 10 MB at most |
| `apiResponse` with `success: false` | a tool result with `isError: true` and the `response:` |
| a failed run | a tool result with `isError: true`: each field that is wrong, the message of the check, or the step that failed. The log has the cause; with `--mcp` the result has it too |

A model chooses a tool, and the values it sends, from the descriptions. Give each route a `description`, and each field a rule:

```yaml
# resources/orders.yaml
validations:
  routes: [/orders]
  required: [order]
  rules:
    - {field: order, type: string, pattern: "^A[0-9]+$", description: "The order number, such as A12"}
    - {field: status, type: string, enum: [open, closed], description: "Only orders with this status"}
```

The path is behind the API auth token, `rateLimit`, `maxConcurrent` and idempotency keys, like the routes. A stopped workflow wakes on a call. kdeps answers each request with JSON.

kdeps speaks the MCP versions 2026-07-28 (each request names its version, no handshake), 2025-11-25, 2025-06-18, 2025-03-26 and 2024-11-05. A request from a web page (it has an `Origin` header) must come from the address of the server or from an origin in [`cors.allowOrigins`](/workflow/cors); any other gets a `403`.

An MCP client that starts its servers itself (Claude Desktop, an IDE) runs `kdeps run --mcp`. kdeps then reads JSON-RPC on stdin and writes the answers on stdout, one per line, with the same tools. The steps run in the folder of the workflow, also when the client starts kdeps in another folder. The calls of one client share a [session](/workflow/sessions). It opens no port and needs no `apiServer.mcp` and no auth token: only the process that started kdeps can write to its stdin. All other output goes to stderr, which most clients keep in a log.

- kdeps connects at once. A call waits while kdeps installs packages or loads a model.
- When the workflow does not start, the client gets the reason as the answer to its first request.
- A client that sends a `progressToken` hears which step runs, and every 10 seconds that it still runs.
- A client that cancels a call ends its run, with the commands it started. So does a client that stops kdeps.

[`kdeps export mcp`](/reference/deploy/cli#kdeps-export-mcp) prints the settings for an app, or adds them to it:

```bash
kdeps export mcp --for claude-desktop --save
```

`kdeps run --plan --mcp` lists the tools with their fields.

### Discovery cards

kdeps serves discovery cards built from the workflow. They need no API token; the endpoints they name do.

| Path | When | Content |
|---|---|---|
| `<mcp path>/server-card` (also `/.well-known/mcp/server-card.json`, `/.well-known/mcp-server-card.json`, `/.well-known/mcp.json`) | `apiServer.mcp` is set | MCP server card (SEP-2127): `name` `local.kdeps/<metadata.name>`, `version`, `description` (100 characters at most), and the Streamable HTTP endpoint with its `Authorization` header |
| `/.well-known/agent-card.json` (also `/.well-known/agent.json`) | `apiServer.a2a` is set | A2A agent card (protocol 0.3.0): one skill per route that takes `POST`, bearer auth |

The cards carry `Access-Control-Allow-Origin: *`, an `ETag`, and `Cache-Control: public, max-age=3600`. A matching `If-None-Match` gets `304`.

### A2A agent

`apiServer.a2a` makes the workflow an A2A agent (protocol 0.3.0) for other agents. Each route that takes `POST` is one skill. A `message/send` runs the workflow as a `POST` to that route.

```yaml
# workflow.yaml
deploy:
  apiServer:
    routes:
      - path: /triage
        methods: [POST]
        description: Give a support ticket a priority   # the skill description
    a2a:
      path: /a2a       # default; the client posts JSON-RPC here, with the API auth token
```

| A2A | kdeps |
|---|---|
| skill | the route path with `/` as `_` (`/v1/triage` is `v1_triage`) |
| choose a skill | `metadata.skill` in the params or the message; not needed with one skill |
| `data` parts | the request body fields |
| `text` parts | joined into the body field `message`: `input('message')` |
| result | a `message` from the agent: a `data` part for an object result, a `file` part for `apiResponse.file`, else a `text` part |
| `contextId` | the [session](/workflow/sessions): the messages of one context share it |
| a failed run, or `success: false` | a `task` with `status.state: failed` and the error text |
| `message/stream`, push notifications | error `-32004` (not supported) |
| `tasks/get`, `tasks/cancel` | error `-32001`: kdeps answers `message/send` directly and keeps no tasks |
| `agent/getCard` | the agent card. Stdio clients use it; HTTP clients use the well-known card |

The path is behind the API auth token, like the routes. A stopped workflow wakes on a message.

An A2A client that starts its agents itself runs `kdeps run --a2a`. kdeps then reads JSON-RPC on stdin and writes the answers on stdout, one per line, with the same skills. It opens no port and needs no `apiServer.a2a` and no auth token: only the process that started kdeps can write to its stdin. All other output goes to stderr. `agent/getCard` returns the agent card.

```json
{
  "command": "kdeps",
  "args": ["run", "/path/to/triage/workflow.yaml", "--a2a"]
}
```

A workflow calls another A2A agent with the [`a2a` component](/reference/resources/connectors#a2a) or a chat tool [`a2a:`](/reference/workflow/tools#external-a2a-skills) block. The tool arguments are the message's data part, so the remote run sees them as its body.

## Prompt and skill

A request can name a prompt template or a skill, in addition to the API, a file, the terminal, MCP, A2A, and listeners. Prompt files live in `~/.kdeps/prompts` and `.kdeps/prompts`. Skills live in the skill folders (`~/.kdeps/skills`, `~/.agents/skills`, and `.kdeps/skills`).

```bash
kdeps run workflow.yaml --prompt "review chapter"
kdeps run workflow.yaml --skill "ghost-review chapter"
```

The first word is the name. The rest are the arguments. The rendered text is the run's `input('message')`. `--prompt` and `--skill` together use that prompt with the skill. Arguments on `--prompt` win when that flag has any. `--prompt` and `--skill` run one task, so they stay off when you pass `--mcp` or `--a2a`.

A skill can name a prompt in its frontmatter. The message is the skill text, a blank line, then the rendered prompt. With no `prompt:` field, the skill text is the message.

```markdown
---
name: ghost-review
prompt: review
---
Follow the skill.
```

Arguments replace `$1`, `$2`, `$@`, `$ARGUMENTS`, `${@:N}`, `${@:N:L}`, and `${N:-default}`. A template with none of these gets the arguments on a line that starts with `Arguments:`.

An API POST body and an MCP tool's arguments use the same fields:

```json
{"prompt": "review", "args": ["chapter"]}
```

```json
{"skill": "ghost-review", "args": ["chapter"]}
```

kdeps sets `message` to the rendered text and leaves `prompt` and `skill` in place. A `message` that is already text stays as written, so a `skill` or `prompt` field next to it remains data for the workflow. A name that does not match a loaded prompt or skill also stays as data. A message object with neither field, such as the one in a Telegram update, stays as data. A message object that names a missing prompt or skill is an error:

```json
{"message": {"prompt": "review", "args": ["chapter"]}}
```

An A2A data part uses these fields too. Send `prompt` or `skill` in the data part. A text part becomes `message`, and a message that is already text stays as written.

## Skill and GitHub sources

A workflow can name its own message. `skill:<name>` takes a skill from the skill folders, and `github:<ref>` takes text from a public GitHub repository:

```yaml
# workflow.yaml
deploy:
  input:
    sources:
      - skill:code-review
      - github:acme/handbook/review/checklist.md@v1.2.0
```

`input('message')` is then the text of each source in the order of the list, with a blank line between them. The source is a default: a request with its own `message` keeps it, and kdeps does not load the sources. A skill that names a prompt in its frontmatter is rendered with that prompt. A skill or a repository that kdeps cannot find stops the run with an error.

A GitHub ref has these forms, each with an optional `@branch`, `@tag` or `@commit`:

| Ref | Text |
|-----|------|
| `user/repo` | `SKILL.md` in the top folder, else `README.md` |
| `user/repo/path/to/folder` | `SKILL.md` in that folder, else `README.md` |
| `user/repo/path/to/file.md` | that file |
| `github.com/user/repo`, `https://github.com/user/repo` | the same as `user/repo` |
| `https://github.com/user/repo/tree/v1.2.0/path` | the path at that branch or tag |

kdeps downloads a repository on first use and keeps it in `~/.kdeps/cache/github`. A copy of a branch or tag is used for 24 hours. When the next download fails, the run uses the old copy. A copy of a full commit id stays. With `KDEPS_OFFLINE_MODE=true` kdeps only uses copies it has. `KDEPS_REGISTRY_ARCHIVE_URL` replaces `https://codeload.github.com` as the download address, as it does for registries.

The text goes to the model as instructions, so name only repositories you trust. Pin a full commit id to be sure that the text does not change.

## File source

The `file` source reads file content from stdin, the `KDEPS_FILE_PATH` environment variable, or a configured path. The workflow runs one time and stops.

```yaml
# workflow.yaml
deploy:
  input:
    sources: [file]
    file:
      path: /data/input.txt
```

Override the path at runtime:

```bash
kdeps run workflow.yaml --file /path/to/document.txt
```

`--file` also works on a workflow that names no file source, when the workflow starts no server and has no `listen:`: kdeps reads the file and runs the workflow one time. On a workflow with an `apiServer`, a `webServer` or `listen:`, kdeps says that `--file` is not used. Such a workflow gets a file as an upload of a request.

The workflow runs one time and prints its result (the target resource's output) as JSON on stdout. The progress and log lines go to stderr, so you can pipe the result or write it to a file:

```bash
kdeps run . --file notes.txt | jq .summary
kdeps run . --file notes.txt > summary.json
```

This applies to each run that ends by itself: the file source, a workflow with no server and no listener, `--prompt` and `--skill`, and an interactive prompt that reads a pipe. A server, a listener and a prompt at a terminal print their progress on stdout.

```json
{
  "data": {
    "summary": "..."
  },
  "success": true
}
```

**Excel, Word and PDF files.** `input('fileContent')` is the text of the document. For a spreadsheet, it is the first sheet that is not hidden, as CSV. kdeps prints the names of the other sheets. If kdeps cannot read the text, as in a scan, it says why, and `fileContent` has the bytes of the file. See [Excel, Word and PowerPoint files](/workflow/office-files) and [PDF files](/workflow/pdf).

**Zip and tar archives, saved emails.** `input('fileContent')` is the text of each file in the archive, under a heading with its name. For a saved email (`.eml`, `.msg`, `.mbox`) it is the email as a person reads it, and then the text of each attachment. See [Zip files and saved emails](/workflow/zip-and-email).

**Size limit.** kdeps reads the full file into memory as `fileContent`. This is
correct for documents.

But a workflow can read a large quantity of data, for
example a large CSV. When a resource copies that content again, memory use can
become much larger than the file size. For example, the resource can put the
content into a `python` component script or an `exec` component argument. Or
a script can make a list of rows in memory.

Above a certain size, the OS can stop the process because it has no more
memory (OOM). This is a `SIGKILL`. It gives no error and no core dump. The
process only stops.

By default, the maximum `--file`/stdin input is 256 MiB.
For a larger file, `kdeps run` stops immediately with a clear error and does
not read the file. To change the limit, set `KDEPS_FILE_INPUT_MAX_BYTES`
(bytes; `0` disables the check):

```bash
KDEPS_FILE_INPUT_MAX_BYTES=1073741824 kdeps run workflow.yaml --file big-export.csv  # 1 GiB
```

If your files are often above this limit, process the file in batches. For
example, use a `python` component or `exec` component step that streams rows.
Do not use one step that keeps the full dataset in memory. The limit is a
safety limit, not a target size.

## Interactive source

`interactive` makes `kdeps run` a prompt. Each line you type runs the target resource with that line as `input('message')` and the prompt's session id as `get('session')`, then the result prints: a chat reply as text, anything else as JSON.

```yaml
# workflow.yaml
deploy:
  input:
    sources: [interactive]   # add api or file to keep those running in the background
repl:
  prompt: "You: "            # text before each line (default "> ")
  sessionId: my-session      # get('session') for every line (default "llm-repl-session")
```

```text
$ kdeps run workflow.yaml
You: What is 12 * 7?
The answer is 84.
You: /quit
```

| At the prompt | What it does |
|---|---|
| `/new` | Starts a new conversation: a new `get('session')`. The next `kdeps run` in this project continues it. |
| `/run <actionId> key=value` | Runs one resource. Quote a value with spaces: `q="two words"`. |
| `/list` | Shows the resources and components. |
| `/help` | Lists the commands. |
| `/quit`, Ctrl+D | Leaves. |
| Tab, up, Ctrl+R | Completes a command, repeats an earlier line, searches the earlier lines. |
| A line that ends with `\` | Goes on in the next line. Pasted text of many lines is one message. |

A mistyped command gets a did-you-mean. Any other line that starts with `/` is a message. kdeps keeps the lines and the conversation of each project in its data folder in `~/.kdeps/projects`, readable only by you.

The prompt shows only warnings and errors between answers; `kdeps run --verbose` shows each step's log lines too. `--interactive` opens the same prompt for any workflow, also [one with an API](#an-agent-with-an-api). With `--dev`, the next line uses the files as you saved them. A save that does not load prints `Reload failed:` with the error, and the last good workflow keeps answering. A chat with [`loop:`](/reference/resources/llm#agent-loop) whose `session` reads `get('session')` keeps one conversation across the lines.

The reply of a `chat` prints while the model writes it, also without `model.streaming`. A JSON answer, or a reply that judges review, prints when it is complete. Each tool call has one line with its name and its time, or the reason why it failed:

```text
> which files are here?
  [list_files, 31ms]
There are two files: workflow.yaml and README.md.
```

Ctrl+C stops the answer in progress and keeps the chat. The stopped line does not become part of the conversation. A second Ctrl+C leaves the chat, if a step does not stop. On an empty prompt, Ctrl+C exits.

### An agent with an API

`kdeps run --interactive` also opens the prompt for a workflow with `apiServer:`. The server starts first, then the prompt. Each line is a request to the first route that the target answers, with the same `validations:` as a request of a client. kdeps uses a route without a path parameter first, and `POST` before other methods.

- When the steps of the route need one field, the line fills that field. With `required: [q]`, the line `hello` is `get('q')`. The line is also in `message`, and the session id is in `session`.
- When they need more fields, type them as JSON: `{"from": "en", "text": "hello"}`.
- An answer with one text field prints as text. Any other answer prints as JSON, and a pipe always gets the JSON.

### Questions from a pipe

When stdin is not a terminal, each line is one message, and stdout gets only the answers. All other text goes to stderr. A line that fails prints its error on stderr, the lines after it still run, and `kdeps run` then ends with exit code 1.

```bash
echo "What is 12 * 7?" | kdeps run > answer.txt
```

For one message with many lines, use the [file source](#file-source).

### A chat with loop

When the target is a `chat` with `loop:`, each line goes to that chat as the prompt, and the chat runs as the [agent loop](/workflow/agent-loop/).

## Listeners

`listen:` starts one workflow run for each event. The event is the run's input. `kdeps run` keeps running until you stop it. With `apiServer:` or `webServer:`, the listeners run next to the server.

When kdeps stops, the listeners take no new event. The queued and running events get 60s to finish ([`deploy.limits.drain`](/reference/workflow/configuration#run-limits)). A second Ctrl+C stops kdeps at once. A webhook or a schedule can wake a stopped workflow: see [Scale](/reference/workflow/configuration#scale).

```d2
direction: right
file: "file: new line" {shape: oval}
fifo: "fifo: line in a named pipe" {shape: oval}
poll: "poll: tool reply item" {shape: oval}
sched: "schedule: a cron or every tick" {shape: oval}
hook: "webhook: signed POST" {shape: oval}
ws: "websocket: message a rule emits" {shape: oval}
q: "queue per key"
run: "one workflow run\ninput('line'), input('id')"
file -> q
fifo -> q
poll -> q
sched -> q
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
          cron: "0 9 * * 1"            # minute hour day-of-month month day-of-week: Mondays 09:00
          timezone: Europe/Amsterdam   # IANA zone for cron; default deploy.runtime.timezone
          event: {task: scan}          # merged into each run input; input('time') is the tick time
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
| `file.path`, `fifo.path` | The file to follow, or the named pipe to read. |
| `framing` | `line` (default): the event is `{"line": "..."}`. `json`: each line is a JSON object, and its fields are the event. |
| `folder.path` | The folder to look in. `~/` is your home folder. Each new or changed file is an event: [Folder](#folder). |
| `poll.tool` | A kdeps API tool, such as `http_request` or a [connector](/reference/resources/connectors). kdeps installs it on first use. A reply that is text and not JSON is the event `{"text": "..."}`. |
| `poll.with` | The tool arguments. Each string is a template over `.cursor`. |
| `poll.items` | A dotted path to the event list in the reply (`result`, `data.items`). A single object is one event. A path that leads nowhere is a warning in the log. |
| `poll.cursor`, `poll.start` | The next cursor, a template over `.item` and `.cursor`, and the first cursor. |
| `poll.watch` | Start a run only for what is new or changed: [Watch](#watch). |
| `schedule.cron` | A five-field cron expression, or `@daily`, `@hourly`, `@weekly`. |
| `schedule.every` | A fixed interval instead of `cron`: a Go duration of 1s or more (`15m`). |
| `schedule.timezone`, `schedule.event` | The zone for `cron` (default: the [time zone of the workflow](/reference/workflow/configuration#runtime)), and fields to merge into each run input. The run input always has `time`, the tick time in RFC 3339. |
| `webhook.path`, `webhook.addr` | The URL path and the listen address. A JSON body is the event; a form body is its fields; another body is `{"body": "..."}`. JSON sent as a form (`curl -d` with no `Content-Type` header) is read as JSON. JSON that kdeps cannot read gets `400` and starts no run. |
| `webhook.items` | A dotted path to a list in the body: one run per item ([Fan-out](#fan-out)). |
| `webhook.wait` | `false` (default): answer `202` at once and run after; the answer names the run (see [Run status](#run-status)). `true`: run, then answer with the result, or `500` and the error. |
| `webhook.env` | Names for `.env`: each lists environment variables and `secret:NAME` vault entries. The listener does not start without them. `kdeps run` names every missing value in one error, before `Ready!`. |
| `webhook.handshake` | A template over `.event`, `.body`, `.headers`, `.query`, `.method` and `.env`. When it renders text, kdeps answers with that text and starts no run. |
| `webhook.when` | A template over the same data. A POST runs only when it renders text other than `false`; any other POST gets `200` and starts no run. |
| `webhook.verify` | An HMAC check: `secret` (env names and `secret:NAME` entries), `algorithm` (`sha256` or `sha1`), `encoding` (`hex` or `base64`), `message` and `signature` templates. Without it, any request that reaches the address can start a run, and kdeps logs a warning at start. |

### Ready-made listeners

To make a bot from the start, see [Chat bots](/workflow/chat-bots). `listener:` names a listener asset: one transport block in YAML, installed on first use. Reply with the service's connector in a step.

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
  requires: [answer]               # the step that writes the reply
component:
  name: telegram_post
  with:
    path: sendMessage
    body:
      chat_id: "{{ input('message').chat.id }}"
      text: "{{ output('answer') }}"
```

</div>

| Listener | Transport | Token | The event | Reply with |
|---|---|---|---|---|
| `telegram_updates` | poll `getUpdates` every 2s | `TELEGRAM_BOT_TOKEN`, `TELEGRAM_TOKEN`, vault `telegram_bot_token` | the update: `input('message').text`, `input('message').chat.id` | `telegram_post` (`sendMessage`) |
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

To run a schedule, a poll or a folder listener now, give its name to `--tick`. For a folder, kdeps runs the workflow for the oldest file. For a poll, kdeps calls the tool, and runs the workflow for the first item that it finds; it does not use or save the cursor and the last look. For a schedule, kdeps runs the workflow one time, with the same input as a real tick, prints the result, and stops. `input('time')` is the current time.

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

A webhook that answers `202` names the run, so the sender can ask for its result later:

```bash
$ curl -s -X POST localhost:16396/hooks/github -d '{"action":"opened"}'
{"run":"3f9c...","status":"/_kdeps/runs/3f9c..."}     # Location: /_kdeps/runs/3f9c...
$ curl -s localhost:16396/_kdeps/runs/3f9c...
{"id":"3f9c...","listener":"github","state":"done","queued":"...","started":"...","finished":"...","result":{...}}
```

`state` is `queued`, `running`, `waiting` (a step waits for an [approval](/reference/workflow/resources#approval)), `done` (with `result`), `failed` (with `error`), `cancelled`, or `expired` (it waited in the queue longer than the listener `ttl`).

`POST /_kdeps/runs/<id>/cancel`, with `Authorization: Bearer $KDEPS_API_AUTH_TOKEN`, cancels a run that is not finished: a queued run does not start, a running run stops, and a waiting run ends. A finished run gets `409`.

`POST /_kdeps/runs/<id>/replay`, with the same token, starts a new run on the same listener with the event of run `<id>`. kdeps saves the event of each webhook run for this, and `GET` does not show it. The answer is `202` with the new `run` and `replayOf`; the new run record has `replayOf` too. A replay works in any state, for as long as kdeps keeps the run.

With `Accept: text/event-stream`, the same URL streams the run: one `step` event for each resource that starts, ends, fails or is skipped, then one `state` event with the run, and the stream ends. A finished run gets only its `state` event.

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

## Use cases

- Serve a workflow as an HTTP JSON API for a frontend or another service
  (`apiServer:` under `deploy:`).
- Run a workflow as a chat bot on Discord, Slack or Telegram
  (`listen:` with `discord_gateway`, `slack_events` or `telegram_updates`).
- Process one file per invocation from a pipeline or CI step
  (`file`).
- Run a workflow on a timer, such as a weekly scan (`listen:` with `schedule`).
- Run a workflow for each new log line, queued job, API item or webhook
  (`listen:`).

## See also

- [Workflow configuration](/workflow/configuration) - full `deploy` reference
- [Workflow](/workflow/) - the request and the response
- [Connectors](/workflow/resources/connectors) - send the reply with `slack_post`, `telegram_post`, `discord_post`
