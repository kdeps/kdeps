# Input sources

A workflow gets input from an HTTP server (`apiServer:` under `deploy:`), one file, a terminal prompt, or listeners. A chat bot is a listener, and its reply is a connector call. `apiServer.mcp` and `apiServer.a2a` publish the POST routes to other agents, over HTTP or on stdin and stdout (`kdeps run --mcp` and `kdeps run --a2a`). The discovery cards need no API token. A listener starts one run for each event: a new line in a file or a named pipe, a new file in a folder, an item that a polled tool returns, a webhook POST, or a websocket message.

A run can also start from a prompt template or a skill. `kdeps run --prompt "review chapter"` and `kdeps run --skill "ghost-review chapter"` run the workflow once. The rendered text is `input('message')`. An API body, an MCP tool call, and an A2A data part use the same `prompt` and `skill` fields.

```yaml
# workflow.yaml
deploy:
  input:
    listen:            # one run per event; the event is the input
      - file: { path: inbox.txt }      # input('line')
      - folder: { path: ~/Scans, match: "*.pdf" }   # input('path'): each new file
      - listener: telegram_updates     # ready-made: also slack_events, discord_gateway, whatsapp_webhook, browser_cdp
```

`sources: [file]` reads one file and stops. `sources: [interactive]` runs the workflow for each line you type, or for each line of a pipe.

## Read next

- [Chat bots](/workflow/chat-bots) - make a bot for Telegram, Slack, Discord or WhatsApp
- [Watch for changes](/workflow/watch) - start a run only when a page, a price or a service changed
- [Input sources reference](/reference/workflow/input-sources) - every key, option and detail
- [Workflow configuration](/workflow/configuration) - full `deploy` reference
- [Workflow](/workflow/) - the request and the response
