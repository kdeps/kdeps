---
searchWords: harness output choices translate collect extract cite write query themes score match correct tasks summary
---

# LLM output reference

`harness.output` of a [`chat:` step](/reference/resources/llm) can name a job. Then kdeps writes the instruction for the model and checks the answer. This page has every key of each job. For JSON with fields of your own, see [JSON shape, timeout, and streaming](/reference/resources/llm#json-shape-timeout-and-streaming).

| You want to | Key |
|---|---|
| Choose one of your labels | [`choices`](#one-of-your-labels) |
| Translate a text or a file | [`translate`](#a-translation) |
| Collect details from a conversation | [`collect`](#details-from-a-conversation) |
| Take data out of a document | [`extract`](#data-from-a-document) |
| Answer with the source | [`cite`](#an-answer-with-its-source) |
| Keep a text to rules | [`write`](#a-text-that-keeps-to-rules) |
| Answer from tables | [`query`](#an-answer-from-tables) |
| Find the themes of a list | [`themes`](#themes-of-a-list) |
| Score a list | [`score`](#scores-for-a-list) |
| Match two lists | [`match`](#match-two-lists) |
| Correct a text | [`correct`](#correct-a-text) |
| Find the tasks of a meeting | [`tasks`](#tasks-from-a-meeting) |
| Get the main points of a document | [`summary`](#main-points-of-a-document) |

## One of your labels

`choices` makes the model choose from labels, for example to sort a message. The output of the step is `{"choice": "bug"}`:

```yaml
# resources/sort.yaml
chat:
  context:
    prompt: "{{ get('message') }}"
  harness:
    output:
      choices:                  # label: what it means
        billing: a payment, an invoice or a refund
        bug: something does not work
        question: the customer asks how something works
      votes: 3                  # ask 3 times; adds confidence and votes to the output
```

| Key | Meaning |
|---|---|
| `choices` | A map of label to meaning, a list of labels, or an expression that gives one of them or a list of records with `label` and `meaning`. It needs two or more labels. |
| `many` | `true`: every label that fits. The output is `{"choices": ["billing", "bug"]}`, and the list can be empty. |
| `votes` | From 1 to 25 calls, each with the labels in another order. The label with the most votes wins. The output also has `confidence`, its share of the votes from 0 to 1, and `votes`, the number for each label. With a tie, the label that comes first in the file wins. Not with `many`. |

An answer that names one of the labels in other words around it counts. If the answer names none, or more than one, kdeps asks one more time, then the step fails. `choices` does not go with `schema`, `keys`, `parser` or `rag.chunk`. See [Sort messages into categories](/workflow/categories) for a guide.

## A translation

`translate` makes the answer a translation of the prompt. The prompt is only the text or the file, and the file keeps its form:

<div v-pre>

```yaml
# resources/translate.yaml
chat:
  context:
    prompt: "{{ file('locales/en.json') }}"
  harness:
    output:
      translate:
        to: nl
        have: "{{ file('locales/nl.json') }}"
```

</div>

The output of the step is `{"translation": "...", "language": "nl", "translated": 3, "reused": 40, "check": []}`.

| Key | Meaning |
|---|---|
| `to` | The language: a code such as `nl` or `pt-BR`, or a name. `translate: nl` is the short form. |
| `from` | The language of the prompt. The model sees it by itself. |
| `format` | `text`, `markdown`, `html`, `json`, `yaml`, `po`, `properties`, `strings`, `android`, `srt` or `vtt`. kdeps sees it by itself. |
| `have` | The translated file that is there already. Only the texts that it lacks go to the model. |
| `haveFrom` | The source at the time of `have`. Texts that changed since then get a new translation. |
| `glossary` | A map of words to their translation, or a list of records with `term` and `translation`. |
| `keep` | Names that stay as they are. |
| `note` | What the translator must know. |

A text with no good translation after a second try stays as it is and is in `check`. `translate` does not go with `choices`, `schema`, `keys` or `parser`. See [Translate texts and files](/workflow/translations) for a guide.

## Details from a conversation

`collect` takes details out of the messages of a person, checks them, keeps them for the next message, and says what to ask. The prompt is only the message:

<div v-pre>

```yaml
# resources/collect.yaml
chat:
  context:
    prompt: "{{ get('message') }}"
  harness:
    output:
      collect:
        fields:
          name: the name of the person
          date: {type: date, min: today, ask: "For which day?"}
        confirm: true
```

</div>

The output of the step is `{"status": "asking", "complete": false, "values": {"name": "Ann"}, "question": "For which day?", "field": "date", "told": ["name"], "other": false, "missing": ["date"], "problems": []}`.

| Key | Meaning |
|---|---|
| `fields` | The details, in the order of the questions: `name: what it is`, or a map with `description`, `type`, `enum`, `ask`, `optional`, `min`, `max`, `pattern`, `country`, `check` and `message`. |
| `session` | The name of the conversation, for a bot. Without it, kdeps uses the HTTP session of the caller. |
| `have` | A record with the values that you know already. |
| `confirm` | `true`: ask if all is right before `complete` is true. Or your own question. |
| `change` | With `confirm`: the question after a "no". |
| `stop` | The messages that end the conversation. The default is `[cancel, stop]`. |

If the answer of the model is not JSON, kdeps asks one more time, then the step fails. `collect` does not go with `choices`, `translate`, `schema`, `keys`, `parser`, `rag.chunk` or `loop`. See [Collect details in a chat](/workflow/collect-details) for a guide.

## Data from a document

`extract` takes values and the rows of a table out of the document in `files` or in the prompt, and looks up each value in it:

<div v-pre>

```yaml
# resources/read.yaml
chat:
  context:
    files: [invoice.pdf]
  harness:
    output:
      extract:
        fields:
          number: the number of the invoice
          subtotal: {type: number}
          vat: {type: number}
          total: {type: number}
          lines: {fields: {item: what it is, amount: {type: number}}}
        totals: {total: subtotal + vat, subtotal: lines.amount}
```

</div>

The output of the step is `{"complete": true, "values": {"number": "A-1", ...}, "words": {"total": "1.927,53", ...}, "missing": [], "check": []}`.

| Key | Meaning |
|---|---|
| `fields` | The values: `name: what it is`, or a map with `description`, `type`, `enum`, `many`, `fields`, `ownWords`, `optional`, `min`, `max`, `pattern`, `country`, `check` and `message`. |
| `totals` | Amounts that add up: `total: subtotal + vat`. `lines.amount` is the sum of a column. |
| `rules` | Expressions that are true for good values: `values.due >= values.date`, or a map with `check` and `message`. |
| `dates` | `dmy` or `mdy`: how to read `03/04/2027` when the document does not show it. |
| `note` | More about the documents, for the model. |

If the answer of the model is not JSON, kdeps asks for each half of the document, and what is not found is in `missing`. `extract` does not go with `choices`, `translate`, `collect`, `schema`, `keys`, `parser`, `rag.chunk` or `loop`. See [Take data out of documents](/workflow/extract-data) for a guide.

## An answer with its source

`cite` answers the question in the prompt from your own texts, and gives the sentence that the answer comes from:

<div v-pre>

```yaml
# resources/reply.yaml
chat:
  context:
    prompt: "{{ get('question') }}"
  harness:
    output:
      cite:
        from: "{{ get('find') }}"
        notFound: I cannot find this in our documents.
```

</div>

The output of the step is `{"found": true, "answer": "Up to 210 euros a night.", "sources": [{"source": "docs/travel.md", "place": "Travel policy > Hotels", "quote": "In Paris the limit is 210 euros a night.", "passage": 1}], "check": []}`.

| Key | Meaning |
|---|---|
| `from` | The texts: the output of `embedding`, `vector_store`, `search_local`, `load_document` or `site_read`, or a list of texts or of records with `content` and `source`. Without it, the files of the chat. |
| `notFound` | The `answer` when the texts do not have one. The default is empty. |
| `note` | More about the texts or the answer, for the model. |

<code v-pre>cite: "{{ get('find') }}"</code> is short for a map with only `from`. A local model gets at most 6000 characters of the texts: the pieces with the most words of the question. `cite` does not go with `tools`, `rag.retriever`, the other keys that set the form of the answer, `rag.chunk` or `loop`. See [Answer from your own documents](/workflow/answer-from-documents) for a guide.

## A text that keeps to rules

`write` makes the answer a text with a length and words of your choice. kdeps checks it, and asks for another one when it breaks a rule:

<div v-pre>

```yaml
# resources/text.yaml
chat:
  context:
    prompt: Write a product text for our web shop.
  harness:
    output:
      write:
        from: "{{ get('product') }}"
        max: 160 characters
        use: "{{ get('product').price }} euros"
        avoid: [best, perfect]
```

</div>

The output of the step is `{"text": "A dry jacket for 89 euros.", "ok": true, "check": [], "characters": 26, "words": 6, "tries": 1}`.

| Key | Meaning |
|---|---|
| `max`, `min` | The most and the least: a number of `characters`, `words`, `sentences` or `paragraphs`, or a list with one for each. |
| `use` | Words, names or amounts that must be in the text. An empty one asks for nothing. |
| `avoid` | Words that must not be in the text. `cheap*` also finds "cheaper". |
| `sentenceWords` | The most words of one sentence. |
| `language` | The language of the text, such as `nl`. The default is that of the prompt. |
| `from` | The facts: a text, a record or a list. |
| `ownNumbers` | `true`: the text may have numbers that the prompt, `from` and the files do not have. |
| `rules` | Expressions that are true for a good text, as text or as `check` and `message`. They know `text`. |
| `note` | More for the model, such as the reader and the tone. |
| `like` | Texts of your own that show the style. |
| `markdown`, `emoji` | `true`: they may be in the text. By default, kdeps takes them out. |
| `versions` | How many texts to write, up to 10. The output then has all of them in `versions`. |
| `tries` | How many times the model may write a text. The default is 4, and the most is 10. |

`write: 160 characters` is short for a map with only `max`. The first text has the `temperature` of the chat. Without one, each later text gets 0.8, so that it differs. `write` does not go with `tools`, the other keys that set the form of the answer, `rag.chunk` or `loop`. See [Write texts to your rules](/workflow/write-texts) for a guide.

## An answer from tables

`query` answers the prompt, a question, from files, records or a database. The model writes a query, and kdeps runs it:

<div v-pre>

```yaml
# resources/ask.yaml
chat:
  context:
    prompt: "{{ get('question') }}"
  harness:
    output:
      query:
        files: [data/orders.csv, data/customers.xlsx]
        note: Revenue is the amount of the paid orders.
```

</div>

The output of the step is `{"answer": "There are 600 orders.", "found": true, "query": "SELECT COUNT(*) AS total FROM orders", "columns": ["total"], "rows": [{"total": 600}], "count": 1, "more": false, "tries": 1, "check": []}`.

| Key | Meaning |
|---|---|
| `files` | A path, or a list of paths, of CSV, Excel, ODS, JSON, YAML, TOML or XML files. |
| `from` | Records of the workflow, by the name of the table. It can go with `files`. |
| `connection` | The name of a database, in place of `files` and `from`. |
| `tables` | The tables that a query may read. The default is all of them. |
| `hide` | Columns that a query may not read, such as `email` or `customers.email`. |
| `about` | What a column means, by its name: `amount` or `orders.amount`. |
| `note` | More for the model about the tables. |
| `examples` | A list of `question` and `query`. |
| `dates` | `dmy` or `mdy`, for a file with dates such as 03/04/2026 that do not show which one it is. |
| `rows` | The most rows in the output. The default is 100. |
| `onlyRows` | `true`: no answer in words, and the model does not see the rows. |
| `notFound` | The answer when the tables do not have one. The default is an empty text. |
| `tries` | How many queries the model may write. The default is 3, and the most is 10. |

`query: data/orders.csv` is short for a map with only `files`. Without a `temperature`, the chat uses 0. `query` does not go with `context.files`, `tools`, the other keys that set the form of the answer, `rag.chunk` or `loop`. See [Ask questions about your tables](/workflow/ask-tables) for a guide.

### What kdeps checks in a query

- If a query has an error, the model gets the error and advice, such as the table that has the column. It then writes another query, up to `tries` times.
- If a query looks for `status = 'Berlin'`, and Berlin is a city, the model gets that as advice.
- If the question names a value such as "paid", and the query does not use it, the model writes the query again. It also does so for "how many orders" without a count, for "per city" without a group, and for a percentage of only the rows that the query picked.
- If no row has the text that the query looks for, `check` says so: `No row has country = 'Poland'.`
- If the answer in words has a number that is not in the rows, the model writes the answer again. If it is still wrong, `answer` has the rows themselves. If there are more rows than one, the answer must also name each of them.
- With no rows, more than 20 rows, or more than one row with three columns or more, `answer` has the rows and not the words of the model. A small model makes mistakes with those.

## Themes of a list

`themes` finds what a list of comments is about. The model names the themes and sorts each comment, and kdeps counts them:

<div v-pre>

```yaml
# resources/find.yaml
chat:
  context:
    prompt: What do our customers talk about?
  harness:
    output:
      themes:
        from: "{{ fromCSV(file('comments.csv')) }}"
        field: comment
```

</div>

The output of the step is `{"themes": [{"name": "Delivery", "about": "orders that come late", "count": 18, "share": 0.21, "new": true, "quotes": ["Shipping is way too slow"]}], "items": [{"id": 1, "comment": "Shipping is way too slow", "theme": "Delivery"}], "total": 84, "other": 3, "empty": 2, "check": []}`.

| Key | Meaning |
|---|---|
| `from` | The comments: a list of texts, a list of records, or a text with a comment on each line. |
| `field` | The field of a record that has the comment. The default is the field with the longest texts. |
| `known` | Themes that you have: `name: what it is about`, a list of names, or the themes of an earlier run. |
| `onlyKnown` | `true`: no other themes than `known`. |
| `many` | `true`: a comment can have more than one theme. Its record then has `themes`, a list. |
| `most` | The most themes. The default is 8, and the most is 30. |
| `least` | The fewest comments of a new theme. The default is 2. |
| `quotes` | How many comments to show for each theme. The default is 3. |
| `sample` | The most comments to read, from all parts of the list. |
| `note` | More for the model about the comments. |
| `language` | The language of the names. The default is that of the comments. |

`themes:` with an expression is short for a map with only `from`. The model gets one question for each different comment. Without a `temperature`, the chat uses 0. `themes` does not go with `context.files`, `tools`, the other keys that set the form of the answer, `rag.chunk` or `loop`. See [Find the themes in feedback](/workflow/themes) for a guide.

## Scores for a list

`score` gives texts a score from 0 to 100 on your criteria, and puts the best first. The model chooses a level for each criterion, and kdeps does the math. The prompt says what the texts are:

<div v-pre>

```yaml
# resources/rate.yaml
chat:
  context:
    prompt: offers of suppliers for a coffee machine
  harness:
    output:
      score:
        from: "{{ fromCSV(file('offers.csv')) }}"
        field: offer
        criteria:
          installed: The supplier installs the machine for free
          warranty:
            about: How long the warranty is
            levels: {does not say: 0, less than 3 years: 1, 3 years or more: 2}
          price: {number: price, best: low, weight: 2}
```

</div>

The output of the step is `{"items": [{"id": 1, "offer": "...", "price": "1,250", "rank": 1, "score": 90.4, "levels": {"installed": "yes", "warranty": "3 years or more", "price": 1250}, "quotes": {"installed": "We install it for free", "warranty": "5 years"}, "out": [], "check": []}], "total": 5, "check": []}`.

| Key | Meaning |
|---|---|
| `from` | The texts: a list of records, a list of texts, or one text. |
| `field` | The field of a record that the model reads, or a list of fields. The default is the field with the longest texts. |
| `criteria` | `name: what it is about`, or `name:` with the keys below. |
| `criteria.*.about` | What to look at. |
| `criteria.*.levels` | What a text can have, with the points for each. The default is `no`, `partly` and `yes`. |
| `criteria.*.weight` | How much it counts. The default is 1. |
| `criteria.*.must` | `true`: an item with the lowest level has the score 0. |
| `criteria.*.number` | A field of the record with a number. kdeps compares the numbers, and the model does not see them. |
| `criteria.*.best`, `criteria.*.worst` | With `number`: `best: low`, `best: high`, or the numbers that get all points and none. |
| `quotes` | `false`: no words of the text that show each level. The default is `true`. |

The model gets one question for each different text. With more than 6 criteria, it gets one for each 6 of them. Without a `temperature`, the chat uses 0. `score` does not go with `context.files`, `tools`, the other keys that set the form of the answer, `rag.chunk` or `loop`. This key needs a kdeps release after 3.48.0. See [Score and rank a list](/workflow/score) for a guide.

## Match two lists

`match` finds for each text the entry of another list that is the same thing in other words. kdeps takes the entries that are most alike, and the model chooses one of them, or none. The prompt says what the two lists are:

<div v-pre>

```yaml
# resources/find.yaml
chat:
  context:
    prompt: bank payments, and our open invoices
  harness:
    output:
      match:
        from: "{{ fromCSV(file('payments.csv')) }}"
        field: text
        to: "{{ fromCSV(file('invoices.csv')) }}"
        toField: [customer, city]
        same: {amount: total}
        once: true
```

</div>

The output of the step is `{"items": [{"nr": 1, "text": "IBM Corp", "amount": "1,250", "match": {"invoice": "F7", "customer": "International Business Machines", "city": "New York", "total": 1250}, "alike": 0.35, "closest": [], "check": []}], "left": [], "matched": 1, "total": 1, "check": []}`.

| Key | Meaning |
|---|---|
| `from` | The texts: a list of records, a list of texts, or one text. |
| `field` | The field of a record that has the text, or a list of fields. The default is the field with the longest texts. |
| `to` | The list to find them in: records or texts. |
| `toField` | The field of an entry that has its text, or a list of fields. The default is the field with the longest texts. |
| `same` | Fields that must have the same value: a name, a list of names, or `{field: its name in to}`. |
| `once` | `true`: each entry goes to one text at most. The default is `false`. |
| `shortlist` | How many entries the model chooses from, from 2 to 50. The default is 10. |

The model gets one question for each different text, and none for a text with the same words as an entry. Without a `temperature`, the chat uses 0. `match` does not go with `context.files`, `tools`, the other keys that set the form of the answer, `rag.chunk` or `loop`. This key needs a kdeps release after 3.48.0. See [Match two lists](/workflow/match-lists) for a guide.

## Correct a text

`correct` takes the mistakes in spelling and grammar out of the prompt, a text or a file, and changes nothing else. kdeps compares each sentence with the answer of the model. A change of a number, of a name or to another word stays out of the text:

<div v-pre>

```yaml
# resources/fix.yaml
chat:
  context:
    prompt: "{{ file('letter.md') }}"
  harness:
    output:
      correct:
        language: en-GB
        keep: [Acme, FlexPlan]
```

</div>

The output of the step is `{"text": "We have 3 boxes.", "changes": [{"before": "has", "after": "have", "in": "We has 3 boxes."}], "check": []}`. `check` has the changes that are not in the text, each with its `reason`.

| Key | Meaning |
|---|---|
| `language` | The language of the text, such as `nl` or `en-GB`. kdeps sees the large European languages by itself. |
| `keep` | Names and words that are right as they are. |
| `note` | More for the model, such as a rule of your house style. |
| `format` | The format of the prompt, when kdeps does not see it. |

`correct: true` has no settings, and `correct: en-GB` is short for a map with only `language`. Without a `temperature`, the chat uses 0. `correct` does not go with `context.files`, `tools`, the other keys that set the form of the answer, `rag.chunk` or `loop`. This key needs a kdeps release after 3.48.0. See [Correct spelling and grammar](/workflow/correct-texts) for a guide.

## Tasks from a meeting

`tasks` finds who does what before when, and what was decided, in the prompt: a meeting, a thread of emails or a chat. kdeps checks that the names and the days are in the text, and works out the dates:

<div v-pre>

```yaml
# resources/minutes.yaml
chat:
  context:
    prompt: "{{ file('meeting.vtt') }}"
  harness:
    output:
      tasks:
        date: 2027-01-04
        people: [Dana Cruz]
```

</div>

The output of the step is `{"tasks": [{"what": "Book three rooms", "who": "Bo Smith", "due": "2027-01-08", "when": "this week", "said": "Bo Smith: I'll book three rooms this week."}], "decisions": [{"what": "...", "said": "..."}], "people": ["Bo Smith", "Dana Cruz"], "check": []}`. With times in the text, each task and decision has its `time`. `check` is a list of `what` and `reason`: things for a person to look at.

| Key | Meaning |
|---|---|
| `date` | The day of the meeting, for words such as "tomorrow". The default is the day of each email or message, else today. |
| `people` | Names that can get a task and do not speak in the text. |
| `language` | The language to write in. The default is the language of the text. |
| `note` | More for the model, such as what the meeting is about. |

`tasks: true` has no settings. Without a `temperature`, the chat uses 0. `tasks` does not go with `context.files`, `tools`, the other keys that set the form of the answer, `rag.chunk` or `loop`. This key needs a kdeps release after 3.48.0. See [Tasks and decisions from a meeting](/workflow/meeting-tasks) for a guide.

## Main points of a document

`summary` finds the most important points of a document. The model gives each sentence a level and writes each point from only the sentences that matter. kdeps checks the numbers:

<div v-pre>

```yaml
# resources/main.yaml
chat:
  context:
    prompt: What does this report mean for a tenant?
  harness:
    output:
      summary:
        from: "{{ file('report.txt') }}"
        points: 5
```

</div>

The output of the step is `{"points": [{"text": "...", "said": "...", "source": "", "place": "5. Money"}], "text": "- ...", "check": []}`. `said` has the sentences that the point comes from. `check` is a list of `text` and `reason`: things for a person to look at.

| Key | Meaning |
|---|---|
| `points` | How many points, from 1 to 30. The default is from 3 to 12, for the length of the text. |
| `from` | The text, the documents of `load_document`, or a list of texts. The prompt then says what the reader wants to know. Without `from` and `context.files`, the prompt is the text. |
| `language` | The language to write in. The default is the language of the text. |
| `note` | More for the model, such as who reads the summary. |

`summary: true` has no settings, and `summary: 5 points` is short for a map with only `points`. Without a `temperature`, the chat uses 0. `summary` does not go with `tools`, the other keys that set the form of the answer, `rag.chunk` or `loop`. This key needs a kdeps release after 3.48.0. See [Summaries of documents](/workflow/summaries) for a guide.

## See also

- [LLM resource reference](/reference/resources/llm) - every other key of a `chat:` step
- [Tests of local models](/reference/model-tests) - how well the small models do these jobs
