# API response resource reference

This page lists every field and option. The [overview](/workflow/resources/api-response) shows what it does and a first example.


`apiResponse:` builds and returns the HTTP response sent back to the caller. It is always the last resource in the dependency chain - the resource pointed to by [`targetActionId`](/reference/glossary#targetactionid) in `workflow.yaml`.

## Find it on this page

| You want to | Go to |
|---|---|
| Return a first response | [Basic usage](#basic-usage) |
| Set the status code | [Configuration options](#configuration-options) |
| Set a header | [Custom headers](#custom-headers) |
| Return an error to the caller | [Error responses](#error-responses) |
| Send a file or a redirect | [Send a file](#send-a-file) and [Redirect](#redirect) |
| Copy a complete response for a common case | [Examples](#examples) |

## Where it runs

[The workflow](/workflow/) only. `apiResponse:` is the terminal node that formats the HTTP response returned by a workflow. The resource is not a tool. The whole workflow is.

## Basic usage

```yaml
# resources/respond.yaml
actionId: responseResource
name: API Response
flow:
  requires:
    - llmResource
apiResponse:
  success: true
  response:
    data: get('llmResource')
  headers:
    Content-Type: application/json
```

## Configuration options

```yaml
# resources/example.yaml
apiResponse:
  success: true                # true, false or an expression (default: true)
  response:                    # Response body (any structure)
    field: value
    nested:
      key: value
  headers:
    Header-Name: value
  file: out/report.pdf         # send this file as the body, in place of the JSON
  statusCode: 201              # HTTP status, 200 to 599, or an expression (default: 200)
  meta:                        # optional: model/backend reported in the meta of the reply
    model: llama3.2
    backend: file
```

## Response structure

### Simple response

```yaml
# resources/example.yaml
apiResponse:
  success: true
  response:
    message: "Hello, World!"
```

Output:
```json
{
  "success": true,
  "data": {
    "message": "Hello, World!"
  }
}
```

### Dynamic response

```yaml
# resources/example.yaml
apiResponse:
  success: true
  response:
    query: get('q')
    answer: get('llmResource').answer
    timestamp: info('timestamp')
    request_id: info('ID')
```

### Nested structure

```yaml
# resources/example.yaml
apiResponse:
  success: true
  response:
    user:
      id: get('user_id')
      name: get('userResource').name
    data:
      items: get('dataResource')
      count: len(get('dataResource'))
    pagination:
      page: get('page', '1')
      limit: get('limit', '10')
```

## Custom headers

Set response headers:

<div v-pre>

```yaml
# resources/example.yaml
apiResponse:
  success: true
  response:
    data: get('result')
  headers:
    Content-Type: application/json
    X-Request-Id: info('ID')
    X-Processing-Time: "{{ get('processingTime') }}ms"
    Cache-Control: "max-age=3600"
```

</div>

A non-JSON `Content-Type` writes `response` as-is instead of the `{success, data, meta}` envelope - for a webhook that must echo plain text, or XML/HTML:

<div v-pre>

```yaml
# resources/verify.yaml - echo a challenge as text/plain
apiResponse:
  success: true
  headers:
    Content-Type: text/plain; charset=utf-8
  response: "{{ request.query['hub.challenge'] }}"
```

</div>

A run in the terminal (`kdeps run`, with or without `--file`) prints such a response as it is too, so `kdeps run workflow.yaml > page.html` writes the page. To answer with a web page from Markdown, see [Markdown and web pages](/workflow/markdown-html).

## Adding metadata

Report a model and backend in the `meta` of the reply with `meta:`:

```yaml
# resources/example.yaml
apiResponse:
  success: true
  response:
    answer: get('llmResource')
  meta:
    model: llama3.2         # reported in the meta of the reply
    backend: file
```

**Automatic Metadata**: If the workflow uses an LLM resource, kdeps automatically adds the model and backend to the `meta` of a successful JSON reply (unless you set them explicitly). For a model file, `meta.model` is the file name without its folder.

<div v-pre>

```yaml
# resources/llm-resource.yaml
# LLM resource used earlier
actionId: llmResource
chat:
  model:
    name: llama3.2:1b
    backend: ollama
  context:
    prompt: "{{ get('q') }}"

---
# resources/response-resource.yaml
# Response automatically includes model/backend
actionId: responseResource
flow:
  requires: [llmResource]
apiResponse:
  success: true
  response:
    answer: get('llmResource').message.content
  # model and backend added automatically
```

</div>

Response format:
```json
{
  "success": true,
  "data": {
    "answer": "The response text..."
  },
  "meta": {
    "model": "llama3.2",
    "backend": "file"
  }
}
```

### Manual metadata

You can also manually specify metadata to override automatic values:

```yaml
# resources/example.yaml
apiResponse:
  success: true
  response:
    answer: get('llmResource')
  meta:
    model: custom-model
    backend: custom-backend
  headers:
    X-Custom-Header: value
```

**Note**: Manual metadata takes precedence over automatic metadata.

## Error responses

For error handling, use preflight checks or conditional responses:

### Preflight validation

```yaml
# resources/example.yaml
validations:
  check:
    - get('user_id') != ''
  error:
    code: 400
    message: User ID is required

apiResponse:
  success: true
  response:
    user: get('userResource')
```

### Conditional success

`success: false` answers with an error. The body has `success: false`, an `error` and your `response:` as `data`. The status is 500, or the `statusCode:` you set.

<div v-pre>

```yaml
# resources/login.yaml
actionId: login
before:
  - set('ok', secureEqual(get('password'), secret('site_password')), 'memory')
apiResponse:
  success: "{{ get('ok') }}"
  statusCode: "{{ get('ok') ? 200 : 401 }}"
  response:
    message: "{{ get('ok') ? 'Welcome' : 'Wrong password' }}"
```

</div>

A wrong password gets a `401`:

```json
{
  "success": false,
  "error": {
    "code": "RESOURCE_FAILED",
    "message": "Wrong password"
  },
  "data": {
    "message": "Wrong password"
  }
}
```

The error comes from the `response:`:

| `response:` has | `error.code` | `error.message` |
|---|---|---|
| `error: {code, message}` | the code | the message |
| `error:` with a text | `RESOURCE_FAILED` | the text |
| `message:` | `RESOURCE_FAILED` | the message |
| a text | `RESOURCE_FAILED` | the text |

With a `Content-Type` that is not JSON, kdeps sends the `response:` as written, with the status. A run with no HTTP request (`kdeps run` with no server) prints only the `response:`.

### Send a file

`file:` sends a file as the body: a picture, a sound, a PDF, a spreadsheet. The caller gets the bytes of the file, not the JSON of kdeps.

<div v-pre>

```yaml
# resources/respond.yaml
actionId: respond
flow:
  requires: [page]
apiResponse:
  file: "{{ get('page').actionResults[0].file }}"   # the screenshot of a browser step
```

```bash
curl -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" localhost:16395/screenshot -o page.png
```

</div>

- The extension of the file gives the `Content-Type`. Set another one, or a `Content-Disposition`, below `headers:`.
- One step can answer a route with a file and another route with JSON. Write `response:` too: when the expression in `file:` gives nothing, the caller gets the response. This needs a kdeps release after 3.48.0. On every release, a step for each route works: see [One answer for each route](/workflow/route-restrictions#one-answer-for-each-route). The output of a step with `file:` can be the `response:` of the last step.
- A browser shows the file. To make it a download, set `Content-Disposition: attachment; filename=report.pdf`.
- A browser can ask for a part of the file, as it does to play sound and video.
- With `success: false`, kdeps does not send the file. It sends the `response:` as an error.
- A run with no HTTP request, a call from another agent and an MCP call get the path of the file, or the `response:` if there is one.

A request can choose a part of the path. Write the folder before the expression, and kdeps sends only files of that folder:

<div v-pre>

```yaml
apiResponse:
  file: "out/{{ get('name') }}"      # ../.env and other folders are a 403, a name with no file is a 404
```

</div>

With no folder before the expression, the file must be in the project, in the working directory, or in a folder of kdeps for uploads, screenshots, downloads and sound. kdeps never sends a hidden file (`.env`) or a secrets vault from such a path. An HTML or SVG file from such a path is always a download, unless you set `Content-Disposition`.

### Redirect

```yaml
# resources/go.yaml
actionId: go
apiResponse:
  statusCode: 302
  headers:
    Location: https://example.com/new
```

## Examples

### Chat API response

```yaml
# resources/chat-response.yaml
actionId: chatResponse
flow:
  requires: [llmResource]
apiResponse:
  success: true
  response:
    answer: get('llmResource').message.content
  headers:
    Content-Type: application/json
```

### File upload response

```yaml
# resources/upload-response.yaml
actionId: uploadResponse
flow:
  requires: [processFile]
apiResponse:
  success: true
  response:
    message: File processed successfully
    file:
      name: get('file', 'filepath')
      type: get('file', 'filetype')
      size: get('processFile').size
    result: get('processFile').analysis
  headers:
    Content-Type: application/json
```

### Paginated list response

```yaml
# resources/list-response.yaml
actionId: listResponse
flow:
  requires: [fetchItems]
apiResponse:
  success: true
  response:
    items: get('fetchItems')
    pagination:
      page: get('page', '1')
      limit: get('limit', '10')
      total: get('fetchItems').total
      has_more: get('fetchItems').has_more
  headers:
    Content-Type: application/json
    X-Total-Count: get('fetchItems').total
```

### Multi-resource response

```yaml
# resources/dashboard-response.yaml
actionId: dashboardResponse
flow:
  requires:
    - userResource
    - statsResource
    - notificationsResource
apiResponse:
  success: true
  response:
    user:
      id: get('userResource').id
      name: get('userResource').name
      email: get('userResource').email
    stats:
      views: get('statsResource').views
      engagement: get('statsResource').engagement
    notifications:
      unread: get('notificationsResource').unread
      items: get('notificationsResource').items
  headers:
    Content-Type: application/json
```

### Error response pattern

```yaml
# resources/success-response.yaml
# Successful case
actionId: successResponse
flow:
  requires: [dataResource]
validations:
  skip:
  - get('dataResource').error != null

apiResponse:
  success: true
  response:
    data: get('dataResource').data

---
# resources/error-response.yaml
# Error case
actionId: errorResponse
flow:
  requires: [dataResource]
validations:
  skip:
  - get('dataResource').error == null

apiResponse:
  success: false
  statusCode: 502
  response:
    error:
      code: get('dataResource').error.code
      message: get('dataResource').error.message
```

## Response transformation

Transform data before you return it:

```yaml
# resources/transformed-response.yaml
actionId: transformedResponse
flow:
  requires: [rawData]
before:
  - set('formatted', filter(get('rawData'), .active == true))

apiResponse:
  success: true
  response:
    data: get('formatted')
    original_count: len(get('rawData'))
    processed_count: len(get('formatted'))
```

## Best practices

1. **Always set Content-Type** - Usually `application/json`
2. **Include request ID** - Helps with debugging
3. **Be consistent** - Use the same structure across endpoints
4. **Include metadata** - Model version, timing, and other data.
5. **Handle errors gracefully** - Clear error messages

## See also

- [Resources overview](/workflow/resources) - all resource types
- [LLM resource](/workflow/resources/llm) - AI model integration
- [Unified API](/workflow/data-access) - data access patterns
