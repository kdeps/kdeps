---
title: Make a second agent from one that you have
description: Copy an agent to start the next one, with its own name, port and data. Or copy one step, in the same project or from another one.
searchWords: copy duplicate clone fork an agent a project a step second agent same agent for another customer language shop department start from existing reuse a step take a step from another project template of my own two agents share memory saved values mixed up same name cp -r copy folder
---

# Make a second agent from one that you have

You have an agent that works, and you need one that is almost the same: for another language, another customer or another shop. `kdeps copy` makes it. This needs a kdeps release after 3.50.0.

```bash
kdeps copy shop shop-nl
```

```text
Created shop-nl/, an agent of its own with the name shop-nl
Its port is 16396, because 16395 is the port of the first one
Its .env has the same keys and tokens as the first one
Not copied, because it is the data of the first one: data/main.db. To copy it too: --data

Next:
  cd shop-nl
  kdeps run --dev
```

The first agent does not change. In its folder, write `kdeps copy . ../shop-nl`.

| You want to | Do this |
| :--- | :--- |
| Make a second agent | `kdeps copy shop shop-nl` |
| Make a second agent with the same data | [`kdeps copy shop shop-nl --data`](#what-goes-with-it) |
| Add one more agent to an agency | [`kdeps copy agents/greeter agents/closer`](#copy-an-agent-of-an-agency) |
| Make a second step like one that you have | [`kdeps copy llm translate`](#copy-a-step) |
| Use a step of another project | [`kdeps copy invoice --from ../shop`](#take-a-step-from-another-project) |
| Change a ready-made agent | [`kdeps new my-chat --template NAME`](/registry/ready-made#change-an-example) |

## Why not copy the folder?

With `cp -r`, the copy has the same `metadata.name` in `workflow.yaml`. kdeps keeps conversations, [saved values](/reference/workflow/data-access#keep-a-value-for-the-next-run), visitor sessions and usage by that name. So the two agents read and change the data of each other, and a customer of one can get a value of the other.

If you have such a copy, give it a name of its own: [`kdeps rename . NEW`](/workflow/rename-agent) in its folder. `kdeps run` says so when an agent with the same name runs from another folder, and `kdeps run --dev` also when one is in the folder next to it:

```text
  Warning: /home/ann/shop has the name shop too, so the two share what they keep: conversations, saved values, usage. Give this one a name of its own: kdeps rename . NEW
```

## What goes with it {#what-goes-with-it}

| In the copy | Not in the copy |
| :--- | :--- |
| The steps, the components, the tests, the page and all other files | SQLite databases (`.db`, `.sqlite`). `--data` copies them |
| `.env` and the vault `secrets.age`, with the same keys and tokens | Logs, `.bak` files and the packages of `kdeps build` |
| | The git history, `node_modules` and Python environments |

These are new in the copy:

- **The name** is the name of its folder. The title of the page, of the README and of `AGENTS.md` change too, if they were the old name.
- **The version** is 1.0.0.
- **The port** is the next one that no project in the same folder has, and no agent that runs. The address of each agent thus stays the same, whichever you start first. `KDEPS_BIND_PORT` in `.env` becomes a comment.

To give the people of the second agent other tokens, change `KDEPS_API_AUTH_TOKEN` in its `.env`. Stop an agent before you copy its databases: `kdeps copy --data` refuses an agent that runs.

## Copy an agent of an agency {#copy-an-agent-of-an-agency}

In the folder of an [agency](/agencies/), name the folder of an agent. The copy goes in the `agents:` list of `agency.yaml`:

```bash
kdeps copy agents/greeter agents/closer
```

You can also copy the full agency. Its agents then keep their names, because the steps call them by name. If both agencies run on one computer, give the agents of one other names: [`kdeps rename greeter closer`](/workflow/rename-agent#an-agent-of-an-agency) in its folder. That also changes the steps that call the agent.

## Copy a step {#copy-a-step}

In the project folder:

```bash
kdeps copy llm translate
```

```text
Created resources/translate.yaml (a copy of llm)
Added translate to the requires: of response (resources/response.yaml), so it runs first.

Next:
  change what it does: resources/translate.yaml
  read its answer in response: get('translate').message.content
  kdeps validate
Take it back: kdeps undo
```

- To make a different step read it, add `--before STEP`, as with [`kdeps add`](/reference/cli-dev#kdeps-add).
- With no new name, the copy gets a number: `llm2`.
- A copy of the step that gives the answer is in no `requires:`, so it does not run yet. kdeps says so.

## Take a step from another project {#take-a-step-from-another-project}

A step of another project often needs more than its own file. `--from` brings all of it:

```bash
kdeps copy invoice --from ../shop
```

```text
Created resources/invoice.yaml (a copy of invoice of ../shop)
Copied with it: resources/customer.yaml, components/crm, prompts/invoice.txt
Added invoice to the requires: of response (resources/response.yaml), so it runs first.

Next:
  define in workflow.yaml: databases: main (see ../shop/workflow.yaml)
  set in .env: CRM_TOKEN
  invoice runs only for /invoice, which this project does not have: change its validations.routes
  read its answer in response: get('invoice')
  kdeps validate
Take it back: kdeps undo
```

kdeps copies the steps that it reads, the components in `components/` that it calls, and the files that it names. It copies no key and no database: it tells you what to set.

A step, a component or a file that this project already has stays as it is. If the one of the other project is different, kdeps names it after `Kept as they are in this project`. Look at it before you run the agent.

## See also

- [Components](/agencies/components) - one step that more than one project uses, with one file to change
- [Work on an agent in a team](/workflow/teams) - one agent with other settings for a test and for real use
- [Run agents in the background](/workflow/background) - see and stop the agents that run
- [Your data on disk](/workflow/data-on-disk) - what kdeps keeps for each agent
