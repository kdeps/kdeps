---
title: Why kdeps?
description: When kdeps fits and when it does not - cost, hardware, privacy, license, maturity, a comparison with n8n, Dify, LangChain and others, and how to leave again.
searchWords: compare comparison alternative alternatives versus vs n8n dify langflow langchain langgraph crewai zapier pros cons limits limitations disadvantages is it good for production ready mature maturity commercial use license licence cost price hardware lock-in vendor lock in leave stop using
---

# Why kdeps?

kdeps is an open-source runtime for AI workflows and agents. You write the steps as YAML files, and one binary runs them on your own machine. The models can run there too. A new project answers with PyBot, a built-in chatbot with fixed answers, until you pick a model: `kdeps model llama3.2` gives it a real local one.

Its advantage is that the whole agent is a folder of files. You review it in git, you test it with `kdeps test`, and you ship it together with its model as one binary, a container or a bootable ISO.

One `workflow.yaml` runs as an API, a listener, a file job, or a prompt. Each event starts one run. A `chat` with `loop:` is the step where the model picks tools. You pay for the hardware it runs on.

```d2
direction: right

api: "api\nHTTP request" {shape: oval}
listen: "listen\nchat bots, webhooks, websockets" {shape: oval}
file: "file\nstdin or path" {shape: oval}
prompt: "interactive\nterminal prompt" {shape: oval}
W: "workflow.yaml\nDAG, deterministic order"
L: "chat with loop:\nagent: tools, memory"

api -> W
listen -> W
file -> W
prompt -> W
W -> L: "when a step is an agent"
```

## kdeps fits when

