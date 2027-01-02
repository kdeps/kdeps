---
title: Personal data
description: See where an agent sends personal data, hide it from the model, limit the hosts, and delete what is kept about one person.
---

# Personal data

An agent that answers customers, patients or colleagues handles personal data. This page shows how to see where the data goes, how to send less of it, and how to delete it.

It is not legal advice. It shows what kdeps does, so that you can compare it with your own rules.

## See where the data goes

```bash
kdeps run --plan
```

```text
  Connects to:
    api.openai.com (answer)
    db.example.com (customers)
    kdeps cannot see or limit the connections of code: report
    No list of allowed hosts is set, so a step can connect to any host (deploy.allowedHosts)
```

The list names each host and the steps that use it. `python` and `exec` steps make their own connections, so read their code.

## Keep it on your own computer

A local model sends nothing to another company. A model name with no provider in it (`llama3.2`) runs on your computer. See [Local models](/start/local-models) and [Data sovereignty](/start/data-sovereignty).

To be sure, allow no other host:

```yaml
# workflow.yaml
deploy:
  allowedHosts: []                    # only this computer
```

With a hosted model, name only the hosts that the agent needs, such as `allowedHosts: [api.openai.com]`. A prompt from a stranger can then not make a step send data to another place. See [Allowed hosts](/reference/workflow/configuration#allowed-hosts).

The copies of your files can still leave the computer:

- **A folder that a cloud service copies**, such as iCloud, OneDrive, Google Drive or Dropbox. On many computers, the Desktop and the Documents folder are in one. Keep the project in another folder.
- **A file that the agent made** and that you send by email.

## Hide it from the model

A model seldom needs the real email address or phone number. With `mask: true`, it gets a placeholder such as `[EMAIL_1]`, and kdeps puts the value back in the answer:

<div v-pre>

```yaml
# resources/answer.yaml
chat:
  model:
    name: gpt-4o-mini
    backend: openai
  context:
    prompt: "Answer this customer: {{ get('q') }}"
  guardrails:
    mask:
      words: ["{{ get('name') }}"]    # kdeps does not know which words are names
```

</div>

See [Hide personal data](/reference/resources/llm#hide-personal-data). Use [`mask()`](/reference/expression-functions#mask-text-kind) for a text that goes to a log or a database.

## Know what is kept

kdeps keeps the text of a person only where you ask for it. All of it is on your own computer:

| What | When | Where | How long |
|---|---|---|---|
| Conversations | a chat with `loop.session` ([read them](/workflow/conversations)) | `~/.kdeps/sessions` | until you delete it, or `loop.keep` |
| Values of a visitor | a step that uses `'session'` | `~/.kdeps/http-sessions` | [`session.ttl`](/workflow/sessions), 30 minutes by default |
| Saved values | a step that uses `'saved'` | `~/.kdeps/saved` | until the workflow removes them |
| Details that a person gave | a chat with [`harness.output.collect`](/workflow/collect-details) | the session of the visitor, or `~/.kdeps/saved` with `collect.session` | until all is complete, `session.ttl`, or 7 days |
| Reminders and jobs for later | a step or a chat that uses [`later_add`](/workflow/later) | `~/.kdeps/later` | until the job ran. A failed one: 30 days |
| What failed: the text of each error | `kdeps run` without `--dev` ([`kdeps alerts`](/deploy/alerts)) | `~/.kdeps/alerts` | 7 days after it works again, or `kdeps alerts --clear` |
| Results of a list | a step with [`flow.resume`](/workflow/items#long-lists-that-stop) | `~/.kdeps/items` | until a run completes with no failed item, or the time that `resume` gives |
| Failed lines and webhook runs | [listeners](/workflow/input-sources) | `~/.kdeps/projects` | webhook runs: a day by default. Failed lines: until you delete them |
| Answers of background runs | a route with [`background: true`](/workflow/long-requests) | `~/.kdeps/projects` | a day by default |
| Memory | a chat with `loop.memory` | notes in `~/.kdeps/notes` | until you delete the note |
| Requests and what each step returned | `kdeps run --dev`, for [`kdeps replay`](/workflow/debug#where-the-requests-are) | `~/.kdeps/projects` | 7 days, and 20 for a project. `KDEPS_KEEP_REQUESTS=false` keeps none |
| Answers that a person rated, with the question and the comment | a server with [`feedback: true`](/workflow/feedback#what-kdeps-keeps) | `~/.kdeps/projects` | 90 days, and 1000 for a project |
| Earlier versions of the files of a project, also of a test with the data of a person | `kdeps run --dev`, `kdeps test` and the commands that change a project, for [`kdeps undo`](/workflow/undo#where-the-versions-are) | `~/.kdeps/projects` | the last 100 for a project. `KDEPS_KEEP_VERSIONS=false` keeps none |
| The output of an agent in the background | [`kdeps run --background`](/workflow/background#read-the-output) | `~/.kdeps/projects` | the last run, and the one before it. About 10 MB each |
| Recordings | `--instrument` | `~/.kdeps/instrument` | until you delete them |
| Your own data | `databases:`, and files that steps write | your project | you decide |

The normal log of `kdeps run` has no prompts and no answers. `--debug` prints the start of both, so do not use it in production. With a hosted model, the provider keeps data under its own rules.

## Delete old conversations

`keep` deletes a conversation when nobody wrote in it for that time. kdeps looks when the agent starts, and then each hour:

<div v-pre>

```yaml
# resources/answer.yaml
chat:
  loop:
    tools: none
    session: "{{ info('sessionId') }}"   # one conversation for each visitor
    keep: 30d
```

</div>

## Delete what is kept about one person

When a person asks you to delete their data, look for a text that only that person has:

```text
$ kdeps forget ann@example.com
  chats/shop/customer-42  (2026-12-20)
  logs/friday-test  (2026-12-19)
These files have it too. kdeps forget does not change them, so look at them yourself:
  /home/ann/.kdeps/notes/projects/shop/memory/customer.md
This does not come back. Remove it? [y/N]
```

- It deletes the whole conversation, visitor session, saved value or recording, not only the text.
- `--dry-run` deletes nothing. The list is also an answer to "what do you have about me?".
- A conversation can have a name or a number and no email address. Give all of them: `kdeps forget ann@example.com "Ann Smith" customer-42`.
- The agents can run during the command. Only the values of visitors need a stop: the command says so.
- It does not look in your project folders, in databases of your own, in backups, or at a provider.

To let people do it themselves, give the agent a route. `forgetChat()` deletes the conversation with that `loop.session`, and `clearSession()` deletes the values of the visitor:

<div v-pre>

```yaml
# resources/forget-me.yaml
actionId: forgetMe
name: Forget me
validations:
  methods: [POST]
  routes: [/forget-me]
before:
  - set('deleted', forgetChat(info('sessionId')))   # the same id as loop.session of the chat
  - clearSession()
apiResponse:
  success: true
  response:
    deleted: "{{ get('deleted') }}"
```

</div>

Give `forgetChat` the same value as `loop.session` of the chat. With another value, the route deletes nothing.

The `targetActionId` step gives the answer of every route, so it must take this one too. Otherwise the caller gets a `404`. Add the step to its `requires`, and the route to its `validations.routes` when it has that list:

```yaml
# resources/response.yaml (part)
flow:
  requires: [answer, forgetMe]
validations:
  routes: [/ask, /forget-me]
apiResponse:
  response:
    answer: get('answer')?.message.content
    deleted: get('deleted')
```

Use an id that the person cannot choose, such as `info('sessionId')` or a value from a login. With an id from the request, a person could delete the conversation of somebody else.

## See also

- [Your data on disk](/workflow/data-on-disk) - all that kdeps keeps, and backups
- [Secrets](/workflow/secrets) - keys and passwords
- [Sessions](/workflow/sessions) - values for each visitor
- [Privacy](/privacy) - what kdeps itself collects: nothing
