---
title: Tutorials
description: Build a useful kdeps agent from an empty folder, one step at a time. Each tutorial ends with an agent that works and tests that need no model.
searchWords: tutorial tutorials guide walkthrough step by step learn course lesson edit a file which editor make a file notepad textedit nano
---

# Tutorials

Each tutorial builds one useful agent from an empty folder. You write each file, run the agent after each step, and see the result before you continue.

| Tutorial | What the agent does | You start it with | You need |
| :--- | :--- | :--- | :--- |
| [Page summarizer](/tutorials/page-summary) | Reads a web page and returns a summary | A command | `llama3.2`, 1.1 GB |
| [Ticket sorter](/tutorials/ticket-desk) | Sorts the messages of customers, and keeps them in a list with the urgent ones first | A command for each message | `ministral3`, 3.2 GB |
| [News digest](/tutorials/news-digest) | Sends you the news by email each morning | Nothing: it has a schedule | `ministral3`, 3.2 GB, and an email account that is not from Microsoft |
| [Notes helper](/tutorials/notes-helper) | Answers questions from a folder of notes, and can write a note | A command | `qwen3.5:4b`, 3.9 GB, and time: an answer takes minutes |
| [Telegram bot](/tutorials/telegram-bot) | Answers the customers of a shop, and remembers each chat | A chat message | `llama3.2`, 1.1 GB, and a Telegram account |

Start with the page summarizer: it is the shortest. Then do the one that you need.

**To answer questions on a web page,** you need no tutorial: [give the agent of the Quickstart your own facts](/workflow/customize#your-own-facts). The agents of these tutorials have no web page.

## Before you start

- Do the [Quickstart](/workflow/quickstart). It installs kdeps and shows the commands that these tutorials use.
- Have free disk for the model of the tutorial, which kdeps downloads one time.

On a computer with 4 processor cores and no graphics card, `llama3.2` and `ministral3` answer in 1 to 30 seconds. To use a different model, run `kdeps model NAME` in the project folder. See [Local models](/start/local-models).

## How to do the steps {#how-to}

- **Start a new project.** Stop the agent that still runs with `Ctrl+C`, and leave its folder with `cd ..`. If not, the new agent gets a different port, and the commands of the tutorial reach the old agent.
- **Make a file.** The first line of each block is its name, for example `resources/fetch.yaml`. In the project folder, make and open it with these commands:

  ::: code-group

  ```bash [macOS]
  touch resources/fetch.yaml
  open -e resources/fetch.yaml
  ```

  ```bash [Linux]
  nano resources/fetch.yaml
  ```

  ```powershell [Windows (PowerShell)]
  notepad resources\fetch.yaml
  ```

  :::

  Notepad asks if it must make a new file: select **Yes**. Make the file `.env` in the same way. A name that starts with a dot is hidden: Finder does not show it, but `ls -a` does.
- **Change a file.** When a block has the name of a file that you have, replace all the text of the file. Only a block with `(add to the end)` or `(change this line)` keeps the rest.
- **Run a command.** `kdeps` commands work in the project folder. A `curl` command works in each folder. In a release after 3.50.0, [`kdeps ask`](/workflow/ask-your-agent) can replace it: `kdeps ask question="Where is the key?"`.
- **Send your own text.** Use no `'` in it, as in `can't`: it ends the text of the command. If the terminal then shows only `>` or `quote>`, press `Ctrl+C`.
- **You see a different result?** Run `kdeps validate`. It names the file, the line and the correction. Then see [Troubleshooting](/reference/troubleshooting).

On Windows, select the tab **Windows (PowerShell)** of a `curl` command. Git Bash and WSL use the tab **macOS or Linux**. See also [Errors in PowerShell on Windows](/reference/troubleshooting#errors-in-powershell-on-windows).

## What each tutorial shows

| Subject | Tutorial |
| :--- | :--- |
| Read a web page and give it to a model | [Page summarizer](/tutorials/page-summary) |
| Get JSON with fixed fields from a model | [Ticket sorter](/tutorials/ticket-desk) |
| Keep rows in a database | [Ticket sorter](/tutorials/ticket-desk) |
| Two routes in one project | [Ticket sorter](/tutorials/ticket-desk) |
| Run on a schedule | [News digest](/tutorials/news-digest) |
| Read a news feed and send an email | [News digest](/tutorials/news-digest) |
| Skip a step | [News digest](/tutorials/news-digest) |
| Let a model call tools, and limit what the tools can do | [Notes helper](/tutorials/notes-helper) |
| Keep a conversation | [Notes helper](/tutorials/notes-helper), [Telegram bot](/tutorials/telegram-bot) |
| Answer a chat message | [Telegram bot](/tutorials/telegram-bot) |
| Give a fixed answer when a step fails | [Telegram bot](/tutorials/telegram-bot) |
| Test with no model | All five |

## Read next

- [Examples](/examples/) - complete projects that you can copy
- [Workflow](/workflow/) - what a workflow has and how a run starts
- [Resources](/workflow/resources) - each type of step
