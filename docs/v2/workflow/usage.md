# Usage and cost

A hosted model costs money for each token. kdeps counts the tokens of every model call: the prompt, the answer, tool rounds, judges, subagents, and the agents that a step calls.

## In the log

A step that called a model has its tokens in the log. The line at the end of the run has the total:

```text
11:13:48.503 [ INFO] Resource completed
  actionID: "summarize"  output: "object (4 keys)"  duration_ms: 1841  input_tokens: 2000  output_tokens: 400  cached_tokens: 1200  request_id: "34f50282-..."
11:13:48.505 [ INFO] Run completed
  duration_ms: 1843  slowest: "summarize 1841ms"  input_tokens: 2000  output_tokens: 400  cached_tokens: 1200  request_id: "34f50282-..."
```

`cached_tokens` is the part of `input_tokens` that the provider read from its prompt cache. Most providers ask less for it. `tokens_estimated: true` says that a provider reported no count, so kdeps counted the text.

With `KDEPS_LOG_FORMAT=json`, the numbers are fields of the line, so a log tool can add them up.

## In a workflow

`usage()` gives the tokens of the run so far. `usage('step')` gives the tokens of one step:

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [summarize]
apiResponse:
  response:
    answer: get('summarize').message.content
    tokens: usage().totalTokens
```

| Field | Meaning |
|---|---|
| `calls` | Model calls that got an answer |
| `promptTokens` | Tokens sent |
| `cachedTokens` | The part of `promptTokens` that the provider read from its cache |
| `completionTokens` | Tokens that the model wrote, its thinking included |
| `totalTokens` | `promptTokens` and `completionTokens` together |

A step that did not run, or that got its answer from [`model.cache`](/reference/resources/llm#keep-answers), has 0.

## In traces and events

The step spans of [OpenTelemetry traces](/reference/advanced-config#opentelemetry-traces) carry `gen_ai.request.model`, `gen_ai.usage.input_tokens` and `gen_ai.usage.output_tokens`. In `--events`, `resource.completed` and `resource.failed` have a `usage` object.

## Not counted

- Speech, pictures, rerankers and embeddings. Look at the bill of the provider for them.
- A model call that failed. Some providers ask money for a part of an answer.

## Related

- [LLM resource](/workflow/resources/llm)
- [Routing](/workflow/resources/llm-routing): send short prompts to a cheaper model
- [Execution flow](/workflow/execution-flow)
