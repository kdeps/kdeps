---
searchWords: match matching reconcile reconciliation link lookup vlookup fuzzy join entity resolution record linkage same different names payments invoices customers products catalogue catalog suppliers addresses master data
---

# Match two lists

::: info Needs a kdeps release after 3.48.0
`harness.output.match` and `closest()` are new. Release 3.48.0 does not have these yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

The bank writes `BAKKERIJ VD MEER UTRECHT INV 2291`, and your customer is `Bakkerij Van der Meer B.V.`. A café orders `Loo roll 2 ply pack of 48`, and you sell `Toilet paper 2-ply 48 rolls`. This page shows how to find the right entry of a list for each text.

A model that gets both lists in one prompt is not good at this. In a test with 24 payments and 25 customers, `llama3.2` just counted: it gave payment 1 to customer 1, payment 2 to customer 2, and so on. With `harness.output.match`, the model does a smaller job. For each text, kdeps looks up the 10 entries that are most alike, and the model chooses one of them, or none.

| You want | Use |
|---|---|
| The customer of each payment | [`match`](#match-payments-with-customers) |
| Only invoices with the same amount | [`same`](#fields-that-must-be-the-same) |
| Each invoice for one payment | [`once`](#each-entry-one-time) |
| Names that differ only a little, with no model | [`closest()`](#without-a-model) |
| Two tables with the same number or email address | [`joinTables()`](/workflow/tables#put-two-tables-together) |
| One of a few fixed categories | [Sort messages into categories](/workflow/categories) |

## Match payments with customers

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: payments
  version: "1.0.0"
  targetActionId: result
resources:
  - actionId: find
    chat:
      model:
        name: ministral3
        timeout: 5m
      context:
        prompt: bank payments, and the customers who can have made them
      harness:
        output:
          match:
            from: "{{ fromCSV(file('payments.csv')) }}"
            field: text
            to: "{{ fromCSV(file('customers.csv')) }}"
            toField: [name, city]
  - actionId: result
    flow:
      requires: [find]
    apiResponse:
      response: "{{ get('find').items }}"
```

</div>

The prompt says what the two lists are. `kdeps run workflow.yaml` prints the payments in their own order, each with its customer:

```json
[
  {
    "nr": 6,
    "text": "IBM Corp",
    "match": {"id": "C07", "name": "International Business Machines Corporation", "city": "New York"},
    "alike": 0.38,
    "closest": [],
    "check": []
  },
  {
    "nr": 21,
    "text": "Visser Schilderwerken",
    "match": null,
    "alike": 0,
    "closest": [
      {"id": "C13", "name": "De Boer Dakwerken", "city": "Leiden"},
      {"id": "C23", "name": "Kuipers Keukens", "city": "Assen"},
      {"id": "C10", "name": "Müller Maschinenbau GmbH", "city": "Köln"}
    ],
    "check": []
  }
]
```

`from` and `to` are lists of records or lists of texts. `from` can also be one text, such as the question of a visitor. `field` and `toField` say which fields the model reads. Without them, it reads the field with the longest texts, and the log says which one.

Each item has the fields of its record, and these:

| Field | What it is |
|---|---|
| `match` | The entry of `to`, or `null` when none is the same thing. |
| `alike` | How alike the two are written, from 0 to 1. A low number can still be right, as for `IBM`. |
| `closest` | For an item with no match: up to three entries for a person to look at, the most alike first. |
| `check` | What a person must look at, such as two entries with the same text. |

The output of the step also has these fields:

| Field | What it is |
|---|---|
| `left` | The entries of `to` that no text matches, such as the customers who did not pay. |
| `matched`, `total` | How many items have a match, and how many items there are. |
| `check` | What a person must know about the whole list. |

A table with the two numbers next to each other:

<div v-pre>

```yaml
response: "{{ toCSV(map(get('find').items, {payment: .nr, customer: .match?.id})) }}"
```

</div>

## Fields that must be the same

A payment belongs to an invoice with the same amount. kdeps compares the amounts, and the model sees only the invoices that fit:

<div v-pre>

```yaml
match:
  from: "{{ fromCSV(file('payments.csv')) }}"
  field: text
  to: "{{ fromCSV(file('invoices.csv')) }}"
  toField: customer
  same: {amount: total}
  once: true
```

</div>

- `same: {amount: total}` is for a field `amount` in `from` that has the name `total` in `to`. `same: currency` is for a field with the same name in both, and `same: [currency, year]` for two of them.
- `€ 1.250,00` and `1250` are the same amount. Capital letters do not count.
- An item with no entry that fits has no match, and its `check` says so. The model gets no question for it.

## Each entry one time

Without `once`, two texts can have the same match, such as two payments of one customer. With `once: true`, each entry goes to one text. When two texts choose the same entry, the one that is written most alike gets it, and the other one chooses again from the rest.

## Long lists

For each text, the model sees only the entries that are written most alike: 10 of them, or the number in `shortlist`. So a list of 10,000 products takes as long as a list of 100. This has one limit: when a list is longer than `shortlist`, an entry with no parts of words in common with the text is not there for the model.

- Give the other names a field of their own, and read both: `toField: [name, also_called]`. kdeps then finds `Garbage sacks` under `Bin bags`.
- `shortlist: 20` finds more, and is slower. A small model can also make more mistakes with a long list. In our test, `ministral3` had 26 of 30 right with 10 entries and 24 of 30 with all 40.

## Without a model

`closest()` is an expression. It gives the entry that is written most like a text, and it takes no time:

<div v-pre>

```yaml
closest('Jansen advies bv', customers, 'name')                 # {id: 'C04', name: 'Janssen Advies', ...}
closest('Jansen', customers, ['name', 'city'], {least: 0.3})   # null when nothing is alike enough
closest('blu pen', ['Red pen', 'Blue pen'])                    # Blue pen
closest('blu pen', ['Red pen', 'Blue pen'], {most: 2})         # [{match: 'Blue pen', alike: 0.68}, ...]
```

</div>

It knows typing errors, short forms, another order of the words, accents, and initials such as `IBM`. It does not know that a `Loo roll` is `Toilet paper`. It always gives something that is a little alike, so set `least`, such as `0.3`, and look at the result for some texts that you know.

## How good is it?

We wrote three sets of texts and decided on the right entries ourselves, before the test. The model did not see them. Some texts have no entry in the list. This is on a computer with 4 processors and no graphics card:

| | 24 payments, 25 customers | 30 order lines, 40 products | 28 questions, 99 products | For each text |
|---|---|---|---|---|
| `ministral3` | 23 right, 1 wrong | 26 right, 1 wrong | 28 right | 3 to 5 seconds |
| `closest()` with `least: 0.3`, no model | 21 right | 14 right | 20 right | no time |
| `llama3.2` | 15 right, 1 wrong | 10 right, 8 wrong | 9 right, 2 wrong | 1 second |

The other texts of a model got no match, though one is there.

- Use `ministral3` or a larger model. `llama3.2` is too small for this: `closest()` is faster and better.
- A text with no match is easy to see, and `closest` often has the right entry. A wrong match is not easy to see. Let a person look before money moves.
- Save the right entry for 20 texts of your own, and count how many are right before you trust a long list.

A text with the same words as an entry gets its match without the model, and the same text goes to the model only once.

## Test it with no model

In an [eval](/workflow/testing), the mock has a part of a text and a part of its entry. The other texts have no match:

```yaml
# workflow.yaml
evals:
  - name: IBM is found
    request: {method: POST, path: /payments}
    mock:
      find: {IBM: International Business Machines}
    assert: {status: 200}
```

## Read next

- [LLM resource](/reference/resources/llm#match-two-lists) - every key of `match`
- [Combine and clean tables](/workflow/tables) - join by a number, find duplicates, add up groups
- [Excel, Word and PowerPoint files](/workflow/office-files) - read and save the lists as tables
- [Hide personal data](/workflow/personal-data) - before names go to a model in the cloud
