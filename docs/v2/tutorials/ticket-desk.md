---
title: Build a ticket sorter
description: Build a kdeps agent from an empty folder that sorts the messages of customers with a model, saves them in a SQLite database and lists them.
---

# Build a ticket sorter

Build an API for a support desk. It gets the message of a customer, a model sorts the message, and a database keeps it. A second route lists the tickets, with the urgent ones first.

```text
POST /tickets {"message": "..."} -> sort -> save -> answer
GET  /tickets                    -> list -> answer
```

**Needs:** kdeps, and 3.2 GB of free disk for the model `ministral3`. Steps 1 and 2 need no model. You need no database server.

## 1. Make the project and its database

If an agent still runs, stop it with `Ctrl+C`, and leave its folder with `cd ..`. [How to do the steps](/tutorials/#how-to) shows how to make the files on your computer.

```bash
mkdir ticket-desk
cd ticket-desk
mkdir resources
mkdir db
```

The workflow file has one route with two methods. The `databases:` block gives the project a SQLite file of its own:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: ticket-desk
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /tickets
        methods: [GET, POST]
databases:
  main:               # the connectionName of the sql steps
    setup: db/        # the SQL files that make the tables
```

Write the SQL file that makes the table. kdeps runs it one time:

```sql
-- db/001-tickets.sql
CREATE TABLE tickets (
  id INTEGER PRIMARY KEY,
  message TEXT NOT NULL,
  category TEXT NOT NULL,
  urgent INTEGER NOT NULL DEFAULT 0,
  summary TEXT NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## 2. List the tickets

Start with the route that needs no model. The step `list` reads the table. It runs only for `GET /tickets`:

```yaml
# resources/list.yaml
actionId: list
validations:
  methods: [GET]
  routes: [/tickets]
component:
  name: sql
  with:
    connectionName: main
    query: "SELECT * FROM tickets ORDER BY urgent DESC, id DESC LIMIT 50"
```

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [list]
apiResponse:
  response: "{{ output('list').data }}"
```

Start the project:

```bash
kdeps run --dev
```

kdeps makes the database and prints the routes:

```text
  Database main: data/main.db (ran db/001-tickets.sql)

Routes:
  GET /tickets
  POST /tickets
```

In a second terminal, ask for the list. It is empty:

::: code-group

```bash [macOS or Linux]
curl http://localhost:16395/tickets \
  -H "Authorization: Bearer $(kdeps config --token)"
```

```powershell [Windows (PowerShell)]
curl.exe http://localhost:16395/tickets `
  -H "Authorization: Bearer $(kdeps config --token)"
```

:::

```json
{
  "success": true,
  "data": []
}
```

## 3. Sort a message with the model

Stop the server with `Ctrl+C`. The step `sort` asks the model for three fields. The `schema:` block makes the model answer with JSON, and kdeps checks the answer against it:

<div v-pre>

```yaml
# resources/sort.yaml
actionId: sort
validations:
  methods: [POST]
  routes: [/tickets]
  required: [message]
chat:
  model:
    name: ministral3
  context:
    prompt: |
      Sort this message from a customer.
      category is one of: billing, bug, question.
      urgent is true if the customer cannot work.
      summary is one short sentence.

      Message: {{ get('message') }}
  harness:
    output:
      schema:
        type: object
        properties:
          category: {type: string, enum: [billing, bug, question]}
          urgent: {type: boolean}
          summary: {type: string}
        required: [category, urgent, summary]
```

</div>

The output of this step is the JSON object itself. A later step reads a field with `get('sort').category`. You start it after step 4, which saves the answer.

## 4. Save the ticket

The step `save` writes one row and returns it. Each `$1` to `$4` gets a value from `params:`, so the text of a customer is never a part of the SQL:

<div v-pre>

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [sort]
validations:
  methods: [POST]
  routes: [/tickets]
component:
  name: sql
  with:
    connectionName: main
    query: >-
      INSERT INTO tickets (message, category, urgent, summary)
      VALUES ($1, $2, $3, $4) RETURNING *
    params:
      - "{{ get('message') }}"
      - "{{ get('sort').category }}"
      - "{{ get('sort').urgent }}"
      - "{{ get('sort').summary }}"
    format: row
```

</div>

Replace the text of the last step. For a `POST`, the steps `sort` and `save` run and `list` does not. For a `GET`, only `list` runs. `??` takes the first value that is there:

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [save, list]
apiResponse:
  response: "{{ output('save') ?? output('list').data }}"
```

</div>

Use `output()` here. `output('save')` reads only the output of the step `save`, and gives `nil` when the step did not run.

Check the files and start the project again. `kdeps validate` also tries the SQL of the setup files and of the steps:

```bash
kdeps validate
kdeps run --dev
```

Send a message:

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/tickets \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"message":"The export button gives an error and I cannot send my invoices."}'
```

```powershell [Windows (PowerShell)]
'{"message":"The export button gives an error and I cannot send my invoices."}' | curl.exe -X POST http://localhost:16395/tickets `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

The reply is the row that the database saved. SQLite keeps `true` as `1`. The words of `summary` come from the model:

```json
{
  "success": true,
  "data": {
    "id": 1,
    "message": "The export button gives an error and I cannot send my invoices.",
    "category": "bug",
    "urgent": 1,
    "summary": "Export button fails, preventing invoice sending",
    "created_at": "2026-12-29T18:48:27Z"
  }
}
```

Ask for the list again with the `curl` command of step 2. It now has this ticket.

The first start downloads the model. On a computer with 4 processor cores and no graphics card, an answer takes about 6 seconds.

If the model answers with a category that is not in the list, the step `sort` fails and nothing is saved.

::: tip Why not the smaller model
This step needs `ministral3`. In a test with 15 messages, it gave the correct category for each one. The smaller `llama3.2` (1.1 GB) gave the correct category for 9 of them, and it sorted the message above as `billing`.
:::

[Sort messages into categories](/workflow/categories) shows how to count the tickets of each category.

## 5. Test it with no model

An eval is a test of the workflow. Add two evals to the end of `workflow.yaml`. The second one gives the step `sort` a fixed answer, saves the ticket, then asks for the list as the same client:

```yaml
# workflow.yaml (add to the end)
evals:
  - name: rejects an empty message
    request: {method: POST, path: /tickets, body: {}}
    assert: {status: 400}

  - name: saves a sorted ticket and lists it
    request:
      method: POST
      path: /tickets
      body: {message: "I paid twice this month."}
    mock:
      sort: {category: billing, urgent: false, summary: The customer paid twice.}
    assert:
      status: 200
      body:
        jsonPath:
          - path: $.data.category
            equals: billing
    then:
      - request: {path: /tickets}
        assert: {status: 200, body: {contains: The customer paid twice.}}
```

```bash
kdeps test
```

```text
  PASS  rejects an empty message (400, 4ms)
  PASS  saves a sorted ticket and lists it (200, 17ms)

2 passed, 0 failed
```

`kdeps test` uses a new, empty database. The tickets in `data/main.db` stay as they are.

## What you made

| File | What it does |
| :--- | :--- |
| `workflow.yaml` | Names the route, the database and the evals |
| `db/001-tickets.sql` | Makes the table |
| `resources/sort.yaml` | Asks the model for the category, the urgency and a summary |
| `resources/save.yaml` | Saves the ticket |
| `resources/list.yaml` | Reads the tickets |
| `resources/answer.yaml` | Makes the JSON reply |

## Next steps

- Sort the emails of a mailbox, and not only the messages that you send. See [Answer each new email](/workflow/resources/email#answer-each-new-email).
- Send a message to your team for each urgent ticket. See [Connectors](/workflow/resources/connectors).
- Add a route for one ticket, such as `/tickets/:id`. See [Store data](/workflow/databases).
- Check each field of the request. See [Validation](/workflow/validation).
- Do the next tutorial: [Build a news digest](/tutorials/news-digest).
