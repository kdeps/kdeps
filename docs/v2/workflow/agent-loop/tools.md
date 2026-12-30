# Built-in tools

The [agent loop](/workflow/agent-loop/) can call a set of built-in tools: files, edits, shell, web search, memory, data and actions. Each tool is a YAML definition in the `tools` asset set. kdeps registers a tool that needs credentials only when you set them.

```yaml
# resources/assistant.yaml
chat:
  loop:
    tools: [read_file, edit_file, bash_exec]
```

With no `tools:` list, the model gets every built-in tool that is installed, with two exceptions. It gets the memory tools only when the chat has `memory: true` (or the run has `--memory`). It gets `knowledge_recall` only when the list names it. `tools: none` gives it no tools.

## The tools that you use most

| Tool | What the model does with it |
| :--- | :--- |
| `read_file`, `list_files` | Reads a file, or lists a folder |
| `write_file`, `edit_file` | Makes a file, or changes a part of one |
| `bash_exec` | Runs a shell command |
| `web_search`, `web_scraper` | Finds pages, and reads the text of one page |
| `http_request` | Calls an HTTP API |
| `search_local` | Searches the files of the project |
| `calculator` | Does arithmetic |
| `sql_read` | Reads from a database connection, with no changes |
| `memory_save`, `memory_search` | Keeps a fact, and finds it in a later session |
| `ask_question` | Shows the user a question and ends the turn. The next message of the user is the answer |

To see all the tools, or what the model is told about one tool:

```bash
kdeps info tools             # the full list
kdeps info tools/read_file   # one tool
```

## Limit what the tools can do

By default the tools have full access: they can write files and run commands. Set a permission mode to limit them:

```bash
KDEPS_PERMISSION_MODE=read-only kdeps run --dev
```

| Mode | The model can |
| :--- | :--- |
| `read-only` | Read, search and look up. A call that changes something is refused. |
| `workspace-write` | Also write files and run `bash_exec`. |
| `ask` | Do a change only after a person approves the call. In the chat prompt, kdeps asks in the terminal for each change: yes one time (also Enter), allow always for this session, or deny. In a workflow that `kdeps run` serves, the call waits as a step with `approval:` does: `kdeps approve` lists it, and `kdeps approve ID` or `kdeps reject ID` answers it. With no answer in 24 hours, the call is refused. |
| `danger-full-access` | Do everything. This is the default. |

The mode also counts for the steps that you write: `read-only` refuses a step that changes something. No mode asks about a step. In `ask` mode, a step runs with no question, and only the tool calls of a model ask. See [Limits for the steps of a workflow](/reference/agent-loop/tools#limits-for-the-steps-of-a-workflow).

To keep the mode for one project, put the line in its `.env` file. `kdeps validate` shows the mode, for example `Tool permissions: read-only (calls that need more are refused)`. A refused call gives the model a `permission denied` error, and the model tells the user.

## Read next

- [Built-in tools reference](/reference/agent-loop/tools) - every key, option and detail
- [Approval tokens](/workflow/agent-loop/approvals) - let one refused call through
- [Fenced tools](/workflow/agent-loop/fenced-tools) - how kdeps keeps a model on its tools
- [Agent loop](/workflow/agent-loop/) - overview
