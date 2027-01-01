# Subagents reference

This page lists every field and option. The [overview](/workflow/agent-loop/subagent) shows what it does and a first example.


A subagent is a fresh agent loop. It starts without the conversation and sees only its task. The model starts one with the `subagent` tool. Judges and knowledge extraction use the same channel. All of them use the subagent channel's model: the `subagent` setting, or the model of the chat when there is none. The turn, compaction, and branch summaries stay on the chat's model.

```text
turn -> subagent {task, instructions, tools}
          |
          v
        fresh loop: system prompt = instructions, user = task,
        tools = read-only (or all, if set), no subagent tool
          |
          v
        report -> tool result of the turn
```

Each runs beside the turn where it can:

| Subagent | When it runs |
|---|---|
| `subagent` calls a reply opens with | in parallel, in one round; each call gets its own report |

Parallel work runs on the same scheduler and cap as workflow resources: the [`parallel` event](/reference/workflow/execution-flow#independent-resources) (4 at the same time). `loop.subagents.parallel` sets another number for one chat.

## The subagent tool

The model calls `subagent` when a task needs a second opinion with no shared assumptions, such as reviewing a design or a change.

```json
{
  "task": "Review docs/designs/webhooks.md. List missing failure cases.",
  "instructions": "You are a strict reviewer. Lead with what is wrong.",
  "tools": "read_file, list_files, search_local"
}
```

- `task` is the whole job: the subagent knows nothing else, so it names files by path.
- `instructions` becomes the subagent's system prompt, for example a reviewer persona.
- `tools` lists read-only tools (tier `T0` in `policy/permission.yaml`). The default is every read-only tool of the chat. kdeps refuses a write tool or `bash_exec` before the subagent starts, unless the chat sets [`subagents.tools: all`](#settings-of-the-subagents).
- With `subagents.tools: all`, a subagent whose call names tools still has `read_file` when the chat has it. A model often names only `edit_file` for a task that changes a file, and the subagent must read the file first.
- Names from other agents also work: `prompt` or `description` for `task`, `system` or `role` for `instructions`, and `task` or `spawn_agent` for the tool.
- A subagent cannot start another subagent. For a subagent that only reads, the `subagent-max-rounds` event (20) sets the maximum number of tool rounds. With `tools: all` the limit is 200: see `maxRounds` below.

## Settings of the subagents

`loop.subagents` sets what the subagents of a chat can do:

```yaml
# resources/team.yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  loop:
    tools: [read_file, edit_file, bash_exec]
    subagents:
      tools: all         # read-only | all
      parallel: 29       # how many run at the same time
      maxRounds: 50      # tool rounds of each one
      workspace: copy    # copy | shared
      workers: []        # addresses of kdeps worker
```

| Key | What it does | Default |
|---|---|---|
| `tools` | `read-only`: a subagent reads and reports. `all`: it has every tool of this loop | `read-only` |
| `parallel` | How many subagents run at the same time | 0: the `parallel` event (4) |
| `maxRounds` | The maximum number of tool rounds of one subagent | 0: the `subagent-max-rounds` event (20) for `read-only`, the `agent-max-rounds` event (200) for `all` |
| `workspace` | `copy`: each subagent works in its own copy of the git repository. `shared`: all of them work in one folder | `copy` |
| `workers` | Addresses of [`kdeps worker`](#subagents-on-other-computers). The subagents run there, not on this computer. Needs `tools: all` and `workspace: copy` | none |

`workspace` counts only with `tools: all`.

### The copy of the repository

A copy is a git worktree in the temporary folder of the system. It starts with the files as they are at that time, also the changes that are not committed.

1. The subagent works in its copy. Paths of the repository in its task and in its tool calls go to the copy.
2. When it is done, kdeps merges its changes into your folder and does not commit them. What you staged stays staged.
3. If a file has other changes on the same lines, nothing of that subagent goes to your folder. All its work is on a branch `kdeps/subagent-...`, and the chat reads the name of the branch and the files.
4. kdeps deletes the copy.

- The work of a subagent that fails goes to a branch too.
- When a subagent changed no file, the chat reads that with its report. A small model otherwise takes every report for finished work.
- The chat cannot end its turn on such a subagent in silence. Before the turn ends, kdeps asks the model to start the subagent again, to make the change itself, or to say that the task is not done (the harness entry `nudge-subagent-unchanged`). When the model answers again and nothing changed a file that the task names, kdeps puts the task under the answer: `[kdeps: a subagent changed no file. If its task was to change files, that task is NOT done: ...]`. A subagent whose task was only to read or to run a command gets this line too.
- Commits that a subagent makes stay on its branch. Its changes also go to your folder.
- Files that git ignores, such as `node_modules` and `.env`, are not in the copy. A command that needs them must make them first.
- The copies need git 2.38 or later.
- In a folder that is not a git repository, the subagents work in that folder, one after the other. Set `workspace: shared` to run them at the same time.
- A copy keeps the work of the subagents apart. It is not a sandbox: a command can still reach the full computer.

### Limits and permissions

- The [permission mode](/reference/safety) and your policy file count for each call of a subagent. In ask mode, you get one question at a time.
- Each subagent with `tools: all` has its own budget of web, command, file and code calls.
- Steps, components and connectors of the project run in the folder of the project, not in the copy.
- Each subagent makes its own model calls. 29 subagents with `maxRounds: 20` each are about 580 calls. With no `maxRounds`, a subagent with `tools: all` can take 200 rounds, so 29 of them can make about 5,800 calls. Set `maxRounds`.

### Many model servers

A chat with `model: router` and the [`round_robin` strategy](/workflow/resources/llm-routing#strategy-round-robin) gives each subagent the next route of `llm.models`. With `parallel: 29` and three model servers, each server gets about ten subagents:

```yaml
# ~/.kdeps/config.yaml
llm:
  strategy: round_robin
  models:
    - model: qwen2.5-coder
      backend: openai
      base_url: http://192.168.1.50:8000/v1
    - model: qwen2.5-coder
      backend: openai
      base_url: http://192.168.1.51:8000/v1
    - model: qwen2.5-coder
      backend: openai
      base_url: http://192.168.1.52:8000/v1
```

```yaml
# resources/team.yaml
chat:
  model:
    name: router
  loop:
    subagents:
      tools: all
      parallel: 29
```

- One subagent keeps its route for all its rounds.
- This is true for subagents that only read, for subagents with `tools: all`, and for subagents on [workers](#subagents-on-other-computers).
- The other strategies do not do this: all the subagents use the model that the chat got.
- If [`subagent:`](#the-subagent-channel) names a model or `free`, that setting is used, not the routes.
- kdeps starts only the model of the chat. A route on `file`, `gguf` or `ollama` without a `base_url` is not given to a subagent, unless it is the route of the chat. Give such a route a `base_url` of a server that runs.
- With no `subagent` setting, judges and the other calls of the subagent channel use the model of the chat.

## Subagents on other computers

`kdeps worker` waits for subagents of a chat that is on another computer:

```bash
KDEPS_WORKER_KEY=... kdeps worker --host 0.0.0.0 --parallel 8
```

| Flag | Default | What it does |
|---|---|---|
| `--host` | `127.0.0.1` | The address to listen on. `0.0.0.0` is every address of the computer |
| `--port`, `-p` | `8200` | The port |
| `--parallel` | `4` | How many subagents run on this worker at the same time |
| `--model`, `--backend`, `--base-url` | the ones of the chat | Another model for the subagents of this worker |

Set `KDEPS_WORKER_KEY` to the same key on the workers and on the computer with the chat. A worker does not start without a key.

1. kdeps sends the task and the files of the git repository, also the changes that are not committed. It does not send the history, the remotes, or the files that git ignores.
2. The worker with the fewest subagents of the chat takes the task. If a worker is full or off, another one takes it. If all of them are full, the task waits.
3. The subagent works in a new folder on the worker. That computer needs git and the programs that the task uses.
4. The changes come back as one change, and kdeps merges them into your folder [as from a copy](#the-copy-of-the-repository).

- **Model.** A subagent uses the model of the chat, or its route when the chat uses [many model servers](#many-model-servers). If the address of the model server is `localhost`, or if there is none, the worker uses its own server for that model: the `base_url` of that model in `llm.models` of the worker's `config.yaml`, or `--base-url`. Keys of model providers are not sent: set them on each worker.
- **Tools.** A subagent gets the built-in tools of the chat. Steps, components, connectors, MCP servers and memory of the project do not work on a worker.
- **Permissions.** The stricter permission mode of the two computers counts, and the policy file of each one. In ask mode, workers do not run.
- **Personal data.** A chat with `mask` cannot use workers.
- **Stops.** If a worker stops during a task, the subagent fails and its changes are lost. kdeps does not start that task again by itself, because it can have changed something outside the folder.

::: warning
Whoever has the key can run commands on the worker. The key and the files go over the network as plain text. Use a private network or a VPN, or put HTTPS in front of the worker. To keep subagents away from the other files of a worker, run it in a container or as a user of its own.
:::

## Test a chat that uses subagents

A [test case](/reference/workflow/testing#have-the-model-call-a-tool) has no model, so a subagent cannot run in it. Give its report with `result:`:

```yaml
mock:
  review:
    toolCalls:
      - name: subagent
        arguments: {task: "Review webhooks.md"}
        result: "No retry after a timeout."
    reply: "One problem: no retry after a timeout."
```

## The subagent channel

`subagent:` under `llm:` sets the channel's model:

```yaml
# ~/.kdeps/config.yaml
llm:
  subagent: current    # current | free | a model id
```

A workflow chat can have its own setting, which wins over `config.yaml`. It takes the same values and can be an expression:

<div v-pre>

```yaml
# resources/review.yaml
chat:
  model:
    name: gpt-4o
    subagent: gpt-4o-mini     # current | free | a model id
  context:
    prompt: "{{ input('message') }}"
  loop:
    tools: [read_file, search_local]
```

</div>

- `current` is the chat's model (the default).
- `free` picks from the larger half of the OpenRouter free catalog (`models/openrouter`), one id per call.
- Any other id is a pin. A catalog id uses that provider. A slash id that is not in the catalog goes to OpenRouter. Any other name uses the chat's backend.

`kdeps knowledge build --extract` uses the same order: `--model`, then `subagent:` under `llm:` when it names a model, then `model:` under `knowledge:` `extract:`, then the current model. The link graph still rebuilds without a model.

```bash
kdeps knowledge build --extract
kdeps knowledge build --extract --model google/gemma-4-31b-it:free
```

An unserved local chat model still skips extraction and roster generation. Pointing the channel at another provider runs those calls without that local server.
