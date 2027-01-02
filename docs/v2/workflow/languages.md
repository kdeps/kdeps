# Work in any language

An agent can read, search and answer in any language. This page says what kdeps does by itself, and what you can set.

## Answer in the language of the question

Most models do this by themselves: say nothing about it in the role first, and try your agent with a question in each language. If an answer comes in the wrong language, add this line at the end of the role, the system prompt of `resources/llm.yaml`:

```text
The language of your answer is always the language of the question, not of these notes.
```

Name no language there. `Answer an English question in English, and a German question in German` makes it worse: in a test with English notes and eight questions, `ministral3` then answered three of the five English questions in German. Without a word about the language, and with the line above, all eight answers were in the correct language.

A step with [`cite`](/workflow/answer-from-documents) also does this by itself. Name a language in its `note:` only when each answer must be in that one language.

## Files that are not UTF-8

Text in kdeps is UTF-8. Excel and older programs often save another encoding, and then `é` or `東` is not readable. kdeps finds the encoding and reads the text as UTF-8:

1. The byte order mark at the start of the file.
2. The charset of the `Content-Type` header (a web request or an answer).
3. The charset that an HTML page or an XML file names.
4. UTF-8, when the content is valid UTF-8.
5. The encoding that fits the content best: Western and Central European, Turkish, Cyrillic, Greek, Hebrew, Arabic, Japanese, Chinese or Korean.

This works for `--file` and standard input, uploads, `load_document`, `chat.files`, `http_request`, `search_local`, and the requests that your agent gets. The fifth step is a guess. If a short text comes out wrong, save the file as UTF-8.

The `file`, `read_file` and `web_scraper` components use the same first four steps, and then Windows-1252 (Western Europe). Tell the `file` component the name of any other encoding:

```yaml
# resources/read.yaml
actionId: read
component:
  name: file
  with:
    operation: read
    path: /data/orders.csv
    encoding: shift_jis
```

Files that are not text, such as pictures, stay as they are.

## A CSV file for Excel

Excel reads a CSV file as UTF-8 only when it starts with a byte order mark. Write it with `encoding: utf-8-sig`:

<div v-pre>

```yaml
# resources/export.yaml
actionId: export
component:
  name: file
  with:
    operation: write
    path: /data/clients.csv
    content: "{{ toCSV(get('clients')) }}"
    encoding: utf-8-sig
```

</div>

`fromCSV` and `load_document` accept `,`, `;`, a tab and `|` between the cells. They take the one that the first row uses most.

To send the file as an answer or by email, add the byte order mark in the expression: <span v-pre>`{{ toCSV(get('clients'), {bom: true}) }}`</span>.

## Dates, numbers and order

These functions take a language code, such as `fr`, `pt-BR` or `ja`:

| Expression | Result |
|---|---|
| `formatDate(now(), 'dddd D MMMM', 'fr')` | vendredi 25 décembre |
| `formatDate(now(), 'long', 'es')` | 25 de diciembre de 2026 |
| `formatDate(now(), 'short', 'de')` | 25.12.2026 |
| `date('25 décembre 2026', 'long', 'fr')` | The date, to calculate with |
| `formatNumber(2500000.5, 2, 'de')` | 2.500.000,50 |
| `formatMoney(1234.5, 'EUR', 'de')` | 1.234,50 € |
| `formatPercent(0.256, 1, 'fr')` | 25,6 % |
| `timeAgo(get('sent'), 'es')` | hace 3 horas |
| `formatDuration(duration('26h'), 'long', 'de')` | 1 Tag, 2 Stunden |
| `plural(3, {one: '# plik', few: '# pliki', many: '# plików', other: '# pliku'}, 'pl')` | 3 pliki |
| `sortText(get('clients'), {by: 'name', language: 'sv'})` | The rows in Swedish order |

kdeps knows about 80 languages. A region without its own rules takes those of the language: `fr-BE` is `fr`. Years are of the Gregorian calendar, and digits are `0` to `9`.

See [Money, units and durations](/workflow/amounts) for the functions that write amounts.

`text[0:100]`, `len()` and `indexOf()` count characters, so a cut never breaks a letter. See [Expression functions](/reference/expression-functions).

## Commands and Python

A Python program in a `python` or `exec` component reads and writes UTF-8, on Windows too (`PYTHONUTF8=1`). Set `PYTHONUTF8` in `env:` to change that. Output that is not UTF-8 is converted, as for files.

## Search

`embedding` search, `search_local` with `index: true`, the [knowledge vault](/workflow/agent-loop/knowledge) and [memory](/workflow/agent-loop/memory) find words in every script:

- Case and accents do not count: `zurich` finds `Zürich`.
- Japanese, Chinese and Thai have no spaces between words, so kdeps compares pairs of characters. The question `返品はできますか` finds a text about `返品`.
- Word endings count, except for English plurals and verb forms: in Russian, `товар` does not find `товара`. To find texts by meaning, use the [`vector_store`](/workflow/resources/vector-store) component with an embedding model for many languages.

## See also

- [Translate texts and files](/workflow/translations) - an app, a document or subtitles in another language
- [Make a report](/workflow/reports) - tables, dates and numbers
- [Expression helpers](/workflow/expression-helpers) - functions for text
- [`load_document`](/workflow/resources/loader) - read files for search
