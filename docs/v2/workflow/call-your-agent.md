# Call your agent from a program

Call the API of a workflow from curl, Python, JavaScript, or a web page.

To ask the agent something yourself, use [`kdeps ask`](/workflow/ask-your-agent). `kdeps ask "Hello!" --curl` prints the `curl` command for your own fields. `kdeps ask` needs a kdeps release after 3.50.0.

## Before you start

You need a workflow with an `apiServer`, for example the one from `kdeps new my-agent`. Start it with `kdeps run`. On a computer where the agent never ran, start it one time with `kdeps run --dev`, which makes the token of the server. The examples use its route, `POST /api/v1/chat` with the field `q`.

Make a token for each user or program that calls the agent:

::: code-group

```bash [macOS or Linux]
export AGENT_TOKEN=$(kdeps config --add-client my-app)
```

```powershell [Windows (PowerShell)]
$env:AGENT_TOKEN = kdeps config --add-client my-app
```

:::

Restart `kdeps run` after you add a client. See [A token for each client](/reference/security#a-token-for-each-client).

## curl

```bash
curl http://localhost:16395/api/v1/chat \
  -H "Authorization: Bearer $AGENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"q": "Hello!"}'
```

The answer is in `data`:

```json
{"success": true, "data": {"answer": "..."}, "meta": {"requestID": "..."}}
```

## PowerShell on Windows {#powershell}

In PowerShell, use this form. kdeps prints it when an agent starts on Windows:

```powershell
'{"q":"Hello!"}' | curl.exe -X POST http://localhost:16395/api/v1/chat `
  -H "Authorization: Bearer $env:AGENT_TOKEN" `
  -H "Content-Type: application/json" --data-binary '@-'
```

- **`curl.exe`, not `curl`.** In Windows PowerShell 5.1, `curl` is a different command, `Invoke-WebRequest`.
- **The body goes in on stdin.** Windows PowerShell 5.1 changes the quotes of a JSON text that is an argument, so `-d '{"q":"Hello!"}'` sends text that is not JSON.
- **A letter with an accent** becomes `?` in Windows PowerShell 5.1. Save the JSON in a file with Notepad, and send it with `--data-binary '@question.json'` and no text before `curl.exe`.
- **A line ends with a backtick**, where the other shells have `\`.
- **A variable of the environment** is `$env:NAME`, and you set it with `$env:NAME = "value"`. The other shells have `$NAME` and `export NAME=value`. For `NAME=value kdeps run`, set the variable on a line of its own first.
- **A file upload** (`-F file=@invoice.pdf`) and a call with no body need only `curl.exe`.
- **A JSON text for a kdeps flag** has the same problem. Save it in a file and give the file: `kdeps run . --event "@event.json"`.
- **Git Bash and WSL** use the `curl` command of the section above.
- **The Command Prompt (`cmd.exe`)** runs every `kdeps` command as written, but not the `curl` commands of these pages. Open PowerShell, or write the command on one line with `-d "{\"q\":\"Hello!\"}"` and `%AGENT_TOKEN%`. `set NAME=value` sets a variable.

## Python

```python
# ask.py: pip install requests
import os, time, requests

session = requests.Session()            # keeps the session cookie between calls
session.headers["Authorization"] = "Bearer " + os.environ["AGENT_TOKEN"]

def ask(q):
    while True:
        r = session.post("http://localhost:16395/api/v1/chat", json={"q": q}, timeout=300)
        if r.status_code in (429, 503) and "Retry-After" in r.headers:
            time.sleep(int(r.headers["Retry-After"]))   # over the limit: wait, then try again
            continue
        body = r.json()
        if not body["success"]:
            raise RuntimeError(f"{body['error']['message']} (request {body['meta']['requestID']})")
        return body["data"]

print(ask("Hello!"))
```

## JavaScript on a server

```js
// ask.mjs: node ask.mjs (Node.js 18 or later)
async function ask(q) {
  const r = await fetch('http://localhost:16395/api/v1/chat', {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${process.env.AGENT_TOKEN}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ q }),
  });
  const body = await r.json();
  if (!body.success) throw new Error(body.error.message);
  return body.data;
}

