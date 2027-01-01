---
searchWords: free cost price payment no api key account
---

# Frequently asked questions

Short answers, each with a link to the page that has the rest.

## Before you start

| Question | Answer |
| :--- | :--- |
| Is kdeps free? | Yes. It is open source under the Apache 2.0 license. |
| Do I need an account or an API key? | No. A local model needs none. A cloud model needs the key of its provider. |
| Do I need to write code? | No. You write YAML. Python and shell are optional, in [`python`](/reference/resources/python) and [`exec`](/reference/resources/exec) steps. |
| Do I need a GPU? | No. The local models run on a CPU. A larger model is faster with a GPU. |
| Do I need Docker? | No. You need Docker only to build a container image. |
| Does it need the internet? | Only to download kdeps, a model and the components that you use, one time. After that, an agent with a local model runs offline. |
| Where do I start? | The [Quickstart](/workflow/quickstart): a working agent in about five minutes. |
| Something does not work. What now? | Run `kdeps doctor` and `kdeps validate`, then see [Troubleshooting](/reference/troubleshooting). |

## Which model do I use?

PyBot for the first test. Then `llama3.2` (1.1 GB), `ministral3` (3.2 GB, better answers) or `qwen3.5:4b` (3.9 GB, for tool calls). `kdeps model NAME` sets it. See [Local models](/start/local-models).

Cloud models work too: OpenAI, Anthropic, Google, Groq, Mistral and [more](/workflow/resources/llm-backends), Ollama, and each server that speaks the OpenAI chat protocol.

## Can I use kdeps without a model?

Yes. A workflow needs no `chat` step. Steps that call an API, read a database or run a script work with no model at all.

## How is kdeps different from LangChain or a Python script?

LangChain is a library: you write a program that calls it. kdeps is one program, and you write a YAML file that it runs. The order of the steps, retries, input checks, sessions, the HTTP API and its token come with it, so you do not write them.

## Can one agent call another?

Yes, in an [agency](/reference/glossary#agency): a step with `agent:` runs the other agent and gets its answer. See [Agencies](/agencies/).

## How do I put an agent on a server?

`kdeps run` is the server. To start it with the computer, see [Keep an agent running](/deploy/keep-running). For Docker, Kubernetes or one binary, see [Deploy](/deploy/).

## Where do I put secrets and API keys?

In the encrypted vault (`kdeps secret set NAME`), in `.env`, or in an environment variable, and never in a workflow file. See [Secrets](/workflow/secrets).

## How do I limit what an agent can do?

By default it can do everything. `KDEPS_PERMISSION_MODE=read-only` refuses each tool call and each step that changes something. Put the line in the `.env` file of the project to keep it. See [Limit what the tools can do](/workflow/agent-loop/tools#limit-what-the-tools-can-do).

To make one step wait for a person, give it [`approval:`](/reference/workflow/resources#approval). An approval does not go around the mode: in `read-only`, the step waits for its approval and is then refused. Use `workspace-write` there, and put `approval:` on each step that changes something.

## Can the reply appear while the model writes it?

Yes. Set `model.streaming: true` on the `chat` step, and send the request with `Accept: text/event-stream`. See [Stream the reply](/reference/resources/llm#stream-the-reply).

## Can I use kdeps in a CI pipeline?

Yes. `kdeps export ci` writes the file that checks and tests a project on GitHub or GitLab. See [Work on an agent in a team](/workflow/teams). To run an agent as a step of a pipeline, use the [file source](/reference/workflow/input-sources#file-source): it reads one input, runs one time and stops.

## Where does kdeps keep my data?

In `~/.kdeps`, not in your project. A project gets only what you ask for: the SQLite file of a `databases:` entry, and the vault `secrets.age`. `kdeps clean` shows what is there and its size. See [Your data on disk](/workflow/data-on-disk).
