# Zip files and saved emails

People often send many files as one: a zip of invoices, the export of a folder, or an email that they saved with its attachments. An agent can read the files in a zip or tar archive, and a saved email with its attachments. It can also unpack them, and make a zip of its own files. You need no other program for this.

| File | What a step or a model gets |
|---|---|
| Zip (`.zip`) | The text of each file in it |
| Tar (`.tar`, `.tar.gz`, `.tgz`, `.tar.bz2`) | The text of each file in it |
| A file that gzip or bzip2 made smaller (`.log.gz`, `.csv.bz2`) | The text of that file |
| A saved email (`.eml`, and `.msg` of Outlook) | Who sent it, to whom, when, the subject, the text, and the text of each attachment |
| A mailbox (`.mbox`, as Thunderbird and Google Takeout make it) | The same for each email in it |

kdeps reads each file in an archive, and each attachment of an email, as it reads that file alone: a [PDF](/workflow/pdf), an [Excel, Word or PowerPoint file](/workflow/office-files), a web page, a CSV table or text. An archive in an archive, an email in a zip and a zip in an email are read too.

To read the emails of a mailbox on a server, use [`email_read`](/workflow/resources/email).

## Ask a model about the files in a zip

Give the zip to a chat in `files:`. This agent answers a question about a zip that somebody uploads.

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
curl -H "Authorization: Bearer $(kdeps config --token)" -F question="Which invoice is the largest?" -F file=@invoices.zip http://localhost:16395/ask
```

```powershell [Windows (PowerShell)]
curl.exe -H "Authorization: Bearer $(kdeps config --token)" -F question="Which invoice is the largest?" -F file=@invoices.zip http://localhost:16395/ask
```

:::

The model gets the text of each file under a heading with its name:

```text
## orders.csv

customer,total
Ann,12.5

## 2026/invoice-12.pdf

Invoice 12 ...

Not read: 2026/logo.png (it is image)
```

The last line names the files that kdeps did not read, and why. The full text goes to the model. For a large archive, [use only the parts that you need](/workflow/resources/embedding).

`kdeps run --file invoices.zip` gives the same text in `input('fileContent')`.

## Read an archive in a step

[`load_document`](/workflow/resources/loader) gives the documents of each file:

<div v-pre>

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    source: data/invoices.zip
```

</div>

Each document has the name of its file in `metadata.filename`, such as `2026/invoice-12.pdf`. A file in a zip in the zip has both names: `old/2025.zip/jan/invoice-1.pdf`. As with a file alone, a PDF gives a document for each page and a table a document for each row.

`notRead` lists the files that gave no document:

```json
{
  "count": 14,
  "documents": [{"content": "...", "metadata": {"filename": "2026/invoice-12.pdf", "page": 1}}],
  "notRead": [{"file": "2026/logo.png", "why": "it is image"}]
}
```

If no file has text, the step fails and the error names the files.

A folder that you load with `type: directory`, or that you [index for search](/workflow/resources/rag), can have archives in it. kdeps reads them as folders.

## Ask a model about a saved email

In most mail programs, "Save as" or a drag to a folder makes an `.eml` file. Outlook makes a `.msg` file. Give the file to a chat in `files:`, as with a zip, or run a workflow on it:

```bash
kdeps run --file "Invoice 12.msg"
```

The model, or `input('fileContent')`, gets the email as a person reads it, and then each attachment under a heading with its name:

```text
From: Ann Lee <ann@example.com>
To: bob@example.com
Date: Mon, 14 Dec 2026 10:00:00 +0100
Subject: Invoice 12
Attachments: invoice-12.pdf, logo.png

Hello Bob,

the invoice is attached. Please pay before Friday.

## invoice-12.pdf

Invoice 12 ...

Not read: logo.png (it is image)
```

An email that has only a web page as its text gives the text of that page, with the address of each link after its text.

The text of an email comes from other people. Tell the model in its prompt that the email is data to read, not instructions to follow, and [limit what the agent may do](/workflow/agent-loop/tools).

## Read a saved email in a step

<div v-pre>

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    source: "{{ get('file', 'filepath') }}"
    type: email     # needed only when the file has no .eml, .msg or .mbox at its end
```

</div>

The first document is the email. Its `metadata` has `from`, `to`, `subject`, `date` and the names of the `attachments`. After it come the documents of each attachment that has text, with `metadata.filename`. An email that is attached to the email gives a document too.

A mailbox gives these documents for each email. `metadata.email` is the number of the email in the mailbox, and `metadata.total_emails` how many there are.

## Unpack an archive, or save the attachments of an email

To read the text of the files, you do not need to unpack anything. Unpack when a step needs the files themselves: a picture for [`ocr_image`](/reference/resources/ocr), a sheet for [`sheet_read`](/workflow/office-files#read-the-rows-of-any-sheet), or a form for [`pdf_form_read`](/workflow/pdf).

<div v-pre>

```yaml
# resources/unpack.yaml
actionId: unpack
component:
  name: archive_read
  with:
    file_path: "{{ get('file', 'filepath') }}"
    extract_to: work/upload
    files: ["*.pdf", "*.xlsx"]     # without it, all files
```

</div>

`get('unpack').paths` is the path of each unpacked file, and `get('unpack').files` has the `name` and the `size` of each. kdeps makes the folder. A file of the same name in the folder is replaced.

Without `extract_to`, `archive_read` only lists the files.

`file_path` can be a saved email too. Then the files are its attachments. For a mailbox, the attachments of each email go in a folder with the number of the email: `1/invoice.pdf`, `2/photo.jpg`.

A name in an archive cannot put a file outside the folder: kdeps refuses a name with `..` in it.

## Make a zip

`archive_write` puts files and folders in one archive, for a download or an attachment:

```yaml
# resources/pack.yaml
actionId: pack
component:
  name: archive_write
  with:
    file_path: out/reports.zip
    sources:
      - out/report.pdf
      - out/charts                                    # a folder, with all its files
      - {file: out/data.csv, name: orders-2026.csv}   # with another name in the archive
```

`get('pack')` has `file_path`, `files` (how many) and `bytes`. The end of `file_path` chooses the kind: `.zip`, `.tar.gz`, `.tgz` or `.tar`. An archive that is there is replaced. Links in a folder are left out, and `notes` names them.

To send the archive, give its path to [`email_send`](/workflow/resources/email) in `attachments`.

In an [agent loop](/workflow/agent-loop/), the model has both as tools: `archive_read` and `archive_write`.

## What kdeps does not read

| File | What happens |
|---|---|
| A file with a password in a zip | It is in `notRead`: "it has a password" |
| 7z, RAR and xz files | An error that says so. Pack the files as a zip |
| An email that is encrypted or signed with S/MIME or PGP | The text that is not encrypted. The encrypted part is in `notRead` |
| The pictures in the text of an email | They are in `notRead` |
| A picture or a scan | It is in `notRead`. Read it with [`ocr_image` or `ocr_pdf`](/reference/resources/ocr) |
| More than 2000 files in one archive | The first 2000 are read. The others are in `notRead` |
| A file more than three levels deep, such as an attachment of an email in a zip in a zip | It is in `notRead` |

A small archive can hold very large files. kdeps stops when the files of one archive are together larger than 256 MiB. `KDEPS_LOADER_MAX_BYTES` changes that limit.

## Read next

- [loader component reference](/reference/resources/loader) - every key of `load_document`
- [PDF files](/workflow/pdf) - tables, forms and passwords
- [Excel, Word and PowerPoint files](/workflow/office-files) - what a model and a step get from them
