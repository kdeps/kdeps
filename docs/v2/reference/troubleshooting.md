---
searchWords: error errors problem fix not working fails failed debug help
---

# Troubleshooting

Common errors, what they mean, and how to fix them.

## Start here

Do these three things first. They find most problems.

```bash
kdeps doctor              # checks the setup: config, Python, disk, memory, port, network
kdeps validate            # checks the project: names the file, the line and the correction
kdeps run --dev --debug   # runs with the full log
```

| You see | Go to |
| :--- | :--- |
| `command not found: kdeps` | [Command not found](/reference/start/installation#command-not-found) |
| `401` with `authentication required` | [API answers 401](#api-answers-401-authentication-required) |
| `400`, `404` or `405` from your API | [Validation errors](#validation-errors) and [API answers 404 or 405](#api-answers-404-not-found-or-405-method-not-allowed) |
| A model that does not start or is not found | [LLM / chat errors](#llm-chat-errors) |
| A value that is empty, or a text such as `input('q')` in the reply | [Expression errors](#expression-errors) and [A value with no braces](/workflow/expressions#a-value-with-no-braces) |
| An answer that is slow | [Find out why an answer is slow](#find-out-why-an-answer-is-slow) |

## Dependency errors

### Resource 'x' requires 'y', which waits for it

```
Error: resources/fetch.yaml:3:14: resource 'fetch' requires 'parse', which waits for it: fetch -> parse -> fetch; remove one of these requires
```

Two or more resources form a circular [`requires`](/reference/glossary#requires) chain (A requires B, B requires A). `kdeps validate` and `kdeps run` stop with this error, which shows the full chain.

Fix: remove one of the `requires` edges to break the cycle. If both resources genuinely need each other's output, merge them into a single resource.

### Resource 'x' depends on unknown resource 'y'

```
Error: resources/response.yaml:5:7: resource 'response' depends on unknown resource 'fetchh'; did you mean "fetch"?
```

A `requires` field references an actionId that does not exist in the workflow. The error starts with the file, the line and the column, and names the closest actionId when one is close.

Fix: check for typos in the `requires` list, or add the missing resource. ActionIds are case-sensitive.

### Target resource 'x' not found

```
Error: target resource 'respond' not found
```

`targetActionId:` under `metadata:` names a resource that does not exist.

Fix: make sure that the actionId in [`targetActionId`](/reference/glossary#targetactionid) matches exactly (case-sensitive) one of the resources in the workflow.

## Validation errors

### Read the place of a mistake

```
Error: 2 problems:
  workflow.yaml:13:5: deploy.apiServer.portNum: Invalid type. Expected: integer, given: string.
  resources/llm.yaml:25:5: chat.context: Additional property promt is not allowed; did you mean "prompt"?
```

Each mistake starts with the file, the line and the column. Most terminals and editors open that place on a click. `kdeps validate`, `kdeps run` and `kdeps test` show the mistakes of all files at once.

Mistakes in the YAML of a file come first. kdeps checks the rules between steps, such as `flow.requires`, only when it can read every file, so a second run can show more.

### Unknown or moved resource key

```
  warning: resources/test.yaml:4: resource.restrictToRoutes moved to resource.validations.routes; kdeps ignores it, and a later release will reject it (see /reference/stability)
  warning: resources/test.yaml:6: unknown key resource.respone (known keys: actionId, after, agent, apiResponse, ...); kdeps ignores it, ...
```

`kdeps validate` and `kdeps run` warn about a resource key that kdeps does not know, and ignore the key. The run goes on without that setting, so a misspelled `apiResponse` or an old `restrictToRoutes` does nothing. A later release will reject these keys; see [Current deprecations](/reference/stability#current-deprecations). A key from an older layout names where its setting lives now:

| Old key | Use instead |
|---|---|
| `restrictToRoutes` | `validations.routes` |
| `restrictToHttpMethods` | `validations.methods` |
| `allowedHeaders` | `validations.headers` |
| `allowedParams` | `validations.params` |
| `skipCondition` | `validations.skip` |
| `preflightCheck` | `validations.check` and `validations.error` |
| `sql`, `git`, `file` | `component: {name: sql, with: ...}` (and so on) |

The same warning comes for a key inside a step: `unknown key httpClient.body (did you mean httpClient.data?)`. An [editor](/reference/editors) can mark such a key while you type.

A top-level `requires`, `items`, `loop` or `onError` is an error, not a warning: `Error: resources/test.yaml:5:1: requires is now flow.requires`. Write it under `flow:`. `kdeps validate --fix` makes these changes for you. See [Update an old project](/workflow/update-project).

The keys of `deploy.apiServer`, `deploy.webServer`, `deploy.runtime` and `session` in `workflow.yaml` get the same warning. For example, a rate limit holds for the whole server, so a `rateLimit:` on one route does nothing:

```
  warning: workflow.yaml:9: unknown key deploy.apiServer.routes.rateLimit (known keys: description, methods, path, public); kdeps ignores it, ...
```

Fix: move the setting to the key the message names. For an unknown key, check the spelling against the known keys the message lists.

The keys of an `agent:` step and of `metadata` in `agency.yaml` get the same warning.

### An agent: step calls an unknown agent

```
Error: agents/front/workflow.yaml: 'ask' calls the agent "writr", which is not the metadata.name of an agent here; did you mean "writer"? (agents: front, writer)
```

The `name:` of an `agent:` step is the `metadata.name` in the `workflow.yaml` of the other agent. It is not the name of its folder.

Fix: use one of the names that the message lists. If the message says that the agent is not in the `agents:` list, add its folder to `agency.yaml`.

The warning `this workflow is not an agent of an agency` means that the workflow has an `agent:` step, but no folder above it has an `agency.yaml`. Then there is no other agent to call.

### Input validation failed

```
Error: Input validation failed (code: VALIDATION)
Details: [{"field": "email", "message": "required field missing"}]
```

A `validations.check` expression evaluated to false.

Fix: check the request input against the check expressions. Use `kdeps run --debug` to see the evaluated expression values.

### Preflight check failed

```
Error: Preflight check failed: validation expression error: ...
```

A check expression contains a syntax error or references an undefined variable.

Fix: validate the expression syntax. Common causes:
- Unclosed <span v-pre>`{{ }}`</span> braces
- Misspelled function names (`get` not `Get`, `len` not `length`)
- Referencing a key that does not exist without a nil check

## Expression errors

### Expression evaluation failed

```
Error: Expression evaluation failed (code: EXPRESSION_ERR)
```

kdeps cannot evaluate an expression in `before:`, `after:`, or [`validations`](/reference/glossary#validations).

Common causes:
- **Type mismatch**: `get('age') > 'old'` (comparing number to string)
- **Nil access**: `lower(get('name'))` when name is nil - use `lower(get('name') ?? '')` instead
- **Undefined function**: using a function that does not exist in expr-lang

### cannot fetch X from &lt;nil&gt;

```
expression execution failed: cannot fetch message from <nil> (1:13)
 | get('llmm').message.content
 | ............^ (get("llmm") is empty: no step with that actionId has run and the request has no field llmm. If llmm is a step, add it to flow.requires of this step, so that it runs first)
```

The expression reads a field of a value that is not there. The note in parentheses says what each `get('name')` of the expression returned:

- **is empty**: no step with that actionId ran and the request has no such field. Check the name (`kdeps validate` warns about a `get('name')` that is close to an actionId). If the name is correct, the step did not run before this one: add it to `flow.requires` of the step that reads it. `kdeps validate` warns about it: `get('llm') reads the output of step llm, but response does not require it`.
- **has the keys ...**: the value is there, and the field name after it is wrong. Use one of the keys that the note lists.

With `kdeps run --dev`, the API response shows this message. Without `--dev`, the response says only `Internal server error` and the log has the message.

### The file has 2 YAML documents

```text
Error: resources/response.yaml: failed to parse resource: the file has 2 YAML documents (a line with --- divides them), and kdeps reads one from a file, so the others would be lost. Put each one in its own file
```

A resource file holds one step. A line with only `---` starts a second YAML document, and kdeps does not read it. Move each step to its own file in `resources/`. The docs show two files in one block with `---` between them: the comment above each part, such as `# resources/fetch.yaml`, names its file.

### An environment variable gives the text env

`get('API_KEY', 'env')` does not read the environment. The second argument of `get` is a source (such as `'header'` or `'session'`) or a default value, and `env` is not a source. Thus the result is the text `env` when nothing has the name `API_KEY`. Write `env('API_KEY')`. `kdeps validate` warns about it:

```text
warning: resources/call.yaml:8:12: get('API_KEY', 'env') does not read the environment: 'env' is the value that get gives when nothing has the name API_KEY. To read the variable, write env('API_KEY')
```

### Missing value in string interpolation

<div v-pre>

If `{{ get('missingKey') }}` renders as empty string, the key does not exist in any data source. Use `default(get('missingKey'), 'fallback')` to provide a default.

</div>

## LLM / chat errors

### Model not found

```
Error: model 'llama3.2' not found
```

The configured LLM model is not available on the backend.

Fix:
- For the default file backend: check the alias with `kdeps llamafile list` (e.g. `llama3.2:1b`), or pass a URL/path to a `.llamafile`
- For Ollama: run `ollama pull llama3.2` to download the model
- For OpenAI: check the model name (e.g., `gpt-6.2-sol`, not `gpt-4`)
- Verify the `--model` flag or `KDEPS_AGENT_MODEL` env var

### llamafile will not start (exec format / run-detectors errors)

Llamafiles are portable executables that run themselves again through `/bin/sh`.
On some kernels (binfmt_misc misconfiguration, WSL) the trampoline fails.

Fix:
- Run it through a shell explicitly: `sh ~/.kdeps/models/<model>.llamafile --version`
- Make sure that `$HOME` is writable (the APE loader extracts to `~/.ape`)
- Make sure the file is executable: `chmod +x ~/.kdeps/models/*.llamafile`

### Missing API key

```
Error: missing runtime configuration: anthropic API key
```

A chat step uses a cloud model, and its provider's API key is not set.
`kdeps validate` and `kdeps run` print the variable to set.

Fix: set it in one of these places (the first one set wins):
- the shell: `export ANTHROPIC_API_KEY=...`
- `.env` next to `workflow.yaml`: `ANTHROPIC_API_KEY=...`
- `~/.kdeps/config.yaml`, under `llm:` (`kdeps config --edit`): `anthropic_api_key: "..."`

### API answers 401 "authentication required"

```json
{"success":false,"error":{"code":"UNAUTHORIZED","message":"authentication required: send the header Authorization: Bearer TOKEN ..."}}
```

Every route of `apiServer` except `/health` needs the server's token.

Fix: send it as a Bearer token. On the machine that runs the server,
`kdeps config --token` prints it:

```bash
curl -H "Authorization: Bearer $(kdeps config --token)" ...
```

### API answers 400 "the request body is not valid JSON"

The body has a JSON content type, or starts with `{` or `[`, but it does not
parse. The message gives the parse error.

Fix: send a JSON object, for example `-d '{"q":"Hello!"}'`. In a shell, put the
body in single quotes so that the shell keeps the double quotes.

### API answers 404 NOT_FOUND or 405 METHOD_NOT_ALLOWED

```json
{"success":false,"error":{"code":"NOT_FOUND","message":"no route POST /api/v1/chta; this server's routes: POST /api/v1/chat, GET /health"}}
{"success":false,"error":{"code":"METHOD_NOT_ALLOWED","message":"/api/v1/chat takes POST, not GET"}}
```

A 404 lists the routes of the server. A 405 names the methods of the path and
sets the `Allow` header. Fix the path or the method, or add the route under
`apiServer.routes` in `workflow.yaml`.

## HTTP client errors

### Resource execution timed out

```
Error: Resource execution timed out after 30s (code: TIMEOUT)
```

The resource's action exceeded its timeout.

Fix: increase the timeout on the resource:
```yaml
# resources/example.yaml
component:
  name: http_request
  with:
    url: https://api.example.com/slow
    timeout: 60s  # increase from default 30s
```

### Resource not reachable

```
Error: connection refused
```

The target URL is not accepting connections.

Fix:
- Verify the URL is correct and the service is running
- Behind the proxy of a company, set the proxy and the certificate: [Company network](/workflow/company-network)
- Check network connectivity from the kdeps host
- If the service is behind a VPN or firewall, make sure that kdeps can connect to it

## Python errors

### Python script failed

```
Error: Resource execution failed: python exited with code 1
```

The Python script returned a non-zero exit code.

Fix: check stderr output. Run the workflow with `--debug` to see full Python output. Common causes:
- Missing Python package (install with `pip`)
- Syntax error in inline script
- Python version incompatibility

## Exec errors

### Command not found

```
Error: Resource execution failed: exec: "mycommand": executable file not found in $PATH
```

The shell command is not available on the system.

Fix: install the command or use the full path. Verify the command works in a regular shell first.

## Loop errors

### Loop exceeded max iterations

```
Error: loop exceeded maxIterations (1000)
```

A `loop.while` condition never became false, and the safety cap stopped execution.

Fix:
- Check the `while` expression - is it ever becoming false?
- Increase `maxIterations` if you genuinely need more iterations
- Add an `every` delay to slow the loop if it is running too fast

## Authentication errors

### 401 Unauthorized

```
HTTP/1.1 401 Unauthorized
```

A request to a workflow route (`/api/*` or a different workflow route) has no API auth token, or the wrong token.

Fix:

```bash
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run workflow.yaml

curl -X POST http://localhost:16395/api/v1/chat \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"q": "hello"}'
```

`/health` is exempt. `/_kdeps/*` management routes use `KDEPS_MANAGEMENT_TOKEN`, not `KDEPS_API_AUTH_TOKEN`. See [Security reference](/reference/security).

If the server refuses to start, set `KDEPS_API_AUTH_TOKEN` or `api_auth_token` in `~/.kdeps/config.yaml` before you run `kdeps run`.

## Debugging

### Enable debug logging

```bash
kdeps run workflow.yaml --debug
```

Shows detailed execution logs including expression evaluation, dependency resolution, and resource dispatch.

### Follow one request in the log

Every response has `meta.requestID` (and the `X-Request-ID` header). The log lines of that request's steps carry the same `request_id`, and a finished step says how long it took:

```text
07:05:32.358 [ INFO] Executing resource
  name: "Fetch the price list"  actionID: "fetch"  request_id: "c1b399e3-..."
07:05:32.364 [ INFO] Resource completed
  actionID: "fetch"  output: "object (5 keys)"  duration_ms: 6  request_id: "c1b399e3-..."
```

So `grep c1b399e3 log` shows one request's steps when several run at once. The `--events` and `--instrument` events of a step carry `requestId`, and `resource.completed` and `resource.failed` carry `durationMs`. After a step that called a model they also carry `usage`, with the tokens (see [Usage and cost](/workflow/usage)).

### Find out why an answer is slow

At the end of each run, the log has the time of the run and its slowest steps:

```text
07:05:35.420 [ INFO] Run completed
  duration_ms: 3062  slowest: "fetch 2011ms, summarize 1043ms"  request_id: "c1b399e3-..."
```

- Do the times of the steps add up to the time of the run? Then the steps wait for each other. See [Independent resources](/reference/workflow/execution-flow#independent-resources) for what runs at the same time, and how to change it.
- Is the slow step a list? Run its [items at the same time](/reference/workflow/items#items-at-the-same-time).
- Does the model get the same question again and again? Keep its answer with [`model.cache`](/reference/resources/llm#keep-answers).

### Record a session for a model to debug

`--instrument=<name>` records any kdeps run into a folder a model can read and fix from. Bare `--instrument` names it by its start time. Use `=`. With a space, kdeps uses the name as the path argument.

```bash
kdeps run workflow.yaml --instrument=billing-bug      # agent loop run, recorded
kdeps run workflow.yaml --instrument=api-500
```

```text
Recording instrumented session billing-bug in /home/me/.kdeps/instrument/billing-bug
...
Instrumented session billing-bug saved in /home/me/.kdeps/instrument/billing-bug
  Give it to a model to debug: kdeps instrument show billing-bug (or read .../session.md)
```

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

A workflow step records what it was given and what it returned, so you can see why a later step failed without adding `get('fetch')` to the response:

```json
{"ts":"2026-10-17T12:18:43Z","kind":"step_input","actionId":"fetch","component":"http_request","inputs":{"url":"http://prices.local/list","headers":{"Authorization":"[redacted]"}}}
{"ts":"2026-10-17T12:18:43Z","kind":"step_output","actionId":"fetch","output":{"statusCode":200,"data":{"products":[{"price":3}]}}}
```

`step_input` holds the `with:` inputs of a component step after `{{ }}` and expressions. `step_output` holds the value that `get('<actionId>')` reads. A value whose key names a credential (Authorization, cookie, token, secret, password, api key) is recorded as `[redacted]`. The log shows only each output's shape (`object (5 keys)`). When a request fails, the error line says to run again with `--instrument`.

- A `model_request` has all data that kdeps sends to the model. kdeps records the system prompt and tool list one time. Then it records `{"unchanged_since_request": N}` until they change.
- kdeps records a workflow `chat` call, and the internal calls of the agent loop (such as compaction), with `"source": "workflow"`. It records the messages and tool names, then the reply or error.
- A judge's tool call has `"loop": "judge:<name>"`. No `loop` means the main agent loop. A judge calling a tool it was not given stops, and its review counts as approved.
- Strings over 64 KiB are cut with a note of how much. A new session with the same name replaces the old session.

```bash
kdeps instrument list                 # saved sessions, newest first
kdeps instrument show billing-bug     # session.md + events.ndjson, ready to paste or pipe to a model (--trace adds trace.log)
kdeps instrument path billing-bug     # the folder, to point a model's read_file at
kdeps instrument rm billing-bug
```

### Validate workflow without executing

```bash
kdeps validate workflow.yaml
```

Checks the workflow schema, dependency graph, and expression syntax. It does not run actions.

## See also

- [Execution flow](/workflow/execution-flow) - how the DAG resolves and runs
- [Validation & control flow](/workflow/validation) - skip and check logic
- [Expression functions reference](/reference/expression-functions) - all available functions
- [CLI reference](/reference/cli) - all flags and commands
