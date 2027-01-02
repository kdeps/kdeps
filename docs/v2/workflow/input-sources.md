---
searchWords: webhook webhooks listener trigger event events api request mcp a2a websocket
---

# Input sources

An input source is how a run of a workflow starts. You set it under `deploy:` in `workflow.yaml`. The steps stay the same when you change the source.

```text
request, event, file or terminal line -> one run
```

## Select a source

| A run starts when | Set in `workflow.yaml` | A step reads |
| :--- | :--- | :--- |
| A program sends an HTTP request | `deploy.apiServer` with `routes:` | `get('q')`: a field of the request |
| A chat message arrives | `listen:` with `listener: telegram_updates` | `input('message')` |
| A time comes | `listen:` with `schedule:` | `input('time')` |
| A step or a chat asked for it, such as a [reminder](/workflow/later) | `listen:` with `later:` | `input('text')`, `input('from')` |
| Something changes: a page, a price, a feed | `listen:` with `poll:` and `watch:` | The item that changed |
| A new file is in a folder | `listen:` with `folder:` | `input('path')` |
| A service sends a [webhook](#a-webhook) | `listen:` with `webhook:` | The fields of the body |
| You give kdeps one file | `sources: [file]` | The text of the file |
| You type a line in the terminal | `sources: [interactive]` | `input('message')` |

## An API

`kdeps new` makes this source. Each route is a URL that starts a run.

```yaml
# workflow.yaml
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 16395
    routes:
      - path: /api/v1/chat
        methods: [POST]
```

## Listeners

A listener starts one run for each event. A workflow can have more than one.

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - listener: telegram_updates           # a chat message; also slack_events, discord_gateway, whatsapp_webhook
      - listener: email_inbox                # a new email (after 3.50.0)
      - listener: google_sheet_rows          # a new row of a Google Sheet (after 3.50.0)
        with: { url: https://docs.google.com/spreadsheets/d/YOUR-SHEET/edit }
      - listener: github_inbox               # a new issue or pull request on GitHub (after 3.51.0)
        with: { of: OWNER/REPO }
      - folder: { path: ~/Scans, match: "*.pdf" }   # each new file
      - id: weekly-scan
        schedule:
          at: "9:00"                         # Mondays at 09:00
          days: monday
```

A listener does not send the answer. A later step sends it with a connector, such as `telegram_post`. See [Chat bots](/workflow/chat-bots).

Try a schedule or a folder listener now, with no wait: `kdeps run --tick weekly-scan`. To start it by hand with a value of your own, such as another week, use `kdeps run . --event '{"week": "2026-12-14"}'`, and read it with `input('week')`. In a run of the schedule, `input('week')` is `null`.

## One file, or the terminal

```yaml
# workflow.yaml
deploy:
  input:
    sources: [file]          # or [interactive]
```

```bash
kdeps run . --file notes.txt     # one run, prints the result, stops
make 2>&1 | kdeps run .          # the same, with the output of a command as the text
kdeps run .                      # with [interactive]: a prompt, one run for each line
```

With `[file]`, a step reads the text with <code v-pre>{{ input('fileContent') }}</code>. The result is JSON on stdout, so a text has quotes around it. `| jq -r .` prints it as plain text.

## Other agents and apps

The same workflow can be a tool for an AI app. MCP (Model Context Protocol) is the standard that apps such as Claude and Cursor use to call tools. A2A (Agent2Agent) is the standard with which one agent calls another. `kdeps run --mcp` serves each POST route as an MCP tool, and `kdeps run --a2a` serves it as an A2A skill. See [Use your agent in Claude and Cursor](/workflow/use-in-apps).

## A webhook

A service such as GitHub, Stripe or a form tool can call your agent when something happens there. This project puts a label on each new issue of a GitHub repository. In a release after 3.51.0, [`github_inbox`](/workflow/github) does that with no webhook and no public address.

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: issues
  version: "1.0.0"
  targetActionId: label
deploy:
  input:
    listen:
      - id: github
        webhook:
          path: /hooks/github                  # on port 16396
          verify:                              # a call without the signature of GitHub gets 401
            secret: [GITHUB_WEBHOOK_SECRET]    # the same secret as in the webhook settings on GitHub
            signature: '{{trimPrefix (index .headers "X-Hub-Signature-256") "sha256="}}'
evals:
  - name: a new issue gets a label
    event: {action: opened, issue: {number: 7, title: Crash, body: It stops}, repository: {full_name: ann/shop}}
    mock:
      sort: {choice: bug}
      label: []
    assert:
      steps:
        label: {with: {path: repos/ann/shop/issues/7/labels, body: {labels: [bug]}}}
```

```yaml
# resources/sort.yaml
actionId: sort
validations:
  skip:
    - input('action') != 'opened'      # GitHub also calls for a closed or changed issue
chat:
  model:
    name: llama3.2
  context:
    prompt: "{{ input('issue').title }}: {{ input('issue').body }}"
  harness:
    output:
      choices: [bug, question, enhancement]
```

```yaml
# resources/label.yaml
actionId: label
flow:
  requires: [sort]
validations:
  skip:
    - get('sort') == nil               # sort did not run, so there is no label
component:
  name: github_post                    # needs GITHUB_TOKEN
  with:
    path: "repos/{{ input('repository').full_name }}/issues/{{ input('issue').number }}/labels"
    body:
      labels: ["{{ get('sort').choice }}"]
```

</div>

The line `signature:` is a template for the headers of the call. Templates of a listener have [their own functions](/reference/workflow/listeners), not the `input()` and `get()` of a step.

`kdeps test` tries it with no model, no token and no call to GitHub. `input('NAME')` reads a field of the JSON that the service sends. The service gets its answer at once, and the run goes on after that.

The service must reach the webhook. On a server, [Put your agent online](/deploy/online#a-webhook) shows the HTTPS address for it. To try it on your own computer, use a tunnel to port 16396. [Listeners](/reference/workflow/listeners) has the signature of other services and every key of `webhook:`.

## Read next

- [Answer emails](/workflow/answer-emails) - an agent for a mailbox
- [Chat bots](/workflow/chat-bots) - a bot for Telegram, Slack, Discord or WhatsApp
- [Watch for changes](/workflow/watch) - start a run only when a page, a price or a service changed
- [Call your agent from a program](/workflow/call-your-agent) - the API from Python, JavaScript and web pages
- [Input sources reference](/reference/workflow/input-sources) - every key, option and detail
