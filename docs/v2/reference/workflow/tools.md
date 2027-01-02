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
  model:
    name: ministral3               # a model that calls tools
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
  name: calculator               # accepts only arithmetic and math functions
  with:
    expression: "{{ get('expression') }}"

---
# resources/llm-with-tools.yaml
# The LLM that uses the tool
actionId: llmWithTools
chat:
  model:
    name: ministral3               # a model that calls tools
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
            description: "Math expression (e.g., '2 + 2', 'sqrt(16)')"
            required: true
```

</div>

::: warning Do not run the text of a model as code
The model writes the arguments, and a caller can change what the model writes. Do not give them to `eval()` in Python or to a shell command line: `eval()` runs any code, also with an empty `__builtins__`. Use a component that accepts only what you expect, or give them to a script through `env:`.
:::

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

Set exactly one of `server` and `url`. To check that each server starts and has the tools before you run the workflow, use [`kdeps doctor workflow.yaml`](/reference/cli-machine#check-the-mcp-servers-of-a-workflow). The first `kdeps validate`, `doctor` or `run` of such a workflow installs `mcp_call`. To call an MCP tool as a fixed step, with no model, use the [`mcp` component](/reference/resources/connectors#mcp).

`mcp:` and `script:` are mutually exclusive. kdeps starts a new subprocess for each tool call.

kdeps evaluates the <span v-pre>`{{ }}`</span> expressions in each `mcp:` value (`server`, `args`, `env`, `url` and `headers`) before it starts or calls the server, for each run of the chat step. Use `secret()` for a token, as in the `headers` example above, and `env()` for a value from the environment.

**Example - filesystem access with npx:**

<div v-pre>

```yaml
# resources/example.yaml
chat:
  model:
    name: ministral3               # a model that calls tools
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
  model:
    name: ministral3               # a model that calls tools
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

## Tool loop behavior

kdeps runs the tool loop one call at a time, on all backends. If a model
returns many tool calls in one turn, kdeps runs only the first call. In a batch,
later calls use a state that the model only guessed. The model did not see the
real results of the earlier calls. With one call for each turn, the loop is a
real step-by-step loop. Each call uses the real output of the previous tool.

To run calls in batches again, set `KDEPS_ALLOW_MULTI_TOOL=1`.
`tools.maxRounds` on the `chat:` resource sets the maximum number of rounds.
Without it (or with `auto`), the `chat-max-rounds` event sets the maximum (25).

The loop's call guard applies per chat call: a [call-budget event](/workflow/agent-loop/events-guards#call-budget-events) (`web-call-budget`, or your own with `tools:` and `distinctCalls:`) blocks new different calls to its tools when the budget is empty. If the model repeats a call, it gets the first result again, and the tool does not run again. After a call that can change something (`write_file`, `bash_exec`, `http_request`), reads, searches and commands run again. A call that acts, such as `email_send`, still runs only once for the same arguments. If a call repeats more than `identical-tool-calls` (3) times, the chat answers. kdeps cuts a tool result to the `tool-result-truncate` event (8192 bytes, and keeps the start and the end). It cuts a tool error to `tool-error-truncate` (500).

A model can write a tool call as text, not as a structured call (`<tool_call>`, `<invoke>`, `<function=...>`, DeepSeek DSML, or a bare JSON call). kdeps parses and runs this call (see [Fenced tools](/workflow/agent-loop/fenced-tools)). A call in a markdown fence is an example and does not run. kdeps ignores a call to a tool that the chat does not list.

A small model also writes a call as a program does: `read_file(file_path="calc.py")`. kdeps runs it when the name is a tool of the chat, each argument has its name, and the reply has nothing but such calls and at most one line of text before them. Such a call in the middle of an answer does not run. When the call cannot be read, for example `read_file("calc.py")` with no argument name, kdeps asks the model for a real call (`nudge-action`).

kdeps cleans the answer of a chat with tools. It removes `[MEMORY: ...]` markers, tool-call markup, a `<tool_response>` that the model wrote, and `<File>` wrappers. For a `harness.output.json` chat, the JSON parser does this work.

kdeps does not always accept a text answer that ends the tool loop:

- A failed call that the model reports as done gets `nudge-unresolved-failure`.
- A limit that the model invents ("I can't access the files") gets `nudge-self-limit`.
- An action that the model claims with no tool call gets `nudge-unbacked-claim`.
- After 8 tool rounds, a text answer with no done signal gets `nudge-done-signal`. The signal is a line `OK: everything is done` (or a line that is only `OK`). kdeps marks the job and every task finished, then the workflow runs the next resource. A shorter task ends on its answer.

