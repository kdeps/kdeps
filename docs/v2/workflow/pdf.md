# PDF files

An agent can read the text, the tables and the filled-in forms of a PDF, fill in a form, and make new PDF files. You need no other program for this.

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

## Make a PDF

[`pdf_write`](/reference/api) makes a PDF from Markdown: a report, a letter or an invoice. This agent asks a model for a text and puts it on paper:

<div v-pre>

```yaml
# resources/text.yaml
actionId: text
chat:
  context:
    prompt: "Write a report of one page about {{ get('topic') }}. Use Markdown with a title, short paragraphs and a table."
```

```yaml
# resources/report.yaml
actionId: report
flow:
  requires: [text]
component:
  name: pdf_write
  with:
    file_path: report.pdf
    content: "{{ get('text') }}"
    logo: images/logo.png                    # optional
    footer: "Page {page} of {pages}"         # optional
```

</div>

`get('report')` has `file_path` and `pages`. If something of the text could not be put in the PDF, `notes` says what.

| Input | Effect |
|---|---|
| `content` | Markdown: headings, lists, tables, links, bold, code, quotes and pictures |
| `header`, `footer` | A line on each page. `{page}` and `{pages}` become numbers |
| `logo` | A picture above the first page |
| `paper` | `A3`, `A4`, `A5`, `Letter` or `Legal`. Without it, `A4` |
| `landscape` | `true` for pages that are wider than high |
| `size` | The size of the text in points. Without it, `11` |
| `font` | A TrueType font (`.ttf`), such as the one of your company |

- The line `<!-- page break -->` starts a new page.
- A picture is a file: `![Sales](charts/sales.png)`. It can be PNG, JPEG, GIF or WebP. A picture on the internet is not loaded.
- A column with only numbers is on the right. A table that is longer than a page has the names of its columns on each page.
- Headings become bookmarks, so a reader can go to a chapter.
- Latin, Greek and Cyrillic letters are always there. For other letters, such as Chinese or Japanese, kdeps uses a font of the computer. In a container, add one or set `font`.
- Arabic, Hebrew and Indic scripts are not possible. Make a [Word file](/workflow/office-files#make-a-word-file) for these.

To send the PDF by email, give its path to [`email_send`](/reference/resources/email) in `attachments`.

## Fill in a form

Many PDF forms have fields that a person can type in. [`pdf_form_read`](/reference/api) lists them:

```bash
kdeps chat "Which fields does forms/claim.pdf have? Use pdf_form_read."
```

In a workflow, `get('fields').fields` is a list like this:

```json
[
  {"name": "applicant.name", "label": "Full name", "type": "text", "page": 1, "value": "", "required": true},
  {"name": "country", "type": "choice", "page": 1, "value": "", "options": ["Netherlands", "Belgium"]},
  {"name": "newsletter", "type": "checkbox", "page": 1, "value": false}
]
```

`pdf_form_fill` puts the values in a copy of the form:

<div v-pre>

```yaml
# resources/claim.yaml
actionId: claim
component:
  name: pdf_form_fill
  with:
    template: forms/claim.pdf
    file_path: "claims/{{ get('id') }}.pdf"
    values:
      applicant:
        name: "{{ get('name') }}"
      country: Netherlands
      newsletter: true
```

</div>

- Name a field by its name or its label. If the form has long names such as `form1[0].page1[0].City[0]`, `City` is enough when no other field has it.
- For a box, give `true` or `false`. For a list where more than one option is possible, give a list.
- An unknown field, an option that the form does not have and a text that is too long stop the step. Then there is no file with only a part of the values.
- `get('claim').empty` has the required fields that are still empty. `notes` says when a text does not fit in its box.
- With `flatten: true` the values become a part of the page. Nobody can change them, and each program shows them in the same way.
- kdeps does not calculate fields that the form itself calculates, such as a total. Give these values too.
- kdeps cannot sign a PDF. A signature that is already in the form is no longer valid after a change.

## If it does not work

| Message | What to do |
|---|---|
| `it has a password` | Read the file with `load_document` and `password` |
| `the password is not correct` | Use the password that opens the file, or the one of its owner |
| `it has no text, so it is probably a scan` | Read it with [`ocr_pdf`](/reference/resources/ocr#scanned-pdf) |
| `its fonts do not say which letters they have` | Read it with `ocr_pdf`, which looks at the page |
| `no font on this computer has the letters` | Give `pdf_write` a TrueType font that has them, in `font` |
| `the PDF has no form with fields` | It is a form for a pen. Make a new PDF with `pdf_write` |
| `the PDF has an XFA form` | Ask for a normal PDF form, or print this one to PDF in Adobe Reader |
| `the PDF is damaged` | Open the file in a PDF program and save it again |

## Read next

- [Excel, Word and PowerPoint files](/workflow/office-files) - the same for office files
- [Watch for changes](/workflow/watch) - start a run for each new file in a folder
- [`load_document` reference](/reference/resources/loader) - every input and option
