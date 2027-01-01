# WebServer mode reference

This page lists every field and option. The [overview](/deploy/webserver) shows what it does and a first example.


`webServer:` serves static files or proxies to a running subprocess alongside your API server. Use it to serve a React frontend, a Streamlit dashboard, or any other web app next to your agent API.

## How routing works

Requests hit a single port. kdeps matches the path prefix and dispatches to the right handler.

```d2
direction: down

A: "incoming request\nport 16395" {shape: oval}
B: path prefix {shape: diamond}
C: "apiServer -> workflow DAG"
D: JSON response {shape: oval}
E: "subprocess on appPort\nstarted on demand\nproxy to localhost:appPort"
F: proxied response {shape: oval}
G: static files from publicPath
H: file or 404 {shape: oval}

A -> B
B -> C: "/api/v1/..."
B -> E: "/app/..."
B -> G: "/..."
C -> D
E -> F
G -> H
```

`apiServer` and `webServer` share the same port. Path prefix determines which handler fires.

`webServer` responses include the same defensive security headers as `apiServer` (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, and HSTS when TLS is enabled). `webServer` does not send CSP, so proxied apps continue to operate. Bearer auth applies only to `apiServer` routes, not static files or app proxies.

### Microphone, camera and location

The `Permissions-Policy` header turns the camera, the microphone and the location off for every page. To use one of them in a page, write its name in `permissions`:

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

