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
| Keep the request, so that the fault cannot come back | [`kdeps replay --save NAME`](#keep-the-input-as-a-test) |
| See what each step received, and what the model got | [Record the run](#record-the-run), then read it or [give it to a model](#give-the-run-to-a-model) |
| Take back the change that caused it | [`kdeps undo`](/workflow/undo) |
| Know why a field of the answer is `null` | [A field of the answer is null](/reference/troubleshooting#a-field-of-the-answer-is-null) |

The example on this page is an agent with three steps. `fetch` gets a price list from an API, `total` adds the prices in a Python script, and `response` answers. To run it yourself, [install uv](/workflow/resources/python#install-uv) first: a Python step needs it.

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

kdeps runs the last request again, from the first step that failed or that you changed. The steps before it do not run: they give what they gave before. So you wait for no slow step, you pay for no model call again, and the data is the same. The agent does not have to run.

When the next step fails, correct it and run `kdeps replay` again.

| Command | What runs |
| :--- | :--- |
| `kdeps replay` | The last request, from the first step that failed or changed |
| `kdeps replay --from total` | The step `total` and the steps after it |
| `kdeps replay --only total` | The step `total`, and kdeps prints what it returns |
| `kdeps replay --all` | Every step |
| `kdeps replay --list` | Nothing. It lists the requests, and 1 is the last one |
| `kdeps replay 3` | The third request of the list. The start of a `request_id` of the log works too |

- **The steps that run do their real work.** A step that sends an email sends one. To run a request without that, [keep it as a test](#keep-the-input-as-a-test).
- **kdeps sees a change in the files of a step:** its YAML, its component, and a script or another file that it names. After a change of a variable, of `config.yaml` or in a database, use `--from`.
- **Each kind of start works:** a request of the API, a webhook, an event such as a chat message, and a workflow that runs once.

### Work on one step

To write a good prompt, you run it many times. `--only` runs the one step with the data that it got in the request:

```bash
kdeps replay --only summarize
```

The result goes to stdout and the other lines to stderr, so `kdeps replay --only summarize 2>/dev/null` prints the result only.

### Where the requests are

They are in `~/.kdeps/projects`, and only you can read them. kdeps keeps the last 20 of a project, for 7 days. The body and the outputs are kept as they are, but not a header that names a key, a token or a cookie: a step that reads such a header gets nothing in a replay.

`kdeps clean requests` deletes them. To keep none, set `KDEPS_KEEP_REQUESTS=false`. `kdeps run` without `--dev` keeps none.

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

To write such a test by hand, see [Test with no model](/workflow/testing#test-with-no-model).

## Record the run

A recording shows more than `kdeps replay --show`: also what each step received, and what a `chat` step sent to the model. It works without `--dev` too.

Stop the agent with Ctrl+C, and start it again with a name for the recording:

```bash
kdeps run --dev --instrument=prices
```

Send the same request. In a second terminal, show the data of the steps:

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

| Line | What it shows |
| :--- | :--- |
| `received` | The inputs under `with:` of a component step, after kdeps put the values in |
| `returned` | What the step returned. This is the value that `get('fetch')` reads |
| `asked`, `answered` | What a `chat` step sent to the model, and what the model answered |
| `failed` | The error of the step that failed |

The list cuts a value that is longer than 300 characters. [The files of a recording](/reference/troubleshooting#record-a-session-for-a-model-to-debug) have each value in full.

A recording holds the data of the requests, without values such as `Authorization` or `token`. Remove it when you are done: `kdeps instrument remove prices`. (`remove` is new after 3.50.0. In 3.50.0 and older, it is `rm`.)

## Give the run to a model

A recording is made for a model to read. This command prints the events with a note on how to read them. Paste them in a chat, or let a coding agent run the command:

```bash
kdeps instrument show prices
```

`kdeps instrument list` shows the recordings that you have.

## When the log is not enough

| Flag of `kdeps run` | What it adds |
| :--- | :--- |
| `--verbose` | A log entry when each step starts and completes, with its time |
| `--debug` | Every log line of kdeps, with the place in the code |
| `--instrument=NAME` | The data of each step, in a file: [Record the run](#record-the-run) |

## Read next

- [Troubleshooting](/reference/troubleshooting) - what each error means, and the full text on recordings
- [Evals: test a workflow](/workflow/testing) - every check of an eval
- [Error handling](/workflow/error-handling) - try a step again, or answer with a fallback
- [Look after a running agent](/deploy/operate) - find a failed request on a server
