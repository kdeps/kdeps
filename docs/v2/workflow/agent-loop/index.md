# Agent loop

The agent loop is a workflow `chat` with [`loop:`](/reference/resources/llm#agent-loop). How many tool rounds it takes depends on the task. A one-step task ends after that action. A larger task keeps iterating. Each round adds what happened to the context, and the task at hand stays with that context. After many tool rounds, the model says `OK: everything is done`. kdeps marks the job and every task finished, and then the next resource runs.

```text
input -> chat (loop:) -> tool rounds -> answer -> next resource
```

<div v-pre>

```yaml
# resources/assistant.yaml
actionId: assistant
chat:
  context:
    prompt: "{{ input('message') }}"
  loop:
    tools: [read_file, edit_file, bash_exec]   # omit to offer every built-in tool; none for no tools
```

</div>

`loop: true` turns the loop on with its defaults, and `loop: false` (or no `loop:`) keeps the chat to one model call. See [the three forms](/reference/resources/llm#agent-loop).

A chat that only has to remember the conversation needs no tools: set `loop.tools: none` and a `loop.session`. See [the chat with memory](/reference/resources/llm#agent-loop).

Run `kdeps new my-agent --template assistant` to get a working agent.

## Read next

- [Agent loop reference](/reference/agent-loop/) - every key, option and detail
- [Workflow](/workflow/) - the YAML pipeline
- [Input sources](/workflow/input-sources) - API, bot, file, or interactive prompt
