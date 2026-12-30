# Data access (get, set, input, request)

A step reads data with `get()` and stores data with `set()`. These two functions do most of the work in a workflow.

```text
request -> get('name') -> set('clean', ...) -> get('clean')
```

## Where the data comes from

| You want | Write |
| :--- | :--- |
| A field of the request: the JSON body or the URL | `get('name')` |
| The output of an earlier step | `get('llm')`, where `llm` is its `actionId` |
| The answer text of a model step | `get('llm').message.content` |
| A value that an earlier step stored | `get('clean')` after `set('clean', ...)` |
| A request header | `get('X-Team', 'header')` |
| An environment variable | `env('API_URL')` |
| A secret from the vault | `secret('github_token')` |
| The event of a listener, such as a chat message | `input('message')` |
| The id, the path or the IP of the request | `info('ID')`, `info('path')`, `info('IP')` |

`get('name')` looks in more than one place: the values of `set()`, the outputs of steps, and then the request. A second argument, such as `'header'`, reads one place only.

## Pass a value to a later step

<div v-pre>

```yaml
# resources/prepare.yaml
actionId: prepare
before:
  - set('clean', trim(get('name')))    # store a value for this run
apiResponse:
  success: true
  response:
    ok: true
```

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [prepare]                  # run after prepare
apiResponse:
  success: true
  response:
    greeting: "Hello {{ get('clean') }}"
```

</div>

A request with `{"name": "  Ada "}` gets this reply:

```json
{"success": true, "data": {"greeting": "Hello Ada"}}
```

## A stored value by its name

In an expression, the name of a stored value alone reads the value, as `get('name')` does:

| Write | Result |
| :--- | :--- |
| <span v-pre>`"Hello {{ clean }}"`</span> | `Hello Ada` |
| <span v-pre>`"{{ clean == 'Ada' ? 'Welcome back' : 'Hello' }}"`</span> | `Welcome back` |
| `- set('short', len(clean) < 10)` | `true` |
| <span v-pre>`"{{ user.name }}"`</span>, after `set('user', {'name': 'Ada'})` | `Ada` |

A name reads what `get()` reads: a stored value, a field of the request, or the output of a step. A name that nothing has is empty, as `get('name')` is. `kdeps validate` accepts a name with no braces around the expression only when a step stores it with `set('name', ...)`, so it still finds a name with a typing mistake. For a field of the request, write `get('q')`.

## How long a value stays

| Write | The value stays |
| :--- | :--- |
| `set('k', v)` | For this run only. |
| `set('k', v, 'session')` | For the next requests of the same caller. |
| `set('k', v, 'saved')` | For every next run, also after kdeps stops. Read it with `get('k', 'saved')`. |

Use `'saved'` for a last price, a counter, or the date of the last report. For many records, use a [database](/workflow/databases).

## input and request

`input('field')` reads the request or the event that started the run. `request` gives the raw HTTP request: `request.method`, `request.headers`, `request.body`. In most steps, `get()` is sufficient.

## Read next

- [Expressions](/workflow/expressions) - where you can write `get()` and what else you can write
- [Data access reference](/reference/workflow/data-access) - every source, `file()`, `info()` and the `request` object
- [Expression helpers](/workflow/expression-helpers) - `default()`, `Json()`, `Safe()` and more
- [Sessions](/workflow/sessions) - values for one caller
