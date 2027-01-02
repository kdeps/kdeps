# loader component reference

This page lists every field and option. The [overview](/workflow/resources/loader) shows what it does and a first example.


The `load_document` component reads a file, a directory or a web address into structured `Document` objects (plain text and metadata). It can also split them into chunks. It is the ingestion step of a RAG pipeline. First load the data. Then give the output to the `vector_store` or `embedding` component, which indexes it.

It is a kdeps component from the `components` asset set. Call it with a `component:` resource. You do not install it. It calls the `load_document` tool of the kdeps API. This tool runs the native loader executor. kdeps rejects a workflow that uses `loader:` directly, as primary or in a `before:`/`after:` step.

It runs as a workflow step. In a chat loop, the same job is the `load_document` tool.

```d2
direction: right
call: "component: load_document" {shape: oval}
api: "POST /tools/load_document/call"
pick: "type?" {shape: diamond}
text: "text / csv\nread file"
pdf: "pdf\nextract page text"
web: "html / markdown\nMarkdown, title, front matter"
dir: "directory / notion\nevery file, one Document each"
chunk: "chunkSize > 0?\nrecursive | token | markdown"
out: "documents + count" {shape: oval}
call -> api
api -> pick
pick -> text: "text | csv"
pick -> pdf: "pdf"
pick -> web: "html | markdown"
pick -> dir: "directory | notion"
text -> chunk
pdf -> chunk
web -> chunk
dir -> chunk
chunk -> out
```

## Basic usage

```yaml
# resources/load.yaml
actionId: load
name: Load Report
component:
  name: load_document       # from the components asset set; a components/load_document/ of your own wins
  with:
    type: pdf               # leave it out to use the file extension
    source: /data/quarterly-report.pdf
```

```yaml
# resources/loadAndChunk.yaml
actionId: loadAndChunk
name: Load and Chunk for RAG
component:
  name: load_document
  with:
    type: text
    source: /data/handbook.txt
    chunkSize: 500          # split into chunks of 500 characters
    chunkOverlap: 50        # 50 characters shared by consecutive chunks
    chunkSplitter: recursive  # recursive (default), token, or markdown
```

## Inputs

