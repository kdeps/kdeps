# Data access (get, set, input, request) reference

This page lists every field and option. The [overview](/workflow/data-access) shows what it does and a first example.


`get()` and `set()` are the two functions you use for almost everything in kdeps. `input` and `request` are property-style shorthands for the incoming HTTP request. All of them work the same way in string interpolation <span v-pre>`{{ }}`</span>, in `before:`/`after:` blocks, and in `validations.check` conditions. `get()` and `set()` work in every workflow. `input` and `request` read the HTTP request, so they apply to that server.

## get() - read any value

`get('key')` searches a priority chain and returns the first match. You rarely need to specify a source explicitly.

```
get('q') search order:
  1. items context    (loop/iteration current item)
  2. memory           (values set with set() this request)
  3. session          (values set with set(..., 'session'))
  4. resource outputs (values produced by prior resources)
  5. URL query params (?q=hello)
  6. request body     ({"q": "hello"})
  7. request headers
  8. system metadata
  9. uploaded files
```

For the name of a step, the chain stops after the step outputs. When a step did not run (a `skip` rule held), it has no output, and `get('step')` gives `nil`: a caller who sends a field or a query value with the name of the step does not set it. The exception is a name that a `validations` block declares as a request field (`required`, `rules`, `params`, `headers`). To test that a step has an output, `output('order') != nil` says it most clearly. For any other name the chain goes on to the request, and a `validations.params` list on the step that reads limits it: `get()` then reads only the listed request fields.

To skip the chain and read from a specific source:

```yaml
get('q', 'param')      # URL param or body field only
get('auth', 'header')  # request header only
get('user', 'session') # session only -- persists across requests
get('last', 'saved')   # what an earlier run saved
```

An environment variable has its own function: `env('API_KEY')`. `'env'` is not a source of `get()`: `get('API_KEY', 'env')` gives the text `env`, because a second argument that is not a source is a default value.

To read a resource output, use the same method. `get('llm')` returns the output of the `llm` resource:

```yaml
# resources/example.yaml
flow:
  requires: [llm]
apiResponse:
  response:
    answer: get('llm')          # full output
    text: get('llm').answer     # field access when LLM returns JSON
```

### When kdeps validate warns about get() {#when-kdeps-validate-warns-about-get}

