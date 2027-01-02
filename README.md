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

Homebrew asks if it may trust `kdeps/tap/kdeps`: type `y`. kdeps asks two questions, one time each: if it may send anonymous usage reports, and if you want to set up language models now. Press Enter to answer no to both. If the terminal does not find `kdeps`, open a new one.

**2. Make a project and run it.** The project answers with PyBot (14 MB), which runs on Python. If the computer has no `python3`, kdeps downloads one for it.

```bash
kdeps new my-agent
cd my-agent
kdeps run --dev
```

The first run makes an API token, the password for your agent. The terminal stays busy while the agent runs: use a second one for other commands, and `Ctrl+C` to stop. With `--dev`, kdeps loads the project again when you save a file.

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

**4. Make it yours.** [Make your first agent your own](https://kdeps.com/workflow/customize) gives the agent a language model, a role, your own facts and your own page. Then [put it online](https://kdeps.com/deploy/online), or build a more useful agent with a [tutorial](https://kdeps.com/tutorials/).

These commands work in the project folder:

| Command | What it does |
|---|---|
| `kdeps model llama3.2` | Switches to a language model: 1.1 GB, runs offline |
| `kdeps test` | Runs the tests of the project: no model, no token |
| `kdeps doctor` | Checks the setup if something does not work |

To open the agent on your phone, or to let a colleague in the same network try it, run `kdeps run --share`. See [Show your agent to other people](https://kdeps.com/workflow/share).

### Run a ready-made agent

Install one of the [examples](https://kdeps.io/examples). It runs from any folder. This one is a chat page with local models, at http://localhost:16395:

```bash
kdeps install chatgpt-clone
kdeps run chatgpt-clone --dev
```

To change one, make a project of it (in a release after 3.50.0). kdeps copies its files into `my-chat/`:

```bash
kdeps new my-chat --template chatgpt-clone
```

## Documentation

| You want to | Read |
|---|---|
| Know what kdeps is, and if it fits | [What is kdeps?](https://kdeps.com/start/), [Why kdeps?](https://kdeps.com/start/why-kdeps) |
| Make your first agent | [Quickstart](https://kdeps.com/workflow/quickstart): the steps above, with each file explained |
| Build a useful agent, one step at a time | [Tutorials](https://kdeps.com/tutorials/): a page summarizer, a ticket sorter, a news digest, a notes helper, a Telegram bot |
| Let a coding agent write the YAML | [Build an agent with an AI assistant](https://kdeps.com/workflow/ai-assistant) |
| Move a script or a flow to kdeps | [From Python, LangChain, n8n or Dify](https://kdeps.com/workflow/move-to-kdeps) |
| Choose a model | [Local models](https://kdeps.com/start/local-models) |
| Look something up | [The parts of a project](https://kdeps.com/start/concepts), [Commands](https://kdeps.com/reference/cli), [workflow.yaml](https://kdeps.com/workflow/configuration), [functions](https://kdeps.com/reference/expression-functions), [ready-made steps](https://kdeps.com/workflow/components) |
| Fix a problem | [Troubleshooting](https://kdeps.com/reference/troubleshooting), [debug an agent](https://kdeps.com/workflow/debug), [go back after a change](https://kdeps.com/workflow/undo), [FAQ](https://kdeps.com/reference/faq) |
| Ask your agent a question in the terminal | [Ask your agent](https://kdeps.com/workflow/ask-your-agent) (in a release after 3.50.0) |
| See mistakes while you type | [Set up your editor](https://kdeps.com/reference/editors) |
| See which agents run on your computer, or stop one | [Run agents in the background](https://kdeps.com/workflow/background) |
| Let other people use your agent | [Put a chat button on your website](https://kdeps.com/workflow/chat-button) (in a release after 3.50.0), [show it with a link](https://kdeps.com/workflow/share), [put it online](https://kdeps.com/deploy/online), [publish it](https://kdeps.com/registry/#share-your-own-agent), [sell it](https://kdeps.com/registry/sell) |
| Install in another way, or update | [Installation](https://kdeps.com/start/installation), [names that changed](https://kdeps.com/reference/cli#names-that-changed) |

## What you can build

| To build | For example |
|---|---|
| Chat bots | [Telegram, Slack, Discord or WhatsApp](https://kdeps.com/workflow/chat-bots), [collect the details of a booking](https://kdeps.com/workflow/collect-details) |
| Agents that watch and report | [Watch a price, a page, a feed or a folder](https://kdeps.com/workflow/watch), [reports as a table or an email](https://kdeps.com/workflow/reports) |
| Answers from your own data | [Documents, with the source](https://kdeps.com/workflow/answer-from-documents), [Excel files and databases](https://kdeps.com/workflow/ask-tables), [a whole website](https://kdeps.com/workflow/websites) |
| Office work | [Data out of invoices](https://kdeps.com/workflow/extract-data), [sort tickets and emails](https://kdeps.com/workflow/categories), [match payments with customers](https://kdeps.com/workflow/match-lists), [tasks from a meeting](https://kdeps.com/workflow/meeting-tasks) |
| Texts and files | [Summaries](https://kdeps.com/workflow/summaries), [translations](https://kdeps.com/workflow/translations), [recordings and subtitles](https://kdeps.com/workflow/recordings), [PDF](https://kdeps.com/workflow/pdf), [Excel, Word and PowerPoint](https://kdeps.com/workflow/office-files) |
| APIs and tools | [An API with its own database](https://kdeps.com/workflow/databases), [tools for Claude, Cursor or any MCP client](examples/mcp-tools), [a team of agents](examples/agency) |
| An AI appliance | [A USB stick that starts your agent](https://kdeps.com/reference/deploy/cli#kdeps-export-iso) |

[Find a guide](https://kdeps.com/workflow/#find-a-guide) has the full list, by task. More in [`examples/`](examples) and on the [examples page](https://kdeps.com/examples/).

## Applications made with kdeps

Each of these applications is one kdeps project: YAML resources, a web page, and scripts where they are necessary. Click a picture to watch the video of the application on [kdeps.com](https://kdeps.com/examples/apps). The link below each picture goes to the package on [kdeps.io](https://kdeps.io).

<table>
  <tr>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#offline-map-kiosk"><img src="docs/v2/public/apps/map-kiosk.webp" alt="Screen of the offline map kiosk application" width="260"></a><br><b>Offline map kiosk</b><br>A map that talks, with no network<br><a href="https://kdeps.io/packages/map-kiosk">map-kiosk on kdeps.io</a></td>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#recruitment-agency"><img src="docs/v2/public/apps/recruitment-agency.webp" alt="Screen of the recruitment agency application" width="260"></a><br><b>Recruitment agency</b><br>From an open role to the invoice<br><a href="https://kdeps.io/packages/recruitment-agency">recruitment-agency on kdeps.io</a></td>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#story-video-creator"><img src="docs/v2/public/apps/story-video.webp" alt="Screen of the story video creator application" width="260"></a><br><b>Story video creator</b><br>One sentence becomes a video<br><a href="https://kdeps.io/packages/story-video">story-video on kdeps.io</a></td>
  </tr>
  <tr>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#videoke-creator"><img src="docs/v2/public/apps/videoke.webp" alt="Screen of the videoke creator application" width="260"></a><br><b>Videoke creator</b><br>Karaoke videos from a MIDI file<br><a href="https://kdeps.io/packages/videoke">videoke on kdeps.io</a></td>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#reader-companion"><img src="docs/v2/public/apps/reader-companion.webp" alt="Screen of the reader companion application" width="260"></a><br><b>Reader companion</b><br>A PDF book, read to you<br><a href="https://kdeps.io/packages/reader-companion">reader-companion on kdeps.io</a></td>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#ai-radio"><img src="docs/v2/public/apps/ai-radio.webp" alt="Screen of the AI radio application" width="260"></a><br><b>AI radio</b><br>A radio station that runs itself<br><a href="https://kdeps.io/packages/ai-radio">ai-radio on kdeps.io</a></td>
  </tr>
  <tr>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#property-maintenance"><img src="docs/v2/public/apps/property-maintenance.webp" alt="Screen of the property maintenance application" width="260"></a><br><b>Property maintenance</b><br>Defect tickets for a hotel or a property<br><a href="https://kdeps.io/packages/property-maintenance">property-maintenance on kdeps.io</a></td>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#netherlands-house-finder"><img src="docs/v2/public/apps/house-finder.webp" alt="Screen of the Netherlands house finder application" width="260"></a><br><b>Netherlands house finder</b><br>The best buys among the listings<br><a href="https://kdeps.io/packages/house-finder">house-finder on kdeps.io</a></td>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#food-and-body-tracker"><img src="docs/v2/public/apps/food-body-tracker.webp" alt="Screen of the food and body tracker application" width="260"></a><br><b>Food and body tracker</b><br>A private diary for food and body<br><a href="https://kdeps.io/packages/food-body-tracker">food-body-tracker on kdeps.io</a></td>
  </tr>
  <tr>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#style-advisor"><img src="docs/v2/public/apps/style-advisor.webp" alt="Screen of the style advisor application" width="260"></a><br><b>Style advisor</b><br>What suits your face, and why<br><a href="https://kdeps.io/packages/style-advisor">style-advisor on kdeps.io</a></td>
    <td width="33%" align="center"><a href="https://kdeps.com/examples/apps#family-meal-planner"><img src="docs/v2/public/apps/meal-planner.webp" alt="Screen of the family meal planner application" width="260"></a><br><b>Family meal planner</b><br>A week of meals that fits the budget<br><a href="https://kdeps.io/packages/meal-planner">meal-planner on kdeps.io</a></td>
  </tr>
</table>

## Paid packages

Some packages on kdeps.io have a price:

- **Buy.** `kdeps store buy <name>` shows what the files of the package can do, and prints the page to pay. `kdeps store activate` saves the license key that kdeps.io sends to your email.
- **Run.** A package that you bought asks before each step that can change something, until you run `kdeps trust <name>`.
- **Sell.** `kdeps publish` uploads your package with a price, and you get 85% of each payment.

See [Paid packages](https://kdeps.com/reference/registry/cli#paid-packages) and [Sell your agent](https://kdeps.com/registry/sell).

## How it works

### 1. Workflows

A workflow is a YAML pipeline. Each event starts one run: an API call, an MCP tool call, an A2A message, a file, a prompt, or a listener. The steps run in `requires:` order, and a check can return 400 before any model call.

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
kdeps new helper --template assistant
cd helper
kdeps run
```

See the [agent docs](https://kdeps.com/workflow/agent-loop/).

### 3. Deploy on your infrastructure

Ship the same YAML as an image, Kubernetes manifests that scale to zero, an ISO, or one binary. The first command makes a container image, the second one a binary with the model in it:

```bash
kdeps build .
kdeps build --to binary . --include-models
```

API keys go in an encrypted vault (`kdeps secret set NAME`), read with `secret('NAME')` and by connectors such as `github_get` and `slack_post`. The vault ships with the image; give it `KDEPS_VAULT_PASSWORD` at run time.

For more than one machine, `kdeps model-server router` puts the [llm-d](https://github.com/llm-d/llm-d) router in front of your model servers with no Kubernetes, `kdeps model-server coordinator` answers one query with many models on your servers, and a chat with `loop:` can give parts of the work to many [subagents](https://kdeps.com/workflow/agent-loop/subagent) that `kdeps worker` runs on other computers.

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

[Why kdeps?](https://kdeps.com/start/why-kdeps#how-kdeps-compares) compares it with visual workflow builders, agent frameworks and hosted platforms, also n8n, Dify and LangChain by name. It answers what people ask first: cost, hardware, license, maturity, and how to leave again.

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
