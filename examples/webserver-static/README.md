# WebServer Static Files Example

This example demonstrates KDeps WebServer mode for serving static files.

## Overview

KDeps can serve static websites (HTML, CSS, JavaScript) directly without needing a separate web server like Nginx or Apache. This is perfect for:

- Serving dashboards and admin interfaces
- Hosting documentation sites
- Serving SPAs (Single Page Applications)
- Providing UI frontends for your AI workflows

## Features Demonstrated

1. **Static File Serving** - Serves files from the `./public` directory
2. **WebServer Mode** - Runs without API server or workflows
3. **Simple Configuration** - One route in workflow.yaml

## Running the Example

```bash
# From the project root
kdeps run examples/webserver-static/workflow.yaml

# Or from this directory
kdeps run workflow.yaml
```

The server starts on port 16395. Open http://localhost:16395/ in a browser, or:

```bash
curl http://localhost:16395/
```

The reply is the file `public/index.html`:

```html
<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>kdeps static</title></head>
<body><p>kdeps webserver-static example</p></body>
</html>
```

A web server route needs no token.

## Configuration

```yaml
deploy:
  webServer:
    hostIp: "127.0.0.1"    # This computer only. Leave it out for every network interface (0.0.0.0)
    portNum: 16395         # Port to listen on
    routes:
      - path: "/"          # URL path
        serverType: "static"  # Serve static files
        publicPath: "./public"  # Directory to serve from
```

## Directory Structure

```
webserver-static/
├── workflow.yaml     # KDeps configuration
├── public/           # Static files directory
│   └── index.html    # Homepage
└── README.md         # This file
```

## Use Cases

### Dashboard Hosting
Serve a React/Vue/Svelte dashboard that calls your AI APIs:

```yaml
routes:
  - path: "/"
    serverType: "static"
    publicPath: "./dashboard/build"
```

### Documentation Site
Host your API documentation:

```yaml
routes:
  - path: "/docs"
    serverType: "static"
    publicPath: "./docs/_site"
```

### Multiple Routes
Serve different static sites on different paths:

```yaml
routes:
  - path: "/"
    serverType: "static"
    publicPath: "./public"
  - path: "/admin"
    serverType: "static"
    publicPath: "./admin-ui/dist"
```

A web server route needs no token: anyone who can reach the port can open it, `/admin` too. Keep `hostIp: "127.0.0.1"`, or put the login in the API that the pages call.

## Notes

- Files are served relative to the workflow.yaml location
- `index.html` is automatically served for directory requests
- All standard MIME types are supported
- No build step required - just static files

## Next Steps

- See [webserver-proxy](../webserver-proxy/) for app proxying examples
- Combine with API server mode for full-stack applications
- Deploy with Docker for production hosting
