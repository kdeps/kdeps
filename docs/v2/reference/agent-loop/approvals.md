# Approval tokens reference

This page lists every field and option. The [overview](/workflow/agent-loop/approvals) shows what it does and a first example.


When the [permission mode](/reference/agent-loop/tools#permission-modes) denies a tool call, the agent can ask for a one-time exception with an approval token. A token covers one call. The permission mode does not change. Only you grant it: the agent can request, list and revoke tokens, never grant one.

## How it works in practice

Name `approval_request` in `loop.tools`, or use `loop: true`, which offers every tool:

```yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  loop:
    tools: [read_file, bash_exec, approval_request]
```

1. You start the workflow with `KDEPS_PERMISSION_MODE=read-only kdeps run`.
2. The agent calls a tool that needs more, for example `bash_exec` with `rm -rf /tmp/cache`. kdeps denies the call.
3. The agent calls `approval_request` with `tool_name: bash_exec` and `action: rm -rf /tmp/cache`. This makes a `pending` token.
4. The agent stops and gives you the id of the token, for example `apt-1`.
5. You grant it in another terminal. With no id, `kdeps approve` lists what waits:

   ```bash
   kdeps approve
   kdeps approve apt-1    # or: kdeps reject apt-1
   ```

6. You tell the agent to go on. It makes the same call again. The call runs and uses the token.

You can also grant a token through the [kdeps API](/reference/api), with the tool `approval_grant`.

## What a token covers

The `action` of a token must be the same text as the command, file path, URL, query or expression of the call. For a tool that has none of these, it is the arguments of the call as JSON. Read the action before you grant it. For `write_file`, the token covers the path, not the content.

An approval token does not open a tool of tier T2 (`ask`) or T3 (`token`). A T2 tool asks a person at each call. A T3 tool needs a different token, a [capability token](/reference/agent-loop/tools#permission-modes) from `kdeps allow`: it covers each call of the tool until its time ends, not one call. (`kdeps allow` is new after 3.50.0. In 3.50.0 and older, the commands are `token grant`, `token list` and `token revoke`.)

## Tools

| Tool | Description |
|------|-------------|
| `approval_request` | Make a pending token for one tool and action |
| `approval_grant` | Grant a pending token. Not offered to the model: `kdeps approve` calls it on the kdeps API |
| `approval_list` | List all tokens with status |
| `approval_revoke` | Revoke a granted or pending token |

These tools work in each permission mode, also in `read-only`.

## Lifecycle

- **Pending** - the agent asked. The token waits for your approval
- **Granted** - you approved the exception
- **Consumed** - one tool call used the token. You cannot use it again
- **Expired** - 15 minutes ended after you granted the token, and no tool call used it. kdeps 3.48.0 and older count 5 minutes from the request of the agent, so a token can end before a slow local model makes the call: approve, then tell the agent to go on at once
- **Revoked** - you rejected it, or `approval_revoke` revoked it

Tokens are in the memory of the kdeps process. They end when kdeps stops.

## See also

- [Agent loop](/workflow/agent-loop/) - overview
- [Built-in tools](/workflow/agent-loop/tools) - permission modes and the full tool catalog
