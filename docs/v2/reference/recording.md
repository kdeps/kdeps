---
title: Recording of a run
description: What kdeps run --instrument writes, the events of each step, model call and tool call, and the commands that show a recording.
searchWords: --instrument kdeps instrument session.md events.ndjson trace.log step_input step_output model_request model_response recorded session give a run to a model
---

# Recording of a run

`kdeps run --instrument=NAME` records a run in a folder: what each step received and returned, each model call, each tool call and the full log. To find a fault with it, start with [Debug an agent on your computer](/workflow/debug#record-the-run). This page lists the files.

Bare `--instrument` names the recording by its start time. Put the name after `=`. With a space, kdeps uses the next word as the name, also when that word is the workflow path.

```bash
kdeps run workflow.yaml --instrument=billing-bug      # agent loop run, recorded
kdeps run workflow.yaml --instrument=api-500
```

```text
Recording instrumented session billing-bug in /home/me/.kdeps/instrument/billing-bug
...
Instrumented session billing-bug saved in /home/me/.kdeps/instrument/billing-bug
  See what each step received and returned: kdeps instrument show billing-bug --steps
  Give it to a model to debug: kdeps instrument show billing-bug (or read .../session.md)
```

## The files {#files}

The terminal looks as usual (the call-chain trace goes to the file, not the screen, unless `--debug`). The folder holds:

```text
~/.kdeps/instrument/billing-bug/
  session.md     # the command, folder, start and end, event counts, and how to read the other two files
  events.ndjson  # one JSON object per line: prompt, model_request, model_response, tool_call, workflow, step_input, step_output, session_start/_end
  trace.log      # every log line (debug level) and call-chain trace, timestamped
```

```json
{"ts":"2026-10-17T12:18:39Z","kind":"tool_call","called_as":"bash","name":"bash_exec","arguments":"{\"cmd\":\"echo $((6*7))\"}","result":"42","duration_ms":41}
{"ts":"2026-10-17T12:18:40Z","kind":"tool_call","name":"read_file","arguments":"{\"file_path\":\"/nonexistent/x.txt\"}","error":"{\"error\":\"path /nonexistent/x.txt is outside the working directory\"}","duration_ms":0}
{"ts":"2026-10-17T12:18:41Z","kind":"tool_call","name":"read_file","loop":"judge:critic","arguments":"{}","error":"{\"error\":\"tool \\\"read_file\\\" not found; tools offered this turn: judge_verdict\"}","duration_ms":0}
{"ts":"2026-10-17T12:18:42Z","kind":"workflow","event":"resource.failed","workflowId":"chatbot","actionId":"llm","detail":"connection refused"}
```

## The data of a step {#steps}

A workflow step records what it was given and what it returned, so you can see why a later step failed without adding `get('fetch')` to the response:

```json
{"ts":"2026-10-17T12:18:43Z","kind":"step_input","actionId":"fetch","component":"http_request","inputs":{"url":"http://prices.local/list","headers":{"Authorization":"[redacted]"}}}
{"ts":"2026-10-17T12:18:43Z","kind":"step_output","actionId":"fetch","output":{"statusCode":200,"data":{"products":[{"price":3}]}}}
```

`step_input` holds the `with:` inputs of a component step after `{{ }}` and expressions. `step_output` holds the value that `get('<actionId>')` reads. A value whose key names a credential (Authorization, cookie, token, secret, password, api key) is recorded as `[redacted]`. A count of tokens, such as `promptTokens`, stays a number. The log shows only each output's shape (`object (5 keys)`). When a request fails, the error line says to run again with `--instrument`, or under `--dev` to run `kdeps replay`.

## Model calls and tool calls {#model-calls}

- A `model_request` has all data that kdeps sends to the model. kdeps records the system prompt and tool list one time. Then it records `{"unchanged_since_request": N}` until they change.
- kdeps records a workflow `chat` call, and the internal calls of the agent loop (such as compaction), with `"source": "workflow"`. It records the messages and tool names, then the reply or error.
- A judge's tool call has `"loop": "judge:<name>"`. No `loop` means the main agent loop. A judge calling a tool it was not given stops, and its review counts as approved.
- Strings over 64 KiB are cut with a note of how much. A new session with the same name replaces the old session.

## Show a recording {#show}

```bash
kdeps instrument list                 # saved sessions, newest first
kdeps instrument show billing-bug     # session.md + events.ndjson, ready to paste or pipe to a model (--trace adds trace.log)
kdeps instrument show billing-bug --steps   # for a person: each step, what it received and what it returned
kdeps instrument path billing-bug     # the folder, to point a model's read_file at
kdeps instrument remove billing-bug
```

(`remove` is new after 3.50.0. In 3.50.0 and older, it is `rm`.)

`--steps` prints a short list in place of the files. Each request has a block, and each step has its name and its data:

```text
Request 1, 12:18:43
  fetch
    received  {"url":"http://prices.local/list","headers":{"Authorization":"[redacted]"}}
    returned  {"statusCode":200,"data":{"products":[{"price":3}]}}
    took      12 ms
  llm
    asked     Add the prices: [{"price":3}] (model llama3.2)
    answered  The total is 3.
    returned  {"done":true,"message":{"content":"The total is 3.","role":"assistant"},"model":"llama3.2"}
    took      840 ms
```

A value longer than 300 characters is cut. `kdeps instrument show billing-bug` without `--steps` has every value in full. To see only the steps in full, read their lines in the file, also while the agent runs:

::: code-group

```bash [macOS or Linux]
grep '"kind":"step_' ~/.kdeps/instrument/billing-bug/events.ndjson
```

```powershell [Windows (PowerShell)]
Select-String -Path ~/.kdeps/instrument/billing-bug/events.ndjson -Pattern '"kind":"step_' | ForEach-Object Line
```

:::

## See also

- [Debug an agent on your computer](/workflow/debug) - find the step that fails, and try again with the same input
- [`kdeps instrument`](/reference/cli-dev#kdeps-instrument) - the command
- [Troubleshooting](/reference/troubleshooting) - what each error means
