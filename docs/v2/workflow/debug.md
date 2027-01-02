---
description: Find why a step of your agent fails on your own computer. Read the error, see what each step received and returned, and send the same input again.
searchWords: see input of a step see output of a step kdeps replay only one step again debug debugging local step input output received returned error fails failed rerun replay same input again inspect trace instrument continue from the failed step resume a run restart from a step
---

# Debug an agent on your computer

A request fails, or the answer is wrong. This page shows how to find the step, see the data that it received, correct it, and try again with the same input.

```text
read the error -> read what each step returned -> correct -> kdeps replay -> keep it as a test
```

| You want to | Do this |
| :--- | :--- |
| Know which step failed, and why | [Read the error](#read-the-error) |
| See what each step returned | [`kdeps replay --show`](#see-what-each-step-returned) |
| Try again after a change, from the step that failed | [`kdeps replay`](#run-the-request-again) |
| Work on one step, such as a prompt | [`kdeps replay --only STEP`](#work-on-one-step) |
| See also the input of each step, and what the model got | [Record the run](#record-the-run) with `--instrument=NAME` |
| Know why a field of the answer is `null` | Run `kdeps test`, or read the warning in the terminal: [A field of the answer is null](/reference/troubleshooting#a-field-of-the-answer-is-null) |
| Keep the request, so that the fault cannot come back | [`kdeps replay --save NAME`](#keep-the-input-as-a-test) |
| Take back the change that caused it | [`kdeps undo`](/workflow/undo), in a release after 3.49.0 |
| Let a model find the fault | [`kdeps instrument show NAME`](#give-the-run-to-a-model) |

In kdeps 3.48.0 and older, which have no `kdeps replay`, [record the run](#record-the-run) to see the data, send the `curl` command again after a change, and write the [test](#write-the-test-yourself) yourself.

The example on this page is an agent with three steps. `fetch` gets a price list from an API, `total` adds the prices in a Python script, and `response` answers.

<div v-pre>

```yaml
# resources/total.yaml
actionId: total
flow:
  requires: [fetch]
component:
  name: python
  with:
    stdin: "{{ get('fetch').data.products }}"
    script: |
      import json, sys
      products = json.load(sys.stdin)
      print(sum(p["price"] for p in products))
```

</div>

## Read the error

Start the agent, and send the request that fails:

```bash
kdeps run --dev
```

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/api/v1/chat \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" -d '{}'
```

```powershell [Windows (PowerShell)]
'{}' | curl.exe -X POST http://localhost:16395/api/v1/chat `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

The reply names the step and the cause:

```json
{"success":false,"error":{"code":"INTERNAL_ERROR","message":"Step total failed: python component: python execution failed: exit status 1, stderr: Traceback (most recent call last):\n  script: line 3, in <module>\n  script: line 3, in <genexpr>\nKeyError: 'price'\n"}}
```

The terminal of `kdeps run` shows the same error on separate lines, which is easier to read:

```text
18:34:16.544 [ERROR] workflow execution failed
  error:
    step total failed: python component: python execution failed: exit status 1, stderr: Traceback (most recent call last):
      script: line 3, in <module>
      script: line 3, in <genexpr>
    KeyError: 'price'
  path: "/api/v1/chat"  method: "POST"  request_id: "3d6343b8-..."
```

- The name after `Step` (in the terminal: `step`) is the `actionId` of the step. Its file is `resources/total.yaml`.
- The text after the name is the cause. [Troubleshooting](/reference/troubleshooting) has the usual causes of each kind of error.
- When no step runs at all, run `kdeps validate`. It names the file, the line and the correction.

The error says that a product has no `price`. It does not show the products.

## See what each step returned

While `kdeps run --dev` runs, kdeps keeps the last 20 requests and what each step returned. In a second terminal, in the project folder:

```bash
kdeps replay --show
```

```text
POST /api/v1/chat, 18:34:16, failed in step total
  fetch
    returned  {"body":"...","data":{"products":[{"name":"tea","price":3},{"cost":4,"name":"coffee"}]},"statusCode":200}
    took      6 ms
  total
    failed    step total failed: python component: python execution failed: exit status 1, stderr: Traceback (most recent call last): script: line 3, in <module> script: line 3, in <genexpr> KeyError: 'price'
```

(The `returned` line of `fetch` is shorter here than the real one.)

Now the cause is clear: `fetch` worked, but the second product has `cost` and no `price`. The list cuts a value that is longer than 300 characters, and then names the file that has each value in full.

## Run the request again

Correct the step:

```yaml
# resources/total.yaml (change this line)
      print(sum(p.get("price", 0) for p in products))
```

```bash
kdeps replay
```

```text
POST /api/v1/chat, 18:34:16, failed in step total
  fetch     gives what it gave before
  total     runs: it failed
  response  runs

Output:
{
  "total": "3\n"
}
```

kdeps runs the last request again, and starts at the first step that failed or that you changed. The steps before it do not run: they give what they gave before. So you do not wait for a slow step, do not pay for a model call again, and the data is the same, also when the API now gives other data. You do not send the request again, and the agent does not have to run.

| Command | What runs |
| :--- | :--- |
| `kdeps replay` | The last request, from the first step that failed or changed |
| `kdeps replay --from total` | The step `total` and the steps after it |
| `kdeps replay --only total` | The step `total`, and kdeps prints what it returns |
| `kdeps replay --all` | Every step |
| `kdeps replay --list` | Nothing. It lists the requests, and 1 is the last one |
| `kdeps replay 3` | The third request of the list. The start of a `request_id` of the log works too |

- It works for a request of the API, an event of a [listener](/workflow/input-sources) such as a chat message, a webhook, and a workflow that runs once.
- The steps that run do their real work. A step that sends an email sends one. To run a request without that, [keep it as a test](#keep-the-input-as-a-test).
- kdeps sees a change in the file of a step, in its component, and in a file of the project that the step names, such as a script. It does not see a change of a variable, of `config.yaml`, or in a database. Then use `--from`.
- After a replay, the request has the new results. So when the next step fails, correct it and run `kdeps replay` again.

### Work on one step

To write a good prompt, you run it many times. `--only` runs the one step with the data that it got in the request:

```bash
kdeps replay --only summarize
```

The result goes to stdout and the other lines to stderr, so `kdeps replay --only summarize 2>/dev/null` prints the result only.

### Where the requests are

The requests are in `~/.kdeps/projects`, only on your computer and only for you. kdeps deletes each one after 7 days, and keeps 20 for a project. It does not keep a header that names a key, a token or a cookie, so a step that reads such a header gets nothing in a replay. The body and the outputs are kept as they are.

`kdeps clean requests` deletes them. To keep none, set `KDEPS_KEEP_REQUESTS=false`. `kdeps run` without `--dev` keeps none.

## Record the run

A recording has more than `kdeps replay --show`: also the inputs of each step, and what a `chat` step sent to the model. It works without `--dev` too.

Stop the agent with Ctrl+C, and start it again with a name for the recording:

```bash
kdeps run --dev --instrument=prices
```

Send the same request. In a second terminal, show the data of the steps.

```bash
kdeps instrument show prices --steps
```

```text
Request 1, 18:34:16
  fetch
    received  {"failOnError":false,"url":"http://127.0.0.1:8099/prices.json"}
    returned  {"body":"...","data":{"products":[{"name":"tea","price":3},{"cost":4,"name":"coffee"}]},"statusCode":200}
    took      6 ms
  total
    received  {"script":"import json, sys\n...","stdin":"[{\"name\":\"tea\",\"price\":3},{\"cost\":4,\"name\":\"coffee\"}]"}
    failed    python component: python execution failed: exit status 1, stderr: Traceback (most recent call last): script: line 3, in <module> script: line 3, in <genexpr> KeyError: 'price'
```

(The `returned` line of `fetch` is shorter here than the real one.)

| Line | What it shows |
| :--- | :--- |
| `received` | The inputs under `with:` of a component step, after kdeps put the values in |
| `returned` | What the step returned. This is the value that `get('fetch')` reads |
| `asked`, `answered` | What a `chat` step sent to the model, and what the model answered |
| `failed` | The error of the step that failed |

The list cuts a value that is longer than 300 characters.

:::: details The full values, in a file

kdeps writes each event of the run to `~/.kdeps/instrument/prices/events.ndjson`, one JSON object on each line, while the agent runs:

::: code-group

```bash [macOS or Linux]
grep '"kind":"step_' ~/.kdeps/instrument/prices/events.ndjson
```

```powershell [Windows (PowerShell)]
Select-String -Path ~/.kdeps/instrument/prices/events.ndjson -Pattern '"kind":"step_' | ForEach-Object Line
```

:::

```json
{"actionId":"fetch","component":"http_request","inputs":{"failOnError":false,"url":"http://127.0.0.1:8099/prices.json"},"kind":"step_input"}
{"actionId":"fetch","kind":"step_output","output":{"data":{"products":[{"name":"tea","price":3},{"cost":4,"name":"coffee"}]},"statusCode":200}}
{"actionId":"total","component":"python","inputs":{"script":"import json, sys\n...","stdin":"[{\"name\":\"tea\",\"price\":3},{\"cost\":4,\"name\":\"coffee\"}]"},"kind":"step_input"}
```

(The lines here are shorter than the real ones. Each real line also has the time in `ts`.)

| Line | What it shows |
| :--- | :--- |
| `step_input` | The inputs under `with:` of a component step, after kdeps put the values in |
| `step_output` | What the step returned. This is the value that `get('fetch')` reads |
| `model_request`, `model_response` | What a `chat` step sent to the model, and what the model answered |
| `"event":"resource.failed"` | The step that failed, with the error in `detail` |

::::

- Put the name after `=`. With a space, kdeps uses the next word as the name.
- A value whose key names a credential, such as `Authorization` or `token`, is recorded as `[redacted]`.
- A recording holds the data of the requests. Remove it when you are done: `kdeps instrument rm prices`.

## Keep the input as a test

`--save` also writes the request as an eval (a test of the workflow). The steps that do not run become its [`mock:`](/workflow/testing): a fixed output, which is what they returned in the request.

```bash
kdeps replay --from total --save "product without a price"
```

```text
Wrote the test in evals/product_without_a_price.yaml. It has the data of the request: read it before you share the project.
Add what the answer must have under assert:, then run: kdeps test --run "product without a price"
```

The test checks only the status until you add more. Read the file before you commit it, because it has the data of the request.

- When every step completed and none changed, `--save` without `--from` runs nothing, and the test has a mock for each step that does work.
- For a chat with a key such as `harness.output.summary`, `mock:` takes what the model says and not what the step returned. kdeps names such a step, and you write its mock.

### Write the test yourself

The same test, made by hand from the `returned` line:

```yaml
# workflow.yaml
evals:
  - name: product without a price
    request:
      method: POST
      path: /api/v1/chat
    mock:
      fetch:                       # the recorded output of the step fetch
        data:
          products:
            - {name: tea, price: 3}
            - {name: coffee, cost: 4}
    assert:
      status: 200
      body:
        jsonPath:
          - path: $.data.total
            matches: '^3\s*$'
```

```bash
kdeps test --run "without a price"
```

```text
  PASS  product without a price (200, 34ms)

1 passed, 0 failed
```

- The eval does not call the API, so it runs with no network, and it gives the same result each time.
- Before the correction, the same eval fails with `KeyError: 'price'`. It stays in the project, so the fault cannot come back without a failed test.
- To send data with the request, add `body:` under `request:`.
- `kdeps test --instrument=NAME` records a test run in the same way.

See [Evals: test a workflow](/workflow/testing).

## Give the run to a model

A recording is made for a model to read. This command prints the events with a note on how to read them:

```bash
kdeps instrument show prices     # paste it in a chat, or send it to a coding agent
kdeps instrument list            # the recordings that you have
kdeps instrument rm prices
```

## When the log is not enough

| Flag of `kdeps run` | What it adds |
| :--- | :--- |
| `--verbose` | A log entry when each step starts and completes, with its time |
| `--debug` | Every log line of kdeps, with the place in the code |
| `--instrument=NAME` | The data of each step, in a file. The terminal stays short |

## Read next

- [Troubleshooting](/reference/troubleshooting) - what each error means, and the full text on recordings
- [Evals: test a workflow](/workflow/testing) - every check of an eval
- [Error handling](/workflow/error-handling) - try a step again, or answer with a fallback
- [Look after a running agent](/deploy/operate) - find a failed request on a server
