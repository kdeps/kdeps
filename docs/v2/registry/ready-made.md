---
title: Ready-made agents
description: Find a ready-made agent, run it with two commands, and make a project of it to change it.
searchWords: start from a ready-made agent change a ready-made agent copy an example customize chatgpt-clone template starter clone fork project from an example kdeps search kdeps install kdeps new --template browse catalog gallery store find an agent use somebody else's agent agents I can download ideas what can I build
---

# Ready-made agents: find, run and change one

You do not have to start from nothing. Other people publish complete agents. You can run one as it is, or make a project of it and change it.

```bash
kdeps install chatgpt-clone
kdeps run chatgpt-clone --dev
```

This one is a chat page with local models, at `http://localhost:16395`. kdeps runs it from any folder.

| You want to | Do this |
| :--- | :--- |
| Find an agent | [`kdeps search`](#find-one) |
| Use it as it is | [`kdeps install NAME`, then `kdeps run NAME --dev`](#install-an-example) |
| Change it | [`kdeps new my-chat --template NAME`](#change-an-example) |

## Find one {#find-one}

Look at the [ready-made agents on kdeps.io](https://kdeps.io/examples), or search in the terminal:

```bash
kdeps search chat
```

With no word, `kdeps search` lists all that is published. Some agents have a price.

In a release after 3.50.0, the list has two groups: the agents to run, and the steps that [`kdeps add`](/workflow/components) puts in a project of yours. You can also give more than one word, such as `kdeps search web page`.

## Run one {#install-an-example}

`kdeps install NAME` downloads the agent, and `kdeps run NAME --dev` starts it. `--dev` makes an API token on the first run. To see its README first, run `kdeps info NAME`.

Each folder of [`examples/`](https://github.com/kdeps/kdeps/tree/main/examples) that is not on kdeps.io installs by its path:

```bash
kdeps install kdeps/kdeps:examples/sql-advanced
```

`kdeps list` shows what is installed. `kdeps uninstall NAME` removes an agent, and stops when the agent has data.

## Change one {#change-an-example}

Do not change the files of an installed agent: `kdeps upgrade` replaces them. Make a project of it, with a name of your own:

```bash
kdeps new my-chat --template chatgpt-clone
cd my-chat
kdeps run --dev
```

This needs a kdeps release after 3.50.0. With 3.50.0 or older, install the agent and copy its folder:

```bash
kdeps install chatgpt-clone
cp -r ~/.kdeps/agents/chatgpt-clone my-chat
cd my-chat
kdeps run --dev
```

With `--template`:

- **What you get:** all the files of the agent, as version 1.0.0 of your project.
- **If you installed the agent before,** kdeps copies that one, with the changes that you made to its files. Its databases and its `.env` stay where they are.
- **Which agents:** each free agent and agency of `kdeps search`. It does not copy a paid package.

[See how the steps fit together](/workflow/see-the-steps) helps you to find the file to change.

## If kdeps does not find it {#not-found}

If your copy of the registry is older than the agent, kdeps downloads the registry again and then installs. Offline it cannot: run `kdeps upgrade --check` when you are online, then install again.

## Read next

- [Make your first agent your own](/workflow/customize) - a role, your own facts, and your own page
- [Share your own agent](/registry/#share-your-own-agent) - with a colleague, or with everybody
- [Registry commands](/reference/registry/cli) - each command and flag
