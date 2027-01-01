---
searchWords: getting started get started first agent first steps hello world begin beginner example
---

# Quickstart: your first agent

Make an AI agent with a web page and an HTTP API on your own computer in about five minutes. You need no account, no API key and no model download.

```text
install kdeps -> kdeps new -> kdeps run --dev -> ask a question
```

## Before you start

- A terminal on macOS, Linux or Windows. On Windows, that is PowerShell, not the Command Prompt (`cmd.exe`); Git Bash and WSL work with the macOS or Linux commands.
- Nothing else, with the newest kdeps. The first project answers with PyBot, a rule-based chatbot (14 MB). If your computer has no Python 3, kdeps downloads one for PyBot (about 25 MB more). kdeps 3.48.0 and older need `python3`: on Windows, run `winget install Python.Python.3.12`; on a Mac, run `xcode-select --install`. Then open a new terminal.

## 1. Install kdeps

::: code-group

```bash [macOS or Linux (Homebrew)]
brew install kdeps/tap/kdeps
```

```bash [macOS or Linux (script)]
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh
```

```powershell [Windows (PowerShell)]
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
```

:::

Check the install:

```bash
kdeps --version
```

If the shell does not find `kdeps`, open a new terminal. [Installation](/start/installation) has the other ways to install.

## 2. Make a project

```bash
kdeps new my-agent
cd my-agent
```

A project is a folder. This one has a workflow with two steps:

```text
my-agent/
  workflow.yaml      # the name, the API route, the tests
  resources/
    llm.yaml         # step 1: checks the question, asks the model
    response.yaml    # step 2: makes the JSON reply
  public/
    index.html       # the web page: asks the API a question
  README.md          # the commands of this page
  AGENTS.md          # rules for a coding agent
  .env.example       # settings that you can copy to a .env file
```

## 3. Run it

```bash
kdeps run --dev
```

The first run downloads PyBot and makes an API token. When the server is ready, kdeps prints a `curl` command and the address of the web page of your project:

```text
Server ready!

Try it:
  curl -X POST http://localhost:16395/api/v1/chat \
    -H "Authorization: Bearer $(kdeps config --token)" \
    -H "Content-Type: application/json" -d '{"q":"Hello!"}'

Open in a browser:
  http://localhost:16395/

Open it signed in (the link works once, on this computer, for 10 minutes):
  http://localhost:16395/#code=5f1c...
```

With `--dev`, kdeps loads the project again each time you save a file. Stop the server with `Ctrl+C`.

<TermCast name="quickstart" title="kdeps new my-agent, kdeps run --dev, curl" label="Terminal recording of steps 2 to 4: kdeps new my-agent makes the project, kdeps run --dev starts the server and prints the curl command and the browser link, and the curl command gets a JSON answer from PyBot." :width="1082" :height="830" lazy>Steps 2 to 4, recorded with kdeps 3.48.0. The answer is from PyBot, a rule-based chatbot, not a language model.</TermCast>

## 4. Ask a question

Open the last link that kdeps printed. The page opens signed in, and your browser keeps the API token. Type a question and select **Ask**.

<figure class="doc-shot">
  <img src="/demo/quickstart-page.webp" alt="The web page of the project. It has the title my-agent, a field with the question Hello! and an Ask button. Below is the answer: Hi there, what do you need? A note says that the answer is from PyBot, a rule-based chatbot, not an AI model." width="820" height="470" loading="lazy">
  <figcaption>The page of a new project, with an answer from PyBot. The note below the answer goes away when you select a language model in step 9.</figcaption>
</figure>

If there is no such link, or if it is too old, open `http://localhost:16395`. The page asks for the API token. Print it in a second terminal, then paste it in the page:

```bash
kdeps config --token
```

A program calls the same agent with HTTP. Paste the command that kdeps printed in the second terminal. It works as printed: `kdeps config --token` reads the token that the first run saved.

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/api/v1/chat \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" -d '{"q":"Hello!"}'
```

```powershell [Windows (PowerShell)]
'{"q":"Hello!"}' | curl.exe -X POST http://localhost:16395/api/v1/chat `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

