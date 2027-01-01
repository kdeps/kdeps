---
title: Move a script or a flow to kdeps
description: Run the Python or LangChain script that you have as a step of a kdeps workflow, with no change, and write an n8n or Dify flow again as YAML.
searchWords: migrate migration move convert import existing script code python langchain langgraph crewai n8n dify langflow zapier make flow switch from replace port
---

# Move a script or a flow to kdeps

A script that you have can run as one step of a workflow, with no change. A flow of n8n or Dify must be written again: kdeps does not import it. This page shows both.

| You have | Do this |
| :--- | :--- |
| A Python or shell script | [Run it as a step](#run-your-script-as-a-step) |
| A LangChain, LangGraph or CrewAI program | [Run it as a step, with its packages](#a-script-with-packages), then [replace its parts](#replace-the-parts-of-a-program) if that helps |
| An n8n, Dify or Langflow flow | [Write it again](#write-a-flow-again), node by node |

## Run your script as a step

This script counts the orders of one customer. It reads the name from an environment variable, and prints JSON:

```python
# scripts/report.py
import json
import os

orders = json.load(open("orders.json"))
name = os.environ["CUSTOMER"]
mine = [o for o in orders if o["customer"] == name]
print(json.dumps({"customer": name, "orders": len(mine), "total": sum(o["total"] for o in mine)}))
```

Put `workflow.yaml`, a folder `resources/`, your script and its data in one folder:

```json
[
  {"customer": "Ann", "total": 40},
  {"customer": "Bob", "total": 15},
  {"customer": "Ann", "total": 2}
]
```

Save that as `orders.json`. These three files make an API of the script:

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: order-report
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    routes:
      - path: /report
        methods: [POST]
evals:
  - name: counts the orders of Ann
    request:
      method: POST
      path: /report
      body: {customer: Ann}
    assert:
      status: 200
      body:
        jsonPath:
          - {path: $.data.report.total, equals: 42}
```

```yaml
# resources/report.yaml
actionId: report
validations:
  required: [customer]          # a request without it gets a 400
component:
  name: exec
  with:
    command: python3 scripts/report.py    # on Windows: python scripts/report.py
    env:
      CUSTOMER: "{{ get('customer') }}"   # the script reads it with os.environ
    timeout: 60s                # a hard stop
```

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [report]
apiResponse:
  response:
    report: fromJSON(get('report').stdout)   # what the script printed
```

</div>

Test it, and start it:

```bash
kdeps test
kdeps run --dev
```

```text
  PASS  counts the orders of Ann (200, 26ms)

1 passed, 0 failed
```

The script now has an API with a token, input checks, a time limit and a test. Other things are a few lines more:

- **Start it in another way**: [on a schedule](/workflow/watch#run-on-a-schedule), or [for each new file or message](/workflow/input-sources).
- **Give its result to a model**: add a `chat` step that requires `report`, with <span v-pre>`{{ get('report').stdout }}`</span> in its prompt.
- **Try again when it fails**: [`onError`](/workflow/error-handling).

Pass the data of a request in `env:`, and never inside `command:`. In the command, a caller can send text that runs as code.

## A script with packages

The `python` component installs the packages of a script in an environment of its own. It needs [uv](/reference/troubleshooting#uv-is-not-installed) on the computer. A LangChain script runs like this:

<div v-pre>

```yaml
# resources/chain.yaml
actionId: chain
component:
  name: python
  with:
    scriptFile: scripts/chain.py
    packages: [langchain-core]      # the packages that the script imports
    env:
      Q: "{{ get('q') }}"
    timeout: 5m
```

</div>

If the script prints JSON, a later step reads its keys with `get('chain').KEY`. The model calls that the script makes stay its own: the [usage and cost](/workflow/usage) of kdeps does not count them, and the script needs its own key.

## Replace the parts of a program

You can stop after the first step. If you replace a part, you have less code to keep, and kdeps can test, limit and count it:

| In the program | In kdeps |
| :--- | :--- |
| A prompt and a model call | A [`chat`](/workflow/resources/llm) step |
| Calls one after the other | Steps with [`requires:`](/workflow/execution-flow) |
| `create_agent` with `tools` | A `chat` with [`loop:`](/workflow/agent-loop/) |
| A tool function | A [component](/workflow/components), or [a step as a tool](/workflow/tools) |
| A checkpointer with a `thread_id` | `loop.session` keeps the conversation. kdeps has [nothing that goes on with a run](/reference/reliability#not-covered) after a crash |
| `response_format` | [`harness.output`](/workflow/extract-data) |
| A retriever | [Answer from your own documents](/workflow/answer-from-documents) |
| A Flask or FastAPI route | `deploy.apiServer.routes` |
| A cron job | A [`schedule:`](/workflow/watch#run-on-a-schedule) listener |

## Write a flow again

Each node becomes one step. Draw the flow, or open it next to your editor, and go from the trigger to the end:

| In the flow | In kdeps |
| :--- | :--- |
| Webhook | A route of [`apiServer`](/workflow/configuration), or a [`webhook:`](/workflow/input-sources) listener |
| Schedule | A [`schedule:`](/workflow/watch#run-on-a-schedule) listener |
| HTTP request | [`http_request`](/workflow/resources/http-client) |
| If | [`validations.skip`](/workflow/validation) on the step that does not always run |
| A loop over items | [`flow.items`](/workflow/items) |
| Code | [`python`](/workflow/resources/python) or [`exec`](/workflow/resources/exec) |
| Database | [`sql`](/workflow/resources/sql) |
| LLM or AI agent | A `chat` step, with `loop:` for an agent |
| Slack, Telegram, email, GitHub | [A component](/workflow/components#chat-services), or `http_request` for a service that has none |
| Credentials | [`kdeps secret set`](/workflow/secrets). Type the keys again: an export does not hold them |

For example, this flow gets the open tickets each weekday morning. If there are some, a model summarizes them and a step posts the summary to Slack:

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: open-tickets
  version: "1.0.0"
  targetActionId: post
deploy:
  input:
    listen:
      - id: morning
        schedule:
          at: "8:30"
          days: weekdays
          timezone: Europe/Amsterdam
evals:
  - name: posts the summary when there are tickets
    event: {}                   # one tick of the schedule
    mock:                       # no service and no model is called
      tickets: {data: [{title: "Login fails"}]}
      summary: "One ticket: the login fails."
      post: {ok: true}
    assert:
      steps: {summary: {ran: true}, post: {ran: true}}
  - name: stays quiet with no tickets
    event: {}
    mock:
      tickets: {data: []}
    assert:
      steps: {summary: {ran: false}, post: {ran: false}}
```

```yaml
# resources/tickets.yaml
actionId: tickets
component:
  name: http_request
  with:
    url: https://api.example.com/tickets?state=open   # answers with a JSON list
    failOnError: true
```

```yaml
# resources/summary.yaml
actionId: summary
flow:
  requires: [tickets]
validations:
  skip:
    - len(get('tickets').data) == 0       # the "if" of the flow
chat:
  model:
    name: ministral3
  context:
    prompt: "Summarize these tickets in two sentences: {{ get('tickets').data }}"
```

```yaml
# resources/post.yaml
actionId: post
flow:
  requires: [summary]
validations:
  skip:
    - get('summary') == nil               # no summary: nothing to post
component:
  name: slack_post                        # needs the vault secret slack_token
  with:
    path: chat.postMessage
    body:
      channel: "#support"
      text: "{{ get('summary').message.content }}"
```

</div>

`kdeps test` runs both cases with no Slack and no model. `kdeps run --plan` shows the steps, the next time of the schedule and each host that the flow calls. `kdeps run --tick morning` runs it now.

A coding assistant can write the first version. Export the flow as a file, take the names and the keys out of it, and ask the assistant to make a kdeps workflow that does the same. See [Build an agent with an AI assistant](/workflow/ai-assistant).

Keep the old flow until the new one gave the same results for some days. Turn off the step that sends in one of them, or people get each message two times.

## See also

- [Why kdeps?](/start/why-kdeps) - when another tool is better, and what you can take with you if you leave
- [Find a component](/workflow/components) - the ready-made steps
- [Test a workflow](/workflow/testing) - evals and mocks
- [Put your agent online](/deploy/online) - a server, HTTPS and tokens
