---
searchWords: example examples sample ideas inspiration what can I build use cases
---

# Examples

Each example is a complete project. Copy its files and run the command on its page. A local model needs no API key.

[Applications made with kdeps](/examples/apps) shows 11 complete applications, each with a video.

To build an agent one step at a time, do a [tutorial](/tutorials/). The [ready-made agents on kdeps.io](https://kdeps.io/examples) need no copy: [install one by name](/registry/ready-made), or [make a project of it](/registry/ready-made#change-an-example) to change it. In PowerShell, write the commands as [On Windows](#on-windows) shows.

## Start here

| Example | What it builds |
| :--- | :--- |
| [Document summarizer](/examples/file-processor) | Reads one file and returns a JSON summary |
| [Ask your documents](/workflow/answer-from-documents) | A page that answers questions from your PDF and Word files |
| [Sort your email](/workflow/sort-email) | Moves each new email to a folder |
| [Chat web app](/examples/chat-web-app) | A chat API and its web page |
| [Telegram bot](/examples/telegram-bot/) | A Telegram bot on a local model: a listener in, a connector out |
| [Showcase](/examples/showcase) | Short agents for common tasks |

## APIs and data

| Example | What it builds |
| :--- | :--- |
| [SQL-backed API](/examples/sql-api) | Queries and updates a database |
| [Login and sessions](/examples/session-auth) | A login that starts a session |
| [Authenticated API call](/examples/http-auth) | Calls an API with a token, retry and cache |
| [File upload](/examples/file-upload) | Accepts file uploads |
| [Static site](/examples/static-site) | Serves static files |

## Documents and search

| Example | What it builds |
| :--- | :--- |
| [Document search (RAG)](/examples/rag-search) | Indexes documents and searches them |
| [Local file search](/examples/local-file-search) | Searches files on disk |
| [Image analysis](/examples/vision) | Describes an uploaded image |

## Tools and agents

| Example | What it builds |
| :--- | :--- |
| [Function calling](/examples/function-calling) | A model that calls your resources as tools |
| [MCP server tools](/examples/mcp-tools) | Tools from an MCP server |
| [Two-agent agency](/examples/agency) | One agent that calls another |
| [Design review panel](/examples/design-review) | Parallel reviewers for a design document |

## Scripts and control flow

| Example | What it builds |
| :--- | :--- |
| [Python data processing](/examples/python-processing) | Converts data with a Python script |
| [Shell command API](/examples/shell-command-api) | Runs a shell command over HTTP |
| [Batch processing](/examples/batch-processing) | Processes a list of items in one request |
| [Conditionals and lists](/examples/control-flow) | Expressions for conditions and lists |
| [Inline resources](/examples/inline-resources) | Actions inside `before:` and `after:` |

## Components

| Example | What it builds |
| :--- | :--- |
| [Reusable component](/examples/custom-component) | A component you build and call |
| [Per-component env vars](/examples/component-env) | A different env value for each component |

More projects are in the [`examples/` folder on GitHub](https://github.com/kdeps/kdeps/tree/main/examples).

## On Windows

The pages write their commands for macOS and Linux. Git Bash and WSL run them as they are. If you are in the Command Prompt (`cmd.exe`), open PowerShell. In PowerShell, change them as follows:

| On the page | In PowerShell |
| :--- | :--- |
| `export NAME=value` | `$env:NAME = "value"` |
| `NAME=value kdeps run .` | `$env:NAME = "value"` on a line of its own, then `kdeps run .` |
| `$NAME` | `$env:NAME` |
| `curl` | `curl.exe` |
| `\` at the end of a line | A backtick |
| `-d '{"q": "Hello!"}'` | The JSON first, then `--data-binary '@-'` at the end |

::: details The commands of one page in PowerShell

The [Function calling](/examples/function-calling) page:

```powershell
$env:KDEPS_API_AUTH_TOKEN = "dev-token"
kdeps run .
```

```powershell
'{"q": "What is the square root of 144, and search for blue widgets?"}' | curl.exe -X POST http://localhost:16395/api/v1/tools `
  -H "Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

A file upload (`-F "file=@./report.pdf"`) and a call with no body need only `curl.exe` and the backtick. [Call your agent from a program](/workflow/call-your-agent#powershell) gives the reasons.

## Read next

- [Quickstart](/workflow/quickstart) - make your first agent
- [Tutorials](/tutorials/) - build an agent from an empty folder, one step at a time
- [Workflow](/workflow/) - what a workflow has and how a run starts
