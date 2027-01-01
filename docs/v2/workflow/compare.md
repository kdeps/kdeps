# Compare two versions

A supplier sends a new price list. A lawyer sends the second draft of a contract. A settings file is not the one of last week. An agent that says what changed saves a person from reading both versions side by side. kdeps compares texts, tables, data and files. You need no Python and no other program for this.

| You want | Write |
|---|---|
| The lines that changed between two texts | `diff(old, new)` in a step. It gives the lines with `-` and `+` |
| The new text with the changed words marked, for a person | `diff(old, new, {format: 'markdown'})`, or `'html'` |
| To know if anything changed, and how much | `changes(old, new).same`, `.added`, `.removed`, `.changed` |
| The rows of a table that are new, gone or changed | [`changes(old, new, {key: 'id'})`](#tables-and-lists-of-records) |
| The fields of a record or a settings file that changed | [`changes(old, new)`](#records-and-settings) |
| What changed between two files: PDF, Word, Excel, CSV, JSON | The step [`compare_files`](#compare-two-files) |
| How much two texts are alike, such as two names | [`similarity(a, b)`](#how-much-two-texts-are-alike), from 0 to 1 |
| The entry of a list that is most like a name | [`closest(text, list, 'field')`](/workflow/match-lists#without-a-model) |
| A model that compares two files when a person asks | Nothing: a model in a [loop](/workflow/agent-loop/) has the tool `compare_files` |

## What changed between two texts

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
apiResponse:
  response:
    changed: "{{ !changes(get('old'), get('new')).same }}"
    diff: "{{ diff(get('old'), get('new')) }}"
```

</div>

With these two texts:

```text
Price: 10 euro                 Price: 12 euro
Delivery: 5 days               Delivery: 5 days
Colour: red                    Colour: red
                               Gift wrap: yes
```

`diff` gives the form that programmers know from `diff -u` and from Git. A line that starts with `-` is only in the old text, a line with `+` is only in the new text, and a line with a space is in both. The line with `@@` says where the block starts in each text.

```text
@@ -1,3 +1,4 @@
-Price: 10 euro
+Price: 12 euro
 Delivery: 5 days
 Colour: red
+Gift wrap: yes
```

Two texts that are the same give an empty text. A model reads this form well, so it is a good thing to put in a prompt: "Say in two sentences what changed" with the diff under it costs fewer tokens than both texts, and the model cannot miss a change.

### Show the changes to a person

The `format` setting marks the changes inside the new text:

<div v-pre>

```yaml
response: "{{ diff(get('old'), get('new'), {format: 'markdown'}) }}"
```

</div>

| `format` | A changed word looks like | Use it for |
|---|---|---|
| `unified` (default) | A `-` line and a `+` line | A prompt, a log, a programmer |
| `markdown` | `~~10~~**12**` | A chat, or the `content` of [`pdf_write`, `word_write` or `html_write`](/workflow/markdown-html) |
| `html` | `<del>10</del><ins>12</ins>` | A web page. The text is escaped, so it is safe to show. Put it in an element with `white-space: pre-wrap` to keep the lines |
| `inline` | `[-10-]{+12+}` | Plain text |

These three formats compare word by word. The other settings:

| Setting | What it does |
|---|---|
| `by` | The part that is compared: `line`, `word`, `sentence` or `char`. Default `line` for `unified` and `word` for the other formats. `word` and `sentence` do not see a text that was only wrapped again: a line end in another place is no change |
| `context` | For `unified`: the lines around each change. Default 3. `0` shows only the changed lines |
| `ignore_case` | `true` counts `Red` and `red` as the same |
| `ignore_space` | `true` counts texts as the same that differ only in spaces and tabs |

### Decide on the changes in a workflow

`changes(old, new)` gives the same comparison as a record, for a condition or a loop:

```json
{
  "kind": "text",
  "same": false,
  "added": 1,
  "removed": 0,
  "changed": 1,
  "similarity": 0.8317,
  "by": "line",
  "changes": [
    {"change": "changed", "old": "Price: 10 euro", "new": "Price: 12 euro", "old_line": 1, "new_line": 1},
    {"change": "added", "new": "Gift wrap: yes", "new_line": 4}
  ]
}
```

- `added`, `removed` and `changed` count lines. A removed line and an added line that are much alike are one `changed` line.
- `similarity` is the share of the text that both versions have, from 0 to 1.
- Lines that follow each other and were all added are one entry of `changes`, with the lines in `new`. The same holds for removed lines.
- `limit: 20` keeps the first 20 entries, and `more` then counts the ones that were left out.

So a step runs only when a page changed:

<div v-pre>

```yaml
# resources/notify.yaml
actionId: notify
validations:
  skip:
    - changes(get('lastText'), get('pageText')).same
chat:
  model:
    name: ministral3
  context:
    prompt: |
      The terms of our supplier changed. Say what changed, in two sentences.

      {{ diff(get('lastText'), get('pageText')) }}
```

</div>

See [Agents that watch for changes](/workflow/watch) for how a run keeps the text of the last run.

## Tables and lists of records

Two exports of a price list have the same rows in another order, with new rows and without old ones. Give `key`, the column that names a row, and `changes` compares each row with the row of the same key:

<div v-pre>

```yaml
# resources/prices.yaml
actionId: prices
apiResponse:
  response: "{{ changes(fromCSV(get('oldCSV')), fromCSV(get('newCSV')), {key: 'sku'}) }}"
```

</div>

```json
{
  "kind": "data",
  "same": false,
  "added": 1,
  "removed": 1,
  "changed": 1,
  "rows": {"added": 1, "removed": 1, "changed": 1, "same": 1},
  "changes": [
    {"change": "changed", "path": "[sku=C3].price", "key": "C3", "field": "price", "old": 120, "new": 125},
    {"change": "added", "path": "[sku=D4]", "key": "D4", "new": {"sku": "D4", "name": "Shelf", "price": 60}},
    {"change": "removed", "path": "[sku=B2]", "key": "B2", "old": {"sku": "B2", "name": "Chair", "price": 45}}
  ]
}
```

- `rows` counts the rows: new, gone, with a change, and the same.
- A changed row has an entry for each field that changed, with `key` (the row) and `field`.
- `ignore: ['updated_at']` leaves columns out that change every time.
- Two rows with the same key are an error that names the key, and so is a row without the key.
- Without `key`, the rows are compared in the order of the lists. A row that moved is then a removed row and an added row.

The rows of [`sheet_read`](/workflow/office-files), of a [SQL step](/workflow/resources/sql) and of an API work the same way: `changes` takes any two lists.

`filter` picks one kind of change. A line with `{key: ...}` or a `#` in it needs quotes around it in YAML:

<div v-pre>

```yaml
before:
  - "set('diff', changes(get('oldRows'), get('newRows'), {key: 'sku'}))"
  - "set('newProducts', filter(get('diff').changes, #.change == 'added'))"
```

</div>

## Records and settings

Two records are compared field by field, at any depth:

<div v-pre>

```yaml
response: "{{ diff(fromJSON(get('oldSettings')), fromJSON(get('newSettings'))) }}"
```

</div>

```text
- db.pool: 5
+ debug: true
~ port: was 8080, now 9090
~ tags[1]: was "b", now "c"
```

`diff` of two records or lists gives one line for each change: `+` for a new field, `-` for a field that is gone and `~` for a value that changed. `changes` gives the same as a list with `path`, `old` and `new`. A `path` is the one that [`safe(value, path)`](/reference/expression-functions#safe-obj-path) and [`data_read`](/workflow/data-files) take.

The numbers `1` and `1.0` are the same. The text `"1"` and the number `1` are not. The order of the fields of a record does not count. `fromYAML`, `fromTOML` and `fromXML` read [other formats](/workflow/data-files), so a YAML file can be compared with a JSON file.

## Compare two files

The step `compare_files` reads two files and says what changed.

<div v-pre>

```yaml
# resources/contract.yaml
actionId: contract
component:
  name: compare_files
  with:
    old_path: contracts/draft-1.pdf
    new_path: contracts/draft-2.docx
    by: word
```

</div>

| The files are | It compares |
|---|---|
| PDF, Word, PowerPoint, OpenDocument, web page, email | The text of the documents, as [`load_document`](/reference/resources/loader) reads it. Empty lines do not count |
| Text, Markdown, code | The lines as they are |
| `.csv`, `.tsv`, `.xlsx` | The rows. Give `key` |
| `.json`, `.jsonl`, `.yaml`, `.toml`, `.xml` | The fields |

`get('contract')` has the same fields as `changes()`: `kind`, `same`, `added`, `removed`, `changed` and `changes`. For text it also has `diff`, the text that `diff()` gives, in the `format` you ask for. The two files can have different formats: a PDF against a Word file, a CSV file against an Excel file, a JSON file against a YAML file.

| Setting | What it does |
|---|---|
| `old_path`, `new_path` | The file before and the file after |
| `by`, `format`, `context`, `ignore_case`, `ignore_space` | As for [`diff()`](#show-the-changes-to-a-person) |
| `key`, `ignore` | As for [`changes()` of a table](#tables-and-lists-of-records) |
| `as` | `text` compares the lines of a data file as they are written. `data` is the default for a table or a data file |
| `sheet` | The sheet of an Excel file. Default: the first sheet |
| `limit` | The most entries in `changes`. Default 100 |
| `password` | The password of a PDF that has one |

- Use `by: word` for a PDF against a Word file. The lines of a PDF end where the page is full, so line by line every paragraph looks changed.
- The cells of a CSV file are texts, and the cells of an Excel file can be numbers. A CSV file against an Excel file then shows `"10"` against `10` as a change. Compare two files of the same format when you can.
- Two files that are the same byte for byte give `same: true` at once, whatever their format. `notes` says when the bytes differ and the text or the data is the same.
- `compare_files` reads the files and changes nothing.

A page that shows a contract with its changes takes two steps:

<div v-pre>

```yaml
# resources/redline.yaml
actionId: redline
flow:
  requires: [contract]
component:
  name: html_write
  with:
    file_path: out/changes.html
    title: What changed in draft 2
    content: "{{ get('contract').diff }}"
```

</div>

Here the `contract` step has `format: markdown`, so the removed words are struck out and the new words are bold.

### A model that compares files

A model in a [loop](/workflow/agent-loop/) has the tool `compare_files` by itself. When a person asks "what changed between these two price lists?", the model calls it with both paths and gets the changes back. Without the tool, a model reads both files and looks for the changes by itself, which costs many tokens, and it misses changes in a long file.

## How much two texts are alike

`similarity(a, b)` gives a number from 0 (nothing in common) to 1 (the same):

<div v-pre>

```yaml
validations:
  check:
    - "similarity(get('name'), get('nameOnCard'), {ignore_case: true}) > 0.8"
  error:
    code: 400
    message: The name is not the name on the card
```

</div>

| Call | Gives |
|---|---|
| `similarity('kitten', 'sitting')` | `0.6154` |
| `similarity('Jon Smith', 'John Smith')` | `0.9474` |
| `similarity('Jon Smith', 'jon smith')` | `0.7778` |
| `similarity('Jon Smith', 'jon smith', {ignore_case: true})` | `1` |

It counts the letters that both texts have in the same order. Texts of more than 2000 letters are compared by their words. It says nothing about the meaning: `car` and `automobile` give 0.15. For texts that mean the same, use [embeddings](/workflow/resources/embedding).

## What it does not do

- It does not compare pictures, and it does not see a change of a font, a colour or a page layout.
- A paragraph that moved to another place is a removed paragraph and an added paragraph.
- It does not read the tracked changes of a Word file: it compares the text that the file shows.
- It does not merge two versions, and it does not apply a diff to a file.
- Each of the two texts can have a few hundred thousand lines. Two texts that have nearly nothing in common are compared roughly.
