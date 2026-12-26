# PDF files

An agent can read the text, the tables and the filled-in forms of a PDF. You need no other program for this.

## Ask a model about a PDF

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
curl -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -F question="What is the total?" -F file=@invoice.pdf http://localhost:16395/ask
```

The full text goes to the model. For a long PDF, [use only the parts that you need](/workflow/resources/embedding).

## Read a PDF in a step

[`load_document`](/workflow/resources/loader) reads one file, or all files of a folder:

<div v-pre>

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    source: invoices/2027-014.pdf
    password: "{{ secret('invoice_password') }}"   # only for a file with a password
```

</div>

`fromJSON(output('load')).documents` is a list with an item for each page. Each item has `content`, and `metadata` with `page` and `total_pages`.

To work on one file from the command line, use `kdeps run --file invoice.pdf`. The text is in `input('fileContent')`.

## What the text looks like

| In the PDF | In the text |
|---|---|
| A table | Markdown, so each value stays in its row and its column |
| Two texts on one line, far from each other | A tab between them |
| A page with columns | One column after the other |
| A form that is filled in | A line for each field with a value, below the text of the page: `Full name: Ann Lee` |
| A box that is checked | `newsletter: yes` |
| A note or a text box | Its text, below the text of the page |
| Hebrew and Arabic | The order in which you read it |

This is a page of an invoice:

```text
Invoice 2027-014

| Item | Qty | Price |
|---|---|---|
| Bike | 1 | 499.00 |
| Helmet | 2 | 39.50 |
| Total |  | 578.00 |
```

A PDF does not say what is a table. kdeps finds one by the places of the texts. If the columns are very close to each other, the values of a row have a space between them.

## If it does not work

| Message | What to do |
|---|---|
| `it has a password` | Read the file with `load_document` and `password` |
| `the password is not correct` | Use the password that opens the file, or the one of its owner |
| `it has no text, so it is probably a scan` | Read it with [`ocr_pdf`](/reference/resources/ocr#scanned-pdf) |
| `its fonts do not say which letters they have` | Read it with `ocr_pdf`, which looks at the page |
| `the PDF is damaged` | Open the file in a PDF program and save it again |

## Read next

- [Excel, Word and PowerPoint files](/workflow/office-files) - the same for office files
- [Watch for changes](/workflow/watch) - start a run for each new file in a folder
- [`load_document` reference](/reference/resources/loader) - every input and option
