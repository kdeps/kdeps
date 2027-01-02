---
searchWords: tokens used token count how many tokens cost money spend bill price usage
---

# Usage and cost

A hosted model costs money for each token. kdeps counts the tokens of every model call: the prompt, the answer, tool rounds, judges, subagents, and the agents that a step calls.

## In the log

The line at the end of the run has the tokens of the run. With `kdeps run --verbose`, each step that called a model has a line with its tokens too:

```text
11:13:48.503 [ INFO] Resource completed
  actionID: "summarize"  output: "object (4 keys)"  duration_ms: 1841  input_tokens: 2000  output_tokens: 400  cached_tokens: 1200  request_id: "34f50282-..."
11:13:48.505 [ INFO] Run completed
  route: "POST /api/v1/summary"  duration_ms: 1843  slowest: "summarize 1841ms"  input_tokens: 2000  output_tokens: 400  cached_tokens: 1200  request_id: "34f50282-..."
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
| `cost` | USD, when each model has a [price](#prices); else null |

A step that did not run, or that got its answer from [`model.cache`](/reference/resources/llm#keep-answers), has 0.

## In traces and events

The step spans of [OpenTelemetry traces](/reference/advanced-config#opentelemetry-traces) carry `gen_ai.request.model`, `gen_ai.usage.input_tokens`, `gen_ai.usage.output_tokens` and `kdeps.usage.cost_usd`. In `--events`, `resource.completed` and `resource.failed` have a `usage` object.

## Prices

kdeps does not know what your provider asks, so you give the price of each model. Look on the price page of the provider, and write USD for 1 million tokens:

```bash
kdeps config --set llm.prices.gpt-6-luna.input=0.25
kdeps config --set llm.prices.gpt-6-luna.output=2
kdeps config --set llm.prices.gpt-6-luna.cached=0.025
```

That writes `llm.prices` in `~/.kdeps/config.yaml`:

```yaml
llm:
  prices:
    gpt-6-luna: {input: 0.25, output: 2.00, cached: 0.025}   # an example, not a real price
```

- `cached` is the price of input from the prompt cache. Without it, kdeps counts that input at the price of `input`.
- A name with a date, such as `my-model-2026-05-01`, uses the price of `my-model` when it has none of its own.
- A model that runs on your own computer (`file` or `ollama`) costs 0.
- A [route](/workflow/resources/llm-routing) with `cost_per_input_token` and `cost_per_output_token` needs no price here.
- `KDEPS_LLM_PRICES` sets the prices as JSON: `{"gpt-6-luna": {"input": 0.25, "output": 2}}`. It has priority over the file.

Then the log has `cost_usd`, and `usage().cost` is the cost of the run in USD. `usage().cost` is null when a model has no price.

The cost is a calculation from the tokens. The bill of your provider can differ, for example because of taxes, discounts or a price for each picture.

## Over time

`kdeps usage` adds up the calls of the last 30 days:

```text
$ kdeps usage
Since 2026-11-26:

AGENT    MODEL             CALLS  INPUT   CACHED  OUTPUT  COST
invoices gpt-6-luna        212    512000  230400  81000   $0.2382
support  claude-haiku-5-5  58     98000   0       21000   -
TOTAL                      270    610000  230400  102000  $0.2382+
```

`-` says that the model has no price, and `+` that a part of the total has none. When you add the price later, past calls get a cost too.

| Flag | Meaning |
|---|---|
| `--since` | `today`, `month`, a number of days (`7d`) or a date (`2026-12-01`) |
| `--by` | What to group by: `agent`, `client`, `day`, `model`, `month`, `step`. Use commas for more than one |
| `--agent` | Only this agent |
| `--format` | `table`, `json` or `csv` |

`--by client` shows what each [user or program](/reference/security#a-token-for-each-client) of your API took.

A server gives the same numbers at [`GET /_kdeps/usage`](/reference/management-api#usage).

### Where the numbers are

kdeps writes one line for each model call to `~/.kdeps/usage`, in one file for each day. A line has the time, the agent, the step, the client, the model, the tokens and the cost. It has no prompt and no answer, and it stays on your computer. kdeps deletes a file after 400 days.

- `KDEPS_USAGE_DIR` sets another folder. `KDEPS_USAGE_DIR=off` keeps no history.
- In a container, keep [its `~/.kdeps` on a volume](/deploy/docker#keep-the-data). Without a volume, the numbers go with the container.
- Agents with the same name in `metadata.name` count together.

## Limits

`deploy.limits` stops the model calls of an agent that uses too much:

```yaml
# workflow.yaml
deploy:
  limits:
    tokens:
      run: 50000          # one run
      clientDay: 200000   # one client of the API, since midnight
    cost:                 # USD
      day: 5              # all runs since midnight
      month: 100          # all runs since the first of the month
```

`tokens` and `cost` take the same four keys. Before each model call, kdeps compares what was used with the limits. When one is reached, the call does not start and the step fails. An API answers with the code `USAGE_LIMIT_REACHED`:

| Limit | Status | What the caller can do |
|---|---|---|
| `day`, `month`, `clientDay` | `429` | Wait: `Retry-After` has the seconds until the calls start again |
| `run` | `422` | Ask for less: the same request would stop again |

- A call that starts below a limit can end above it, and so can the calls that run at the same time. So the real use can be a little higher than the limit.
- `cost` needs a [price](#prices) for each cloud model. A call to a model with no price fails, because kdeps could not count it. `kdeps validate` names such a model.
- The day and the month are those of [`deploy.runtime.timezone`](/reference/workflow/configuration). kdeps counts them with the [history](#where-the-numbers-are), so they go on after a restart. With `KDEPS_USAGE_DIR=off`, or in a folder that kdeps cannot write, the calls fail.
- `clientDay` counts each name under [`api_clients`](/reference/security#a-token-for-each-client). All callers with the main token, or with no token, are one client.
- An agent that another agent calls keeps its own limits. The run of the caller counts those calls too.
- `docker-compose.yml` of `kdeps build --to package` gets a volume for the history, and the prices. In Kubernetes, each pod counts its own calls and starts at 0.

To answer in another way, use `onError` on the step:

```yaml
flow:
  onError:
    action: continue
    when: ["error.type == 'USAGE_LIMIT_REACHED'"]
    fallback: "I have answered enough questions for today. Try again tomorrow."
```

A limit in kdeps is not the limit of your provider. Set a budget there too.

## Not counted

- Speech, pictures, rerankers and embeddings. Look at the bill of the provider for them.
- A model call that failed. Some providers ask money for a part of an answer.

## Related

- [LLM resource](/workflow/resources/llm)
- [Routing](/workflow/resources/llm-routing): send short prompts to a cheaper model
- [Execution flow](/workflow/execution-flow)
