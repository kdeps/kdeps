# Knowledge vault

The knowledge vault is a folder of markdown notes on your computer. Every `chat` call gets the notes that are related to its prompt. No model call is necessary to find them.

```text
chat prompt -> recall (no model) -> up to 8 matching notes (name + summary) -> model
```

## A first example

1. Make the vault: `kdeps knowledge init`. The folder is `~/.kdeps/notes`.
2. Write a note, `~/.kdeps/notes/shared/Refunds.md`. Plain text is enough:

   ```markdown
   The refund window is 45 days. The money goes back to the card.
   ```

3. See what a chat gets: `kdeps knowledge recall "what is the refund window"`.
4. Let a chat answer with the text of the notes:

<div v-pre>

```yaml
# resources/answer.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  rag:
    noteText: true       # the text of the notes too; default false: names and summaries
    # knowledge: false   # no notes for this call
```

</div>

A chat with the `read_file` tool gets the path of each note, and opens the ones that it needs.

All workflows on the computer share one vault. The answers of a public chat can repeat your notes: set `knowledge: false` there, or [give the agent its own vault](/reference/agent-loop/knowledge#one-vault-for-each-agent).

## Read next

- [Knowledge vault reference](/reference/agent-loop/knowledge) - every key, option and detail