The browser still asks the person before the page gets the feature. See [Security headers](/reference/security#security-headers).

### webServer-only (no apiServer)

If you run with only `webServer` and no `apiServer`, there is no bearer auth. Anyone who can reach the bind address can read static files and use app proxies unless you add ingress auth. A per-IP rate limit of 600 requests a minute applies by default; `rateLimit`, `maxBodyBytes`, and `maxConcurrent` under `webServer` change the limits:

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

## Basic configuration

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: fullstack-agent
  version: "1.0.0"
  targetActionId: responseResource

deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 16395
    routes:
      - path: /api/v1/chat
        methods: [POST]

  webServer:
    hostIp: "127.0.0.1"
    portNum: 16395
    routes:
      - path: "/"
        serverType: "static"
        publicPath: "./public"
```

## Static file serving

Serve static files from a directory:

```yaml
# workflow.yaml
deploy:
  webServer:
    hostIp: "0.0.0.0"
    portNum: 16395
    routes:
      - path: "/"
        serverType: "static"
        publicPath: "./public"  # Relative to workflow directory

      - path: "/docs"
        serverType: "static"
        publicPath: "./documentation"

      - path: "/assets"
        serverType: "static"
        publicPath: "./static/assets"
```

- A folder answers its `index.html`. A folder without one answers 404: kdeps shows no list of files.
- Hidden files and folders, such as `.env` and `.git`, answer 404. `/.well-known/` is served.
- With `kdeps run --dev`, a change to a page needs no restart, and a save of `workflow.yaml` updates the routes. Apps whose route did not change keep running. In a project with only `webServer`, restart kdeps after a change to `workflow.yaml`.

### Directory structure

```
my-agent/
├── workflow.yaml
├── resources/
├── public/               # Served at /
│   ├── index.html
│   ├── styles.css
│   └── app.js
└── documentation/        # Served at /docs
    └── index.html
```

### SPA (single page application)

For React, Vue, or Angular apps, add `spa: true`. The router of such an app makes addresses such as `/users/7` that are no file. With `spa: true` they answer `index.html`, so a reload or a shared link works. A missing file with an extension, such as `/logo.png`, still answers 404.

```yaml
# workflow.yaml
deploy:
  webServer:
    routes:
      - path: "/"
        serverType: "static"
        publicPath: "./frontend/build"
        spa: true
```

## Reverse proxy

Forward requests to an app that runs next to the agent. kdeps starts `command` in the `publicPath` folder and sends the requests for `path` to `appPort`. Leave `command` out for an app that you start yourself.

```yaml
# workflow.yaml
deploy:
  webServer:
    hostIp: "0.0.0.0"
    portNum: 16395
    routes:
      - path: "/app"
        serverType: "app"
        publicPath: "./streamlit-app"
        appPort: 8501
        command: "streamlit run app.py --server.address 127.0.0.1 --server.headless true"
```

What to know about an app route:

- **Start.** kdeps starts the app together with the server. A request that comes before the app answers on `appPort` waits for it, up to 60 seconds. If the command fails, the route answers 502 and the kdeps log has the output of the app.
- **Stop.** The app, and each process that it started, stops when kdeps stops. With `deploy.scale.min: 0` (the default) the app also stops when the workflow is idle, and starts again with the next request. Set `deploy.scale.min: 1` for an app that keeps data in memory.
- **Path.** kdeps removes `path` from the request: `/app/users` reaches the app as `/users`. `/app` is redirected to `/app/`, so relative links such as `logo.png` work. A redirect of the app to `/login` becomes `/app/login`.
- **Links that start with `/`.** `href="/login"` in a page leaves the route. The app must add the path. kdeps sends it in `X-Forwarded-Prefix`, and the public address in `X-Forwarded-Host`, `X-Forwarded-Proto` and `X-Forwarded-For`. Most frameworks have a setting for that; see the examples.
- **WebSockets.** Streamlit and other apps that use them need a kdeps release after 3.48.0. In 3.48.0 such an app does not load, and the log says `failed to upgrade client connection to WebSocket`.
- **What it needs.** Install the program and its packages yourself, such as `pip install streamlit`. For a Docker image, name them in [`pythonPackages`](/reference/deploy/docker#python-dependencies). If your computer has no `python` command, write `python3`.
- **Address.** Let the app listen on `127.0.0.1`. An app on `0.0.0.0` can be reached on `appPort` without kdeps.
- **Port.** Each app needs a port of its own, other than the port of kdeps.

`kdeps validate` checks the routes, and `kdeps run --plan` lists them.

### Streamlit example

```yaml
# workflow.yaml
deploy:
  webServer:
    routes:
      - path: "/dashboard"
        serverType: "app"
        publicPath: "./dashboard"
        appPort: 8501
        command: "streamlit run dashboard.py --server.port 8501 --server.address 127.0.0.1 --server.headless true"
```

The Streamlit app:

```python
# dashboard/dashboard.py
import os
import streamlit as st
import requests

st.title("AI Dashboard")

query = st.text_input("Ask a question:")
if st.button("Submit"):
    response = requests.post(
        "http://localhost:16395/api/v1/chat",
        headers={"Authorization": f"Bearer {os.environ['KDEPS_API_AUTH_TOKEN']}"},
        json={"q": query},
    )
    st.write(response.json()["data"]["answer"])
```

### Gradio example

```yaml
# workflow.yaml
deploy:
  webServer:
    routes:
      - path: "/demo"
        serverType: "app"
        publicPath: "./gradio-app"
        appPort: 7860
        command: "python app.py"
```

```python
# gradio-app/app.py
import os
import gradio as gr
import requests

def chat(message):
    response = requests.post(
        "http://localhost:16395/api/v1/chat",
        headers={"Authorization": f"Bearer {os.environ['KDEPS_API_AUTH_TOKEN']}"},
        json={"q": message},
    )
    return response.json()["data"]["answer"]

demo = gr.Interface(fn=chat, inputs="text", outputs="text")
# root_path is the path of the route: Gradio writes its links with it.
demo.launch(server_name="127.0.0.1", server_port=7860, root_path="/demo")
```

### Flask example

```yaml
# workflow.yaml
deploy:
  webServer:
    routes:
      - path: "/admin"
        serverType: "app"
        publicPath: "./admin-panel"
        appPort: 5000
        command: "python app.py"
```

```python
# admin-panel/app.py
from flask import Flask, render_template
from werkzeug.middleware.proxy_fix import ProxyFix

app = Flask(__name__)
# url_for and redirect add /admin, which kdeps sends in X-Forwarded-Prefix.
app.wsgi_app = ProxyFix(app.wsgi_app, x_for=1, x_proto=1, x_host=1, x_prefix=1)

@app.route('/')
def index():
    return render_template('index.html')

if __name__ == '__main__':
    app.run(host='127.0.0.1', port=5000)
```

## WebSocket support

kdeps proxies WebSocket connections automatically, in a release after 3.48.0:

```yaml
# workflow.yaml
deploy:
  webServer:
    routes:
      - path: "/ws-app"
        serverType: "app"
        appPort: 8000
        command: "python websocket_app.py"
```

```python
# websocket_app.py
import asyncio
import websockets

async def handler(websocket):
    async for message in websocket:
        await websocket.send(f"Echo: {message}")

async def main():
    async with websockets.serve(handler, "127.0.0.1", 8000):
        await asyncio.Future()  # run until kdeps stops

asyncio.run(main())
```

The proxy accepts a WebSocket connection only from the same origin as the web server, or from a client that sends no `Origin` header. Browsers do not apply the same-origin policy to WebSockets, so this test stops other sites from opening the socket with the user's cookies. To let a page on another origin connect, list it in `allowOrigins`:

```yaml
# workflow.yaml
deploy:
  apiServer:
    cors:
      allowOrigins:
        - https://myapp.com  # may open proxied WebSockets; a cors block with no allowOrigins allows every origin
  webServer:
    routes:
      - path: "/ws"
        serverType: "app"
        appPort: 8000
```

## Multiple routes

Combine static files and multiple apps:

```yaml
# workflow.yaml
deploy:
  webServer:
    hostIp: "0.0.0.0"
    portNum: 16395
    routes:
      # Landing page (static)
      - path: "/"
        serverType: "static"
        publicPath: "./landing"

      # React dashboard (static build)
      - path: "/dashboard"
        serverType: "static"
        publicPath: "./dashboard/build"

      # Streamlit analytics
      - path: "/analytics"
        serverType: "app"
        appPort: 8501
        command: "streamlit run analytics.py --server.address 127.0.0.1 --server.headless true"

      # Gradio demo
      - path: "/demo"
        serverType: "app"
        appPort: 7860
        command: "python demo.py"
```

## Trusted proxies

For deployments behind a load balancer:

```yaml
# workflow.yaml
deploy:
  webServer:
    hostIp: "0.0.0.0"
    portNum: 16395
    trustedProxies:
      - "10.0.0.0/8"
      - "172.16.0.0/12"
      - "192.168.0.0/16"
    routes:
      - path: "/"
        serverType: "static"
        publicPath: "./public"
```

## See also

- [Docker deployment](/deploy/docker) - Package for production
- [Workflow configuration](/workflow/configuration) - Full settings reference
- [Examples](https://github.com/kdeps/kdeps/tree/main/examples) - Working examples
