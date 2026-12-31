# Function calling

With function calling, a model step can use a step of your workflow as a tool. The model decides when to call it. kdeps runs the step and gives its output back to the model, and the model writes the answer.

```text
question -> model -> calls a tool -> kdeps runs the step -> model -> answer
```

## Give a model a tool

A tool needs two things: a step that does the work, and an entry in `tools.list` of the chat that tells the model about it.

```yaml
# resources/multiply.yaml - the step behind the tool
actionId: multiply
apiResponse:
  success: true
  response:
    result: get('a') * get('b')    # the model gives a and b
```

<div v-pre>

```yaml
# resources/llm.yaml - the model step
actionId: llm
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ get('q') }}"
  tools:
    list:
      - name: multiply
        description: Multiply two numbers   # the model reads this
        script: multiply                    # the actionId of the step to run
        parameters:
          a: {type: number, description: The first number, required: true}
          b: {type: number, description: The second number, required: true}
```

</div>

The step reads each parameter with `get()`. Write a clear `description`: the model uses it to decide when to call the tool.

## Test it with no model

An eval can say which tool the model calls. kdeps then runs the step as it does for a real call.

```yaml
# workflow.yaml
evals:
  - name: the model calls the tool
    request: {method: POST, path: /api/v1/chat, body: {q: "What is 6 times 7?"}}
    mock:
      llm:
        toolCalls:
          - name: multiply
            arguments: {a: 6, b: 7}
    assert:
      status: 200
      body:
        contains: "42"
```

```text
  PASS  the model calls the tool (200, 5ms)
```

## Tools or an agent loop

| You want | Use |
| :--- | :--- |
| The model to call steps of your workflow | `tools:` on a `chat`, as on this page |
| The model to read files, run commands and search, over many rounds | A `chat` with `loop:`. See [Agent loop](/workflow/agent-loop/). |
| Tools from an MCP server (a program that gives tools to a model) or another agent | `tools:` also takes them. See the reference. |

A small model does not call tools. Use `ministral3` or a larger model.

## Read next

- [Function calling reference](/reference/workflow/tools) - every key, MCP tools and A2A skills
- [Give an LLM tools to call](/examples/function-calling) - a complete example
- [LLM resource](/workflow/resources/llm) - the fields of a `chat` step
