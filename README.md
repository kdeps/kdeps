<p align="center">
  <a href="https://kdeps.com">
    <img src="docs/v2/public/kdeps-logo-github.png" alt="kdeps" width="640">
  </a>
</p>

<h3 align="center">AI workflows in YAML, on your own hardware.</h3>

<p align="center">
  kdeps is an open-source runtime for AI workflows and agents.<br>
  You write the steps as YAML files, and one binary runs them on your own machine,<br>
  and the models can run there too: no account, no API bill, and no network necessary.<br>
  A new project answers with PyBot, a built-in chatbot with fixed answers.<br>
  One command, <code>kdeps model llama3.2</code>, gives it a real local model.
</p>

<p align="center">
  <a href="https://kdeps.com/workflow/quickstart"><b>Quickstart</b></a> ·
  <a href="https://kdeps.com">Docs</a> ·
  <a href="https://kdeps.com/examples/">Examples</a> ·
  <a href="https://kdeps.io">Registry</a> ·
  <a href="https://github.com/kdeps/kdeps/discussions">Discussions</a>
</p>

<p align="center">
  <a href="https://github.com/kdeps/kdeps/actions/workflows/build-test.yml"><img src="https://github.com/kdeps/kdeps/actions/workflows/build-test.yml/badge.svg?branch=main" alt="Build and Test"></a>
  <a href="https://codecov.io/gh/kdeps/kdeps"><img src="https://codecov.io/gh/kdeps/kdeps/branch/main/graph/badge.svg" alt="Coverage"></a>
  <a href="https://github.com/kdeps/kdeps/actions/workflows/codeql.yml"><img src="https://github.com/kdeps/kdeps/actions/workflows/codeql.yml/badge.svg?branch=main" alt="CodeQL"></a>
  <a href="https://github.com/kdeps/kdeps/releases"><img src="https://img.shields.io/github/v/tag/kdeps/kdeps?sort=semver&label=release" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/kdeps/kdeps" alt="License"></a>
</p>

---

A schedule, a chat message, a file, a webhook or an API call starts a run. The steps run in a fixed order: checks, model calls, tools, HTTP requests, SQL and your scripts. A connector sends the answer.

**What is different:** the whole agent is a folder of files. You review it in git, you test it with `kdeps test`, and you ship it together with its model as one binary, a container or a bootable ISO. Many other tools keep the logic in a web editor, need a cloud model, or leave the server for you to write.

<p align="center">
  <a href="https://kdeps.com/workflow/quickstart">
    <img src="docs/v2/public/demo/quickstart.gif" alt="Terminal recording: kdeps new my-agent makes a project, kdeps run --dev starts the server, and a curl command gets a JSON answer." width="760">
  </a>
</p>

## Quickstart

This takes about five minutes and downloads no model.

**1. Install kdeps.** It needs no administrator rights. On macOS or Linux, if you have Homebrew:

```bash
brew install kdeps/tap/kdeps
```

On macOS or Linux without Homebrew:

```bash
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh
```

In PowerShell on Windows:

```powershell
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
```

Homebrew asks if it may trust `kdeps/tap/kdeps`: type `y`. The first commands of kdeps ask two questions, one time each: if it may send anonymous usage reports, and if you want to set up language models now. Press Enter to answer no to both.

**2. Make a project and run it.** The first project answers with PyBot, a rule-based chatbot (14 MB) that runs on Python. If the computer has no `python3`, kdeps downloads one for it.

```bash
kdeps new my-agent && cd my-agent
kdeps run --dev
```

The first run makes an API token. With `--dev`, kdeps loads the project again when you save a file, and prints a warning for a probable mistake, with its file and line.

**3. Ask a question.** kdeps prints a link that opens the page of the project signed in. You can also open http://localhost:16395 and enter the API token, which `kdeps config --token` prints.

