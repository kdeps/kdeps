---
searchWords: theme topic cluster group comments feedback survey open answers reviews complaints nps csat customers say about count quotes summary trends new problems report analyse analyze sentiment voice of customer
---

# Find the themes in feedback

::: info Needs a kdeps release after 3.47.0
`harness.output.themes` is new. Release 3.47.0 does not have this yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

You have 300 reviews, survey answers or chat messages, and you want to know what people talk about, and how many of them. This page shows how to get a list of themes with the right counts and with real quotes.

A model that gets the whole list in its prompt cannot count it. In a test with 86 comments, `llama3.2` said that 7 were about delivery, and there were 18. With `harness.output.themes`, the model does two small jobs: it names the themes, and then it chooses the theme of each comment. kdeps does the counting and takes the quotes from your list.

| You want | Use |
|---|---|
| What people talk about, with numbers | [`themes`](#themes-of-a-list) |
| A theme next to each comment | [`items`](#the-theme-of-each-comment) |
| The same themes each month, and the new ones | [`known`](#the-same-themes-next-month) |
| Only the complaints | [The prompt](#say-what-you-want-to-know) |
| More than one theme for a comment | [`many: true`](#more-than-one-theme) |
| Your own categories, with no new ones | [Sort messages into categories](/workflow/categories) |

## Themes of a list

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: feedback
  version: "1.0.0"
  targetActionId: report
resources:
  - actionId: find
    chat:
      model:
        name: ministral3
        timeout: 5m
      context:
        prompt: What do our customers talk about?
      harness:
        output:
          themes:
            from: "{{ fromCSV(file('comments.csv')) }}"
            field: comment
  - actionId: report
    flow:
      requires: [find]
    apiResponse:
      response: "{{ get('find').themes }}"
```

</div>

`kdeps run workflow.yaml` prints the themes, the largest one first:

```json
[
  {
    "name": "Delivery",
    "about": "orders that come late, tracking and the courier",
    "count": 18,
    "share": 0.21,
    "new": true,
    "quotes": ["Shipping is way too slow", "My parcel came nine days late", "Late again, second time this year"]
  }
]
```

`from` is a list of texts, a list of records, or a text with a comment on each line. Without `field`, kdeps takes the field with the longest texts, and the log says which one. Excel files and databases work too: see [Excel, Word and PowerPoint files](/workflow/office-files) and the [SQL resource](/reference/resources/sql).

The output of the step has more than the themes:

| Field | What it is |
|---|---|
| `themes` | For each theme: `name`, `about`, `count`, `share` (0.21 is 21% of the comments that say something), `new` and `quotes` |
| `items` | Your comments, with the theme of each one |
| `total` | How many comments say something |
| `other` | How many of them have no theme |
| `empty` | How many say nothing, such as an empty field, `-` or `n/a`. The model does not read them. |
| `check` | What a person must look at, such as a theme with more than half of all comments |

## The theme of each comment

`items` has each record of the list with one more field, `theme`. It is empty when no theme fits. So you can count with the other fields of the record, or save the list:

<div v-pre>

```yaml
# resources/months.yaml
actionId: months
flow:
  requires: [find]
apiResponse:
  response: "{{ pivot(get('find').items, 'theme', 'month') }}"
```

</div>

[`pivot`](/workflow/tables#a-pivot-table) gives a row for each theme and a column for each month. `filter(get('find').items, .theme == 'Delivery')` gives all comments of one theme. A list of texts gives records with `text` and `theme`.

## Say what you want to know

The prompt is the question. The model uses it to name the themes, and to choose the theme of a comment:

```yaml
context:
  prompt: What do our customers complain about? A comment from a happy customer has no theme.
```

`note` says what the model cannot know: `note: The comments are about our app for bus tickets.`

## The same themes next month

The model can choose other names each time. To compare two months, give it the themes that you have:

```yaml
themes:
  from: "{{ get('comments') }}"
  known:
    Delivery: orders that come late, tracking and the courier
    Damaged products: products that arrive broken or stop working
    Returns: sending products back and refunds
```

- A known theme keeps its name, also when it has no comments this month.
- When five or more comments fit no known theme, the model looks for new ones in them. Their `new` is `true`. Add `onlyKnown: true` to stop that.
- `known` also takes the output of an earlier run. Save `get('find').themes` in a file, and read it the next time: <span v-pre>`known: "{{ fromJSON(file('themes.json')) }}"`</span>.

## More than one theme

"The parcel was late and nobody answers the phone" is about two things. With `many: true`, each record gets `themes`, a list, in place of `theme`. A comment then counts for each of its themes, so the shares can be more than 1 together.

## How many themes

| Key | Meaning | Default |
|---|---|---|
| `most` | The most themes. Comments of smaller themes go to `other`. | 8 |
| `least` | The fewest comments of a new theme. | 2 |
| `quotes` | How many comments to show for each theme. | 3 |
| `sample` | The most comments to read, from all parts of the list. | all |
| `language` | The language of the names, such as `nl` or `German`. | that of the comments |

## Long lists

The model answers one short question for each comment that is different. On a computer with 4 processors and no graphics card, `llama3.2` needs about half a second for each one and `ministral3` two to three seconds. So 1,000 comments take 10 to 50 minutes there, and a few minutes with a model in the cloud.

- Try it with `sample: 100` first. The shares of 100 comments from all parts of the list are close to those of the whole list, and the counts are of the sample.
- Read only the new comments: give `from` the comments since the last time, and the themes that you have in `known`.
- In an agent that stays on, [`model.cache: 7d`](/reference/resources/llm#keep-answers) keeps the answers. With the same `known` themes, only new comments then go to the model.
- For an API, let the caller get the result later with [`background: true`](/workflow/long-requests).

## How good is it?

We tried it with 86 comments about a web shop that we wrote ourselves, each with a right theme that the model did not see. Of these, 18 are about delivery, and 2 say nothing.

| Model | What it did |
|---|---|
| `ministral3` | The themes were clear, such as "Shipping Delays" and "Return & Refund Problems", and 74 of 86 comments went to the theme where they belong. All 18 comments about delivery were in one theme. |
| `llama3.2` | The themes overlapped ("Order", "Shipping" and "Delivery"), and 49 of 86 comments were in the right one. With themes from `known`, it does better. |

So use `ministral3` or a larger model to find the themes. A very small model does better when you give it the themes.

Read some comments of each theme before you show the numbers to others. Put the right theme of 30 comments in a column, and [`accuracy(get('find').items, 'label', 'theme')`](/workflow/categories#how-many-are-right) counts how many are right.

## Test it with no model

In an [eval](/workflow/testing), the mock has the words that put a comment into a theme:

```yaml
# workflow.yaml
evals:
  - name: the report has the late parcels
    request: {method: POST, path: /report}
    mock:
      find: {Delivery: [late, parcel], Prices: expensive}
    assert: {status: 200}
```

## Read next

- [LLM resource](/reference/resources/llm#themes-of-a-list) - every key of `themes`
- [Score and rank a list](/workflow/score) - which texts are the best
- [Charts and graphs](/workflow/charts) - a bar for each theme
- [Hide personal data](/workflow/personal-data) - before comments go to a model in the cloud
- [Write texts to your rules](/workflow/write-texts) - a summary of the themes in 100 words
