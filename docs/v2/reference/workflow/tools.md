# Function calling reference

This page lists every field and option. The [overview](/workflow/tools) shows what it does and a first example.


With tools, an LLM can call other resources during a response. When the LLM decides that it needs a tool, kdeps runs the target resource. kdeps gives the result back to the LLM, and the LLM continues. The LLM sees only the output of the tool. It does not see the resource YAML.

This page covers `tools:` on a `chat:` resource. A chat with `loop:` also gets the [built-in tools](/workflow/agent-loop/tools).

```d2
direction: down

A: chat resource receives prompt {shape: oval}
B: "LLM: 'I need to calculate something'"
C: "resource: calcTool\ntool args become get('expression')"
D: "LLM: 'The answer is 42'"
E: final response {shape: oval}

A -> B
B -> C: "calls tool 'calculate'"
C -> D: output returned to LLM
D -> E
```

<div v-pre>

```yaml
# resources/chat.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  tools:
    list:
      - name: calculate
        description: Perform mathematical calculations  # LLM uses this to decide when to call
        script: calcTool                                # actionId of the resource to run
        parameters:
          expression:
            type: string
            description: Math expression to evaluate
            required: true
```

</div>

## Tool definition

```yaml
# resources/example.yaml
tools:
  list:
    - name: tool_name           # must be unique within this chat resource
      description: What it does # the LLM reads this to decide when to call it
      script: resourceId        # actionId of the resource that executes the tool
      parameters:               # inputs the LLM must supply
        param_name:
          type: string          # string, number, integer, boolean, object, array
          description: What this parameter is for
          required: true
```

`kdeps validate` reports a `script:` that no resource has, a name that is used twice, a name with characters that providers refuse (use letters, digits, `_` and `-`), an unknown `type:` and unknown keys.

## Tool types

## Resource-based tools

Tools that reference other kdeps resources:

<div v-pre>

```yaml
# resources/calc-tool.yaml
# The tool resource
actionId: calcTool
component:
  name: python
  with:
    script: |
      import json, os
      import math
      expr = os.environ.get("EXPRESSION", "")
      result = eval(expr, {"__builtins__": {}, "math": math})
      print(json.dumps({"result": result}))
    env:
      EXPRESSION: "{{ get('expression') }}"

---
# resources/llm-with-tools.yaml
# The LLM that uses the tool
actionId: llmWithTools
chat:
  context:
    prompt: "{{ get('q') }}"
  tools:
    list:
      - name: calculate
        description: Evaluate mathematical expressions
        script: calcTool
        parameters:
          expression:
            type: string
            description: "Math expression (e.g., '2 + 2', 'math.sqrt(16)')"
            required: true
```

</div>

### The step behind a tool

The keys of the step count when a model calls it:

- `flow.requires`: the steps that this request has not run yet run first, for each call. They can read the arguments.
- `validations.skip` and `validations.check`: they can read the arguments. A failed check is an error for the model.
- `approval:`: a person answers before the step runs. The model gets a "no" as an error.
- `flow.onError`: works as in any other step.

The input rules (`validations.required`, `validations.rules`) and the `routes` and `methods` limits check the request, so they do not apply to a tool call. The tool's `parameters` check the arguments.

### Tool calls in the log

`kdeps run` logs each tool call with its name, how long it took and the request id. A failed call is a warning with the error. The arguments are not in the log. This holds for `tools.list`, `tools.components` and a chat with `loop:`.

```text
[ INFO] Tool call completed
  tool: "calculate"  duration_ms: 84
[ WARN] Tool call failed
  tool: "search_database"  duration_ms: 1  error: "tool \"search_database\" did not run: \"query\" is required (the call has: no arguments)"
```

