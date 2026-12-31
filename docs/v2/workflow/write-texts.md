---
searchWords: write text copy copywriting product description post social media linkedin tweet sms summary headline reply email length limit characters words sentences banned words tone style plain language seo meta description versions variants
---

# Write texts to your rules

::: info Needs a kdeps release after 3.47.0
`harness.output.write` and `checkText()` are new. Release 3.47.0 does not have them yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

A product text of at most 160 characters, a post that must have the address, a reply of 60 words, a summary of 2 sentences: a model writes them fast, but it cannot count. It also adds quotes and Markdown, uses the word that you did not want, or makes up a number.

With `harness.output.write`, kdeps tells the model your rules, checks the text, and asks for another one when it breaks a rule. The output says if the text is good.

| You want | Use |
|---|---|
| A length | [`max` and `min`](#the-rules) |
| Words that must be in the text, or must not be in it | [`use` and `avoid`](#the-rules) |
| A text for each row of a list | [A text for each product](#a-text-for-each-product) |
| Some texts to choose from | [`versions`](#more-versions) |
| A letter that is easy to read | [Plain language](#plain-language) |
| To check a text that a person wrote | [`checkText()`](#check-a-text-that-is-there) |

## A post with a limit

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: posts
  version: "1.0.0"
  targetActionId: post
resources:
  - actionId: post
    chat:
      model:
        name: ministral3
      context:
        prompt: Write a post about the opening of our second shop.
      harness:
        output:
          write:
            max: 200 characters
            use: [Kerkstraat 12, 7 March]
            avoid: [excited, thrilled]
            from: |
              Bakery De Korenaar opens a second shop on Saturday 7 March 2026
              at Kerkstraat 12 in Utrecht. The first 50 customers get a free
              croissant. Open from 8:00 to 17:00.
```

```bash
kdeps run
```

The output of the step is:

```json
{
  "text": "Bakery De Korenaar opens a new shop at Kerkstraat 12 on 7 March. First 50 customers get a free croissant. Open daily from 8:00 to 17:00.",
  "ok": true,
  "check": [],
  "characters": 136,
  "words": 26,
  "tries": 1
}
```

| Key | What it has |
|---|---|
| `text` | The text, with no quotes, comment, Markdown or emoji around it or in it |
| `ok` | `true` when the text keeps to every rule |
| `check` | The rules that it does not keep to, each with `rule`, `said` (the words in the text) and `reason` |
| `characters`, `words` | How long the text is |
| `tries` | How many times the model wrote it |

The prompt says what to write. `from` has the facts: a text, a record or a list. Without `from`, put the facts in the prompt or in `context.files`.

## The rules

| Key | Example | What it does |
|---|---|---|
| `max`, `min` | `160 characters`, `[2 sentences, 40 words]` | The most and the least. You can count characters, words, sentences and paragraphs |
| `use` | `[Kerkstraat 12, 7 March]` | Must be in the text, written in this way. Capitals do not count. An empty value asks for nothing |
| `avoid` | `[best, "cheap*", "!"]` | Must not be in the text. `best` is a whole word, and `cheap*` also finds "cheaper" |
| `sentenceWords` | `12` | The most words of one sentence |
| `language` | `nl` | The language of the text. Without it, that of the prompt |
| `rules` | `text endsWith '.'` | Your own [expressions](/workflow/expressions). They know `text` |

Write the shortest form in `use`: with `89 euros`, the text "€89" is wrong.

`write: 160 characters` is short for a map with only `max`.

### Numbers that nobody gave

A number, a date or a time in the text must be in the prompt, in `from` or in a file of the chat. "5 pm" is the same as "17:00". For a text such as a story, set `ownNumbers: true`.

kdeps does not check the meaning of the words. A small model can still write a promise that you did not give, such as a refund. Let a person read a text before it goes to a customer: see [Approvals](/reference/workflow/resources#approval).

### A text that stays wrong

The model writes a text up to 4 times (`tries`). When only a word in one sentence is wrong, it writes only that sentence again. After the last try, kdeps leaves out the last sentences of a text of one paragraph, if the rest keeps to all rules. If that does not help, the step gives the best text with `ok: false`. A next step can stop on it:

<div v-pre>

```yaml
# resources/send.yaml
actionId: send
flow:
  requires: [post]
validations:
  check:
    - output('post').ok
component:
  name: slack_post
  with:
    path: chat.postMessage
    body:
      channel: C0123
      text: "{{ output('post').text }}"
```

</div>

## A text for each product

This step writes a text for each row of `products.csv`:

```csv
name,price,weight,material
Alder rain jacket,89,340 g,recycled polyester
Birch cap,24,60 g,cotton
Fir gloves,45,90 g,merino wool
```

<div v-pre>

```yaml
# resources/texts.yaml
actionId: texts
flow:
  items: ["{{ fromCSV(file('products.csv')) }}"]
chat:
  model:
    name: ministral3
  context:
    prompt: Write a product text for our web shop.
  harness:
    output:
      write:
        from: "{{ item }}"
        max: 160 characters
        use: "{{ item.price }} euros"
        avoid: [best, perfect, "cheap*"]
        note: The reader walks in the mountains. Friendly, with no exclamation marks.
```

</div>

Each row gets its text: "Alder rain jacket in recycled polyester, 89 euros, for steady mountain walks." The output is the list of rows with `text`, `ok` and `check` added, so <code v-pre>{{ toCSV(get('texts')) }}</code> is the file for your shop, and <code v-pre>{{ filter(get('texts'), not #.ok) }}</code> has the rows that a person must look at.

## Your own style

`note` says what the tone is. `like` shows it, with one or more texts of your own:

```yaml
write:
  max: 60 words
  note: To a customer who waits for a parcel. Calm, and no excuses.
  like:
    - Your parcel is on its way. You get it on Friday. Is nobody at home? Your neighbor can take it.
```

The model uses the style of these texts and not their facts. A number that is only in `like` is wrong in the text.

## More versions

`versions: 3` gives 3 texts that differ, for example to test two posts. `text` is the first one that is good, and `versions` has all of them, each with its own `ok` and `check`.

## Plain language

This step makes a hard letter easy to read:

<div v-pre>

```yaml
# resources/plain.yaml
actionId: plain
chat:
  model:
    name: ministral3
  context:
    prompt: Explain to a tenant what this letter asks.
  harness:
    output:
      write:
        from: "{{ file('letter.txt') }}"
        max: 80 words
        sentenceWords: 12
        use: [15 June]
        rules:
          - check: not (text contains 'lessee')
            message: Say you, not lessee.
```

</div>

The model reads `message` too when it writes the text again.

## A summary

Put the text in `from`, and limit the sentences:

<div v-pre>

```yaml
write:
  max: [2 sentences, 300 characters]
  from: "{{ get('article') }}"
```

</div>

A document that is too long for the model goes to the model in parts first: see [Long documents in parts](/reference/resources/llm#long-documents-in-parts).

## Check a text that is there

`checkText(text, rules)` checks a text with no model, for example one that a person wrote or that another step made. The rules are `max`, `min`, `use`, `avoid`, `sentenceWords`, `language` and `from`:

```bash
kdeps eval "checkText('The best jacket', {max: '20 words', avoid: ['best']})"
```

```json
{
  "characters": 15,
  "check": [
    {
      "reason": "The text must not have \"best\".",
      "rule": "avoid",
      "said": "best"
    }
  ],
  "ok": false,
  "words": 3
}
```

## Test it

In an [eval](/workflow/testing), the mock of the step is the text. kdeps checks it as a text of the model:

```yaml
# workflow.yaml
deploy:
  apiServer:
    routes:
      - path: /
        methods: [POST]
evals:
  - name: a text with a banned word is not ok
    request: {method: POST, path: /}
    mock:
      post: We are thrilled to open on 7 March at Kerkstraat 12.
    assert:
      body:
        contains: must not have
```

## Which model

We asked for 7 texts with 1 to 5 rules each: a product text, a text message, a post, an email, a summary, a headline and a long product text. With the rules only in the prompt, `llama3.2` kept to all of them in 10 of 21 texts, and `ministral3` in 1 of 7. With `write`, `ministral3` had all 7 right, and `llama3.2` 6 or 7, most of them the first time. `ministral3` took 4 to 20 seconds for a text on a computer with 4 processor cores and no graphics card. `llama3.2` is 3 times as fast, but it writes in a plain way, sometimes adds a promise, and is weak in other languages than English.

## Read next

- [LLM resource](/reference/resources/llm#a-text-that-keeps-to-rules) - every key of `write`
- [Letters and emails to a list](/workflow/letters) - a fixed text with a name in it, with no model
- [Translate texts and files](/workflow/translations) - the same text in another language
- [Answer from your own documents](/workflow/answer-from-documents) - an answer with its source
