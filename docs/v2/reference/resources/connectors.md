# Connectors reference

A connector is a kdeps component for one web service. It calls a tool asset whose `http:` block fixes the host, the headers and the auth. A workflow step and the agent loop use the same tool.

```d2
direction: right
step: "component: github_get" {shape: oval}
api: "kdeps API\ntools/github_get"
env: "GITHUB_TOKEN, GH_TOKEN"
vault: "vault secret github_token"
svc: "https://api.github.com/PATH"
out: "JSON body" {shape: oval}
step -> api
env -> api: "1st"
vault -> api: "2nd"
api -> svc
svc -> out
```

## The token

A connector reads its token from the first source that has a value: the environment variables, then the vault secret. Store the token one time:

```bash
kdeps secret set github_token     # project vault when the folder holds workflow.yaml
```

With no token, the call fails and names every source it tried:

```text
github_get: required environment variables are not set: set GITHUB_TOKEN or GH_TOKEN or the vault secret github_token
```

`kdeps validate` and `kdeps run` find this before a call. They print the line to type: `export GITHUB_TOKEN="<value>"   # github_get, or set GH_TOKEN or the vault secret github_token`.

A service that answers `401` did not accept the token. The error names the variable or the vault secret that the token came from:

```text
telegram_post: API error 401: {"ok":false,"description":"Unauthorized"} (the service refused the credentials: check TELEGRAM_BOT_TOKEN)
```

In the agent loop, a connector tool with no token is not offered to the model. When `loop.tools` names it, `kdeps validate` and `kdeps run` stop and say which token is missing.

