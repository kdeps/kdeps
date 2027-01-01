---
searchWords: retry retries api call fails failed fallback
---

# Error handling (onError)

`onError` says what kdeps does when a step fails. With no `onError`, a failed step stops the run and the caller gets the error.

## The three choices

| `action` | What happens | Use it for |
| :--- | :--- | :--- |
| `fail` | The run stops. This is the default. | A step that the result needs |
| `continue` | The run goes on. Later steps get the `fallback` value. | A step that is good to have, not necessary |
| `retry` | kdeps does the step again, then uses the `fallback` or fails. | A network call that can fail for a short time |

## Try again, then use a fallback

```yaml
# resources/rate.yaml
actionId: rate
component:
  name: http_request
  with:
    url: "https://api.example.com/rate"
    timeout: 5s
    failOnError: true        # a 4xx or 5xx answer is a failure too
flow:
  onError:
    action: retry
    maxRetries: 3            # the total of attempts, the first included
    retryDelay: "1s"         # the wait after the first failed attempt
    backoff: 2               # the next wait is 2 times as long: 2s
    fallback:
      status: "unavailable"  # what get('rate') gives after the last attempt
```

Without `failOnError: true`, only a call with no answer fails: a `500` answer is a result, and `onError` does not run. `kdeps add http_request` writes `failOnError: true` in a new step. For a step that does not have the input, `kdeps run` logs the warning `A request got an error status and the run went on`. The `retry:` input of `http_request` is a second way to try again. Use one of the two, not both: see [Reliability](/reference/reliability).

When the API does not answer, a later step that reads `get('rate')` gets the fallback, and the caller gets a reply:

```json
{"success": true, "data": {"rate": {"status": "unavailable"}}}
```

## Handle only some errors

```yaml
flow:
  onError:
    action: continue
    fallback:
      status: "timeout"
    when:                    # one true line is sufficient; other errors stop the run
      - error.type == 'TIMEOUT'
      - error.message contains 'deadline exceeded'
```

`onError` is for a step that fails when it runs. To refuse a bad request before a step runs, use [Validation](/workflow/validation).

## Read next

- [Error handling reference](/reference/workflow/error-handling) - every key, the `error` object and the error types
- [Validation and control flow](/workflow/validation) - checks before a step runs
- [Troubleshooting](/reference/troubleshooting) - what an error message means
