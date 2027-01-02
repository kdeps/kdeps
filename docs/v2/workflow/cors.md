---
title: CORS configuration
description: Name the web pages that can call your agent from a browser, and read the errors of a page that cannot.
searchWords: cors cross origin browser web page frontend fetch blocked preflight allowOrigins another website csrf
---

# CORS configuration

CORS says which web pages can call your agent from a browser. An origin is the start of the address of a page, such as `https://myapp.com`.

With no `cors:` block, each web page can call your API, but without cookies. Your API token still protects the routes. That is sufficient while you build, also when your page runs on another port, such as `http://localhost:5173`. Before you go online, or when a [route has no token](#public-routes), name your own pages:

```yaml
# workflow.yaml
deploy:
  apiServer:
    routes:
      - path: /api/v1/chat
        methods: [POST]
    cors:
      allowOrigins:
        - http://localhost:5173      # your web page in development
        - https://myapp.com
```

- `http` and `https`, and each port, make an origin of their own. Name each one that you use.
- A page that kdeps serves itself always passes. So does a program that is no browser, such as `curl`: CORS is not a login. To keep strangers out, use a [token](/reference/security#authentication).
- kdeps answers the `OPTIONS` requests of a browser itself. Do not add `OPTIONS` to the `methods` of a route.

## A route with no token {#public-routes}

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

Another page then cannot read an answer. kdeps also refuses its `POST`, `PUT`, `PATCH` and `DELETE` with `403`, and runs no step.

::: details With kdeps 3.48.0 or older, add a check
There, another page can still send a `POST` as `text/plain`: the steps run, and only the answer is hidden. For a step that changes data, add this check:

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

:::

## CORS errors in the browser

| You see | Do this |
|---|---|
| `No 'Access-Control-Allow-Origin' header` | Add the origin of the page to `allowOrigins`. |
| `403` with `this web page is not in cors.allowOrigins` | The same. kdeps refuses a `POST`, `PUT`, `PATCH` or `DELETE` of a page that it does not know. |
| The method is not allowed | Add it to `allowMethods`. |
| A header is not allowed | Add it to `allowHeaders`. Your list replaces the default, so keep `Content-Type` and `Authorization` in it. |
| An error about credentials | Set `allowCredentials: true`, and name each origin: `"*"` does not work with cookies. |

## All fields

| Field | Default | What it does |
|-------|------|-------------|
| `allowOrigins` | `["*"]` | The pages that can call the API. `"*"` is each page. These origins can also open a WebSocket through the [web server](/reference/deploy/webserver#websocket-support). |
| `allowMethods` | All common methods | Of `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`, `HEAD`. |
| `allowHeaders` | `Content-Type`, `Authorization`, `X-Api-Key`, `Accept`, `X-Requested-With`, `X-Session-Id`, `Idempotency-Key` | The request headers that a page can send. |
| `exposeHeaders` | `X-Request-Id`, `Retry-After`, `Idempotent-Replayed`, `Location`, `Kdeps-Feedback` | The response headers that a page can read. |
| `allowCredentials` | `false` | Lets a page send cookies and HTTP logins. With `"*"` in `allowOrigins`, kdeps turns it off. An API token in a header works without it. |
| `maxAge` | The time of the browser, 5 seconds in most | How long a browser keeps the answer to a preflight, such as `"10m"` or `"24h"`. |

For example, for a web app that uses cookies:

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

The [MCP endpoint](/reference/workflow/input-sources#mcp-server) is stricter: without a `cors:` block, it refuses each web page of another origin with `403`.

## How it works

1. For a simple request, such as a `GET`, the browser sends it with an `Origin` header. kdeps compares it with your list, and names the origin in `Access-Control-Allow-Origin` of the answer. If it is not there, the browser hides the answer from the page.
2. For another request, such as a `DELETE` or one with a header of your own, the browser first asks with an `OPTIONS` request (a preflight). It sends the real request only when kdeps accepts the origin, the method and the headers.

## Read next

- [Put a chat button on your website](/workflow/chat-button) - kdeps writes `cors:` for it
- [Call your agent from a program](/workflow/call-your-agent) - also from a web page
- [Web server](/deploy/webserver) - let kdeps serve the page, and you need no CORS
- [API server settings](/reference/workflow/configuration#api-server) - the other fields of `apiServer`
