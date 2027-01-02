---
searchWords: status code error message wrong input bad request 400 422 reject return own custom http status code invalid input
---

# Validation and control flow

The `validations:` block of a resource decides if the step runs and what input it accepts. kdeps does these checks before the action, so a bad request costs no model call.

```text
request -> skip -> methods, routes -> check -> rules -> action
```

## The four questions

| Question | Field | If the answer is no |
| :--- | :--- | :--- |
| Is this step for this request? | `methods`, `routes` | The step does not run. No error. |
| Is there a reason to skip? | `skip` | If one line is true, the step does not run. No error. |
| Is the request correct? | `check` with `error` | If one line is false, the caller gets your error. |
| Is each field there, with the correct type? | `required`, `rules` | The caller gets `400` with the name of the field. |

## An example

```yaml
# resources/prepare.yaml
actionId: prepare
validations:
  methods: [POST]
  routes: [/api/v1/greet]
  required: [name]                 # 400 if name is missing
  rules:
    - {field: age, type: number}
  check:
    - get('age') >= 18             # every line must be true
  error:
    code: 422                      # the HTTP status for a failed check
    message: "age must be 18 or more"
apiResponse:
  success: true
  response:
    ok: true
```

A request with no `name` gets status `400`:

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Input validation failed",
    "resourceId": "prepare",
    "details": {
      "errors": [
        {"field": "name", "message": "field 'name' is required", "type": "required"}
      ]
    }
  }
}
```

A request with `"age": 12` gets status `422`:

```json
{
  "success": false,
  "error": {"code": "PREFLIGHT_FAILED", "message": "age must be 18 or more"}
}
```

## Check an uploaded file

With `type: file`, a rule takes only the kinds of files that you name (after 3.49.0):

```yaml
validations:
  required: [invoice]
  rules:
    - {field: invoice, type: file, accept: [.pdf, image/*]}
```

See [Uploaded files](/reference/workflow/validation#uploaded-files), and [Handle a file upload](/examples/file-upload) for a whole project.

## Skip a step

`skip` is the `if` of a workflow. The step does not run, and the run continues.

```yaml
validations:
  skip:
    - get('mode') == 'dry-run'     # one true line skips the step
```

A step that was skipped has no output: `output('id')` and `get('id')` give `nil`. `get()` does not read the request for the name of a step, so a caller cannot set the result of a step that did not run.

A value that the skipped step stores with `set('code', ...)` is not there either. Read it with `get('code', 'memory')`: a plain `get('code')` then reads a request field named `code`, and `kdeps validate` warns about it. See [get() reads a value that a skipped step stores](/reference/troubleshooting#get-reads-a-value-that-a-skipped-step-stores).

## Read a field that the rules checked

`required` and `rules` check the query and the body of the request. They do not look at headers. `get('priority')` looks in more places: when the query and the body have no `priority`, it gives a header named `priority`, and no rule checked that value.

When a `skip:` line or a later step decides by a request field, read the field with `get('priority', 'param')`. It reads the query and the body only, the same places that the rules check.

<div v-pre>

```yaml
validations:
  rules:
    - field: priority
      enum: [low, normal, high]
  skip:
    - get('priority', 'param') != nil    # not get('priority'): a header could set it
```

</div>

## Read next

- [Expressions](/workflow/expressions) - what you can write in `check` and `skip`
- [Error handling](/workflow/error-handling) - what happens when the action fails
- [Route restrictions](/workflow/route-restrictions) - one step for each route
- [Validation reference](/reference/workflow/validation) - every rule: `enum`, `pattern`, `minLength`, `minimum` and more
