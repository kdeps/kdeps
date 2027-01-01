# LLM resource reference

This page lists every field and option. The [overview](/workflow/resources/llm) shows what it does and a first example.


The `chat:` resource sends a prompt to a language model and stores the response as the resource's output. The output is the raw response object - the reply text is at `get('id').message.content`. With `json: true` under `harness.output` the output is the parsed JSON object instead.

An example on this page with no `model:` uses your default model ([how kdeps chooses](#model-resolution-order)). With no model installed or chosen, that is PyBot, a small chatbot with fixed rules: it cannot follow a task, give JSON or call tools. Choose a model with `kdeps model`, or add `model: {name: ministral3}` to the chat.

## Where it runs

The workflow runs this resource as a step.

## Find it on this page

This page is long. Most readers come for one of these:

| You want to | Go to |
|---|---|
| Choose the model, or see which one a chat uses | [Model resolution order](#model-resolution-order) |
| Put an API key or a default model in one place | [Where config lives](#where-config-lives) |
| Read the reply in the next step | [Accessing output](#accessing-output) |
| Get JSON back, with fixed keys | [JSON response](#json-shape-timeout-and-streaming) |
| Give the model instructions and earlier turns | [Scenario (conversation history)](#scenario-conversation-history) |
| Let the model call tools | [Function calling](#function-calling) and [Agent loop](#agent-loop) |
| Send a picture or a file to the model | [Vision (file attachments)](#vision-file-attachments) |
| Show the reply word by word | [Stream the reply](#stream-the-reply) |
| Answer from your own documents | [RAG context injection](#rag-context-injection) |
| Pay less for a repeated question | [Keep answers](#keep-answers) |
| Set a timeout | [JSON shape, timeout, and streaming](#json-shape-timeout-and-streaming) |
| Have judges review the answer before it goes out | [Judges](#judges) |

## Key groups

A chat's keys sit in six groups:

| Group | Holds |
|---|---|
| `model` | `name`, `backend`, `timeout`, `streaming`, `thinking`, `cache`, provider caching, sampling (`temperature`, `maxTokens`, ...), provider fields (`ollama*`, `google*`, ...) |
| `context` | `prompt`, `role`, `messages`, `scenario`, `files`, `promptVars`, `goTemplate`, `contextLength`, `fewShot` |
| `harness` | `sections`, `promptMode`, `chainOfThought`, `output` (`json`, `keys`, `schema`, `parser`) |
| `tools` | `list`, `components`, `choice`, `maxRounds`, `skills` |
| `rag` | `knowledge`, `noteText`, `retriever` (`passages`, `topK`, `maxTokens`), `chunk` |
| `guardrails` | `judges`, `judgePreset`, `mask` |

`repo` sits beside the groups: it lists GitHub repositories for the chat (see [Skills](#skills)). So does `loop`: it runs the chat as the agent loop (see [Agent loop](#agent-loop)).

## Defaults and auto values

A chat gets the agent's quality defaults unless it sets a value. `auto` asks kdeps to choose.

```yaml
chat:
  model:
    name: auto            # best of your llm.models, else the best installed model
    retries: auto         # transient failures retry 3 times (chat-retries event); 0 = off
    thinking:
      mode: none          # default: auto on models that reason; none = off
  context:
    contextLength: auto   # the default size (8192 for a local model)
  tools:
    list: auto            # every built-in kdeps tool a workflow can call (default: none)
    maxRounds: auto       # the chat-max-rounds event, 25 (the default)
  guardrails:
    judges: auto          # one call picks up to 3 judges per request (default: none)
```

- On by default: thinking `auto` on models that reason, 3 retries after a transient failure, 25 tool rounds, a context sized for the backend.
- A transient failure is a 429, a 5xx, a refused, reset or dropped connection, a timeout, or a reply that is not JSON. A busy model (429 or 5xx) is retried before the first answer byte, with `Retry-After`, and a setting selects what happens when the retries run out: a named error (default) or a PyBot answer. See [Busy model: retries and fallback](/workflow/resources/llm-backends#busy-model-retries-and-fallback). A chat that never gets an answer takes about `(retries + 1) x timeout`, plus 2s, 4s, 8s between attempts. A timeout of a llamafile or a GGUF model is the exception: kdeps does not try it again unless the step sets `retries:`, because the local model server still works on the first call and a new one waits behind it. The resource's `onError: retry` repeats all of that: set `retries: 0` when `onError` does the retrying.
- Opt-in: built-in tools (`tools.list: auto`) and the judge roster (`guardrails.judges: auto`). They add tool access or model calls, so a chat never gets them silently. The same keys work on a chat with `loop:`.

## Where config lives

Model selection goes in the resource file. Backend and API keys go in `~/.kdeps/config.yaml`. As a result, you can change backends with no change to your workflow.

```yaml
# resources/my-resource.yaml
chat:
  model:
    name: llama3.2    # which model to call
  context:
    role: user
    prompt: "{{ get('q') }}"
```

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: file                # default: local llamafile, no server install. Also: ollama, openai, anthropic, groq, ...
  # openai_api_key: sk-...
  # anthropic_api_key: sk-ant-...
```

With the default `file` backend, `name: llama3.2:1b` resolves to a local
llamafile. kdeps downloads it one time (about 1.1 GB) and serves it automatically. See
[LLM backends](/workflow/resources/llm-backends#the-default-llamafile-file-backend).

Set `name: router` to delegate model selection to the router configured in `~/.kdeps/config.yaml`. See [LLM backends](/workflow/resources/llm-backends) for routing strategies.

Set `name: system` (and/or `backend: system`) to use the configuration of the machine in `~/.kdeps/config.yaml`. It resolves exactly as a field that you do not set, but it shows that this is intentional.

```yaml
# resources/chat.yaml
chat:
  model:
    backend: system   # use llm.backend from ~/.kdeps/config.yaml
    name: system     # use llm.models / the router
  context:
    prompt: "{{ get('q') }}"
```

A `chat` resource can use a cloud model (for example, `name: deepseek-chat`) with no provider key in `config.yaml`. In this condition, `kdeps run` asks for the key at startup. It saves the key as `<provider>_api_key` under `llm:`. If no default backend is set, it also sets `backend:` to that provider. This occurs only in interactive mode. CI and pipes skip the prompt.

## Model resolution order

`model.name` is optional. When omitted, kdeps resolves it in this order:

```text
resource model:  ->  config router (llm.models + strategy)  ->  first llm.models entry
  ->  best installed model by hardware fit (llmfit)  ->  built-in pybot (file backend)
```

- A resource with an explicit `name:` always wins - unless it is the literal `system`, which resolves down this same list.
- Omit `name:` to inherit the machine default, first match wins:
  1. the LLM router, when you set `strategy:` under `llm:`
  2. the first entry of `models:` under `llm:`
  3. on the local file backend, the downloaded model that best fits this machine, when you have [`llmfit`](https://github.com/AlexsJones/llmfit) and a downloaded local model
  4. the built-in `pybot` on the local file backend: a rule-based chatbot, see [Local models](/start/local-models)
- A cloud, gguf, or ollama backend with no model and no `models:` list gives an error at run time. kdeps does not guess a model, because the backend possibly cannot serve it. Set `name:` on the resource or `models:` under `llm:` in `config.yaml`.

## Complete reference

<div v-pre>

```yaml
# resources/example.yaml
chat:
  model:
    name: llama3.2    # model name, or "router" to delegate to config
    temperature: 0.7      # 0.0 = deterministic, 2.0 = very random
    maxTokens: 1000       # hard cap on generated tokens
    topP: 0.9             # nucleus sampling threshold (0.0 to 1.0)
    frequencyPenalty: 0.0 # penalises tokens that have appeared frequently (-2.0 to 2.0)
    presencePenalty: 0.0  # penalises any token that has appeared at all (-2.0 to 2.0)
    subagent: qwen3       # the model of this chat's subagents (default: this chat's model)
    timeout: 60s          # one call fails if the model has not answered in 60s; with retries the step takes longer
  context:
    role: user            # role for this message: user, assistant, system

    prompt: "{{ get('q') }}"  # the prompt; supports {{ }} interpolation

    contextLength: 8192   # the context of the model, in tokens
```

</div>

## JSON shape, timeout, and streaming

```yaml
# resources/example.yaml
chat:
  model:
    timeout: 60s               # limit for each model call; retries repeat a call that timed out (a local llamafile or GGUF model: only with retries: set)
    streaming: true            # send the reply to the caller while the model writes it
  harness:
    output:
      json: true         # ask the model to return valid JSON
      keys:          # keys to extract from the JSON response
        - answer
        - confidence

      # JSON schema of the answer; kdeps checks each answer against it (implies json: true)
      schema:
        type: object
        properties:
          answer:
            type: string
          confidence:
            type: number
        required:
          - answer
          - confidence

```

With `json: true` or a `schema`, the output of the step is the JSON object or list itself: `get('llm').answer`. kdeps takes the JSON out of a code fence or out of the text around it. The step fails, so `flow.onError` applies, when:

- the answer has no JSON, or the JSON is broken or cut off (a higher `model.maxTokens` helps)
- the answer does not match the `schema`

A key from `keys` that the answer does not have is a warning in the log. If the answer has none of the keys, the output is the whole answer.

For a list of records, `items` has the schema of one record:

```yaml
# resources/quiz.yaml
actionId: quiz
chat:
  model:
    name: ministral3
  context:
    prompt: "Make 3 questions, each with 4 options, about the history of tea."
  harness:
    output:
      schema:
        type: object
        required: [questions]
        properties:
          questions:
            type: array
            items:
              type: object
              required: [question, options, correct]
              properties:
                question: {type: string}
                options: {type: array, items: {type: string}}
                correct: {type: string, description: "the right option, word for word"}
```

A later step reads `get('quiz').questions[0].question`. Ask for the right option as text, not as its number, because small models count badly. Do not leave out `type: object` and `properties:` at the top: without them the schema checks nothing, and a small model gives the schema back as its answer. `kdeps validate` warns about it in a release after 3.48.0.

`schema` works with every provider. OpenAI and the local models also limit the model to the schema itself. For OpenAI, list all `properties` under `required`.

### One of your labels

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

### A translation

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

### Details from a conversation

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

### Data from a document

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

### An answer with its source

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

### A text that keeps to rules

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

### An answer from tables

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

#### What kdeps checks in a query

- If a query has an error, the model gets the error and advice, such as the table that has the column. It then writes another query, up to `tries` times.
- If a query looks for `status = 'Berlin'`, and Berlin is a city, the model gets that as advice.
- If the question names a value such as "paid", and the query does not use it, the model writes the query again. It also does so for "how many orders" without a count, for "per city" without a group, and for a percentage of only the rows that the query picked.
- If no row has the text that the query looks for, `check` says so: `No row has country = 'Poland'.`
- If the answer in words has a number that is not in the rows, the model writes the answer again. If it is still wrong, `answer` has the rows themselves. If there are more rows than one, the answer must also name each of them.
- With no rows, more than 20 rows, or more than one row with three columns or more, `answer` has the rows and not the words of the model. A small model makes mistakes with those.

### Themes of a list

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

### Scores for a list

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

### Match two lists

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

### Correct a text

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

### Tasks from a meeting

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

### Summaries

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

## Reasoning, few-shot, and extra sampling

```yaml
# resources/example.yaml
chat:
  model:
    # sampling extras
    candidateCount: 1          # number of independent completions (alias: n)
    n: 1                       # alias for candidateCount (OpenAI style)
    minLength: 10              # minimum response length in tokens
    maxLength: 500             # maximum response length in tokens (alias for maxTokens)
    thinking:
      mode: high               # none | minimal | low | medium | high | xhigh | auto
      # budgetTokens: 8000     # omit to use the thinking-budget-high event (16000)
  context:
    fewShot:
      embeddingModel: ""  # embedding model for semantic few-shot selection (requires selectK)
      embeddingBackend: "" # backend serving the embedding model above

  harness:
    # chain-of-thought / few-shot
    chainOfThought: false      # inject step-by-step reasoning prefix into system prompt
```

## Provider fields

```yaml
# resources/example.yaml
chat:
  model:
    # anthropic-specific
    promptCaching: false           # add prompt-caching beta header; Anthropic only
    anthropicExtendedOutput: false # enable 128K output; adds interleaved-thinking beta header
    anthropicBetaHeaders: []       # additional anthropic-beta header values

    # openai-specific
    openAILegacyMaxTokens: false   # send max_tokens instead of max_completion_tokens
    openAIWebSearch: false         # OpenAI server-side web search; search-capable models only

    # google-specific
    googleCachedContent: ""    # name of a Google AI CachedContent resource to attach
    googleHarmThreshold: 0     # safety filter: 0=unspecified, 1=block-none, 2=block-few, 3=block-some, 4=block-most
    googleCloudProject: ""     # Vertex AI GCP project ID
    googleCloudLocation: ""    # Vertex AI region (e.g. "us-central1")

    # ollama-specific
    ollamaThink: false         # enable Ollama extended thinking
    ollamaKeepAlive: ""        # keep model loaded after request (e.g. "5m", "1h")
    ollamaPullModel: false     # auto-pull model if not present
    ollamaPullTimeout: ""      # timeout for model pull (e.g. "10m")
```

You set these fields on each resource, not in `config.yaml`. Their descriptions and examples:

- [LLM backends](/workflow/resources/llm-backends) - `promptCaching`, `cacheControl`, `anthropicExtendedOutput`, `anthropicBetaHeaders`, `googleCachedContent`, `googleHarmThreshold`, `googleCloudProject` / `googleCloudLocation`, `ollamaThink` / `ollamaKeepAlive` / `ollamaPullModel`, `openAILegacyMaxTokens`, `openAIWebSearch`, Ollama `streaming`
- [LLM provider reference](/reference/llm-server/providers) - per-provider config snippets and model names

## Advanced parameters

Full sampling control. All fields are optional. A field that you leave out takes its value from `resource_defaults.chat` in `~/.kdeps/config.yaml`, and then the default of the provider. The one exception is `temperature`: without a value, kdeps sends `0`, so the same prompt gives answers that are as equal as possible. OpenAI reasoning models take no `temperature`, so kdeps leaves it out there.

`topK`, `repetitionPenalty` and `minLength` go to local models, OpenRouter, Together and a server of your own (`base_url`). OpenAI and the other cloud APIs reject them, so kdeps leaves them out. Anthropic and Google also take `topK`.

```yaml
# resources/example.yaml
chat:
  model:
    temperature: 0.9          # 0.0 = deterministic, 1.0+ = more random/creative
    maxTokens: 500            # hard cap on generated tokens; 0 = model default
    topP: 0.9                 # nucleus sampling -- lower = less diverse vocabulary
    topK: 40                  # top-K sampling -- limits vocabulary to K most likely tokens
    seed: 42                  # fixed seed for reproducible outputs (provider support varies)
    frequencyPenalty: 0.0     # penalises tokens repeated in the output (-2.0 to 2.0)
    presencePenalty: 0.6      # penalises any token that appeared at all (-2.0 to 2.0)
    repetitionPenalty: 1.1    # multiplicative penalty for repetition (1.0 = none; >1 = penalise)
    stopWords:                # stop generation when any of these strings appear
      - "END"
      - "###"
  context:
    prompt: "Write a creative story"
```

## Context length

The context of a model holds the prompt, the history and the answer. `contextLength` sets its size in tokens, from 1024. `model.contextSize` is another name for it.

```yaml
# resources/example.yaml
chat:
  context:
    contextLength: 32768
```

| Backend | What it does |
|---|---|
| `file`, `gguf` | kdeps starts the model server with this context. A larger context needs more memory. |
| `ollama` | Each request asks Ollama for this context (`num_ctx`). |
| Cloud models, your own server | The provider sets the real context. A chat with `loop:` makes a summary of the older turns before the conversation is longer than your value. |

If you do not set it, a local model has 8192 tokens. Change this default with `KDEPS_CTX_SIZE`, `llm.ctx_size`, or `resource_defaults.chat.context_length` in `~/.kdeps/config.yaml`.

All chats of a workflow with the same local model share one server. The server gets the largest context that these chats need. A chat with no `contextLength` needs the default.

## Knowledge recall

Every `chat` call adds [knowledge vault](/workflow/agent-loop/knowledge) notes related to its prompt by default. kdeps refreshes the structural graph (links, tags, frontmatter; no model call).

kdeps follows the graph from the words of the prompt. Then it puts the best notes in a system message after the system prompt: name and summary, and the path when the chat has the `read_file` tool. With `noteText: true`, the text of the notes is there too. The recall token budget sets the limit. kdeps adds nothing when the vault is off, the resource sets `knowledge: false`, or no note matches. Calls write to the vault only with `workflow_notes: true` under `knowledge:`, which logs each call to the workflow's project (see [Workflow mode](/reference/agent-loop/knowledge#workflow-mode)).

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
name: Answer
chat:
  model:
    name: llama3.2
  context:
    prompt: "{{ get('q') }}"
  rag:
    noteText: true       # also the text of the notes, within the recall budget; default false
    # knowledge: false   # skip recall for this call; default true
```

</div>

`knowledge.enabled: false` in `~/.kdeps/config.yaml` turns recall off for every call.

## Scenario (conversation history)

`context.scenario` holds the messages that go before the prompt: the instructions and earlier turns of a conversation. The model gets the `system` messages first, then the `user` and `assistant` messages in the order of the list, then `context.messages`, and the prompt last.

Put instructions in a `system` message. An `assistant` message is text that the model said before, so `kdeps validate` warns when the list starts with one.

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    scenario:
      - role: system
        prompt: |
          You are an expert software developer.
          Always provide code examples.
          Be concise and practical.

      - role: user
        prompt: What is a REST API?

      - role: assistant
        prompt: |
          A REST API is an architectural style for web services.
          It uses HTTP methods (GET, POST, PUT, DELETE) to perform operations.
```

</div>

A prompt expression with no value, such as `get('q')` of a request without `q`, fails the step with `the prompt is empty`, and the caller gets a `400`. A chat with `context.files` or `context.messages` runs without a prompt.

## Judges

`guardrails.judges` reviews the answer before the step finishes. If a judge rejects it, the chat runs again with the feedback. `guardrails.judgePreset` uses the panel of a preset. The decision is in `judges` of the output, next to `message`.

```yaml
chat:
  guardrails:
    judges:
      - name: complete
        criteria: Every change in the changelog is listed.
```

The [Judge panel reference](/reference/agent-loop/judges) has each key, the graders, the presets and how to read the decision.

## Hide personal data

`guardrails.mask` hides personal data from the model. The model gets a placeholder in place of each value, and kdeps puts the values back in the answer:

<div v-pre>

```yaml
chat:
  model:
    name: gpt-4o-mini
  context:
    prompt: "Answer this customer: {{ get('q') }}"
  guardrails:
    mask: true
```

</div>

```text
request    I am ann@example.com, call me at +31 6 1234 5678.
model gets I am [EMAIL_1], call me at [PHONE_1].
model says I will write to [EMAIL_1].
answer     I will write to ann@example.com.
```

| `mask:` | What the model does not get |
|---|---|
| left out, or `false` | Nothing is hidden (the default) |
| `true` | Every kind in the next table |
| a list, such as `[email, phone]` | These kinds |
| a mapping: `kinds`, `words`, `patterns` | The kinds (all of them without `kinds`), and also your own words and patterns |

| Kind | What kdeps finds |
|---|---|
| `email` | Email addresses |
| `iban` | Bank account numbers with correct check digits |
| `card` | Payment card numbers with a correct check digit |
| `ssn` | Social security numbers of the United States, as `123-45-6789` |
| `ip` | IPv4 and IPv6 addresses |
| `phone` | Phone numbers with a country code (`+31 ...`), with a first `0`, or as `555-123-4567` |

kdeps does not know which words are names. Give the names, and the numbers of your own company:

<div v-pre>

```yaml
  guardrails:
    mask:
      words: ["{{ get('name') }}", "{{ get('names') }}"]   # one text, or a list from an earlier step
      patterns:
        CUSTOMER: 'C-\d{6}'                                # C-123456 becomes [CUSTOMER_1]
```

</div>

- The mask covers every call of the chat: the system prompt, the history, tool results, files of text, judges, subagents, and each round of a chat with `loop:`. The arguments of a tool call have the values again, so the tools work.
- The answer has the values while it streams too. The reasoning of the model keeps the placeholders.
- `words` match whole words, and capital letters make no difference.
- kdeps finds a value by its form, so it can miss one, or hide a number that only looks like a phone number. Pictures go to the model as they are, and `kdeps validate` warns about them.
- A conversation that `loop.session` keeps has the values, because it stays on your computer.
- A chat on PyBot gets the values, because PyBot runs on your computer and does not know what a placeholder is.

In an [eval](/reference/workflow/testing), the `prompt` of `assert.steps` is what the model gets, so a test can check that a value is hidden. To hide values in a text that goes to another place, such as a log or a database, use [`mask()`](/reference/expression-functions#mask-text-kind).

## Harness sections

`harness.sections` adds the agent loop's system-prompt sections to the chat, in the order listed, ahead of its other instructions:

```yaml
chat:
  context:
    prompt: "Summarize this text: {{ get('text') }}"
  harness:
    sections: [accuracy, honesty, output]   # assets/harness/<name>.yaml, kind: preamble-section
```

Any `preamble-section` entry works (`accuracy`, `honesty`, `output`, `scope`, `safety`, ...), including your overrides in `~/.kdeps/harness/` and in the `harness/` folder of the workflow. Your own file needs `kind: preamble-section`. A section you disabled adds nothing. An unknown name is an error of `kdeps validate` and `kdeps run`.

## Prompt mode

`promptMode` sets how the `harness.sections` text goes on the requests after the first in a tool loop:

```yaml
chat:
  harness:
    sections: [accuracy, honesty]
    promptMode: summary          # full (default): every request; summary: one line per section; auto: summary except on anthropic and openai
```

The first request always sends the full sections. A summary line is the section's `summary:` field.

## Skills

`tools.skills` lists folders of `SKILL.md` files, or GitHub refs, for the chat. `repo` gives the chat whole GitHub repositories. See [Skills of a workflow chat](/reference/agent-loop/skills#skills-of-a-workflow-chat).

## Agent loop

`loop:` runs the chat as the kdeps agent loop: the model calls built-in tools over many rounds, with compaction, and requests with the same session id continue one stored conversation.

```yaml
# resources/assistant.yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ get('q') }}"
  loop:
    tools: [read_file, edit_file, bash_exec]   # built-in tools by name; omit to offer all of them
    maxRounds: 25                              # model calls per request, the answer included; 0 = the agent default
    session: "{{ get('session') }}"            # same id = same conversation; omit for a fresh one each request
  harness:
    promptMode: auto                           # harness text after the first request (default full)
  guardrails:
    judges: auto                               # opt-in: automatic judge roster; a listed roster replaces it
```

`loop:` takes three forms:

| `loop:` | What the chat does |
|---|---|
| left out, or `false` | One model call (the default) |
| `true` | The agent loop with its defaults: every built-in tool, the default round limit, a fresh conversation each request |
| a mapping | The agent loop with the rules you set: `tools`, `maxRounds`, `session`, `memory` |

```yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ get('q') }}"
  loop: true
```

`tools: none` offers the model no tools. The loop then only keeps the conversation, and kdeps sends none of its tool instructions. Use it for a chat that remembers the conversation:

<div v-pre>

```yaml
chat:
  model:
    name: llama3.2
  context:
    prompt: "{{ get('message') }}"
    scenario:
      - role: system
        prompt: You are a helpful assistant.
  loop:
    tools: none
    session: "{{ info('sessionId') }}"   # one conversation for each browser (session cookie)
```

</div>

`session` keeps one conversation, in `~/.kdeps/sessions`. A chat with no `session` is not saved. `keep: 30d` deletes a conversation 30 days after its last message. When the chats of a workflow have different times, kdeps uses the longest one for conversations that nobody opens again. When one of them has `session` and no `keep`, it keeps those. `memory: true` keeps facts across all sessions of the project, as notes in `~/.kdeps/notes`. All callers share those facts, so do not turn it on for a public chat. See [Persistent memory](/workflow/agent-loop/memory).

A long conversation uses much of the context of the model. kdeps makes it shorter when it does not fit. To make it shorter when the caller asks, add `compact` to the loop: an expression that is true for such a request.

<div v-pre>

```yaml
  loop:
    session: "{{ get('session') }}"
    compact: "{{ get('compact') }}"   # {"session": "ann", "compact": true} in the request
```

</div>

A request for which `compact` is true runs no turn, and its prompt is not used. kdeps replaces the older turns of the conversation with a summary from the model and keeps the last 3 turns. The reply is the summary. The reply is empty when the conversation has fewer than 5 turns, and the conversation stays as it is. `compact` needs `session`.

The loop is off unless you ask for it: with `loop: true` and no `tools:` list, the model can call every built-in tool, including `bash_exec` and `edit_file`. The exceptions are the memory tools, which need `memory: true`, and `knowledge_recall`, which the list must name. List the tools a chat needs when its prompt carries text you do not control. `kdeps validate` and `kdeps run` warn when a `public: true` route reaches a loop with no `tools:` list.

```text
request -> chat (loop) -> tool rounds -> reply -> next resource
                 ^                |
                 +-- session -----+   stored under the workflow name + session id
```

- `session` is the only key to a conversation. With `session: "{{ get('session') }}"`, a caller who sends the id of another caller continues that conversation and gets answers from its history. Give callers ids that cannot be guessed, or take the id from a value that the caller cannot set, such as `info('sessionId')`.
- `tools` can also name a [connector of the project](/reference/resources/connectors#your-own-connector) (`components/NAME/tool.yaml`). A loop with no `tools:` list does not offer it.
- The loop uses the rest of the chat too: the system prompt in `context.scenario`, `context.messages`, `context.files`, `skills`, the settings under `model`, and `harness.output`. kdeps adds the system prompt to its own instructions for the loop. On each request, `context.messages` goes before the stored conversation of `session`, so set one or the other for history.
- `model.timeout` limits each model call, not the full turn.
- The model can also call the steps, components, MCP servers and A2A agents under `tools`. See [Your own tools in a loop](#your-own-tools-in-a-loop).
- The loop does not use `tools.list: auto`, `tools.choice`, `tools.maxRounds` or `rag.chunk`. `kdeps validate` warns about them. Use `loop.tools` and `loop.maxRounds`.
- The output has the plain chat shape: the reply is at `get('id').message.content`. Judges under `guardrails` review it as usual.
- How many tool rounds a turn takes depends on the task. A one-step task ends after that action. A larger task keeps going. Each round adds what happened to the context, and the task at hand stays in front of that context. After 8 tool rounds, the loop waits for a done signal before the next resource runs. The model ends with a line that is exactly `OK: everything is done`, or a line that is only `OK`. kdeps then marks the job and every task finished. A reply without that signal gets `nudge-done-signal` (twice) and then one tool-free request. If the signal is still missing, the reply says the job is not finished.
- File tools stay inside the workspace: the working directory of `kdeps run`, or `KDEPS_WORKSPACE_ROOT`. For a path outside it, the run waits for a person: `kdeps approve` lists the path.
- With the `interactive` input source, each line of the prompt is one request to this chat. See [Input sources](/reference/workflow/input-sources#interactive-source).
- `loop.maxRounds` counts the model calls. The last one has no tools, because it must give the answer: `maxRounds: 5` is at most 4 tool rounds and the answer. In a chat without `loop:`, `tools.maxRounds: 5` is 5 tool rounds.
- An unknown tool name fails the resource and lists the built-in tools. `subagent`, `ask_question` and `load_tools` come with every loop that has tools, so you do not need to list them.

### Subagents in a loop

`loop.subagents` sets what the [subagents](/workflow/agent-loop/subagent) of the loop can do. With `tools: all`, each one has the tools of the loop and works in its own copy of the git repository.

```yaml
chat:
  model:
    name: ministral3               # a model that calls tools
  loop:
    subagents:
      tools: all        # read-only (default) | all
      parallel: 29      # how many run at the same time
      workers: [http://192.168.1.60:8200]   # run them on other computers (kdeps worker)
```

The [subagents reference](/reference/agent-loop/subagent#settings-of-the-subagents) lists every key.

### Your own tools in a loop

`loop.tools` names built-in tools and components of the project. `tools.list` and `tools.components` work as in a [chat without a loop](/reference/workflow/tools), so a step, an MCP server or another agent can be a tool of the loop:

<div v-pre>

```yaml
# resources/support.yaml
actionId: support
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ input('message') }}"
  loop:
    tools: [read_file]      # built-in tools, and names from components/
  tools:
    list:
      - name: find_order
        description: Find an order by its number
        script: findOrder                  # actionId of a step
        parameters:
          id: {type: integer, description: The order number, required: true}
```

</div>

- With `loop.tools: none`, the loop has the tools under `tools` and no other built-in tool than `subagent`, `ask_question` and `load_tools`.
- A tool of the project replaces a built-in tool that has the same name.
- The [permission mode](/reference/safety) is checked for each step that the tool runs, as in a chat without a loop. To set the tier of the tool itself, name it under `tools:` in your policy file.

## Stream the reply

With `model.streaming: true`, a caller can read the reply while the model writes it. The caller asks for it with the header `Accept: text/event-stream`. Any other caller gets the usual JSON answer.

<div v-pre>

```yaml
# resources/chat.yaml
actionId: chat
chat:
  model:
    name: llama3.2
    streaming: true
  context:
    prompt: "{{ get('message') }}"
```

</div>

```bash
curl -N http://localhost:16395/api/v1/chat \
  -H "Accept: text/event-stream" \
  -H "Content-Type: application/json" \
  -d '{"message": "Say hi."}'
```

```text
event: text
data: {"actionId":"chat","text":"Hi"}

event: text
data: {"actionId":"chat","text":" there."}

event: done
data: {"success":true,"data":{"reply":"Hi there."},"meta":{...}}
```

| Event | Data |
|-------|------|
| `text` | The next piece of the reply of the step `actionId` |
| `restart` | Remove the text of this `actionId`: the model answers again, after a tool call or a failed attempt |
| `done` | The full answer: the same JSON that a caller without a stream gets. The last event |
| `error` | The full error answer, when the request fails after the first event. The last event |
| `ping` | An empty `text`: kdeps works on the answer. Skip it |

The `text` events are a preview. Show the answer of `done` when it comes.

- A request that fails before the first event gets the usual error status and JSON, not a stream.
- When nothing comes for 15 seconds, kdeps sends a `ping` event, so that a proxy does not close the stream. The stream has then begun, so a later failure is an `error` event.
- Every chat with `streaming: true` sends its text, also one that is not the last step. Set it only on the chat whose text the caller may see.
- kdeps sends no `text` events for a chat with judges, `harness.output` as JSON, an output parser or `streamThinking`: the text is not final or not text. The caller gets `done`.
- While a chat offers tools, its text stops at the first `{`, `[`, `<` or backtick, because a tool call can start there. `done` has the full reply.
- A chat in a `before:` or `after:` step sends no text.

In a browser, read the body of `fetch`, because `EventSource` cannot send a `POST`:

```js
const r = await fetch('/api/v1/chat', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json', Accept: 'text/event-stream' },
  body: JSON.stringify({ message }),
});
if (!r.headers.get('Content-Type').startsWith('text/event-stream')) {
  throw new Error((await r.json()).error.message);
}
const reader = r.body.pipeThrough(new TextDecoderStream()).getReader();
let buffer = '';
for (;;) {
  const { value, done } = await reader.read();
  if (done) break;
  buffer += value;
  const events = buffer.split('\n\n');
  buffer = events.pop();                      // the last part is not complete yet
  for (const event of events) {
    const [, name, data] = event.match(/^event: (.*)\ndata: (.*)$/);
    console.log(name, JSON.parse(data));
  }
}
```

The `chatgpt-clone` example shows each reply this way.

## Vision (file attachments)

Process images (set a vision-capable `name:` under the resource's `model:`):

<div v-pre>

```yaml
# resources/example.yaml
chat:
  model:
    name: llama3.2-vision
  context:
    prompt: "Describe this image"
    files:
      - "{{ get('file', 'filepath') }}"  # From upload
      - "./images/example.jpg"            # From filesystem
```

</div>

kdeps sends each file in the form that the provider needs:

| File | What the model gets |
|---|---|
| JPEG, PNG, GIF, WebP and other images | The image |
| Text: `.txt`, `.md`, `.csv`, `.json`, code | The text, below the prompt, with the file name |
| PDF, Word, Excel, PowerPoint, OpenDocument | The text, below the prompt, with the file name. A sheet is CSV, other text and the tables of a PDF are Markdown |
| ZIP, sound, a scanned PDF and other files without text | Nothing. The step fails with an error |

- A PDF or an Office file is sent in full. For a long one, use [`load_document`](/reference/resources/loader) and send only the parts that you need.
- One entry can give a list of paths: `"{{ info('files') }}"` attaches all uploads.
- If the request has no such upload, the answer is a 400 error. To make the file optional, use `"{{ default(get('file', 'filepath'), '') }}"`.
- An entry is a path, not a URL.

## Function calling

`tools.list` gives the model tools to call: a step of your own (`script:`), a kdeps tool by name, a tool of an MCP server or a skill of another agent. `tools.components` offers components as tools, and `tools.maxRounds` limits the rounds.

The [Function calling reference](/reference/workflow/tools) has each key, the rules of the tool loop, what kdeps does when a conversation is longer than the context of the model, and the kdeps tools by name.

## Chain-of-thought

`chainOfThought: true` injects a "think step-by-step" system prompt prefix before the first system message. The model reasons explicitly before answering. Works with any provider.

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  harness:
    chainOfThought: true   # prepend CoT instruction to the system prompt
```

## Semantic few-shot selection

When you have many examples and want semantic (embedding-based) selection instead of word-overlap, set `fewShot.embeddingModel` and `fewShot.embeddingBackend`. kdeps selects the K most similar examples by embedding cosine similarity.

```yaml
# resources/classifier.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    fewShot:
      selectK: 3
      embeddingModel: text-embedding-3-small   # embedding model for similarity ranking
      embeddingBackend: openai                 # backend that serves the embedding model
      examples:
        - role: user
          prompt: What color is the sky?
        - role: assistant
          prompt: blue
        # ... many more examples
```

You must set `fewShot.selectK`. If you do not configure an embedding model, kdeps uses word-overlap.

## Sampling: candidate count

`candidateCount` (or its alias `n`) requests N independent completions from the model. `message.content` is the first one, and `candidates` lists the text of all of them. Not all providers support multiple candidates.

```yaml
# resources/example.yaml
chat:
  model:
    candidateCount: 3   # generate 3 independent completions
  context:
    prompt: "{{ get('q') }}"
  # model.n: 3 is the same (OpenAI style)
```

## Sampling: length bounds

`minLength` and `maxLength` set lower and upper bounds on generated token count. `maxLength` is an alias for `maxTokens`.

```yaml
# resources/example.yaml
chat:
  model:
    minLength: 50      # minimum response length in tokens
    maxLength: 500     # maximum response length in tokens (alias for maxTokens)
  context:
    prompt: "{{ get('q') }}"
```

## Few-shot prompting

Inject example user/assistant pairs before the conversation to demonstrate the expected output format. The model follows the pattern in the examples.

<div v-pre>

```yaml
# resources/classifier.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    fewShot:
      examples:
        - role: user
          prompt: What color is the sky?
        - role: assistant
          prompt: blue
        - role: user
          prompt: What color is grass?
        - role: assistant
          prompt: green
```

</div>

### Examples from a file

`fewShot.from` takes an expression that gives records with the fields `prompt` and `answer`, such as the rows of a CSV file. They come after the ones under `examples`:

<div v-pre>

```yaml
# resources/classifier.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    fewShot:
      from: "{{ fromCSV(file('examples.csv')) }}"
```

</div>

### Dynamic example selection

When you have many examples, `fewShot.selectK` picks the K most relevant to the current prompt using word-overlap similarity:

<div v-pre>

```yaml
# resources/classifier.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    fewShot:
      selectK: 3   # pick 3 most similar examples
      examples:
        - role: user
          prompt: What color is the sky?
        - role: assistant
          prompt: blue
        # ... many more examples
```

</div>

### Token budget for examples

`fewShot.maxTokens` caps the total tokens used by examples, implementing the LengthBasedExampleSelector pattern. Useful when your example pool is large and you want to stay within context limits:

<div v-pre>

```yaml
# resources/classifier.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    fewShot:
      selectK: 10          # pick up to 10 similar examples
      maxTokens: 500       # but never use more than 500 tokens total
      examples:
        - role: user
          prompt: What color is the sky?
        - role: assistant
          prompt: blue
        # ... large example bank
```

</div>

You can use the two fields together. First, `fewShot.selectK` ranks examples by similarity. Then `fewShot.maxTokens` cuts the result to the token budget. kdeps always keeps pairs (user + assistant) complete.

## RAG context injection

`rag.retriever.passages` gives the model text that an earlier step found. kdeps puts the passages in one system message, `Retrieved context:`, after your own system messages. An entry is one text, or an expression that gives a list of texts. The example reads the results of a [`vector_store`](/workflow/resources/vector-store) step with the name `search`, so the step needs `flow.requires: [search]`.

<div v-pre>

```yaml
# resources/rag-chat.yaml
actionId: ragChat
flow:
  requires: [search]
chat:
  context:
    prompt: "{{ get('q') }}"
    scenario:
      - role: system
        prompt: Answer using only the retrieved context.
  rag:
    retriever:
      passages:
        - "{{ map(fromJSON(get('search')).results, #.content) }}"
```

</div>

### Contextual compression

`retriever.topK` keeps only the K chunks most relevant to the current prompt (Jaccard word-overlap similarity). Useful when a vectorstore returns many results but you only want the most relevant ones:

<div v-pre>

```yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  rag:
    retriever:
      passages:
        - "{{ map(fromJSON(get('search')).results, #.content) }}"
      topK: 5   # keep 5 most relevant chunks
```

</div>

### Token budget for retriever chunks

`retriever.maxTokens` sets the maximum total tokens of all added chunks. kdeps adds chunks in the order of their similarity score, until it gets to the budget:

<div v-pre>

```yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  rag:
    retriever:
      passages:
        - "{{ map(fromJSON(get('search')).results, #.content) }}"
      topK: 10           # pick 10 most relevant
      maxTokens: 1000    # but never use more than 1000 tokens
```

</div>

When combined, `retriever.topK` selects by relevance first, then `retriever.maxTokens` prunes the result to the token budget.

## Long documents in parts

A document can be longer than the context of the model. Give it in `rag.chunk.text`, and put only the task in `context.prompt`. kdeps splits the text and asks the model about each part.

<div v-pre>

```yaml
chat:
  context:
    prompt: List the risks in this contract.
  rag:
    chunk:
      text: "{{ input('fileContent') }}"
      combine: true         # one final answer from the answers to all parts
```

</div>

Each call has the prompt, then the number of the part, then the part. A text that fits in one part goes in one call.

| Field | Meaning |
|---|---|
| `text` | The text to split. Without it, kdeps splits `context.prompt`, and each call has only its part of the prompt. |
| `combine` | `true` asks the model for one final answer from the answers to the parts. You can also write your own instruction: `combine: Keep the five largest risks.` Many answers go in more than one round. |
| `size` | The length of a part in characters (or in tokens with `splitter: token`). The default is made for the context of the model, with a maximum of 40000 characters. |
| `overlap` | The characters that two adjacent parts share. The default is 0. |
| `splitter` | `recursive` (default), `markdown` or `token`. |

- Without `combine`, the answer is all replies in order, with an empty line between them. With `harness.output.json: true`, it is a list with one object for each part.
- With `combine` and `harness.output.json: true`, the answer is one object.
- kdeps asks about more than one part at the same time. A local model gets only as many calls as it can answer at once.
- Without `size`, kdeps makes the parts smaller when the model says that a part is too long. With `size`, the step fails and the error names the part.
- `usage` adds up all calls.

## Prompt variables

`context.promptVars` gives names to values. `{{ name }}` in the prompt or in a `scenario` message is replaced by the value. The value is data: an expression inside it does not run.

<div v-pre>

```yaml
chat:
  context:
    promptVars:
      tone: friendly
      customer: "{{ get('customer') }}"
    prompt: "Write a {{ tone }} reply to {{ customer }} about: {{ get('q') }}"
```

</div>

With `goTemplate: true`, the prompt is a [Go template](https://pkg.go.dev/text/template) over the same names, with conditions and loops: `{{if .customer}}Dear {{.customer}}{{end}}`. Put kdeps expressions in `promptVars`, not in the template.

## Output parsers

`harness.output.parser` tells the model which form the answer must have, and changes the answer to that form. The result is in `message.content`.

| `parser` | `message.content` |
|---|---|
| `simple` | The text without spaces around it |
| `boolean` | `true` or `false` |
| `csv` | A JSON list of the values |
| `enum:red,blue` | One of the listed values. For labels with a meaning, use [`choices`](#one-of-your-labels) |
| `regex:(?P<year>\d{4})` | A JSON object with the named groups |
| `regex_dict:city=City,year=Year` | A JSON object with one field for each label in the text |
| `structured` | The JSON object of a fenced `json` block. Each value must be text: an object with a number stays as the model wrote it |
| `combining:boolean,simple` | The first parser that can read the answer |

An answer that the parser cannot read stays as the model wrote it, and the log shows a warning.

## Keep answers

Set `model.cache` to keep the answer to a request. When the same request comes again within that time, kdeps gives the same answer and does not call the model. Use it for questions that many callers ask, or for a list with repeated items.

```yaml
# resources/example.yaml
chat:
  model:
    name: gpt-4o-mini
    cache: 1h                    # 30s, 5m, 1h or 7d; not set: each request calls the model
  context:
    prompt: "Give the category of this ticket: {{ input('ticket') }}"
```

- The request is the same when the prompt after interpolation, the messages before it, the model, the tools and the settings are all the same. A date in the prompt, or the history of a session, makes it a new request.
- The output has `cached: true`, and `usage` is 0. A JSON answer has only the keys of the model.
- kdeps does not keep an error, an answer that is cut off, or an answer that is not the JSON you asked for.
- All callers of the workflow share the answers. If an answer must differ for each caller, put what makes it differ in the prompt.
- The answers are only in memory, at most 1000 of them. They are gone when the workflow stops or restarts.
- Tools run again each time. Only the answers of the model are kept.
- Two requests that come at the same time both call the model.
- A chat with `loop:` does not use `cache`.

## Accessing output

```yaml
# resources/example.yaml
flow:
  requires: [llmResource]
apiResponse:
  response:
    answer: get('llmResource').message.content   # reply text
    raw: get('llmResource')                      # full response object
    tokens: get('llmResource').usage.totalTokens # also promptTokens and completionTokens
    parsed: get('llmResource').answer            # if output.json: true with key "answer"
```

`usage` adds up all model calls of the step, tool rounds included. It is there when the provider reports token counts. A JSON answer has only the keys of the model: read its tokens with `usage('llmResource')`. See [Usage and cost](/workflow/usage).

`cached: true` is in the output when the answer comes from [`model.cache`](#keep-answers).

`truncated: true` is in the output when the model stopped at its limit for the length of an answer, so the end of the answer is missing. kdeps also writes a warning to the log. Set a larger `model.maxTokens`, or ask for a shorter answer.

A failed call fails the resource. The backend can return an HTTP error, have a
timeout, or be unreachable. In these conditions, the resource gives the error
`LLM call failed: <cause>`. The cause is the error text of the provider, if it
sends one. The resource never gives an empty result, so
`get('llmResource').message.content` never resolves to `<nil>`. Use `onError:`
to try again or to use a fallback.

## See also

- [LLM backends](/workflow/resources/llm-backends) - Configure model, backend, API keys, and routing
- [Function calling](/workflow/tools) - LLM function calling
- [Docker deployment](/deploy/docker) - Deploying with local models
