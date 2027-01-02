# Build a chat web app

Build a single kdeps project that serves both a chat API
and the static web page that talks to it. The browser posts messages to
`/api/v1/chat`. kdeps runs an LLM and returns the reply. The bot remembers the
conversation, and each browser has its own.

kdeps runs an `apiServer:` and a `webServer:` at the same time. The API server
handles JSON routes. The web server serves files from a directory. A browser
frontend has no safe place for an auth token. For this reason, its API route has
`public: true`: everybody who can reach the address can use it. Here only your
computer can (`hostIp`), and only this page (`cors`).

## Step 1: create the project

```bash
mkdir chat-app
cd chat-app
mkdir resources public
```

## Step 2: configure both servers

Create `workflow.yaml`:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: chat-app
  version: "1.0.0"
  targetActionId: chat

deploy:
  apiServer:
    hostIp: "127.0.0.1"           # this computer only
    portNum: 16395
    routes:
      - path: /api/v1/chat
        methods: [POST]
        public: true              # browser calls this without a token
    cors:
      allowOrigins: [http://localhost:16395]   # this page only, not other websites
      allowMethods: [GET, POST, OPTIONS]
      allowHeaders: [Content-Type]
  webServer:
    routes:
      - path: /
        serverType: static
        publicPath: ./public      # the frontend

session:
  type: sqlite                    # keeps the visitor's session after a restart
  ttl: 7d                         # and for 7 days without a message
```

kdeps gives each browser a session cookie. The chat uses it to find the
conversation of that browser.

## Step 3: the chat resource

Create `resources/chat.yaml`:

<div v-pre>

```yaml
# resources/chat.yaml
actionId: chat
name: Chat handler
validations:
  methods: [POST]
  routes: [/api/v1/chat]
  required:
    - message                     # 400 if missing
  rules:
    - field: message
      type: string
      minLength: 1
      message: "message cannot be empty"
chat:
  model:
    name: llama3.2:1b
    timeout: 300s
  context:
    role: user
    prompt: "{{ get('message') }}"
    scenario:
      - role: system
        prompt: "You are a helpful assistant. Answer clearly and concisely."
  loop:
    tools: none                               # talk only: the model gets no tools
    session: "{{ info('sessionId') }}"        # one conversation for each browser
apiResponse:
  success: true
  response:
    reply: "{{ output('chat').message.content }}"
```

</div>

`scenario:` prepends messages to the conversation - here a single `system`
message.

`loop:` with a `session` is what makes the chat remember. kdeps stores each
message and reply under that session ID and sends them to the model with the
next message. Without it, each request starts a new conversation.

Keep `tools: none` on a public route. With `loop: true` or no `tools:` list, a
visitor could ask the model to run a shell command on your server.

## Step 4: the frontend

Create `public/index.html`:

```html
<!doctype html>
<html>
<head><meta charset="utf-8"><title>Chat</title></head>
<body>
  <div id="log"></div>
  <form id="f">
    <input id="msg" autocomplete="off" placeholder="Say something" />
    <button>Send</button>
  </form>
  <script>
    const log = document.getElementById('log');
    const input = document.getElementById('msg');

    // textContent shows the text as it is. innerHTML would run HTML that a
    // user or the model writes.
    function show(who, text) {
      const line = document.createElement('p');
      const name = document.createElement('b');
      name.textContent = `${who}: `;
      line.append(name, text);
      log.append(line);
    }

    // A refused message lists what was wrong with each field.
    function cause(error) {
      const fields = error.details?.errors?.map((e) => e.message);
      return fields?.join(', ') || error.message;
    }

    document.getElementById('f').onsubmit = async (e) => {
      e.preventDefault();
      const message = input.value;
      show('You', message);
      input.value = '';
      try {
        const r = await fetch('/api/v1/chat', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ message }),
        });
        const body = await r.json();
        show('Bot', body.success ? body.data.reply : `Error: ${cause(body.error)}`);
      } catch {
        show('Bot', 'Error: the server did not answer.');
      }
    };
  </script>
</body>
</html>
```

A failed request has `success: false` and an `error`, so the page shows the
cause. For example, an empty message gets "message cannot be empty".

## Step 5: validate and run

In PowerShell on Windows, the commands below have a different form: see [On Windows](/examples/#on-windows).

```bash
kdeps validate .
export KDEPS_API_AUTH_TOKEN=dev-token   # still required to start the server
kdeps run .
```

Open `http://localhost:16395/` and send a message. Or test the API directly -
no `Authorization` header, because the route is public:

```bash
curl -X POST http://localhost:16395/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Say hi in one word."}'
```

```json
{"success": true, "data": {"reply": "Hi."}}
```

The bot remembers what you tell it in the page: send "My name is Ana.", then
"What is my name?". With `curl`, keep the session cookie in a file:
`-c cookies.txt -b cookies.txt`.

The reply text comes from the model and varies. `success: true` with a `reply` string means the chat resource ran.

## Next steps

- [Put a chat button on your website](/workflow/chat-button) - a chat for a website that you have, with no code
- [Static site tutorial](/examples/static-site) - web server mode on its own
- [Stream the reply](/reference/resources/llm#stream-the-reply) - show the text while the model writes it
- [LLM resource](/workflow/resources/llm) - `scenario:`, JSON mode
- [CORS configuration](/workflow/cors) - which web pages can call the API
- [Rate limiting](/reference/security#rate-limiting) - set a limit before you open a public route to others
- [Error handling (onError)](/workflow/error-handling) - retry, fallback, `when`
