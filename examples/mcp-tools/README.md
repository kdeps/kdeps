# Chat with MCP tools

A chat that uses the tools of an [MCP](https://modelcontextprotocol.io) server. This one starts the filesystem server, which reads the files in `/tmp`.

```text
POST /chat {message} -> chat (tools: read_file, list_directory) -> the answer
```

## You need

Node.js. kdeps starts the MCP server with `npx`, which downloads it on the first call.

## Run

```bash
kdeps run examples/mcp-tools/workflow.yaml --dev
```

`--dev` makes an API token on the first run and prints a request to try. Or send your own:

```bash
echo "Buy milk" > /tmp/note.txt

curl -X POST http://localhost:16395/chat \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"message": "What does /tmp/note.txt say?"}'
```

## Change it

- **Another folder**: replace `/tmp` in `args` of both tools in `resources/chat.yaml`.
- **Another server**: set `server` and `args` to its command, and list its tools under `tools`.
