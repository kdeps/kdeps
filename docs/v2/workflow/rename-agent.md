---
title: Give an agent another name
description: Rename an agent or move its folder, and keep its conversations, saved values and usage. Or get that data back after you changed the name by hand.
searchWords: rename agent change name of agent new name metadata.name move folder moved project lost data after rename conversations gone saved values gone memory lost mv folder rename agency rename agent of an agency wrong name typo
---

# Give an agent another name

kdeps keeps what an agent saves by its name or by its folder. With another name in `workflow.yaml`, the agent starts with nothing: its conversations and saved values are still on the disk, but it does not find them. `kdeps rename` changes the name and takes everything along. This needs a kdeps release after 3.50.0.

```bash
kdeps rename shop store
```

```text
The agent shop is now store
Its folder shop is now store
Came along: saved values, 12 conversations, usage, its versions for kdeps undo
Take it back: kdeps rename store shop
```

| You want to | Do this |
| :--- | :--- |
| Rename an agent and its folder | `kdeps rename shop store`, in the folder above it |
| Rename the agent of this folder | [`kdeps rename . store`](#in-its-own-folder) |
| Move an agent to another folder | `kdeps rename shop ../work/shop` |
| Get the data back after a change by hand | [`kdeps rename --from shop`](#by-hand) |
| Rename an agent of an agency | [`kdeps rename greeter closer`](#an-agent-of-an-agency) |
| Rename a step | [`kdeps rename llm answer`](/reference/cli-dev#kdeps-rename) |

Stop the agent first: kdeps does not rename an agent that runs. Start it again after the change.

## What changes {#what-changes}

- **The name** in `workflow.yaml` (or `agency.yaml`), and the folder. The title of the page, of the README and of `AGENTS.md` change too, if they were the old name.
- **What kdeps keeps for it** goes to the new name: [saved values](/reference/workflow/data-access#keep-a-value-for-the-next-run), [conversations](/workflow/conversations), the values of [visitors](/workflow/sessions), [reminders](/workflow/later), lists that [stopped](/workflow/items#long-lists-that-stop), [feedback](/workflow/feedback), what its [listeners](/workflow/input-sources) have seen, the memory of its chats, its versions for [`kdeps undo`](/workflow/undo) and its [usage](/workflow/usage). A limit for a month in `deploy.limits` goes on with the tokens that it used.
- **Its settings** below `agents:` in `~/.kdeps/config.yaml`.

The version, the port, `.env`, the vault and the databases in the folder stay as they are.

If kdeps has data of a different agent with the new name, it changes nothing and tells you. That agent can be one that you deleted. Choose another name, or delete the data with the command that kdeps prints.

### Change these yourself {#by-you}

| You use | After the new name |
| :--- | :--- |
| [Claude, Cursor or another app](/workflow/use-in-apps) that starts the agent | Run `kdeps export mcp --for APP --save` again, and remove the old entry in the app |
| A [service](/deploy/keep-running) that starts it with the computer | Put the new folder in the service |
| Docker or Docker Compose | A new build has the new name, and the names of its volumes too. Keep the old name there, or [copy the volumes](/deploy/docker#keep-the-data) |
| A package that you published | The new name is a new package. The old one stays |

## In its own folder {#in-its-own-folder}

```bash
kdeps rename . store
```

The folder keeps its name, because your terminal is in it. kdeps prints the command that renames the folder too:

```text
The folder keeps its name, because you are in it. To change that too: cd .. && kdeps rename shop store
```

## You changed it by hand {#by-hand}

**The name.** `kdeps run` says so, each time it starts, until you get the data or delete it:

```text
  Warning: this agent was shop before, and what it kept by that name is not here: saved values, conversations. Get it: kdeps rename --from shop. Or delete it: kdeps clean values/shop.json chats/shop
```

Stop the agent, and run the first command in its folder. If the agent saved something by its new name in the meantime, the data of the old name takes its place. Conversations of both stay. What kdeps replaced goes to a folder `~/.kdeps/before-rename-DATE/`, and you can delete that.

**The folder.** After `mv shop store`, the next `kdeps run` gets the data by itself:

```text
  This agent was in /home/ann/shop before. Came along: its versions for kdeps undo, feedback
```

kdeps knows the earlier name and folder of an agent that ran with a release after 3.50.0. For an older one, run `kdeps rename --from shop` yourself. Write the earlier folder as a path if it was not next to this one: `kdeps rename --from ~/old/shop`.

## An agent of an agency {#an-agent-of-an-agency}

In the folder of an [agency](/agencies/), use the name of the agent:

```bash
kdeps rename greeter closer
```

The steps of the other agents that call it, `targetAgentId` and the `agents:` list then have the new name too. kdeps lists a line that it cannot change, such as an `agent:` step with an expression in `name:`.

`kdeps rename my-agency team` renames the agency, and its agents keep their names.

## Two agents with one name

If another folder has an agent with the old name too, such as a copy that you made with `cp -r`, kdeps cannot tell whose data it is. It stays with the other agent. To take it, run the command that kdeps prints: it has `--data`.

## See also

- [Make a second agent from one that you have](/workflow/copy-agent)
- [Your data on disk](/workflow/data-on-disk) - what kdeps keeps, and where
- [Go back after a change](/workflow/undo)
