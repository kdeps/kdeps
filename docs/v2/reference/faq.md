---
searchWords: free cost price payment no api key account
---

# Frequently asked questions

Common questions about kdeps installation, usage, and architecture.

## First questions

| Question | Answer |
| :--- | :--- |
| Do I need an account or an API key? | No. A local model needs none. A cloud model needs the key of its provider. |
| Do I need a GPU? | No. The local models run on a CPU. A larger model is faster with a GPU. |
| Do I need Docker? | No. You need Docker only to build a container image. |
| Does it need the internet? | Only to download kdeps and a model one time. After that, a local model runs offline. |
| Which model do I start with? | PyBot for the first test, then `llama3.2` (1.1 GB), `ministral3` (3.2 GB, better answers) or `qwen3.5:4b` (3.9 GB, for tool calls). See [Local models](/start/local-models). |
| Where do I start? | The [Quickstart](/workflow/quickstart): a working agent in about five minutes. |
| Something does not work. What now? | Run `kdeps doctor` and `kdeps validate`, then see [Troubleshooting](/reference/troubleshooting). |

## Is kdeps free?

Yes. kdeps is open source under the Apache 2.0 license. The CLI, engine, and all resources are free to use.

## What runs a workflow?

`kdeps` runs `./workflow.yaml`. Requests come from an HTTP API, a bot, a file, or an interactive prompt. Resources run in the order that [`requires`](/reference/glossary#requires) sets.

The project that you run is an agent. When a `chat` step has `loop:`, the model calls tools over many rounds inside that one step. That is the [agent loop](/workflow/agent-loop/).

## Do I need to know go to use kdeps?

No. You write workflows in YAML. The only code is optional inline Python or shell in `python`/`exec` resources.

## What LLM providers are supported?

Any provider compatible with the OpenAI API format. This includes:
- PyBot (local, the model of a chat with no `model:` - a rule-based chatbot in plain Python, no weights)
- llamafile (local - models run as self-contained binaries, no server install)
- Ollama (local, opt-in)
- OpenAI
- Anthropic
- Groq, Google, Mistral, and more: [LLM backends](/workflow/resources/llm-backends) has the full list
- Any custom endpoint that speaks the OpenAI chat completions protocol

`kdeps model NAME` sets the model of a project. `~/.kdeps/config.yaml` sets the backend and the keys. See [LLM backends](/workflow/resources/llm-backends).

## Can I run kdeps without an LLM?

Yes. Resources like `agent` and `apiResponse` (and the `http_request`, `python`, `exec`, `sql`, `git`, and `file` components) do not require an LLM. You can build pure data pipelines with no AI at all.

## How is this different from writing a Python script?

kdeps separates orchestration (the DAG, dependencies, error handling) from implementation (the actual LLM calls, HTTP requests, SQL queries). The orchestration layer handles:
- Dependency resolution and execution order
- Concurrent execution of [independent resources](/reference/workflow/execution-flow#independent-resources)
- Error propagation and retry
- Session and memory management
- Input validation

Without kdeps, you must write all of that yourself in a script. kdeps gives it to you from a YAML file.

## How is this different from LangChain?

LangChain is a Python/JS library. kdeps is a standalone binary configured in YAML.

- LangChain: you write code that calls library functions
- kdeps: you write YAML that the engine executes

kdeps has no code dependency - install the binary, write a YAML file, and run.

## Can I call one workflow from another?

Yes, with [agencies](/reference/glossary#agency). Use the `agent:` action type to call another agent's full pipeline. The caller passes `params:`. The callee reads them with `get('key')` and returns its `apiResponse.response`.

## Can I deploy kdeps as an API server?

Yes. `kdeps run` in the project folder starts the HTTP API. The [Quickstart](/workflow/quickstart) makes one, and [Security](/reference/security) shows how callers give the token.

For production, see [Deploy](/deploy/): one server with systemd, Docker, Kubernetes or one binary. [Look after a running agent](/deploy/operate) shows the health check, the log and the limits.

## How do I handle secrets and API keys?

Keep them in the vault. `kdeps secret set NAME` stores a value in the encrypted file `secrets.age`, and a workflow reads it with `secret('NAME')`:

<div v-pre>

```yaml
# resources/example.yaml
component:
  name: http_request
  with:
    url: https://api.example.com
    headers:
      Authorization: "Bearer {{ secret('api_key') }}"
```

</div>

On a server, set `KDEPS_VAULT_PASSWORD`, or give one secret as `KDEPS_SECRET_API_KEY`. An environment variable that is not a secret is `env('NAME')`. Never write a secret in a workflow YAML file. See [Secrets](/workflow/secrets).

## What is the maximum workflow size?

There is no hard limit. The engine builds an in-memory dependency graph - workflows with thousands of resources use more memory, but they operate correctly. The practical limit is readability of the YAML.

## Can I use kdeps in CI/CD pipelines?

Yes. `kdeps export ci` writes the file that checks and tests a project on GitHub or GitLab: see [Work on an agent in a team](/workflow/teams). To use an agent as a step of a pipeline, `kdeps run` does one-shot runs. Send input through stdin, give data with environment variables, and capture stdout. Use the `file` input source to read one input from stdin or a file.

## How do I limit what an agent can do?

By default, the tools of a model and the steps of a workflow can do everything. Set a permission mode to limit them:

```bash
KDEPS_PERMISSION_MODE=read-only kdeps run --dev
```

With `read-only`, a call that changes something is refused. This is true for a tool call of a model and for a step that you wrote: a step on `exec`, `file`, `sql`, `http_request` or a component that sends something does not run. `workspace-write` also lets the agent write files and run commands in the project. To keep the mode for one project, put the line in its `.env` file. When the mode refuses a call, the agent can ask you to approve that one call.

A mode refuses a step or lets it run. It does not ask about a step: in `workspace-write`, `ask` and the default mode, a step such as `email_send` runs with no question. Only the tool calls of a model ask. To make a step wait for a person, give it [`approval:`](/reference/workflow/resources#approval):

```yaml
# resources/deploy.yaml
actionId: deploy
approval:
  name: deploy-prod
  message: "Deploy to production?"
  timeout: 15m
component:
  name: exec
  with:
    command: ./deploy.sh
```

`kdeps run` prints a line when the step starts to wait. A person runs `kdeps approve` to see what waits, and `kdeps approve ID` or `kdeps reject ID` to answer. kdeps can also send the question by email. With no answer in the `timeout`, the run fails.

An approval does not go around the mode. In `read-only`, the step above waits for its approval and is then refused, because `exec` changes something. For an agent that only reads, but has one such step, use `workspace-write` and put `approval:` on each step that changes something.

See [Limit what the tools can do](/workflow/agent-loop/tools#limit-what-the-tools-can-do), [Approval tokens](/workflow/agent-loop/approvals) (a model asks for one exception to the mode) and [Safety](/reference/safety). The policy file of [Permission modes](/reference/agent-loop/tools#permission-modes) sets which mode each kind of tool needs. It does not name which agents can run a workflow: kdeps has no file for that.

## Does kdeps support streaming?

Yes. Set `model.streaming: true` on a `chat:` resource, and send the request with `Accept: text/event-stream`. The caller then gets the reply while the model writes it. See [Stream the reply](/reference/resources/llm#stream-the-reply).

## Where does kdeps store session data?

HTTP session data (`set(..., 'session')`) lives in SQLite or in-memory storage, configured under `session:` in `workflow.yaml`. See [Session configuration](/workflow/sessions).

The conversation of a chat with `loop:` is a different store, set by `loop.session`. See [Agent loop](/workflow/agent-loop/).

## Does kdeps write into my project folder?

Not by itself. What kdeps downloads, builds and remembers is under `~/.kdeps`. A project folder holds the files that you write, and two things that you ask for: the SQLite file of a `databases:` entry (`data/NAME.db`, see [Stores data](/workflow/databases)) and the encrypted vault `secrets.age` that `kdeps secret set` makes.

| Data | Where |
|------|-------|
| Conversations of a chat with `loop.session` | `~/.kdeps/sessions/sessions.bolt`. A chat with `loop:` and no `session` is not saved |
| Agent memory | `<vault>/projects/<project>/memory/` (markdown notes; default vault `~/.kdeps/notes`) |
| Knowledge graph, caches, report, explorer | `~/.kdeps/knowledge/<vault-id>/` |
| `search_local` index and graph | `~/.kdeps/projects/<folder name>-<hash>/index.db`, `graph.db` |
| HTTP sessions (`session:` in `workflow.yaml`) | `~/.kdeps/http-sessions/NAME.db` (`NAME` is `metadata.name`) unless you set `path` |
| Models, config, API keys, connections | `~/.kdeps/models/`, `~/.kdeps/config.yaml` |

kdeps only reads files you write: `KDEPS.md` (or `AGENTS.md`, `CLAUDE.md`, ...), a `.kdeps/` folder of instructions, skills and prompt templates, workflow files, the project's `.env` file (`kdeps run`, `validate`, `test`, `env` and `model` read it), and a component `.env` file. It never writes into a project's `.kdeps/`, so that folder is safe to commit.

`kdeps clean` shows what is there and its size, and removes what you name. See [Your data on disk](/workflow/data-on-disk).

```bash
export KDEPS_DATA_DIR=/fast-disk/kdeps-projects   # moves ~/.kdeps/projects (index and graph dbs) elsewhere
```

## See also

- [Quickstart](/workflow/quickstart) - build your first workflow API
- [Execution flow](/workflow/execution-flow) - how the engine runs resources
- [Troubleshooting](/reference/troubleshooting) - common errors and fixes
- [Glossary](/reference/glossary) - all kdeps terms defined
