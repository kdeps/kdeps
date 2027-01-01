# http_request component reference

This page lists every field and option. The [overview](/workflow/resources/http-client) shows what it does and a first example.


The `http_request` component makes one outbound HTTP request and returns the response: status code, status line, headers, raw body, and the parsed JSON body under `data` when the response is JSON.

It is a kdeps component from the `components` asset set. Call it with a `component:` resource. You do not install it. It calls the `http_request` tool of the kdeps API. This tool runs the native HTTP executor. kdeps rejects a workflow that uses `httpClient:` directly, as primary or in a `before:`/`after:` step.

It runs as a workflow step.

```d2
direction: right
call: "component: http_request" {shape: oval}
api: "POST /tools/http_request/call\nkdeps API"
conn: "~/.kdeps/config.yaml\nhttp_connections / identity.accounts"
exec: "HTTP executor\nretry, cache, TLS, redirects"
target: "outbound HTTP request"
out: "result map\nstatusCode, headers, body, data" {shape: oval}
call -> api
conn -> api: "connectionName / accountName"
api -> exec
exec -> target
exec -> out
```

## Configuration

<div v-pre>

```yaml
# resources/fetch.yaml
actionId: fetch
name: Fetch User
component:
  name: http_request               # from the components asset set; a components/http_request/ of your own wins
  with:
    method: GET                    # GET, POST, PUT, PATCH, DELETE (default GET)
    url: "https://api.example.com/users/{{ get('id') }}"
    query:                         # added to the URL, with the values encoded
      fields: name,email
    headers:
      Accept: application/json
    data:                          # request body, serialized as JSON (POST, PUT, PATCH)
      name: "{{ get('name') }}"
    timeout: 30s                   # the limit of one attempt; with retry: the request is sent again
    failOnError: true              # an answer such as 404 or 500 stops the run at this step
```

</div>

