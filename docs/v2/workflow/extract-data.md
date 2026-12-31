---
searchWords: invoice receipt order form contract cv resume extraction extract fields table rows line items document parser structured data scan
---

# Take data out of documents

::: info Needs a kdeps release after 3.47.0
`harness.output.extract` and `filePaths()` are new. Release 3.47.0 does not have this yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

A supplier sends an invoice as a PDF, a customer sends an order in an email, and you need the number, the date, the total and the rows in a table. This page shows how an agent takes them out, and how you know which documents a person must look at.

With only a prompt and a JSON schema, a model gives a value for every field, also when the document has none: a due date that nobody wrote, or a total with a digit less. With `harness.output.extract`, kdeps looks up each value in the document, reads the numbers and dates itself, and adds up the totals.

| You want | Use |
|---|---|
| To say which values to take out | [`fields`](#an-invoice) |
| The rows of a table | [`fields` in a field](#an-invoice) |
| To know that the amounts are right | [`totals`](#totals-that-add-up) |
| To see which documents need a person | [`complete`, `missing` and `check`](#what-needs-a-person) |
| All files of a folder in one Excel file | [`filePaths()`](#a-folder-of-invoices) |
| A value in the words of the model, such as a summary | [`ownWords: true`](#other-kinds-of-values) |

## An invoice

<div v-pre>

```yaml
# resources/read.yaml
actionId: read
chat:
  model:
    name: ministral3
  context:
    files:
      - invoices/jansen.pdf
  harness:
    output:
      extract:
        fields:
          supplier: the company that sends the invoice
          number: the number of the invoice
          date:
            description: the date of the invoice
            type: date
          due:
            description: the last day to pay
            type: date
            optional: true
          total:
            description: the amount to pay
            type: number
          lines:
            description: what was sold
            fields:
              description: what it is
              quantity: {type: number}
              amount: {type: number}
```

</div>

The document is in `files`, in `prompt`, or in both. A file can be a [PDF](/workflow/pdf), an [Office file](/workflow/office-files), a [saved email](/workflow/zip-and-email), a text file or a picture. The output of the step is:

```json
{
  "complete": true,
  "values": {
    "supplier": "Loodgietersbedrijf Jansen",
    "number": "2026-0193",
    "date": "2026-12-05",
    "due": "2026-12-19",
    "total": 1927.53,
    "lines": [
      {"description": "Arbeid monteur", "quantity": 6, "amount": 408},
      {"description": "Cv-ketel onderhoudspakket", "quantity": 1, "amount": 1150},
      {"description": "Voorrijkosten", "quantity": 1, "amount": 35}
    ]
  },
  "words": {
    "supplier": "Loodgietersbedrijf Jansen",
    "number": "2026-0193",
    "date": "5 december 2026",
    "due": "19 december 2026",
    "total": "1.927,53"
  },
  "missing": [],
  "check": []
}
```

- Each field is `name: what it is`, or a map with the keys below. A good description helps the model more than anything else: "the last day to pay", not "due".
- A value counts only when it is in the document. If the model makes one up, kdeps asks one more time, and then leaves it out.
- `values` has every field. A value that the document does not have is `null`, and a table with no rows is an empty list.
- `words` has the values as the document writes them, so that a person can find them.
- `1.927,53` and `1,927.53` are both `1927.53`. For `1.150`, kdeps looks at the other numbers of the document.
- Dates become `2026-12-05`. The name of the month can be in about 70 languages.

## Totals that add up

The best check on an invoice is the invoice itself: the amounts must add up.

```yaml
        totals:
          total: subtotal + vat
          subtotal: lines.amount
```

`lines.amount` is the sum of a column. Write names with `+` or `-` between them. All of these fields need `type: number`.

- If a total does not add up, kdeps asks for the amounts one more time. If they are still not right, `check` has the reason: `subtotal + vat is 668.28, not 688.28.`
- If one amount is missing, and the document has the number that makes the total add up, kdeps takes it.
- A difference that comes from rounding is no problem.

A row that the model skipped makes the sum wrong, so you see that too.

## What needs a person

`complete` is `true` when nothing is missing and all checks are good. Then a next step can use the values as they are. Else a person looks at the document:

| Field | What it has |
|---|---|
| `missing` | The fields that the document does not have, such as `["due", "lines[2].amount"]`. A field with `optional: true` is never in it. A column that is missing in many rows is there one time: `lines.amount`. |
| `check` | What is not good: `field`, `said` (the words of the model) and `reason` |

<div v-pre>

```yaml
# resources/pay.yaml
actionId: pay
flow:
  requires: [read]
validations:
  skip:
    - "!get('read').complete"
component:
  name: sheet_write
  with:
    file_path: to-pay.xlsx
    rows: ["{{ omit(get('read').values, ['lines']) }}"]
```

</div>

Your own checks go in `check` of a field, or in `rules` for more than one value:

<div v-pre>

```yaml
        fields:
          number:
            description: the number of the invoice
            pattern: '^\d{4}-\d{4}$'
          total:
            type: number
            max: 5000
            message: ask Ann first
          currency: {enum: [EUR, GBP, USD]}
        rules:
          - check: values.due >= values.date
            message: "It is due on {{ values.due }}, before its date."
```

</div>

A rule about a value that is missing says nothing: the value is in `missing` already.

A model can still put a good value in the wrong field: an order number that is the invoice number. A `pattern`, an `enum` and the totals find most of these. For everything that costs money, let a person [approve](/workflow/quality) it.

## A folder of invoices

`filePaths()` lists the files of a folder, and `flow.items` runs the step for each:

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: invoices
  version: 1.0.0
  targetActionId: report
```

```yaml
# resources/read.yaml
actionId: read
flow:
  items: ["{{ filePaths('invoices/*.pdf') }}"]
chat:
  model:
    name: ministral3
  context:
    files: ["{{ item }}"]
  harness:
    output:
      extract:
        fields:
          supplier: the company that sends the invoice
          number: the number of the invoice
          date: {type: date, description: the date of the invoice}
          subtotal: {type: number, description: the amount without tax}
          vat: {type: number, description: the amount of the tax}
          total: {type: number, description: the amount to pay}
        totals:
          total: subtotal + vat
```

```yaml
# resources/report.yaml
actionId: report
flow:
  requires: [read]
component:
  name: sheet_write
  with:
    file_path: invoices.xlsx
    columns: [supplier, number, date, subtotal, vat, total, complete]
    rows: "{{ map(get('read'), merge(#.values, {complete: #.complete})) }}"
```

</div>

One document that is not good does not stop the others: its row has `complete: false`. To read a new file as soon as it comes in, see [Watch for changes](/workflow/watch).

## Other kinds of values

| Key | What it does |
|---|---|
| `type` | `text` (the default), `integer`, `number`, `boolean`, `date`, `time`, `email`, `phone`, `url` or `iban` |
| `enum` | The only values that are good: `enum: [order, invoice, complaint]`. The words need not be in the document. |
| `ownWords` | `true`: the model writes the value, such as a summary. kdeps does not look it up. |
| `many` | `true`: a list of all the values, such as each email address |
| `fields` | The columns of a table: a list with a record for each row |
| `optional` | `true`: it is no problem when the document does not have it |
| `min`, `max` | The limits of a number, a date or a time |
| `pattern`, `country`, `check`, `message` | As in [Collect details in a chat](/workflow/collect-details#only-good-values) |

<div v-pre>

```yaml
        fields:
          skills: {many: true, description: a skill of the person}
          started: {type: date, description: when the last job started}
          drives: {type: boolean, description: does the person have a driving licence?}
          summary: {ownWords: true, description: who this is, in one sentence}
```

</div>

A value that the model must calculate is not in the document, so kdeps leaves it out. Take out what is there and calculate in a step: for "30 days net", take `days: {type: integer}` and write <span v-pre>`{{ formatDate(dateAdd(get('read').values.date, get('read').values.days, 'days')) }}`</span>.

## Day or month first

`03/04/2027` is 3 April or 4 March. If the document has another date such as `25/04/2027`, kdeps knows. If nothing shows it, kdeps takes the day first, and `check` says so. When you know how your documents write it, say it:

```yaml
      extract:
        dates: mdy        # month first; dmy is day first
        fields:
```

## Long documents

A short document takes one question. kdeps reads a long table in parts of about 40 lines and puts the rows together, so that no answer is too long for the model or for `model.timeout`. When a part still takes too long, kdeps asks for each half of it.

`note` tells the model something about all the documents: `note: The supplier is never De Kade BV, that is us.`

## Scans and pictures

A photo of a receipt goes to a [model that can see](/workflow/pictures). There is no text to look the values up in, so `check` has only your own rules and the totals. If you can, use a scan with text in it, or read the text first with [`ocr_pdf` or `ocr_image`](/workflow/pictures) and give it to `prompt`.

## Test it with no model

In an [eval](/workflow/testing), the mock of the step has the values. Your limits, rules and totals apply to them:

```yaml
# workflow.yaml
evals:
  - name: a wrong total is not complete
    request: {method: POST, path: /invoice}
    mock:
      read: {number: 2026-0193, subtotal: 100, vat: 21, total: 131}
    assert:
      status: 200
      body:
        contains: subtotal + vat is 121, not 131.
```

## Which model

`ministral3` (3 billion parameters) reads invoices in several languages and simple emails well. `llama3.2` (1 billion) is faster. It reads a tidy invoice, but it puts more values in the wrong field and misses what is in a sentence. With `totals` and `pattern`, you see when that happens.

If the text always has the same form, you may not need a model: see [Get values out of a text](/workflow/extract-text).

## Read next

- [LLM resource](/reference/resources/llm#data-from-a-document) - every key of `extract`
- [Get values out of a text](/workflow/extract-text) - email addresses, amounts and patterns, with no model
- [Combine and clean tables](/workflow/tables) - find an invoice that came two times
- [Collect details in a chat](/workflow/collect-details) - when a person gives the values one by one