A small model can reply with only an empty list (`[]`) when it needs no tool. That is not an answer: kdeps asks the model once more, without the tools. A `harness.output.json` chat keeps the empty list.

Each nudge occurs a maximum of `maxOccurrences` times (from its harness entry). The model then answers again.

First, kdeps checks each model call against the [request body limit](/reference/security#request-body-size-preflight) of the backend. A request above the limit fails with a clear error. It never goes to the model.

A failed tool call in a workflow chat gets a failure brief after its error. The brief names the folder of a missing path or the lines around a failed `edit_file`. It tells the model to fix the cause and call again. The `failure-briefs` event caps the briefs on one chat call. The default is 5. Later failures return the plain error. The agent loop sends the same brief on its hidden channel. `failure-context-bytes`, `failure-dir-entries`, and `failure-error-bytes` size the brief.

## Longer than the context of the model

If a call is larger than the context of the model, kdeps makes a summary of the older messages and tries again:

- **`context.messages`:** the summary replaces the older messages. The newest messages (at most a quarter of the context) and the prompt stay word for word.
- **Tool results:** the model continues from a summary of the work and the original prompt.
- **`loop.session`:** the summary replaces the older turns in the stored conversation. kdeps learns the size of the context from the first refusal, and later makes the summary before the call.

The harness prompts `compaction-system`, `compaction-user` and `compaction-update-user` make the summary. kdeps summarizes a conversation that is longer than the context in parts. The log shows a warning when a summary replaces messages.

A prompt that is too large by itself fails. If the model cannot make the summary, the call fails too. The model never answers without the conversation.

## kdeps tools (by name)

A tool with no `script` or `mcp` is the kdeps tool of that name. Its description, parameters and code come from its asset, and the call runs through the kdeps API.

```yaml
# resources/research.yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ get('q') }}"
  tools:
    list:
      - name: web_search     # asset tool: no script needed
      - name: calculator
      - name: http_request
        description: Fetch one of our status pages   # optional: overrides the asset's description
```

An unknown name fails the resource.

The memory tools (`memory_save`, `memory_search`, `memory_delete`, `memory_query`) use the [memory of the project](/workflow/agent-loop/memory). `knowledge_recall` reads the [knowledge vault](/workflow/agent-loop/knowledge) notes related to a query.

A chat can use an OpenRouter free model (`backend: openrouter`, an id ending in `:free`). If the provider rate-limits or refuses the request, the chat moves to the next free id (`openrouter-provider-limit`, `openrouter-refusal` events). It stays on the id that answered. Free-model requests share the `openrouter-free-per-minute` queue.

`subagent` hands a task to a fresh chat call. It has not seen this chat and gets only the chat's read-only tools (`read_file`, `web_search`, `calculator`, ...), never a write tool or another subagent. It returns a plain-text report as the tool result.

```yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "Review {{ get('path') }} for security issues."
  tools:
    list:
      - name: subagent     # the model calls it with task, optional instructions and tools
      - name: read_file    # read-only: the subagent may use it
      - name: write_file   # not read-only: only this chat may use it
```

A subagent uses the model of the chat. Set another one in `model.subagent`, for example a smaller model for simple reading work. Without it, `subagent:` under `llm:` in `~/.kdeps/config.yaml` counts. The [subagents reference](/reference/agent-loop/subagent#the-subagent-channel) lists the values.

When a reply of the model opens with two or more `subagent` calls, they run at the same time. Other calls run one at a time: the model gets the result of the first and the names of the calls that did not run. The tokens of a subagent count in the `usage` of the chat.

Its prompt is the `subagent-system` harness. Its tool rounds are the `subagent-max-rounds` event.

## Component tools (opt-in allowlist)

Expose shipped or installed components as LLM function-calling tools:

```yaml
# resources/example.yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "Research {{ get('q') }} and summarize the findings."
  tools:
    components:
      - web_scraper
      - web_search
```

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

- [LLM resource](/workflow/resources/llm) - Full LLM configuration
- [LLM backends](/workflow/resources/llm-backends) - Streaming and backend options
- [Python resource](/workflow/resources/python) - Building tool scripts
- [Unified API](/workflow/data-access) - Data access in tools
