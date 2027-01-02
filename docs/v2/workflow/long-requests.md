# Requests that take minutes

A report from forty pages. A transcript of an hour of sound. An agent that searches, reads and writes. Such a run takes minutes, and a caller does not wait that long: a browser, a phone and most proxies close a silent connection after 30 to 60 seconds. The run then goes on, but nobody gets its answer.

| You want | Use |
|---|---|
| Answer at once, and work after that | [`background: true`](#answer-at-once) on the route |
| Know when the run is done | [`GET` the status address](#get-the-result), with `?wait=30s` |
| Show which step runs now | [A stream of the steps](#show-the-progress) |
| Get a file, a picture or a page | [`/result`](#the-answer-itself) |
| Stop a run | [`/cancel`](#stop-a-run) |
| Tell another program when it is done | [A last step that calls it](#tell-another-program) |

## Answer at once

```yaml
# workflow.yaml
deploy:
  apiServer:
    routes:
      - path: /report
        methods: [POST]
        background: true
```

The steps of the workflow do not change. The route answers `202` with the address of the run, and the workflow goes on after that:

```bash
$ curl -s -X POST localhost:16395/report -H "Authorization: Bearer $TOKEN" \
    -H 'Content-Type: application/json' -d '{"topic": "tea"}'
{"run":"3f9c...","status":"/_kdeps/runs/3f9c..."}     # Location: /_kdeps/runs/3f9c...
```

In PowerShell on Windows, the `curl` commands of this page have a different form: see [PowerShell on Windows](/workflow/call-your-agent#powershell).

A body that is not valid JSON, or a file that is too large, still gets its error at once. The checks of a step (`validations:`) are a part of the run: the state of the run has their message.

## Get the result

```bash
$ curl -s -H "Authorization: Bearer $TOKEN" "localhost:16395/_kdeps/runs/3f9c...?wait=30s"
{"id":"3f9c...","state":"done","queued":"...","started":"...","finished":"...","result":{"report":"..."}}
```

`result` is the `response:` of the `apiResponse`. With `?wait=30s`, kdeps answers when the run ends, or after 30 seconds with the state at that time. Ask again until the state is one of the last three. The longest wait is 55 seconds. Without `wait`, kdeps answers at once.

| `state` | Meaning |
|---|---|
| `queued` | The run waits for a place (`deploy.limits.concurrency`) |
| `running` | A step runs |
| `waiting` | A step waits for an [approval](/workflow/approvals) |
| `done` | `result` has the answer |
| `failed` | `error` has the message that the caller of the route gets. For a field that a rule refuses, it is only `Input validation failed`: check the fields in your page too |
| `cancelled` | Somebody stopped the run |

The same in a page or a Node.js program:

```js
async function report(topic) {
  const headers = { 'Content-Type': 'application/json', Authorization: `Bearer ${TOKEN}` }
  const started = await fetch('/report', { method: 'POST', headers, body: JSON.stringify({ topic }) })
  if (started.status !== 202) throw new Error(`HTTP ${started.status}`)
  const { status } = await started.json()
  for (;;) {
    const answer = await fetch(`${status}?wait=30s`, { headers })
    if (!answer.ok) throw new Error(`HTTP ${answer.status}`)
    const run = await answer.json()
    if (run.state === 'done') return run.result
    if (run.state === 'failed' || run.state === 'cancelled') throw new Error(run.error)
  }
}
```

### The answer itself

`GET /_kdeps/runs/<id>/result` gives what the route answers without `background:`: the same status, headers and body. Use it for a [file](/reference/resources/api-response), such as a PDF:

```bash
curl -s -H "Authorization: Bearer $TOKEN" -o report.pdf "localhost:16395/_kdeps/runs/3f9c.../result?wait=30s"
```

A run that is not over gets `202` and its state. A cancelled run gets `409`. kdeps keeps an answer of 100 MB at most.

## Show the progress

With `Accept: text/event-stream`, the status address is a stream: one `step` event for each step that starts, ends, fails or is skipped, and then one `state` event with the run.

```bash
$ curl -sN -H "Authorization: Bearer $TOKEN" -H 'Accept: text/event-stream' localhost:16395/_kdeps/runs/3f9c...
event: step
data: {"event":"resource.started","actionId":"search","resourceType":"httpClient",...}

event: step
data: {"event":"resource.completed","actionId":"search","durationMs":2140,...}

event: state
data: {"id":"3f9c...","state":"done","result":{...},...}
```

The stream starts with the steps that ran already, so a page that loads again shows them all. While a step runs for a long time, kdeps sends a `ping` event each 15 seconds, so a proxy does not close the stream. Skip it.

To show the words of a model while it writes them, do not use `background:`. Call the route with `Accept: text/event-stream`: see [Stream the reply](/reference/resources/llm#stream-the-reply). That stream has the `ping` events too.

While a step runs a list of [`items`](/workflow/items), the stream has a `step` event with its progress, at most one each second. The state of the run has it too, also without a stream:

```bash
$ curl -s -H "Authorization: Bearer $TOKEN" localhost:16395/_kdeps/runs/3f9c...
{"id":"3f9c...","state":"running",...,"progress":{"step":"classify","done":120,"total":400}}
```

`progress.failed` is the number of items that failed and got the `onError` fallback.

## Stop a run

```bash
$ curl -s -X POST -H "Authorization: Bearer $TOKEN" localhost:16395/_kdeps/runs/3f9c.../cancel
{"decision":"cancel","run":"3f9c..."}
```

The step that runs now stops, with its command or its model call. The next steps do not run. A run that is over gets `409`.

## Tell another program

A program that has an address of its own does not need to ask. Add a step that calls it, and let the target step wait for that step. `validations.skip` leaves the call out when the caller gave no address:

<div v-pre>

```yaml
# resources/tell.yaml
actionId: tell
flow: {requires: [report]}
validations:
  skip:
    - input('callback') == nil
component:
  name: http_request
  with:
    method: POST
    url: "{{ input('callback') }}"
    data: {topic: "{{ input('topic') }}", report: "{{ output('report') }}"}
```

```yaml
# resources/answer.yaml: the target step
actionId: answer
flow: {requires: [report, tell]}
apiResponse:
  response: {report: "{{ output('report') }}"}
```

</div>

A caller can give any address, also one inside your network. Name the hosts that a step can connect to in [`deploy.allowedHosts`](/reference/workflow/configuration#allowed-hosts).

## Who can read a run

- A route needs the API token, and so do its runs. A [named client](/reference/security#a-token-for-each-client) sees only the runs that it started. The main token sees all of them.
- A route with `public: true` needs no token. Its runs need only their id, which is random: nobody can guess it.

## Good to know

- **How many.** 100 background runs can be in progress at the same time, or `maxConcurrent` when you set it. The next request gets `503` with `Retry-After`. To let runs wait for each other, set [`deploy.limits.concurrency`](/reference/workflow/configuration): the state is then `queued`.
- **How long.** kdeps keeps a run for 24 hours after its last change (`runs.ttl` in the executor defaults), under `~/.kdeps/projects/`. It survives a restart. After that, its address gives `404`.
- **A stop of kdeps** waits for the runs in progress, like for any request. A run that does not end in that time is `failed`. [Scale to zero](/reference/workflow/configuration) does not stop kdeps while a run is in progress.
- **A list that did not end.** With [`flow.resume`](/workflow/items#long-lists-that-stop), the same request again does only the items that are left.
- **The same request two times.** With [idempotency keys](/reference/security#idempotency-keys), a repeated key gets the address of the first run.
- **More than one server.** Each server knows only its own runs. Behind a load balancer, send a caller to the same server each time.
- **MCP and A2A clients, and `kdeps test`,** get the answer of the run itself, not a `202`.
- **A webhook** works like this without a setting: see [run status](/reference/workflow/listeners#run-status).

## See also

- [Call your agent from a program](/workflow/call-your-agent) - curl, Python and JavaScript
- [Error handling](/workflow/error-handling) - a time limit and a retry for a step
- [Keep kdeps running](/deploy/keep-running)
