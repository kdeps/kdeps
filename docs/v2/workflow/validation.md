---
searchWords: status code error message wrong input bad request 400 422 reject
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

## Skip a step

`skip` is the `if` of a workflow. The step does not run, and the run continues.

```yaml
validations:
  skip:
    - get('mode') == 'dry-run'     # one true line skips the step
```

Read the output of a step that can be skipped with `output('id')`, not with `get('id')`:

- `output('id')` gives `nil` when the step did not run.
- `get('id')` then looks in the request. It gives a query value, a body field or a header named `id`, so a caller can set the result of the step.

`kdeps validate` warns about such a `get()`. See [get() reads a step that can be skipped](/reference/troubleshooting#get-reads-a-step-that-can-be-skipped).

## Read next

- [Expressions](/workflow/expressions) - what you can write in `check` and `skip`
- [Error handling](/workflow/error-handling) - what happens when the action fails
- [Route restrictions](/workflow/route-restrictions) - one step for each route
- [Validation reference](/reference/workflow/validation) - every rule: `enum`, `pattern`, `minLength`, `minimum` and more
