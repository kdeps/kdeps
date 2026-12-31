---
title: Tutorials
description: Build a useful kdeps agent from an empty folder, one step at a time. Each tutorial ends with an agent that works and tests that need no model.
searchWords: tutorial tutorials guide walkthrough step by step learn course lesson
---

# Tutorials

Each tutorial builds one useful agent from an empty folder. You write each file, run the agent after each step, and see the result before you continue.

| Tutorial | What you build | What starts a run |
| :--- | :--- | :--- |
| [Page summarizer](/tutorials/page-summary) | An API that reads a web page and returns a summary | An HTTP request |
| [Ticket sorter](/tutorials/ticket-desk) | An API that sorts the messages of customers and saves them in a database | An HTTP request |
| [News digest](/tutorials/news-digest) | A job that sends you the news of a feed by email each morning | A schedule |
| [Notes helper](/tutorials/notes-helper) | An API that answers questions from a folder of notes. The model decides which files to read | An HTTP request |
| [Telegram bot](/tutorials/telegram-bot) | A help desk bot that remembers each chat | A chat message |

Do them in this order. Each one uses what the one before it shows.

## Before you start

- Install kdeps. See [Installation](/start/installation).
- Do the [Quickstart](/workflow/quickstart). It shows the commands that these tutorials use.
- Have free disk for the models. kdeps downloads a model one time, and then it runs with no network. The page summarizer and the Telegram bot use `llama3.2` (1.1 GB). The ticket sorter and the news digest use `ministral3` (3.2 GB), because the small model makes too many errors there. The notes helper uses `qwen3.5:4b` (3.9 GB), because its model must call tools.
- Know the waiting time on a computer with no graphics card. With 4 processor cores, `llama3.2` and `ministral3` answer in 1 to 30 seconds. The notes helper needs minutes for each answer.

To use a different model, run `kdeps model NAME` in the project folder. See [Local models](/start/local-models).

## On Windows

The tutorials work in PowerShell, also in Windows PowerShell 5.1. Three things are different there:

- **`curl` commands.** Select the tab **Windows (PowerShell)** of the command. It uses `curl.exe` and sends the body on stdin, because PowerShell changes the quotes of a JSON text that is an argument. When an agent starts, kdeps also prints the command in this form.
- **The `.env` file and the YAML files.** Make them with an editor, such as Notepad or VS Code. Do not make `.env` with `echo ... > .env`: Windows PowerShell 5.1 writes a file that kdeps cannot read, and kdeps says `could not read .env`.
- **Git Bash and WSL.** Use the commands of the tab **macOS or Linux**.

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
