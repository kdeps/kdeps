# Execution flow reference

This page lists every field and option. The [overview](/workflow/execution-flow) shows what it does and a first example.


How kdeps resolves, orders, and runs resources in a workflow. `kdeps run` runs that DAG directly.

## Overview

When you run `kdeps run workflow.yaml` or call `POST /api/v1/run`, the engine:

1. Parses the workflow and builds a dependency graph from [`requires`](/reference/glossary#requires) fields
2. Detects cycles (fails fast if any exist)
3. Finds the [`targetActionId`](/reference/glossary#targetactionid) resource and walks its transitive dependencies
4. Topologically sorts resources so dependencies run before dependents. The order is the same on each run. kdeps uses the `requires` of a resource in the order that the resource lists them
5. Executes resources in that order, running independent resources in parallel (see [Independent resources](#independent-resources))

## Execution order

```d2
direction: down

A: Request at targetActionId {shape: oval}
B: "1. Build dependency graph\neach resource = node; requires = edges\nfails fast on cycles"
C: "2. Walk transitive deps\nbackward from targetActionId\ncollect only needed nodes"
D: "3. Topological sort\ndeps always run before dependents\nindependent resources run in parallel"
E: "4. Execute each resource\na. skip - any true? skip silently\nb. check - all true? proceed, else fail\nc. before: block\nd. main action (chat, sql, http...)\ne. after: block\nf. onError handler"
F: "5. Terminal resource\napiResponse: formats output"
G: JSON response returned {shape: oval}

A -> B -> C -> D -> E -> F -> G
```

## Dependency graph

### How requires works

<div v-pre>

```yaml
# workflow.yaml (conceptual)
metadata:
  targetActionId: respond            # engine walks backward from here

resources:
  - actionId: fetchData
    component:
      name: http_request
      with:
        url: https://api.example.com/data

  - actionId: analyzeData
    flow:
      requires: [fetchData]            # runs only after fetchData succeeds
    chat:
      context:
        prompt: "Analyze: {{ get('fetchData').body }}"

  - actionId: respond
    flow:
      requires: [analyzeData]          # runs only after analyzeData succeeds
    apiResponse:
      response: "{{ get('analyzeData').message.content }}"
```

</div>

Execution order: `fetchData` -> `analyzeData` -> `respond`

### Transitive dependencies

The engine resolves the full transitive closure. If A requires B, and B requires C, then C runs before both:

<div v-pre>

```yaml
# workflow.yaml (the steps of its resources: list; in resources/ each step is a file of its own)
- actionId: C
  component:
    name: exec
    with:
      command: echo "first"

- actionId: B
  flow: {requires: [C]}
  chat:
    context:
      prompt: "Build on: {{ get('C').stdout }}"

- actionId: A
  flow: {requires: [B]}
  apiResponse:
    response: "{{ get('B').message.content }}"
```

</div>

Execution order: `C` -> `B` -> `A`

### Independent resources

Resources that do not depend on each other run in parallel, a maximum of 4 at the same time. A resource starts only after its `requires` finish:

<div v-pre>

```yaml
# workflow.yaml (the steps of its resources: list; in resources/ each step is a file of its own)
- actionId: draft
  chat:
    context:
      prompt: "{{ get('q') }}"

- actionId: reviewScope                      # requires draft only: runs beside reviewRisks
  flow: {requires: [draft]}
  chat:
    context:
      prompt: "Review the scope: {{ get('draft').message.content }}"

- actionId: reviewRisks
  flow: {requires: [draft]}
  chat:
    context:
      prompt: "Review the risks: {{ get('draft').message.content }}"

- actionId: report
  flow: {requires: [reviewScope, reviewRisks]}       # starts when both reviews finish
  chat:
    context:
      prompt: "Merge: {{ get('reviewScope').message.content }} {{ get('reviewRisks').message.content }}"
```

</div>

`reviewScope` and `reviewRisks` run at the same time. `report` waits for both.

The engine also orders resources that share a key without `requires`:

| In a resource's YAML | Effect |
|---|---|
| `get('k')` after another resource's `set('k')` | waits for the writer |
| `set('k')` after another resource's `get('k')` or `set('k')` | keeps their order |
| `get('id')` of another resource | waits for that resource |

A `component:` call runs beside others when the call only reads and the component has no `teardown:`. These calls only read:

- a component that is read-only in the [permission policy](/reference/agent-loop/tools#permission-modes) (`web_search`, `read_file`, `web_scraper`, ...)
- an `http_request` with the method `GET` or `HEAD` (or no `method`), and with no `data`, `files` or `saveTo`

Each call gets its own inputs and outputs. As a result, three `web_search` calls with different queries run at the same time. Other components (`write_file`, `bash_exec`, ...) and other `http_request` calls run alone.

A resource whose effects the YAML can't show also runs alone, in its usual place: `exec:`, `python:`, `items:`, `loop:`, `apiResponse:`, `chat` with `tools`, header or param `validations`, a computed key (`get(name)`), `'item'`/`'loop'` storage, `session()`, `clearSession()`, `renewSession()`, `forgetChat()`, `usage()` and `memory_*` calls.

A resource of another route does nothing in the request, so it never holds other resources back.

When one resource fails, kdeps stops the resources that run beside it and sends the error.

#### Let a resource run beside others

You know more than the YAML shows. When a script or a command does not touch what other resources use, add `flow.parallel`:

<div v-pre>

```yaml
# workflow.yaml (the steps of its resources: list; in resources/ each step is a file of its own)
- actionId: resize
  flow: {parallel: true}
  component:
    name: python
    with: {scriptFile: resize.py}

- actionId: convert
  flow: {parallel: true}                     # runs beside resize
  component:
    name: exec
    with: {command: "ffmpeg -i in.mov out.mp4"}
```

</div>

Both resources need the key: a resource without it still runs alone. The resource waits for its `requires`, and for each key and output that its YAML names. For a resource with `items:`, the key also runs the [items at the same time](/workflow/items#items-at-the-same-time).

#### How many run at once

One cap covers workflow resources, subagents, judges, and loop tool calls. It is the `parallel` event:

```yaml
# ~/.kdeps/events/parallel.yaml
name: parallel
items: 4          # tasks that run at once, in each batch
run: cap
disabled: false   # true runs everything one at a time
```

## Cycle detection

The engine detects cycles during graph construction and fails fast with `ErrCodeDependencyCycle`:

```yaml
# This creates a cycle and will fail:
- actionId: A
  flow: {requires: [B]}

- actionId: B
  flow: {requires: [A]}    # cycle: A -> B -> A
```

## Skip vs check

Both run before the main action, but they behave differently:

| What you compare | skip | check |
|---|---|---|
| Logic | ANY expression true triggers skip | ALL expressions must be true |
| On failure | Resource skipped silently, workflow continues | Workflow stops, error returned |
| Error code | N/A | Configurable via `validations.error.code` |
| Use case | Conditional execution, optional resources | Input validation, preconditions |

### Skip example

```yaml
# workflow.yaml (the steps of its resources: list; in resources/ each step is a file of its own)
validations:
  skip:
    - get('q') == ''          # if query is empty, skip this resource
```

### Check example

```yaml
# workflow.yaml (the steps of its resources: list; in resources/ each step is a file of its own)
validations:
  check:
    - get('apiKey') != nil    # must have API key
    - len(get('q')) <= 500    # query must be under 500 chars
  error:
    code: 400
    message: Missing API key or query too long
```

## Loop execution

When a resource has a [`loop`](/reference/glossary#loop) config, the engine runs the full resource cycle (before -> action -> after) repeatedly:

```d2
direction: down

A: loop starts {shape: oval}
B: "loop.condition is true?" {shape: diamond}
C: "before: block"
E: main action
F: "after: block"
H: "loop.every set?" {shape: diamond}
I: sleep(every)
J: "iteration >= maxIterations?" {shape: diamond}
G: loop ends {shape: oval}

A -> B
B -> C: yes
B -> G: no
C -> E -> F -> H
H -> I: yes
H -> J: no
I -> J
J -> G: yes, safety cap
J -> B: no
```

See [Loop](/workflow/loop) for full details.

## See also

- [Workflow](/workflow/) - the YAML pipeline
- [Agent loop](/workflow/agent-loop/) - the model calls tools
- [Validation & control flow](/workflow/validation) - skip, check, and error handling
- [Loop](/workflow/loop) - a loop that repeats when a condition is true
