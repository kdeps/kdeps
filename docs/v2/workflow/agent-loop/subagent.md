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

## What to know

- The model decides when to start a subagent. A typical task is a review of a design or a change, where a second opinion helps.
- A subagent only reads. kdeps refuses a write tool or `bash_exec` before the subagent starts.
- A subagent cannot start another subagent, and it stops after 20 tool rounds.
- The report of the subagent goes back to the model as a tool result.
- Every loop with tools has the `subagent` tool. You do not list it.

## Read next

- [Subagents reference](/reference/agent-loop/subagent) - every key, option and detail
