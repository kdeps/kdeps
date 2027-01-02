---
searchWords: monitor alert health check log logs failed run debug production request id rate limit timeout concurrency replay
---

# Look after a running agent

Your agent runs on a server. This page shows how to check that it is up, find what a failed request did, and limit the load.

## Check that it is up

```bash
curl http://localhost:16395/health
```

```json
{"status":"ok","workflow":{"name":"my-agent","version":"1.0.0"}}
```

- `/health` needs no token. The rate limit and `maxConcurrent` do not count it.
- It answers `200` when the agent is busy. It answers `503` when the workflow cannot start.
- Point your monitor at this address.
- To hear about a failure without a monitor, see [Get a message when an agent fails](/deploy/alerts).

## Read the log

`kdeps run` writes its log to the terminal (stderr). The process manager keeps it:

| How the agent runs | Where the log is |
|---|---|
| systemd | `journalctl -u my-agent` (add `--since "yesterday"` or `-f`) |
| macOS launchd, Windows Task Scheduler | `agent.log` in the project folder. It only grows: delete it now and then while the agent is stopped |
| `kdeps run --background` | [`kdeps logs my-agent`](/workflow/background#read-the-output) |
| Docker | `docker compose logs` |
| Kubernetes | `kubectl logs` |

The log has one entry for each request that completes (`Run completed`, with the route, the time, the slowest steps and the tokens), one for each request that a check of a step refuses (`Request refused`, with the status and the message that the caller got), and one for each warning and error. `kdeps run --verbose` adds the entries of each step: it started, the model that it calls, it completed. Set `KDEPS_LOG_FORMAT=json` for one JSON object on each line.

## Find what a failed request did

Each response has an `X-Request-Id` header, and `meta.requestID` in its body. The log lines of that request carry the same `request_id`:

```bash
journalctl -u my-agent --since "yesterday" | grep -A1 ERROR                  # the failures
journalctl -u my-agent --since "yesterday" | grep -A1 "Request refused"      # the bad requests
journalctl -u my-agent --since "yesterday" | grep -A1 6aa2f72a               # one request
```

```text
13:17:20.932 [ERROR] workflow execution failed
  error: "step fetch failed: http_request component: HTTP request failed: Get \"http://127.0.0.1:8090/orders\": ... connection refused"  path: "/api/v1/chat"  method: "POST"  request_id: "6aa2f72a-..."  next: "..."
```

The log shows the error and the name of the step. It does not show the data of a step: that data can be personal. If a caller reports a failure, ask for the request id.

## See the data of each step

To see what each step returned and what the model got, record the run. Stop the service, and start the agent by hand with a session name:

```bash
kdeps run workflow.yaml --instrument=night     # then send the request that fails
kdeps instrument show night --steps            # after Ctrl+C
```

`events.ndjson` in `~/.kdeps/instrument/night/` has one line for each event: `step_input` (what a component step received), `step_output` (what a step returned), `model_request` and `model_response` (what the model got and answered), and the error of a step that failed.

- A recorded session holds request data. Remove it when you are done: `kdeps instrument remove night`. (`remove` is new after 3.50.0. In 3.50.0 and older, it is `rm`.)
- kdeps does not record a run that you did not start with `--instrument`. For a failure of last night, you have the log only. Send the same request again with the recording on.
- On your own computer, `kdeps run --dev --debug` also prints the full log.
- [Debug an agent on your computer](/workflow/debug) shows the steps with an example.

## Send the same request again

kdeps keeps no copy of a request. Keep the `curl` command of the request that failed, or make it a test that stays in the project:

```yaml
# workflow.yaml
evals:
  - name: empty-question
    request:
      method: POST
      path: /api/v1/chat
      body:
        q: ""
    assert:
      status: 400
```

```bash
kdeps test --run empty-question
```

See [Evals: test a workflow](/workflow/testing).

## Limit the load

All these keys go in `workflow.yaml`.

| To limit | Key | When the limit is reached |
|---|---|---|
| Requests of one caller in a minute | `deploy.apiServer.rateLimit.requestsPerMinute` and `burst` | `429` with `Retry-After` |
| Open requests | `deploy.apiServer.maxConcurrent` | `503` at once |
| Runs at one time | `deploy.limits.concurrency` | The run waits for a slot |
| The time of one run | `deploy.limits.timeout` | The run stops with an error |
| Tokens and cost of model calls | `deploy.limits.tokens`, `deploy.limits.cost` | Model calls stop |

```yaml
# workflow.yaml
deploy:
  apiServer:
    rateLimit: {requestsPerMinute: 60, burst: 10}
    maxConcurrent: 50
  limits:
    timeout: 60s
    concurrency: 4
```

To find the right numbers, [measure how many people your agent can serve](/workflow/how-many-people).

One rate limit holds for the whole server. With [a token for each client](/reference/security#a-token-for-each-client), kdeps counts each client by itself, with the same numbers. See [Rate limiting](/reference/security#rate-limiting) and [Run limits](/reference/workflow/configuration#run-limits).

## Read next

- [Get a message when an agent fails](/deploy/alerts) - one message when a failure starts, and one when it is over
- [Reliability](/reference/reliability) - what kdeps does when a step, a model or the server fails
- [Handle errors](/workflow/error-handling) - retry a step and give a fallback
- [Your data on disk](/workflow/data-on-disk) - backup, restore and a move to another computer
- [Update kdeps](/start/installation#update-or-remove) - a newer version, a fixed version, and the way back
