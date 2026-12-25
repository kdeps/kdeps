# Work in any language

An agent can read, search and answer in any language. This page says what kdeps does by itself, and what you can set.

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

## Search

`embedding` search, `search_local` with `index: true`, the [knowledge vault](/workflow/agent-loop/knowledge) and [memory](/workflow/agent-loop/memory) find words in every script:

- Case and accents do not count: `zurich` finds `Zürich`.
- Japanese, Chinese and Thai have no spaces between words, so kdeps compares pairs of characters. The question `返品はできますか` finds a text about `返品`.
- Word endings count, except for English plurals and verb forms: in Russian, `товар` does not find `товара`. To find texts by meaning, use the [`vector_store`](/workflow/resources/vector-store) component with an embedding model for many languages.

## See also

- [Make a report](/workflow/reports) - tables, dates and numbers
- [Expression helpers](/workflow/expression-helpers) - functions for text
- [`load_document`](/workflow/resources/loader) - read files for search
