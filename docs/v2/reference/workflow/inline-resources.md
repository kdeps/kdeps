# Inline resources reference

This page lists every field and option. The [overview](/workflow/inline-resources) shows what it does and a first example.

An inline resource is an action, such as an HTTP request or a shell command, that you write in the `before:` or `after:` list of a step. It runs as a part of that step, so it needs no file of its own.

## Find it on this page

| You want to | Go to |
|---|---|
| See the shape of a step with inline actions | [Basic syntax](#basic-syntax) |
| Know which actions can be inline | [Supported actions](#supported-actions) |
| Know the order in which the lines run | [Execution order](#execution-order) |
| Use the result of an inline action | [Read the result](#read-the-result) |
| Copy an example for a common task | [Common use cases](#common-use-cases) |
| Know what occurs when an inline action fails | [When an inline action fails](#when-an-inline-action-fails) |
| Select between an inline action and a step of its own | [Inline or a step of its own](#inline-or-a-step-of-its-own) |

## Basic syntax

<div v-pre>

```yaml
# resources/example.yaml
actionId: example
name: Example Resource

# Lines that run BEFORE the main action
before:
  - component:                     # an HTTP request: the http_request component
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/config"
  - component:                     # a shell command: the exec component
      name: exec
      with:
        command: "echo 'Preparing environment...'"

# The main action
chat:
  context:
    prompt: "Process this data: {{ get('data') }}"

# Lines that run AFTER the main action
after:
  - component:
      name: sql
      with:
        connectionName: main   # sql_connections.main in ~/.kdeps/config.yaml
        query: "INSERT INTO logs (message) VALUES (?)"
        params: ["{{ get('data') }}"]
  - component:
      name: python
      with:
        script: "print('Post-processing complete')"
```

</div>

A line of `before:` or `after:` is an inline action (a mapping, as above) or an [expression](/reference/expr-blocks) (a text, such as `set('x', 1)`). You can mix the two in one list.

## Supported actions

An inline action can be a `component`, a `chat`, an `agent` or an `apiResponse`. Most inline actions are components:

| Action | Component |
|---|---|
| HTTP request | `http_request` |
| shell command | `exec` |
| Python script | `python` |
| SQL query | `sql` |
| embedding | `embedding` |
| document loading | `load_document` |
| vector store | `vector_store` |

The keys `exec:`, `python:`, `embedding:`, `httpClient:`, `loader:` and `vectorStore:` are from an older kdeps. `kdeps validate` rejects them and tells you the component to call.

An inline action has the same keys as the same action in a step of its own. For the keys of a component, see its page under [Resources](/workflow/resources). An inline `chat` uses `context.prompt`, as a main `chat` does:

<div v-pre>

```yaml
# resources/example.yaml
before:
  - chat:
      context:
        prompt: "Give one word for the topic of: {{ get('q') }}"
chat:
  context:
    prompt: "Write about {{ get('_output').message.content }}"
```

</div>

## Execution order

The lines of `before:` run in the order that you write them. Then the main action runs. Then the lines of `after:` run in their order. Expressions and inline actions run in the same sequence.

```d2
direction: down

A: "before: lines\nin the order of the list"
B: "main action\nchat, component, ..."
C: "after: lines\nin the order of the list"

A -> B -> C
```

If the step has only `apiResponse` as its main action, kdeps makes the response one time, after all `before:` lines. The caller gets one response. The `after:` lines still run.

## Read the result

`get('_output')` is the result of the action that ran just before, in the same step:

| Where | What it returns |
|---|---|
| the main action, or a later `before:` line | the result of the last `before:` action |
| the first `after:` line | the result of the main action |
| a later `after:` line | the result of the `after:` action before it, if there is one |

The result has the same shape as the output of that action in a step of its own. For example, `http_request` gives `statusCode`, `headers`, `body` and `data` (the body as a value, when it is JSON), and `exec` gives `stdout`, `stderr` and `exitCode`.

To keep the results of more than one action, store each one in the next line:

```yaml
# resources/example.yaml
before:
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/config"
  - set('config', get('_output').data)
  - component:
      name: exec
      with:
        command: "date +%F"
  - set('today', get('_output').stdout)
chat:
  context:
    prompt: "Today is {{ get('today') }}. The configuration is {{ get('config') }}."
```

## Common use cases

### 1. Get more data before the main action

<div v-pre>

```yaml
# resources/example.yaml
before:
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/user/{{ input('user_id') }}"
        timeout: 5s

chat:
  context:
    prompt: "Analyze user: {{ get('_output').data }}"
```

</div>

### 2. Write a log record

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{ get('prompt') }}"

after:
  - component:
      name: sql
      with:
        connectionName: logs_db   # sql_connections.logs_db in ~/.kdeps/config.yaml
        query: "INSERT INTO audit_log (action, timestamp) VALUES (?, ?)"
        params: ["chat_completion", "{{ now() }}"]
```

</div>

### 3. Send a notification after the main action

<div v-pre>

```yaml
# resources/example.yaml
component:
  name: python
  with:
    scriptFile: "process_data.py"   # a file in the project folder

after:
  - component:
      name: http_request
      with:
        method: POST
        url: "https://api.example.com/notify"
        data:
          status: "completed"
          timestamp: "{{ now() }}"
```

</div>

### 4. Prepare files, and remove them after

```yaml
# resources/example.yaml
before:
  - component:
      name: exec
      with:
        command: "mkdir -p /tmp/workspace && cp config.json /tmp/workspace/"

component:
  name: python
  with:
    scriptFile: "process_with_config.py"

after:
  - component:
      name: exec
      with:
        command: "rm -rf /tmp/workspace"
```

The `after:` lines do not run when the main action fails. Do not use them for a cleanup that must always occur.

### 5. Save the answer for later

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{ get('query') }}"

after:
  - component:
      name: sql
      with:
        connectionName: cache_db   # sql_connections.cache_db in ~/.kdeps/config.yaml
        query: "INSERT INTO response_cache (query, response) VALUES (?, ?)"
        params: ["{{ get('query') }}", "{{ get('_output').message.content }}"]
```

</div>

### 6. One time for each item

Inline actions run for each item of [`items:`](/workflow/items), with the main action:

<div v-pre>

```yaml
# resources/example.yaml
flow:
  items:
    - item1
    - item2

before:
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/prepare/{{ get('current') }}"

chat:
  context:
    prompt: "Process {{ get('current') }}"

after:
  - component:
      name: sql
      with:
        connectionName: main
        query: "INSERT INTO results VALUES (?)"
        params: ["{{ get('current') }}"]
```

</div>

## A step with no main action

A step can have only `before:` and `after:` lines. Use it to run some actions in sequence:

```yaml
# resources/example.yaml
before:
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/data"
  - set('data', get('_output').data)

after:
  - component:
      name: sql
      with:
        connectionName: main   # sql_connections.main in ~/.kdeps/config.yaml
        query: "INSERT INTO cache (payload) VALUES (?)"
        params: ["{{ json(get('data')) }}"]
```

The output of such a step is `{"status": "expressions_executed"}`. Store the values that a later step needs with `set()`.

## When an inline action fails

- The step stops at that line. The lines after it do not run.
- If the failure is in `before:`, the main action does not run.
- The step fails, and with no `onError` the workflow stops.

The [`onError`](/workflow/error-handling) of the step applies to its inline actions too:

<div v-pre>

```yaml
# resources/example.yaml
before:
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/config"

chat:
  context:
    prompt: "{{ get('prompt') }}"

flow:
  onError:
    action: continue
    fallback:
      error: true
      message: "Processing failed"
```

</div>

Here, when the request fails, the chat does not run and the output of the step is the fallback.

## Inline or a step of its own

| Use | When |
|---|---|
| an inline action | the action is a small part of one step: get a value for it, write a log, send a notification |
| a step of its own | another step needs the result, the action needs its own `validations`, `onError` or `items`, or the list becomes long |

An inline action has no `actionId`, so no other step can read its result with `get('id')`. A step of its own also shows by name in the log and in [evals](/workflow/testing).

## See also

- [Expression blocks](/reference/expr-blocks) - Using `before` and `after`
- [Error handling](/workflow/error-handling) - Handling errors in resources
- [Items](/workflow/items) - Iterating over collections
- [Examples](https://github.com/kdeps/kdeps/tree/main/examples/inline-resources) - Complete example with inline resources
