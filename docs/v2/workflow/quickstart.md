---
searchWords: getting started get started first agent first steps hello world begin beginner example
---

# Quickstart: your first agent

Make an AI agent with a web page and an HTTP API on your own computer. Steps 1 to 4 take about five minutes: then the agent answers. The other steps show how it works and how to change it. You need no account, no API key and no model download.

```text
install kdeps -> kdeps new -> kdeps run --dev -> ask a question
```

## Before you start

- A terminal: the window where you type commands. On a Mac, press `Cmd+Space` and type `Terminal`. On Windows, open the Start menu and type `PowerShell`. Use PowerShell, not the Command Prompt (`cmd.exe`); Git Bash and WSL work with the macOS or Linux commands.
- Nothing else. The first project answers with PyBot, a rule-based chatbot (14 MB) that runs on Python. If the computer has no Python 3, kdeps downloads one for PyBot (about 25 MB).

## 1. Install kdeps

If `kdeps --version` prints a version, go to step 2. On macOS or Linux, use Homebrew if you have it, and the script if you do not.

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

If the terminal does not find `kdeps`, open a new one.

You see some questions, one time each. Press Enter to answer no to the two questions of kdeps:

| Question | Answer |
| :--- | :--- |
| `Do you want to proceed with the trust change? [y/n]` | Homebrew asks this before it installs from `kdeps/tap`. Type `y`. |
| `Send the reports? [y/N]` | kdeps asks if it may send [anonymous usage reports](/privacy#usage-reports). Press Enter to send none. |
| `Set up language models in ~/.kdeps/config.yaml?` | Press Enter. Step 9 adds a language model. |

[Installation](/start/installation) has the other ways to install.

## 2. Make a project

If you did this from the README, go to [step 5](#_5-see-how-it-works).

```bash
kdeps new my-agent
cd my-agent
```

A project is a folder. `cd` goes into it: the commands of kdeps work on the project in the folder where you are. This one has a workflow with two steps:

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

The first run downloads PyBot and makes an API token, which is the password for your agent. When the server is ready, kdeps prints a `curl` command and the address of the web page of your project:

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

The terminal now stays busy, because the agent runs in it. Keep it open, and type other commands in a second terminal. `Ctrl+C` stops the agent. With `--dev`, kdeps loads the project again each time you save a file.

<TermCast name="quickstart" title="kdeps new my-agent, kdeps run --dev, curl" label="Terminal recording of steps 2 to 4: kdeps new my-agent makes the project, kdeps run --dev starts the server and prints the curl command and the browser link, and the curl command gets a JSON answer from PyBot." :width="1082" :height="830" lazy>Steps 2 to 4, recorded with kdeps 3.48.0. The answer is from PyBot, a rule-based chatbot, not a language model.</TermCast>

## 4. Ask a question

Copy the last link that kdeps printed into your browser. The page opens signed in, and your browser keeps the API token. Type a question and select **Ask**.

<figure class="doc-shot">
  <img src="/demo/quickstart-page.webp" alt="The web page of the project. It has the title my-agent, a field with the question Hello! and an Ask button. Below is the answer: Hi there, what do you need? A note says that the answer is from PyBot, a rule-based chatbot, not an AI model." width="820" height="470" loading="lazy">
  <figcaption>The page of a new project, with an answer from PyBot. The note below the answer goes away when you select a language model in step 9.</figcaption>
</figure>

If there is no such link, or if it is too old, open `http://localhost:16395`. The page asks for the API token. Print it in a second terminal, then paste it in the page:

```bash
kdeps config --token
```

A program calls the same agent with HTTP, as a browser does. To try that, paste the `curl` command that kdeps printed into the second terminal. It works as printed: `kdeps config --token` reads the token that the first run saved.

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

In a release after 3.50.0, [`kdeps ask "Hello!"`](/workflow/ask-your-agent) does the same with no token and no JSON.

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

Keep `kdeps run --dev` open. In the second terminal, go to the project, if you are not in it yet, and open a file of it in a text editor:

::: code-group

```bash [macOS]
cd my-agent
open -e resources/response.yaml
```

```bash [Linux]
cd my-agent
nano resources/response.yaml
```

```powershell [Windows (PowerShell)]
cd my-agent
notepad resources\response.yaml
```

:::

Any other text editor is good too. In `nano`, `Ctrl+O` and Enter save the file, and `Ctrl+X` closes it. Below the line `answer:`, paste this line:

```yaml
    question: get('q')
```

Start it with four spaces, so that it is exactly below `answer:`. In YAML, the spaces at the start of a line say what belongs together, and a tab does not work. If you type the line, TextEdit on a Mac can make `Question` of `question`.

Save the file. If you made a mistake, the terminal of `kdeps run --dev` shows `Reload failed` with the number of the line, and the agent continues with the old file. Ask again with `curl`. The page shows only `answer`:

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

The project has three tests in `workflow.yaml`. kdeps calls a test an eval. They need no model and no API token. Run them in the second terminal, and keep the server open. The third eval gives the chat step a fixed reply with `mock:`.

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

In `resources/response.yaml`, add one line below `answer:`. It reads the output of the new step:

```yaml
    status: get('fetch').statusCode
```

Save the file and send the `curl` command of step 6 again. The reply has the new field:

```json
"status": 200
```

- **The output of `http_request`** has `statusCode`, `headers`, `body` (the text) and `data` (the parsed JSON, when the answer is JSON).
- **To change an input,** edit `resources/fetch.yaml`. Each input of the component is there, as a comment with its description.
- **Other components:** `kdeps info components` lists them. See [Find a component](/workflow/components).

This step was only an example, and it makes a request for each question. Delete the line `status:` from `resources/response.yaml`, then remove the step:

```bash
kdeps remove fetch
```

## 9. Use a language model

PyBot answers from rules. For a language model, stop the server with `Ctrl+C`, then run this in the project folder:

```bash
kdeps model llama3.2
kdeps run --dev
```

`llama3.2` is the smallest local model (1.1 GB), and the [tutorials](/tutorials/) use it. `kdeps model` changes the `name:` line of each chat step and tells you if the disk and the memory are sufficient. The first run downloads the model one time. After that, the model runs with no network.

For better answers, or a cloud model such as Claude, see [Local models](/start/local-models).

Your agent works. [Make your first agent your own](/workflow/customize) comes next: its role, its page, and a step that looks something up for the model.

## If something does not work

| You see | Do this |
| :--- | :--- |
| `command not found: kdeps`, or `'kdeps' is not recognized` | Open a new terminal. If that does not help, see [Command not found](/reference/start/installation#command-not-found). |
| The page says that the server did not accept the token | Run `kdeps config --token` on the computer that runs the server, and paste the full line. |
| `401` with `authentication required` | Send the `Authorization` header of the printed command. `kdeps config --token` prints the token. |
| `400` with `'q' is required` | Send a JSON body with a `q` field that is not empty. |
| `workflow.yaml not found in directory` | The terminal is in a different folder. Go to the project first: `cd my-agent`. |
| Nothing changed after you saved a file | Look in the terminal of `kdeps run --dev`. `Reload failed` names the file and the line. |
| An error about a file, a key or a step | Run `kdeps validate`. It names the file, the line and the correction. |
| A different problem | Run `kdeps doctor`. It checks the setup: the config, Python, the disk, the port and the network. Then see [Troubleshooting](/reference/troubleshooting). |

## Read next

- [Make your first agent your own](/workflow/customize) - the next step
- [Build an agent with an AI assistant](/workflow/ai-assistant) - say what you want, and let Claude Code, Cursor or Codex write the files
- [Tutorials](/tutorials/) - build a useful agent from an empty folder, one file at a time
- [Show your agent to other people](/workflow/share) - a phone or a colleague opens it, on your computer
- [Find a guide](/workflow/#find-a-guide) - chat bots, schedules, documents and more, by task
