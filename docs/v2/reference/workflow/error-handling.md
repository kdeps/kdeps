# Error handling (onError) reference

This page lists every field and option. The [overview](/workflow/error-handling) shows what it does and a first example.


`onError` sets what happens when a resource fails: retry, use a fallback value, or log and continue. Without it, any error stops the workflow.

Set per resource. `resource_defaults.onError` in `~/.kdeps/config.yaml` sets [a default for the steps that have none](/reference/advanced-config#default-onerror).

## Find it on this page

| You want to | Go to |
|---|---|
| See each key of `onError` | [Complete reference](#complete-reference) |
| Go on with a default value when a step fails | [Continue with fallback](#continue-with-fallback) |
| Try a step again | [Retry with backoff](#retry-with-backoff) |
| Handle only some errors | [Error-specific handling with `when`](#error-specific-handling-with-when) |
| Save or log something when a step fails | [Execute expressions on error](#execute-expressions-on-error-expr) |
| Use a second model or database when the first fails | [Use cases](#use-cases) |
| Read the fields of the error | [Error object reference](#error-object-reference) |
| Know what the caller gets when a step fails | [When a step fails in a served request](#when-a-step-fails-in-a-served-request) |

## Complete reference

```yaml
# resources/example.yaml
flow:
  onError:
    action: continue    # "continue" (use fallback), "retry", or "fail" (default)

    maxRetries: 3       # for action: retry -- total attempts, the first included (default 3)
    retryDelay: "1s"    # wait after the first failed attempt
    backoff: 2          # multiply the wait after each failed attempt: 1s, 2s, 4s (default 1: the same wait)
    maxDelay: "30s"     # cap for the wait that backoff grows
    jitter: true        # wait a random time between half the wait and the wait

    fallback:           # what get('resourceId') returns on failure; with action: retry, after the last attempt
      status: "error"
      message: "Service unavailable"

    expr:               # expressions that run when an error is caught
      - set('errorMessage', error.message)
      - set('errorLogged', true)

    when:               # only apply onError if one of these is true
      - error.type == 'TIMEOUT'          # otherwise the error propagates normally
      - error.message contains 'connection refused'
```

| action | what happens |
|--------|----------|
| `continue` | downstream resources run; `get('resourceId')` returns the fallback |
| `fail` | workflow stops and returns the error (default when no onError block) |
| `retry` | resource runs up to `maxRetries` times in all, the first attempt included; then it returns the `fallback`, or fails when there is none |

## Basic usage

### Continue with fallback

Continue execution even if the resource fails, using a fallback value:

```yaml
# resources/fetch-data.yaml
actionId: fetchData
component:
  name: http_request
  with:
    url: "https://api.example.com/data"
    method: GET
    failOnError: true   # an answer such as 404 or 500 is a failure too

flow:
  onError:
    action: continue
    fallback:
      data: []
      fromCache: false
      error: true
```

When the HTTP request fails, the resource returns the fallback value. The workflow does not stop.

### Continue without fallback

If you give no fallback, the resource returns an error info object:

```yaml
# resources/example.yaml
flow:
  onError:
    action: continue
```

Output:
```json
{
  "_error": {
    "message": "connection refused",
    "handled": true
  }
}
```

### Steps with `items`

In a step with [`items`](/workflow/items#when-an-item-fails), `onError` applies to each item. One failed item gets the fallback or the retry. The results of the other items stay. To keep the results also when the run stops, use [`flow.resume`](/workflow/items#long-lists-that-stop).

### Retry with backoff

Retry failed operations:

```yaml
# resources/unreliable-api.yaml
actionId: unreliableApi
component:
  name: http_request
  with:
    url: "https://flaky-api.example.com/data"
    method: GET
    failOnError: true   # an answer such as 404 or 500 is a failure too

flow:
  onError:
    action: retry
    maxRetries: 3
    retryDelay: "1s"
```

Steps:
1. Execute the resource
2. On failure, wait 1 second
3. Retry up to 3 times total
4. If all retries fail, return the `fallback`, or an error when there is none

To retry only when it can help, add `when:`. This one retries a busy server and a timeout, and fails at once on a 404:

```yaml
# resources/unreliable-api.yaml
component:
  name: http_request
  with:
    url: "https://flaky-api.example.com/data"
    failOnError: true
flow:
  onError:
    action: retry
    maxRetries: 3
    retryDelay: "1s"
    when:
      - error.type == 'TIMEOUT'
      - error.statusCode in [429, 502, 503]
```

### Explicit fail

State explicitly that errors stop execution:

```yaml
# resources/example.yaml
flow:
  onError:
    action: fail
```

This is the default behavior when you do not configure `onError`.

## Advanced usage

### Error-specific handling with `when`

Handle only specific types of errors:

```yaml
# resources/example.yaml
flow:
  onError:
    action: continue
    fallback:
      status: "timeout"
    when:
      - error.type == 'TIMEOUT'
      - error.message contains 'deadline exceeded'
```

If the error does not match any `when` condition, the error is NOT handled and propagates normally.

### Execute expressions on error (`expr`)

Run expressions on error, e.g. for logging or metrics:

```yaml
# resources/example.yaml
flow:
  onError:
    action: continue
    expr:
      - set('lastError', error.message, 'session')
      - set('errorCount', (get('errorCount', 'session') ?? 0) + 1, 'session')   # ?? 0: there is no count before the first error
      - set('errorTimestamp', info('timestamp'))
    fallback:
      error: true
      retryLater: true
```

The expressions have access to the `error` object:
- `error.message` - The error message string
- `error.type` - Error type/code (e.g., "TIMEOUT", "VALIDATION_ERROR"). A [`sql`](/reference/resources/sql#a-value-that-is-there-already) step gives "CONFLICT" for a value that must be unique and is there already
- `error.code` - Error code (same as type)
- `error.statusCode` - HTTP status code of the answer, for an `http_request` with `failOnError: true`. For a `sql` step, 409 with "CONFLICT" and 400 with "VALIDATION_ERROR"
- `error.details` - More error details (if available)

### Dynamic fallback values

Fallback values can include expressions, and can read the `error` object:

<div v-pre>

```yaml
# resources/example.yaml
flow:
  onError:
    action: continue
    fallback:
      data: "{{ get('cachedData', 'session') }}"
      timestamp: "{{ info('timestamp') }}"
      reason: "{{ error.message }}"
```

</div>

## Use cases

### Resilient API calls

<div v-pre>

```yaml
# resources/fetch-user-data.yaml
actionId: fetchUserData
component:
  name: http_request
  with:
    url: "https://api.example.com/users/{{ get('userId') }}"
    method: GET
    timeout: 5s
    failOnError: true   # a 4xx/5xx fails the resource too (a refused connection or a timeout always does)

flow:
  onError:
    action: retry
    maxRetries: 3
    retryDelay: "500ms"
```

</div>

A request with no response (refused, reset, timed out) always fails the resource, and `onError` runs. Without `failOnError: true`, a non-2xx status is a result, not a failure, and `onError` does not run. `kdeps run` then logs the warning `A request got an error status and the run went on`, unless the step sets `failOnError: false`. The [reliability page](/reference/reliability) lists what kdeps does for each kind of failure.

### Graceful degradation

<div v-pre>

```yaml
# resources/llm-enhancement.yaml
actionId: llmEnhancement
chat:
  model: {name: ministral3}
  context:
    prompt: "Enhance this text: {{ get('text') }}"

flow:
  onError:
    action: continue
    fallback:
      message: {content: "{{ get('text') }}"}   # the original text, in the place where the answer of a chat is
```

</div>

### Circuit breaker pattern

```yaml
# resources/external-service.yaml
actionId: externalService
validations:
  skip:
    - get('openUntil', 'saved', 0) > now().Unix()     # the service had a pause: do not call it

component:
  name: http_request
  with:
    url: "https://api.example.com/data"
    method: GET
    failOnError: true
after:
  - set('failures', 0, 'saved')                       # it answered: count from 0 again

flow:
  onError:
    action: continue
    expr:
      - set('failures', get('failures', 'saved', 0) + 1, 'saved')
      # after 5 failures in a row, no call for 60 seconds
      - "set('openUntil', get('failures', 'saved') >= 5 ? now().Unix() + 60 : 0, 'saved')"
    fallback:
      error: true
```

`'saved'` counts the failures of all callers. During the pause the step does not run, so `get('externalService')` gives nothing.

### Database fallback

Each part between the `---` lines is one file in `resources/`. kdeps reads only the first step of a file, so do not put two steps in one file.

<div v-pre>

```yaml
# resources/query-primary.yaml
actionId: queryPrimary
component:
  name: sql
  with:
    connectionName: primary
    query: "SELECT * FROM users WHERE id = ?"
    params:
      - "{{ get('userId') }}"

flow:
  onError:
    action: continue      # no fallback: a failure returns {"_error": {...}}

---
# resources/query-replica.yaml
actionId: queryReplica
flow:
  requires:
    - queryPrimary
# Only query replica if primary failed
validations:
  skip:
  - safe(get('queryPrimary'), '_error') == nil

component:
  name: sql
  with:
    connectionName: replica
    query: "SELECT * FROM users WHERE id = ?"
    params:
      - "{{ get('userId') }}"
```

</div>

### LLM with model fallback

To use a second model in each chat of every project, set it one time in `~/.kdeps/config.yaml`: see [Strategy: fallback](/workflow/resources/llm-routing#strategy-fallback). With steps, name a different model in each chat:

<div v-pre>

```yaml
# resources/primary-l-l-m.yaml
actionId: primaryLLM
chat:
  model: {name: ministral3}     # the model that answers first
  context:
    prompt: "{{ get('q') }}"

flow:
  onError:
    action: continue      # no fallback: a failure returns {"_error": {...}}

---
# resources/fallback-llm.yaml
actionId: fallbackLLM
flow:
  requires:
    - primaryLLM
validations:
  skip:
  - safe(get('primaryLLM'), '_error') == nil

chat:
  model: {name: llama3.2}       # the model that answers when the first one fails
  context:
    prompt: "{{ get('q') }}"

---
# resources/response.yaml
actionId: response
flow:
  requires:
    - primaryLLM
    - fallbackLLM
apiResponse:
  success: true
  response:
    answer: "{{ (output('fallbackLLM') ?? output('primaryLLM')).message.content }}"
```

</div>

## Error object reference

In `onError.expr` and `onError.when` expressions, the `error` object is available:

| Property | Type | Description |
|----------|------|-------------|
| `error.message` | string | Human-readable error message |
| `error.type` | string | Error type code |
| `error.code` | string | Same as type |
| `error.statusCode` | number | HTTP status code of the answer (`http_request` with `failOnError: true`) |
| `error.details` | object | Additional error context |

### Common error types

| Type | Description |
|------|-------------|
| `execution_error` | General execution failure |
| `TIMEOUT` | A request, a command or a script did not finish in time |
| `USAGE_LIMIT_REACHED` | A model call did not start: [`deploy.limits`](/workflow/usage#limits) was reached |
| `MODEL_UNREACHABLE`, `MODEL_TIMEOUT`, `MODEL_RATE_LIMITED`, ... | A model call failed; the same codes as in the API error |
| `VALIDATION_ERROR` | Input validation failed |
| `NOT_FOUND` | Resource not found |
| `UNAUTHORIZED` | Authentication required |
| `RESOURCE_FAILED` | Resource execution failed |

## When a step fails in a served request

If a step fails and has no `onError` that handles it, the request gets `500` with code `INTERNAL_ERROR`. The message and details name the step and the kind of failure. Outside `--dev`, they don't include the error text:

```json
{"success":false,"error":{"code":"INTERNAL_ERROR","message":"Step fetch could not reach a service it calls",
 "details":{"step":"fetch","failureClass":"infra"}},"meta":{"requestID":"c86740ce-..."}}
```

| `failureClass` | Message | Typical cause |
|---|---|---|
| `infra` | Step X could not reach a service it calls | connection refused, unknown host |
| `timeout` | Step X did not finish in time | an upstream that did not answer, a step timeout |
| `tool_runtime` and the rest | Step X failed | a script error, a bad response |

These are the same classes as `kdeps run --events`. Under `--dev`, the message adds the error text. The log line for the failure has the full error and the same `request_id` as `meta.requestID`. A failed model call has its own codes instead, such as `MODEL_UNREACHABLE`.

## Best practices

1. **Use retries for transient failures** - Network issues, rate limits, temporary unavailability
2. **Use continue for non-critical operations** - Enhancements, optional data, caching
3. **Use when conditions** - Handle specific errors differently
4. **Log errors with expr** - Store error info for debugging/monitoring
5. **Provide meaningful fallbacks** - Return useful data even on failure
6. **Combine with validations.skip** - Create fallback resource chains

## See also

- [Validation and control flow](/workflow/validation) - Input validation
- [Expression helpers](/workflow/expression-helpers) - Helper functions
- [Resources overview](/workflow/resources) - Resource types
