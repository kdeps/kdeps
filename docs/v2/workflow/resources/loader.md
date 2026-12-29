# loader component

The `load_document` component reads a file or a directory into structured `Document` objects (plain text and metadata). It is the first step of a RAG pipeline.

```yaml
# resources/load.yaml
actionId: load
name: Load Report
component:
  name: load_document       # from the components asset set; a components/load_document/ of your own wins
  with:
    source: /data/quarterly-report.pdf
```

kdeps reads PDF, Word, Excel, PowerPoint, HTML, Markdown, CSV and text files, the files in a zip or tar archive, and saved emails with their attachments. The file extension selects the type.

## Read next

- [Excel, Word and PowerPoint files](/workflow/office-files) - what a model and a step get from them
- [PDF files](/workflow/pdf) - tables, forms and passwords
- [Zip files and saved emails](/workflow/zip-and-email) - many files in one
- [JSON, XML, YAML and other data files](/workflow/data-files#a-document-for-each-record) - a document for each record
- [Markdown and web pages](/workflow/markdown-html#markdown-and-html-files-for-a-search) - a document for each heading, front matter as metadata
- [loader component reference](/reference/resources/loader) - every key, option and detail
- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
- [Vector store component](/workflow/resources/vector-store) - index and search the loaded documents
