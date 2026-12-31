# Private chat page

A ChatGPT-like page in your browser. It remembers each conversation, and nothing leaves your computer.

![The chat page: a question and the answer of the local model](./screenshot.png)

## You need

1.1 GB or more of disk space for the model, which downloads on the first message.

## Run

```bash
kdeps install chatgpt-clone
kdeps exec chatgpt-clone --dev
```

Then open http://localhost:16395.

## Features

- Pick a model in the sidebar (Llama and Qwen)
- Each browser has its own conversation, and "New chat" starts a new one
- The page keeps its history too (browser localStorage)
- Shows each reply while the model writes it
- Formats code blocks, bold and italic text

The two API routes declare `public: true` in `workflow.yaml`: a page in a
browser cannot hold a bearer token, so these routes need none. Routes without
`public: true` still need `Authorization: Bearer $KDEPS_API_AUTH_TOKEN`.

## Open it to your network

The page answers on your computer only (`hostIp: "127.0.0.1"` in
`workflow.yaml`), because it needs no token. To use it from your phone or
another computer, start it like this:

```bash
KDEPS_BIND_HOST=0.0.0.0 kdeps exec chatgpt-clone --dev
```

Then open `http://<address of your computer>:16395` there. Everyone on the same
network can then use the page and your model, so do this only on a network that
you trust.

## Architecture

```
examples/chatgpt-clone/
├── workflow.yaml           # Main workflow configuration
├── resources/
│   ├── llm.yaml           # LLM chat handler
│   ├── models.yaml        # Available models endpoint
│   └── response.yaml      # Response formatting
└── public/
    ├── index.html         # Web interface
    ├── styles.css         # Dark theme styles
    └── app.js             # Frontend JavaScript
```

## API Endpoints

### POST /api/v1/chat

Send a chat message to the LLM.

**Request:**
```json
{
  "message": "What is AI?",
  "model": "llama3.2:1b",
  "chatId": "trip-plans"
}
```

`model` and `chatId` are optional. The server keeps one conversation for each
session cookie and `chatId`, for 7 days after the last message. With `curl`,
keep the cookie: `-c cookies.txt -b cookies.txt`.

**Response:**
```json
{
  "success": true,
  "data": {
    "message": "AI (Artificial Intelligence) is...",
    "model": "llama3.2:1b",
    "models": [],
    "query": "What is AI?"
  }
}
```

Try it with `curl`. The two routes are public, so they need no token:

```bash
curl -c cookies.txt -b cookies.txt http://localhost:16395/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "What is AI?"}'
```

If the model does not answer, `message` is "Failed to get response from LLM. Please try again." and the log of `kdeps` shows the cause.

With the header `Accept: text/event-stream`, the reply comes in pieces while the
model writes it: `text` events, then `done` with the JSON above. `sendMessage`
in `public/app.js` reads them.

### GET /api/v1/models

Get list of available models.

**Response:**
```json
{
  "success": true,
  "data": {
    "models": [
      {"id": "llama3.2:1b", "name": "Llama 3.2 (1B)", "description": "..."},
      ...
    ]
  }
}
```

## Available Models

| Model | Size | Description |
|-------|------|-------------|
| llama3.2:1b | 1B | Meta's smallest and fastest model (~1.1 GB) |
| llama3.2:1b-q6 | 1B | Higher-quality quantization (~1.3 GB) |
| llama3.2:3b | 3B | Balanced speed and quality (~2.2 GB) |
| llama3.1:8b | 8B | Stronger reasoning (~5.2 GB) |
| qwen3.5:0.8b | 0.8B | Tiny, fast, multilingual (~1.3 GB) |
| qwen3.5:2b | 2B | Multilingual support (~3 GB) |

Model ids are llamafile registry aliases. List all known aliases (or install
the newest registry):
```bash
kdeps llamafile list
kdeps upgrade models
```

To add a model, add its alias to `resources/models.yaml`, to the `enum` list in
`resources/llm.yaml` and to the model selector in `public/index.html`. The chat
route is public, so it refuses a model that is not in the `enum` list.

## Docker Deployment

Build a Docker image:

```bash
kdeps bundle build workflow.yaml
```

The resulting image will include:
- KDeps runtime
- Static web interface

Run the container:
```bash
docker run -p 127.0.0.1:16395:16395 chatgpt-clone:latest
```

`-p 16395:16395` opens it to your network.

## Customization

### Change Default Model

Edit `resources/llm.yaml`:
```yaml
before:
  - "set('selectedModel', default(get('model'), 'llama3.2:3b'))"
```

### Add System Prompt

Edit `resources/llm.yaml`:
```yaml
before:
  - "set('systemPrompt', 'You are a coding assistant. Always provide examples.')"
```

### Change UI Theme

Edit `public/styles.css` to customize colors, fonts, and layout.

## Troubleshooting

### "Unable to connect to the server"

1. Check that kdeps is running: `kdeps exec chatgpt-clone --dev`
2. Verify the API: `curl http://localhost:16395/api/v1/models`

### "Model not found"

Check the model id is a known llamafile alias:
```bash
kdeps llamafile list
```

### Slow responses

- Use a smaller model (1B or 0.8B)
- Ensure you have enough RAM (8GB+ recommended)
- The first request per model downloads the llamafile - subsequent requests use the cache

## License

Apache License 2.0. See [LICENSE](../../LICENSE) for details.
