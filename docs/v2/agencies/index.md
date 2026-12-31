---
searchWords: agency agencies multi-agent what is an agency
---

# kdeps agencies

An agency is two or more agents in one project. Each agent is a workflow with its own job. One agent gives work to another with an `agent:` step and gets the result back.

```d2
direction: right

A: "calling agent\nagent: name: helper"
B: "target agent\nits own workflow.yaml"

A -> B: params
B -> A: output
```

## When to use one

| The work | Use |
| :--- | :--- |
| One job, some steps | One workflow. Most projects need no agency. |
| The same steps in more than one project | A [component](/agencies/components) |
| Jobs that you test, change or reuse apart | An agency |

## Try it

```bash
kdeps new my-agency --template agency
cd my-agency
kdeps run agency.yaml
```

```text
my-agency/
  agency.yaml                # names the agents
  agents/
    example-agent/           # gets the request, asks helper
      workflow.yaml
    helper/                  # answers
      workflow.yaml
```

To see a complete one at work, install the [code review agency](https://kdeps.io/packages/codeguard-agency). Four agents review the code that you paste in a web page:

```bash
kdeps install codeguard-agency
kdeps run codeguard-agency --dev        # then open http://localhost:16408
```

## How one agent calls another

<div v-pre>

```yaml
# a step in the calling agent
actionId: askHelper
agent:
  name: helper                  # metadata.name in the workflow.yaml of the target
  params:
    q: "{{ get('q') }}"         # the target reads it with get('q')
```

</div>

The target agent runs its full workflow. A later step of the calling agent reads the result with `get('askHelper')`.

## Read next

- [agent resource](/agencies/agent-resource) - the fields of an `agent:` step
- [Delegation](/agencies/delegation) - the two steps that call other work: `agent:` and `component:`
- [Components](/agencies/components) - ready-made steps that you call by name
- [Two-agent agency](/examples/agency) - a complete example
- [kdeps agencies reference](/reference/agencies/) - every key, option and detail
