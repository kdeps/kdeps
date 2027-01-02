# Handle a file upload

Build an endpoint that accepts one or more file
uploads and returns their metadata: count, paths on disk and MIME types.

When a request is `multipart/form-data`, kdeps writes each uploaded file to a
temporary path and exposes it. A resource can then read the file, pass its path
to a `component: exec` or `python` component step, or attach it to an LLM prompt.

**Needs:** A couple of files to upload.

## Step 1: create the project

```bash
mkdir upload-api
cd upload-api
mkdir resources
```

## Step 2: define the route

Create `workflow.yaml`:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: upload-api
  version: "1.0.0"
  targetActionId: fileProcessor

deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /api/v1/upload
        methods: [POST]
  runtime:
    pythonVersion: "3.12"
```

## Step 3: report the upload

Create `resources/file-processor.yaml`:

<div v-pre>

```yaml
# resources/file-processor.yaml
actionId: fileProcessor
name: File processor
validations:
  methods: [POST]
  routes: [/api/v1/upload]
apiResponse:
  success: true
  response:
    message: "file processed"
    file_count: "{{ info('filecount') }}"
    files: "{{ info('files') }}"
    file_types: "{{ info('filetypes') }}"
    first_file:
      path: "{{ get('file', 'filepath') }}"    # 'file' = the form field name
      type: "{{ get('file', 'filetype') }}"
```

</div>

## Step 4: validate and run

In PowerShell on Windows, the commands below have a different form: see [On Windows](/examples/#on-windows).

```bash
kdeps validate .
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run .
```

```bash
curl -X POST http://localhost:16395/api/v1/upload \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -F "file=@./report.pdf" \
  -F "file=@./notes.txt"
```

Response:

```json
{
  "success": true,
  "data": {
    "message": "file processed",
    "file_count": 2,
    "files": [
      "/tmp/kdeps-uploads/d0602b9354bd02a9_report.pdf",
      "/tmp/kdeps-uploads/144976ad67cb4076_notes.txt"
    ],
    "file_types": ["application/pdf", "text/plain"],
    "first_file": {
      "path": "/tmp/kdeps-uploads/d0602b9354bd02a9_report.pdf",
      "type": "application/pdf"
    }
  }
}
```

kdeps keeps every file of the request: the files of the fields `file[]`, `files`
and `file` come first, then the files of the other fields by field name. To run a
step one time for each file, iterate over the paths:

<div v-pre>

```yaml
flow:
  items: ["{{ request.files() }}"]   # {{ item }} is the path of one file
```

</div>

kdeps puts a random part before the name on disk. `info('filenames')` lists the names that the user gave, in the same order as `request.files()`. In a step with `items`, `{{ item }}` is the path, and `{{ info('filenames')[item.index()] }}` is the name.

## Take only the files that you want

Name the kinds and the number of files in `validations:` of `resources/file-processor.yaml`. A wrong file gets status `400`, and no step runs:

```yaml
# resources/file-processor.yaml
validations:
  methods: [POST]
  routes: [/api/v1/upload]
  required: [file]                 # 400 when there is no file
  rules:
    - {field: file, type: file, accept: [.pdf, .txt], maxItems: 5}
```

This needs a kdeps release after 3.49.0. See [Uploaded files](/reference/workflow/validation#uploaded-files) for each key.

With this rule, `kdeps add page` also makes [a web page](/workflow/web-page) with a button to choose the files.

## Next steps

- [Send a file](/reference/resources/api-response#send-a-file) - answer with a file
- [Upload files in an eval](/reference/workflow/testing#upload-files) - test this route with `kdeps test`
- [Data access](/reference/workflow/data-access#the-request-object) - `request.file()`, `filesByType()`, `filecount()`
- [Image analysis tutorial](/examples/vision) - attach the upload to an LLM
- [Document summarizer tutorial](/examples/file-processor) - the `file` input source
- [exec component](/workflow/resources/exec) - process the file with a shell command
