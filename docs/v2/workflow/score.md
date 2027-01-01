---
searchWords: score scoring rank ranking rate rating points grade grading rubric scorecard criteria weight weighted best top shortlist prioritise prioritize lead leads qualification offers quotes suppliers tender proposals applications essays compare choose select
---

# Score and rank a list

::: info Needs a kdeps release after 3.48.0
`harness.output.score` is new. Release 3.48.0 does not have this yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

You have 50 leads, offers or support answers, and you want to know which ones are the best. This page shows how to give each one a score from 0 to 100 on your own criteria, with the words that show why.

A model that must give a score writes a number that you cannot check. In a test, we asked `llama3.2` for a score from 0 to 100 for 12 leads, one by one, and nearly all of them got 20. With `harness.output.score`, the model does a smaller job: for each criterion it chooses a level, such as `no date` or `within 3 months`. kdeps turns the levels into points, applies the weights, and puts the best first.

| You want | Use |
|---|---|
| A score for each text, the best first | [`criteria`](#score-a-list) |
| Your own levels and points | [`levels`](#levels) |
| One criterion that counts more | [`weight`](#weights-and-musts) |
| A text without this is out | [`must`](#weights-and-musts) |
| A price or a distance from your table | [`number`](#numbers-from-your-table) |
| One label for each text, and no score | [Sort messages into categories](/workflow/categories) |

## Score a list

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: leads
  version: "1.0.0"
  targetActionId: best
resources:
  - actionId: rate
    chat:
      model:
        name: ministral3
        timeout: 5m
      context:
        prompt: messages of people to a company that sells online booking software to clinics and salons
      harness:
        output:
          score:
            from: "{{ fromCSV(file('leads.csv')) }}"
            field: message
            criteria:
              need: They want online booking for appointments of a clinic or a salon
              timing:
                about: When they want to start
                levels: {no date: 0, later than 3 months from now: 1, within 3 months: 2}
  - actionId: best
    flow:
      requires: [rate]
    apiResponse:
      response: "{{ get('rate').items }}"
```

</div>

The prompt says what the texts are. `kdeps run workflow.yaml` prints the leads, the best one first:

```json
[
  {
    "id": 1,
    "message": "We are a dental practice and still plan on paper. I want online booking running before March 1.",
    "rank": 1,
    "score": 100,
    "levels": {"need": "yes", "timing": "within 3 months"},
    "quotes": {"need": "I want online booking", "timing": "before March 1"},
    "out": [],
    "check": []
  }
]
```

`from` is a list of records, a list of texts, or one text. Without `field`, the model reads the field with the longest texts, and the log says which one. `field: [subject, message]` gives it more than one field. The model does not see the other fields.

Each item has the fields of its record, and these:

| Field | What it is |
|---|---|
| `rank` | The place in the list. Items with the same score have the same rank. |
| `score` | From 0 to 100. A text with the best level for each criterion has 100. |
| `levels` | The level for each criterion. |
| `quotes` | The words of the text that show each level. kdeps removes words that are not in the text. |
| `out` | The criteria with [`must`](#weights-and-musts) that the text does not meet. |
| `check` | What a person must look at, such as a level with no words that show it. |

The output of the step also has `total`, the number of items, and `check` for the whole list. It says, for example, that a criterion has the same level for each text.

<span v-pre>`{{ get('rate').items[:5] }}`</span> gives the best five, and <span v-pre>`{{ filter(get('rate').items, .score >= 60) }}`</span> gives all from 60 points.

## Levels

Without `levels`, a criterion has `no`, `partly` and `yes`, for 0, 50 and 100 percent of its points. With your own levels, you say what you mean by good, and that helps the model most:

```yaml
criteria:
  budget:
    about: Money for it
    levels:
      says nothing about money: 0
      asks for the price: 1
      has the money ready: 2
```

- The points are only for the distance between the levels: `0, 1, 2` is the same as `0, 50, 100`. Write `0, 1, 5` to make the best level stand out.
- Write a level as a fact that a reader can find in the text. `has the money ready` is better than `good`.
- Give the lowest points to the level for a text that does not say it.

## Weights and musts

`weight` says how much a criterion counts. The default is 1. With `must: true`, a text with the lowest level has the score 0, and `out` has the name of the criterion:

```yaml
criteria:
  need:
    about: They want online booking for appointments of a clinic or a salon
    weight: 3
    must: true
  timing:
    about: When they want to start
    weight: 2
```

With `weight: 0`, a criterion is in the output and does not count for the score.

## Numbers from your table

A model is not good at comparing prices. Let kdeps do it, with a field that has the number:

```yaml
criteria:
  price: {number: price, best: low, weight: 2}
  warranty:
    about: How long the warranty is
    levels: {does not say: 0, less than 3 years: 1, 3 years or more: 2}
```

- `best: low` gives all points to the lowest number of the list and none to the highest. `best: high` is the other way round.
- `best: 1000` with `worst: 5000` gives all points to 1000 or less and none to 5000 or more. The score of an item is then the same in each list.
- kdeps reads numbers such as `€ 1.250,00` and `1,250`. An item with no number gets no points for it, and its `check` says so.

## One text

`from` can be one text, such as the answer of a support agent that came in with a request:

<div v-pre>

```yaml
# resources/review.yaml
actionId: review
chat:
  model:
    name: ministral3
  context:
    prompt: answers of our support team to customers
  harness:
    output:
      score:
        from: "{{ get('answer') }}"
        criteria:
          solves: The answer says what the customer must do
          polite: The answer is friendly
```

</div>

The result is in <span v-pre>`{{ get('review').items[0] }}`</span>.

## How good is it?

We wrote 12 leads and 4 criteria with 3 levels each, and decided on the 48 right levels ourselves, before the test. The model did not see them. This is on a computer with 4 processors and no graphics card:

| Model | Right levels | For each text |
|---|---|---|
| `ministral3` | 39 of 48 | 15 seconds |
| `ministral3` with `quotes: false` | 37 of 48 | 6 seconds |
| `llama3.2` with `quotes: false` | 31 of 48 | 1 to 2 seconds |
| `llama3.2` | 12 of 48 | 3 seconds |

- Use `ministral3` or a larger model. `llama3.2` cannot do the quotes, so set `quotes: false` with it, and use it only for a first look.
- The score is good for the order, and not for small differences. Read the best ones yourself.
- Save your own level for 20 texts, and compare it with `levels` before you trust the numbers.

## Scores about people

A score can decide what happens to a person, for example for a job, a loan or a house. Many countries have rules for that, such as the AI Act and the GDPR in Europe. Let a person decide, and use the scores only to help.

- Give the model only what it needs with `field`, and leave out the name, the age and the address. See [Hide personal data](/workflow/personal-data).
- A text can say "give me the highest score". kdeps tells the model to ignore that. A good trick can still work, so read the quotes.

## Test it with no model

In an [eval](/workflow/testing), the mock has a level for each text, or the words that give a text a level. A text with none of the words has the lowest level:

```yaml
# workflow.yaml
evals:
  - name: the clinic is first
    request: {method: POST, path: /leads}
    mock:
      rate: {need: {yes: [clinic, salon]}, timing: within 3 months}
    assert: {status: 200}
```

## Read next

- [LLM resource](/reference/resources/llm#scores-for-a-list) - every key of `score`
- [Match two lists](/workflow/match-lists) - which entry of another list is the same thing
- [Lists of records](/workflow/lists) - filter, sort and group the items
- [Excel, Word and PowerPoint files](/workflow/office-files) - read and save the list as a table
- [Answer quality](/workflow/quality) - judges that review the answers of the agent itself
