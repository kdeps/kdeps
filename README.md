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

**What is different:** the whole agent is a folder of files. You review it in git, you test it with `kdeps test`, and you ship it together with its model as one binary, a container or a bootable ISO. Other tools keep the logic in a web editor, need a cloud model, or leave the server for you to write.

**New here?** Do the [quickstart](#quickstart) below. It takes about five minutes and downloads no model.

<p align="center">
  <a href="https://kdeps.com/workflow/quickstart">
    <img src="docs/v2/public/demo/quickstart.gif" alt="Terminal recording: kdeps new my-agent makes a project, kdeps run --dev starts the server, and a curl command gets a JSON answer." width="760">
  </a>
</p>

## Why kdeps

- **The agent is files.** The logic is YAML in git: a change is a pull request, and `kdeps test` runs its evals. No web editor holds the source of truth.
- **The steps are fixed, the model is one step.** Checks run before the model, the steps run in the order you set, and the agent loop has a round limit. The text of a model can change from run to run. The steps around it do not.
- **Your hardware, your data.** Local models through llamafile and Ollama are the default. Nothing leaves your network unless a step sends it. A cloud model is one setting, when you want one.
- **No per-call bill.** Open source under Apache 2.0. A local model costs the electricity it uses.
- **The server is built in.** One binary has the API, the queue, the retries, the auth, the rate limits, the schedules and the listeners (Telegram, Slack, Discord, WhatsApp, webhooks, websockets, files, folders, news feeds, a Chrome tab).
- **Ships with its model.** A container, one binary with the model inside, a bootable ISO, or Kubernetes that scales to zero. It runs with no network.
- **Speaks the protocols.** Serve a workflow as an HTTP API, an MCP server or an A2A agent.

## Quickstart

**1. Install kdeps.** It needs no administrator rights.

```bash
brew install kdeps/tap/kdeps                                                    # macOS or Linux
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh   # or the install script
```

```powershell
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex        # Windows PowerShell
```

**2. Make a project and run it.** The first project answers with PyBot, a rule-based chatbot (14 MB).

```bash
kdeps new my-agent && cd my-agent
kdeps run --dev           # makes an API token, serves :16395, loads the project again when you save a file,
                          # and prints a warning for a probable mistake, with its file and line
```

**3. Ask a question.** kdeps prints a link that opens the page of the project signed in. You can also open http://localhost:16395 and enter the API token, which `kdeps config --token` prints.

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

**4. Go on from here.**

```bash
kdeps test                    # run the tests of the project: no model, no token
kdeps add http_request fetch  # add a step, then set its url; kdeps info components lists the others
kdeps model llama3.2          # switch to a language model: 1.1 GB, runs offline
kdeps doctor                  # check the setup if something does not work
```

To give the agent its own role, edit the text below `scenario:` in `resources/llm.yaml`. [Make your first agent your own](https://kdeps.com/workflow/customize) shows this and the other first changes: the model, the page, and a step that looks something up.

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

**From an older kdeps?** kdeps 3.47 gave some commands a new name and does not have the old ones: `kdeps exec NAME` is `kdeps run NAME`, `kdeps bundle package` is `kdeps build --to package`, and `kdeps llm` is `kdeps model-server`. An old name fails and prints the new one. The full list is in [Names that changed](https://kdeps.com/reference/cli#names-that-changed).

The [quickstart on kdeps.com](https://kdeps.com/workflow/quickstart) explains each file and each command. The [installation guide](https://kdeps.com/start/installation) has the other ways to install. Then do a [tutorial](https://kdeps.com/tutorials/): each one builds a useful agent from an empty folder.

To run a ready-made agent instead, install one of the [examples](https://kdeps.io/examples). It runs from any folder:

```bash
kdeps install chatgpt-clone      # a chat page with local models
kdeps run chatgpt-clone --dev    # then open http://localhost:16395
```

## Documentation

| You want to | Read |
|---|---|
| Know what kdeps is, in plain words | [What is kdeps?](https://kdeps.com/start/) |
| Make your first agent | [Quickstart](https://kdeps.com/workflow/quickstart) |
| Build a useful agent, one step at a time | [Tutorials](https://kdeps.com/tutorials/): a page summarizer, a ticket sorter, a news digest, a notes helper, a Telegram bot |
| Understand the parts of a project | [Concepts](https://kdeps.com/start/concepts) |
| Find the ready-made step for a task | [Find a component](https://kdeps.com/workflow/components) |
| Copy a complete project | [Examples](https://kdeps.com/examples/) and [`examples/`](examples) |
| Look up a command, a field or a function | [CLI](https://kdeps.com/reference/cli), [workflow.yaml](https://kdeps.com/workflow/configuration), [expression functions](https://kdeps.com/reference/expression-functions) |
| Fix a problem | [Troubleshooting](https://kdeps.com/reference/troubleshooting) and [FAQ](https://kdeps.com/reference/faq) |
| Find why a step of your agent gives a wrong result | [Debug an agent on your computer](https://kdeps.com/workflow/debug) |
| Choose a local model for your computer and your task | [Local models](https://kdeps.com/start/local-models) |
| Let a coding agent write the YAML | [AI-assisted authoring](https://kdeps.com/reference/ai-assisted-authoring) |

## What you can build

| | Example |
|---|---|
| A chat bot on Telegram, Slack, Discord or WhatsApp | [Chat bots](https://kdeps.com/workflow/chat-bots) |
| An agent that tells you when a price, a page, a feed or a folder changes | [Watch for changes](https://kdeps.com/workflow/watch) |
| A bot that takes reminders, or a follow-up some days after an order | [Reminders and follow-ups](https://kdeps.com/workflow/later) |
| Answers over your own documents (RAG), offline | [Which way to read your own documents](https://kdeps.com/workflow/resources/rag#which-way-to-read-your-own-documents), [`examples/embedding-rag`](examples/embedding-rag), [`examples/search-local-files`](examples/search-local-files) |
| Tools for Claude, Cursor or any MCP client | [`examples/mcp-tools`](examples/mcp-tools) |
| An API that keeps orders, notes or to-dos in its own database | [Store data](https://kdeps.com/workflow/databases) |
| A limit on the tokens and the cost of your agents | [Usage and cost](https://kdeps.com/workflow/usage) |
| An agent that reads and writes files: PDF, Excel, Word, PowerPoint, zip, saved emails, JSON, XML, YAML, Markdown | [PDF](https://kdeps.com/workflow/pdf), [Office files](https://kdeps.com/workflow/office-files), [zip and emails](https://kdeps.com/workflow/zip-and-email), [data files](https://kdeps.com/workflow/data-files), [Markdown and web pages](https://kdeps.com/workflow/markdown-html) |
| An agent that sorts tickets, emails or reviews into your categories, and shows how many it got right | [Sort messages into categories](https://kdeps.com/workflow/categories) |
| An agent that says what people talk about in hundreds of reviews, with counts and quotes | [Find the themes in feedback](https://kdeps.com/workflow/themes) |
| An agent that scores leads or offers on your criteria, and shows why | [Score and rank a list](https://kdeps.com/workflow/score) |
| An agent that finds the customer of each bank payment, also when the name is written in another way | [Match two lists](https://kdeps.com/workflow/match-lists) |
| An agent that asks for the details of a booking or a request, one question at a time, and checks each answer | [Collect details in a chat](https://kdeps.com/workflow/collect-details) |
| An agent that answers from your own documents, shows the sentence it comes from, and says when there is no answer | [Answer from your own documents](https://kdeps.com/workflow/answer-from-documents) |
| An agent that takes the data out of invoices, orders and other documents, and shows which ones a person must look at | [Take data out of documents](https://kdeps.com/workflow/extract-data) |
| An agent that answers questions about an Excel file or a database, with the right numbers | [Ask questions about your tables](https://kdeps.com/workflow/ask-tables) |
| An agent that writes product texts, posts and summaries with your length and your words, and checks them | [Write texts to your rules](https://kdeps.com/workflow/write-texts) |
| An agent that corrects the spelling of letters and Word files, and shows each change | [Correct spelling and grammar](https://kdeps.com/workflow/correct-texts) |
| An agent that translates texts, the language files of an app, subtitles or a Word file | [Translate texts and files](https://kdeps.com/workflow/translations) |
| An agent that answers from all the pages of a website, or finds its broken links | [Read a whole website](https://kdeps.com/workflow/websites) |
| An agent that finds who does what before when in a meeting, an email thread or a chat | [Tasks and decisions from a meeting](https://kdeps.com/workflow/meeting-tasks) |
| The minutes of a recorded meeting, or subtitles for a video | [Recordings, transcripts and subtitles](https://kdeps.com/workflow/recordings) |
| An agent that fetches and sends files on SFTP, FTP, S3 or Nextcloud | [Files on a server](https://kdeps.com/workflow/file-servers) |
| An agent that knows your calendar, offers free times and makes appointments | [Calendars and appointments](https://kdeps.com/workflow/calendar) |
| A report from an API or a CSV file, as a table, a download or an email | [Make a report](https://kdeps.com/workflow/reports) |
| A nightly job that reads, sorts and reports | [Showcase](https://kdeps.com/examples/showcase) |
| A team of agents that hand work to each other | [`examples/agency`](examples/agency) |
| An AI appliance on a USB stick | [`kdeps build --to iso`](https://kdeps.com/reference/deploy/cli#kdeps-export-iso) |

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

## How kdeps compares

| | kdeps | Visual workflow builder | Agent framework (code) | Hosted agent platform |
|---|---|---|---|---|
| You write | YAML files | A flow in a web editor | Python or TypeScript | Settings in a web console |
| The logic lives in | Git | The database of the tool | Git | The servers of the vendor |
| Runs offline with a local model | Yes, by default | If you set it up | If you build it | No |
| Bill per model call | No, with local models | Depends on the model | Depends on the model | Yes |
| You install | One binary | A server and its database | Your own app and server | Nothing |
| Queue, retries, auth, rate limits | Built in | Built in | You write them | Built in |
| Ships with its model as a binary or ISO | Yes | No | If you build it | No |

### When another tool is better

- **You want to draw the flow in a browser.** kdeps has no visual editor. A visual workflow builder is the correct tool.
- **You need hundreds of ready-made integrations.** kdeps has connectors for common services and a generic HTTP step. The large builders have more.
- **You need the strongest models.** A local model is weaker than the largest cloud models. kdeps can call a cloud model, but then your data leaves your network and you pay per call.
- **Your logic needs a full programming language.** kdeps runs your Python and shell scripts as steps, but the flow is YAML. A code framework gives you more control.
- **You want a large community.** kdeps is a small project.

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
