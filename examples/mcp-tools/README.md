# Chat with MCP tools

A chat that uses the tools of an [MCP](https://modelcontextprotocol.io) server. This one reads the files in `/tmp`: ask about them in your browser.

![The page: a question about a file, and the answer that the model read through the MCP server](./screenshot.png)

## You need

- Node.js. kdeps starts the MCP server with `npx`, which downloads it on the first call.
- 3.2 GB of disk space for the model, which downloads on the first question.

Without a graphics card, an answer takes a few seconds to 2.5 minutes.

## Run

```bash
kdeps install mcp-tools
kdeps run mcp-tools --dev
```

Then open http://localhost:16407.

## Try it

Make a file for the chat to read:

```bash
echo "Buy milk and bread" > /tmp/note.txt
```

Then press **Ask** on the page.

## Use it from a program

```bash
curl -s http://localhost:16407/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "What does the file /tmp/note.txt say?"}'
```

The page cannot hold a token, so `/chat` has `public: true` in `workflow.yaml`: anyone who can reach the port can use it. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`. Do not open the port to others: a visitor could read the files in `/tmp`.

## How it works

```text
POST /chat {message} -> chat (tools: read_file, list_directory) -> the answer
```

## Change it

- **Another folder**: replace `/tmp` in `args` of both tools in `resources/chat.yaml`.
- **Another server**: set `server` and `args` to its command, and list its tools under `tools`.
