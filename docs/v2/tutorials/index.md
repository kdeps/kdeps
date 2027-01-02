---
title: Tutorials
description: Build a useful kdeps agent from an empty folder, one step at a time. Each tutorial ends with an agent that works and tests that need no model.
searchWords: tutorial tutorials guide walkthrough step by step learn course lesson
---

# Tutorials

Each tutorial builds one useful agent from an empty folder. You write each file, run the agent after each step, and see the result before you continue. These agents have no web page: a command, a schedule or a chat message starts them. For a page that answers questions about your own work, [give the agent of the Quickstart your own facts](/workflow/customize#your-own-facts).

| Tutorial | What you build | What starts a run | Model |
| :--- | :--- | :--- | :--- |
| [Page summarizer](/tutorials/page-summary) | An API that reads a web page and returns a summary | An HTTP request | llama3.2, 1.1 GB |
| [Ticket sorter](/tutorials/ticket-desk) | An API that sorts the messages of customers and saves them in a database | An HTTP request | ministral3, 3.2 GB |
| [News digest](/tutorials/news-digest) | A job that sends you the news of a feed by email each morning | A schedule | ministral3, 3.2 GB |
| [Notes helper](/tutorials/notes-helper) | An API that answers questions from a folder of notes. The model decides which files to read | An HTTP request | qwen3.5:4b, 3.9 GB |
| [Telegram bot](/tutorials/telegram-bot) | A help desk bot that remembers each chat | A chat message | llama3.2, 1.1 GB |

Do them in this order. Each one uses what the one before it shows.

## Before you start

- Install kdeps. See [Installation](/start/installation).
- Do the [Quickstart](/workflow/quickstart). It shows the commands that these tutorials use.
- Have free disk for the model of the tutorial. kdeps downloads it one time, and then it runs with no network.

On a computer with 4 processor cores and no graphics card, `llama3.2` and `ministral3` answer in 1 to 30 seconds. The notes helper needs minutes for each answer, because its model calls tools. To use a different model, run `kdeps model NAME` in the project folder. See [Local models](/start/local-models).

## On Windows

Use PowerShell, not the Command Prompt (`cmd.exe`), and select the tab **Windows (PowerShell)** of a `curl` command. Git Bash and WSL use the tab **macOS or Linux**. Make `.env` and the YAML files with an editor such as Notepad, not with `echo`: see [Errors in PowerShell on Windows](/reference/troubleshooting#errors-in-powershell-on-windows).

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
