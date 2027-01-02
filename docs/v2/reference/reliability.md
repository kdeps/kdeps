# Reliability: what happens when something fails

This page tells you what a workflow does when an upstream API, the model server, or the process itself fails. The end-to-end test `tests/e2e/test_reliability_faults.sh` checks the rows in CI on Linux and Windows (SIGTERM on Linux only). It uses a server that fails on purpose (`tests/e2e/helpers/fault_server.py`). Unit tests check the IPv6 row.

## HTTP requests (`http_request`)

| Failure | What kdeps does | What you set |
|---|---|---|
| A 503 (or another status in `retryOn`) | Retries with backoff, then returns the last response | `retry: {maxAttempts, backoff, retryOn}` |
| A 503 on a `POST`, `PUT`, or `PATCH` | Retries and sends the full body again | `retry:` |
| The connection is refused or reset | The resource fails and `onError` runs | `onError:` |
| No answer before `timeout` | The same as a refused connection, after `timeout` | `timeout:`, `onError:` |
| A non-2xx status | With `failOnError: true`, the resource fails. Without it, the status is in the result | `failOnError: true` |

```yaml
component:
  name: http_request
  with:
    url: https://api.example.com/orders
    timeout: 5s
    failOnError: true
    retry: {maxAttempts: 3, backoff: 500ms, retryOn: [429, 502, 503, 504]}
flow:
  onError:
    action: continue
    fallback: {status: degraded}
```

## Model calls (`chat`)

| Failure | What kdeps does | What you set |
|---|---|---|
| A 429 or a 5xx | Retries 3 times, after 2s, 4s, and 8s | `model.retries:` (`0` turns it off) |
| The connection is dropped | Retries, the same as a 5xx | `model.retries:` |
| A reply that is not JSON (an HTML page from a proxy) | Retries, the same as a 5xx | `model.retries:` |
| No answer before `timeout`, hosted model, Ollama or agent loop | Stops the call and retries it | `model.timeout:`, `model.retries:` |
| No answer before `timeout`, llamafile or GGUF model, no `loop:` | Stops the call and fails with `MODEL_TIMEOUT`. It retries only when the step sets `model.retries:` | `model.timeout:`, `model.retries:` |
| All retries fail | The resource fails and `onError` runs | `onError:` |

The server of a llamafile or a GGUF model answers one call at a time, and does not stop a call when kdeps gives up. A second try then waits behind the first one, so kdeps makes only one.

With `model: router` and the `fallback` strategy, a route that is not the last one gets one try with no wait, and then the next route takes over. Only the last route retries as in the table. See [LLM routing](/workflow/resources/llm-routing).

The two kinds of retry multiply. A chat with `retries: 3` and `onError: {action: retry, maxRetries: 3}` makes up to 12 calls. If `onError` does the retrying, set `model.retries: 0`.

```yaml
chat:
  model:
    timeout: 30s
    retries: 0           # onError below does the retrying
  context:
    prompt: "{{ get('q') }}"
flow:
  onError:
    action: continue
    fallback: "The assistant is not available. Try again later."
```

## One run of a workflow (`kdeps run` with no server)

| Failure | What kdeps does |
|---|---|
| Ctrl+C or SIGTERM | The run stops at once, also when it waits for the answer of a local model. The exit code is `130` for Ctrl+C and `143` for SIGTERM. A model server that the run started stops after `models.linger`, unless another kdeps uses it. |

## The API server

| Failure | What kdeps does |
|---|---|
| A resource fails and has no `onError` | That request gets a 500 with the error envelope. The next request is served normally. |
| Many requests at once, some of them fail | Each request gets its own answer. A failed request does not change another request. The test sends 30 at once, with 15 that fail. |
| The process gets SIGTERM or Ctrl+C | The server takes no new requests. The requests in progress get 60s to finish (`deploy.limits.drain`), then the server exits. |
| A request is not finished after that time, or a second signal comes | kdeps ends the run and each command that the run started. The caller gets a `503` that says `kdeps is stopping`. |
| The workflow process stops by itself (a crash, no memory) | With scale to zero (the default), the requests in progress get a `502`, the log says why the process stopped, and the next request starts the workflow again. With `deploy.scale.min: 1`, `kdeps run` exits: use a restart policy. |
| Another program takes the local port of the worker while the workflow starts | With scale to zero, kdeps starts the worker again on a new port. The caller waits and gets the answer of the workflow. |
| The workflow does not start again after an idle stop | The caller gets a `503` with `Retry-After`. `/health` also gives a `503` until a start succeeds. The log has the reason. |
| Too many requests | `/health` still answers `200`: `rateLimit` and `maxConcurrent` do not apply to it. |
| A caller goes away | A run that waits for a slot (`deploy.limits.concurrency`) does not start. A run in progress goes on. |
| The host has no IPv6 | The server starts on IPv4 only. |

## Not covered

These failures are outside what kdeps handles for you:

- **A process crash or a host failure.** A request in flight at that time is lost. Run more than one replica behind a load balancer, or use the restart policy of Docker or Kubernetes.
- **Durable runs.** kdeps does not continue a run by itself after a restart. The one exception is a webhook run that waits for an [approval](/reference/workflow/resources#approval). A list with [`resume: true`](/workflow/items#long-lists-that-stop) skips the items that are done when you run it again. While you develop, [`kdeps replay`](/workflow/debug#run-the-request-again) repeats a request from the step that failed. Make a step safe to run again, or keep its state in SQL or memory.
- **Exactly-once side effects.** A retried `POST` can reach the upstream twice. Use an idempotency key if the upstream supports one.

## Related

- [Keep an agent running](/deploy/keep-running) - Linux, macOS, Windows, Docker and Kubernetes
- [Error handling](/reference/workflow/error-handling) - every `onError` field
- [HTTP client](/reference/resources/http-client) - `retry`, `timeout`, `failOnError`
- [LLM resource](/reference/resources/llm) - `model.timeout`, `model.retries`
- [Stability policy](/reference/stability)
