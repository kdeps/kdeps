---
searchWords: require a token revoke token client tokens rate limit requests per minute
---

# Security reference

To put an agent on the internet, start with the list in [Check who can use it](/deploy/online#_1-check-who-can-use-it). This page explains each part.

Each request goes through a chain of gates before it gets to the workflow DAG. Each gate can reject the request with a specific status code. This applies when you configure an `apiServer`.

```d2
direction: down

A: incoming request {shape: oval}
B: "rate limit\n429 when the client has no request left"
C: "auth check\n401 if Bearer / X-Api-Key wrong or missing"
D: "body size check\n413 if body exceeds maxBodyBytes"
E: "concurrency cap\n503 if over maxConcurrent in-flight requests"
F: workflow DAG {shape: oval}

A -> B -> C -> D -> E -> F
```

## Authentication

The API needs a token: kdeps refuses to start the API server without one. Each request sends it in `Authorization: Bearer <token>` or in `X-Api-Key: <token>`.

| Address | Token |
|---|---|
| The API routes, `/mcp`, `/a2a` | The API token, or [a token for each client](#a-token-for-each-client) |
| A route with [`public: true`](#public-routes), the pages of `webServer` | None |
| `/health` | None |
| `/_kdeps/*` (management) | `KDEPS_MANAGEMENT_TOKEN`: see [Management API](./management-api.md) |
| The address in `meta.feedback` of an answer, with [`feedback: true`](/workflow/feedback) | None. It has a random ID that only the caller of that answer gets, and it only takes a rating of that answer. |

[`kdeps run --share`](/workflow/share) gives each person who opens its link a token that ends when kdeps stops (in a release after 3.49.0).

The [kdeps API](/reference/glossary#kdeps-api) is a separate loopback listener (`KDEPS_API_TOKEN`). It does not use these tokens.

### Public routes

Routes that serve a browser frontend can disable bearer auth with
`public: true`. A static page cannot keep a secret. All data in the JS is
public:

```yaml
# workflow.yaml
deploy:
  apiServer:
    routes:
      - path: /api/v1/chat
        methods: [POST]
        public: true   # no token needed for credential-less requests
      - path: /api/v1/admin
        methods: [POST]  # token still required here
```

Name the page in [`cors.allowOrigins`](/workflow/cors#public-routes). If not, each website that you open in your browser can call a public route, also on `127.0.0.1`.

Requests with no credentials pass. kdeps validates a token if the request has
one, so a wrong `Authorization` header always gets 401. In merged API+Web mode,
the `webServer` routes are always public, because browser navigation cannot
send a header. But paths of an API route always need authentication, unless
you mark them `public: true`.

The paths of [MCP and A2A](/reference/workflow/input-sources#mcp-server) always need a token, because they run each route.

::: warning kdeps 3.48.0 and older: MCP and A2A with a web page
When `webServer` has a page on `/` and the same port as the API, `/mcp` and `/a2a` ask for no token. Everyone who can reach the port can run each `POST` route. This is corrected in 3.49.0. With 3.48.0 or older, give `webServer` a `portNum` of its own, or remove `mcp:` and `a2a:`.
:::

Set the token in `~/.kdeps/config.yaml` (machine-local, never committed):

```yaml
# ~/.kdeps/config.yaml
api_auth_token: "your-secret-token"
```

Or with an environment variable:

```bash
export KDEPS_API_AUTH_TOKEN="your-secret-token"
```

No `auth:` block in `workflow.yaml`. The token is never stored in the workflow file.

### A token for each client

`api_auth_token` is one token for everybody. Give each user or program its own when several call the agent. Then you can see who calls, count the rate limit for each one by itself (the numbers are the same for all), and take one token away without a change for the others.

```bash
kdeps config --add-client billing-app   # makes a token, saves it, prints it
```

```yaml
# ~/.kdeps/config.yaml
api_clients:
  billing-app: "5f1c..."
  alice: "${ALICE_TOKEN}"
```

A container has no `config.yaml`: set `KDEPS_API_CLIENTS="billing-app=5f1c...,alice=9ab0..."` at runtime. Restart `kdeps run` after a change. To take a token away, remove its line.

- The client sends its token as it would the main one. The main token still works, and has no client name.
- [Rate limits](#rate-limiting) count per client, not per IP. [Idempotency keys](#idempotency-keys) of two clients are separate.
- `info('client')` is the name. The run log shows it as `client:`.

A step can serve some clients only:

```yaml
# resources/refund.yaml
validations:
  check:
    - info('client') in ['billing-app', 'alice']
  error:
    code: 403
    message: this client cannot make refunds
```

### Sign-in link of a page

In a terminal, `kdeps run --dev` prints a link that opens the page of the project signed in. The link has a code, not the token. The page sends the code to `POST /_kdeps/sign-in` and gets the API token.

- The code works once, for 10 minutes. A link that stays in the browser history is of no use after that.
- The code is after the `#` of the link. A browser does not send that part to a server, so it is in no access log.
- Only the page of this server, open on the same computer, can use the code. kdeps refuses a different computer, a different website and a request that comes through a proxy.
- Without `--dev`, or when the output goes to a file, there is no link and the path does not exist.

A static page of your own gets the link too, if its `index.html` calls `/_kdeps/sign-in`. The page of a new project (`public/index.html`) shows how.

## Trusted proxies

kdeps ignores `X-Forwarded-For` and `X-Real-IP` unless the direct TCP peer matches an entry in `trustedProxies`. This prevents clients from spoofing their IP for rate limiting and request context. Configure CIDRs or exact IPs for your load balancer or ingress.

```yaml
# workflow.yaml
deploy:
  apiServer:
    trustedProxies:
      - "10.0.0.0/8"
      - "172.16.0.0/12"
      - "192.168.0.0/16"
```

Each proxy adds the address it saw to the end of `X-Forwarded-For`. The client IP is the last entry that is not in `trustedProxies`, so list every proxy of yours. An entry before that one is text the client sent.

Without `trustedProxies`, kdeps uses the address of the TCP peer only. Behind a proxy, all callers then have the address of the proxy and share one [rate limit](#rate-limiting). For Caddy or nginx on the same server, write `trustedProxies: ["127.0.0.1"]`. When you configure `apiServer` and `webServer`, kdeps merges the entries from both blocks for rate limiting and request IP context.

## Security headers

Both `apiServer` and `webServer` responses include defensive HTTP headers on every response:

- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `Referrer-Policy: strict-origin-when-cross-origin`
- `Permissions-Policy: camera=(), microphone=(), geolocation=()`
- `Strict-Transport-Security: max-age=31536000; includeSubDomains` (TLS only)

`Permissions-Policy` tells the browser to refuse the camera, the microphone and the location to every page. A page of your own that records speech or takes a photo needs the feature back. List it in `deploy.webServer.permissions`:

```yaml
# workflow.yaml
deploy:
  webServer:
    permissions: [microphone]   # camera, microphone, geolocation
    routes:
      - path: /
        serverType: static
        publicPath: ./public
```

The header then has `microphone=(self)`: the pages of this address can ask for the microphone, and a frame from another address cannot. The browser still asks the person for permission. A browser gives the microphone and the camera only to `localhost`, `127.0.0.1` or an HTTPS address. Start kdeps again after a change to this key.

`apiServer` also sets a strict `Content-Security-Policy` (`default-src 'none'; frame-ancestors 'none'; base-uri 'none'`) on JSON API responses. `webServer` omits CSP so proxied apps (Streamlit, Gradio, SPAs) are not blocked.

### webServer-only mode

When you configure only `webServer` (no `apiServer`), kdeps does not enforce bearer auth. If static files and app proxies bind to `0.0.0.0`, all clients can read them. To prevent this, add an ingress with auth. You can still set `rateLimit`, `maxBodyBytes`, and `maxConcurrent` under `webServer` to throttle abuse.

## Rate limiting

A server with no `rateLimit` block allows 600 requests a minute per IP, with a burst of 120. Above the limit, a client gets a `429` response. Its `Retry-After` header has the seconds until the next request passes.

- **A client** is a name under [`api_clients`](#a-token-for-each-client), or else an IP address.
- **`requestsPerMinute`** is the rate at which a client gets requests back: with 30, one more request every 2 seconds. `0` turns the limit off, for example behind a gateway that already limits requests.
- **`burst`** is the most requests that a client can send at once, after a time with no requests. With no `burst`, it is the value of `requestsPerMinute`. A client that starts with a full `burst` of 30 and then goes on at the rate can send about 60 requests in the first minute. For a lower peak, set a smaller `burst`.
- **Requests with a wrong token** count too, so nobody can try tokens without a limit.

```yaml
# workflow.yaml
deploy:
  apiServer:
    rateLimit:
      requestsPerMinute: 60
      burst: 10
```

For `webServer`-only workflows, put the same fields under `webServer`:

```yaml
# workflow.yaml
deploy:
  webServer:
    rateLimit:
      requestsPerMinute: 120
      burst: 20
    maxBodyBytes: 1048576
    maxConcurrent: 50
    routes:
      - path: "/"
        serverType: "static"
        publicPath: "./public"
```

## Body size limit

Set the maximum size of request bodies. Requests that exceed `maxBodyBytes` receive a `413` response, and the workflow does not run. This limit does not apply to `multipart/form-data` uploads.

```yaml
# workflow.yaml
deploy:
  apiServer:
    maxBodyBytes: 1048576   # 1 MiB
```

## TLS

### Static certificates

Enable HTTPS with PEM cert/key paths under `deploy` (not under `apiServer`):

```yaml
# workflow.yaml
deploy:
  certFile: "/etc/certs/server.crt"
  keyFile:  "/etc/certs/server.key"
  apiServer:
    routes:
      - path: /api/v1/chat
        methods: [POST]
```

### Let's encrypt (custom domain)

Automatic ACME certificates for a custom domain (HTTP-01 on port 80 + TLS-ALPN-01 on HTTPS). Point DNS A/AAAA at this host. Prefer listen :443.

```yaml
# workflow.yaml
deploy:
  letsEncrypt:
    domain: api.example.com          # required primary hostname
    domains:                         # optional SANs
      - www.example.com
    email: ops@example.com           # recommended for expiry notices
    cacheDir: /var/lib/kdeps/letsencrypt   # optional; default ~/.kdeps/letsencrypt
    staging: false                   # true = LE staging CA (browsers untrusted)
    # httpChallengeAddr: ":80"       # default; set "" to disable HTTP-01
  apiServer:
    hostIp: "0.0.0.0"
    portNum: 443
    routes:
      - path: /api/v1/chat
        methods: [POST]
```

If you set `certFile`/`keyFile` and `letsEncrypt`, static PEM has priority. The same settings apply to webServer when it is enabled.

Docker/K8s: publish 80 and 443. Keep `cacheDir` on a writable volume.

Full guide: [TLS and HTTPS (Custom Domains)](/deploy/tls-https).


## Concurrent request limit

Set the maximum number of requests that run at the same time. At the limit, new requests receive `503 Service Unavailable` immediately, with `Retry-After: 1`. They do not wait in a queue. Omit or set to `0` to disable.

```yaml
# workflow.yaml
deploy:
  apiServer:
    maxConcurrent: 50
```

## Idempotency keys

`idempotency` runs each `Idempotency-Key` once. A client that retries a request after a timeout gets the first answer, and the workflow does not run again.

```yaml
# workflow.yaml
deploy:
  apiServer:
    idempotency:
      header: Idempotency-Key   # default; a request without the header runs as usual
      ttl: 24h                  # default (idempotency.ttl in the executor defaults)
```

| Request | Answer |
|---|---|
| A new key | The workflow runs. kdeps stores the status and the body. |
| The same key and body, run done | The stored status and body, with `Idempotent-Replayed: true`. No run. |
| The same key, run in progress | `409`. Retry after the first run ends. |
| The same key, another body | `422`. |
| The first answer was `5xx`, or larger than 1 MiB | Not stored: the key runs again. |

The key covers the method and the path: `POST /charge` and `POST /refund` keep separate keys. kdeps keeps the keys under `~/.kdeps/projects/`, so they survive a restart and a scale to zero. Two Kubernetes pods do not share their keys.

## Build-time env (Docker and Kubernetes export)

kdeps puts `runtime.env` into generated Dockerfiles and Kubernetes manifests. Plain keys become `ENV` / `value:` entries. kdeps rejects auth tokens at Docker build time (`KDEPS_API_AUTH_TOKEN`, `KDEPS_MANAGEMENT_TOKEN`) and any secret-like key (`_TOKEN`, `_SECRET`, `_PASSWORD`, `_API_KEY`, and similar) in both Docker and Kubernetes export. An address with a password under another name, such as `DATABASE_URL`, is written as plain text. kdeps prints a warning with the name.

Set those at runtime instead:

```bash
docker run -e KDEPS_API_AUTH_TOKEN=api-secret -e KDEPS_MANAGEMENT_TOKEN=mgmt-secret -e OPENAI_API_KEY=sk-...
```

Kubernetes export maps auth tokens to `{metadata.name}-auth` and secret-like `runtime.env` keys to `{metadata.name}-env` with `secretKeyRef`. kdeps never writes the values into the manifest:

```yaml
# deploy/env-secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: my-agent-env
type: Opaque
stringData:
  OPENAI_API_KEY: "sk-..."
```

```yaml
# fragment from kdeps build --to k8s output
env:
  - name: OPENAI_API_KEY
    valueFrom:
      secretKeyRef:
        name: my-agent-env
        key: OPENAI_API_KEY
```

## Request body size preflight

kdeps checks the request body size before every LLM API call. Providers with strict payload caps (e.g. DashScope at 6 MB) silently reject oversized requests, so the preflight returns an actionable error before the call. A workflow `chat:` checks its first call and each tool-round follow-up.

Each limit is a `provider-body-limit-<backend>` event. Override it in `~/.kdeps/events/`, or turn it off for no limit.

| Backend | Limit |
|---------|-------|
| `dashscope` | 6 MB |
| `xai` | 50 MB |
| `openai` | 100 MB |
| (all others) | No known limit |

If the estimated size is more than the limit of the provider, kdeps blocks the call with a clear error:

```
request body size ~5.5 MB exceeds dashscope limit of 6.0 MB
(reduce context window, trim conversation history, or switch models)
```

At startup, kdeps warns about backends with limits under 10 MB:

```
WARN backend "dashscope" has a 6.0 MB request body limit --
     reduce MaxHistoryTokens if you hit payload errors
```

## Resource output caps

Four environment variables limit how many bytes executor resources return to the workflow engine. Set them in `runtime.env`.

| Variable | Applies to |
|---|---|
| `KDEPS_EXEC_MAX_OUTPUT_BYTES` | Shell command stdout (`exec` component) |
| `KDEPS_HTTP_MAX_RESPONSE_BYTES` | HTTP resource response body |
| `KDEPS_CHAT_MAX_OUTPUT_BYTES` | LLM chat response content |
| `KDEPS_PYTHON_MAX_OUTPUT_BYTES` | Python resource stdout |

```yaml
# workflow.yaml
deploy:
  runtime:
    env:
      KDEPS_EXEC_MAX_OUTPUT_BYTES: "524288"    # 512 KiB
      KDEPS_HTTP_MAX_RESPONSE_BYTES: "1048576" # 1 MiB
      KDEPS_CHAT_MAX_OUTPUT_BYTES: "1048576"   # 1 MiB
      KDEPS_PYTHON_MAX_OUTPUT_BYTES: "524288"  # 512 KiB
```

## See also

- [Advanced configuration](/reference/advanced-config) - Request object, agent settings, SQL connections, trusted proxies
- [Docker reference](/reference/deploy/docker-reference) - Container security hardening
- [Validation and control flow](/workflow/validation) - Per-resource access control
