---
searchWords: help question questions answer answers is it free cost price payment no api key account requirements compare alternative langchain n8n dify commercial license memory ram gpu hardware contact support forum community report a bug ask a question without internet offline which computer do I need
---

# Frequently asked questions

Short answers, each with a link to the page that has the rest.

## Before you start

| Question | Answer |
| :--- | :--- |
| Is kdeps free? | Yes, with all its features. It is open source under the Apache 2.0 license, also for commercial use. |
| Does kdeps fit my task? | [Why kdeps?](/start/why-kdeps) says when it does, when another tool is better, and how mature it is. |
| Do I need an account or an API key? | No. A local model needs none. A cloud model needs the key of its provider. |
| Do I need to write code? | No. You write YAML. Python and shell are optional, in [`python`](/reference/resources/python) and [`exec`](/reference/resources/exec) steps. |
| Do I need a GPU? | No. The local models run on a CPU, but an [agent loop](/workflow/agent-loop/) then needs minutes for an answer. |
| How much memory do I need? | 4 GB for the smallest language model, 8 GB for [the others that we suggest](/start/local-models#select-a-model). |
| Do I need Python? | Not for your first agent: if the computer has none, kdeps downloads one for PyBot. Some ready-made steps, such as `feed_read` and `write_file`, need Python 3, and a Python script of yours needs uv. See [Programs that some steps need](/workflow/programs) |
| Do I need Docker? | No. You need Docker only to build a container image. |
| Does it need the internet? | Only to download kdeps, a model and the components that you use, one time. After that, an agent with a local model runs offline. |
| Where do I start? | The [Quickstart](/workflow/quickstart): a working agent in about five minutes. To run a ready-made one first, see [Ready-made agents](/registry/ready-made). |
| Something does not work. What now? | See [Where do I get help?](#where-do-i-get-help) |

## Where do I get help?

- **Let kdeps look:** `kdeps doctor` checks the computer, and `kdeps validate` checks the project. `kdeps COMMAND --help` explains a command.
- **Look up the error** in [Troubleshooting](/reference/troubleshooting).
- **It worked before your last change?** Run [`kdeps undo`](/workflow/undo).
- **Ask a person** in the [discussions on GitHub](https://github.com/kdeps/kdeps/discussions), or [report a bug](https://github.com/kdeps/kdeps/issues).

## Which model do I use?

PyBot for the first test. Then `llama3.2` (1.1 GB), `ministral3` (3.2 GB, better answers) or `qwen3.5:4b` (3.9 GB, for tool calls). `kdeps model NAME` sets it. See [Local models](/start/local-models). To see which one answers your own questions better, [compare them](/workflow/compare-models).

Cloud models work too: OpenAI, Anthropic, Google, Groq, Mistral and [more](/workflow/resources/llm-backends), Ollama, and each server that speaks the OpenAI chat protocol.

## How do I change what my agent says?

Write its role in `resources/llm.yaml`. See [Give it a role](/workflow/customize#give-it-a-role). PyBot has fixed answers and does not follow a role, so select a language model first.

## Can an AI assistant write my agent?

Yes. Claude Code, Cursor, Codex and other coding assistants can make the whole project from what you type. See [Build an agent with an AI assistant](/workflow/ai-assistant).

## How do I stop the server?

Press `Ctrl+C` in the terminal where `kdeps run` runs. If you do not find that terminal, run [`kdeps stop`](/workflow/background#stop-an-agent). For an agent that runs as a service, see [Keep an agent running](/deploy/keep-running).

## How do I change the port?

Set `portNum` under `apiServer` in `workflow.yaml`, or run `kdeps run --port 8080`. If a different program has the port, kdeps takes the next free one and prints the address. See [Port in use](/reference/troubleshooting#port-in-use).

## Where is my API token?

`kdeps config --token` prints it, on the computer that runs the server. The first `kdeps run --dev` makes it. See [API answers 401](/reference/troubleshooting#api-answers-401-authentication-required).

## How do I update kdeps?

Run `kdeps upgrade --self`. With Homebrew or Scoop, it prints the command to run. See [Update kdeps](/start/installation#update-or-remove).

## How do I delete a model or an agent?

`kdeps clean models --dry-run` lists the downloaded models, and `kdeps clean models/NAME` deletes one. `kdeps uninstall NAME` removes an installed agent. An agent that you made is a folder: delete the folder. See [Free some space](/workflow/data-on-disk#free-some-space).

## Can I use kdeps without a model?

Yes. A workflow needs no `chat` step. Steps that call an API, read a database or run a script work with no model at all.

## How is kdeps different from LangChain, n8n or a Python script? {#how-is-kdeps-different-from-langchain-or-a-python-script}

- **LangChain** is a library: you write a program that calls it. kdeps is one program, and you write YAML files that it runs. The order of the steps, retries, input checks, sessions, the HTTP API and its token come with it.
- **n8n** and **Dify** have a visual editor, and keep the flow in a database. kdeps has no visual editor, and keeps the flow in files.

[How kdeps compares](/start/why-kdeps#how-kdeps-compares) has the full table. To bring over what you have, see [Move a script or a flow to kdeps](/workflow/move-to-kdeps).

## Can one agent call another?

Yes, in an [agency](/reference/glossary#agency): a step with `agent:` runs the other agent and gets its answer. See [Agencies](/agencies/).

## How do other people use my agent?

- **Now, from your computer:** [`kdeps run --share`](/workflow/share) prints a link for a phone or a colleague in the same network.
- **On a website that you have:** [a chat button](/workflow/chat-button).
- **On their own computer:** [send them one file, or publish it](/registry/#share-your-own-agent).

## How do I put an agent on a server?

The easiest way is [from your own computer](/deploy/own-computer). With a server, follow [Put your agent online](/deploy/online). To start it with the computer, see [Keep an agent running](/deploy/keep-running). For Docker, Kubernetes or one binary, see [Deploy](/deploy/).

## Where do I put secrets and API keys?

In the encrypted vault (`kdeps secret set NAME`), in `.env`, or in an environment variable, and never in a workflow file. See [Secrets](/workflow/secrets).

## How do I limit what an agent can do?

By default it can do everything. `KDEPS_PERMISSION_MODE=read-only` refuses each tool call and each step that changes something. Put the line in the `.env` file of the project to keep it. See [Limit what the tools can do](/workflow/agent-loop/tools#limit-what-the-tools-can-do).

To make one step wait for a person, give it [`approval:`](/workflow/approvals).

## Can the reply appear while the model writes it?

Yes. Set `model.streaming: true` on the `chat` step, and send the request with `Accept: text/event-stream`. See [Stream the reply](/reference/resources/llm#stream-the-reply).

## Can I use kdeps in a CI pipeline?

Yes. `kdeps export ci` writes the file that checks and tests a project on GitHub or GitLab. See [Work on an agent in a team](/workflow/teams). To run an agent as a step of a pipeline, use the [file source](/reference/workflow/input-sources#file-source): it reads one input, runs one time and stops.

## Where are my files and data?

The files of your agent are in the folder that `kdeps new` made, such as `my-agent`. Models, logs and other data are in `~/.kdeps`, a hidden folder in your home folder. The project gets data only when you ask for it: the SQLite file of a `databases:` entry, and the vault `secrets.age`. `kdeps clean` shows what is there and its size. See [Your data on disk](/workflow/data-on-disk).
