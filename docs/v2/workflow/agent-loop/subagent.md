# Subagents

A subagent is a fresh agent loop. It starts without the conversation and sees only its task. The model starts one with the `subagent` tool.

```text
turn -> subagent tool (task) -> fresh loop (read-only tools) -> report -> turn
```

```yaml
# ~/.kdeps/config.yaml
llm:
  subagent: current    # current | free | a model id
```

One chat can set its own: `model.subagent` in the workflow.

## Subagents that do the work

By default a subagent only reads. With `subagents.tools: all`, each subagent has every tool of the chat. It can change files, run commands and use git, round after round, until its task is done or it reaches 200 tool rounds. Set `subagents.maxRounds` to a lower number to limit the cost.

```yaml
# resources/team.yaml
actionId: team
chat:
  model:
    name: qwen3-coder
  context:
    prompt: "Fix every open item in TODO.md. Give each one to its own subagent."
  loop:
    tools: [read_file, edit_file, write_file, bash_exec]
    subagents:
      tools: all       # read-only (default) | all
      parallel: 29     # how many work at the same time
```

In a git repository, each subagent works in its own copy. When it is done, kdeps puts its changes in your folder and does not commit them. If two subagents change the same lines, the work of the second one goes to a git branch, and the chat gets the name of the branch.

`parallel` is any number. All the subagents can use one model server: the server then answers that many requests at the same time.

To share the subagents over many model servers, set `model: name: router` in the chat and the `round_robin` strategy in `~/.kdeps/config.yaml`. Each subagent then gets the next server of `llm.models`. See [Many model servers](/reference/agent-loop/subagent#many-model-servers).

## Subagents on many computers

`kdeps worker` lets another computer run subagents of your chat. Start it on each computer, with the same key:

::: code-group

```bash [macOS or Linux]
export KDEPS_WORKER_KEY=...          # a long random key, the same on all computers
kdeps worker --host 0.0.0.0          # listens on port 8200
```

```powershell [Windows (PowerShell)]
$env:KDEPS_WORKER_KEY = "..."        # a long random key, the same on all computers
kdeps worker --host 0.0.0.0          # listens on port 8200
```

:::

Then name the workers in the chat:

```yaml
# resources/team.yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  loop:
    subagents:
      tools: all
      parallel: 29
      workers:
        - http://192.168.1.60:8200
        - http://192.168.1.61:8200
```

kdeps shares the subagents over the workers. Each one gets the files of your git repository, works on its own computer, and sends its changes back to your folder.

## What to know

- The model decides when to start a subagent. A typical task is a review of a design or a change, where a second opinion helps.
- The model can also do the work itself, with each tool in `tools`, also when you ask for a subagent. To keep a chat from writing, do not list a write tool.
- A subagent makes its own model calls, so it is slow with a local model. With `qwen3.5:4b` on 4 processor cores and no graphics card, one task took about 13 minutes.
- Without `subagents.tools: all`, kdeps refuses a write tool or `bash_exec` before the subagent starts.
- A subagent cannot start another subagent. One that only reads stops after 20 tool rounds.
- The report of the subagent goes back to the model as a tool result.
- Every loop with tools has the `subagent` tool. You do not list it.

## Read next

- [Subagents reference](/reference/agent-loop/subagent) - every key, option and detail
