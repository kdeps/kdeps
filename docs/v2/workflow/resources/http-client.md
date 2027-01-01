---
searchWords: call an api fetch something from an api get data from a url rest endpoint request post curl
---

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

With a `curl` command from the documentation of the API, write `kdeps add` in front of it: `kdeps add curl https://api.example.com/users -H "Authorization: Bearer KEY"`. See [Use an API from its documentation](/workflow/use-an-api) (a kdeps release after 3.48.0).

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

With `failOnError: true`, which `kdeps add` writes in a new step, a status of 400 or higher stops the run. Without it, the run goes on with a warning in the log: check `statusCode` in the next step.

## A list in pages

An API gives a long list in pages. `pages: true` gets the pages, up to 100 of them, and `data` is one list. When the list is longer, the output has `complete: false`:

```yaml
# resources/issues.yaml
actionId: issues
component:
  name: http_request
  with:
    url: https://api.github.com/repos/kdeps/kdeps/issues
    pages: true      # get('issues').data has every issue, get('issues').count their number
```

kdeps finds the next page by itself: a `Link` header, an address or a cursor in the body, or a page number. [All pages of a list](/reference/resources/http-client#all-pages-of-a-list) has the ways it knows and the keys for an API with its own way.

## Read next

- [http_request component reference](/reference/resources/http-client) - every key, option and detail
