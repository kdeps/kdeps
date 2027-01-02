# kdeps workflow

A workflow is the list of steps that kdeps runs for each event. An event arrives, the steps run in a fixed order, and kdeps returns the result. A project has one workflow.

```text
event -> steps in requires: order -> result
```

## What a workflow has

```text
my-agent/
  workflow.yaml      # the name, how a run starts, the last step
  resources/         # one YAML file for each step
```

- `workflow.yaml` names the project and says how a run starts. Its `targetActionId` names the step that makes the result.
- Each file in `resources/` is one step. kdeps calls a step a resource.
- A step names the steps that it needs with `requires:`. kdeps finds the order.

`kdeps new my-agent` makes these files. The [Quickstart](/workflow/quickstart) explains each one.

## How a run starts

| Start | In `workflow.yaml` | Use it for |
| :--- | :--- | :--- |
| HTTP request | `deploy.apiServer` with `routes:` | An API for a program or a web page |
| Event | `deploy.input.listen` | A chat bot, a webhook, a new file, a news feed |
| One file | `deploy.input.sources: [file]` | A job that reads a file and stops |
| Terminal | `deploy.input.sources: [interactive]` | A prompt where each line is one run |

See [Input sources](/workflow/input-sources).

If no step has `chat:`, kdeps downloads no model and starts no model server, so the API is ready at once. If a step has `chat:`, `kdeps run` downloads and starts each local model before the server is ready.

## Who can reach the server

- **The API needs a token.** `/health` and the pages of a `webServer` do not.
- **Other computers in the network can reach the server.** To keep it on this computer, set `hostIp: "127.0.0.1"` under `apiServer`.

[Security](/reference/security) has the rest, such as the token of the management routes.

## The commands

```bash
kdeps run --dev      # run the project; load it again when you save a file
kdeps validate       # check the files; names the file, the line and the correction
kdeps test           # run the evals; needs no model
kdeps run --plan     # show what a run starts and which hosts it can call
```

## Find a guide

| The agent | Guides |
| :--- | :--- |
| Runs on a schedule, or when something changes | [Run on a schedule](/workflow/watch#run-on-a-schedule), [Watch for changes](/workflow/watch) |
| Stores data | [Store data](/workflow/databases) |
| Chats and sends messages | [Chat bots](/workflow/chat-bots), [Answer emails](/workflow/answer-emails), [Use an Outlook or Microsoft 365 mailbox](/workflow/outlook-mail), [GitHub issues and pull requests](/workflow/github), [Collect details in a chat](/workflow/collect-details), [Reminders and follow-ups](/workflow/later), [Letters and emails to a list](/workflow/letters), [Calendars and appointments](/workflow/calendar), [Work in any language](/workflow/languages) |
| Answers from your own data | [Answer from your own documents](/workflow/answer-from-documents), [Ask questions about your tables](/workflow/ask-tables), [Read a whole website](/workflow/websites) |
| Reads and makes files | [Excel, Word and PowerPoint files](/workflow/office-files), [Google Sheets](/workflow/google-sheets), [PDF files](/workflow/pdf), [Make a report](/workflow/reports), [JSON, XML, YAML and other data files](/workflow/data-files), [Markdown and web pages](/workflow/markdown-html), [Charts and graphs](/workflow/charts), [QR codes and barcodes](/workflow/qr-codes), [Zip files and saved emails](/workflow/zip-and-email), [Pictures and photos](/workflow/pictures), [Recordings, transcripts and subtitles](/workflow/recordings), [Files on a server](/workflow/file-servers) |
| Calls a service on the web | [Use an API from its documentation](/workflow/use-an-api) |
| Writes and changes texts | [Summaries of documents](/workflow/summaries), [Write texts to your rules](/workflow/write-texts), [Correct spelling and grammar](/workflow/correct-texts), [Translate texts and files](/workflow/translations), [Compare two versions](/workflow/compare), [Get values out of a text](/workflow/extract-text), [Slugs, file names and tidy text](/workflow/text-forms) |
| Sorts, scores and matches | [Sort your email](/workflow/sort-email), [Sort messages into categories](/workflow/categories), [Find the themes in feedback](/workflow/themes), [Score and rank a list](/workflow/score), [Match two lists](/workflow/match-lists), [Take data out of documents](/workflow/extract-data), [Tasks and decisions from a meeting](/workflow/meeting-tasks) |
| Works with lists and values | [Lists of records](/workflow/lists), [Combine and clean tables](/workflow/tables), [Money, units and durations](/workflow/amounts), [Deadlines, working days and opening hours](/workflow/deadlines), [Email addresses, phone numbers and names](/workflow/contact-details), [Places, distances and addresses](/workflow/places), [Web addresses](/workflow/web-addresses), [Ids, hashes, signatures and tokens](/workflow/ids-and-signatures) |

[Find a component](/workflow/components) lists the ready-made steps.

## Work on your agent

| You want to | Read |
| :--- | :--- |
| Give each route its own steps and answer | [More than one route](/workflow/route-restrictions#one-answer-for-each-route) |
| Keep a key out of the files | [Secrets and API keys](/workflow/secrets) |
| See mistakes while you type | [Set up your editor](/reference/editors) |
| Find a fault | [Debug on your computer](/workflow/debug), [See how the steps fit together](/workflow/see-the-steps) |
| Take back a change | [Go back after a change](/workflow/undo) |
| Start the next agent from this one | [Make a second agent from one that you have](/workflow/copy-agent) |
| Rename an agent and keep its data | [Give an agent another name](/workflow/rename-agent) |
| Check it with no model | [Test a workflow](/workflow/testing) |
| Get better answers | [Find the better model or prompt](/workflow/compare-models), [Hear when an answer is wrong](/workflow/feedback), [Read what people ask your agent](/workflow/conversations) |
| Ask a person before a step | [Approvals](/workflow/approvals) |
| Ask it something from the terminal | [Ask your agent in the terminal](/workflow/ask-your-agent) |
| Keep it running with the terminal closed | [Run agents in the background](/workflow/background) |
| Let other people use it | [Make a web page](/workflow/web-page), [Put a chat button on your website](/workflow/chat-button), [Show it with a link](/workflow/share), [Put it online](/deploy/online) |
| Give it away, or sell it | [Share your own agent](/registry/#share-your-own-agent), [Sell your agent](/registry/sell) |
| Know how many people it can serve | [Find out how many people your agent can serve](/workflow/how-many-people) |
| See what it uses and keeps | [Usage and cost](/workflow/usage), [Your data on disk](/workflow/data-on-disk) |

## Read next

- [Workflow quickstart](/workflow/quickstart) - a chat API with two steps, from the install
- [Resource catalog](/workflow/resources) - the kinds of step
- [Execution flow](/workflow/execution-flow) - how kdeps finds the order
- [workflow.yaml](/workflow/configuration) - the fields of the file