The `docker-compose.yml` of `kdeps build --to package` and the manifests of `kdeps build --to k8s` pass the token of each connector the workflow calls. See [Docker compose](/reference/deploy/docker#docker-compose) and [Kubernetes](/reference/deploy/kubernetes).

## Connectors

| Component | Method | Token sources | Tool tier | Use it for |
|---|---|---|---|---|
| [`github_read`](/workflow/github) (after 3.51.0) | GET | `GITHUB_TOKEN`, `GH_TOKEN`, vault `github_token`; none for a public repository | T0 (read-only) | one issue or pull request in a short form, with its comments and its diff; a list of the new ones |
| [`github_answer`](/workflow/github) (after 3.51.0) | POST, PATCH, DELETE | `GITHUB_TOKEN`, `GH_TOKEN`, vault `github_token` | T1 (workspace-write) | comments, labels, people, notes on lines, close |
| `github_get` | GET | `GITHUB_TOKEN`, `GH_TOKEN`, vault `github_token` | T0 (read-only) | repositories, issues, pull requests, commits, files, search |
| `github_post` | POST | `GITHUB_TOKEN`, `GH_TOKEN`, vault `github_token` | T1 (workspace-write) | new issues, comments, pull requests, labels |
| `github_patch` | PATCH | same as `github_get` | T1 (workspace-write) | close, reopen and edit issues, pull requests and comments |
| `github_put` | PUT | same as `github_get` | T1 (workspace-write) | write a file, merge a pull request, replace labels |
| `github_delete` | DELETE | same as `github_get` | T2 (ask) | delete a comment, a branch, a label, a file |
| `slack_get` | GET | `SLACK_BOT_TOKEN`, `SLACK_TOKEN`, vault `slack_token` | T0 (read-only) | channels, messages, threads, users |
| `slack_post` | POST | `SLACK_BOT_TOKEN`, `SLACK_TOKEN`, vault `slack_token` | T1 (workspace-write) | send, update and delete messages, reactions |
| `slack_send_file` | POST | same as `slack_post`, with the scope `files:write` | T1 (workspace-write) | send a picture or another file to a channel or thread: see [Chat bots](/workflow/chat-bots#answer-with-a-picture-or-a-file) |
| `notion_get` | GET | `NOTION_TOKEN`, `NOTION_API_KEY`, vault `notion_token` | T0 (read-only) | pages, properties, blocks, users |
| `notion_post` | POST | `NOTION_TOKEN`, `NOTION_API_KEY`, vault `notion_token` | T1 (workspace-write) | search, database queries, new pages |
| `notion_patch` | PATCH | `NOTION_TOKEN`, `NOTION_API_KEY`, vault `notion_token` | T1 (workspace-write) | page properties, new blocks, archive |
| `airtable_get` | GET | `AIRTABLE_TOKEN`, `AIRTABLE_API_KEY`, vault `airtable_token` | T0 (read-only) | records, bases |
| `airtable_post` | POST | `AIRTABLE_TOKEN`, `AIRTABLE_API_KEY`, vault `airtable_token` | T1 (workspace-write) | new records |
| `airtable_patch` | PATCH | `AIRTABLE_TOKEN`, `AIRTABLE_API_KEY`, vault `airtable_token` | T1 (workspace-write) | changed records |
| `airtable_delete` | DELETE | same as `airtable_get` | T2 (ask) | delete a record |
| `stripe_get` | GET | `STRIPE_SECRET_KEY`, `STRIPE_API_KEY`, vault `stripe_secret_key` | T0 (read-only) | customers, payments, invoices, balance |
| `stripe_post` | POST | `STRIPE_SECRET_KEY`, `STRIPE_API_KEY`, vault `stripe_secret_key` | T2 (ask) | customers, payments, refunds, invoices |
| `jira_get` | GET | `JIRA_URL`, `JIRA_EMAIL`, `JIRA_API_TOKEN` (or vault `jira_url`, `jira_email`, `jira_api_token`) | T0 (read-only) | issues, projects, JQL search |
| `jira_post` | POST | same as `jira_get` | T1 (workspace-write) | new issues, comments, transitions |
| `jira_put` | PUT | same as `jira_get` | T1 (workspace-write) | issue fields, assignee |
| `telegram_get` | GET | `TELEGRAM_BOT_TOKEN`, `TELEGRAM_TOKEN`, vault `telegram_bot_token` | T0 (read-only) | getMe, getChat, getFile |
| `telegram_post` | POST | same as `telegram_get` | T1 (workspace-write) | send, edit and delete messages |
| `telegram_file` | GET | same as `telegram_get` | T1 (workspace-write) | save a photo or a file that a user sent: see [Chat bots](/workflow/chat-bots#a-photo-that-a-user-sends) |
| `telegram_send_file` | POST | same as `telegram_get` | T1 (workspace-write) | send a picture or another file to a chat: see [Chat bots](/workflow/chat-bots#answer-with-a-picture-or-a-file) |
| `discord_get` | GET | `DISCORD_BOT_TOKEN`, vault `discord_bot_token` | T0 (read-only) | channels, messages, users |
| `discord_post` | POST | same as `discord_get` | T1 (workspace-write) | send messages and reactions |
| `discord_send_file` | POST | same as `discord_get` | T1 (workspace-write) | send a picture or another file to a channel: see [Chat bots](/workflow/chat-bots#answer-with-a-picture-or-a-file) |
| `whatsapp_post` | POST | `WHATSAPP_ACCESS_TOKEN`, vault `whatsapp_access_token` | T1 (workspace-write) | send messages |
| [`email_read`](/reference/resources/email) | IMAP | `EMAIL_ADDRESS`, `EMAIL_PASSWORD` (or vault `email_address`, `email_password`) | T1 (workspace-write) | read emails, save attachments |
| [`email_send`](/reference/resources/email) | SMTP | same as `email_read` | T2 (ask) | send an email, or save a draft |
| [`email_update`](/reference/resources/email#email-update) (after 3.50.0) | IMAP | same as `email_read` | T1 (workspace-write) | move emails to a folder, mark them as read or flagged |
| `mcp` | MCP `tools/call` | the server's own (`env:` or `headers:`) | T1 (workspace-write) | any tool of an MCP server, local or remote: also the apps of [Zapier MCP](https://zapier.com/mcp) |
| `a2a` | A2A `message/send` | the agent's own (`env:` or `headers:`) | T1 (workspace-write) | any skill of an A2A agent, local or remote |

The tool tier comes from `assets/policy/permission.yaml`. A `T1` tool needs the `workspace-write` permission mode or higher. In the agent loop, a person approves each `T2` call; a run with no one to ask refuses it. A workflow step that names the component runs it without approval, in each mode but `read-only`. In `read-only` mode kdeps refuses the step, unless the component only reads (tier `T0`). To make a step wait for a person, give it [`approval:`](/reference/workflow/resources#approval).

## The path

`path` is the part of the address after the fixed one. The whole address works too, when it is on the same service. kdeps encodes spaces, quotes and `#`, so a search reads as you write it:

```yaml
path: 'search/issues?q=repo:OWNER/REPO is:open label:"needs work"'
```

## All pages of a list

A service gives a long list in pages: GitHub sends 30 issues, and the rest on request. Set `pages` to read more. The output is one list with the items of all pages:

```yaml
component:
  name: github_get
  with:
    path: repos/OWNER/REPO/issues?per_page=100
    pages: 10                          # at most 10 pages, 100 in all; it stops at the last one
```

`github_get`, `slack_get`, `notion_get`, `notion_post`, `airtable_get`, `stripe_get` and `jira_get` (`search/jql`) have it. Without `pages`, kdeps reads one page. The log has a warning when there are more.

For another API, [`http_request` has `pages: true`](/reference/resources/http-client#all-pages-of-a-list): it finds the next page by itself.

## When a call fails

| The service answers | What kdeps does |
|---|---|
| 429 | Tries again, 3 times in all. It waits as long as the service asks, up to 20 seconds |
| 502, 503, 504 | Tries a `GET` again, 3 times in all. A write fails at once: the service may have done it |
| A used-up limit with a longer wait | The step fails, and the error says when to try again: `(the service takes calls again at 15:04:05 UTC, in 30m0s)` |
| Another status of 400 or more | The step fails with the status and the message of the service |

[`onError`](/reference/workflow/error-handling) on the step decides what happens next. `error.statusCode` holds the status.

## GitHub

`path` is the part of the URL after `https://api.github.com/`, with its query string. The host is fixed: `path` cannot send the token to another host.

<div v-pre>

```yaml
# resources/issues.yaml
actionId: issues
name: Open issues
component:
  name: github_get
  with:
    path: "repos/{{ get('repo') }}/issues?state=open&per_page=20"
```

```yaml
# resources/report.yaml
actionId: report
name: Report a bug
component:
  name: github_post
  with:
    path: repos/OWNER/REPO/issues
    body:                              # sent as JSON
      title: "{{ get('title') }}"
      body: "{{ get('details') }}"
      labels: [bug]
```

</div>

<div v-pre>

```yaml
# resources/close.yaml
actionId: close
name: Close the issue
component:
  name: github_patch
  with:
    path: "repos/OWNER/REPO/issues/{{ get('number') }}"
    body: {state: closed}
```

</div>

The output is the parsed JSON that GitHub returns. A status of 400 or higher fails the step with the GitHub error message.

Each request sends `Authorization: Bearer <token>`, `Accept: application/vnd.github+json`, `X-GitHub-Api-Version: 2022-11-28` and `User-Agent: kdeps`.

## Slack

`path` is the Web API method after `https://slack.com/api/`. A `slack_get` path holds the arguments as a query string; `slack_post` sends them as a JSON body. Use a bot token (`xoxb-...`) with the scopes the method needs.

<div v-pre>

```yaml
# resources/history.yaml
actionId: history
name: Last messages
component:
  name: slack_get
  with:
    path: conversations.history?channel=C0123&limit=20
```

```yaml
# resources/notify.yaml
actionId: notify
name: Post the summary
flow:
  requires: [summary]             # the chat that writes the summary
component:
  name: slack_post
  with:
    path: chat.postMessage
    body:                              # sent as JSON
      channel: C0123
      text: "{{ get('summary').message.content }}"
```

</div>

The output is the parsed JSON that Slack returns. Slack answers a refused call with status 200 and `"ok": false`. The step then fails with the reason (`invalid_auth`, `channel_not_found`, `missing_scope`) and, where kdeps knows it, what to do. To go on without the message, set [`onError`](/reference/workflow/error-handling) on the step.

## Notion

`path` is the part of the URL after `https://api.notion.com/v1/`. Use an internal integration token, and share each page or database with the integration in Notion. Each request sends `Notion-Version: 2022-06-28`.

<div v-pre>

```yaml
# resources/tasks.yaml
actionId: tasks
name: Open tasks
component:
  name: notion_post                    # search and database queries are POST in Notion
  with:
    path: databases/DATABASE_ID/query
    body:
      filter: { property: Status, status: { equals: Open } }
```

```yaml
# resources/done.yaml
actionId: done
name: Close the task
component:
  name: notion_patch
  with:
    path: "pages/{{ get('page_id') }}"
    body:
      properties:
        Status: { status: { name: Done } }
```

</div>

The output is the parsed JSON that Notion returns. A status of 400 or higher fails the step with the Notion error message.

## Airtable

`path` is the part of the URL after `https://api.airtable.com/v0/`. Use a personal access token with the scopes and bases the workflow needs.

<div v-pre>

```yaml
# resources/done.yaml
actionId: done
name: Mark the task done
component:
  name: airtable_patch                 # changes only the fields in the body
  with:
    path: "appBASE/Tasks/{{ get('record') }}"
    body:
      fields: { Status: Done }
```

</div>

## Stripe

`path` is the part of the URL after `https://api.stripe.com/v1/`. `stripe_post` sends `body` as form fields, because Stripe does not take JSON: `{"metadata": {"plan": "pro"}}` becomes `metadata[plan]=pro`. Use a restricted key (`rk_...`) or a test key (`sk_test_...`) where you can.

<div v-pre>

```yaml
# resources/customer.yaml
actionId: customer
name: New customer
component:
  name: stripe_post
  with:
    path: customers
    body:
      email: "{{ get('email') }}"
      metadata: { plan: pro }          # sent as metadata[plan]=pro
```

</div>

## Jira

`path` is the part of the URL after `/rest/api/3/` on your Jira Cloud site. The site comes from `JIRA_URL` (`https://YOUR.atlassian.net`), never from `path`. kdeps signs in with Basic auth: your Atlassian email and an API token.

<div v-pre>

```yaml
# resources/bug.yaml
actionId: bug
name: File a bug
component:
  name: jira_post
  with:
    path: issue
    body:
      fields:
        project: { key: APP }
        issuetype: { name: Bug }
        summary: "{{ get('title') }}"
```

</div>

`jira_put` returns an empty output: Jira answers an edit with `204 No Content`.

## Telegram, Discord and WhatsApp

`path` is a Telegram Bot API method (`sendMessage`), the part of the URL after `https://discord.com/api/v10/` (`channels/ID/messages`), or the part after `https://graph.facebook.com/` with its version (`v23.0/PHONE_NUMBER_ID/messages`).

Each service has a limit for one message: 4096 characters on Telegram and WhatsApp, 2000 on Discord. A longer text goes out as more than one message, cut at a paragraph, a line or a space. The output is the reply to the last one.

The [listeners](/reference/workflow/listeners#ready-made-listeners) `telegram_updates`, `discord_gateway` and `whatsapp_webhook` receive the messages these connectors answer.

## MCP

`mcp` calls one tool of an MCP (Model Context Protocol) server as a workflow step. Set `server` to start a local server for the call, or `url` for a remote one (Streamable HTTP).

<div v-pre>

```yaml
# resources/issues.yaml
actionId: issues
name: Search issues
component:
  name: mcp
  with:
    server: npx                                     # kdeps starts it for the call and stops it after
    args: ["-y", "@modelcontextprotocol/server-github"]
    env: {GITHUB_PERSONAL_ACCESS_TOKEN: "{{ secret('github_token') }}"}
    tool: search_issues
    arguments: {q: "{{ input('q') }}"}
# a remote server: url: https://mcp.example.com/mcp, headers: {Authorization: "Bearer {{ secret('mcp_token') }}"}
```

</div>

The output is `{"text": "...", "structured": {...}}`: the tool's text, and its `structuredContent` when the server sends one. Pictures, sounds and files are in `content`, as the server sends them. kdeps connects to servers with and without the `initialize` handshake (MCP 2026-07-28 has none). `operation: list` returns the server's tools with their input schemas. A tool error fails the step. A chat tool with [`mcp:`](/reference/workflow/tools#external-mcp-tools) makes the same call when the model asks for it.

## A2A

`a2a` calls one skill of an A2A agent (protocol 0.3.0) as a workflow step. Set `server` to start a local agent for the call, or `url` for a remote one. The arguments are one data part of `message/send`, so the remote run sees them as its body.

<div v-pre>

```yaml
# resources/triage.yaml
actionId: triage
name: Ask the triage agent
component:
  name: a2a
  with:
    server: kdeps                                  # kdeps starts it for the call and stops it after
    args: ["run", "triage/workflow.yaml", "--a2a"]
    skill: triage
    arguments: {ticket: "{{ input('ticket') }}"}
    message: "{{ input('note') }}"
# a remote agent: url: https://agent.example/a2a, headers: {Authorization: "Bearer {{ secret('a2a_token') }}"}
```

</div>

The output is `{"text": "...", "structured": {...}}`: text parts joined, and the data part when the agent sends one. `operation: list` returns the agent's skills (`id`, `name`, `description`, `tags`). Over HTTP, list reads `/.well-known/agent-card.json` on the same origin. Over stdio, list calls `agent/getCard`. A failed task fails the step. A chat tool with [`a2a:`](/reference/workflow/tools#external-a2a-skills) makes the same call when the model asks for it. The tool's name is the skill name.

## Your own connector

A connector for a service that kdeps does not know is one file in the project, `components/NAME/tool.yaml`. The project carries it to other computers, into packages, images and binaries. `kdeps add` writes the file and a step that calls it:

```bash
kdeps add connector crm           # components/crm/tool.yaml and resources/crm.yaml
kdeps secret set crm_token        # or CRM_TOKEN in the environment or in .env
```

<div v-pre>

```yaml
# components/crm/tool.yaml
version: 1.0.0
description: Read contacts from the CRM   # a model reads this to decide when to call it
parameters:                               # the inputs of the component
  path: {type: string, required: true, description: 'For example contacts?limit=10'}
http:
  method: GET
  url: 'https://api.crm.example/v1/{{apiPath .args.path "https://api.crm.example/v1"}}'
  env:
    TOKEN: [CRM_TOKEN, "secret:crm_token"]   # the first one with a value
  headers:
    Authorization: 'Bearer {{.env.TOKEN}}'
```

</div>

```yaml
# resources/contacts.yaml
actionId: contacts
component:
  name: crm
  with:
    path: contacts?limit=10
```

- [`kdeps add openapi`](/workflow/use-an-api#use-an-openapi-file) writes such a file for each call that you choose from the OpenAPI file of a service.
- The step's output is the answer of the service, parsed when it is JSON.
- `kdeps validate` checks the file: a key that does not exist, a template that reads an input or an `env:` name that is not there, and a token with no value.
- A `chat:` calls it as a tool with `tools: {components: [crm]}`. An agent loop calls it with `loop: {tools: [crm]}`.
- In place of `http:`, the file can have an `exec:`, `python:` or `sql:` block. [Tools of the agent loop](/reference/agent-loop/tools#declared-http-tools) lists every field of each block, such as `body`, `pages` and `error`.
- A folder has a `tool.yaml` or a [`component.yaml`](/agencies/components), not both. Use a `component.yaml` for more than one step.
- `kdeps run --dev` reads the file again when you change it.

### OAuth 2.0

A service with OAuth 2.0 tokens that expire uses `oauth2:` in place of an `Authorization` header. kdeps gets the token from `tokenUrl`, caches it, and gets a new one when it expires or when the API answers `401`.

<div v-pre>

```yaml
# components/service/tool.yaml
version: 1.0.0
description: Read from the service
parameters:
  path: {type: string, required: true, description: The part of the address after the host}
http:
  env:
    ID: [SERVICE_CLIENT_ID, "secret:service_client_id"]
    SECRET: [SERVICE_CLIENT_SECRET, "secret:service_client_secret"]
    REFRESH: [SERVICE_REFRESH_TOKEN, "secret:service_refresh_token", ""]   # optional
  method: GET
  url: 'https://api.service.example/{{.args.path}}'
  oauth2:
    tokenUrl: https://auth.service.example/oauth/token
    clientId: '{{.env.ID}}'
    clientSecret: '{{.env.SECRET}}'
    refreshToken: '{{.env.REFRESH}}'   # empty: client_credentials grant
    scopes: [read]
```

</div>

kdeps keeps the tokens in the process only. When a service rotates the refresh token, kdeps uses the new one until it stops; after a restart it starts again from the refresh token in `env:`.

### A connector in every install of kdeps

A connector that ships with kdeps is two files in the kdeps repository: `assets/tools/NAME.yaml` (the format above) and `assets/components/NAME/component.yaml`, which calls `http://kdeps.api/apis/tools.kdeps.io/v1/tools/NAME/call`. Give the tool a tier in `assets/policy/permission.yaml`: `T0` for reads, `T1` for writes.