console.log(await ask('Hello!'));
```

## JavaScript in a web page

Everybody who opens a page can read a token in its script. Do one of these:

- Mark the route `public: true`, and set a [rate limit](/reference/security#rate-limiting). Then the page calls it with no token. Name the page in [`cors.allowOrigins`](/workflow/cors#public-routes), or every other website can call it too.
- Call the agent from your own server, which keeps the token.
- Ask the user for the token, and keep it in their browser. The page of a new project (`public/index.html`) does this.

If the page and the agent have different addresses, name the page in `cors.allowOrigins`:

```yaml
# workflow.yaml
deploy:
  apiServer:
    rateLimit:
      requestsPerMinute: 20
      burst: 5
    cors:
      allowOrigins: [https://www.example.com]
    routes:
      - path: /api/v1/chat
        methods: [POST]
        public: true
```

```js
const r = await fetch('https://agent.example.com/api/v1/chat', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ q: 'Hello!' }),
});
const body = await r.json();
output.textContent = body.success ? body.data.answer : body.error.message;
```

kdeps can serve the page itself. Then both have one address, and you need no `cors:`. See [Build a chat web app](/examples/chat-web-app).

## Another language

Write an OpenAPI file, then make a client from it with a generator, or import it in Postman:

```bash
kdeps export openapi . --server https://agent.example.com --output openapi.json
```

## Keep a conversation

A step keeps values for one caller with `set('key', value, 'session')`. A browser and a Python `requests.Session` send the session cookie back. A client that keeps no cookies sends its own id with each call:

::: code-group

```bash [macOS or Linux]
SESSION=$(uuidgen)
curl http://localhost:16395/api/v1/chat -H "X-Session-Id: $SESSION" ...
```

```powershell [Windows (PowerShell)]
$SESSION = [guid]::NewGuid()
curl.exe http://localhost:16395/api/v1/chat -H "X-Session-Id: $SESSION" ...
```

:::

Use a random id. Everybody who has the id has the session. See [Sessions](/workflow/sessions).

## Answers to expect

| Status | Meaning | What to do |
| :--- | :--- | :--- |
| `200` | The workflow ran. | Read `data`. |
| `202` | The route has `background: true`, and the run goes on. | Ask for the [result](/workflow/long-requests#get-the-result) at `status`. |
| `400` | A field is missing or wrong. | Read `error.message` and `error.details`. |
| `401` | The token is missing or wrong. | Send `Authorization: Bearer TOKEN` or `X-Api-Key: TOKEN`. |
| `404`, `405` | No such route, or not with this method. | The message lists the routes or the methods. |
| `413` | The body is over `maxBodyBytes`. | Send less. |
| `429` | Too many requests. | Wait for the seconds in `Retry-After`. |
| `500` | A step failed. | Look for `meta.requestID` in the log of `kdeps run`. |
| `503` | `maxConcurrent` requests run already. | Wait for the seconds in `Retry-After`. |

A model can take minutes:

- **Set a long timeout in the client.** Or give the route [`background: true`](/workflow/long-requests): it then answers `202` at once, and the client asks for the result later.
- **The run does not stop when the client leaves.**

::: warning A second try runs the agent again
If a call can cost money or send something, use an [idempotency key](/reference/security#idempotency-keys) so that a second try does not run it again.
:::

## See also

- [Make a web page for your agent](/workflow/web-page) - a form for people, with no code
- [Stream the reply](/reference/resources/llm#stream-the-reply) - show the text while the model writes it
- [Security reference](/reference/security) - tokens, limits and proxies
- [CORS](/workflow/cors) - calls from a web page on another address
- [MCP and A2A](/reference/workflow/input-sources) - the two standards for calls from an AI app or from another agent
