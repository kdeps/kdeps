# Input sources reference

This page lists every field and option. The [overview](/workflow/input-sources) shows what it does and a first example.


A workflow gets input from an HTTP server (`apiServer:` under `deploy:`), one file, a terminal prompt, or listeners. You set the file and interactive sources and `listen:` under `input:` in `deploy:`. A chat bot is a listener in and a connector out: see [Ready-made listeners](/reference/workflow/listeners#ready-made-listeners).

This sets how a run gets its input. `interactive` is one of the sources.

## Find it on this page

| You want to | Go to |
|---|---|
| Serve the workflow as an HTTP API | [API source](#api-source) |
| Let Claude, Cursor or another MCP client call it | [MCP server](#mcp-server) |
| Let another agent call it | [A2A agent](#a2a-agent) |
| Run it one time on a file or on piped text | [File source](#file-source) |
| Talk to it in the terminal | [Interactive source](#interactive-source) |
| Run it for each new email, row, message or file | [Listeners](/reference/workflow/listeners) and [Ready-made listeners](/reference/workflow/listeners#ready-made-listeners) |
| Run it on a schedule | [Listeners](/reference/workflow/listeners) |
| Run it for each new file in a folder | [Folder](/reference/workflow/listeners#folder) |
| Run it only when a polled value changes | [Watch](/reference/workflow/listeners#watch) |
| Run a schedule or an event now, to test it | [Try a schedule](/reference/workflow/listeners#try-a-schedule) and [Try an event](/reference/workflow/listeners#try-an-event) |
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

The path is behind the API auth token, `rateLimit`, `maxConcurrent` and idempotency keys, like the routes. kdeps 3.48.0 and older have [a fault here when the agent has a web page](/reference/security#public-routes). A stopped workflow wakes on a call. kdeps answers each request with JSON.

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

The path is behind the API auth token, like the routes, with the same fault in 3.48.0 and older. A stopped workflow wakes on a message.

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
  "summary": "..."
}
```

The output has the fields of `response:` only. The `success` and `data` fields are part of an answer of the API server, not of this output.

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
| `/run STEP key=value` | Runs one step, and the steps that it needs. Quote a value with spaces: `q="two words"`. |
| `/list` | Shows the steps and the components. |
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

A listener starts one run for each event: a message, a new file, a value that changes, or a time on a schedule. You set listeners under `deploy.input.listen`. Every key, the ready-made listeners, websockets, folders and schedules are on the [Listeners reference](/reference/workflow/listeners).

## See also

- [Workflow configuration](/workflow/configuration) - full `deploy` reference
- [Workflow](/workflow/) - the request and the response
- [Connectors](/workflow/resources/connectors) - send the reply with `slack_post`, `telegram_post`, `discord_post`
