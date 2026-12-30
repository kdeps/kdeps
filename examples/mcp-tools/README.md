# Chat with MCP tools

A chat that uses the tools of an [MCP](https://modelcontextprotocol.io) server. This one reads the files in `/tmp`.

![The chat reads a file through the MCP server and says what is in it](./screenshot.png)

## You need

Node.js. kdeps starts the MCP server with `npx`, which downloads it on the first call.

## Run

```bash
kdeps install mcp-tools
kdeps exec mcp-tools --dev
```

## Try it

In another terminal:

```bash
echo "Buy milk and bread" > /tmp/note.txt

curl -s http://localhost:16407/chat \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"message": "What does the file /tmp/note.txt say?"}'
```

The model (about 2.3 GB) downloads on the first request.

## How it works

```text
POST /chat {message} -> chat (tools: read_file, list_directory) -> the answer
```

## Change it

- **Another folder**: replace `/tmp` in `args` of both tools in `resources/chat.yaml`.
- **Another server**: set `server` and `args` to its command, and list its tools under `tools`.