| Input | Type | Required | Description |
|---|---|---|---|
| `source` | string | yes | Path of a file or a directory, or a [web address](#a-web-address) that begins with `https://` |
| `type` | string | no | One of the [types](#loader-types). Omitted types follow the file extension, or for an address the type that the site names, and `text` is the type of any other file |
| `columns` | array | no | CSV and Excel - column filter; empty loads all columns. For a data file: the fields of a record |
| `records` | string | no | JSON, XML, YAML and TOML - where the records of the file are, such as `orders` or `Invoice.InvoiceLine`. One Document for each record |
| `sections` | boolean | no | Markdown and HTML, also in a folder - `true` gives one Document for each heading, with the text below it. Subtitles - one Document for each minute |
| `password` | string | no | PDF only - decryption password for encrypted PDFs |
| `chunkSize` | number | no | When > 0, splits each loaded document into chunks of this size |
| `chunkOverlap` | number | no | Characters of overlap between consecutive chunks |
| `chunkSplitter` | string | no | Splitting strategy: `recursive` (default), `token`, or `markdown` |

## Loader types

| `type` | Reads |
|---|---|
| `text` | Plain text file, in [any encoding](/workflow/languages#files-that-are-not-utf-8) |
| `pdf` | PDF file. One Document per page, with its tables as Markdown and the values of its form fields. See [PDF files](/workflow/pdf). If no page has text (a scan), the step fails: use [`ocr_pdf`](/reference/resources/ocr#scanned-pdf) |
| `html` | A saved web page (`.html`, `.htm`). One Document in Markdown, with its headings, lists, tables, links and code, and without scripts, styles and forms. `metadata.title` has the title of the page. See [Markdown and web pages](/workflow/markdown-html#markdown-and-html-files-for-a-search) |
| `markdown` | A Markdown file (`.md`, `.markdown`, `.mdx`). One Document with the Markdown. The values of its front matter are in `metadata`, and not in the text; `metadata.title` has its title. With `sections: true`, one Document for each heading, with `heading`, `level` and `headings` (the headings above it, as `Install > On Windows`) in `metadata` |
| `docx`, `odt` | Word or OpenDocument text. One Document in Markdown, with headings, lists, tables and footnotes |
| `xlsx`, `ods` | Excel or OpenDocument spreadsheet. One Document per row of each sheet, as `name: value` lines. The first row with a value has the names. `metadata` has `sheet` and `row` |
| `pptx`, `odp` | PowerPoint or OpenDocument presentation. One Document per slide, with its notes. `metadata` has `slide` and `total_slides` |
| `epub`, `rtf`, `pandoc` | A book, an RTF file, or any other format of [pandoc](https://pandoc.org), which [you install](/workflow/programs#pandoc). On a Mac, `rtf` needs nothing |
| `csv` | CSV file, one Document per row (or per `columns` filter). The cells can have `,`, `;`, a tab or `\|` between them |
| `jsonl` | A file in JSON lines (`.jsonl`, `.ndjson`). One Document per line, as `name: value` lines, with `metadata.row` |
| `json`, `xml`, `yaml`, `toml` | A data file, with `records`: one Document per record, as `name: value` lines, with `metadata.row`. Without `records` such a file is `text`: one Document of the file as it is. See [data files](/workflow/data-files#a-document-for-each-record) |
| `archive` | A zip or tar archive (`.zip`, `.tar`, `.tar.gz`, `.tgz`, `.tar.bz2`), or one file that gzip or bzip2 made smaller. Each file in it is read by its own type, and `metadata.filename` has its name in the archive. `notRead` in the output lists the files that gave no Document. See [Zip files and saved emails](/workflow/zip-and-email) |
| `email` | A saved email (`.eml`, Outlook `.msg`) or a mailbox (`.mbox`). One Document for each email, with who sent it, to whom, when, the subject and the text, and `from`, `to`, `subject`, `date` and `attachments` in `metadata`. Then the Documents of each attachment, with `metadata.filename`. See [Zip files and saved emails](/workflow/zip-and-email#read-a-saved-email-in-a-step) |
| `subtitles` | A subtitle file or the transcript of a meeting (`.srt`, `.vtt`). One Document with what was said, without the numbers and the times, and with the names of the speakers. `metadata` has `speakers`, `start` and `end` in seconds, and `time` as a clock. With `sections: true`, one Document for each minute. `type: text` gives the file as it is. See [Recordings, transcripts and subtitles](/workflow/recordings#read-the-transcript-of-zoom-or-teams) |
| `directory` | Every file in a directory and its subfolders. A PDF, Office, OpenDocument, `.epub` or `.rtf` file, a web page, a Markdown file, an archive and a saved email is read by its own type. Any other file gives one Document of its text. A file that kdeps cannot read, such as an image or a scan, is in `notRead` of the output, with the reason. A folder needs no `type` |

An old Office file (`.xls`, `.doc`, `.ppt`) or one with a password fails with an error that says so. A file that is not text, such as a picture, fails as `type: text`.

## Output

```json
{
  "documents": [
    { "content": "...", "metadata": { "source": "/data/handbook.txt", "title": "Handbook" } }
  ],
  "count": 3
}
```

Every Document's `metadata.source` names the file it came from; a `directory` load also sets `metadata.filename`, the path inside the directory. Pass it to the `embedding` component's `source` input, and a search returns it next to each text.

`documents` is directly usable as the `documents:` input to the [`vector_store` component](/workflow/resources/vector-store)'s `add_documents` operation - each `content`/`metadata` pair maps onto a `VectorStoreDocument`. The component returns the tool's body as a string, so read it with `fromJSON`.

## A web address

```yaml
# resources/page.yaml
actionId: page
component:
  name: load_document
  with:
    source: https://example.com/returns
```

- A page gives one Document in Markdown, or with `sections: true` one for each heading. It has the text that the page is about: the `<main>` element, the one `<article>`, or else the body. The menu, the header, the footer, a side bar and a notice about cookies are left out.
- `metadata.source` is the address after redirects. `metadata.title` and `metadata.description` come from the page.
- Any other answer is read as a file of the type that the site names, such as a PDF.
- A page that needs a login, or does not exist, fails the step with the status, such as `404 (Not Found)`. A site that is busy is asked again, two times.
- A page that a script in the browser writes has no text to read, and the step fails. Use the [`browser`](/workflow/resources/browser) component.

## Size limit

Each loader type reads its full source into memory. This is correct for a report or handbook. But a large ingestion (a large CSV, a directory of documents) can cause a `SIGKILL` of the process. This can occur when later steps copy the content (`chunkSize` splitting, `json.Marshal` of the result, a `vector_store` embedding step). kdeps rejects a single file larger than **256 MiB** with a clear error. `type: directory` and `notion` skip a file that is too large and continue to load. All other types fail that load, as for `--file`/stdin above its 256 MiB default (see [Input sources](/workflow/input-sources)).

Raise or lower it with `KDEPS_LOADER_MAX_BYTES` (bytes; `0` disables the check):

```bash
KDEPS_LOADER_MAX_BYTES=1073741824 kdeps run workflow.yaml  # 1 GiB, for a workflow that loads bulk data
```

## RAG pipeline example

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    type: pdf
    source: "{{ get('filePath') }}"
    chunkSize: 500
    chunkOverlap: 50
```

```yaml
# resources/index.yaml
actionId: index
flow:
  requires: [load]
component:
  name: vector_store
  with:
    operation: add_documents
    provider: qdrant
    url: http://localhost:6333
    collection: docs
    embedModel: text-embedding-3-small  # embedding model for the document contents
    documents: "{{ fromJSON(get('load')).documents }}"  # load_document's Document list
```

## See also

- [Excel, Word and PowerPoint files](/workflow/office-files) - what a model and a step get from them
- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
- [Vector store component](/workflow/resources/vector-store) - index and search the loaded documents
- [Embedding component](/workflow/resources/embedding) - lightweight keyword-based alternative for local, API-key-free RAG
- [Resources overview](/workflow/resources) - all resource types
