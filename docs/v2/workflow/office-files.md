# Excel, Word and PowerPoint files

An agent can read the files of Excel, Word, PowerPoint and LibreOffice. You need no other program for this.

| File | What a step or a model gets |
|---|---|
| Excel (`.xlsx`, `.xlsm`), LibreOffice (`.ods`) | The rows of each sheet |
| Word (`.docx`), LibreOffice (`.odt`) | The text as Markdown, with headings, lists and tables |
| PowerPoint (`.pptx`), LibreOffice (`.odp`) | The text of each slide as Markdown, with the notes |
| PDF | The text of each page |

## Ask a model about a document

Give the file to a chat in `files:`. This agent answers a question about a file that somebody uploads.

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
chat:
  context:
    prompt: "{{ get('question') }}"
    files:
      - "{{ get('file', 'filepath') }}"
```

</div>

```bash
curl -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -F question="When does the contract end?" -F file=@contract.docx http://localhost:16395/ask
```

The full text goes to the model. For a long document, [use only the parts that you need](/workflow/resources/embedding).

## Count and group the rows of a sheet

`kdeps run --file orders.xlsx` gives the first sheet as CSV in `input('fileContent')`, so [`fromCSV()`](/reference/expression-functions#fromcsv-text-options) reads it:

```yaml
# in a step
before:
  - set('orders', fromCSV(input('fileContent')))
```

If the file has more sheets, kdeps prints their names. [Make a report](/workflow/reports) shows what you can do with the rows.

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

`fromJSON(output('load')).documents` is a list. Each item has `content` and `metadata`. An Excel file gives one item for each row, with `sheet` and `row` in its `metadata`. A presentation gives one item for each slide.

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

- [Make a report](/workflow/reports) - group rows, and make a table or a CSV download
- [Watch for changes](/workflow/watch) - start a run for each new file in a folder
- [`load_document` reference](/reference/resources/loader) - every input and option
