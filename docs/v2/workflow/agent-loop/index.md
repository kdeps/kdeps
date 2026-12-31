# Agent loop

The agent loop is a model step that calls tools. Add `loop:` to a `chat`, and the model reads files, runs commands or calls APIs, round after round, until it has the answer or reaches a limit.

```text
input -> chat with loop: -> tool rounds -> answer -> next resource
```

## When to use it

| The task | Use |
| :--- | :--- |
| One question, one answer | A `chat` with no `loop:`. It is one model call. |
| A chat that remembers the conversation | `loop:` with `tools: none` and a `session`. |
| Work where the model decides the steps | `loop:` with a list of tools. |

The other steps of the workflow keep their fixed order. The loop is one step: checks run before it, and the next resource runs after it.

## Try it

```bash
kdeps new helper --template assistant
cd helper
kdeps test            # checks the project: no model, a mock calls the tools
kdeps                 # opens a prompt; each line is one request
```

The template uses `ministral3`, a local model (3.2 GB). kdeps downloads it on the first run. A 1B model does not call tools. If the disk or the memory is too small, use a cloud model: `kdeps model NAME --backend PROVIDER`.

A local model that calls tools is slow on a computer with no graphics card: with 4 processor cores, an answer of the template needs 1 to 9 minutes. For an agent with a narrow job, [fewer built-in instructions](/workflow/agent-loop/events-presets#the-sections-of-the-system-prompt) make the wait shorter.

At the prompt, ask for work in the folder, such as `list the files here and say what each one does`. `/new` starts a new conversation, `/help` lists the other commands, and `/quit` stops.

## How it looks

<div v-pre>

```yaml
# resources/assistant.yaml
actionId: assistant
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ input('message') }}"
  loop:
    tools: [read_file, edit_file, bash_exec]   # the tools the model can call
    maxRounds: 25                              # the limit of model calls for a request
    session: "{{ get('session') }}"            # same id: same conversation
```

</div>

| Field | What it does |
| :--- | :--- |
| `tools` | The tools that the model can call. With no list, the model gets every built-in tool. `none` gives it no tools. |
| `maxRounds` | The limit of model calls for one request. The answer is one of them. With no `maxRounds`, the limit is 200. |
| `session` | Keeps one conversation for each id. With no `session`, each request starts a new one. |
| `subagents` | What the [subagents](/workflow/agent-loop/subagent) can do, and how many run at the same time. |
| `memory: true` | Keeps facts for later sessions. All callers share them. |

`loop: true` turns the loop on with its defaults.

## Keep it safe

- **List the tools.** With no `tools:` list, the model can call `bash_exec` and `edit_file`. List only what the task needs, most of all when the prompt has text that you do not control.
- **Set `maxRounds`.** Without it, one request can make 200 model calls (the `agent-max-rounds` event). On a hosted model you pay for each call, so set it for a public agent.
- **File tools stay in the workspace.** The workspace is the folder that you run kdeps from. For a path outside it, kdeps asks a person, and refuses the call when there is no person to ask. `/tmp` and `~/.kdeps` are open with no question, but the files of `~/.kdeps` that hold keys or settings always ask. See [Paths outside the workspace](/workflow/agent-loop/tools#paths-outside-the-workspace).
- **A person can approve a step.** See [Approval tokens](/workflow/agent-loop/approvals).

## Read next

- [Tutorial: build a notes helper](/tutorials/notes-helper) - an agent loop from an empty folder, step by step
- [Built-in tools](/workflow/agent-loop/tools) - the tools and the permission modes
- [Persistent memory](/workflow/agent-loop/memory) - facts that stay across sessions
- [Subagents](/workflow/agent-loop/subagent) - give a part of the work to a second agent
- [Judge panel](/workflow/agent-loop/judges) - a review of the answer before the chat returns it
- [Chat resource reference](/reference/resources/llm#agent-loop) - every key of `loop:`
- [The three forms of `loop:`](/reference/resources/llm#agent-loop) - `true`, `false`, or a mapping
