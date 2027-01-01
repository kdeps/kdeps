# Approval tokens for a refused tool call

When the [permission mode](/reference/agent-loop/tools#permission-modes) denies a tool call, the agent can request a one-time exception with an approval token. Only you can grant a token.

The agent asks with the tool `approval_request` (name it in `loop.tools`) and gives you the id of the token. You grant it in another terminal:

```bash
kdeps approve apt-1
```

Then tell the agent to go on. The token covers one call.

To make a step of a workflow wait for a person, use [`approval:`](/workflow/approvals) on the step.

## Read next

- [Approval tokens reference](/reference/agent-loop/approvals) - every key, option and detail
- [Agent loop](/workflow/agent-loop/) - overview
- [Built-in tools](/workflow/agent-loop/tools) - permission modes and the full tool catalog
