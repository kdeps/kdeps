---
title: Use your agent in Claude and Cursor
description: Add an agent to Claude Desktop, Claude Code, Cursor, VS Code or Codex, so that the app can call it as a tool.
---

# Use your agent in Claude and Cursor

MCP (Model Context Protocol) is the standard that AI apps use to call tools. An app that can use MCP tools can use your agent. You ask a question in the app, and its model calls the agent when it fits. The app starts kdeps on your computer, so the agent needs no server, no port and no token.

## Before you start

You need an agent with a `POST` route, for example the one from `kdeps new my-agent`. Each `POST` route is one tool. See what the app gets:

```bash
cd my-agent
kdeps run --plan --mcp
```

```text
  MCP tools:
    api_v1_chat (q): Ask the agent a question
```

In brackets are the fields of the tool. A `?` marks a field that is optional.

## Add it to an app

```bash
kdeps export mcp --for claude-desktop --save
```

| App | `--for` | Then |
|---|---|---|
| Claude Desktop | `claude-desktop` | Quit it and start it again |
| Cursor | `cursor` | Quit it and start it again |
| Claude Code | `claude-code` | Start a new session. `/mcp` shows the agent |
| VS Code | `vscode` | Start the server when VS Code asks |
| Codex | `codex` | Start a new session |

Leave `--save` out to see the settings and change nothing. Leave `--for` out too for any other app that takes `mcpServers`.

Now ask the app for something that the agent does. Most apps ask you before they call a tool.

## Help the model choose the right tool

The model sees the name, the description and the fields of each tool, and nothing else. Say what the tool is for, and name each field:

```yaml
# workflow.yaml
deploy:
  apiServer:
    routes:
      - path: /orders
        methods: [POST]
        description: Look up an order of the web shop by its number
```

```yaml
# resources/orders.yaml
validations:
  routes: [/orders]
  required: [order]
  rules:
    - {field: order, type: string, description: "The order number, such as A-1042"}
```

A call with a wrong field gets the reason as its answer, so the model can correct it.

## Keys and other variables

An app does not see the variables that you set in a terminal. Put a key in one of these places:

- the `.env` file of the project
- your own settings, with `kdeps config`

`kdeps export mcp` names what the agent would miss.

## Files

The steps run in the folder of the project, so `data.csv` in a step is the one in that folder. The app can start several copies of the agent at the same time, for example one for each window.

## Long calls and approvals

An app gives up on a call after a time of its own. Codex waits 60 seconds: set `tool_timeout_sec` for the server in `~/.codex/config.toml` to wait longer. A step with `approval:` waits for you too. An app that shows the progress of a call shows the command to approve it.

## An agent on a server

An agent that runs with `kdeps run` can serve apps on other computers. Set `mcp:` in the workflow:

```yaml
deploy:
  apiServer:
    mcp: {}
```

`kdeps run` prints the MCP address. Give each person a token with `kdeps config --add-client NAME`, and use HTTPS. In Claude Code:

```bash
claude mcp add --transport http shop https://agent.example.com/mcp --header "Authorization: Bearer $AGENT_TOKEN"
```

In Cursor, in `~/.cursor/mcp.json`:

```json
{
  "mcpServers": {
    "shop": {
      "url": "https://agent.example.com/mcp",
      "headers": {"Authorization": "Bearer YOUR_TOKEN"}
    }
  }
}
```

## When it does not work

| What you see | What to do |
|---|---|
| The app does not show the agent | Quit the app and start it again. Claude Desktop keeps running when you close its window |
| The agent is there, but does not start | Run `kdeps run --plan --mcp` in the project. It shows what is missing |
| A step does not find a program | Run `kdeps export mcp --for APP --save` again in a terminal that finds it |
| It stopped after you moved the project | Run `kdeps export mcp --for APP --save --force` in the new folder |
| Something else | Read the log of the app. Claude Desktop writes `mcp-server-NAME.log` in `~/Library/Logs/Claude` (macOS), `%APPDATA%\Claude\logs` (Windows) or `~/.config/Claude/logs` (Linux) |

To take the agent away, delete its entry from the settings of the app, or run `claude mcp remove NAME` or `codex mcp remove NAME`.

## See also

- [MCP server](/reference/workflow/input-sources#mcp-server): the protocol, the answers and `apiServer.mcp`
- [Call your agent from a program](/workflow/call-your-agent)
- [Function calling](/workflow/tools): the other way round, tools that your agent uses
