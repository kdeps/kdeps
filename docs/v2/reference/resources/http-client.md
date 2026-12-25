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
    timeout: 30s                   # hard stop; returns an error, does not retry
    failOnError: false             # true: a 4xx/5xx fails the resource instead of returning a result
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
| `timeout` | string | no | executor default | Hard stop for the request, e.g. `30s`. A bare number counts seconds. Text that is not a duration fails the step |
| `failOnError` | bool | no | `false` | A non-2xx response becomes a resource error instead of a result, so `onError` runs. No response at all (refused, reset, timed out) is always an error |
| `saveTo` | string | no | - | Stream a 2xx body into this file; the result reports `savedTo` and `bytes` instead of the body |
| `retry` | object | no | - | `{maxAttempts, backoff, maxBackoff, retryOn}` - retry on the listed status codes |
| `cache` | object | no | - | `{ttl, key}` - presence enables response caching, key defaults to the method and URL |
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

An API that gives a list in pages needs one request for each page. `loop:` sends them, and the step's output is the list of the responses:

<div v-pre>

```yaml
# resources/pages.yaml
actionId: pages
flow:
  loop:
    while: "loop.index() == 0 || get('pages').data.next != nil"   # until there is no next page
    maxIterations: 50                                             # a limit, for safety
component:
  name: http_request
  with:
    url: https://api.example.com/items
    query:
      page: "{{ loop.count() }}"       # 1, 2, 3, ...
```

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [pages]
apiResponse:
  response:
    items: "{{ flatten(map(get('pages'), #.data.items)) }}"   # one list from all pages
```

</div>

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

`resource_defaults.http` in `~/.kdeps/config.yaml` can set [a default retry](/reference/advanced-config#default-retries-for-http_request) for all steps.

Without `retryOn`, kdeps retries on 429 and on each 5xx status. A misspelled key in `retry:`, `cache:` or `tls:` fails the step.

A request with no response (refused, reset, timed out) is also retried. Each attempt sends the full request body again.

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

By default, kdeps follows redirects. Set `followRedirects: false` to stop at the first 3xx and return it as the result.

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

Read the parsed body with `get('fetch').data`, the status with `get('fetch').statusCode`.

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

- [HTTP client examples](/reference/http-client-examples) - GitHub, Stripe, webhook, cached API examples
- [SQL resource](/workflow/resources/sql) - database operations
- [Unified API](/workflow/data-access) - data access patterns
