# Use an MCP server as a tool

Give an LLM tools from an external
[Model Context Protocol](https://modelcontextprotocol.io) (MCP) server, not
from your own resources. kdeps starts the server as a subprocess, performs the
handshake, calls the tool, and shuts it down.

A workflow-mode tool normally runs one of your resources (`script:`). An `mcp:`
tool runs a tool exposed by an MCP server. `mcp:` and `script:` are mutually
exclusive. kdeps starts a new subprocess for each tool call. A remote server
takes `url:` (and `headers:`) in place of `server:`.

**Needs:** Node.js with `npx` on `PATH` (for the filesystem MCP server), and [Python 3](/workflow/programs#python).
The model takes 3.2 GB of disk space, and needs a computer with 8 GB of memory.

## Step 1: create the project

```bash
mkdir mcp-chat
cd mcp-chat
mkdir resources
```

## Step 2: define the route

Create `workflow.yaml`:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: mcp-chat
  version: "1.0.0"
  targetActionId: chat

deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /chat
        methods: [POST]
```

## Step 3: give the LLM MCP tools

Create `resources/chat.yaml`:

<div v-pre>

```yaml
# resources/chat.yaml
actionId: chat
name: Chat with MCP filesystem tools
validations:
  methods: [POST]
  routes: [/chat]
chat:
  model:
    name: ministral3
  context:
    scenario:
      - role: system
        prompt: |
          You are an assistant with filesystem tools via MCP. Use read_file to read
          files and list_directory to explore. Only access paths the user names.
    role: user
    prompt: "{{ input('message') }}"
  tools:
    list:
      - name: read_file
        description: "Read the contents of a file at the given path."
        mcp:
          server: npx
          args: ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]
        parameters:
          path:
            type: string
            description: "Absolute path to the file to read."
            required: true
      - name: list_directory
        description: "List files and subdirectories in a directory."
        mcp:
          server: npx
          args: ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]
        parameters:
          path:
            type: string
            description: "Absolute path to the directory to list."
            required: true
apiResponse:
  success: true
  response:
    reply: "{{ output('chat') }}"
```

</div>

The last argument to `server-filesystem` (`/tmp`) is the only directory the
server will touch - the model cannot read outside it.

## Step 4: validate and run

In PowerShell on Windows, the commands below have a different form: see [On Windows](/examples/#on-windows).

```bash
kdeps validate .
kdeps doctor .     # starts the MCP server and finds read_file and list_directory
export KDEPS_API_AUTH_TOKEN=dev-token
echo "hello from mcp" > /tmp/note.txt
kdeps run .
```

```bash
curl -X POST http://localhost:16395/chat \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"message": "What is in /tmp/note.txt?"}'
```

The model calls `read_file` with `path: "/tmp/note.txt"`, kdeps runs the MCP
server, returns the contents (`hello from mcp`), and the model answers in
text. With `ministral3` the reply looks like this:

```json
{"success": true, "data": {"reply": {"message": {"role": "assistant", "content": "The file `/tmp/note.txt` contains the following:\n\nhello from mcp"}}}}
```

The wording comes from the model and varies. Without a graphics card, the first
answer takes about half a minute, and the next ones about 10 seconds.

Choose a model that calls tools well. In a test with the questions of this page,
`llama3.2:3b` ran the tool, but often answered with an empty list or with the
text of the call. `ministral3` and `qwen3.5:4b` gave the contents of the file
each time.

## Next steps

- [Function calling](/workflow/tools) - `script:` tools, parameter types
- [Function calling](/reference/workflow/tools) - MCP details, debugging
- [Function calling tutorial](/examples/function-calling) - tools backed by your own resources
- [Agent loop built-in tools](/workflow/agent-loop/tools) - the tools of a chat loop
