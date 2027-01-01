# kdeps workflow

A workflow is the list of steps that kdeps runs for each event. An event arrives, the steps run in a fixed order, and kdeps returns the result. A project has one workflow.

```text
event -> steps in requires: order -> result
```

## What a workflow has

```text
my-agent/
  workflow.yaml      # the name, how a run starts, the last step
  resources/         # one YAML file for each step
```

- `workflow.yaml` names the project and says how a run starts. Its `targetActionId` names the step that makes the result.
- Each file in `resources/` is one step. kdeps calls a step a resource.
- A step names the steps that it needs with `requires:`. kdeps finds the order.

`kdeps new my-agent` makes these files. The [Quickstart](/workflow/quickstart) explains each one.

## How a run starts

| Start | In `workflow.yaml` | Use it for |
| :--- | :--- | :--- |
| HTTP request | `deploy.apiServer` with `routes:` | An API for a program or a web page |
| Event | `deploy.input.listen` | A chat bot, a webhook, a new file, a news feed |
| One file | `deploy.input.sources: [file]` | A job that reads a file and stops |
| Terminal | `deploy.input.sources: [interactive]` | A prompt where each line is one run |

See [Input sources](/workflow/input-sources).

If no step has `chat:`, kdeps downloads no model and starts no model server, so the API is ready at once. If a step has `chat:`, `kdeps run` downloads and starts each local model before the server is ready.

## Who can reach the server

- **The API routes need the API token.** With no token, and no terminal to make one in, the server does not start.
- **`/health` and the pages of a `webServer` need no token.**
- **The `/_kdeps/*` management routes** use `KDEPS_MANAGEMENT_TOKEN`. Until you set it, they answer `503`.
- **Other machines on the network can reach the server.** With no `hostIp`, it listens on every network interface (`0.0.0.0`). Set `hostIp: "127.0.0.1"` under `apiServer` to keep it on this computer.

See [Security](/reference/security).

## The commands

```bash
kdeps run --dev      # run the project; load it again when you save a file
kdeps validate       # check the files; names the file, the line and the correction
kdeps test           # run the evals; needs no model
kdeps run --plan     # show what a run starts and which hosts it can call
```

## Common tasks

- [Chat bots](/workflow/chat-bots) - answer on Telegram, Slack, Discord or WhatsApp
- [Run on a schedule](/workflow/watch#run-on-a-schedule) - a job each morning, or when something changes
- [More than one route](/workflow/route-restrictions#one-answer-for-each-route) - each route with its own steps and its own answer
- [Store data](/workflow/databases) - a database that stays after a restart
- [Ask a person first](/workflow/approvals) - a step that waits for a yes
- [Secrets and API keys](/workflow/secrets) - also the key of a hosted model
- [Test a workflow](/workflow/testing) - with no model and no API key
- [Usage and cost](/workflow/usage) - tokens and money
- [Your data on disk](/workflow/data-on-disk) - what kdeps keeps, and how to delete it

## Read next

- [Workflow quickstart](/workflow/quickstart) - a chat API with two steps, from the install
- [Resource catalog](/workflow/resources) - the kinds of step
- [Execution flow](/workflow/execution-flow) - how kdeps finds the order
- [workflow.yaml](/workflow/configuration) - the fields of the file
