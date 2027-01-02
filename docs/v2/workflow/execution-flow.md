# Execution flow

kdeps finds the order of the steps for you. Each resource names the steps that it needs with `requires:`. kdeps starts at the step that `targetActionId` names, collects each step that it needs, and runs them in that order.

```text
request -> fetch -> summary (requires: fetch) -> response (requires: summary) -> reply
```

## The rules

1. **A step runs after the steps that it requires.** You list only the direct ones. If `response` requires `summary`, and `summary` requires `fetch`, kdeps runs `fetch` first.
2. **A step that the target does not need does not run.** kdeps walks back from `targetActionId` and takes only what it finds.
3. **The order is the same on each run.** The text of a model can change. The steps and their order do not.
4. **Steps that do not need each other can run at the same time.** A maximum of four run together.
5. **A step that fails stops the run,** unless it has [`onError`](/workflow/error-handling).

## Two steps at the same time

```text
          -> reviewScope ->
draft                        report
          -> reviewRisks ->
```

<div v-pre>

```yaml
# resources/report.yaml
actionId: report
flow:
  requires: [reviewScope, reviewRisks]   # starts when the two reviews are done
chat:
  context:
    prompt: "Merge: {{ get('reviewScope') }} {{ get('reviewRisks') }}"
```

</div>

`reviewScope` and `reviewRisks` each require only `draft`, so they run together. A script or a command runs alone by default. Add `flow: {parallel: true}` to a script that does not touch what other steps use.

## Inside one step

```text
skip -> check -> before: -> the action -> after: -> onError if it failed
```

## If the order is wrong

| You see | Cause |
| :--- | :--- |
| `requires 'x', which waits for it` | Two steps require each other. Remove one `requires`. |
| `depends on unknown resource` | A `requires` names an `actionId` that no step has. |
| `get('x') reads the output of step x, but ... does not require it` | A step reads the output of `x`, but `x` does not run first. Add `x` to `requires` of the step that reads it. An editor with [`kdeps lsp`](/reference/editors#quick-fix) adds it for you. |
| `get("x") is empty` in a run | The same cause, found in the run. |
| `get('x') reads a value that set() stores, but each step that stores it can be skipped ...` | No step stores `x` on some requests, and `get('x')` then reads a request field named `x`. Write `get('x', 'memory')`. See [Troubleshooting](/reference/troubleshooting#get-reads-a-value-that-a-skipped-step-stores). |
| A step does not run | The target does not require it, or its `methods`, `routes` or `skip` left it out. |

`kdeps validate` finds the first two before a run as errors, and the third one as a warning:

```text
warning: resources/response.yaml:13:13: get('llm') reads the output of step llm, but response does not require it, so the value can be empty. Add it: flow: {requires: [llm]}
```

The warning does not come for a name that is a request field in `validations`, or a value that `set()` stores.

## Read next

- [Execution flow reference](/reference/workflow/execution-flow) - every rule of the order and of parallel steps
- [Validation and control flow](/workflow/validation) - `skip` and `check`
- [Resources overview](/workflow/resources) - the parts of a step
