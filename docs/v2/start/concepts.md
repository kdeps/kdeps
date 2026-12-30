---
searchWords: concepts terms words agent project workflow resource component what is
---

# Concepts overview

A project is a folder. `workflow.yaml` names the workflow. Each file in `resources/` is one step, and kdeps runs the steps in `requires:` order.

```text
my-agent/
  workflow.yaml      # the name, how a run starts, the last step
  resources/
    llm.yaml         # a step
    response.yaml    # a step that requires llm
```

## One run, from start to end

```text
event -> steps in requires: order -> targetActionId -> result
```

1. An event starts a run: an HTTP request, a chat message, a file, a schedule, or a line in the terminal.
2. kdeps finds the step that `targetActionId` names, and each step that it requires.
3. The steps run in that order. A `check:` that fails stops the run before the model call.
4. Each step reads the request with `get('field')` and the output of an earlier step with `get('actionId')`.
5. The last step makes the result: a JSON reply, a chat message, or a file.

## The parts

| Part | What it is | Read |
| :--- | :--- | :--- |
| Workflow | The steps and their order. It is the one way to run kdeps. | [Workflow](/workflow/) |
| Resource | One step: a model call, an HTTP request, a SQL query, a script. | [Resources](/workflow/resources) |
| Input source | How a run starts: an API, a listener, a file, or a prompt. | [Input sources](/workflow/input-sources) |
| Expression | The code in a field, such as `get('q') != ''`. | [Expressions](/workflow/expressions) |
| Agent loop | A model step with `loop:`. The model calls tools over many rounds. | [Agent loop](/workflow/agent-loop/) |
| Component | A ready-made step that you call by name, such as `http_request` or `sql`. | [Components](/agencies/components) |
| Agency | Two or more agents that give work to each other. | [Agencies](/agencies/) |
| Eval | A test of the workflow. `kdeps test` runs it with no model. | [Evals](/workflow/testing) |

## Read next

- [Execution flow](/workflow/execution-flow) - how kdeps finds the order of the steps
- [Glossary](/reference/glossary) - each term in one sentence
