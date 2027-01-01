---
title: What is kdeps?
description: kdeps is an open-source runtime for AI workflows and agents. You write the steps as YAML files, and one binary runs them on your own machine, with models that run there too.
searchWords: getting started introduction intro overview what is kdeps about
---

# What is kdeps?

kdeps is an open-source runtime for AI workflows and agents. You write the steps as YAML files, and one binary runs them on your own computer or server. The models can run there too, so your data stays on your machine. A new project answers with PyBot, a built-in chatbot with fixed answers, until you pick a model: `kdeps model llama3.2` gives it a real local one.

```text
an event starts a run  ->  the steps run  ->  the answer goes out
```

| Part | Examples |
| :--- | :--- |
| An event | An API request, a chat message, a new file, a schedule |
| The steps | Checks, model calls, tools, HTTP requests, SQL, your scripts |
| The answer | JSON, a chat message, an email, a file |

## What you can make

- **An API.** A program sends a question and gets JSON back. The [Quickstart](/workflow/quickstart) makes one.
- **A chat bot** on Telegram, Slack, Discord or WhatsApp. See [Chat bots](/workflow/chat-bots).
- **A job that runs with no one there.** It runs on a schedule, or when a page, a news feed or a folder changes. See [Run on a schedule](/workflow/watch#run-on-a-schedule) and [Watch for changes](/workflow/watch).
- **An assistant that uses tools.** The model reads files, runs commands and calls APIs, inside limits that you set. See [Agent loop](/workflow/agent-loop/).

## Start

1. [Install kdeps](/start/installation) - one command, no administrator rights.
2. [Do the quickstart](/workflow/quickstart) - a working agent in about five minutes.
3. [Make that agent your own](/workflow/customize) - its role, its model, its page and what it knows.
4. [Do a tutorial](/tutorials/) - build a useful agent from an empty folder, one step at a time.
5. [Put your agent online](/deploy/online) - a server, a web address, and a token for each person.

To try kdeps before you write something, run a ready-made agent. [kdeps.io](https://kdeps.io/examples) has more of them:

```bash
kdeps install chatgpt-clone      # a private chat page
kdeps run chatgpt-clone --dev    # then open the address that it prints
```

## Find an answer

| Your question | Read |
| :--- | :--- |
| Does kdeps fit my task, and what does it cost? | [Why kdeps?](/start/why-kdeps) |
| Can I bring my Python script or my n8n flow? | [Move a script or a flow to kdeps](/workflow/move-to-kdeps) |
| How do I change the model? | [Change the model](/workflow/customize#change-the-model), [Choose a model](/start/local-models) |
| How do I add a step that fetches something? | [Look something up](/workflow/customize#look-something-up), [Find a component](/workflow/components) |
| Can an AI assistant write it for me? | [Build an agent with an AI assistant](/workflow/ai-assistant) |
| How do I build an agent for my task? | [Find a guide](/workflow/#find-a-guide) |
| What does this error mean? | [Troubleshooting](/reference/troubleshooting) |
| How do I share it? | [Share your own agent](/registry/#share-your-own-agent) |
| How do I update kdeps? | [Update kdeps](/start/installation#update-or-remove) |

The [FAQ](/reference/faq) has more.

## The words you need

The quickstart explains each word when you need it. This table is for a later look.

| Word | Meaning |
| :--- | :--- |
| Project | A folder with a `workflow.yaml` file and a `resources/` folder. |
| Workflow | The steps of a project, and the order they run in. |
| Resource | One step, in its own YAML file: a model call, an HTTP request, a SQL query, a script. |
| Agent | What you make with kdeps: a project that gets an event, runs its steps and gives an answer. |
| Agent loop | A model step with `loop:`. The model calls tools until the task is done or a limit stops it. |
| Component | A ready-made step that you call by name, such as `http_request` or `sql`. |
| Listener | The part that starts a run for each event, such as a chat message or a new file. |

The [Glossary](/reference/glossary) has every term.

## Why people use it

- **It runs on your hardware.** Models can run on your own computer, with no account. Nothing leaves your network unless a step sends it.
- **It has no bill for each call.** kdeps is open source, and a local model costs the electricity that it uses.
- **You can review it.** The logic is YAML in git. The steps run in a fixed order, and checks run before the model.
- **It ships as one unit.** The same files become a container image, one binary with the model inside, or a bootable ISO.

kdeps is not the best tool for each task. It has no visual editor, and a small local model makes more mistakes than a large cloud model. [Why kdeps?](/start/why-kdeps) says when another tool is better.

You can also use a cloud model, such as Claude or GPT. That is one setting on your machine.

## Read next

- [Why kdeps?](/start/why-kdeps) - when a workflow is the correct tool
- [Concepts](/start/concepts) - the parts of a project and how data moves
- [Examples](/examples/) - complete projects that you can copy
