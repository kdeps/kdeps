---
title: Ready-made agents
description: Find a ready-made agent, run it with two commands, and make a copy to change the model, the tone, the language or the port.
searchWords: start from a ready-made agent change a ready-made agent copy an example customize chatgpt-clone template starter clone fork project from an example kdeps search kdeps install kdeps new --template browse catalog gallery store find an agent use somebody else's agent agents I can download ideas what can I build keep my changes after an upgrade update new version of an agent other model other language tone another port two copies original go back
---

# Ready-made agents: find, run and change one

You do not have to start from nothing. Other people publish complete agents. You can run one as it is, or make a copy and change it.

```bash
kdeps install chatgpt-clone
kdeps run chatgpt-clone --dev
```

This one is a chat page with local models, at `http://localhost:16395`. kdeps runs it from any folder.

| You want to | Do this |
| :--- | :--- |
| Find an agent | [`kdeps search`](#find-one) |
| Use it as it is | [`kdeps install NAME`, then `kdeps run NAME --dev`](#install-an-example) |
| Change it | [Make a copy, and change that](#change-an-example) |

## Find one {#find-one}

Look at the [ready-made agents on kdeps.io](https://kdeps.io/examples), or search in the terminal:

```bash
kdeps search chat
```

With no word, `kdeps search` lists all that is published. Some agents have a price.

In a release after 3.50.0, the list has two groups: the agents to run, and the steps that [`kdeps add`](/workflow/components) puts in a project of yours. You can also give more than one word, such as `kdeps search web page`.

## Run one {#install-an-example}

`kdeps install NAME` downloads the agent, and `kdeps run NAME --dev` starts it. `--dev` makes an API token on the first run.

Before you install, read its README with `kdeps info NAME`. The part **You need** gives the size of the model, the memory, and the programs or accounts. The first start downloads the model: wait for `Server ready!`.

Each folder of [`examples/`](https://github.com/kdeps/kdeps/tree/main/examples) that is not on kdeps.io installs by its path:

```bash
kdeps install kdeps/kdeps:examples/sql-advanced
```

`kdeps list` shows what is installed. `kdeps uninstall NAME` removes an agent, and stops when the agent has data.

## Change one {#change-an-example}

Do not change the files of an installed agent: `kdeps upgrade` replaces them. Make a copy in a folder of your own, and change that:

::: code-group

```bash [macOS or Linux]
kdeps install chatgpt-clone
cp -r ~/.kdeps/agents/chatgpt-clone my-chat
cd my-chat
kdeps history --save original
kdeps run --dev
```

```powershell [Windows (PowerShell)]
kdeps install chatgpt-clone
Copy-Item -Recurse $HOME\.kdeps\agents\chatgpt-clone my-chat
cd my-chat
kdeps history --save original
kdeps run --dev
```

:::

`kdeps history --save original` keeps the files as they are now, so that you can always [go back](#go-back).

Keep `kdeps run --dev` open. It loads each file that you save. Use a second terminal for the commands below, in the same folder. [Step 6 of the Quickstart](/workflow/quickstart#_6-change-it) shows how to open a file.

| You want | Do this |
| :--- | :--- |
| A better or a faster model | [`kdeps model ministral3`](#another-model) |
| Another tone or language, or your own facts | [Change the text for the model](#tone-and-language) |
| Your own files, in `ask-documents` | [Put them in the folder `docs`](/workflow/answer-from-documents#a-folder-of-documents) |
| Your own folders, in `sort-email` | [Change the list in `resources/sort.yaml`](/workflow/sort-email#folders) |
| Another title or color of the page | [Edit `public/index.html`](/workflow/customize#change-the-page) |
| Another port, or two copies | [Change `portNum`](#port-and-name) |
| The agent as it was | [`kdeps undo`](#go-back) |
| The new version of the agent | [Take it, and keep your changes](#new-version) |

To see which file does what, run [`kdeps map`](/workflow/see-the-steps). The README of most agents has a part **Change it** too.

In a release after 3.50.0, one command makes the copy, with a name of its own: `kdeps new my-chat --template chatgpt-clone`. It works for each free agent and agency of `kdeps search`. If you installed the agent before, it copies that one, with the changes that you made to its files. Databases and `.env` stay where they are.

### Another model {#another-model}

```bash
kdeps model ministral3
```

This changes each step that asks a model. `kdeps model --list` shows the names.

If answers take minutes on a computer without a graphics card, a cloud model is faster. It costs money, and your questions and the files that the agent reads go to its provider:

```bash
kdeps model claude-sonnet-5-5
kdeps validate                  # names the API key that it needs
```

Two kinds of agents are different:

- **`chatgpt-clone`:** select the model on the page.
- **Agents with a table "Settings" in the README,** such as `frontdesk-agency`: write the setting in the file `.env`, for example `FRONTDESK_MODEL=ministral3`. Then start the agent again. For a cloud model, write its API key there too. A setting that ends in `_ASK_MODEL` is for questions, the slowest part: its model must call tools, so `llama3.2` does not work there.

### Another tone or language {#tone-and-language}

The text that tells the model how to answer is in the folder `resources`, in the file of the step that asks the model. `kdeps map` shows that step as `asks the model`. Change the text, save the file and ask again. Write what you want in short sentences:

```text
You are Nora, who helps the customers of a tea shop.
Answer in Dutch, in at most two sentences.
We are open from Tuesday to Saturday, 10:00 to 18:00.
```

`llama3.2` makes more mistakes in other languages than English. In a test in Dutch it gave wrong opening hours. Use `ministral3` there. For more facts than some lines, use [a text file](/workflow/customize#your-own-facts).

`ask-documents` has no such text. [Add a `note:`](/workflow/answer-from-documents#tone-and-language) there.

### Another port, or two copies {#port-and-name}

The port is `portNum:` in `workflow.yaml`. Stop the agent with `Ctrl+C` and start it again: a new port does not work before that. For one run only, use `kdeps run --dev --port 8080`.

You can run two copies at the same time, such as one for each subject. Give each copy a name and a port of its own in `workflow.yaml`:

```yaml
# workflow.yaml (part)
metadata:
  name: my-chat
deploy:
  apiServer:
    portNum: 16420
```

With the same name, two copies share their saved values and the memory of their chats.

### Go back after a change {#go-back}

| You want | Run |
| :--- | :--- |
| The files before the last change | `kdeps undo` |
| The agent as you got it | `kdeps undo original` |
| To see each line that you changed | `kdeps history original` |

Your `.env` and your documents stay as they are. An agent that you start without `--dev`, such as `sort-email`, keeps no version of each change: run `kdeps history` after a change that works. See [Go back after a change](/workflow/undo).

### Take a new version, and keep your changes {#new-version}

Your copy stays as it is when the published agent gets a new version. `kdeps upgrade --check` names the installed agents that have one. To use it:

1. Run `kdeps history original` in your copy, and keep the list of your changes on the screen.
2. Run `kdeps upgrade chatgpt-clone`, and make a second copy with another folder name.
3. Make your changes in the new copy. Copy your own files to it, such as `.env` and the folder `docs`.
4. Try the new copy, then delete the old one.

If you did change the files of the installed agent, `kdeps upgrade` keeps each of them as `NAME.bak`, next to the new file.

## If kdeps does not find it {#not-found}

If your copy of the registry is older than the agent, kdeps downloads the registry again and then installs. Offline it cannot: run `kdeps upgrade --check` when you are online, then install again.

## Read next

- [Make your first agent your own](/workflow/customize) - a role, your own facts, and your own page
- [Share your own agent](/registry/#share-your-own-agent) - with a colleague, or with everybody
- [Registry commands](/reference/registry/cli) - each command and flag