To open it on your phone, or to let a colleague in the same network try it, run `kdeps run --share` (in a release after 3.49.0). It prints a link and a QR code: see [Show your agent to other people](https://kdeps.com/workflow/share).

Or call the API. kdeps prints this command when the server is ready:

```bash
curl -X POST http://localhost:16395/api/v1/chat \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" -d '{"q":"Hello!"}'
```

```json
{"success": true, "data": {"answer": "Hi there - what do you need?", "model": "pybot"}}
```

The answer is from PyBot, not from a language model. The reply also has a `meta` part with the id of the request.

The project is a folder of YAML files:

```text
my-agent/
  workflow.yaml      # the name, the API route, the tests
  resources/
    llm.yaml         # step 1: checks the question, asks the model
    response.yaml    # step 2: makes the JSON reply
  public/
    index.html       # the web page
```

**4. Make it yours.** [Make your first agent your own](https://kdeps.com/workflow/customize) gives the agent a language model, a role, your own page, and a step that looks something up. Then [put it online](https://kdeps.com/deploy/online), or build a more useful agent with a [tutorial](https://kdeps.com/tutorials/).

These commands work in the project folder:

```bash
kdeps model llama3.2          # switch to a language model: 1.1 GB, runs offline
kdeps test                    # run the tests of the project: no model, no token
kdeps doctor                  # check the setup if something does not work
```

### Run a ready-made agent

Install one of the [examples](https://kdeps.io/examples). It runs from any folder:

```bash
kdeps install chatgpt-clone      # a chat page with local models
kdeps run chatgpt-clone --dev    # then open http://localhost:16395
```

## Documentation

| You want to | Read |
|---|---|
| Know what kdeps is, in plain words | [What is kdeps?](https://kdeps.com/start/) |
| Decide if kdeps fits | [Why kdeps?](https://kdeps.com/start/why-kdeps): cost, hardware, limits, and a comparison with other tools |
| Make your first agent | [Quickstart](https://kdeps.com/workflow/quickstart): the steps above, with each file explained |
| Build a useful agent, one step at a time | [Tutorials](https://kdeps.com/tutorials/): a page summarizer, a ticket sorter, a news digest, a notes helper, a Telegram bot |
| Let other people use your agent | [Put your agent online](https://kdeps.com/deploy/online) |
| Understand the parts of a project | [Concepts](https://kdeps.com/start/concepts) |
| Find the ready-made step for a task | [Find a component](https://kdeps.com/workflow/components) |
| Move a script or a flow to kdeps | [From Python, LangChain, n8n or Dify](https://kdeps.com/workflow/move-to-kdeps) |
| Copy a complete project | [Examples](https://kdeps.com/examples/) and [`examples/`](examples) |
| Look up a command, a field or a function | [CLI](https://kdeps.com/reference/cli), [workflow.yaml](https://kdeps.com/workflow/configuration), [expression functions](https://kdeps.com/reference/expression-functions) |
| Install in another way, or update an older kdeps | [Installation](https://kdeps.com/start/installation), [names that changed](https://kdeps.com/reference/cli#names-that-changed) |
| Fix a problem | [Troubleshooting](https://kdeps.com/reference/troubleshooting) and [FAQ](https://kdeps.com/reference/faq) |
| Find why a step of your agent gives a wrong result | [Debug an agent on your computer](https://kdeps.com/workflow/debug) |
| Go back to the version that worked, after a change | [Go back after a change](https://kdeps.com/workflow/undo) |
| See which agents run on your computer, stop one, or start one in the background | [Run agents in the background](https://kdeps.com/workflow/background) |
| Choose a local model for your computer and your task | [Local models](https://kdeps.com/start/local-models) |
| Let a coding agent write the YAML | [Build an agent with an AI assistant](https://kdeps.com/workflow/ai-assistant) |

## What you can build

| To build | Guides and examples |
|---|---|
| Chat bots | [Telegram, Slack, Discord or WhatsApp](https://kdeps.com/workflow/chat-bots), [collect the details of a booking](https://kdeps.com/workflow/collect-details), [reminders and follow-ups](https://kdeps.com/workflow/later) |
| Agents that watch and report | [Watch a price, a page, a feed or a folder](https://kdeps.com/workflow/watch), [reports as a table or an email](https://kdeps.com/workflow/reports), [nightly jobs](https://kdeps.com/examples/showcase) |
| Answers from your own data | [Documents, with the source](https://kdeps.com/workflow/answer-from-documents), [Excel files and databases](https://kdeps.com/workflow/ask-tables), [a whole website](https://kdeps.com/workflow/websites), [RAG or agent loop](https://kdeps.com/workflow/resources/rag#which-way-to-read-your-own-documents) ([`examples/embedding-rag`](examples/embedding-rag), [`examples/search-local-files`](examples/search-local-files)) |
| Office work | [Data out of invoices and orders](https://kdeps.com/workflow/extract-data), [sort tickets and emails](https://kdeps.com/workflow/categories), [score leads or offers](https://kdeps.com/workflow/score), [match payments with customers](https://kdeps.com/workflow/match-lists), [themes in reviews](https://kdeps.com/workflow/themes), [tasks from a meeting](https://kdeps.com/workflow/meeting-tasks), [appointments in a calendar](https://kdeps.com/workflow/calendar) |
| Texts, speech and subtitles | [The main points of a document](https://kdeps.com/workflow/summaries), [Write to your rules](https://kdeps.com/workflow/write-texts), [correct spelling](https://kdeps.com/workflow/correct-texts), [translate files and apps](https://kdeps.com/workflow/translations), [recordings and subtitles](https://kdeps.com/workflow/recordings) |
| Work on files | [PDF](https://kdeps.com/workflow/pdf), [Excel, Word and PowerPoint](https://kdeps.com/workflow/office-files), [zip and emails](https://kdeps.com/workflow/zip-and-email), [JSON, XML and YAML](https://kdeps.com/workflow/data-files), [Markdown and web pages](https://kdeps.com/workflow/markdown-html), [SFTP, FTP, S3 and Nextcloud](https://kdeps.com/workflow/file-servers) |
| APIs and tools | [An API with its own database](https://kdeps.com/workflow/databases), [tools for Claude, Cursor or any MCP client](examples/mcp-tools), [a team of agents](examples/agency), [limits on tokens and cost](https://kdeps.com/workflow/usage) |
| An AI appliance | [A USB stick that starts your agent](https://kdeps.com/reference/deploy/cli#kdeps-export-iso) |

More in [`examples/`](examples) and on the [examples page](https://kdeps.com/examples/). To build one of these step by step, start with a [tutorial](https://kdeps.com/tutorials/).

## Paid packages

Some packages on kdeps.io have a price:

- **Buy.** `kdeps store buy <name>` shows what the files of the package can do, and prints the page to pay. `kdeps store activate` saves the license key that kdeps.io sends to your email.
- **Run.** A package that you bought asks before each step that can change something, until you run `kdeps trust <name>`.
- **Sell.** `kdeps publish` uploads your package with a price, and you get 85% of each payment.

See [Paid packages](https://kdeps.com/reference/registry/cli#paid-packages) and [Selling a package](https://kdeps.com/reference/registry/cli#selling-a-package).

## How it works

1. **Workflows** - a YAML pipeline. Each event starts one run: an API call, an MCP tool call, an A2A message, a file, a prompt, or a listener. Connectors send the answer.
2. **Agents** - a `chat` with `loop:` calls tools, as one step of the workflow.
3. **Deploy** - ship the same YAML as an image, a binary, or an ISO, on your own infrastructure.

### 1. Workflows

A workflow is a YAML pipeline. Its resources run in `requires:` order, and a check can return 400 before any model call.

```yaml
# resources/llm.yaml
actionId: llm
validations:
  check:
    - get('q') != ''           # 400 before any model call
chat:
  model:
    name: ministral3           # local model, no API key
  context:
    prompt: "{{ get('q') }}"
```

`kdeps test` runs the `evals:` of the workflow. A project from `kdeps new` has three evals that need no model and no API token.

A listener starts one run for each event, and a connector sends the answer. This is a Telegram bot:

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - listener: telegram_updates   # one run per message; token from the vault
```

```yaml
# resources/reply.yaml
actionId: reply
flow:
  requires: [llm]
component:
  name: telegram_post                # connector: one Bot API call
  with:
    path: sendMessage
    body:
      chat_id: "{{ input('message').chat.id }}"
      text: "{{ get('llm').message.content }}"
```

See the [quickstart](https://kdeps.com/workflow/quickstart), [listeners](https://kdeps.com/workflow/input-sources), [connectors](https://kdeps.com/workflow/resources/connectors) and the [examples](https://kdeps.com/examples/).

### 2. Agents

A `chat` with `loop:` calls tools over many rounds. It is one step of the workflow.

```yaml
# resources/assistant.yaml
chat:
  loop:
    tools: [read_file, edit_file, bash_exec]   # the tools the agent may call
```

```bash
kdeps new helper --template assistant && cd helper && kdeps run
```

See the [agent docs](https://kdeps.com/workflow/agent-loop/).

### 3. Deploy on your infrastructure

Ship the same YAML as an image, Kubernetes manifests that scale to zero, an ISO, or one binary.

```bash
kdeps build .                                          # container image
kdeps build --to binary . --include-models              # one binary with the model
```

API keys go in an encrypted vault (`kdeps secret set NAME`), read with `secret('NAME')` and by connectors such as `github_get` and `slack_post`. The vault ships with the image; give it `KDEPS_VAULT_PASSWORD` at run time.

For more than one machine, `kdeps model-server coordinator` answers one query with many models on your servers, and a chat with `loop:` can give parts of the work to many [subagents](https://kdeps.com/workflow/agent-loop/subagent) that `kdeps worker` runs on other computers.

See [deploy](https://kdeps.com/deploy/), [secrets](https://kdeps.com/workflow/secrets) and [LLM server](https://kdeps.com/llm-server/).

## Why kdeps

- **The agent is files.** The logic is YAML in git: a change is a pull request, and `kdeps test` runs its evals. No web editor holds the source of truth.
- **The steps are fixed, the model is one step.** Checks run before the model, the steps run in the order you set, and the agent loop has a round limit. The text of a model can change from run to run. The steps around it do not.
- **Your hardware, your data.** Local models through llamafile and Ollama are the default. Nothing leaves your network unless a step sends it. A cloud model is one setting, when you want one.
- **No per-call bill.** Open source under Apache 2.0. A local model costs the electricity it uses.
- **The server is built in.** One binary has the API, the queue, the retries, the auth, the rate limits, the schedules and the listeners (Telegram, Slack, Discord, WhatsApp, webhooks, websockets, files, folders, news feeds, a Chrome tab).
- **Ships with its model.** A container, one binary with the model inside, a bootable ISO, or Kubernetes that scales to zero. It runs with no network.
- **Speaks the protocols.** Serve a workflow as an HTTP API, an MCP server or an A2A agent.

## How kdeps compares

| What you compare | kdeps | Visual workflow builder | Agent framework (code) | Hosted agent platform |
|---|---|---|---|---|
| You write | YAML files | A flow in a web editor | Python or TypeScript | Settings in a web console |
| The logic lives in | Git | The database of the tool | Git | The servers of the vendor |
| Runs offline with a local model | Yes | If you set it up | If you build it | No |
| Bill for each model call | No, with local models | Depends on the model | Depends on the model | Depends on the plan |
| You install | One binary | An app or a server, with its database | Libraries in your own app | Nothing |
| API server with a queue and tokens | Built in | Built in | You write it or add a server product | Built in |
| A run goes on after a crash | No | Depends on the tool | With some, such as LangGraph | Depends on the vendor |
| Ships with its model as a binary or an ISO | Yes | No | If you build it | No |

[Why kdeps?](https://kdeps.com/start/why-kdeps) compares it with n8n, Dify, LangChain and others by name, and answers what people ask first: cost, hardware, license, maturity, and how to leave again.

### When another tool is better

- **You want to draw the flow in a browser.** kdeps has no visual editor. A visual workflow builder is the correct tool.
- **You need hundreds of ready-made integrations.** kdeps has connectors for common services and a generic HTTP step. The large builders have more.
- **You need the strongest models.** A small local model makes more mistakes than a large cloud model, and is slow with no graphics card. kdeps can call a cloud model, but then your data leaves your network and you pay per call.
- **A long run must go on after a crash.** kdeps does not save a run in the middle.
- **Your logic needs a full programming language.** kdeps runs your Python and shell scripts as steps, but the flow is YAML. A code framework gives you more control.
- **You want a large community or a long history.** kdeps is a small project that changes fast, and one maintainer writes most of the code.

## Community and support

- **Questions and ideas:** [GitHub Discussions](https://github.com/kdeps/kdeps/discussions)
- **Bugs:** [open an issue](https://github.com/kdeps/kdeps/issues/new/choose)
- **Security:** report privately through [security advisories](https://github.com/kdeps/kdeps/security/advisories/new) or security@kdeps.com. See [SECURITY.md](SECURITY.md).
- **Book:** the free official guide on [Leanpub](https://leanpub.com/kdeps)

kdeps is a member of the NVIDIA Inception program.

## Contributing

Pull requests are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) and the [code of conduct](CODE_OF_CONDUCT.md) first.

## License

kdeps has the [Apache 2.0](LICENSE) license.
