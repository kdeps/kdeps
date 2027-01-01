# Sort messages into categories

::: info Needs a kdeps release after 3.47.0
`harness.output.choices` and `accuracy()` are new. Release 3.47.0 does not have this yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

You have tickets, emails, reviews or survey answers, and each one must get a label: billing, bug or question. A model reads the message and chooses. This page shows how to get only labels that you know, how to see which answers are not sure, and how to count how many are right.

| You want | Use |
|---|---|
| One label for each message | [`harness.output.choices`](#one-label-for-a-message) |
| Every label that fits | [`many: true`](#more-than-one-label) |
| To know when the model is not sure | [`votes: 3`](#how-sure-is-the-model) and `confidence` |
| To show the model how you sort | [Examples from a file](#examples-from-a-file) |
| To know how good it is | [`accuracy(rows, 'label', 'choice')`](#how-many-are-right) |
| Labels from a database or a file | [An expression](#labels-from-a-file-or-a-database) |
| To find the categories first, in a list of comments | [Find the themes in feedback](/workflow/themes) |

## One label for a message

<div v-pre>

```yaml
# resources/sort.yaml
actionId: sort
chat:
  model:
    name: llama3.2
  context:
    prompt: "{{ get('message') }}"
  harness:
    output:
      choices:
        billing: "money: a payment, an invoice, a refund"
        bug: something in the app does not work
        question: the customer asks how something works or what is possible
        other: none of the labels above
```

</div>

The output of the step is a record with the label:

```json
{"choice": "billing"}
```

A later step reads it with `get('sort').choice`. You write no instruction in the prompt: kdeps tells the model the labels, what they mean, and that it must not answer the message.

- The label is always one of yours, written as you write it. If the model answers with something else, kdeps asks one more time. Then the step fails, and [`flow.onError`](/workflow/error-handling) applies.
- The meaning after each label helps the model most. Write what belongs there, and what is often mixed up.
- Labels that need no explanation can be a list: `choices: [positive, negative, neutral]`.
- Without a label such as `other`, a message that fits nowhere still gets a label.

`choices` works with every model. It sets the form of the answer, so it does not go together with `schema`, `keys` or `parser`. To get a label and other fields in one answer, use a [`schema` with an `enum`](/reference/resources/llm#json-shape-timeout-and-streaming).

## A list of messages

`flow.items` runs the step for each row of a file, and `parallel` runs some rows at the same time:

<div v-pre>

```yaml
# resources/sort.yaml
actionId: sort
flow:
  items: ["{{ fromCSV(file('tickets.csv')) }}"]
  parallel: true
chat:
  model:
    name: llama3.2
  context:
    prompt: "{{ item.text }}"
  harness:
    output:
      choices:
        billing: "money: a payment, an invoice, a refund"
        bug: something in the app does not work
        question: the customer asks how something works or what is possible
```

</div>

Each result has the fields of its row and the label: `{"id": 1, "text": "I was charged twice", "choice": "billing"}`. So the list is ready for a table:

<div v-pre>

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [sort]
component:
  name: write_file
  with:
    file_path: sorted.csv
    content: "{{ toCSV(get('sort'), ['id', 'choice', 'text']) }}"
```

</div>

`countBy(get('sort'), 'choice')` gives how many messages each label has.

## Do something with the label

A step runs only for some labels with `validations.skip`:

<div v-pre>

```yaml
# resources/tell-the-team.yaml
actionId: tellTheTeam
flow:
  requires: [sort]
validations:
  skip:
    - get('sort').choice != 'bug'
component:
  name: slack_post
  with:
    path: chat.postMessage
    body: {channel: "#bugs", text: "{{ get('message') }}"}
```

</div>

## More than one label

A message can be about two things. With `many: true`, the output is a list, and the list is empty when no label fits:

```yaml
harness:
  output:
    many: true
    choices:
      billing: a payment, an invoice or a refund
      bug: something does not work
```

```json
{"choices": ["billing", "bug"]}
```

## How sure is the model?

A model does not say when it guesses. With `votes`, kdeps asks it more than once, each time with the labels in another order. The label with the most votes wins:

```yaml
harness:
  output:
    votes: 3
    choices:
      billing: a payment, an invoice or a refund
      bug: something does not work
      question: the customer asks how something works
```

```json
{"choice": "billing", "confidence": 0.67, "votes": {"billing": 2, "bug": 1}}
```

`confidence` is the share of the votes that the label got, from 0 to 1. Give a person the messages below 1, and let the agent do the others:

```yaml
before:
  - set('forAPerson', filter(get('sort'), .confidence < 1))
```

- Use as many votes as you have labels, so each label is the first one once. A small model likes the label that comes first.
- Each vote is a call to the model. Three votes take three times the tokens.
- A model can also be wrong with `confidence: 1`.

## Examples from a file

Messages that a person sorted show the model where you draw the line. `fewShot.from` takes records with the fields `prompt` and `answer`:

```csv
prompt,answer
The card reader took the money two times,billing
Where is the button to pay?,question
The photos do not load,bug
```

<div v-pre>

```yaml
context:
  prompt: "{{ item.text }}"
  fewShot:
    from: "{{ fromCSV(file('examples.csv')) }}"
    selectK: 5        # only the 5 examples that are most like this message
```

</div>

If your file has other names for the columns, change them: `rename(fromCSV(file('tickets.csv')), {text: 'prompt', label: 'answer'})`.

Examples can make the answers of a very small model worse. Count the right answers with and without them, as the next section shows.

## How many are right?

Take 20 or more messages that a person sorted, with the right label in a column. Sort them with the model, and compare:

<div v-pre>

```yaml
# resources/score.yaml
actionId: score
flow:
  requires: [sort]
apiResponse:
  response: "{{ accuracy(get('sort'), 'label', 'choice') }}"
```

</div>

`label` is the column with the right label, and `choice` is the answer of the model:

```json
{
  "right": 16,
  "total": 20,
  "share": 0.8,
  "labels": [{"label": "billing", "count": 7, "right": 7, "share": 1, "given": 11}],
  "mistakes": [{"expected": "bug", "given": "billing", "count": 2}],
  "wrong": [{"id": 12, "text": "The page stays white after I log in", "label": "bug", "choice": "billing"}]
}
```

| Field | What it tells |
|---|---|
| `share` | The part of all messages that is right, from 0 to 1 |
| `labels` | For each label: how many messages have it (`count`), how many of them the model found (`right`, `share`), and how many times the model gave it (`given`) |
| `mistakes` | Which label the model gives in the place of another one, the most frequent first |
| `wrong` | The rows that are wrong |

Start with `mistakes`: make the meaning of these two labels clearer, and run it again. Then try `votes`, and a larger model. In a test with 20 short messages and three labels, `llama3.2` had 14 right with one call and 16 with `votes: 3`. `ministral3` had 18 right with one call. Your messages give other numbers.

## Labels from a file or a database

`choices` also takes an expression. It gives a list of labels, or a list of records with `label` and `meaning`:

<div v-pre>

```yaml
harness:
  output:
    choices: "{{ fromCSV(file('labels.csv')) }}"
```

</div>

## Test it with no model

In an [eval](/workflow/testing), the mock of the step is the label:

```yaml
# workflow.yaml
evals:
  - name: a bug goes to the team
    request: {method: POST, path: /tickets, body: {message: The app crashes}}
    mock:
      sort: bug
    assert: {status: 200}
```

## Read next

- [LLM resource](/reference/resources/llm#one-of-your-labels) - every key of `harness.output`
- [Run a step for each item](/workflow/items) - what happens when one message fails
- [Combine and clean tables](/workflow/tables) - totals for each label
- [Build a ticket desk](/tutorials/ticket-desk) - save each sorted ticket in a database
