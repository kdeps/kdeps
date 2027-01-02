---
description: Ask your agent a question from the terminal, with no curl, no token and no JSON. Chat with it, send a file, call another route, and use it in a script.
searchWords: kdeps ask send a request test my agent try it talk to my agent chat in the terminal question command line client curl without json call a route send a file upload from terminal pipe stdin script follow-up conversation session
---

# Ask your agent in the terminal

Use `kdeps ask` to try your agent after a change, to chat with it, or to call it from a script. Start the agent, then write your question:

```bash
kdeps run --background
kdeps ask "What can you do?"
```

```text
Everyday things: cooking, travel, money, tech, health questions, plans, and a chat when you want one.
model: pybot
```

kdeps knows the address, the token and the fields of your agent. You write no `curl` command and no JSON.

This needs a kdeps release after 3.50.0.

| You want to | Do this |
| :--- | :--- |
| Ask one question | `kdeps ask "What can you do?"` |
| Chat | [`kdeps ask`](#chat) |
| Fill in more than one field | [`kdeps ask city=Paris days=3`](#give-more-than-one-field) |
| Send a file | [`kdeps ask invoice.pdf`](#send-a-file) |
| Call another route | [`kdeps ask /orders/42`](#call-another-route) |
| Go on with a conversation | [`kdeps ask "Shorter" --session ada`](#go-on-with-a-conversation) |
| Use the answer in a script | [`kdeps ask "..." > answer.txt`](#use-it-in-a-script) |
| Get the `curl` command | [`kdeps ask "..." --curl`](#get-the-curl-command) |

## Before you start

The agent must run: in another terminal with `kdeps run --dev`, or [in the background](/workflow/background) with `kdeps run --background`. It needs an `apiServer` with a route.

`kdeps ask` asks the agent of the current folder. In another folder, it asks the only agent that runs, and prints its name. To name one, add `--agent` with a name or a port of `kdeps running`.

## Chat

With no question, `kdeps ask` opens a chat in the terminal. An empty line ends it:

```text
$ kdeps ask
Asking my-agent at http://localhost:16395. Write a question. An empty line or Ctrl+D ends.

> Hello
Hi there, what do you need?
model: pybot

>
```

All questions are in one [session](/workflow/sessions), so an agent that keeps the conversation knows what you asked before. If the chat step has [`streaming: true`](/reference/resources/llm#stream-the-reply), you see the words when the model writes them.

If a route needs more than one field, or not a text, `kdeps ask` asks you for each required field one time.

## Give more than one field

Write `FIELD=VALUE` for each field:

```bash
kdeps ask city=Paris days=3
```

- **The names** come from `validations:` and from what the steps read. Press Tab to see them.
- **The types** come from the rules. For a field with `type: integer`, kdeps sends a number, and a text gives an error before the request.
- **A text with no name** goes in the one field for a text. If there are two such required fields, give their names.
- **`FIELD=@FILE`** sends the text in a file. For a text that starts with `@`, write `@@`.
- **A list** takes the same field again: `tag=red tag=blue`.

If a field is missing, the error has the command with each required field.

## Send a file

Give the path of the file. If the route has one field for a file, you do not need its name:

```bash
kdeps ask invoice.pdf
kdeps ask invoice=invoice.pdf note="Paid in cash"
```

A field takes a file when a rule has `type: file`, or when a step reads it as one. See [Files in a request](/workflow/input-sources).

If the agent answers with a file, kdeps saves it in the current folder and prints its name. It does not write over a file that is there. To choose the name, use `--output offer.pdf`.

## Call another route

If the agent has more than one route, put the address first:

```bash
kdeps ask /orders/42
kdeps ask /orders/42 --method DELETE
kdeps ask "/search?q=tea"
```

kdeps chooses the route for you when only one route can take your values. If it cannot choose, it lists a command for each route.

In Git Bash on Windows, write two slashes: `kdeps ask //orders/42`. Git Bash changes an argument with one slash to a folder.

For a route with [`background: true`](/workflow/long-requests), kdeps waits for the run and prints its answer. Ctrl+C stops the run.

## Go on with a conversation

Each `kdeps ask` with a question is a new conversation. To go on with one, give it a name:

```bash
kdeps ask "Give me a recipe with leeks" --session dinner
kdeps ask "And without cheese?" --session dinner
```

The name is for you only. The id of the session comes from the name and the token of your agent, so nobody can guess it. The agent must keep the conversation itself: see [Sessions](/workflow/sessions).

## Use it in a script

```bash
kdeps ask "Three names for a cat" > names.txt
cat notes.txt | kdeps ask - > summary.txt
kdeps ask city=Paris days=3 --json | jq .data
```

- **The answer** goes to stdout. If the answer has one of the fields `answer`, `message`, `reply`, `text`, `summary` or `result`, that is its text, and the other fields go to stderr. If it has none of them, kdeps prints the fields as JSON.
- **`--json`** prints all that the API answers, also for an error.
- **`-`** is the text that comes in on a pipe. You can write `q=-` too.
- **The exit code** is `1` when the agent answers with an error.
- **`--data`** sends your own JSON body: `kdeps ask /quote --data @quote.json`.

## Get the curl command

To call the agent from a program, start with the command that `kdeps ask` would send:

```bash
$ kdeps ask city=Paris days=3 --curl
curl -X POST http://localhost:16395/quote \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" -d '{"city":"Paris","days":3}'
```

It sends nothing. In PowerShell, the command has the form that PowerShell needs. [Call your agent from a program](/workflow/call-your-agent) has the same in Python and JavaScript.

## Ask an agent on another computer

Go to the folder of its project, because the project names the routes and the fields. Put the token that you got for that agent in `AGENT_TOKEN`:

```bash
export AGENT_TOKEN="the token of that agent"
kdeps ask "What can you do?" --url https://agent.example.com
```

kdeps does not send the token of your own computer to another address.

## When it does not work

| Message | What to do |
| :--- | :--- |
| `the agent of this folder does not run` | Start it: `kdeps run --background` |
| `has no API to ask` | The agent [waits for events](/workflow/input-sources). Try it with one event: `kdeps run --event @event.json` |
| `more than one agent runs` | Add `--agent` with one of the names |
| `more than one route takes this` | Put the address of the route first |
| `What each step returned: kdeps replay --show` | A step failed. [Look at what each step returned](/workflow/debug) |
| `runs with an older kdeps` | Stop the agent, and start it again |

## Read next

- [Run agents in the background](/workflow/background) - start an agent and get the terminal back
- [Make a web page for your agent](/workflow/web-page) - a form for people who have no terminal
- [Call your agent from a program](/workflow/call-your-agent) - curl, Python and JavaScript
- [Test a workflow](/workflow/testing) - ask the same questions again after each change
