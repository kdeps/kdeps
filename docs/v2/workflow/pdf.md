# PDF files

An agent can read the text, the tables and the filled-in forms of a PDF, fill in a form, make new PDF files, and join, split or protect them. You need no other program for this.

## Ask a model about a PDF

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
curl -H "Authorization: Bearer $(kdeps config --token)" -F question="What is the total?" -F file=@invoice.pdf http://localhost:16395/ask
```

```powershell [Windows (PowerShell)]
curl.exe -H "Authorization: Bearer $(kdeps config --token)" -F question="What is the total?" -F file=@invoice.pdf http://localhost:16395/ask
```

:::

To take the number, the date and the rows out of invoices and forms, see [Take data out of documents](/workflow/extract-data).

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

`fromJSON(get('load')).documents` is a list with an item for each page. Each item has `content`, and `metadata` with `page` and `total_pages`.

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
  model:
    name: ministral3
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
- A picture is a file: `![Sales](charts/sales.png)`. It can be PNG, JPEG, GIF or WebP. kdeps looks for the file in the folder of the project and next to the PDF, so `![Sales](sales.png)` works for `out/report.pdf` and `out/sales.png`. A picture on the internet is not loaded. To draw a chart, see [Charts and graphs](/workflow/charts).
- A column with only numbers is on the right. A table that is longer than a page has the names of its columns on each page.
- Headings become bookmarks, so a reader can go to a chapter.
- Latin, Greek and Cyrillic letters are always there. For other letters, such as Chinese or Japanese, kdeps uses a font of the computer. In a container, add one or set `font`.
- Arabic, Hebrew and Indic scripts are not possible. Make a [Word file](/workflow/office-files#make-a-word-file) for these.

To send the PDF by email, give its path to [`email_send`](/reference/resources/email) in `attachments`.

## Fill in a form

Many PDF forms have fields that a person can type in. [`pdf_form_read`](/reference/api) lists them:

```yaml
# resources/fields.yaml
actionId: fields
component:
  name: pdf_form_read
  with:
    file_path: forms/claim.pdf
```

`get('fields').fields` is a list like this:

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

## Join, split, turn and protect

[`pdf_pages`](/reference/api) makes a new PDF from pages of other files. This step joins a letter, two pages of the terms and a photo of a receipt, and gives the result a password:

```yaml
# resources/bundle.yaml
actionId: bundle
component:
  name: pdf_pages
  with:
    file_path: out/offer.pdf
    sources:
      - letter.pdf
      - file: terms.pdf
        pages: "1-2"
      - receipt.jpg
    footer: "Page {page} of {pages}"
    new_password: "{{ secret('offer_password') }}"
```

Each item of `sources` is a path, or an object with these keys:

| Key | Effect |
|---|---|
| `file` | A PDF or a picture (PNG, JPEG, GIF or WebP). A picture becomes a page |
| `pages` | `1-3,7` for some pages, `5-last` for the rest, `3-1` for the other order. Without it, all pages |
| `rotate` | `90`, `180` or `270` turns the pages to the right |
| `password` | The password of this file |

| Input | Effect |
|---|---|
| `stamp` | Large gray letters over each page, such as `DRAFT`. It is not a part of the text that `load_document` reads |
| `footer` | A line at the bottom of each page. `{page}` and `{pages}` become numbers |
| `new_password` | A person needs it to open the new PDF (AES-256) |
| `split_every` | Makes more files. With `1` and `file_path: out/page.pdf` you get `out/page-1.pdf`, `out/page-2.pdf` and so on, and `get('bundle').files` has their paths |
| `password` | The password of all sources that have one |

- `file_path` can be one of the sources. Then the file is replaced. This turns the second page of a scan: `sources: [{file: scan.pdf, pages: 1}, {file: scan.pdf, pages: 2, rotate: 90}, {file: scan.pdf, pages: 3-last}]`.
- To take a password away, give `password` and no `new_password`. The result has a note that says so.
- The fields of a form stay fields. If two files have a field with the same name, the second one becomes `name_2`.
- The new PDF has a bookmark for each file. If you use all pages of one file in their order, its own bookmarks stay.
- A photo of a phone is turned the right way.

## If it does not work

| Message | What to do |
|---|---|
| `it has a password` | Read the file with `load_document` and `password` |
| `the password is not correct` | Use the password that opens the file, or the one of its owner |
| `it has no text, so it is probably a scan` | Read it with [`ocr_pdf`](/reference/resources/ocr#scanned-pdf) |
| `its fonts do not say which letters they have` | Read it with `ocr_pdf`, which looks at the page |
| `no font on this computer has the letters` | Give `pdf_write` a TrueType font that has them, in `font` |
| `its owner does not allow this change` | Give the password of the owner in `password` |
| `the PDF has no form with fields` | It is a form for a pen. Make a new PDF with `pdf_write` |
| `the PDF has an XFA form` | Ask for a normal PDF form, or print this one to PDF in Adobe Reader |
| `the PDF is damaged` | Open the file in a PDF program and save it again |

## Read next

- [Excel, Word and PowerPoint files](/workflow/office-files) - the same for office files
- [Compare two versions](/workflow/compare) - what changed between two drafts of a PDF
- [Watch for changes](/workflow/watch) - start a run for each new file in a folder
- [`load_document` reference](/reference/resources/loader) - every input and option
