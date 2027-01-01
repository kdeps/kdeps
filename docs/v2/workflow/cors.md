# CORS configuration

CORS controls which browser origins can call your API. Set it inside the `cors:` block under `apiServer:`. If there is no `cors:` block, kdeps accepts all origins, without credentials. See [A route with no token](#public-routes) for what this lets another website do. The `allowOrigins` list also names the origins that may open a WebSocket through the [web server](/reference/deploy/webserver#websocket-support).

The [MCP endpoint](/reference/workflow/input-sources#mcp-server) is the exception. Without a `cors:` block, it refuses a request from a web page of another origin with a `403`. To let a web page call it, name the origin of the page in `allowOrigins`.

## Basic configuration

```yaml
# workflow.yaml
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 16395
    routes:
      - path: /api/v1/chat
        methods: [POST]
    cors:
      allowOrigins:
        - http://localhost:5173      # your web page in development
        - https://myapp.com
      allowMethods:
        - GET
        - POST
        - OPTIONS
      allowHeaders:
        - Content-Type
        - Authorization
      allowCredentials: true
      maxAge: "24h"
```

## Configuration fields

| Field | Type | Description |
|-------|------|-------------|
| `allowOrigins` | array | List of allowed origin domains. Use `"*"` for all origins (default: `["*"]`). |
| `allowMethods` | array | List of HTTP methods allowed for CORS requests. Must be one of: `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`, `HEAD`. Default: all common methods. |
| `allowHeaders` | array | List of request headers allowed in CORS requests (e.g., `Content-Type`, `Authorization`). Default: `Content-Type`, `Authorization`, `X-Api-Key`, `Accept`, `X-Requested-With`, `X-Session-Id`, `Idempotency-Key`. A list of your own replaces the default, so include `Authorization` or `X-Api-Key` in it. |
| `exposeHeaders` | array | List of response headers exposed to clients (e.g., `X-Request-Id`). Default: `X-Request-Id`, `Retry-After`, `Idempotent-Replayed`, `Location`. |
| `allowCredentials` | boolean | Allows credentials (e.g., cookies, HTTP authentication) in CORS requests (default: `false`). Needs origins by name: with `"*"` in `allowOrigins`, kdeps turns it off. The API token in a header is not a credential in this sense and works without it. |
| `maxAge` | string | How long a browser may keep a preflight answer (e.g., `"24h"`, `"10m"`). Unset: the browser's own default, 5 seconds in most browsers. |

## Common scenarios

### Default behavior

By default, kdeps accepts all origins, without credentials (cookies). This suits local development, where the frontend (e.g. Vite on `:5173`) runs on a different port than the API (kdeps on `:16395`).

kdeps compares the `Origin` of the request with your `allowOrigins` list, and answers with that origin in `Access-Control-Allow-Origin`.

### A route with no token {#public-routes}

::: warning Another website can use an agent on your computer
`hostIp: "127.0.0.1"` keeps other computers out. It does not keep out a web page that you open in your browser. If a route has `public: true` and there is no `cors:` block, such a page can send requests to your agent and read the answers.
:::

Name your own page in `allowOrigins`:

```yaml
# workflow.yaml
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 16395
    cors:
      allowOrigins: [http://localhost:16395]   # only this page
```

- Another page cannot read an answer.
- After 3.48.0 (in the nightly build), kdeps also refuses a `POST`, `PUT`, `PATCH` or `DELETE` of another page with `403`, and runs no step.
- In 3.48.0 and before, a page can still send a `POST` as `text/plain`: the steps run, and only the answer is hidden. For a step that changes data, add this check:

```yaml
# resources/save.yaml
validations:
  methods: [POST]
  check:
    - default(get('Content-Type', 'header'), '') startsWith 'application/json'
  error:
    code: 400
    message: send JSON
```

A page that kdeps serves itself always passes, and so does a program that is no browser (it sends no `Origin`). So CORS is not a login. For a route that other computers can reach, use a [token](/reference/security#authentication).

### Production: specific origins

For production, limit the origins to specific domains:

```yaml
# workflow.yaml
deploy:
  apiServer:
    cors:
      allowOrigins:
        - https://myapp.com
        - https://admin.myapp.com
      allowMethods: [GET, POST]
      allowHeaders: [Content-Type, Authorization]
      allowCredentials: true
      maxAge: "24h"
```

`http://localhost:5173` and `https://myapp.com` are two origins. To use one file for development and production, put both in the list.

## How CORS works

1. **Simple Requests**: For simple requests (GET, POST with certain content types), the browser sends the request directly with an `Origin` header. If the origin is not in the list, the browser hides the answer, and kdeps refuses a change: see [A route with no token](#public-routes).

2. **Preflight Requests**: For complex requests (PUT, DELETE, custom headers), the browser first sends an OPTIONS request (preflight). This request checks if the server accepts the real request.

3. **Response Headers**: The server responds with CORS headers:
   - `Access-Control-Allow-Origin`: the origins that the server accepts
   - `Access-Control-Allow-Methods`: the HTTP methods that the server accepts
   - `Access-Control-Allow-Headers`: the headers that the browser can send
   - `Access-Control-Expose-Headers`: the response headers that the browser can read
   - `Access-Control-Allow-Credentials`: if the server accepts credentials
   - `Access-Control-Max-Age`: How long to cache preflight responses

## Best practices

### Security

- **Restrict Origins in Production**: Use specific domains in `allowOrigins` instead of `"*"` to enhance security.
- **Limit Methods and Headers**: Accept only the HTTP methods and headers that your API needs. This makes the attack surface smaller.
- **Use HTTPS**: Always use HTTPS in production to protect credentials and data in transit.

### Performance

- **Set Appropriate MaxAge**: Set `maxAge` (e.g., `"1h"`) so that the browser does not send a preflight before each request.
- **Minimize Exposed Headers**: Expose only headers that clients need.

### Compatibility

- **Disable Credentials When Possible**: Set `allowCredentials: false` if your API needs no cookies.
- **Handle Preflight Requests**: kdeps answers `OPTIONS` itself. You do not add it to `methods` of a route.

## Troubleshooting

### CORS errors in browser

If you see CORS errors in the browser console:

1. **Verify Origins**: Make sure your frontend origin is in the `allowOrigins` list.
2. **Check Methods**: Make sure that the HTTP method is in `allowMethods`.
3. **Check Headers**: Verify custom headers are in `allowHeaders`.
4. **Credentials Mismatch**: If you use credentials, make sure that `allowCredentials: true` is set and the origins are not `"*"`.

### Common error messages

- **"No 'Access-Control-Allow-Origin' header"**: Origin not in `allowOrigins`.
- **`this web page is not in cors.allowOrigins`** (403): the same cause, for a `POST`, `PUT`, `PATCH` or `DELETE`.
- **"Method not allowed"**: HTTP method not in `allowMethods`.
- **"Header not allowed"**: Custom header not in `allowHeaders`.
- **"Credentials not allowed"**: The request uses credentials with a wildcard origin (`"*"`).

## See also

- [Workflow configuration](/workflow/configuration) - Full workflow settings reference
- [API server settings](/reference/workflow/configuration#api-server) - Complete API server configuration
- [WebServer mode](/deploy/webserver) - Serving static files and proxying
