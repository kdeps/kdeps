---
searchWords: question table spreadsheet excel csv sheet sql text-to-sql natural language query ask data analytics report total count average revenue sales orders database postgres mysql sqlite numbers wrong made up
---

# Ask questions about your tables

::: info Needs a kdeps release after 3.47.0
`harness.output.query` is new. Release 3.47.0 does not have this yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

"How much did we sell in March?" "Which customer has the most orders?" The answers are in a CSV file, an Excel file or a database. This page shows how an agent answers such questions in words, with the right numbers.

A model that reads a table cannot count it or add it up, and a long table does not fit in a prompt. With `harness.output.query`, the model only writes a query. kdeps runs the query, checks it, and gives the rows to the model to put them into words. The output has the query and the rows too, so you can see where a number comes from.

| You want | Use |
|---|---|
| Answers from CSV or Excel files | [Ask a file](#ask-a-file) |
| Answers from a database | [`connection`](#ask-a-database) |
| Answers from records of your workflow, such as an API | [`from`](#records-of-the-workflow) |
| To say what a column or a word means | [`about`, `note` and `examples`](#explain-your-tables) |
| To keep columns or rows away from the model | [`tables`, `hide` and `onlyRows`](#what-the-model-sees) |

## Ask a file

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: sales-questions
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /ask
        methods: [POST]
resources:
  - actionId: ask
    validations:
      required: [question]
    chat:
      model:
        name: ministral3
        timeout: 5m
      context:
        prompt: "{{ get('question') }}"
      harness:
        output:
          query: [data/orders.csv, data/customers.xlsx]
  - actionId: answer
    flow:
      requires: [ask]
    apiResponse:
      response:
        answer: "{{ get('ask').answer }}"
        query: "{{ get('ask').query }}"
        check: "{{ get('ask').check }}"
```

</div>

::: code-group

```bash [macOS or Linux]
kdeps run workflow.yaml --dev
curl -X POST http://localhost:16395/ask \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"question": "What is the total amount of paid orders of customers in Berlin?"}'
```

```powershell [Windows (PowerShell)]
kdeps run workflow.yaml --dev
'{"question": "What is the total amount of paid orders of customers in Berlin?"}' | curl.exe -X POST http://localhost:16395/ask `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

The answer has the query that made it:

```json
{
  "answer": "The total amount of paid orders for customers in Berlin is 3605.95.",
  "query": "SELECT SUM(amount) AS total_amount FROM orders WHERE status = 'paid' AND customer_id IN (SELECT customer_id FROM customers WHERE city = 'Berlin')",
  "check": []
}
```

- Each file is a table with the name of the file, and each other sheet of a workbook is a table with its own name. It reads `.csv`, `.tsv`, `.xlsx`, `.ods`, `.json`, `.jsonl`, `.yaml`, `.toml` and `.xml` files.
- An amount such as `€ 1.234,50` is a number, and a date such as `19-9-2026` or `5 Dec 2026` is a date. If nothing shows whether `03/04/2026` has the day or the month first, `check` says so. Then set `dates: dmy` or `dates: mdy`.
- `Paid` and `paid` are the same text in a file.
- For a file from an upload, write <code v-pre>query: "{{ get('file') }}"</code>.

## The output

| Field | Meaning |
|---|---|
| `answer` | The answer in words. |
| `found` | `false`: the tables do not have the answer, or the model wrote no query that works. |
| `query` | The query that gave the rows. |
| `rows`, `columns` | The rows of the query, and the names of the columns in their order. |
| `count`, `more` | How many rows there are, and whether the query has more than `rows` allows. |
| `check` | What a person should look at. It is empty when nothing is strange. |
| `tries` | How many queries the model wrote. |

kdeps looks at each query before you get the answer:

- If a query has an error, the model gets the error and advice, such as the table that has the column. It then writes another query, up to `tries` times.
- If a query looks for `status = 'Berlin'`, and Berlin is a city, the model gets that as advice.
- If the question names a value such as "paid", and the query does not use it, the model writes the query again. It also does so for "how many orders" without a count, for "per city" without a group, and for a percentage of only the rows that the query picked.
- If no row has the text that the query looks for, `check` says so: `No row has country = 'Poland'.`
- If the answer in words has a number that is not in the rows, the model writes the answer again. If it is still wrong, `answer` has the rows themselves. If there are more rows than one, the answer must also name each of them.
- With no rows, more than 20 rows, or more than one row with three columns or more, `answer` has the rows and not the words of the model. A small model makes mistakes with those.

When the model wrote its last query and something is still strange, you get the rows, and `check` says what is strange. A query can still count the wrong thing, such as all orders when you mean paid orders. Show the query to people who can read it, and use [`note` and `examples`](#explain-your-tables) for the words of your company.

## Ask a database

Give the name of a database in place of files, not its address. It is a name in [`databases:`](/workflow/databases) of the workflow, or in `sql_connections` of `config.yaml`:

<div v-pre>

```yaml
# resources/ask.yaml
actionId: ask
chat:
  context:
    prompt: "{{ get('question') }}"
  harness:
    output:
      query:
        connection: shop
        tables: [orders, customers]
        hide: [customers.email, customers.phone]
```

</div>

- It works with SQLite, PostgreSQL, MySQL and SQL Server.
- Only a query that reads can run. It cannot read a table that is not in `tables`, or a column in `hide`.
- For a server that other people use, also give kdeps a user that can only read these tables. The database then refuses everything else.
- A model can look at up to 30 tables. If the database has more, name the ones to use in `tables`.
- For a large table, kdeps looks at the first 1000 rows to tell the model what is in it.

## Records of the workflow

`from` takes the records of another step, by the name of the table. Use it for the answer of an API, or for only the rows that a person may see:

<div v-pre>

```yaml
# resources/ask.yaml
actionId: ask
flow:
  requires: [load]
chat:
  context:
    prompt: "{{ get('question') }}"
  harness:
    output:
      query:
        from:
          orders: "{{ filter(get('load').rows, .customer_id == get('customer')) }}"
```

</div>

The model can then not read the orders of another customer, whatever the question says. The output of an `sql` step is a table too: <code v-pre>orders: "{{ get('load') }}"</code>.

## Explain your tables

The names of columns do not say everything. Tell the model what your company knows:

<div v-pre>

```yaml
# resources/ask.yaml
actionId: ask
chat:
  context:
    prompt: "{{ get('question') }}"
  harness:
    output:
      query:
        files: data/orders.csv
        about:
          amount: in euros, with VAT
          orders.status: open means that the customer did not pay yet
        note: Revenue is the amount of the paid orders.
        examples:
          - question: What was our revenue in May 2026?
            query: SELECT SUM(amount) AS revenue FROM orders WHERE status = 'paid' AND date >= '2026-05-01' AND date < '2026-06-01'
```

</div>

An example helps the most: write down a question that went wrong, with the right query.

## What the model sees

For each question, the model gets the names of the tables and columns, the kind of each column, the lowest and highest number and date, and the texts of a column that has up to 12 of them and repeats them, such as a status or a city. It does not get names or addresses that are in one row only. To put the answer into words, it gets the rows of the query.

| Key | Effect |
|---|---|
| `tables` | A query can read only these tables. |
| `hide` | The columns do not exist for the model and for the query. |
| `onlyRows: true` | The model does not see the rows, and there is no `answer`. |

This matters for a model in the cloud. A local model sends nothing to another computer.

## Show a table or a chart

The rows are records, so [`toTable`](/workflow/reports) and [`chart()`](/workflow/charts) take them as they are:

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [ask]
apiResponse:
  response:
    answer: "{{ get('ask').answer }}"
    table: "{{ toTable(get('ask').rows, get('ask').columns) }}"
```

</div>

## When there is no answer

`found` is `false` when no column has what the question asks for. `notFound` is the answer then:

```yaml
query:
  files: data/orders.csv
  notFound: I only know our orders. Ask the sales team.
```

## Which model

We asked 21 questions about two CSV files, on a computer with 4 cores and no graphics card:

| Model | Right | Time for a question |
|---|---|---|
| `ministral3` | 20 of 21 | 15 to 50 seconds |
| `llama3.2` | 14 of 21 | 3 to 11 seconds |

- `ministral3` had one question that ran out of time, because the computer did other work. We changed kdeps after the first questions that went wrong, so your own questions can do worse.
- `llama3.2` is good for one table and one condition. Of its 7 wrong results, 6 had a warning in `check`. One did not: the five largest orders, sorted by the wrong column.
- For questions that join tables or that have a period, use `ministral3` or a larger model.

## Test it

In [`kdeps test`](/workflow/testing), the mock of the step is the query. kdeps runs it over your files, so the test finds a renamed column:

```yaml
evals:
  - name: total of the paid orders
    request: {method: POST, path: /ask, body: {question: How much is paid?}}
    mock: {ask: "SELECT SUM(amount) AS total FROM orders WHERE status = 'paid'"}
    assert: {status: 200, body: {contains: "22572.85"}}
```

`NONE` is the mock for a question without an answer.

## See also

- [Combine and clean tables](/workflow/tables) for a query that you write yourself, and for `table_query` in an agent loop
- [Answer from your own documents](/workflow/answer-from-documents) for questions about texts
- [Store data](/workflow/databases) for a database of the agent
- [LLM resource](/reference/resources/llm#an-answer-from-tables) for all keys
