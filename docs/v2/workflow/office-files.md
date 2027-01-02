# Excel, Word and PowerPoint files

An agent can read the files of Excel, Word, PowerPoint and LibreOffice, make and change Excel files, and make Word files. You need no other program for this.

| File | What a step or a model gets |
|---|---|
| Excel (`.xlsx`, `.xlsm`), LibreOffice (`.ods`) | The rows of each sheet |
| Word (`.docx`), LibreOffice (`.odt`) | The text as Markdown, with headings, lists and tables |
| PowerPoint (`.pptx`), LibreOffice (`.odp`) | The text of each slide as Markdown, with the notes |
| PDF | The text and the tables of each page. See [PDF files](/workflow/pdf) |

## Ask a model about a document

Give the file to a chat in `files:`. This agent answers a question about a file that somebody uploads.

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ get('question') }}"
    files:
      - "{{ get('file', 'filepath') }}"
```

</div>

::: code-group

```bash [macOS or Linux]
curl -H "Authorization: Bearer $(kdeps config --token)" -F question="When does the contract end?" -F file=@contract.docx http://localhost:16395/ask
```

```powershell [Windows (PowerShell)]
curl.exe -H "Authorization: Bearer $(kdeps config --token)" -F question="When does the contract end?" -F file=@contract.docx http://localhost:16395/ask
```

:::

The full text goes to the model. For a long document, [use only the parts that you need](/workflow/resources/embedding).

## Count and group the rows of a sheet

`kdeps run --file orders.xlsx` gives the first sheet as CSV in `input('fileContent')`, so [`fromCSV()`](/reference/expression-functions#fromcsv-text-options) reads it:

```yaml
# in a step
before:
  - set('orders', fromCSV(input('fileContent')))
```

If the file has more sheets, kdeps prints their names. [Make a report](/workflow/reports) shows what you can do with the rows.

## Read the rows of any sheet

`sheet_read` gives each row as an object. It reads a CSV file (`.csv`, `.tsv`) too:

<div v-pre>

```yaml
# resources/orders.yaml
actionId: orders
component:
  name: sheet_read
  with:
    file_path: data/orders.xlsx
    sheet: Orders                      # without it, the first sheet
    columns: [customer, total, date]   # without it, all columns
```

</div>

`get('orders').rows` is the list, such as `[{"customer": "Ann", "total": 1250.5, "date": "2026-12-01"}]`. `columns`, `sheets` and `total` are there too. If the names of the columns are not in the first row, set `headerRow: 3`.

## Make an Excel file

`sheet_write` makes the file, with a bold first row that stays in view:

<div v-pre>

```yaml
# resources/report.yaml
actionId: report
flow:
  requires: [orders]
component:
  name: sheet_write
  with:
    file_path: data/report.xlsx
    columns: [customer, total]
    rows: "{{ filter(get('orders').rows, .total > 1000) }}"
```

</div>

A text such as `2026-12-26` becomes a date. To let the user download the file, answer with [`apiResponse: file:`](/reference/resources/api-response). To send it, use `attachments:` of [`email_send`](/workflow/resources/email).

## Change an Excel file

The other sheets, the styles and the charts of the file stay.

| To do this | Write |
|---|---|
| Replace all rows of a sheet | `rows` |
| Add rows at the end | `rows` and `append: true` |
| Change the row of invoice 12, or add it | `rows: [{invoice: 12, paid: true}]` and `key: invoice` |
| Fill in single cells | `cells: {B2: Ann, B3: 4}` |
| Use another sheet, or add one | `sheet: Totals` |
| Write a formula | `{formula: "SUM(B2:B9)"}` as the value |

- Text that starts with `=` stays text, so input from a visitor cannot become a formula.
- kdeps does not calculate formulas. Excel does that when it opens the file. Until then, a program reads the old result.
- A new row does not get the formulas of the rows above it.
- Runs that write to the same file at the same time wait for each other.

## Make a Word file

`word_write` makes a `.docx` file from Markdown, such as the answer of a model:

<div v-pre>

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [answer]         # the step that writes the text
component:
  name: word_write
  with:
    file_path: data/report.docx
    content: "{{ get('answer') }}"
```

