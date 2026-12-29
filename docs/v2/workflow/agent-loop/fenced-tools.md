# Fenced tools

A model has two bad habits with tools. It uses a sandbox of its own, where your files are not there. Or it says "I created the file" when it called no tool. kdeps corrects the two, and there is nothing for you to set.

- kdeps tells every model to use the kdeps tools, not a sandbox of its own. "Fenced" is the name for a tool call that the model writes as a marked block of text.
- When a model reports work but called no tool, kdeps tells it to make the call:

```text
model: "Created [notes.md](...)"          <- no tool ran this turn
kdeps: nudge-unbacked-claim               <- "You made no tool call this turn..."
model: <invoke name="write_file">...      <- the real call
kdeps: write_file result -> model answers
```

## Read next

- [Fenced tools reference](/reference/agent-loop/fenced-tools) - every key, option and detail
