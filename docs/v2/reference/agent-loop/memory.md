# Persistent memory reference

This page lists every field and option. The [overview](/workflow/agent-loop/memory) shows what it does and a first example.


Persistent memory stores and recalls facts across agent sessions for one project. [Session storage](/workflow/sessions) is different: it persists across HTTP requests from one caller.

Persistent memory is mostly for a chat with `loop:`. [Turn it on](#configuration) with `loop.memory: true`. The memory tools and functions also work in other workflow steps, with no setting (see [Memory in a workflow](#memory-in-a-workflow) below). For how the agent decides what to remember and what to show the model each turn, see [Memory internals](/reference/agent-loop/memory-internals). Memory holds the current work's short facts. The long-term story (sessions, decisions, gotchas across projects) belongs in the [knowledge vault](/workflow/agent-loop/knowledge).

## Find it on this page

| You want to | Go to |
|---|---|
| Turn memory on for a chat | [Configuration](#configuration) |
| Know where the facts are on disk | [How it works](#how-it-works) |
| Keep the memory after you move the project folder | [Move or rename the project folder](#move-or-rename-the-project-folder) |
| Know the tools that the model calls | [Built-in memory tools](#built-in-memory-tools) |
| Use memory in a step with no `loop:` | [Memory in a workflow](#memory-in-a-workflow) |

## How it works

Each fact is one markdown note in the [knowledge vault](/workflow/agent-loop/knowledge), in `<vault>/projects/<project>/memory/`. The default vault is `~/.kdeps/notes`. An entry has a key, a value, a type, timestamps and optional references to other entries:

```markdown
<!-- ~/.kdeps/notes/projects/kdeps/memory/decision-louvain.md -->
---
key: decision:louvain
type: decision
created: 2026-10-15T09:12:03Z
updated: 2026-10-15T09:12:03Z
summary: Louvain first, Leiden later.
references: ["fact:vault"]       # memory keys this entry depends on
links: ["[[projects/kdeps/memory/fact-vault]]"]   # the same, as links for the knowledge graph
---
Louvain first, Leiden later.
```

**Which project.** The memory belongs to the folder that you start kdeps in:

- The project is the one whose card (`projects/<project>/<project>.md`) lists that folder.
- If there is none, kdeps makes a project at the first save. Its name is the name of the git repository root, or of the folder.
- If another folder already uses that name, the name of the parent folder goes in front.

**What the model sees.** Each turn gets one `<memory>` block, made again for the request of that turn. Thus a fact that the model saves in one turn is there in the next turn. The entries are in the order of the work, and the newest task that is not complete has a mark. A model that takes over after a switch then knows where to continue. Format: [Memory internals](/reference/agent-loop/memory-internals#prompt-injection).

**Other details.**

- Because entries are vault notes, the knowledge graph indexes them, and [recall](/reference/agent-loop/knowledge#recall) can give them to the workflows of the same project.
- A note that you write by hand in the `memory/` folder is an entry too. Its key is its title.
- Captures of thinking and of tool results go in a hidden `memory/.auto/` folder, outside the link graph.
- Older versions kept the memory in `~/.kdeps/memory/`. The first time that the memory of a folder loads, kdeps moves it into the vault and renames the old database to `memory.bolt.moved`.

### Move or rename the project folder

In a release after 3.50.0, [`kdeps rename shop store`](/workflow/rename-agent) moves the folder with its memory.

The memory belongs to the folder. After you move or rename it, the chat starts with an empty memory, and kdeps logs a warning with the name of the project that was there before. Tell kdeps that it is the same project:

```bash
cd ~/work/shop
kdeps knowledge move shop      # the project shop is in this folder now
```

The notes that the chat saved in the new folder go into the project too. Of two notes with the same key, the newer one stays. kdeps does not do this by itself, because a different project can have the same folder name.

### One memory for all projects

`KDEPS_MEMORY_GLOBAL=1` shares one store across every project, in `<vault>/shared/memory/`. Session storage (the conversation history) stays separate for each folder.

## Built-in memory tools

The model has four memory tools:

| Tool | Description |
|------|-------------|
| `memory_save` | Save a fact with a key and a value. Use short keys that tell what the fact is. |
| `memory_search` | Find entries by words in the key or the value. Returns 20 matches at most, best first. Each value is cut at 500 characters. |
| `memory_query` | Filter and join the entries and the recent tool calls. See [Relational query](#relational-query-memory-query). |
| `memory_delete` | Remove an entry by key. |

There is no `memory_list` tool, because the model already has the keys in its prompt.

The model does not look in memory before each action. The prompt tells it to look in these conditions: the task refers to earlier work, the prompt does not have a fact, or it is the first turn after a model switch, a resume or a compaction.

## memory_save

Creates or updates a memory entry. kdeps writes the entry to disk immediately.

```json
{
  "name": "memory_save",
  "parameters": {
    "key": "project_name",
    "value": "kdeps - Go module github.com/kdeps/kdeps/v3"
  }
}
```

## memory_search

Finds entries where a query word appears in the key or value. Case and accents do not count, and the words can be in any language. A key hit ranks above a value-only hit. More words matched ranks above fewer. A newer update breaks a tie.

```json
{
  "name": "memory_search",
  "parameters": {
    "query": "project"
  }
}
```

Returns the entries that match, as formatted text. It prints a maximum of 20 matches, with the best match first. It cuts each value at 500 characters (a cut value ends in `...`). If there are more matches, the header gives the number found and the number shown. The last line gives the number that it did not show:

```
Found 2 memory entries:
- project_name: kdeps - Go module github.com/kdeps/kdeps/v3
- project_structure: Monorepo layout: cmd/, pkg/ (25 packages), docs/, tests/
```

```
Found 25 memory entries (showing 20):
- match-00: shared fact
... and 5 more (narrow the query to see them)
```

No memory hits falls through to a local file search of the working directory, also capped at 20 matches. The file-search JSON is cut if it exceeds the tool-result byte cap.

## memory_delete

Removes a single entry by key.

```json
{
  "name": "memory_delete",
  "parameters": {
    "key": "stale_fact"
  }
}
```

## Relational query (memory_query)

`memory_query` runs a relational query (select, project, join, union) on two relations that kdeps makes from the agent state. Use it to filter by field, combine facts from different sources, or find relations between past tool calls:

| Relation | Fields | Source |
|---|---|---|
| `memory` | `key`, `value`, `namespace`, `type`, `references`, `createdAt`, `updatedAt` | Persistent memory entries |
| `tool_calls` | `name`, `args` (an object when the arguments are JSON, so `.args.command` works), `args_json` (the raw text), `result`, `timestamp` | Recent tool-call history (this session, most recent 200) |

A `memory_query` that is not in an agent loop, such as one in `tools.list`, reads the memory. Its `tool_calls` are empty.

The query language is [expr-lang](https://expr-lang.org/), the same engine `before:`/`after:` expressions use. `filter()`/`map()` are its own built-ins (select/project). `memory_query` adds `join()`/`union()`:

| Operation | Function | Example |
|---|---|---|
| Select (WHERE) | `filter(relation, predicate)` | `filter(memory, .type == "error")` |
| Project (columns) | `map(relation, expr)` | `map(memory, {key: .key, value: .value})` |
| Join | `join(left, right, leftField, rightField)` | `join(tool_calls, memory, "name", "key")` |
| Union | `union(a, b)` | `union(filter(memory, .type == "error"), filter(memory, .type == "decision"))` |

String matching uses infix operators, not function calls. `contains(...)` is a parse error. Put the field on the left:

| Match | Operator | Example |
|---|---|---|
| Substring | `contains` | `filter(memory, .value contains "latency")` |
| Prefix | `startsWith` | `filter(memory, .key startsWith "tool:read_file")` |
| Suffix | `endsWith` | `filter(memory, .key endsWith ":summary")` |
| Regex | `matches` | `filter(memory, .key matches "^tool:")` |
| Case-insensitive substring | `lower()` + `contains` | `filter(memory, lower(.value) contains "latency")` |
| Membership | `in` | `filter(memory, .type in ["error", "decision"])` |

`join` is an equi-join, merging rows with `left_`/`right_` prefixed field names so same-named fields never collide. No inequality/range-join or multi-field-key support today.

```json
{"name": "memory_query", "parameters": {"query": "filter(memory, .type == \"error\")", "limit": 20}}
```

The result has `rows` (capped at `limit`: the tool default is 50 and the `memory-query-rows-max` event caps it at 500), `count` (total matches before the limit), and `truncated` (bool). An empty query returns `memory_query: query is required`.

## Memory entry types

kdeps classifies entries automatically by key pattern, with the rules in the `memory/rules` asset (see [Memory rules](/reference/agent-loop/memory-internals#memory-rules)). The type sets the position of the entry in the [memory graph](/reference/agent-loop/memory-internals#memory-graph). It also sets if kdeps can prune the entry. The table lists the shipped rules.

| Type | Key patterns | Description |
|------|-------------|-------------|
| `prompt` | `prompt`, `goal`, `task` | User goals and task descriptions |
| `purpose` | `purpose`, `why`, `reason` | Rationale for decisions |
| `progress` | `progress`, `wip`, `in_progress` | Work in progress tracking |
| `result` | `result`, `output`, `done` | Completed work results |
| `status` | `status`, `state` | Current state information |
| `tool_result` | `tool:*` | Tool call outputs (20 per tool, the `memory-tool-results-limit` event) |
| `thinking` | `thinking:*` | The model's reasoning text for a round, across every thinking-capable backend - searchable via `memory_search`. Capped at 20 (the `memory-thinking-limit` event). |
| `decision` | `decision`, `decided` | Design decisions |
| `preference` | `preference`, `prefer`, `like` | User preferences |
| `context` | `context`, `env`, `config` | Environment context |
| `file` | `file`, `path`, `dir`, `last_files` | File references |
| `action` | `last_action` | Last action taken |
| `error` | `error`, `fail`, `bug` | Errors and failures |
| `note` | (default for unknown) | Uncategorized entries |
| `fact` | (not auto-assigned) | General facts; grouped with `note` as low-signal (both capped at 50 combined) |

## Memory in a workflow

The steps of a workflow can use the same memory. No flag or setting is necessary.

- A chat with `tools.list` can name `memory_save`, `memory_search`, `memory_delete` and `memory_query`.
- Expressions have `memory_save(key, value)`, `memory_search(query)`, `memory_list()` and `memory_delete(key)`. See [Memory functions](/reference/expression-functions#memory-functions).

`kdeps test` gives the evals an empty memory of their own. They do not read or change your notes.

## Configuration

`loop.memory` turns the memory of a chat with `loop:` on or off:

```yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  loop:
    tools: [read_file, memory_save, memory_query]
    memory: true
```

| `loop.memory` | What the chat does |
|---|---|
| left out | No memory. A memory tool in `loop.tools`, or `kdeps run --memory`, turns it on |
| `true` | The memory is in the prompt of each turn, and kdeps saves facts from each turn. With no `tools:` list, the chat also has the memory tools |
| `false` | No memory, also with `--memory`. kdeps does not offer the memory tools |

`tools: none` with `memory: true` works too. The model sees the memory and saves facts with `[MEMORY: key] value` lines.

The store is in `<vault>/projects/<project>/memory/` (default vault: `~/.kdeps/notes`). To change or remove a fact, edit or delete its file. In a container, keep [its `~/.kdeps` on a volume](/deploy/docker#keep-the-data).

**One memory for all callers.** A project has one memory. If different persons use the workflow, one person can read what another person said. `kdeps validate` and `kdeps run` warn when a public route or a chat bot reaches a chat with memory. For a conversation of each caller, use [`loop.session`](/reference/resources/llm).

## See also

- [Memory internals](/reference/agent-loop/memory-internals) - auto-extraction, the memory graph, prompt injection, compaction
- [Session configuration](/workflow/sessions) - HTTP session storage across requests from the same caller
- [Agent loop](/workflow/agent-loop/) - how the loop works
