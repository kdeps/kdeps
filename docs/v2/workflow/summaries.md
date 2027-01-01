---
searchWords: summary summarize summarise tldr key points main points highlights long document report contract article pdf abstract brief overview executive summary shorten
---

# Summaries of documents

You have a report, a contract or a long letter, and you want its main points. If you ask a small model to "summarize this", two pages can already take longer than the 60 seconds that it has. Some points are then wrong: a letter that says "on two days you have no water" became "on two days per week". You do not see which ones.

With `harness.output.summary`, the model gives each sentence a level. kdeps takes the sentences that matter most, and the model writes each point from only those. kdeps checks the numbers, and each point has the sentences that it comes from.

::: info Needs a kdeps release after 3.48.0
`harness.output.summary` is new. Release 3.48.0 does not have it yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

| You have | Use |
|---|---|
| A text, or a text file | [The prompt](#a-text) |
| A PDF or Word file, or more than one | [`load_document`](#a-pdf-or-word-file) |
| A question, such as "what does this mean for me?" | [`from`, with the question in the prompt](#for-one-reader) |
| Who does what before when, in a meeting | [`harness.output.tasks`](/workflow/meeting-tasks) |
| A text of an exact length | [`harness.output.write`](/workflow/write-texts) |

## A text

The prompt is the text itself, with no instruction:

<div v-pre>

```yaml
# resources/short.yaml
actionId: short
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ file('report.txt') }}"
  harness:
    output:
      summary: 5 points
```

</div>

The output is a record such as this one:

```json
{
  "points": [
    {
      "text": "The waiting list for homes grew from 940 on 1 January to 1,215 by 31 December, with an average wait time of seven years and two months.",
      "said": "The waiting list grew again. On 1 January there were 940 people on it, and on 31 December there were 1,215. The average time on the list is now seven years and two months.",
      "source": "",
      "place": "2. Members and homes"
    }
  ],
  "text": "- The waiting list for homes grew from 940 ...",
  "check": []
}
```

| Field | What it has |
|---|---|
| `points` | The points, in the order of the document |
| `text` (of a point) | The point, in the words of the model |
| `said` | The sentences of the document that the point comes from |
| `place` | The heading above these sentences, or the page |
| `source` | The name of the file, when kdeps knows it |
| `text` | All points as one text, with a line for each point |
| `check` | What a person should look at: `text`, and the `reason` |

To send the summary by email or to a chat, use <code v-pre>{{ get('short').text }}</code>.

## A PDF or Word file

`load_document` reads the file. With `from`, each point has its page:

<div v-pre>

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    source: contract.pdf
```

```yaml
# resources/short.yaml
actionId: short
flow:
  requires: [load]
chat:
  model:
    name: ministral3
  harness:
    output:
      summary:
        from: "{{ get('load') }}"
        points: 8
```

</div>

- For an upload, `context.files` works too: see [Files in a chat](/reference/resources/llm). The points then have no page.
- More than one document gives one summary of all of them, and `source` says which file a point is from. For a summary of each file, use [`flow.items`](/workflow/items).
- A scan has no text. Read it with [`ocr_pdf`](/workflow/resources/ocr) first.

## For one reader

With `from` or `context.files`, the prompt is what the reader wants to know. Sentences that help to answer it get a higher level:

<div v-pre>

```yaml
# resources/short.yaml
actionId: short
chat:
  model:
    name: ministral3
  context:
    prompt: What does this mean for a tenant of block C?
  harness:
    output:
      summary:
        from: "{{ file('report.txt') }}"
        language: nl
```

</div>

For one answer and not a list, use [`harness.output.cite`](/workflow/answer-from-documents).

## Settings

`summary: true` has no settings, and `summary: 5 points` sets only the number. A map can have these:

| Key | What it does |
|---|---|
| `points` | How many points, from 1 to 30. Without it, there are 3 to 12, for the length of the text. A short text can give fewer. |
| `from` | The text, the documents of `load_document`, or a list of texts |
| `language` | The language to write in, such as `nl`. The default is the language of the text. |
| `note` | More for the model: `note: The reader signs this contract as the customer.` |

## What kdeps checks

- **Numbers.** Each number in a point must be in its sentences, or in the heading above them. If not, the model writes the point again. If that does not help, the point has the words of the document, and `check` says so.
- **"Per week" and the like.** A point that says "per week" or "monthly" must have that from its sentences. A small model adds it on its own.
- **The language.** A point that is clearly in another language than the document, or than `language`, is written again.
- **Sentences that the model did not read.** When the model gives no good answer about a part of the text, the summary goes on without it, and `check` names the part.

kdeps does not check the meaning of the words. A model can still write "solved within four hours" for "answered within four hours", or leave out something that matters to you. For a contract or a letter that you act on, read `said`.

## Which model

Use `ministral3` or a larger model. A model on this computer reads each sentence and gives it a level, and that takes time: [Tests of local models](/reference/model-tests#summaries) has the numbers. The log shows how far it is. For a route, answer at once with [`background: true`](/workflow/long-requests).

A model on this computer gets 5 minutes for each answer of this step. A slow computer can need more: set [`model.timeout`](/reference/resources/llm).

## Test it

In an [eval](/workflow/testing), the mock of the step is the list of points. kdeps finds the sentence that is most like each one:

```yaml
# workflow.yaml
evals:
  - name: the rent is in the summary
    request: {method: POST, path: /}
    mock:
      short: {points: [The rent goes up by 4 percent.]}
    assert:
      body: {contains: The rent goes up}
```

## See also

- [Tasks and decisions from a meeting](/workflow/meeting-tasks)
- [Answer from your own documents](/workflow/answer-from-documents)
- [`harness.output.summary` reference](/reference/resources/llm#summaries)
