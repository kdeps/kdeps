# LLM Tool Calling Example

This example demonstrates LLM tool/function calling in kdeps, allowing LLMs to declare available functions and potentially call them.

## What it shows

- Two tools on one chat: a calculator and a product search
- kdeps runs the resource behind the tool that the model calls, gives the result back, and the model writes the answer

## Run Locally

```bash
# From examples/tools directory
kdeps run workflow.yaml --dev

# Or from root
kdeps run examples/tools/workflow.yaml --dev
```

## Test

### Query with Tools Available

```bash
curl -X POST http://localhost:16395/api/v1/tools \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"q": "What is the square root of 144?"}'
```

### Response

kdeps runs the tools that the model calls and returns its final answer:

```json
{
  "success": true,
  "data": {
    "query": "What is the square root of 144?",
    "llm_response": "The square root of 144 is 12.",
    "tools_available": true
  }
}
```

## Structure

```
tools/
├── workflow.yaml              # Main workflow configuration
└── resources/
    ├── llm-with-tools.yaml   # The chat and its tools
    ├── calc-tool.yaml        # Runs the calculate tool
    ├── db-search-tool.yaml   # Runs the search_database tool
    └── tool-response.yaml    # The API response
```

## Key Concepts

### Tool Definition

Tools are defined in the `tools` field of ChatConfig:

```yaml
chat:
  model:
    name: ministral3      # a model that calls tools
  context:
    prompt: "{{ get('q') }}"
  tools:
    list:
      - name: tool_name
        description: "Tool description"
        script: "resourceActionID"  # References a resource to execute
        parameters:
          param1:
            type: "string"
            description: "Parameter description"
            required: true
```

**Key Point**: The `script` field must reference a resource `actionID`. When the LLM calls the tool, that resource will be executed with the tool arguments available via `get()`.

### Tool Schema

Tools follow OpenAI Functions format:
- **name**: Function name
- **description**: What the tool does
- **parameters**: JSON Schema for parameters
  - **type**: Parameter type (string, number, boolean, object, array)
  - **description**: Parameter description
  - **required**: Whether parameter is required

### Supported Parameter Types

- `string` - Text values
- `number` - Numeric values
- `boolean` - True/false
- `object` - Complex objects (nested parameters)
- `array` - Lists of values

## Example Tools

### 1. Calculator Tool

```yaml
- name: calculate
  description: "Perform a mathematical calculation. Supports basic arithmetic (+, -, *, /, **), math functions (sqrt, sin, cos, tan, log, exp, etc.), and constants (pi, e)"
  parameters:
    expression:
      type: "string"
      description: "Mathematical expression to evaluate (e.g. '2 + 2', 'sqrt(16)', 'sin(pi/2)')"
      required: true
```

### 2. Database Search Tool

```yaml
- name: search_database
  description: "Search the product database"
  parameters:
    query:
      type: "string"
      description: "Search query"
      required: true
    category:
      type: "string"
      description: "Product category filter"
      required: false
```

## How a tool call runs

1. kdeps sends the tool definitions with the prompt.
2. The model answers with a tool call, such as `calculate` with `{"expression": "sqrt(144)"}`.
3. kdeps runs the resource in `script:`. It reads the arguments with `get('expression', 'memory')`. They last for this one call.
4. The output of the resource goes back to the model.
5. The model calls another tool or writes the answer. `tools.maxRounds` sets the most rounds.

`calcTool` calls the `calculator` component. It accepts only arithmetic and math functions. Do not give the text of a model to `eval()` of Python: a caller can make the model send text that runs as code on your computer.

## Notes

- The model must support tool calling. `ministral3` does (3.2 GB, downloads on the first request); `llama3.2` does not.
- A tool can run any kind of resource: Python, SQL, HTTP, a component.
- Reference: [Function calling](../../docs/v2/reference/workflow/tools.md)
