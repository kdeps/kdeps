# API response resource

`apiResponse:` builds the HTTP response that a workflow sends back to the caller. It is the last resource in the chain: the one that [`targetActionId`](/reference/glossary#targetactionid) in `workflow.yaml` names.

```text
request -> resources (requires: order) -> apiResponse -> HTTP response
```

```yaml
# resources/respond.yaml
actionId: respond
flow:
  requires: [answer]                    # runs after answer
apiResponse:
  success: true
  response:
    answer: get('answer').message.content  # the reply text
  headers:
    Content-Type: application/json
```

The caller gets the keys of `response:` under `data`:

```json
{
  "success": true,
  "data": { "answer": "Hi there!" },
  "meta": { "requestID": "1d320b40-...", "timestamp": "..." }
}
```

A value that starts with `get(` is an expression. For other calls, such as `input('q')`, write <span v-pre>`"{{ input('q') }}"`</span>. `kdeps validate` gives a warning for a call with no braces. See [A value with no braces](/workflow/expressions#a-value-with-no-braces).

To answer with a picture, a sound or a PDF, name the file: `file: out/report.pdf`. The caller gets the file in place of the JSON.

## Read next

- [API response resource reference](/reference/resources/api-response) - every key, option and detail
- [Error handling](/workflow/error-handling) - what the caller gets when a resource fails