To test a tool with no model, see [Have the model call a tool](/reference/workflow/testing#have-the-model-call-a-tool).

## External MCP tools

Use `mcp:` instead of `script:` to call a tool on an external MCP server. The `mcp_call` kdeps API tool makes the call: it starts a local server for the call and stops it after, or it talks to a remote server over HTTP.

```yaml
# resources/example.yaml
tools:
  list:
    - name: tool_name
      description: What it does
      mcp:
        server: npx
        args: ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]
        env:
          HOME: /tmp
        # or a remote server instead of server/args/env:
        # url: https://mcp.example.com/mcp
        # headers: {Authorization: "Bearer {{ secret('mcp_token') }}"}
      parameters:
        path:
          type: string
          description: File path
          required: true
```

| Field | Type | Description |
|-------|------|-------------|
| `server` | string | Executable to start the MCP server (e.g. `npx`, `uvx`, `/usr/bin/my-mcp`) |
| `args` | list | Arguments passed to the executable |
| `env` | map | Extra environment variables injected into the subprocess |
| `url` | string | A remote MCP server (Streamable HTTP), in place of `server` |
| `headers` | map | HTTP headers for a remote server, such as `Authorization` |

Set exactly one of `server` and `url`. To check that each server starts and has the tools before you run the workflow, use [`kdeps doctor workflow.yaml`](/reference/cli-dev#check-the-mcp-servers-of-a-workflow). The first `kdeps validate`, `doctor` or `run` of such a workflow installs `mcp_call`. To call an MCP tool as a fixed step, with no model, use the [`mcp` component](/reference/resources/connectors#mcp).

`mcp:` and `script:` are mutually exclusive. kdeps starts a new subprocess for each tool call.

kdeps evaluates the <span v-pre>`{{ }}`</span> expressions in each `mcp:` value (`server`, `args`, `env`, `url` and `headers`) before it starts or calls the server, for each run of the chat step. Use `secret()` for a token, as in the `headers` example above, and `env()` for a value from the environment.

**Example - filesystem access with npx:**

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  tools:
    list:
      - name: read_file
        description: Read the contents of a file
        mcp:
          server: npx
          args: ["-y", "@modelcontextprotocol/server-filesystem", "/workspace"]
        parameters:
          path:
            type: string
            description: Absolute path of the file to read
            required: true
```

</div>

## External A2A skills

Use `a2a:` to call a skill on an external A2A agent (protocol 0.3.0). The `a2a_call` kdeps API tool makes the call: it starts a local agent for the call and stops it after, or it posts one `message/send` to a remote agent. The tool's name is the skill name. Its arguments are the message's data part, so the remote run sees them as its body.

<div v-pre>

```yaml
# resources/example.yaml
tools:
  list:
    - name: triage
      description: Give a support ticket a priority
      a2a:
        server: kdeps
        args: ["run", "triage/workflow.yaml", "--a2a"]
        # or a remote agent instead of server/args/env:
        # url: https://agent.example/a2a
        # headers: {Authorization: "Bearer {{ secret('a2a_token') }}"}
      parameters:
        ticket:
          type: string
          description: Ticket id
          required: true
```

</div>

| Field | Type | Description |
|-------|------|-------------|
| `server` | string | Executable to start the A2A agent (e.g. `kdeps`, `python`, `/usr/bin/my-agent`) |
| `args` | list | Arguments passed to the executable |
| `env` | map | Extra environment variables injected into the subprocess |
| `url` | string | A remote A2A agent (JSON-RPC), in place of `server` |
| `headers` | map | HTTP headers for a remote agent, such as `Authorization` |

Set exactly one of `server` and `url`. kdeps evaluates the <span v-pre>`{{ }}`</span> expressions in each `a2a:` value before it calls the agent, as for `mcp:`. A tool sets `mcp` or `a2a`. An agent that answers with data and no text gives the model that data as JSON. `kdeps doctor workflow.yaml` checks that each agent answers and has the skill. To call an A2A skill as a fixed step, with no model, use the [`a2a` component](/reference/resources/connectors#a2a).

## Multiple tools

Define multiple tools for different capabilities:

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  tools:
    list:
      - name: calculate
        description: Perform math calculations
        script: calcTool
        parameters:
          expression:
            type: string
            required: true

      - name: search_database
        description: Search the product database
        script: dbSearchTool
        parameters:
          query:
            type: string
            description: Search query
            required: true
          category:
            type: string
            description: Product category filter
            required: false
          limit:
            type: integer
            description: Maximum results
            required: false

      - name: send_email
        description: Send an email notification
        script: emailTool
        parameters:
          to:
            type: string
            required: true
          subject:
            type: string
            required: true
          body:
            type: string
            required: true
```

</div>

## Parameter types

| Type | Description | Example |
|------|-------------|---------|
| `string` | Text value | `"hello"` |
| `number` | Float/decimal | `3.14` |
| `integer` | Whole number | `42` |
| `boolean` | True/false | `true` |
| `object` | JSON object | `{"key": "value"}` |
| `array` | List of values | `[1, 2, 3]` |

## Tool arguments

The tool resource reads an argument with `get('name')`, or with `get('name', 'memory')`. The arguments belong to one call:

- Another call, a later step and another request never read them.
- An argument that the model leaves out has no value in the tool, also when the request has a field of that name.
- `default:` on a parameter fills in an argument that the model leaves out.

kdeps checks the arguments before it runs the tool. It converts a scalar to the declared type (`"42"` to `42` for an `integer`). If a `required` argument is missing, a value does not fit the type, or a value is not in `enum:`, the tool does not run. The model gets an error that names the argument, and it can call the tool again.

## Tool execution flow

```
User Prompt
    v
LLM analyzes prompt
    v
LLM decides to call tool(s)
    v
kdeps executes tool resource
    v
Tool result returned to LLM
    v
LLM generates final response
```

## Use cases

- Let the model do math, run code, or query a database during a response. Then
  it does not guess (`script:` points to a component call such as `python` or `exec`).
- Give the model read access to a filesystem, an API, or another service
  through an external MCP server (`mcp:`) or an A2A agent (`a2a:`).
- Chain capabilities: the model calls `web_search`, then `web_scraper` on a
  result, then summarizes - each tool is a resource the model invokes on demand.

## See also

- [Function calling](/reference/tools) - examples, tool chaining, best practices, debugging
- [LLM resource](/workflow/resources/llm) - Full LLM configuration
- [LLM backends](/workflow/resources/llm-backends) - Streaming and backend options
- [Python resource](/workflow/resources/python) - Building tool scripts
- [Unified API](/workflow/data-access) - Data access in tools