| Input | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `url` | string | yes | - | URL to request |
| `query` | object | no | - | Query parameters added to `url`. See [Query parameters](#query-parameters) |
| `method` | string | no | `GET` | `GET`, `POST`, `PUT`, `PATCH`, or `DELETE` |
| `headers` | object | no | - | Request headers as key-value pairs |
| `data` | any | no | - | Request body: JSON, or the format of the `Content-Type` header. See [Request body](#request-body) |
| `files` | object | no | - | Multipart form uploads: each key is a form field, each value a file path |
| `timeout` | string | no | [`30s`](/reference/advanced-config#built-in-time-limits) | Hard stop for the request, e.g. `30s`. A bare number counts seconds. Text that is not a duration fails the step |
| `failOnError` | bool | no | `false` | `true`: a non-2xx response is an error of the step, so the run stops there or `onError` runs. `false`: the step gives the response, and you read `statusCode`. `kdeps add http_request` writes `true`. See [A response that is an error](#a-response-that-is-an-error). No response at all (refused, reset, timed out) is always an error |
| `saveTo` | string | no | - | Stream a 2xx body into this file; the result reports `savedTo` and `bytes` instead of the body |
| `retry` | object | no | - | `{maxAttempts, backoff, maxBackoff, retryOn}` - retry on the listed status codes |
| `cache` | object | no | - | `{ttl, key}` - presence enables response caching, key defaults to the method, URL, headers and body |
| `pages` | bool, number or object | no | - | Gets every page of a list; `data` is then one list. See [All pages of a list](#all-pages-of-a-list) |
| `connectionName` | string | no | - | Named connection in `~/.kdeps/config.yaml` supplying auth and proxy |
| `accountName` | string | no | - | Named account under the agent identity; resolved as Basic Auth |
| `followRedirects` | bool | no | follow | `false` stops at the first 3xx |
| `tls` | object | no | - | `{insecureSkipVerify, certFile, keyFile, caFile}` |

## HTTP methods

<div v-pre>

```yaml
# GET
component:
  name: http_request
  with:
    method: GET
    url: "https://api.example.com/users/{{ get('id') }}"

# POST with a JSON body
component:
  name: http_request
  with:
    method: POST
    url: "https://api.example.com/users"
    headers:
      Content-Type: application/json
    data:
      name: "{{ get('name') }}"
      email: "{{ get('email') }}"

# PUT
component:
  name: http_request
  with:
    method: PUT
    url: "https://api.example.com/users/{{ get('id') }}"
    data:
      name: "{{ get('name') }}"

# DELETE
component:
  name: http_request
  with:
    method: DELETE
    url: "https://api.example.com/users/{{ get('id') }}"
```

</div>

## Query parameters

Give the parameters in `query:`. kdeps encodes the values, so text from a caller can have spaces, `&` or accents:

<div v-pre>

```yaml
component:
  name: http_request
  with:
    url: https://api.example.com/search
    query:
      q: "{{ get('q') }}"        # red shoes & hats -> q=red+shoes+%26+hats
      tag: [new, sale]           # a list repeats the name: tag=new&tag=sale
      page: "{{ get('page') }}"  # a missing value leaves the parameter out
```

</div>

A value that you write in `url:` goes out as written. kdeps encodes only the characters that no URL can hold, such as a space. Put `urlencode()` around a value there that can have an `&`.

### All pages of a list

An API gives a long list in pages: 30 items, and the rest on request. `pages: true` gets every page, and `data` is one list with the items of all of them:

<div v-pre>

```yaml
# resources/issues.yaml
actionId: issues
component:
  name: http_request
  with:
    url: https://api.github.com/repos/kdeps/kdeps/issues
    query:
      per_page: 100
    pages: true
```

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [issues]
apiResponse:
  response:
    count: "{{ get('issues').count }}"              # the number of items
    titles: "{{ map(get('issues').data, #.title) }}"
    whole: "{{ get('issues').complete }}"           # false: the list was cut, see below
```

</div>

kdeps reads each response and finds the list and the next page by itself. It knows these ways:

| The API | What kdeps looks for |
|---|---|
| Sends a `Link` header (GitHub, GitLab) | The address with `rel="next"` |
| Has the address of the next page in the body | `next`, `next_url`, `links.next`, `_links.next.href`, `paging.next`, `@odata.nextLink` and names like them |
| Has a cursor in the body | `next_cursor` (sent as `cursor`), `nextPageToken` (as `pageToken`), `next_page_token`, `next_token`, `paging.cursors.after` (as `after`) and names like them |
| Has the number of pages in the body | `total_pages`, `totalPages`, `page_count`, `last_page`: kdeps counts `page` up to it |
| Has neither, and `query:` has `offset`, `skip` or `start` | kdeps adds the number of items of each page, until a page is empty |
| Has neither, and `query:` has `page` | kdeps adds 1, until a page is empty |

The list is the body itself, or the value of `items`, `data`, `results`, `records`, `values` or a name like them, or the only list of the body. A body that says `has_more: false` or `last: true` ends the list.

When kdeps finds no list, or a `next` value that it cannot place, the step fails and the error names the key to set: `pages: the response has next: 2, and kdeps does not know which query parameter takes it. Set pages.next: next and pages.param to the name of that parameter`.

The same request goes out for each page: the method, the headers, the body and the login of `connectionName`. Only the address changes. The next page must be on the same host as the first.

#### When the API has its own way

Name the parts in a `pages:` block. Each path is the place of a value in the response, with dots: `data.items`, `meta.next`, `items[-1].id` (the last item).

<div v-pre>

```yaml
component:
  name: http_request
  with:
    url: https://api.stripe.com/v1/charges
    connectionName: stripe
    pages:
      items: data                # the list of each response
      next: data[-1].id          # the value that leads to the next page ...
      param: starting_after      # ... and the query parameter that takes it
      more: has_more             # stop when this is false
```

</div>

| Key | Description |
|---|---|
| `items` | Path of the list in each response. Default: kdeps finds it |
| `next` | Path of the value that leads to the next page. An address (`https://...`, `/v1/items?page=2`, `?page=2`) is followed. Another value needs `param` |
| `param` | The query parameter that takes the value of `next`. Without `next`, kdeps counts in it: pages (1, 2, 3, from the value in `query:`), or items when the name is `offset`, `skip` or `start` |
| `by` | `page` or `offset`: what `param` counts, when its name does not say it |
| `more` | Path of a value that is true while more pages exist |
| `max` | The most pages. Default `100` |
| `maxItems` | Stop when the list has this many items |
| `wait` | A pause between two pages, such as `500ms` |

`pages: 10` is `pages: true` with `max: 10`.

#### What you get

```json
{
  "statusCode": 200,
  "status": "200 OK",
  "headers": {"Content-Type": "application/json"},
  "data": [{"id": 1}, {"id": 2}, {"id": 3}],
  "count": 3,
  "pages": 2,
  "complete": true
}
```

`statusCode`, `status` and `headers` are of the last response. There is no `body`.

`complete` is `false` when the list is not whole, and `stopped` says why. The log has the same text as a warning:

| `stopped` | What happened |
|---|---|
| `the list has more than 100 pages: raise pages.max to get the rest` | The limit of `max` |
| `the list has more than the 50 items of pages.maxItems` | The limit of `maxItems` |
| `page 3 answered 502 Bad Gateway` | A page failed. `data` has the items of the pages before it, `statusCode` is 502 and `body` is the body of that response. With `failOnError: true` the step fails |
| `page 2 is the same as page 1: the API did not go to the next page (check pages.param)` | The API does not know the parameter that counts |

Test `complete` before you use a list as the whole list:

<div v-pre>

```yaml
validations:
  check:
    - get('issues').complete
  error:
    code: 502
    message: "The list of issues is not complete: {{ get('issues').stopped }}"
```

</div>

A page that answers 429 (too many requests) or a 5xx status is asked for again, 3 times in all, after the wait that the `Retry-After` header names. This also happens without [`retry:`](#retry), for a `GET`. A `POST` is sent again only with `retry:`.

`pages` does not go with `saveTo`. With [`cache:`](#response-caching), kdeps keeps the complete list.

A step with `pages:` needs no `loop:`. An API that kdeps does not read by itself, and that the keys above cannot describe, still works with a loop: `while: "loop.index() == 0 || get('pages')?.data?.next != nil"` and `query: {page: "{{ loop.count() }}"}`. The output is then the list of the responses.

## Request body

`data:` is the body. The `Content-Type` header selects its format. kdeps sends the header as you wrote it:

| `Content-Type` | Body |
|---|---|
| none, or a JSON type such as `application/vnd.api+json` | `data` as JSON |
| `application/x-www-form-urlencoded` | The entries of `data` as form fields; a list repeats the field |
| another type, such as `text/csv` or `application/xml` | `data` as written, when it is text |

```yaml
component:
  name: http_request
  with:
    method: POST
    url: https://api.example.com/import
    headers:
      Content-Type: text/csv
    data: |
      name,age
      Ann,31
```

## Authentication

Credentials belong in `~/.kdeps/config.yaml` as named connections, not inline in resource files or `workflow.yaml`. The component references them with `connectionName`.

```yaml
# ~/.kdeps/config.yaml
http_connections:
  stripe:
    auth:
      type: bearer
      token: "${STRIPE_SECRET_KEY}"
  internal-api:
    auth:
      type: basic
      username: "${API_USER}"
      password: "${API_PASS}"
  analytics:
    auth:
      type: api_key
      key: X-API-Key              # header name
      value: "${ANALYTICS_KEY}"
  oauth:
    auth:
      type: oauth2
      token: "${OAUTH2_ACCESS_TOKEN}"   # a fixed token: kdeps sends it as is
  oauth-refresh:
    auth:
      type: oauth2
      tokenUrl: https://auth.example.com/oauth/token   # kdeps gets the token here
      clientId: "${OAUTH_CLIENT_ID}"
      clientSecret: "${secret:oauth_client_secret}"
      refreshToken: "${secret:oauth_refresh_token}"   # leave out: client_credentials grant
      scopes: [read]                                  # optional
  via-proxy:
    proxy: "http://${PROXY_USER}:${PROXY_PASS}@proxy.corp:8080"
    auth:
      type: bearer
      token: "${API_TOKEN}"
```

<div v-pre>

```yaml
component:
  name: http_request
  with:
    method: GET
    url: "https://api.stripe.com/v1/charges"
    connectionName: stripe        # auth + proxy from http_connections.stripe
```

</div>

A name that is not in `http_connections` stops the step, and `kdeps validate` reports it. No request goes out without its credentials.

`accountName` is a lighter alternative for services the agent authenticates with as itself, using a named account from the agent's [identity](/reference/advanced-config#agent-identity). It resolves as Basic Auth. If you set both, `connectionName` has priority.

```yaml
# ~/.kdeps/config.yaml
identity:
  accounts:
    crm:
      username: "${CRM_USER}"
      password: "${CRM_PASS}"
```

<div v-pre>

```yaml
component:
  name: http_request
  with:
    method: GET
    url: "https://crm.example.com/contacts"
    accountName: crm             # Basic Auth from the agent identity's crm account
```

</div>

### `http_connections` fields (in `~/.kdeps/config.yaml`)

| Field | Type | Description |
|---|---|---|
| `auth.type` | string | `basic`, `bearer`, `api_key`, or `oauth2` |
| `auth.username` | string | Basic auth username |
| `auth.password` | string | Basic auth password |
| `auth.token` | string | Bearer / OAuth2 token |
| `auth.key` | string | API key header name |
| `auth.value` | string | API key header value |
| `proxy` | string | Proxy URL (may include `user:pass@`) |

## File upload, download and failing on errors

`files:` sends a `multipart/form-data` body: each key is a form field, each value the path of the file to upload. `data:` holds the text fields of the same form. `saveTo:` streams a 2xx response into a file instead of memory. `failOnError: true` turns a non-2xx response into a resource error instead of a result to inspect. A request with no response is always an error. Then the resource's `onError` can retry or fall back.

<div v-pre>

```yaml
# resources/upload.yaml - multipart upload (e.g. a Whisper API)
component:
  name: http_request
  with:
    method: POST
    url: https://api.openai.com/v1/audio/transcriptions
    headers:
      Authorization: "Bearer {{ env('OPENAI_API_KEY') }}"
    files:
      file: "{{ get('audioPath') }}"   # field name -> file path, uploaded with its base name
    data:
      model: whisper-1                 # text fields of the same form
      language: "{{ get('lang') }}"
    failOnError: true                  # 4xx/5xx fails the resource with the status and body
```

```yaml
# resources/download.yaml - fetch a file once
validations:
  skip:
    - "fileExists('/data/models/model.bin')"
component:
  name: http_request
  with:
    method: GET
    url: https://example.com/model.bin
    saveTo: /data/models/model.bin     # parent dirs created; written to .part then renamed
    timeout: 900s
```

</div>

With `saveTo`, the result is `{statusCode, status, headers, savedTo, bytes}` instead of `body`/`data`. A non-2xx response is not saved and comes back as a normal result, or an error with `failOnError`.

## Retry

Retries use exponential backoff: attempt 1 immediately, then a wait of `backoff`, then twice that wait each time, up to `maxBackoff`. When the response has a `Retry-After` header with a longer wait, kdeps uses that wait, up to `maxBackoff` (one minute without it).

<div v-pre>

```yaml
component:
  name: http_request
  with:
    method: GET
    url: "https://api.example.com/data"
    retry:
      maxAttempts: 3          # total attempts, including the first (default 3)
      backoff: 1s             # initial delay; doubles each retry (default 1s)
      maxBackoff: 30s         # ceiling on the delay
      retryOn: [429, 500, 502, 503, 504]   # status codes to retry
```

</div>

`resource_defaults.http` in `~/.kdeps/config.yaml` can set [a default retry](/reference/advanced-config#default-retries-for-http-request) for all steps.

Without `retryOn`, kdeps retries on 429 and on each 5xx status. A misspelled key in `retry:`, `cache:` or `tls:` fails the step.

A request with no response (refused, reset, timed out) is also retried. Each attempt sends the full request body again. After a timeout, the server can have done the first request: do not set `retry:` on a `POST` that makes a payment or a record, unless the service takes an idempotency key.

## Response caching

Presence of the `cache:` block enables caching in the process memory store, shared across component calls.

<div v-pre>

```yaml
component:
  name: http_request
  with:
    method: GET
    url: "https://api.example.com/static-data"
    cache:
      ttl: 5m                    # how long a response is reused
      key: "static-data-cache"   # optional; see below
```

</div>

`ttl` is a duration such as `30s`, `5m`, `1h` or `7d`. When it is over, the next call sends the request again and caches the new response. Without `ttl`, kdeps reuses the response until the process stops. A `ttl` that is not a duration fails the step before the request is sent.

Without `key`, two calls share a response when they have the same method, URL, headers and body. A header with a new value in each call, such as a request ID, thus stops the reuse. Set a `key` then. With `key`, all calls that use the key share a response, also when their headers or data are different.

A failed response (status 400 or higher) is not cached. The next call sends the request again.

## TLS

<div v-pre>

```yaml
# Skip certificate verification - development only
component:
  name: http_request
  with:
    method: GET
    url: "https://self-signed.example.com"
    tls:
      insecureSkipVerify: true

# Client certificates
component:
  name: http_request
  with:
    method: GET
    url: "https://internal.example.com"
    tls:
      certFile: "/certs/client.pem"
      keyFile: "/certs/client-key.pem"
      caFile: "/certs/ca.pem"
```

</div>

`caFile` adds a certificate authority to those of the system. Use it for a server with a certificate from a private authority. `certFile` and `keyFile` go together.

## Redirects

By default, kdeps follows redirects. Set `followRedirects: false` to stop at the first 3xx and return it as the result. On a redirect to another host, kdeps does not send the `Authorization` header again. This is also true for the login of a `connectionName`, and for each header of your own, such as `X-Api-Key`. Only standard headers, such as `Accept` and `Content-Type`, go to the new host.

kdeps 3.48.0 and older send a header of your own, and the key of an `api_key` connection, to the new host. With those, set `followRedirects: false` for a service that takes its key that way.

`http_request` calls each address that you give it, also `localhost` and the private addresses of your network. Do not take `url:` from a request. To limit the hosts of a workflow, set [`allowedHosts`](/reference/workflow/configuration).

<div v-pre>

```yaml
component:
  name: http_request
  with:
    method: GET
    url: "https://api.example.com/redirect"
    followRedirects: false       # return the first 3xx instead of following it
```

</div>

## Output

```json
{
  "statusCode": 200,
  "status": "200 OK",
  "headers": {"Content-Type": "application/json"},
  "body": "{\"name\":\"Ada\"}",
  "data": {"name": "Ada"}
}
```

| Key | Type | Description |
|-----|------|-------------|
| `statusCode` | integer | HTTP status code |
| `status` | string | Status line, e.g. `200 OK` |
| `headers` | object | Response headers |
| `body` | string | Response body. Text in another charset is converted to UTF-8 |
| `data` | any | Parsed body when it is JSON; absent otherwise |
| `savedTo` | string | File the body was streamed into (`saveTo`) |
| `bytes` | integer | Bytes written (`saveTo`) |
| `count`, `pages`, `complete`, `stopped` | | With `pages:`. `data` is then the list of all items. See [What you get](#what-you-get) |

Read the parsed body with `get('fetch').data`, the status with `get('fetch').statusCode`.

These are all fields of the result. `kdeps validate` gives an error for another name after `get('fetch')`, such as `get('fetch').boddy` or `get('fetch').title`: the fields of the body are below `data`, as in `get('fetch').data.title`.

### Response accessors

Resource-specific accessors read the same result:

<div v-pre>

```yaml
# resources/fetch.yaml runs first; this resource reads it
before:
  - set('response_body', http.responseBody('fetch'))            # body only
  - set('content_type', http.responseHeader('fetch', 'Content-Type'))
  - set('is_success', get('fetch').statusCode >= 200 && get('fetch').statusCode < 300)
```

</div>

See [Unified API](/reference/workflow/data-access#resource-specific-accessors) for details.

## Error handling

### A response that is an error

A server that answers 404 or 500 did answer, so the step has a result: the status and the error page of the server. `failOnError` says what the step does with it:

| `failOnError` | An answer of 400 or higher |
|---|---|
| `true` | The step fails: `HTTP 404 Not Found from GET https://api.example.com/users/7: ...`. The run stops there, or [`onError`](/reference/workflow/error-handling) runs. `kdeps add http_request` writes this in a new step |
| `false` | The step gives the answer. Read `get('fetch').statusCode` and decide |
| not set | The same as `false`, and `kdeps run` logs the warning `A request got an error status and the run went on`. A failed case of `kdeps test` shows it as a note |

Set `failOnError: true` unless a later step reads `statusCode`. Without it, the next step reads an error page as if it were your data.

For an HTML error page, the error shows the title of the page and not the whole page. The body of an API, as text or JSON, stays in the error.

### A check before the request

Use preflight checks to validate before making requests:

<div v-pre>

```yaml
validations:
  check:
    - get('user_id') != ''      # false: stop before the request with the error below
  error:
    code: 400
    message: "user_id is required"

component:
  name: http_request
  with:
    method: GET
    url: "https://api.example.com/users/{{ get('user_id') }}"
    connectionName: myapi        # auth + proxy from the myapi connection in ~/.kdeps/config.yaml
```

</div>

## See also

- [SQL resource](/workflow/resources/sql) - database operations
- [Unified API](/workflow/data-access) - data access patterns
