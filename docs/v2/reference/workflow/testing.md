# Evals: test a workflow reference

This page lists every field and option. The [overview](/workflow/testing) shows what it does and a first example.


`kdeps test` runs the `evals:` cases declared in `workflow.yaml` against the workflow's own router, in-process, with no port bound.

```text
workflow.yaml (evals:) -> kdeps test -> in-process router -> engine -> assertions + judges
```

The request path is the one a live client gets: the same middleware, bearer auth, route matching, executors, and `apiResponse` formatting. Only the network listener is not used. As a result, a case that passes here also passes against `kdeps run`.

## Declare the cases

Put the cases in `workflow.yaml`, in the [`evals/` folder](#put-the-cases-in-a-folder), or in both.

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: echo
  version: "1.0.0"
  targetActionId: response

deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /api/v1/echo
        methods: [POST]
  runtime:
    timezone: "UTC"

resources:
  - actionId: response
    name: Response
    apiResponse:
      success: true
      response:
        ok: true

evals:
  - name: health
    request:
      path: /health            # method defaults to GET; path is required
    assert:
      status: 200
      body:
        jsonPath:
          - path: $.status
            equals: ok

  - name: echo
    timeout: 10s               # per-case hard stop; default 30s
    request:
      method: POST
      path: /api/v1/echo
      query:
        dryRun: "1"            # appended as ?dryRun=1
      headers:
        X-Trace: local         # sent as given
      body:
        q: hi                  # encoded as JSON
    assert:
      headers:
        Content-Type: application/json
      body:
        contains: '"success":true'
        jsonPath:
          - path: $.data.ok
            equals: true
```

Run it:

```bash
kdeps test                     # or with a path: kdeps test ../my-agent
```

```text
Running 2 eval(s) for echo

  PASS  health (200, 0s)
  PASS  echo (200, 3ms)

2 passed, 0 failed
```

`kdeps test --fail-fast` stops at the first failing case and exits non-zero. A case that fails prints each check that failed, its status, the error that caused it (a failed step's error, as under `--dev`, not just "Internal server error"), and the first 400 bytes of the response body. A case that reaches its `timeout` is stopped, and its line names the step that ran. The output shows only the case results. To see the engine log, add `--verbose` (info) or `--debug` (debug).

```text
  FAIL  echo: 2 checks failed
        - expected status 201, got 200
        - jsonPath "$.data.ok": expected false, got true
        status: 200
        body: {"data":{"ok":true},"success":true}
```

### Put the cases in a folder

When `workflow.yaml` gets long, put the cases in the `evals/` folder of the project. kdeps reads each `.yaml` and `.yml` file in it, in the order of the names, after the cases in `workflow.yaml`. A file is a list of cases:

```yaml
- name: health
  request: {path: /health}
  assert: {status: 200}
```

### Run some of the cases

`--run` runs only the cases whose name contains the text, in upper or lower case. If no name contains it, the command fails.

```bash
kdeps test --run health
```

### Test several projects

Give several paths, or a folder with projects below it. Each project runs in a process of its own, with its own `.env`. `--junit` writes the results of all of them to one file.

```bash
kdeps test agents/one agents/two
kdeps test agents/                 # every project below agents/
```

In a folder, kdeps names the projects that have no evals, and they do not fail.

### Run the cases in CI

`kdeps test` exits non-zero when a case fails. `--junit` also writes the results to a file in the JUnit XML format, which GitLab and Jenkins can show, and GitHub with an action from its marketplace. When the cases mock the chat steps, the job needs no model and no API key.

```bash
kdeps test --junit results.xml
```

### Send a form or a body that is not JSON

`body:` is sent as JSON. With the `Content-Type` of an HTML form, kdeps sends a map as form fields. `rawBody:` is sent as it is: use it for XML, for text, or to test how the workflow answers JSON that is not valid.

```yaml
evals:
  - name: takes an HTML form
    request:
      method: POST
      path: /api/v1/echo
      headers: {Content-Type: application/x-www-form-urlencoded}
      body: {q: hi}               # sent as q=hi
    assert: {status: 200}

  - name: refuses JSON that is not valid
    request:
      method: POST
      path: /api/v1/echo
      rawBody: '{"q": '
    assert: {status: 400}
```

### Upload files

To test a route that takes an upload, name the files below `files:`. kdeps sends a form, as `curl -F` does. The `body:`, if there is one, has the other fields of the form.

```yaml
evals:
  - name: reads a scan
    request:
      method: POST
      path: /api/v1/scan
      files:
        file: data/invoice.png     # form field: path in the project
      body:
        language: eng
    assert:
      status: 200
      body:
        contains: "Total: 93.50"
```

## Mock a step

A case can give steps a fixed output with `mock:` (actionId -> value). A chat step calls no model and returns the reply as its `message.content`, so the case tests the rest of the workflow with no model download. An object reply is sent as JSON, for a chat that asks for JSON with `harness.output`. Any other step (a component, an HTTP call, a script) does not run, and its output is the value: `get('decide').choice` reads a mocked `{choice: ask}`. A name that is not a step fails validation.

The mock of a chat with a key such as `write`, `translate` or `extract` is what the model would say, not the output of the step: a text for `write`, the values for `extract`. The guide of each key has an example, such as [write](/workflow/write-texts).

The expressions in `before:` of a mocked step also run. In 3.48.0 and older they do not, so a value that `before:` sets is empty in `with:` and in the later steps. There, set the value in a step of its own. The same is true for the expressions in `after:` of a step that is not a chat. The calls in `before:` and `after:` do not run.

<div v-pre>

```yaml
evals:
  - name: answers a question
    request:
      method: POST
      path: /api/v1/chat
      body:
        q: "Hello!"
    mock:
      llm: "Hi there!"          # resources/llm.yaml answers this
    assert:
      status: 200
      body:
        jsonPath:
          - path: $.data.answer
            equals: "Hi there!"
```

</div>

### Have the model call a tool

To test the [tools](/reference/workflow/tools) of a chat, mock the calls the model makes. kdeps runs each call as it runs a real one. The answer of the chat is `reply:`, or without it the result of the last call. A call that fails fails the step. The step behind a tool can have its own mock.

<div v-pre>

```yaml
evals:
  - name: the calculator works
    request: {method: POST, path: /api/v1/chat, body: {q: "sqrt of 144?"}}
    mock:
      llm:
        toolCalls:
          - name: calculate                      # a name in tools.list or tools.components
            arguments: {expression: "sqrt(144)"}
        # reply: "It is 12."                     # optional
    assert:
      status: 200
      body:
        contains: "12"
```

</div>

`result:` next to `arguments:` is what the tool returns, and the tool does not run. Use it for a tool that needs the network, changes something or starts a model. A [`subagent`](/reference/agent-loop/subagent) call always needs one, because a test case has no model.

```yaml
        toolCalls:
          - name: web_search
            arguments: {query: "kdeps"}
            result: "kdeps.com: run AI agents from YAML"
```

In a chat with [`loop:`](/workflow/agent-loop/), the agent loop runs the calls one after the other, as it does for a model. The names are those in `loop.tools`.

`kdeps test` starts no model when each case that can get an answer has, for every chat step of the project, one of these:

- a `mock:` entry or a `fail:` entry for the step
- `assert.steps` with `ran: false` for the step

A `/health` case and a case that expects a status of 400 or higher need neither. kdeps reads the cases before it runs them, so it cannot know that a `skip:` line keeps a case away from the model: say it with `ran: false`. A case with none of these starts the model of the project (PyBot in a new project) before the first case runs.

A `fail:` entry on a step with `onError: retry` waits the `retryDelay` between the tries, as a real failure does.

## The first case is also the "Try it" command

At the start, `kdeps run` prints a `curl` command for the first route. The body has the [`required`](/reference/workflow/validation) fields of the route. When the route has none, the body is that of the first case that calls the route and expects a status below 300. In kdeps 3.47.0 and older, the body is then empty (`{}`).

## What kdeps test needs from the network

Nothing, when every component that the project names is installed and each case mocks the model. `kdeps test` reads the project as `kdeps run` does. When a step names a component that is not on the computer, kdeps looks for it on kdeps.io one time and installs it. With no network that lookup fails, and kdeps says that the component is unknown. A wrong component name starts the same lookup.

## The rate limit counts the cases

Every case is a request of one caller, so a [`rateLimit`](/reference/security#rate-limiting) of the project counts the cases too. With a small `requestsPerMinute` or a small `burst`, the later cases get `429`. Keep `burst` at or above the number of cases, or leave it out.

## Set environment variables for a case

`env:` sets variables (NAME -> value) for one case, so the case gives the same result on every computer and in CI. A value here wins over the shell and `.env`. No other case sees it.

<div v-pre>

```yaml
evals:
  - name: asks the test server
    env: {STOCK_URL: "http://127.0.0.1:9999"}   # a step reads env('STOCK_URL')
    request: {path: /api/v1/stock}
    assert: {status: 200}
```

</div>

When a case fails and a variable that the project reads is not set, `kdeps test` names the variable.

## Give a case saved values

`saved:` holds what an earlier run stored with [`set(..., 'saved')`](/reference/workflow/data-access#keep-a-value-for-the-next-run). A case neither reads nor changes the values of your real runs, so without `saved:` it starts with none.

```yaml
evals:
  - name: tells about a lower price
    saved: {price: 20}
    event: {price: 15}
    assert: {body: {contains: "from 20 to 15"}}
```

## Make a step fail

`fail:` makes steps fail (actionId -> error text). The step does not run. Its `onError` applies, so a case can test a fallback or the answer that a caller gets when a service is down. A step with `flow.items` fails one time as a whole, not one time for each item.

```yaml
evals:
  - name: answers when the price service is down
    request: {path: /api/v1/quote}
    fail:
      price: "connection refused"     # onError of this step has a fallback
    mock:
      llm: "The price is not known now."
    assert:
      status: 200
```

## Evals and your data

`kdeps test` does not touch the [databases of the project](/reference/workflow/configuration#databases). Each run starts with new, empty ones, and the setup files run on them. The cases of one run share them, in order. The same is true for the conversations of a chat with `loop.session`: a run starts with none. (In 3.50.0 and older, a test adds to the real ones.) A database of `sql_connections` in `~/.kdeps/config.yaml` is the real one, also in a test.

The other steps are real, unless the case mocks them: a step that writes a file writes it in the project, and an `http_request` calls the real address. Give such a step a `mock:` in each case that reaches it.

## Send more than one request

`then:` sends more requests after `request:`, in order, as the same client: each one has the cookies of the responses before it. Use it to test a [session](/workflow/sessions), such as a login or a cart. Each entry takes `request`, `assert`, `mock`, `fail` and `approve`. The mocks of the case stay, and an entry can replace them. The first request that fails ends the case, and `judges:` score the last response. Each case starts with a new session.

```yaml
evals:
  - name: a login opens the profile
    request: {method: POST, path: /login, body: {username: admin, password: secret}}
    assert: {status: 200}
    then:
      - request: {path: /profile}
        assert: {status: 200, body: {contains: admin}}
      - request: {method: POST, path: /logout}
      - request: {path: /profile}
        assert: {status: 401}
```

## Test a listener

A workflow that starts on the events of a [listener](/reference/workflow/input-sources), such as a chat bot, has no route. Give the case an `event:` in place of `request:`. kdeps runs the workflow with this event as the listener does. No account and no token is necessary when the case mocks the steps that call the service.

<div v-pre>

```yaml
evals:
  - name: answers a message
    event:                        # input('message') reads this
      message: {chat: {id: 42}, text: "Hello"}
    mock:
      llm: "Hi there!"
      reply: {ok: true}           # the telegram_post step sends nothing
    assert:
      steps:
        reply:
          with:                   # what the step sends
            body: {chat_id: 42, text: "Hi there!"}

  - name: skips a photo
    event:
      message: {chat: {id: 42}, photo: []}
    assert:
      steps:
        llm: {ran: false}
        reply: {ran: false}
```

</div>

If the workflow has more than one listener, set `listener:` to the id of one. An event for a `schedule` listener gets the fields of a tick (`time` and `schedule.event`), and the fields in `event:` replace them. `event: {}` is one tick.

The run of an event has no HTTP response, so `assert.status` and `assert.headers` are not allowed. `assert.body` looks at the output of the target step.

## Test a workflow with no route

A prompt (`sources: [interactive]`) and an agent that only other agents call have no route. Give the case an `input:` in place of `request:`. kdeps runs the workflow once with these values, and `get('q')` or `input('message')` reads them. A line at the prompt is `message`. For an agent, they are the `params:` of the `agent:` step.

<div v-pre>

```yaml
evals:
  - name: lists the files
    input:
      message: "Which files are here?"
    mock:
      assistant:                      # a chat with loop:
        toolCalls:
          - name: list_files          # a name in loop.tools
            arguments: {path: "."}
        reply: "Here is the list."
    assert:
      body:
        contains: "Here is the list."
```

</div>

As for an event, `assert.status` and `assert.headers` are not allowed, and `assert.body` looks at the output of the target step.

A run that fails fails the case. When the run must fail, `assert.error` has text of the error:

```yaml
evals:
  - name: needs a message
    input: {}
    assert:
      error: "message is required"
```

## Test a component

A [component](/agencies/components) has its own `evals:` in `component.yaml`. The `input:` of a case has the values of `with:`. `mock:`, `fail:` and `assert.steps` name the steps in the component. `assert.body` looks at the output of the component. When that is an `apiResponse`, it looks at the `response:`.

<div v-pre>

```yaml
# components/formatter/component.yaml
apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: formatter
  version: "1.0.0"
interface:
  inputs:
    - {name: name, type: string, required: true}
resources:
  - actionId: formatGreeting
    name: Format greeting
    apiResponse:
      response:
        text: "Hello, {{ input('name') }}!"
evals:
  - name: greets by name
    input: {name: Ada}
    assert:
      body:
        jsonPath:
          - path: $.text
            equals: "Hello, Ada!"
  - name: needs a name
    input: {}
    assert:
      error: name
```

</div>

```bash
kdeps test components/formatter
```

`kdeps test` on the project runs the cases of the workflow, not those of its components.

## Look at the steps

`assert.steps` looks at steps by their `actionId`. It works with `request:`, `event:` and `input:`.

| Field | Passes when |
|---|---|
| `ran` | `true`: the step ran, or its mock answered. `false`: the step was skipped |
| `with` | The component of the step got these `with:` values, after the expressions. For an `agent:` step, they are its `params:`. Other values are not compared. In a loop, one of the calls must match |
| `prompt` | The `prompt:` of the chat step contains this text, after the expressions. The messages under `scenario:` are not compared |

## Test an approval

A step with [`approval:`](/reference/workflow/resources#approval) asks a person. In a case, `approve: true` answers yes (the step runs) and `approve: false` answers no (the run fails). A case without `approve:` that meets an approval fails at once and says so. `assert.approvals` lists the approval names the case asks, in order; `[]` checks that nobody is asked.

<div v-pre>

```yaml
evals:
  - name: JEV is sure, nobody is asked
    request: {method: POST, path: /api/v1/chat, body: {q: "What time is it?"}}
    mock:
      decide: {choice: approve, confidence: 0.97}   # the jev_decide step does not run
      llm: "Noon."
    assert:
      status: 200
      approvals: []

  - name: JEV is unsure, a person approves
    request: {method: POST, path: /api/v1/chat, body: {q: "Delete my account"}}
    mock:
      decide: {choice: ask, confidence: 0.55}
      llm: "Done."
    approve: true
    assert:
      status: 200
      approvals: [answer]
```

</div>

## Assertions

Every field under `assert:` is optional. A case that checks no status, header or body fails on a response with a status of 400 or higher: the run did not complete.

| Field | Passes when |
|---|---|
| `status` | The response status equals the value |
| `error` | The run of an `event:` or an `input:` fails, and the error contains the text. An `apiResponse` with `success: false` is an answer, not a failed run: check it with `body` |
| `steps` | Each step did what its entry says. See [Look at the steps](#look-at-the-steps) |
| `approvals` | The approvals asked, in order, equal the list (`[]`: none) |
| `headers` | Each named header contains the expected substring |
| `body.contains` | The raw body contains the string |
| `body.equals` | The raw body equals the string exactly |
| `body.jsonPath` | Each entry resolves and matches its check |

A `jsonPath` entry needs exactly one of:

| Check | Passes when |
|---|---|
| `equals` | The resolved value equals the value. The value can be a number, a string, `true` or `false`, `null`, a list or a map. A list or a map must be equal in full |
| `contains` | The resolved value contains the string. A list or a map is compared as JSON text, such as `{"id":1}` |
| `matches` | The resolved value, as text, matches the regular expression. For a value that is new in each run: `matches: '^[0-9a-f-]{36}$'` for a `uuid()` |
| `exists` | A `true`/`false` expectation that the path resolves |

The path subset is `$`, `.key`, and `[n]` - for example `$.data.items[0].name`. `kdeps validate` rejects wildcards, filters, and quoted keys.

## Score with judges

A judge scores the response body. Graders run in the process. `judgeModel` reviews a judge with `criteria`. `repeat` runs the case several times and `threshold` is the pass rate the runs need, for answers that vary from run to run.

```yaml
evals:
  - name: answers-politely
    request:
      method: POST
      path: /api/v1/ask
      body:
        q: "Where is my order?"
    judges:
      - name: mentions-order       # graders: no model call
        graders:
          - kind: contains         # exact | contains | not_contains | regex | json | expr
            pattern: order
      - name: polite               # criteria: reviewed by judgeModel
        criteria: "The reply is polite and does not blame the customer."
    judgeModel:
      name: llama3.2:1b            # required when any judge has criteria
      backend: ollama
    repeat: 5                      # run the case 5 times (default 1)
    threshold: 0.8                 # pass when 4 of 5 runs pass (default 1: every run)
```

```text
  PASS  answers-politely (200, 2.1s, 5/5 runs)
  FAIL  answers-politely: passed 3/5 runs, threshold 0.8: judge polite: blames the customer
```

The judges and graders are the ones a chat uses as runtime [guardrails](/workflow/resources/llm). A failed review fails the run.

## Auth

If a case sets no `Authorization` or `X-API-Key` header, kdeps sends it with `KDEPS_API_AUTH_TOKEN` as a bearer token. A case that sets its own credential keeps it. An empty value sends the request without the header, to test that a caller with no token is refused: `headers: {Authorization: ""}` with `assert: {status: 401}`. `kdeps test` applies the same auth middleware as `kdeps run`. It binds no port, so when `KDEPS_API_AUTH_TOKEN` is not set, it makes a random token for that run only. It does not write the token to `config.yaml`. A new project passes `kdeps test` with no token set.

## What runs before the cases

The same setup as `kdeps run`:

1. kdeps renders the [`.j2` files](/workflow/templates#files-with-j2) in the project directory.
2. kdeps validates the workflow against the schema and the test definitions.
3. kdeps prepares `runtime.env` and the Python environment.
4. If a chat resource needs a local LLM backend and none runs, kdeps starts one.

Each case then executes the full DAG through the engine, so a test exercises the real resources, not fixtures.

## Scope

`kdeps test` runs workflow `evals:`. For an agency, it runs the `evals:` of each agent, and the agents can call each other. For the folder of a component, it runs the `evals:` of [the component](#test-a-component).

## See also

- [`kdeps test`](/reference/cli-dev#kdeps-test) - flags and exit behavior
- [Validation and control](/workflow/validation) - per-resource request gates
- [Expressions](/workflow/expressions) - expression syntax used inside resources
