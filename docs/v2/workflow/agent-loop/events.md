# Reactive LLM events

An event monitors one number. When the number crosses a limit, the event runs one action. Every limit of the agent loop is an event in YAML.

```text
measure tokens --> compare to threshold --> fire action (compact / fold)
```

```yaml
# ~/.kdeps/events/auto-compact.yaml
name: auto-compact
on:
  tokens: 30000            # used when kdeps does not know the size of the context window
  ctxWindowFraction: 0.75  # fire when the context window is 75% full
  minTurns: 4              # not before 4 turns
run: compact               # summarize the old turns
```

You do not have to write an event to start. kdeps has a set of them with good defaults, for example a limit on rounds and a summary of old turns when the context fills up. Write a file only to change one.

```bash
kdeps info events                 # the names
kdeps info events --verbose       # each with its version, and where kdeps uses them
kdeps info events/auto-compact    # one event
```

## Read next

- [Event guards](/workflow/agent-loop/events-guards) - stop a loop that repeats itself
- [Event presets](/workflow/agent-loop/events-presets) - change or turn off one event

- [Reactive LLM events reference](/reference/agent-loop/events) - every key, option and detail