`get('code')` reads a value that `set()` stored. When each step that stores it can be skipped, or runs only for some routes or methods, `get('code')` can read a request field of that name instead. [`kdeps validate` warns about it](/reference/troubleshooting#get-reads-a-value-that-a-skipped-step-stores), also for `get('code', 200)`, because `get()` gives a default only after it looked in the request. Write `get('code', 'memory')`.

The warning does not come when:

- The name is a request field in `validations` (`required`, `rules`, `params`, `headers`). `get()` is then the correct way to read it.
- A step that runs on every request for the reading step stores the value with `set()`, or the reading step stores it itself.
- The read names its source: `get('code', 'memory')`, `get('q', 'body')`.
- The step that reads has `validations.params`. `get()` then refuses a name that is not in the list.
- The step that reads runs only when the storing step runs: it has the same `skip:` lines, and the same or fewer routes and methods.
- The `skip:` line reads `item` in a step with `items:`. It leaves out one item, and the step still runs.
- The name is the name of a step. In kdeps 3.47.0 and older, `get('order')` read the request when the step `order` had no output, and only `output('order')` was safe.

`kdeps validate` cannot see these reads. Examine them yourself:

- **A name that an expression makes**, such as `get('code' + string(n))`. Give the source: `get('code' + string(n), 'memory')`.
- **A value that `set()` keeps for a later request**: `set('user', id, 'session')` or `set('last', n, 'saved')`. When nothing is kept, `get('user')` reads the request. Write `get('user', 'session')` or `get('last', 'saved')`.

## set() - store a value

`set()` writes into memory by default. Memory lasts for the current request only: the next request, from the same caller or another one, starts empty. Pass `'session'` to keep a value for the same caller's next requests.

```yaml
# resources/example.yaml
before:
  - set('normalized', lower(trim(get('q'))))   # available to downstream resources
  - set('user_id', get('id'), 'session')        # survives to the next request
```

Downstream resources read a `set()` value with `get()`.

### Keep a value for the next run

`'saved'` keeps a value for every next run of the workflow, whoever or whatever starts it: a timer, a message, a request. The value also stays when you stop kdeps. Use it for a last price, a counter, or the date of the last report.

```yaml
# resources/example.yaml
before:
  - set('last', get('price', 'saved', 0))      # what the run before this one saved, or 0
  - set('price', get('stock').price, 'saved')  # for the next run
```

- Read it with `'saved'` too: `get('price')` alone does not find it.
- `set('price', nil, 'saved')` removes it.
- All callers share the values. For a value of one visitor, use `'session'`.
- `'session'` does not work for this in a schedule, a poll or a file listener, because each of their runs is a new visitor. `kdeps validate` tells you.
- The values are in one JSON file, `~/.kdeps/saved/NAME.json`, where NAME is `metadata.name`. Two projects with the same `metadata.name` on one computer share this file and replace the values of each other, so give each project its own name. [`kdeps copy`](/workflow/copy-agent) does this, in a release after 3.50.0. You can read and change the file. In a container, keep [its `~/.kdeps` on a volume](/deploy/docker#keep-the-data).
- Each value is saved in one step. When two runs do "read, add 1, save" at the same moment, one of them can be lost: use a [database](/workflow/databases) for that, and for many records.

## Uploaded files

```yaml
# resources/example.yaml
content: get('file')             # content of the upload; 'file' is the name of the form field
path: get('file', 'filepath')    # where kdeps saved it
type: get('file', 'filetype')    # its MIME type
```

## file() - read files of the project

```yaml
# resources/example.yaml
letter: file('templates/letter.md')
notes: file('notes/*.md')             # the contents of all files that match, as a list
first: file('notes/*.md', 'first')    # the content of the first one
```

## info() - request metadata

```yaml
# resources/example.yaml
id: info('ID')           # unique ID for this request
ip: info('IP')           # caller IP address
client: info('client')   # caller's name under api_clients; empty for the main token
path: info('path')       # URL path
ts: info('timestamp')    # current timestamp
```

## Resource-specific accessors

`get('resourceId')` returns the main output of a resource. Use these accessors when you need lower-level details:

```yaml
# resources/example.yaml
before:
  # exec component
  - set('ok',  exec.exitCode('build') == 0)
  - set('err', exec.stderr('build'))

  # HTTP resources
  - set('status', get('api').statusCode)
  - set('ct',     http.responseHeader('api', 'Content-Type'))

  # LLM resources
  - set('raw', llm.response('chat'))
```

## The input object

`input.field` is a shorthand for `input('field')`, with property syntax:

<div v-pre>

```yaml
# resources/example.yaml
before:
  - set('query', input.q)
  - set('city', input.user.address.city)   # nested access
chat:
  context:
    prompt: "Hello {{ input.name }}, you asked about {{ input.topic }}"
```

</div>

| `input.field`       | `input('field')`    |
|---------------------|---------------------|
| `input.user.name`   | `input('user').name` |
| `input.items[0]`    | `input('items')[0]` |

`input` reads the query parameters, the headers, the body, and the inputs of a component or a listener event. It returns `nil` for a missing field, so wrap it in `default()` when the field is optional. To read the body only, use `request.body.name`.

## The request object

On that HTTP server, `request` gives direct access to the raw HTTP request.

| Property           | Type   | Description                    |
|--------------------|--------|-------------------------------|
| `request.method`   | string | HTTP method (GET, POST, ...)  |
| `request.path`     | string | Request URL path              |
| `request.url`      | string | The whole address of the request as the caller wrote it: `https://agent.example.com/chat?lang=en` |
| `request.baseUrl`  | string | The scheme and the host of that address: `https://agent.example.com`. See [Web addresses](/workflow/web-addresses#the-address-of-your-agent) |
| `request.IP`       | string | Client IP address             |
| `request.ID`       | string | Unique request identifier. It is the `requestID` of the response. |
| `request.headers`  | object | All request headers           |
| `request.query`    | object | Query parameters              |
| `request.body`     | object | Request body                  |
| `request.rawBody`  | string | The body exactly as received (not for multipart uploads); sign-check webhooks with `hmacSHA256()` |

File and lookup methods:

```yaml
# resources/example.yaml
before:
  - set('doc',     request.file('document'))       # file content (text) or nil
  - set('path',    request.filepath('image'))      # temp path on disk
  - set('type',    request.filetype('upload'))     # MIME type
  - set('images',  request.filesByType('image/*')) # paths matching a MIME glob
  - set('count',   request.filecount())            # number of uploaded files
  - set('all',     request.files())                # all uploaded file paths
  - set('types',   request.filetypes())            # MIME type of every upload
  - set('auth',    request.header('Authorization'))
  - set('page',    request.params('page'))         # query parameter
```

Each `request` method has a `get()`/`info()` equivalent - use whichever reads clearer:

| `request`                  | Unified API              |
|----------------------------|--------------------------|
| `request.params('key')`    | `get('key', 'param')`    |
| `request.header('Name')`   | `get('Name', 'header')`  |
| `request.file('name')`     | `get('name', 'file')`    |
| `request.filepath('name')` | `get('name', 'filepath')`|
| `request.filecount()`      | `info('filecount')`      |
| `request.files()`          | `info('files')`          |
| `request.method`           | `info('method')`         |

## See also

- [Expressions](/workflow/expressions) - expression syntax
- [Expression helpers](/workflow/expression-helpers) - `Json()`, `Safe()`, `default()`, and friends
- [Expression functions reference](/reference/expression-functions) - complete function list
- [File upload example](/examples/file-upload) - `request.file()` end to end
