# Translate texts and files

::: info Needs a kdeps release after 3.47.0
`harness.output.translate`, `checkTranslation()` and the `office_texts` component are new. Release 3.47.0 does not have this yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

An agent can translate an email, a page of documentation, the language files of an app, subtitles, or a Word contract. If you give a whole file to a model, it can lose a line, change `{name}` to `{naam}`, or translate the keys. With `harness.output.translate`, kdeps sends only the texts of the file, checks each answer, and puts it in the same place.

| You want to translate | Use |
|---|---|
| A text, a Markdown page, a web page | [`translate: nl`](#translate-a-text) |
| The language files of an app | [`flow.items` with the languages](#the-language-files-of-an-app) |
| Only what is new or changed | [`have` and `haveFrom`](#only-new-texts) |
| With your own words for some terms | [`glossary`, `keep` and `note`](#your-own-words) |
| Subtitles | [The `.srt` or `.vtt` file](#subtitles) |
| Word, PowerPoint and Excel files | [`office_texts`](#word-powerpoint-and-excel) |

## Translate a text

The prompt is the text itself, with no instruction. `translate` is the language:

<div v-pre>

```yaml
# resources/translate.yaml
actionId: translate
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ file('guide.md') }}"
  harness:
    output:
      translate: nl
```

</div>

The output is a record. `get('translate').translation` is the new text:

```json
{
  "translation": "# Aan de slag\n\nInstalleer de app en open het menu.\n",
  "language": "nl",
  "translated": 2,
  "reused": 0,
  "check": []
}
```

| Field | What it tells |
|---|---|
| `translation` | The text or the file in the other language |
| `language` | The code of the language: `nl`, also when you write `Dutch` |
| `translated` | How many texts the model translated |
| `reused` | How many texts come from [`have`](#only-new-texts) |
| `check` | [The texts that need a person](#check-the-result) |

The language is a code such as `nl`, `pt-BR` or `zh-Hant`, or a name such as `Dutch`. The model sees the language of the source by itself. For a short text that can be more than one language, add `from`.

## Files that keep their form

kdeps sees the format of the prompt by itself:

| Format | What stays as it is |
|---|---|
| `markdown` | Headings, lists, tables, code, and the addresses of links |
| `html` | Tags, scripts and styles |
| `json`, `yaml` | Keys, order, numbers, spaces and comments. `.arb` files are JSON too |
| `po` | Everything but the empty `msgstr` lines |
| `properties`, `strings`, `android` | Keys and comments. `android` is `strings.xml`, `strings` is the format of iOS |
| `srt`, `vtt` | Times and numbers |
| `text` | The empty lines between paragraphs |

To set the format yourself, use the mapping: `translate: {to: nl, format: markdown}`.

Names in braces such as `{name}` and <code v-pre>{{count}}</code>, `%s`, inline code, tags and the addresses of links must be in the translation too. When a model changes one of them, kdeps repairs it or asks again.

## The language files of an app

`flow.items` runs the step for each language, and `write_file` saves each result:

<div v-pre>

```yaml
# resources/translate.yaml
actionId: translate
flow:
  items: [nl, de, fr]
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ file('locales/en.json') }}"
  harness:
    output:
      translate:
        to: "{{ item }}"
        have: "{{ file('locales/' + item + '.json') }}"
        note: The buttons and messages of a web shop. Informal.
```

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [translate]
  items: ["{{ get('translate') }}"]
component:
  name: write_file
  with:
    file_path: "locales/{{ item.language }}.json"
    content: "{{ item.translation }}"
```

</div>

## Only new texts

With `have`, the texts that are in the translated file stay, also when a person changed them. Only the texts that it lacks go to the model. If the file is not there yet, as on the first run, the model translates all texts.

A text that changed in the source has a translation already, so `have` alone keeps the old one. Give the source of the last time in `haveFrom`, and a changed text gets a new translation too:

<div v-pre>

```yaml
harness:
  output:
    translate:
      to: nl
      have: "{{ file('guide.nl.md') }}"
      haveFrom: "{{ file('guide.last.md') }}"   # guide.md when you made guide.nl.md
```

</div>

Markdown, HTML and text files have no keys. For these files, `have` always needs `haveFrom`, and kdeps compares the two source texts.

## Your own words

<div v-pre>

```yaml
harness:
  output:
    translate:
      to: nl
      glossary:                 # words with the translation that they must get
        cart: winkelwagen
        checkout: afrekenen
      keep: [Acme, FlexPlan]    # names that stay as they are
      note: A web shop for bikes. Informal, and short enough for a button.
```

</div>

`glossary` also takes the rows of a file, such as <code v-pre>{{ fromCSV(file('terms.csv')) }}</code>, with the columns `term` and `translation`. For more languages in one file, give each language its own column: `term,nl,de,fr`.

## Check the result

If a translation has a problem, kdeps asks one more time. A text that is still not good stays in the source language, and is in `check` with the reason:

```json
{"key": "greeting", "text": "Hi {name}", "translation": "Hallo", "reason": "it has no {name}"}
```

The step does not fail for this. To stop when there is something to check, look at the list in the next step:

<div v-pre>

```yaml
validations:
  check:
    - len(get('translate').check) == 0
```

</div>

`checkTranslation(source, translation)` checks two files with no model, for example files that a person translated:

<div v-pre>

```yaml
# resources/check.yaml
actionId: check
apiResponse:
  response: "{{ checkTranslation(file('locales/en.json'), file('locales/nl.json')) }}"
```

</div>

| Field | What it has |
|---|---|
| `ok` | `true` when nothing is missing or broken |
| `texts` | How many texts the source has |
| `missing` | Texts with no translation |
| `broken` | Texts that lost a `{name}`, a tag or a link, with the reason |
| `same` | Texts that are the same in both files. This can be right, such as for a name |
| `extra` | Keys that are only in the translation |

A `.po` file has both languages, so give only that file: `checkTranslation(file('nl.po'))`.

No check can tell if a translation is good. Let a person who knows the language read a contract or a medical text.

## Subtitles

Subtitles keep their times, and long lines are divided again:

<div v-pre>

```yaml
context:
  prompt: "{{ file('video.srt') }}"
harness:
  output:
    translate: nl
```

</div>

To make the subtitles from the sound of a video, see [Recordings, transcripts and subtitles](/workflow/recordings).

## Word, PowerPoint and Excel

`office_texts` reads the texts of a `.docx`, `.pptx` or `.xlsx` file as a list. With `texts` and `save_as`, it makes a copy of the file with other texts in the same places. The look, the pictures and the tables stay.

<div v-pre>

```yaml
# resources/read.yaml
actionId: read
component:
  name: office_texts
  with:
    file_path: contract.docx
```

```yaml
# resources/translate.yaml
actionId: translate
flow:
  requires: [read]
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ get('read').texts }}"
  harness:
    output:
      translate: nl
```

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [translate]
component:
  name: office_texts
  with:
    file_path: contract.docx
    texts: "{{ fromJSON(get('translate').translation) }}"
    save_as: contract.nl.docx
```

</div>

- A part of a paragraph with its own look is between numbered tags: `You pay <1>800 euros</1>`. The translation keeps the tags, so the same words are bold.
- Numbers, dates and formulas are not in the list. The column names of an Excel table are not in it either, because formulas use them.
- Texts in charts and pictures are not in the list.

## Test it with no model

In an [eval](/workflow/testing), the mock of the step is the translation:

```yaml
# workflow.yaml
evals:
  - name: the answer is in Dutch
    request: {method: POST, path: /translate, body: {text: Hello}}
    mock:
      translate: Hallo
    assert: {status: 200}
```

## Good to know

- A larger model translates better. In a test, `ministral3` wrote good Dutch, and `llama3.2` made mistakes in some sentences.
- PyBot cannot translate. Choose another model with `kdeps model`.
- The texts go to the model in groups, so a long file is no problem. For a file with hundreds of texts, set a longer `timeout`.
- In HTML, the text of attributes such as `alt` and `title` is not translated.
- The plural forms in a `.po` file follow the header of that file.
- `translate` sets the form of the answer. It does not go together with `choices`, `schema`, `keys` or `parser`.

## Read next

- [LLM resource](/reference/resources/llm#a-translation) - every key of `harness.output`
- [Work in any language](/workflow/languages) - files that are not UTF-8, dates and numbers
- [Excel, Word and PowerPoint files](/workflow/office-files) - make and change these files
- [Run a step for each item](/workflow/items) - run more languages at the same time
