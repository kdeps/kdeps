# Agent resource (delegation)

The `agent:` resource calls a sibling agent's entire workflow within the same [agency](/agencies/) and returns the `response` of that agent's `apiResponse`. It is how one agent delegates a subtask to another specialized agent.

## Where it runs

It runs in a workflow. It is valid only between agents in the same `agency.yaml`. [Agencies](/agencies/) shows how to put agents in a group and how they find each other. `kdeps validate` stops on a `name` that is not in the agency (see [Check an agency](/reference/agencies/#check-an-agency)).

## Basic usage

```yaml
# resources/delegate.yaml
actionId: delegate
name: Ask the Research Agent
agent:
  name: research-agent          # metadata.name in the workflow.yaml of the target agent
  params:
    topic: "{{ get('q') }}"
    depth: deep
```

```yaml
# resources/respond.yaml
actionId: respond
flow:
  requires: [delegate]
apiResponse:
  success: true
  response:
    result: "{{ get('delegate') }}"
```

## Configuration options

| Option | Description |
|---|---|
| `name` | `metadata.name` in the `workflow.yaml` of the target agent (required). The name of its folder does not count. It can be an expression: see [Select the agent at run time](#select-the-agent-at-run-time) |
| `params` | Key-value pairs forwarded to the target agent. The target agent reads them via `get('key')`, same as it would read HTTP request fields |

## Output

The `response` of the target agent's `apiResponse`, with no change and with no `success` or `meta` around it. If the agent ends with `response: {greeting: "Hello"}`, then `get('delegate').greeting` is `Hello`.

### When the agent fails

The step fails when a step of the target agent fails, and when the target agent answers with `success: false`. In the second case, the error has the message and the `statusCode` of that answer. If nothing handles the error, the client of the calling agent gets the same status code.

Use `onError` to go on after a failed agent:

<div v-pre>

```yaml
# resources/stock.yaml
actionId: stock
flow:
  onError:
    action: continue
    fallback:
      left: 0
      reason: "{{ error.message }}"
agent:
  name: stock-agent
```

</div>

`error.statusCode` is the status code, `error.details.agent` is the name of the agent, and `error.details.response` is its full `response:`.

`error.message` starts with the name of the agent and the error code, as in `agent stock-agent: [RESOURCE_FAILED] No such item`. For the text of the agent alone, read it from the response, for example `error.details.response.message` when the `response:` of the agent has a `message` field.

## Select the agent at run time

`name` can be an expression. Use it to let a chat select the agent. `choices` lets the model give only one of the names:

<div v-pre>

```yaml
# resources/classify.yaml
actionId: classify
chat:
  model:
    name: ministral3
  context:
    prompt: "Is this message about billing or about a fault? {{ get('q') }}"
  harness:
    output:
      choices: [billing-agent, support-agent]
---
# resources/route.yaml
actionId: route
flow:
  requires: [classify]
agent:
  name: "{{ get('classify').choice }}"
  params:
    q: "{{ get('q') }}"
```

</div>

The step fails when the result is not the name of an agent. `kdeps validate` cannot check a name that is an expression.

## Agents that call each other

An agent can call an agent that calls it back, for example to ask for a correction. Give one of the steps a condition (`validations.skip`), so that the calls end. kdeps stops a chain of more than 16 calls with an error that shows the agents.

## Parallel calls

`agent:` calls that don't depend on each other run at the same time, each on its own engine. A panel of reviewer agents takes as long as the slowest one:

<div v-pre>

```yaml
# resources/review-scope.yaml - one file per reviewer; all three start together
actionId: reviewScope
name: Scope review
agent:
  name: reviewer-agent
  params:
    focus: scope
    draft: "{{ get('q') }}"
---
# resources/report.yaml - starts once every review is back
actionId: report
name: Report
flow:
  requires: [reviewScope, reviewRisks, reviewClarity]
apiResponse:
  success: true
  response:
    scope: "{{ get('reviewScope') }}"
    risks: "{{ get('reviewRisks') }}"
    clarity: "{{ get('reviewClarity') }}"
```

</div>

[Execution flow](/reference/workflow/execution-flow#independent-resources) tells how many run at the same time, and what runs alone.

## See also

- [Agencies](/agencies/) - multi-agent orchestration, and how to put agents in a bundle and name them
- [Component resource](/agencies/component-resource) - call a reusable resource bundle instead of a full sibling agent
- [Resources overview](/workflow/resources) - all resource types