</div>

Headings, lists, tables, links, quotes and code get the styles of Word, so the user can change the look for the whole document. A picture is a PNG, JPEG or GIF file, such as `![Sales](out/sales.png)` for a chart of [`chart_write`](/workflow/charts). kdeps looks for the file in the folder of the project and next to the document. A picture that is wider than the page gets the width of the text. A picture on the internet is not loaded, and a WebP picture cannot go in: the document has their text, and `notes` in the result says why.

## Fill in a Word template

Make a document in Word, such as a letter or an invoice, with your own logo and fonts. Write a name in double braces where a value must come:

<div v-pre>

| In the document | Gets |
|---|---|
| `{{date}}` | The value `date` |
| `{{client.name}}` | The value `name` in `client` |
| `{{items.name}}` in a table row | A row for each item of the list `items` |

```yaml
# resources/invoice.yaml
actionId: invoice
component:
  name: word_write
  with:
    template: templates/invoice.docx
    file_path: data/invoice-12.docx
    values:
      date: "{{ formatDate(now(), 'D MMMM YYYY') }}"
      client: {name: Ann, city: Delft}
      items:
        - {name: Bike, price: 100}
        - {name: Lock, price: 20}
```

</div>

The value gets the font of its place. Places in the header and the footer work too. The template stays as it is.

To fill a template for each person in a list, see [Letters and emails to a list](/workflow/letters). If a place has no value, the step stops and names the place, so you do not send a letter with an empty name. To leave a place empty, give it the value `""`. `get('invoice').unused` lists the values that have no place in the document.

## Change the texts of a file

`office_texts` gives the texts of a Word, PowerPoint or Excel file as a list, and makes a copy with other texts in the same places. The look stays. [Translate texts and files](/workflow/translations#word-powerpoint-and-excel) uses it to translate a contract.

## Let a chat work on your files

Give a chat with a `loop:` the tools:

<div v-pre>

```yaml
# resources/assistant.yaml
actionId: assistant
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ get('message') }}"
    scenario:
      - role: system
        prompt: The invoices are in data/invoices.xlsx.
  loop:
    tools: [sheet_read, sheet_write, word_write]
```

</div>

`sheet_read` only reads. `sheet_write` and `word_write` need the [permission mode](/reference/agent-loop/tools) `workspace-write`, as `write_file` does.

## Read a file in a step

[`load_document`](/workflow/resources/loader) reads one file, or all files of a folder:

<div v-pre>

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    source: contracts/2026.docx
```

</div>

`fromJSON(get('load')).documents` is a list. Each item has `content` and `metadata`. An Excel file gives one item for each row, with `sheet` and `row` in its `metadata`. A presentation gives one item for each slide.

## How values look

| In Excel | In kdeps |
|---|---|
| A date, in any format | `2026-12-26` |
| A date and a time | `2026-12-26T10:30:00` |
| `25%` | `0.25` |
| A formula | Its last result |

## If it does not work

| Message | What to do |
|---|---|
| `this is an old Office file (.xls, .doc, .ppt) or it has a password` | Open the file and save it as `.xlsx`, `.docx` or `.pptx`, without a password |
| `3 formulas have no result yet` | A program made the file. Open it in Excel and save it, then the formulas have results |
| `it has no text, so it is probably a scan` | Read the PDF with [`ocr_pdf`](/reference/resources/ocr#scanned-pdf) |

## Read next

- [Google Sheets](/workflow/google-sheets) - the same for a sheet on the web
- [Make a report](/workflow/reports) - group rows, and make a table or a CSV download
- [Tool reference](/reference/agent-loop/tool-reference) - the tools of a chat
- [Compare two versions](/workflow/compare) - what changed between two Word files or two Excel files
- [Watch for changes](/workflow/watch) - start a run for each new file in a folder
- [`load_document` reference](/reference/resources/loader) - every input and option
