---
searchWords: websocket web socket streamlit gradio flask react app next to the agent same address same port static site proxy
---

# WebServer mode

`webServer:` serves static files or proxies to a running subprocess alongside your API server. Use it to serve a React frontend, a Streamlit dashboard, or any other web app next to your agent API.

```yaml
# workflow.yaml
deploy:
  webServer:
    routes:
      - path: "/"
        serverType: static    # or app: proxy to a running process
        publicPath: ./public
```

## Try it

A project from `kdeps new` has this block and a `public/` folder with a chat page. Add a page of your own to the folder:

```bash
mkdir -p public
echo '<h1>Hello from kdeps</h1>' > public/hello.html
kdeps run --dev
```

Open `http://localhost:16395/hello.html` in a browser. The address `/` shows `public/index.html`. The pages and the API are on the same port:

| Address | What answers | Token |
| :--- | :--- | :--- |
| `/` and the files in `public/` | The web server | Not necessary |
| `/api/v1/...` | The workflow | Necessary |
| An app route (`serverType: app`) | Your app | Not necessary |

A file that is not there gives `404`.

::: warning The pages are open
The pages and the app routes need no token. With no `hostIp`, the server listens on every network interface, so each machine that can reach this computer can open them. Do not put private files in `public/`, and give an app its own login.
:::

## An app in place of files

With `serverType: app`, kdeps starts a program, such as Streamlit or Flask, and sends the requests of the route to it. See [Reverse proxy](/reference/deploy/webserver#reverse-proxy) in the reference.

An app that uses a [WebSocket](/reference/deploy/webserver#websocket-support), such as Streamlit or a live chat, works too. It needs kdeps 3.49.0 or newer.

## Read next

- [Make a web page for your agent](/workflow/web-page) - a page with a form for each route, with no HTML
- [WebServer mode reference](/reference/deploy/webserver) - every key, option and detail
- [Docker deployment](/deploy/docker) - Package for production
- [Workflow configuration](/workflow/configuration) - Full settings reference
