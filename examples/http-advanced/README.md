# Advanced HTTP Client Features

This example demonstrates advanced HTTP client capabilities in kdeps:

## 🚀 Advanced Features

### 🔐 **Authentication**
- **Bearer Token**: Automatic `Authorization: Bearer <token>` headers
- **API Key**: Custom header-based API key authentication
- **Basic Auth**: Username/password with base64 encoding
- **OAuth2**: Token-based authentication (extensible)

### 🔄 **Retry Logic**
- **Exponential Backoff**: Configurable retry delays
- **Status Code Retries**: Retry on specific HTTP status codes (5xx, 429, etc.)
- **Max Attempts**: Configurable retry limits
- **Backoff Limits**: Maximum delay caps

### 💾 **Response Caching**
- **Memory Caching**: Fast in-memory response caching
- **TTL Support**: Time-based cache expiration
- **Custom Keys**: Configurable cache keys

### 🌐 **Advanced Configuration**
- **Proxy Support**: HTTP/SOCKS proxy configuration
- **TLS Configuration**: Custom certificates and verification
- **Redirect Control**: Follow or reject redirects
- **Timeout Management**: Per-request timeouts

## 📋 API Endpoints

Start the example:

```bash
kdeps run examples/http-advanced --dev
```

### GET /api/v1/http-demo

Two calls run: `https://httpbin.org/bearer` with a Bearer token (kept for 5 minutes, with retries on server errors), and `https://httpbin.org/get` with the TLS and redirect settings.

```bash
curl "http://localhost:16395/api/v1/http-demo" \
  -H "Authorization: Bearer $(kdeps config --token)"
```

The reply has the full result of each call. A call that did not run for this method is `null`:

```json
{
  "success": true,
  "data": {
    "authenticated_call": {
      "statusCode": 200,
      "status": "200 OK",
      "headers": {"Content-Type": "application/json"},
      "body": "{\"authenticated\": true, \"token\": \"your-bearer-token-here\"}",
      "data": {"authenticated": true, "token": "your-bearer-token-here"}
    },
    "proxy_tls_call": {"statusCode": 200, "status": "200 OK", "data": {}},
    "api_key_call": null,
    "summary": {"total_calls": 2, "timestamp": "2026-01-15T10:30:00Z", "workflow_version": "1.0.0"}
  }
}
```

`body` is the text of the answer and `data` is the same answer as JSON.

### POST /api/v1/http-demo

One call runs: a JSON body to `https://httpbin.org/post`, with the key in the `X-API-Key` header and more retries.

```bash
curl -X POST "http://localhost:16395/api/v1/http-demo" \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{}'
```

The reply has `api_key_call` with the answer of httpbin (it repeats the body and the headers that it got), and `null` for the two GET calls.

### Another token and key

The token and the key are placeholders. To see another value, give a query parameter:

```bash
curl "http://localhost:16395/api/v1/http-demo?api_token=made-up-token" \
  -H "Authorization: Bearer $(kdeps config --token)"
```

**Use a made-up value only.** httpbin.org is a public service, and an address with a query parameter stays in logs. Keep a real token in a named connection (see below) or with `kdeps secret set`.

The Bearer call keeps its answer for 5 minutes for each token.

## ⚙️ Configuration Examples

The `http_request` component takes the request as component inputs. Reusable
credentials belong in a named connection in `~/.kdeps/config.yaml`; reference it
with `connectionName` and the executor applies the auth headers.

### Bearer Token Authentication
```yaml
component:
  name: http_request
  with:
    url: "https://httpbin.org/bearer"
    connectionName: httpbin       # auth: bearer in http_connections.httpbin
```

Or set the header directly for a one-off token:
```yaml
component:
  name: http_request
  with:
    url: "https://httpbin.org/bearer"
    headers:
      Authorization: "Bearer {{ get('api_token') }}"
```

### API Key Authentication
```yaml
component:
  name: http_request
  with:
    url: "https://httpbin.org/post"
    connectionName: partner_api   # auth: api_key with header name and value
```

### Advanced Retry Configuration
```yaml
component:
  name: http_request
  with:
    url: "https://httpbin.org/get"
    retry:
      maxAttempts: 5
      backoff: 500ms                # Initial delay
      maxBackoff: 10s               # Maximum delay
      retryOn: [429, 500, 502, 503] # Status codes to retry
```

### Response Caching
```yaml
component:
  name: http_request
  with:
    url: "https://httpbin.org/get"
    cache:
      ttl: 5m
```

kdeps makes the key from the request and its headers. A `key:` of your own replaces that: then every caller gets the same answer. Do not set one on a call that carries the token of a caller.

### Proxy and TLS Configuration
```yaml
component:
  name: http_request
  with:
    url: "https://httpbin.org/get"
    connectionName: corporate-proxy # proxy set on the connection in config.yaml
    followRedirects: false
    tls:
      insecureSkipVerify: false
      caFile: "/path/to/ca.crt"
```

## 🧪 Retry test

Change a URL in `resources/` to an address that does not answer, start the example again, and send the request. kdeps tries the call again, as `retry:` says, before the step fails.

## 🚀 Performance Benefits

- **Caching**: Reduces API calls and improves response times
- **Retries**: Automatic recovery from transient failures
- **Connection Reuse**: Efficient HTTP client pooling
- **Timeout Management**: Prevents hanging requests

## 🔒 Security Features

- **Token Masking**: Sensitive headers are redacted in logs
- **TLS Verification**: Configurable certificate validation
- **Proxy Support**: Enterprise proxy compatibility
- **Header Sanitization**: Safe header value handling

## 📊 What a call returns

Each `http_request` step gives these fields to the next step:

- `statusCode` and `status`
- `headers` of the answer
- `body` (the text) and `data` (the same answer as JSON, when it is JSON)

The log of `kdeps run` has one line for each step with the time that it took.
