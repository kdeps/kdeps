# loader component

The `load_document` component reads a file, a directory or a web page into structured `Document` objects (plain text and metadata). It is the first step of a RAG pipeline.

**Needs:** nothing, but for `.epub` and `.rtf` files: these need [pandoc](/workflow/programs#pandoc) on the computer that runs kdeps.

```yaml
# resources/load.yaml
actionId: load
name: Load Report
component:
  name: load_document       # from the components asset set; a components/load_document/ of your own wins
  with:
    source: /data/quarterly-report.pdf
```

kdeps reads PDF, Word, Excel, PowerPoint, HTML, Markdown, CSV and text files, the files in a zip or tar archive, and saved emails with their attachments. The file extension selects the type. `source` can also be a folder: kdeps reads the files in it and in its subfolders, and lists the ones that it cannot read in `notRead`.

## Read a web page

`source` can be an address:

```yaml
# resources/page.yaml
actionId: page
component:
  name: load_document
  with:
    source: https://example.com/returns
    sections: true            # a document for each heading of the page
```

kdeps gets the page and keeps the text that the page is about, as Markdown with its headings, lists, tables and links. It leaves out the menu, the header, the footer and the notice about cookies. `metadata` has the address in `source`, the `title` and the `description`. An address of a PDF, a Word file or another file is read as that file.

The output is a text with JSON. Read it with `fromJSON`: <code v-pre>{{ fromJSON(get('page')).documents[0].content }}</code>.

## Read next

- [Excel, Word and PowerPoint files](/workflow/office-files) - what a model and a step get from them
- [PDF files](/workflow/pdf) - tables, forms and passwords
- [Zip files and saved emails](/workflow/zip-and-email) - many files in one
- [JSON, XML, YAML and other data files](/workflow/data-files#a-document-for-each-record) - a document for each record
- [Markdown and web pages](/workflow/markdown-html#markdown-and-html-files-for-a-search) - a document for each heading, front matter as metadata
- [loader component reference](/reference/resources/loader) - every key, option and detail
- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
- [Vector store component](/workflow/resources/vector-store) - index and search the loaded documents
