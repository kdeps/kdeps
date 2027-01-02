---
searchWords: test without a model without paying free no cost mock fake answers dry run
---

# Evals: test a workflow

An eval is a test of your workflow. It sends one request and checks the reply. `kdeps test` runs the evals inside the process: it opens no port, and it needs no API token.

```text
evals: in workflow.yaml -> kdeps test -> request -> the workflow -> checks
```

## Write an eval

```yaml
# workflow.yaml
evals:
  - name: rejects an empty question
    request:
      method: POST
      path: /api/v1/chat
      body:
        q: ""
    assert:
      status: 400
```

```bash
kdeps test                      # every eval of the project
kdeps test --run empty          # the evals with "empty" in the name
```

```text
  PASS  rejects an empty question (400, 2ms)

1 passed, 0 failed
```

A project from `kdeps new` has three evals to start from.

## Test with no model

A model is slow, and its text is different each time. `mock:` gives a step a fixed output, so the eval checks the other parts of the workflow.

```yaml
# workflow.yaml
evals:
  - name: answers a question
    request:
      method: POST
      path: /api/v1/chat
      body:
        q: "Hello!"
    mock:
      llm: "Hi there!"             # the step llm answers this; no model starts
    assert:
      status: 200
      body:
        jsonPath:
          - path: $.data.answer
            equals: "Hi there!"
```

You can mock any step: a model call, an HTTP request, a script. A step with no `mock:` runs for real in `kdeps test`: a paid model gets a call that you pay for, and an HTTP request goes out.

To make a test from a request that failed, run `kdeps replay --save NAME`: it writes the request and what the steps before returned. See [Keep the input as a test](/workflow/debug#keep-the-input-as-a-test). To make one from an answer that a person rated as wrong, run [`kdeps feedback ID --save NAME`](/workflow/feedback#turn-a-wrong-answer-into-a-test), in a kdeps release after 3.49.0.

## What you can check

| Check | Passes when |
| :--- | :--- |
| `status: 200` | The reply has this status. |
| `body.contains: "text"` | The body has this text. |
| `body.jsonPath` with `equals` | A field of the JSON reply has this value. |
| `body.jsonPath` with `matches: '^\d{6}$'` | The field looks like this pattern. Use it for a value that is new in each run, such as an id or a random code. |
| `body.jsonPath` with `exists: true` | The field is there. |
| `headers` | A header has this text. |

A path is `$`, then `.key` or `[n]`: `$.data.items[0].name`.

## When to run them

- After each change: `kdeps test` takes seconds.
- In CI: `kdeps export ci` writes the file that runs `kdeps validate` and `kdeps test` on GitHub or GitLab. See [Work in a team](/workflow/teams).

## Read next

- [Evals reference](/reference/workflow/testing) - listeners, uploads, a step that fails, judges, and every check
- [Function calling](/workflow/tools#test-it-with-no-model) - an eval where the model calls a tool
- [Find the better model or prompt](/workflow/compare-models) - the same evals with two models, or before and after your change
- [Answer quality](/workflow/quality) - check the text of a model with judges