- **The data must stay with you.** The model and the workflow run on your hardware, also with no network.
- **The agent must run with no one there.** A schedule or an event starts each run, and you can set [limits](/deploy/operate#limit-the-load) for the time, the tokens and the cost.
- **You want to review the behavior.** The logic is YAML in git. A change is a pull request, and `kdeps test` checks it.
- **You do not want to write the server.** The API, its tokens, the retries, the queue and the rate limits come with kdeps.

## When another tool is better

- **You want to draw the flow in a browser.** kdeps has no visual editor. Use a visual workflow builder.
- **You need hundreds of ready-made integrations.** kdeps has [connectors for common services](/workflow/components#chat-services) and a generic HTTP step. The large builders have more.
- **You need the strongest models.** A small local model makes more mistakes than a large cloud model. kdeps can call a cloud model, but then your data leaves your network and you pay for each call.
- **You need fast answers from a local model, and have no graphics card.** A short answer needs seconds, and an [agent loop](/workflow/agent-loop/) needs minutes.
- **A long run must go on after a crash.** kdeps does not go on with a run by itself. Two things help in a release after 3.48.0: a list with [`resume: true`](/workflow/items#long-lists-that-stop) skips the items that are done when you start it again, and [`kdeps replay`](/workflow/debug#run-the-request-again) repeats a request of `kdeps run --dev` from the step that failed. [Reliability](/reference/reliability#not-covered) says what you must do yourself.
- **Your users sign in with the accounts of your company.** The API of kdeps knows [tokens](/reference/security#a-token-for-each-client), and no single sign-on. Put a proxy that does the sign-in in front of it.
- **Your logic needs a full programming language.** kdeps runs your Python and shell scripts as steps, but the flow is YAML. A code framework gives you more control.
- **You want a large community or a long history.** See [How mature is kdeps?](#how-mature-is-kdeps)

## Before you decide

| Your question | The answer |
| :--- | :--- |
| What does it cost? | kdeps is free, with all its features. You pay for your computer or server, and for a cloud model if you use one. [Some packages](/reference/registry/cli#paid-packages) that other people make have a price. |
| Can I use it in a commercial product? | Yes. The [Apache 2.0 license](https://github.com/kdeps/kdeps/blob/main/LICENSE) permits it. Each model has its own license, so read that one too. |
| What hardware do I need? | A usual computer with macOS, Linux or Windows. kdeps needs no graphics card. The model decides the memory: 4 GB for the smallest language model, 8 GB for [the others that we suggest](/start/local-models#select-a-model). |
| How good is a small local model? | Good for a narrow job, such as sorting messages. [Tests of local models](/reference/model-tests) has the numbers, also the bad ones. |
| What leaves my computer? | The downloads that you ask for, and what a step sends. Prompts go out only when you use a cloud model. kdeps reports nothing unless you say yes. See [What stays local](/start/data-sovereignty#what-stays-local-what-does-not). |
| How many users can it serve? | The model is the limit: a local one answers [a few requests at a time](/reference/start/local-models#parallel-requests), and the others wait. Measure your own agent. With more than one copy of it, [saved sessions are not shared](/workflow/sessions#shared-sessions). |
| Must I write code? | No, but you work with text files and a terminal. An [AI assistant](/workflow/ai-assistant) can write the files. |
| Can I keep the script or the flow that I have? | A script runs as a step, with no change. A flow of another tool must be written again. See [Move a script or a flow to kdeps](/workflow/move-to-kdeps). |

## How kdeps compares

| What you compare | kdeps | Visual workflow builder | Agent framework (code) | Hosted agent platform |
| :--- | :--- | :--- | :--- | :--- |
| You write | YAML files | A flow in a web editor | Python or TypeScript | Settings in a web console |
| The logic lives in | Git | The database of the tool | Git | The servers of the vendor |
| Runs offline with a local model | Yes | If you set it up | If you build it | No |
| Bill for each model call | No, with local models | Depends on the model | Depends on the model | Depends on the plan |
| You install | One binary | An app or a server, with its database | Libraries in your own app | Nothing |
| API server with a queue and tokens | Built in | Built in | You write it or add a server product | Built in |
| A run goes on after a crash | No | Depends on the tool | With some, such as LangGraph | Depends on the vendor |
| Ships with its model as a binary or an ISO | Yes | No | If you build it | No |

Hosted platforms differ: read the page of the vendor for its limits and prices.

### The tools by name

From the documentation of each tool, in January 2027:

| Tool | What it is | Know before you choose |
| :--- | :--- | :--- |
| n8n | A visual workflow builder | Keeps workflows in a database, [SQLite by default](https://docs.n8n.io/deploy/host-n8n/configure-n8n/choose-n8ns-database), and exports them as JSON. To keep them in Git from the editor, you need [a paid plan](https://docs.n8n.io/administer/use-source-control-and-environments). Its [license](https://docs.n8n.io/n8n-community-license/community-license/license-faq) limits what you can offer to your customers. |
| Dify | A visual builder for AI apps | Your own server needs [2 cores and 4 GB of memory](https://docs.dify.ai/en/self-host/deploy/quick-start/docker-compose), and runs PostgreSQL, Redis and a vector database next to Dify. |
| Langflow | A visual builder for AI flows | Has [a desktop app](https://docs.langflow.org/get-started-installation), and keeps flows in [SQLite by default](https://docs.langflow.org/memory). |
| LangChain, LangGraph | Libraries for Python and TypeScript | LangGraph can [save a run and go on after a failure](https://docs.langchain.com/oss/python/langgraph/overview). kdeps cannot. Its server product needs [PostgreSQL and Redis](https://docs.langchain.com/langsmith/agent-server). |
| CrewAI | A Python framework for teams of agents | Agents can be [JSON or YAML files](https://docs.crewai.com/en/concepts/agents) in a Python project. |
| Docker Agent | Agents in YAML files | It gets its models from a provider or [a model server](https://docs.docker.com/ai/docker-agent/local-models/). |

## How mature is kdeps?

kdeps is a small project that changes fast.

- **Age.** The repository is from August 2024, and version 3 from November 2026. A project of version 2 or of an early version 3 does not run on the kdeps of today until you [change its files](/workflow/update-project). `kdeps validate --fix` does most of that.
- **People.** One maintainer writes most of the code. You get help on [GitHub](https://github.com/kdeps/kdeps/discussions), and there is no support contract.
- **Releases.** New releases come often: more than 30 in December 2026. Only the newest one gets [security fixes](https://github.com/kdeps/kdeps/blob/main/SECURITY.md).
- **Promises.** The [stability policy](/reference/stability) says what stays the same and for how long. One release did not obey it: kdeps 3.47 renamed commands at once.

So for an agent that people depend on: keep to one version, run `kdeps test` before each upgrade, and read the [upgrade notes](/reference/upgrade-notes). A [container image or a binary](/deploy/) holds its own kdeps, and does not change when you upgrade.

## If you stop using kdeps

No other tool reads the YAML files of kdeps, so you write the flow again. The rest is yours in usual formats:

| What you have | What you can take with you |
| :--- | :--- |
| Prompts | They are text in `resources/` |
| Scripts and SQL | They run without kdeps. A script in `scriptFile:` is a usual file |
| Data of a `databases:` entry | A SQLite file in `data/` of the project |
| Notes and memory | [Markdown files](/workflow/agent-loop/knowledge) |
| Models | GGUF and llamafile files, which other programs read too |
| Programs that call your agent | They use plain HTTP. Give the new server the same path and the same JSON |
| Keys in the vault | `kdeps secret edit` shows them |

An agent that you built as an image or a binary keeps running: it needs no account and no server of ours. [Uninstall kdeps](/reference/start/installation#remove-kdeps) removes the rest.

## Read next

- [Full text](/reference/start/why-kdeps) - the complete page
- [Quickstart](/workflow/quickstart) - try it in five minutes, with no account and no model download
- [Move a script or a flow to kdeps](/workflow/move-to-kdeps) - from Python, LangChain, n8n or Dify
- [Data sovereignty](/start/data-sovereignty) - your prompts stay on your servers
