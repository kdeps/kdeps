---
title: Update an old project
description: Change a project that was made for an older kdeps to the format of the kdeps that you have now.
---

# Update an old project

A project that was made for kdeps v2 or an early v3 does not run on the kdeps of today. The keys of the YAML files have new places. `kdeps validate` and `kdeps run` name each old key:

```text
Error: 2 problems:
  workflow.yaml:10:1: settings is now deploy, session and repl
  resources/answer.yaml:3:1: requires is now flow.requires
This is the format of an older kdeps. To change the files to the format of this one: kdeps validate --fix
```

## Change the files

1. Commit the project to git, so that you can see what changes. If a file is not committed, kdeps keeps its old text next to it, in `NAME.bak`.
2. Look at the changes. This command writes nothing:

   ```bash
   kdeps validate --fix --dry-run
   ```

3. Make the changes. kdeps then validates the project:

   ```bash
   kdeps validate --fix
   ```

4. Change what is left. `change this by hand` marks each place that kdeps cannot decide. See [By hand](#by-hand).
5. Run your tests, and start the project: `kdeps test`, then `kdeps run --dev`.

`kdeps validate --fix` also corrects [typing mistakes and a missing `requires:`](/reference/cli-dev#let-kdeps-correct-a-mistake) (after 3.50.0). It moves lines. Your comments, blank lines and texts stay as they are. It changes every YAML file of the project, also those of `agents/` and `components/`. To change one file, name it: `kdeps validate --fix resources/llm.yaml`. For a repository with several projects, name the folder above them.

## What changes

<div v-pre>

| Old | New |
|---|---|
| `settings:` | `deploy:`, and `session:` and `repl:` at the top of the file |
| `settings.agentSettings` | `deploy.runtime` |
| `deploy.runtime.replicas` | `deploy.scale.min` and `deploy.scale.max` |
| `repl.executionType: stdin` | `deploy.input.sources: [interactive]` |
| `tests:` | `evals:` |
| `requires`, `items`, `loop`, `onError` of a step | the same keys under `flow:` |
| `restrictToRoutes`, `restrictToHttpMethods`, `allowedHeaders`, `allowedParams`, `skipCondition`, `preflightCheck` | `routes`, `methods`, `headers`, `params`, `skip`, `check` and `error` under `validations:` |
| `chat.model: NAME`, `chat.prompt`, `chat.jsonResponse` and the other keys of a chat | in [groups](/reference/resources/llm#key-groups): `chat.model.name`, `chat.context.prompt`, `chat.harness.output.json` |
| `chat.system` | a message with `role: system` in `chat.context.scenario` |
| `exec:`, `python:`, `httpClient:`, `sql:`, `git:`, `file:`, `embedding:`, `searchLocal:` as a step | `component: {name: exec, with: {...}}`; `httpClient` is `http_request`, `searchLocal` is `search_local` |
| the components `scraper` and `searchWeb` | `web_scraper` and `web_search` |
| `run:` around the keys of a step | the keys in the step itself |

</div>

## By hand

| Old | What to do |
|---|---|
| `input.sources: [bot]`, `input.bot`, `botReply:` | Use a listener, and a step that sends the answer. See [Chat bots](/workflow/chat-bots). |
| `settings.sqlConnections` | Put the connection in `~/.kdeps/config.yaml` under `sql_connections:`. For a SQLite file, use [`databases:`](/workflow/databases). |
| `settings.webApp` | Put the page in a folder, and serve it with [`deploy.webServer`](/deploy/webserver). |
| `email:` | Use the components `email_send` and `email_read`. See [Email](/workflow/resources/email). |
| `telephony:` | kdeps has no such step. Call the API of your provider with `http_request`. |
| `chat.apiKey`, `chat.baseURL` | Set the provider under `llm:` in `~/.kdeps/config.yaml`. |
| A file with `{% if %}` lines | kdeps lists the changes of the file, and does not make them. |
| Both forms in one file, such as `requires:` and `flow.requires` | Keep one of them. |

## A package of an old project

`kdeps validate --fix` does not change a `.kdeps` file. Change the project, then pack it again with `kdeps build --to package`. If you have only the package, unpack it first:

```bash
mkdir my-agent
tar xzf my-agent-1.0.0.kdeps -C my-agent
```

## Old commands and settings

If you use an old command, kdeps names the new one.

| Old | New |
|---|---|
| `kdeps registry install`, `search`, `list`, ... | `kdeps install`, `kdeps search`, `kdeps list`, ... |
| `kdeps submit` | `kdeps publish OWNER/REPO@TAG` |
| `kdeps chat`, `kdeps serve`, and `kdeps` with `--model` or `--system` | A project: `kdeps new my-agent --template assistant`, then `kdeps run` |
| `kdeps konfig export` | `kdeps backup` |
| `bot_connections` in `~/.kdeps/config.yaml` | `kdeps secret set telegram_bot_token`. See [Chat bots](/workflow/chat-bots). |
| `smtp_connections` and `imap_connections` | `kdeps secret set email_password`. See [Email](/workflow/resources/email). |

`kdeps doctor` lists the old settings in `config.yaml`.

## A project of kdeps v1

A project with a `workflow.pkl` file is for kdeps v0 or v1. This kdeps does not read `.pkl` files. Make a new project with `kdeps new`, and copy your prompts and scripts into it.

## See also

- [Upgrade notes](/reference/upgrade-notes) - what changed in each release for a project that already runs
- [Stability and deprecation policy](/reference/stability) - what can change in a release
- [Install, update and remove kdeps](/start/installation)
- [Testing](/workflow/testing)
