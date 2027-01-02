# Validation and control flow reference

This page lists every field and option. The [overview](/workflow/validation) shows what it does and a first example.


The `validations:` block controls if a resource runs and what it accepts. It operates before the action: before an LLM call, an HTTP request, or a script.

Set per resource.

```yaml
# resources/example.yaml
validations:
  methods: [POST]          # skip unless method matches
  routes: [/api/v1/data]  # skip unless route matches
  headers: [Authorization] # get() reads only these headers
  params: [q]              # get() reads only these parameters
  skip:
    - get('mode') == 'dry-run'  # skip silently (no error)
  check:
    - get('q') != ''            # fail with error below if false; a missing q equals ''
  error:
    code: 400
    message: "q is required"
```

Fields summary:

| Field | Logic | Behavior when condition triggers |
|-------|-------|--------------------------------|
| `methods` / `routes` | match | skip silently if no match |
| `headers` / `params` | list | `get()` reads only the listed names; nothing is skipped |
| [`skip`](/reference/glossary#skip) | OR - any true | skip silently |
| [`check`](/reference/glossary#check) | AND - all must be true | return error to caller |

The [target step](/reference/glossary#targetactionid) must accept every method and route the
workflow serves. A request it leaves out has no answer: the caller gets a 405 for
a method and a 404 for a route, and `kdeps validate` warns about it.

## Find it on this page

| You want to | Go to |
|---|---|
| Run a step only in some conditions | [Skip conditions](#skip-conditions) |
| Stop a request with an error of your own | [Preflight checks](#preflight-checks) and [Error response](#error-response) |
| Limit a step to one route or one method | [Route and method restrictions](#route-and-method-restrictions) |
| Require a field, a type, a length or a pattern | [Input validation](#input-validation) and [Validation rules reference](#validation-rules-reference) |
| Accept a number that arrives as text in a URL or a form | [Numbers and true/false from a URL or a form](#numbers-and-true-false-from-a-url-or-a-form) |
| Let a step read only some headers or parameters | [Allowed headers and parameters](#allowed-headers-and-parameters) |
| Know which check runs first | [Execution order](#execution-order) |

## Skip conditions

Use skip conditions to skip a resource, based on runtime values.

### Basic usage

<div v-pre>

```yaml
# resources/conditional-resource.yaml
actionId: conditionalResource
name: Conditional Resource
validations:
  skip:
    - get('skip') == true
    - get('mode') == 'dry-run'
chat:
  context:
    prompt: "{{ get('q') }}"
```

</div>

### How it works

Any true condition skips the resource silently. It produces no output, but its slot in the dependency graph stays, so downstream resources can still reference it. Use `get()` to access any data source in skip conditions.

### Common patterns

```yaml
# resources/example.yaml
validations:
  skip:
    # Skip if flag is set
    - get('skip') == true
    # Skip if no query parameter
    - get('q') == '' || get('q') == null
    # Skip based on item value (in items iteration)
    - get('current') == 'skip_this'
    # Skip if the previous resource did not run
    - get('previousResource') == null
```

## Preflight checks

Preflight checks validate inputs before resource execution begins. If a condition fails, kdeps stops the resource with a custom error.

### Basic usage

<div v-pre>

```yaml
# resources/validated-resource.yaml
actionId: validatedResource
name: Validated Resource
validations:
  check:
    - get('q') != ''
    - get('userId') != null
    - len(get('q')) >= 3
  error:
    code: 400
    message: Query parameter 'q' must have at least 3 characters, and userId is required
chat:
  context:
    prompt: "{{ get('q') }}"
```

</div>

### How it works

All `check` conditions must pass (AND logic). If one fails, execution stops and the caller gets the configured `error`, before any LLM call or HTTP request.

The checks that read only the request (`required`, `rules`, and each `check` or `expr` line that names no step and no key that an earlier step writes with `set()`) run before any step of the run, not only before their own step. So a step that runs earlier, such as a `jev_decide` step that `kdeps add` puts in front, never runs on a request that the later step would refuse. A check that reads a step's output (`get('decide')`), or a key that an earlier step writes with `set('urls', ...)`, waits for its step, as does every check of a step with `skip:`, `items:` or `loop:`.

### Check expressions

<div v-pre>

```yaml
# resources/example.yaml
validations:
  check:
    - get('q') != ''
    - get('userId') != null
    - get('age') >= 18
    - len(get('email')) > 5
    - get('email') contains '@'
    - get('status') == 'active' || get('status') == 'pending'
    - get('previousResource') != null
  error:
    code: 400
    message: "Validation failed"
```

</div>

### Error response

When a `check` validation fails:

```json
{
  "success": false,
  "error": {
    "code": "PREFLIGHT_FAILED",
    "message": "Query parameter 'q' is required and must be at least 3 characters"
  }
}
```

The HTTP status is `error.code` of the step, or 400 when the step has no `error:`.

`error:` is for `check:` only. When `required:` or a rule fails, the message is `Input validation failed`, and `error.details.errors` has the field and the reason. For a text of your own there, use `message:` of the rule.

A function that stops with an error, such as `date(get('day'))` with `2027-02-30`, makes the check an error of the server (500), not of the caller. Check the form first, with a rule such as `type: date`.

### Missing values and wrong types

A check that can't use a value fails, and the caller gets the configured `error`. So
`get('age') >= 18` refuses a request with no `age`, and one with `age=old`. The log has a warning
that names the check and the value. The same comparison in `skip:` is an error, so test for the
value first: `get('age') != nil && get('age') < 18`.

## Route and method restrictions

Limit which HTTP requests can trigger a resource.

### Basic usage

<div v-pre>

```yaml
# resources/api-resource.yaml
actionId: apiResource
name: API Resource
validations:
  methods: [GET, POST]
  routes: [/api/v1/data, /api/v1/query]
chat:
  context:
    prompt: "{{ get('q') }}"
```

</div>

### How it works

- Resource only executes if both conditions match
- If restrictions do not match, kdeps skips the resource silently
- An empty array accepts all values

### Method restrictions

```yaml
# resources/example.yaml
validations:
  methods: [GET, POST]   # GET and POST; [GET] for only GET
  # with no methods: line, the step takes all methods
```

### Route restrictions

```yaml
# resources/example.yaml
validations:
  routes: [/api/v1/users, /api/v1/profiles]   # two routes; [/api/v1/users] for one
  # with no routes: line, the step takes all routes
```

### Combined example

<div v-pre>

```yaml
# resources/example.yaml
validations:
  methods: [POST]
  routes:
    - /api/v1/create
    - /api/v1/update
chat:
  context:
    prompt: "Create: {{ get('data') }}"
```

</div>

## Input validation

Validate the structure and content of request data using `required`, `rules`, and `expr`.

### Basic usage

<div v-pre>

```yaml
# resources/validated-input.yaml
actionId: validatedInput
name: Validated Input
validations:
  required:
    - userId
    - action
  properties:
    userId:
      type: string
      minLength: 1
    action:
      type: string
      enum: [create, update, delete]
    age:
      type: number
      minimum: 18
      maximum: 120
chat:
  context:
    prompt: "{{ get('action') }} user {{ get('userId') }}"
```

</div>

### Validation syntax

kdeps supports multiple syntaxes for field validation:

**`properties` (map format)**
```yaml
# resources/example.yaml
validations:
  required: [email, name]
  properties:
    email:
      type: string
      pattern: "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"
    name:
      type: string
      minLength: 1
```

**`rules` (array format)**
```yaml
# resources/example.yaml
validations:
  required: [email, name]
  rules:
    - field: email
      type: string
      pattern: "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"
    - field: name
      type: string
      minLength: 1
```

**`fields` (alternative map format)**
```yaml
# resources/example.yaml
validations:
  required: [email, name]
  fields:
    email:
      type: string
    name:
      type: string
      minLength: 1
```

### Validation rules reference

| Rule | Type | Description |
|------|------|-------------|
| `required` | array | List of required fields |
| `properties` / `fields` / `rules` | object/array | Field-specific validation rules |
| `type` | string | `string`, `number`, `integer`, `boolean`, `object`, `array`, `email`, `url`, `uuid`, `date`, `phone` (with its country code), `iban`: see [contact details](/workflow/contact-details#refuse-a-wrong-value). `file` is an [uploaded file](#uploaded-files). A `date` can also have a time, such as `2027-01-02T10:00:00Z`: to allow only a day, add the check `len(get('day')) == 10` |
| `minLength` | number | Minimum number of characters |
| `maxLength` | number | Maximum number of characters |
| `minimum` / `min` | number | Minimum numeric value |
| `maximum` / `max` | number | Maximum numeric value |
| `enum` | array | Allowed values; for an `array` field, each item must be one of them |
| `pattern` | string | Regex pattern (for strings) |
| `minItems` | number | Minimum array items |
| `maxItems` | number | Maximum array items |
| `accept` | array | For `type: file`: the kinds of files, such as `[.pdf, image/*]` |
| `message` | string | Custom error message for this field |
| `description` | string | What the field is for. A model that calls the route as an [MCP tool](/reference/workflow/input-sources#mcp-server) reads it, and it is in the OpenAPI file |

A rule without a `type` takes the type of its limits: text for `minLength`, `maxLength` and
`pattern`, a number for `min` and `max`, and a list for `minItems` and `maxItems`.

You can use `rules`, `fields` and `properties` together. When a field is in more than one,
`properties` wins over `fields`, and `fields` over `rules`.

`kdeps validate` finds a pattern that does not compile, a `min` above its `max`, a rule without a
`field`, an unknown key such as `minLenght`, and an `error.code` that is not from 400 to 599.

### Uploaded files

`type: file` is a file that the caller sends in a form (`multipart/form-data`). `required` refuses a request with no file, `accept` refuses other kinds, and `minItems` and `maxItems` count the files of the field:

```yaml
# resources/example.yaml
validations:
  required: [invoice]
  rules:
    - {field: invoice, type: file, accept: [.pdf, image/*], description: A PDF or a photo}
```

`accept` has endings (`.pdf`) and media types (`image/png`, `image/*`). The media type is the one that the caller sends with the file, so `accept` finds a mistake of a person, not an attack. A step reads the file with `get('invoice', 'filepath')`. The command that `kdeps run` prints, the OpenAPI file and the [web page](/workflow/web-page) then send a file too.

This needs a kdeps release after 3.49.0. kdeps 3.49.0 and older have no `type: file`, and `required` refuses a field that has a file.

### Numbers and true/false from a URL or a form

A URL and a form hold only text. For a field with the type `integer`, `number` or `boolean`,
kdeps reads the text: `?age=20` is an integer, and `?active=true` is a boolean. In a JSON body the
type must match, so `{"age": "20"}` is refused. A whole number such as `20` or `20.0` is an
`integer`. To check that a value is a number, use a rule with a `type`: `type(get('age'))` in a
`check` is `string` for a URL and a form.

- **Checkbox.** `boolean` also reads `on`, `yes` and `1`, and `off`, `no` and `0`. A browser sends
  `on` for a checked box, and nothing for an unchecked one.
- **Empty field.** A browser sends `age=` for an input that the user left empty. The field has no
  value then: `required` refuses it, and the rules of an optional field do not run.
- **Repeated field.** With `type: array`, `tags=a&tags=b` and `tags[]=a&tags[]=b` are the list
  `["a", "b"]`, and one `tags=a` is `["a"]`. `get('tags')` returns the list. Without such a rule,
  `get('tags')` is the first value.

`get('age')` returns the value as it came. Expressions compare it as a number: see
[Text that holds a number](/reference/expression-operators#text-that-holds-a-number).

### Custom expression rules

<div v-pre>

```yaml
# resources/example.yaml
validations:
  required: [email, password, confirmPassword]
  properties:
    email:
      type: string
      pattern: "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"
    password:
      type: string
      minLength: 8
    confirmPassword:
      type: string
  expr:
    - "get('password') == get('confirmPassword')"
    - "get('email') contains '@'"
chat:
  context:
    prompt: "Process user: {{ get('email') }}"
```

</div>

## Allowed headers and parameters

Limit the headers and query parameters that requests can use.

### Allowed headers

<div v-pre>

```yaml
# resources/example.yaml
validations:
  headers:
    - Authorization
    - Content-Type
    - X-API-Key
chat:
  context:
    prompt: "{{ get('q') }}"
```

</div>

`get()` cannot read headers that are not in this list.

### Allowed parameters

<div v-pre>

```yaml
# resources/example.yaml
validations:
  params:
    - q
    - userId
    - action
chat:
  context:
    prompt: "{{ get('q') }}"
```

</div>

`get()` cannot read parameters that are not in this list. A name in `headers` can still be read as a header.

### Combined example

<div v-pre>

```yaml
# resources/example.yaml
validations:
  methods: [POST]
  routes: [/api/v1/secure]
  headers:
    - Authorization
    - Content-Type
  params:
    - action
chat:
  context:
    prompt: "Secure action: {{ get('action') }}"
```

</div>

## Execution order

```
Request
  v headers / params     -> filter inaccessible keys
  v skip conditions      -> skip if any true
  v methods / routes     -> skip if no match
  v check + error        -> abort with error if any false
  v required/rules/expr  -> abort with 400 if invalid
  v Execute Resource
```

## Use cases

- Reject a bad request before it reaches an LLM or an external API, so a
  missing field costs nothing (`check` + `error`).
- Skip a resource when its work is not needed this run - a cache hit, an empty
  input, a feature flag off (`skip`).
- Scope a resource to specific HTTP methods and routes so one workflow serves
  several endpoints (`methods`, `routes`).
- Enforce an input schema (types, required fields, ranges) with a 400 response
  on failure (`required`, `rules`, `properties`, `expr`).

## See also

- [Expressions](/workflow/expressions) - expression syntax for conditions
- [Resources overview](/workflow/resources) - resource structure
- [Unified API](/workflow/data-access) - using `get()` in validations
- [Workflow configuration](/workflow/configuration) - route configuration
