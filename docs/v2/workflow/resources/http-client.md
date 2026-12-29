# http_request component

The `http_request` component makes one outbound HTTP request and returns the status code, headers, raw body, and the parsed JSON body under `data`.

```text
component: http_request -> kdeps API tool -> HTTP request -> {statusCode, headers, body, data}
```

<div v-pre>

```yaml
# resources/fetch.yaml
actionId: fetch
component:
  name: http_request                 # a kdeps component
  with:
    method: GET  # or POST, PUT, PATCH, DELETE
    url: https://api.example.com/users
    query:  # added to the URL, encoded
      name: "{{ get('name') }}"
```

</div>

## Add it to a project

```bash
kdeps add http_request fetch
```

The command writes `resources/fetch.yaml` with each input as a line to fill in. It also adds `fetch` to the `requires:` list of the last step, so the new step runs first.

## Read the result

For a body of `{"name": "Ada"}`, a later step reads:

```yaml
# resources/response.yaml
flow:
  requires: [fetch]
apiResponse:
  response:
    name: get('fetch').data.name  # Ada: the parsed JSON body
    status: get('fetch').statusCode       # 200
    raw: get('fetch').body                # the body as text
```

A status of 400 or higher does not fail the step: check `statusCode`, or set `failOnError: true` to stop the run.

## Read next

- [http_request component reference](/reference/resources/http-client) - every key, option and detail
