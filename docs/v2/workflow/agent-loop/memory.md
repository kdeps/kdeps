# Persistent memory

Persistent memory keeps facts across agent sessions for one project. It is one store for all callers, not the history of a chat.

- For a bot that remembers the conversation with each person, use `loop.session`: see [Chat bots](/workflow/chat-bots#how-the-bot-works).
- To delete conversations, see [Your data on disk](/workflow/data-on-disk#delete-conversations-and-other-personal-data).

Each entry is a markdown note in the knowledge vault:

```markdown
---
key: decision:louvain
type: decision
summary: Louvain first, Leiden later.
---
Louvain first, Leiden later.
```

Turn it on for a chat with `loop:`:

<div v-pre>

```yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ input('message') }}"
  loop:
    tools: [read_file, memory_save, memory_query]
    memory: true
```

</div>

The model sees the saved facts at each turn, and saves new ones. It calls `memory_save`, or writes a `[MEMORY: key] value` line that kdeps saves and takes out of the answer. The memory belongs to the folder that you start kdeps in. `kdeps new my-agent --template assistant` makes an assistant with memory.

To change or remove a fact, edit or delete its file in `~/.kdeps/notes/projects/<project>/memory/`.

A project has one memory for all its callers. Do not use it for a public chat: one visitor can read what another one said. Use [`loop.session`](/reference/resources/llm) there.

## Read next

- [Persistent memory reference](/reference/agent-loop/memory) - every key, option and detail
- [Session configuration](/workflow/sessions) - HTTP session storage across requests from the same caller
- [Agent loop](/workflow/agent-loop/) - how the loop works