The agent answers with JSON. `data` has the answer and the name of the model. The `meta` part has the id and the time of the request, and the model that ran:

```json
{
  "success": true,
  "data": {
    "answer": "Hi there - what do you need?",
    "model": "pybot"
  },
  "meta": {
    "backend": "file",
    "model": "pybot",
    "requestID": "91fb5a60-e7c1-40f9-9b97-1e0f99419775",
    "timestamp": "2026-12-29T11:50:13Z"
  }
}
```

In PowerShell on Windows, kdeps prints the command of the second tab. [Call your agent from a program](/workflow/call-your-agent#powershell) says why it is different.

## 5. See how it works

Each file in `resources/` is one step. kdeps calls a step a resource.

```text
POST /api/v1/chat {"q":"Hello!"} -> llm -> response -> JSON reply
```

The first step checks the question and asks the model:

<div v-pre>

```yaml
# resources/llm.yaml
actionId: llm                 # the name of this step
validations:
  check:
    - get('q') != ''          # q is empty: 400, no model call
  error:
    code: 400
    message: "'q' is required"
chat:
  model:
    name: pybot               # the model that answers
  context:
    scenario:                 # who the agent is, for a language model
      - role: system
        prompt: |
          You are a helpful assistant.
          Answer in a few short sentences.
    prompt: "{{ get('q') }}"  # q is a field of the JSON body
```

</div>

The second step runs after the first one and makes the reply:

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [llm]               # run after the step llm
apiResponse:
  success: true
  response:
    # the text that the step llm made
    answer: get('llm').message.content
```

Four names do the work:

| Name | What it does |
| :--- | :--- |
| `actionId` | Gives a step its name. |
| `requires:` | Names the steps that must run first. kdeps runs the steps in this order. |
| `get('q')` | Reads a field of the request. |
| `get('llm')` | Reads the output of the step `llm`. |

In `workflow.yaml`, `targetActionId: response` names the step that makes the result. The files of your project have some more lines, such as the route and the method that each step accepts.

## 6. Change it

Keep `kdeps run --dev` open. In `resources/response.yaml`, add one line below `answer:`:

```yaml
    question: get('q')
```

Save the file and ask again with `curl`. The page shows only `answer`:

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/api/v1/chat \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" -d '{"q":"What can you do?"}'
```

```powershell [Windows (PowerShell)]
'{"q":"What can you do?"}' | curl.exe -X POST http://localhost:16395/api/v1/chat `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

The reply has the new field. You did not start the server again:

```json
{
  "success": true,
  "data": {
    "answer": "Everyday things: cooking, travel, money, tech, health questions, plans, and a chat when you want one. What's on your mind?",
    "model": "pybot",
    "question": "What can you do?"
  }
}
```

<TermCast name="quickstart-change" title="save a file, ask again" label="Terminal recording of step 6. The top part shows kdeps run --dev. A command in the bottom part adds the line question: get('q') to resources/response.yaml. kdeps prints: resources changed, reloading, then workflow reloaded successfully. The curl command then gets a reply that has the new field question." :width="1082" :height="830" lazy>The server on top loads the project again when the file changes. Here a command adds the line; an editor does the same when you save.</TermCast>

## 7. Test it

The project has three tests in `workflow.yaml`. kdeps calls a test an eval. They need no model and no API token, and the server can stay open. The third eval gives the chat step a fixed reply with `mock:`.

```bash
kdeps test
```

```text
  PASS  health (200, 1ms)
  PASS  rejects an empty question (400, 4ms)
  PASS  answers a question (200, 3ms)

3 passed, 0 failed
```

Add a case for each behavior that you want to keep. See [Evals: test a workflow](/workflow/testing).

## 8. Add a step

A component is a ready-made step that you call by name. Add the `http_request` component as a step with the name `fetch`:

```bash
kdeps add http_request fetch --with url=https://kdeps.com
```

The command writes `resources/fetch.yaml` with the address that the step gets, and makes the response step require it. Without `--with`, `kdeps add` asks for the address in a terminal.

On kdeps 3.47.0 and older, which have no `--with`, run `kdeps add http_request fetch`, then set `url: https://kdeps.com` in `resources/fetch.yaml`.

In `resources/response.yaml`, add one line below `answer:`. It reads the output of the new step:

```yaml
    status: get('fetch').statusCode
```

Save the file and send the `curl` command of step 6 again. The reply has the new field:

```json
"status": 200
```

- **The output of `http_request`** has `statusCode`, `headers`, `body` (the text) and `data` (the parsed JSON, when the answer is JSON).
- **To change the address or set a different input,** edit `resources/fetch.yaml`: each input of the component is there, as a comment with its description. If a required field is empty, `kdeps validate` names the file, the line and the correction.
- **The other components:** `kdeps info components` lists their names, and `kdeps info components --verbose` has one line for each that says what it does. `kdeps add chat NAME` adds another model step. See [Find a component](/workflow/components) and [`kdeps add`](/reference/cli-dev#kdeps-add).
- **In `kdeps test`,** the new step makes a real request. To test with no network, give the step a fixed output with `mock:`. See [Evals: test a workflow](/workflow/testing).
- **A step that reads a different step** must name it in `flow: requires:`, as `response.yaml` does. `kdeps add` writes that line for the response step, or for the step that `--before STEP` names. See [Execution flow](/workflow/execution-flow).
- **To rename or remove a step,** use `kdeps rename OLD NEW` and `kdeps remove STEP`. See [Rename or remove a resource](/workflow/resources#rename-or-remove-a-resource).

## 9. Use a language model

PyBot answers from rules. For a language model, stop the server with `Ctrl+C`, then run this in the project folder:

```bash
kdeps model llama3.2
kdeps run --dev
```

`llama3.2` is the smallest local model (1.1 GB), and the [tutorials](/tutorials/) use it. `kdeps model` changes the `name:` line of each chat step and tells you if the disk and the memory are sufficient. The first run downloads the model one time. After that, the model runs with no network.

| You want | Run |
| :--- | :--- |
| Better answers (3.2 GB) | `kdeps model ministral3` |
| A model that calls tools (3.9 GB) | `kdeps model qwen3.5:4b` |
| A cloud model, such as Claude | `kdeps model claude-sonnet-5-5`, then `kdeps validate` names the API key that is missing |

[Local models](/start/local-models) has the full list.

## 10. Make it yours

With a language model, the agent can have its own role. Open `resources/llm.yaml` and write your text below `scenario:`:

```yaml
    scenario:
      - role: system
        prompt: |
          You are Nora, a cook who helps people decide what to make for dinner.
          Answer in at most three short sentences.
```

Save the file and ask again. If your file has no `scenario:` lines, your project is from an older template: write them above `prompt:`, with the same indent.

[Make your first agent your own](/workflow/customize) shows this change and three more: a different model, your own page, and a step that looks something up for the model.

## If something does not work

| You see | Do this |
| :--- | :--- |
| `command not found: kdeps` | Open a new terminal. If that does not help, see [Command not found](/reference/start/installation#command-not-found). |
| The page says that the server did not accept the token | Run `kdeps config --token` on the computer that runs the server, and paste the full line. |
| `401` with `authentication required` | Send the `Authorization` header of the printed command. `kdeps config --token` prints the token. |
| `400` with `'q' is required` | Send a JSON body with a `q` field that is not empty. |
| An error about a file, a key or a step | Run `kdeps validate`. It names the file, the line and the correction. |
| A different problem | Run `kdeps doctor`. It checks the setup: the config, Python, the disk, the port and the network. Then see [Troubleshooting](/reference/troubleshooting). |

## Read next

- [Make your first agent your own](/workflow/customize) - its role, its model, its page and the data it knows
- [Tutorials](/tutorials/) - the best next step after that: build a useful agent from an empty folder, one file at a time
- [Concepts overview](/start/concepts) - the parts of a project
- [Chat bots](/workflow/chat-bots) - a bot for Telegram, Slack, Discord or WhatsApp
- [Watch for changes](/workflow/watch) - run on a schedule, or when a page, a feed or a folder changes
- [Call your agent from a program](/workflow/call-your-agent) - Python, JavaScript and web pages
- [Examples](/examples/) - complete projects that you can copy
