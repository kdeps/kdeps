---
searchWords: webhook webhooks listener trigger event events api request mcp a2a websocket
---

# Input sources

An input source is how a run of a workflow starts. You set it under `deploy:` in `workflow.yaml`. The steps stay the same when you change the source.

```text
request, event, file or terminal line -> one run
```

## Select a source

| A run starts when | Set in `workflow.yaml` | A step reads |
| :--- | :--- | :--- |
| A program sends an HTTP request | `deploy.apiServer` with `routes:` | `get('q')`: a field of the request |
| A chat message arrives | `listen:` with `listener: telegram_updates` | `input('message')` |
| A time comes | `listen:` with `schedule:` | `input('time')` |
| A step or a chat asked for it, such as a [reminder](/workflow/later) | `listen:` with `later:` | `input('text')`, `input('from')` |
| Something changes: a page, a price, a feed | `listen:` with `poll:` and `watch:` | The item that changed |
| A new file is in a folder | `listen:` with `folder:` | `input('path')` |
| A service sends a webhook | `listen:` with `webhook:` | The fields of the body |
| You give kdeps one file | `sources: [file]` | The text of the file |
| You type a line in the terminal | `sources: [interactive]` | `input('message')` |

## An API

`kdeps new` makes this source. Each route is a URL that starts a run.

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

## Listeners

A listener starts one run for each event. A workflow can have more than one.

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - listener: telegram_updates           # a chat message; also slack_events, discord_gateway, whatsapp_webhook
      - folder: { path: ~/Scans, match: "*.pdf" }   # each new file
      - id: weekly-scan
        schedule:
          at: "9:00"                         # Mondays at 09:00
          days: monday
```

A listener does not send the answer. A later step sends it with a connector, such as `telegram_post`. See [Chat bots](/workflow/chat-bots).

Try a schedule or a folder listener now, with no wait: `kdeps run --tick weekly-scan`.

## One file, or the terminal

```yaml
# workflow.yaml
deploy:
  input:
    sources: [file]          # or [interactive]
```

```bash
kdeps run . --file notes.txt     # one run, prints the result, stops
kdeps run .                      # with [interactive]: a prompt, one run for each line
```

## Other agents and apps

The same workflow can be a tool for an AI app. MCP (Model Context Protocol) is the standard that apps such as Claude and Cursor use to call tools. A2A (Agent2Agent) is the standard with which one agent calls another. `kdeps run --mcp` serves each POST route as an MCP tool, and `kdeps run --a2a` serves it as an A2A skill. See [Use your agent in Claude and Cursor](/workflow/use-in-apps).

## Read next

- [Chat bots](/workflow/chat-bots) - a bot for Telegram, Slack, Discord or WhatsApp
- [Watch for changes](/workflow/watch) - start a run only when a page, a price or a service changed
- [Call your agent from a program](/workflow/call-your-agent) - the API from Python, JavaScript and web pages
- [Input sources reference](/reference/workflow/input-sources) - every key, option and detail
