# Correct spelling and grammar

An agent can take the mistakes out of a letter, a page of documentation, the texts of an app, or a Word file. If you ask a model to correct a text, it often does more. It writes better words, adds a subject line, changes `within 5 days` to `within five business days`, or translates the text. Then it gives a list of corrections that is not right. With `harness.output.correct`, kdeps compares each sentence with the answer of the model, and takes over only what is a correction.

::: info Needs a kdeps release after 3.48.0
`harness.output.correct` is new. Release 3.48.0 does not have it yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

| You want to | Use |
|---|---|
| Correct a text or a page | [`correct: true`](#correct-a-text) |
| Use British or American spelling | [`correct: en-GB`](#settings) |
| Keep names and your own words | [`keep`](#settings) |
| Show a person what changed | [`changes`, or `diff()`](#show-the-changes) |
| Correct a Word, PowerPoint or Excel file | [`office_texts`](#word-powerpoint-and-excel) |

## Correct a text

The prompt is the text itself, with no instruction:

<div v-pre>

```yaml
# resources/fix.yaml
actionId: fix
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ file('letter.md') }}"
  harness:
    output:
      correct: true
```

</div>

For the text `We has send the 3 boxes. They will arive before noon.`, the output is a record such as this one:

```json
{
  "text": "We have sent the 3 boxes. They will arrive before noon.",
  "changes": [
    {"before": "has", "after": "have", "in": "We has send the 3 boxes."},
    {"before": "send", "after": "sent", "in": "We has send the 3 boxes."},
    {"before": "arive", "after": "arrive", "in": "They will arive before noon."}
  ],
  "check": [
    {"before": "before", "after": "at", "in": "They will arive before noon.",
     "reason": "it is another word, not a correction"}
  ]
}
```

| Field | What it has |
|---|---|
| `text` | The corrected text. `get('fix').text` in the next step |
| `changes` | Each change in the text, with the sentence of the writer. kdeps finds them by itself, so the list is always right |
| `check` | What the model also wanted to change, and why it is not in the text |

In a file with keys, such as JSON, each change has the `key` of its text too.

## What does not change

- **Numbers.** `3` does not become `4` or `three`, and `2,5` does not become `2.5`.
- **Names.** A word with a capital letter inside a sentence, such as `Abdelkader`, does not become another word. In German each noun has a capital letter, so there this rule is off.
- **Other words.** `brekkie` does not become `breakfast`, and `before` does not become `at`.
- **Not.** `I don't agree` does not become `I do agree`.
- **Your spelling.** `colour` stays `colour`, unless you ask for `en-US`.
- **The form of the file.** Headings, lists, line ends, code, links, `{name}` and the keys of a JSON file stay. The formats are the same as those of [a translation](/workflow/translations#files-that-keep-their-form): Markdown, HTML, JSON, YAML, `.po`, `.properties`, `.strings`, Android, `.srt`, `.vtt` and plain text.

A change of a number, a name or a word can still be right, so it is in `check` with the reason. To stop when there is something to look at, test the list in the next step:

<div v-pre>

```yaml
validations:
  check:
    - len(get('fix').check) == 0
```

</div>

## Settings

<div v-pre>

```yaml
harness:
  output:
    correct:
      language: en-GB                  # colour, not color
      keep: [Kdeps, brekkie, FlexPlan] # these are right
      note: Write "e-mail" with a hyphen.
```

</div>

| Key | Meaning |
|---|---|
| `language` | The language of the text: a code such as `nl` or `en-GB`, or a name. kdeps sees the large European languages by itself in a text of some sentences. For a short text or another language, set it. |
| `keep` | Names and words that are right. It is a list, or an expression such as <code v-pre>{{ split(file('names.txt'), '\n') }}</code> |
| `note` | More for the model, such as a rule of your house style. A rule that asks for other words does not work: kdeps does not take them over. For that, use [`write`](/workflow/write-texts). |
| `format` | The format of the prompt, when kdeps does not see it |

`correct: en-GB` is short for a map with only `language`.

## Show the changes

`diff()` marks the changes in the text, so that a person can look at them in a browser:

<div v-pre>

```yaml
# resources/show.yaml
actionId: show
flow:
  requires: [fix]
apiResponse:
  response:
    text: "{{ get('fix').text }}"
    marked: "{{ diff(file('letter.md'), get('fix').text, {by: 'word', format: 'html'}) }}"
    changes: "{{ get('fix').changes }}"
```

</div>

See [Compare two versions](/workflow/compare) for the other formats.

## Word, PowerPoint and Excel

`office_texts` reads the texts of a file as a list, and writes a copy with the corrected texts in the same places. The look, the pictures and the tables stay:

<div v-pre>

```yaml
# resources/read.yaml
actionId: read
component:
  name: office_texts
  with:
    file_path: offer.docx
```

```yaml
# resources/fix.yaml
actionId: fix
flow:
  requires: [read]
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ get('read').texts }}"
  harness:
    output:
      correct: true
```

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [fix]
component:
  name: office_texts
  with:
    file_path: offer.docx
    texts: "{{ fromJSON(get('fix').text) }}"
    save_as: offer-corrected.docx
```

</div>

## How good is it?

We wrote 58 sentences with the right text for each: 42 in English, 10 in Dutch and 6 in German. In 14 of them there is no mistake. A sentence counts as right when all of it is right. This is on a computer with 4 processors and no graphics card:

| | English, with mistakes | Dutch, with mistakes | German, with mistakes | No mistake, and not changed | For each sentence |
|---|---|---|---|---|---|
| `ministral3` | 25 of 32 | 4 of 7 | 2 of 5 | 12 of 14 | 3 to 4 seconds |
| `llama3.2` | 17 of 32 | 1 of 7 | 3 of 5 | 14 of 14 | 1 second |

- Use `ministral3` or a larger model. It can also make a mistake of its own: it changed `kdeps` to `kdep`, and the Dutch `bakkie` to `bakje`. Put such words in `keep`.
- In most of the other sentences a part of the mistakes is gone. What the model does not see stays in the text, so a person still has to read an important letter.
- With only the instruction "Correct the spelling and grammar" in the prompt, `ministral3` gave a letter a subject line and a company name that were not there. `llama3.2` listed corrections that it did not make.

## Test it with no model

In an [eval](/workflow/testing), the mock of the step is the corrected text:

```yaml
# workflow.yaml
evals:
  - name: the letter goes back with no mistakes
    request: {method: POST, path: /letter, body: {text: We has it}}
    mock:
      fix: We have it
    assert: {status: 200}
```

## Good to know

- PyBot cannot correct a text. Choose another model with `kdeps model`.
- The sentences go to the model in groups of 8, so a long file is no problem. The same sentence goes to it once. For a file with hundreds of sentences, set a longer `timeout` under `model`.
- When the model answers a sentence in place of correcting it, kdeps asks one more time. If that does not help, the sentence stays as it is and is in `check`.
- `correct` sets the form of the answer. It does not go together with `choices`, `translate`, `write`, `schema`, `keys`, `parser`, `tools` or `context.files`.

## Read next

- [LLM resource](/reference/resources/llm#correct-a-text) - every key of `correct`
- [Write texts to your rules](/workflow/write-texts) - new texts with your length and your words
- [Translate texts and files](/workflow/translations) - the same file in another language
- [Compare two versions](/workflow/compare) - show what changed
