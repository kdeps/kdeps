# CORS configuration

CORS controls which browser origins can call your API. Set it inside the `cors:` block under `apiServer:`. If there is no `cors:` block, kdeps accepts all origins, without credentials. The `allowOrigins` list also names the origins that may open a WebSocket through the [web server](/reference/deploy/webserver#websocket-support).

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
        - http://localhost:16395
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

```yaml
# Default behavior (no config needed)
cors:
  allowOrigins: ["*"]
```

### Production: specific origins

For production, limit the origins to specific domains:

```yaml
# workflow.yaml
cors:
  allowOrigins:
    - https://myapp.com
    - https://www.myapp.com
    - https://admin.myapp.com
  allowMethods:
    - GET
    - POST
    - PUT
    - DELETE
  allowHeaders:
    - Content-Type
    - Authorization
    - X-Requested-With
  exposeHeaders:
    - X-Request-Id
    - Retry-After
  allowCredentials: true
  maxAge: "24h"
```

### Multiple environments

You can configure different CORS settings for different environments:

```yaml
# Development
cors:
  allowOrigins:
    - http://localhost:16395
  allowCredentials: true

# Production
cors:
  allowOrigins:
    - https://myapp.com
  allowCredentials: true
  maxAge: "24h"
```

## How CORS works

1. **Simple Requests**: For simple requests (GET, POST with certain content types), the browser sends the request directly with an `Origin` header.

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
- **"Method not allowed"**: HTTP method not in `allowMethods`.
- **"Header not allowed"**: Custom header not in `allowHeaders`.
- **"Credentials not allowed"**: The request uses credentials with a wildcard origin (`"*"`).

## Example: full configuration

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: cors-example
  version: "1.0.0"
  targetActionId: apiHandler

deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 16395
    routes:
      - path: /api/v1/data
        methods: [GET, POST, PUT, DELETE]
    cors:
      allowOrigins:
        - https://myapp.com
        - https://admin.myapp.com
      allowMethods:
        - GET
        - POST
        - PUT
        - DELETE
        - OPTIONS
      allowHeaders:
        - Content-Type
        - Authorization
        - X-Requested-With
        - X-API-Key
      exposeHeaders:
        - X-Request-Id
        - Retry-After
      allowCredentials: true
      maxAge: "24h"
```

## See also

- [Workflow configuration](/workflow/configuration) - Full workflow settings reference
- [API server settings](/reference/workflow/configuration#api-server) - Complete API server configuration
- [WebServer mode](/deploy/webserver) - Serving static files and proxying
