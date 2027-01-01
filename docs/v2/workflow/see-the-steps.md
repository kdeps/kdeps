---
title: See how the steps fit together
description: Show the steps of an agent, what each one does, where it is and which step reads which, as a list, a diagram in the README or a picture.
searchWords: diagram graph flowchart mermaid svg picture visualize workflow map steps overview understand project which step reads dependencies architecture documentation unused step dead step
---

# See how the steps fit together

An agent is a folder of small files, and the order of its steps is in none of them. `kdeps map` reads the files and shows the whole. This page needs a kdeps release after 3.48.0.

```bash
kdeps map
```

```text
my-agent 1.0.0
AI agent powered by kdeps

Starts with: POST /api/v1/chat, the web page /
Steps, in the order they run:
  llm       asks the model pybot  resources/llm.yaml:2
            only for POST /api/v1/chat
            read by response
  fetch     calls http_request    resources/fetch.yaml:2
            no step reads its result
  response  gives the answer      resources/response.yaml:2
            only for POST /api/v1/chat
            reads llm
            runs after fetch
```

Here `fetch` runs for nothing: no step reads what it gives. Nothing runs when you look, and you need no key and no model.

| You want | Run |
|---|---|
| The steps of a project that is not in this folder | `kdeps map path/to/project` |
| The steps of an agent that you installed | `kdeps map invoice-extractor` |
| A diagram in the README | [`kdeps map --output README.md`](#draw-the-steps-in-the-readme) |
| A picture for a document or a presentation | [`kdeps map --output steps.svg`](#make-a-picture) |
| One step, and each line that names it | [`kdeps explain llm`](#look-at-one-step) |
| The data for a program | `kdeps map --format json` |

## Read the list

| Line | What it says |
|---|---|
| `reads llm` | An expression of the step reads the result of `llm` |
| `runs after fetch` | `fetch` is in the `requires:` of the step, and the step does not read it |
| `read by response` | `response` reads the result of the step |
| `no step reads its result` | This is normal for a step that sends or saves something. For a model or a request, it is work that nobody uses |
| `only for POST /a`, `not when ...` | The routes, the methods and the `skip:` of its [`validations:`](/workflow/validation) |
| `one time for each of ...` | The step has [`items:`](/workflow/items) |
| `waits for the yes of a person` | The step has an [`approval:`](/workflow/approvals) |
| `its model can call ...` | The steps that a chat gives to its model as [tools](/workflow/tools) |

The steps below `Steps that never run` are in the project, and no other step names them in `requires:`. Add the name there, or take the step away with `kdeps remove`.

An [agency](/agencies/) has one list for each agent. `Called by` names the steps that call the agent.

## Draw the steps in the README

```bash
kdeps map --output README.md
```

kdeps adds a diagram at the end of the file. GitHub, GitLab and other places that know [Mermaid](https://mermaid.js.org) draw it. Move the block to the place that you want. The next time, kdeps writes the diagram again in that place, and the rest of the file stays as it is.

To see in a pull request that the diagram is old, add this line to the checks of the project:

```bash
kdeps map --output README.md --check
```

It writes nothing, and it fails when the steps are no longer those of the diagram.

## Make a picture

```bash
kdeps map my-agency/ --output steps.svg
```

![The steps of an agency: one agent takes the request, and its steps call three other agents](/charts/steps-of-an-agency.svg)

Open the file in a browser, or put it in a document. Purple boxes ask a model, orange boxes call another agent, yellow boxes wait for a person, and green boxes give the answer. A dashed arrow is a call of an agent or of a tool.

## Look at one step

`kdeps explain` with the name of a step says the same about that step, and each line of the project that names it. Look at it before you change what a step gives:

```bash
kdeps explain llm
```

```text
llm is a step of this project (resources/llm.yaml): it asks the model pybot. A later step reads its reply with get('llm').message.content.
  only for POST /api/v1/chat
  read by response
  named in workflow.yaml:53; resources/response.yaml:6, 17, 19
```

An editor can do this too: with [`kdeps lsp`](/reference/editors#go-to-a-step), `F12` on `get('llm')` opens the step `llm`.

## Read next

- [Debug on your computer](/workflow/debug) - what each step gave in a run
- [Execution flow](/workflow/execution-flow) - how kdeps finds the order of the steps
- [`kdeps map`](/reference/cli-dev#kdeps-map) - each flag
