---
description: Find why a step of your agent fails on your own computer. Read the error, see what each step received and returned, and send the same input again.
searchWords: debug debugging local step input output received returned error fails failed rerun replay same input again inspect trace instrument
---

# Debug an agent on your computer

A request fails, or the answer is wrong. This page shows how to find the step, see the data that it received, correct it, and try again with the same input.

```text
read the error -> record the run -> read the data of the step -> correct -> send again -> keep it as a test
```

| You want to | Do this |
| :--- | :--- |
| Know which step failed, and why | [Read the error](#read-the-error) |
| See the input and the output of each step | [Record the run](#record-the-run) with `--instrument=NAME` |
| Know why a field of the answer is `null` | Run `kdeps test`, or read the warning in the terminal: [A field of the answer is null](/reference/troubleshooting#a-field-of-the-answer-is-null) |
| Try again after a change | [Send the same request again](#send-the-same-request-again). `--dev` loads the change |
| Try again with the same data, also with no network | [Keep the input as a test](#keep-the-input-as-a-test) |
| Let a model find the fault | [`kdeps instrument show NAME`](#give-the-run-to-a-model) |

kdeps has no replay command, and it keeps no copy of a request. You keep the input: the `curl` command, or a test in the project.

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

- The name after `Step` (in the terminal: `step`) is the `actionId` of the step. kdeps 3.47.0 and older write `resource execution failed for total` in the terminal. Its file is `resources/total.yaml`.
- The text after the name is the cause. [Troubleshooting](/reference/troubleshooting) has the usual causes of each kind of error.
- When no step runs at all, run `kdeps validate`. It names the file, the line and the correction.

The error says that a product has no `price`. It does not show the products. For that, record the run.

## Record the run

Stop the agent with Ctrl+C, and start it again with a name for the recording:

```bash
kdeps run --dev --instrument=prices
```

Send the same request. In a second terminal, show the data of the steps. `--steps` needs a kdeps release after 3.47.0; on 3.47.0, use the `grep` command below, which shows the same data.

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

The list cuts a value that is longer than 300 characters. The full values are in a file. kdeps writes each event of the run to `~/.kdeps/instrument/prices/events.ndjson`, one JSON object on each line, while the agent runs:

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

Now the cause is clear: `fetch` worked, but the second product has `cost` and no `price`. The step `total` has a `received` line and no `returned` line, because it failed.

- Put the name after `=`. With a space, kdeps uses the next word as the name.
- A value whose key names a credential, such as `Authorization` or `token`, is recorded as `[redacted]`.
- A recording holds the data of the requests. Remove it when you are done: `kdeps instrument rm prices`.

## Send the same request again

Leave the agent running, and correct the step:

```yaml
# resources/total.yaml (change this line)
      print(sum(p.get("price", 0) for p in products))
```

With `--dev`, kdeps loads a file again when you save it. Send the same `curl` command again (the up arrow in most terminals):

```json
{"data":{"total":"3\n"},"success":true}
```

The recording now also has a `step_output` line for `total`.

## Keep the input as a test

A second request to a real API can get other data, and then the fault does not show again. To run the step with exactly the data that failed, put that data in an eval (a test of the workflow). `mock:` gives a step a fixed output, so copy the `output` of the `step_output` line of `fetch`:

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
