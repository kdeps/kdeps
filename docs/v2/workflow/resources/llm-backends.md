# LLM backends

kdeps separates two concerns: which model to call (set in the resource file) and where to call it (set in `~/.kdeps/config.yaml`). As a result, you can switch backends with no change to your workflow.

Whichever backend you pick - cloud (OpenAI, Anthropic, Groq, ...) or local (llamafile, Ollama, GGUF) - the model is probabilistic. The [workflow pipeline](/workflow/) around it is what makes a kdeps agent deterministic, not the model.

## Find it on this page

| You want to | Go to |
|---|---|
| Use your own model server, or set a base URL | [Base URLs](#base-urls) and [Your own server](#your-own-server) |
| Run a local model with no install | [The default: llamafile](#the-default-llamafile-file-backend) |
| Use Ollama | [Ollama](#ollama-opt-in) |
| Use OpenAI, Anthropic, Groq or another provider | [OpenAI-compatible providers](#openai-compatible-providers) and [Supported backends](#supported-backends) |
| Use a second model when the first is busy or fails | [Routing mode](#routing-mode-with-strategy) and [Busy model: retries and fallback](#busy-model-retries-and-fallback) |
| Know which backend supports tools, vision or JSON | [Feature support](#feature-support) |
| Fix a connection, key or "model not found" error | [Troubleshooting](#troubleshooting) |

## Base URLs

kdeps calls each backend through [langchaingo](https://github.com/tmc/langchaingo). `baseUrl` is the OpenAI-compatible base, including `/v1`. kdeps appends `/chat/completions`. To a base URL with no path, such as `http://192.168.1.50:8000`, kdeps adds `/v1`.

| Backend | Default `baseUrl` | Set it to |
|---|---|---|
| `file` (llamafile) | `http://127.0.0.1:8080/v1` | the `/v1` base of your server |
| `gguf` (llama.cpp) | `http://127.0.0.1:8081/v1` | the `/v1` base of your server |
| `ollama` | `http://localhost:11434/v1` | `http://<host>:11434/v1` |

kdeps sends the chats for `ollama` to Ollama's own endpoint (`/api/chat`), next to the `/v1` of the base URL. If the server has only the OpenAI endpoint, kdeps uses that one.

### Your own server

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: openai                          # the protocol of the server
  base_url: http://192.168.1.50:8000/v1    # vLLM, LocalAI, llama.cpp, a gateway, ...
  # openai_api_key: ...                    # only if your server asks for a key
```

- `base_url` belongs to `backend`. A `chat:` with a different `backend:` calls the usual address of that provider, so its key does not go to your server. Without `backend:`, `base_url` applies to every call.
- Your own server needs no key. If the key of the backend is set, kdeps sends it to the address in `base_url`, so use an address that you control.
- `backend: anthropic` uses `base_url` too, for a gateway with the Anthropic protocol.
- With `backend: ollama` and a `base_url` on a different machine, kdeps does not install, start or fill Ollama. Pull the model there.

## The default: llamafile (file backend)

With no configuration at all, a chat that names no `model:` runs on PyBot, a
rule-based chatbot for a first test. It is not a language model. A chat that
names a model alias from the table below runs on the `file` backend: the
model is a [llamafile](https://github.com/Mozilla-Ocho/llamafile) - a single
self-contained binary that kdeps downloads, caches in `~/.kdeps/models/`, and
serves as a local OpenAI-compatible server. No ollama, no GPU, no API key.

```text
chat resource --> kdeps resolves model alias --> downloads llamafile (once)
                                              --> serves it locally
                                              --> request answered
```

Known model aliases map to Mozilla's HuggingFace llamafiles. Quantization is
part of the alias so you can trade size for quality:

| Alias | Model | Quant | Size |
|-------|-------|-------|------|
| `llama3.2` / `llama3.2:1b` | Llama 3.2 1B Instruct | Q4_K_M | ~1.1 GB |
| `ministral3` / `ministral3:3b` | Ministral 3 3B Instruct | Q4_K_M | ~3.1 GB |
| `llama3.2:1b-q6` | Llama 3.2 1B Instruct | Q6_K | ~1.3 GB |
| `llama3.2:1b-q8` | Llama 3.2 1B Instruct | Q8_0 | ~1.6 GB |
| `llama3.2:3b` | Llama 3.2 3B Instruct | Q4_K_M | ~2.2 GB |
| `llama3.1:8b` | Llama 3.1 8B Instruct | Q4_K_M | ~5.2 GB |

```bash
kdeps model --list      # all known aliases (the registry has 100+ models)
kdeps upgrade models       # newest registry (harvested nightly from HuggingFace)
```

A `chat:` resource's `model:` also accepts a direct URL, an absolute or relative path to
a `.llamafile`, or a bare filename looked up in `~/.kdeps/models/`.

## GGUF backend (llama.cpp)

The `gguf` backend serves GGUF model files through `llama-server` (llama.cpp). It has the same download-and-cache flow as `file`. kdeps installs `llama-server` the first time, when it is not in your `PATH`.

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: gguf
```

```text
chat resource --> kdeps resolves GGUF alias --> downloads .gguf (once)
                                            --> starts llama-server
                                            --> request answered
```

Some aliases are `qwen3`, `qwen3.5`, `qwen3.5:9b`, `gemma4` and `glm4`. See `kdeps model --list --type gguf` for the full registry. The `model:` field also accepts a direct URL, absolute/relative path to a `.gguf`, or a bare filename in `~/.kdeps/models/`.

Environment overrides: `KDEPS_LLAMA_SERVER_BIN` (binary path), `KDEPS_CTX_SIZE` (the default context). A chat sets its own with [`contextLength`](/reference/resources/llm#context-length).

## Ollama (opt-in)

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: ollama
  # base_url: http://custom-ollama:11434/v1   # optional override
```

When kdeps builds Docker images, it installs Ollama if you set `backend: ollama`. The `installOllama` workflow flag can force or stop this:

```yaml
# workflow.yaml
deploy:
  runtime:
    installOllama: true  # bake the ollama server into the image
```

See [Ollama: native options](#ollama-native-options) below for resource-level fields (`ollamaThink`, `ollamaKeepAlive`, ...).

## Where it runs

Backend configuration applies to every `chat:` resource. Each one reads its backend from `~/.kdeps/config.yaml`.

## Model configuration

Set the model per resource, in `model:` under `chat:`:

```yaml
# resources/my-resource.yaml
chat:
  model:
    name: llama3.2:1b    # which model to call
  context:
    role: user
    prompt: "{{ get('q') }}"
```

Set `name: router` under `model:` to delegate model selection to the router in `~/.kdeps/config.yaml` (see [Routing](#routing) below). Set `name: system` and/or `backend: system` under `model:` to follow the machine config (`~/.kdeps/config.yaml`) - it resolves like an omitted field but is explicit.

Backend, base URL, and API keys go in `~/.kdeps/config.yaml`:

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: file                # default: local llamafile, no server install
  # backend: ollama            # opt-in: requires the ollama server
  # base_url: http://localhost:11434/v1
  # openai_api_key: sk-...
  # anthropic_api_key: sk-ant-...
  # groq_api_key: ...
```

Run `kdeps config --edit` to open the config file, or edit it directly.

## OpenAI-compatible providers

OpenAI, Mistral, Together, Perplexity, Groq, DeepSeek, OpenRouter, xAI, HuggingFace, Cloudflare, Maritaca and Ernie are not compiled into kdeps. Each is a file in the `providers` asset set (`kdeps upgrade providers`) that declares the chat endpoint and the key's source. For each file, kdeps:

- registers a chat backend with that name, and exports the key from `config.yaml`
- lists the provider in setup, in `kdeps doctor`, and in the permitted values of the `backend:` field

OpenRouter has two special rules:

- Its free text models are in `models/openrouter` (collected each day; `kdeps upgrade models/openrouter`).
- Its provider file sets no `defaultModel`, so OpenRouter stays out of the auto-router's cloud fallback.

```text
providers/groq.yaml -> backend: groq -> llm.groq_api_key (config.yaml) -> GROQ_API_KEY -> POST url + chatPath
```

```yaml
# providers/groq.yaml (shipped)
version: 1.1.0
name: groq                         # the backend: value
label: Groq                        # display name
order: 80                          # position in provider lists and the setup prompt
configKey: groq_api_key            # llm.groq_api_key in ~/.kdeps/config.yaml
envVar: GROQ_API_KEY               # an explicit env var wins over config.yaml
defaultModel: openai/gpt-oss-120b   # last-resort pick when nothing local is installed
url: https://api.groq.com          # default host; llm.base_url overrides it
chatPath: /openai/v1/chat/completions   # chat completions path under url
embeddings: true                   # also serves OpenAI-compatible /embeddings
hosts: [groq.com]                  # identifies the provider from a base URL
```

`keyFallbacks` lists env vars read for the key when `envVar` and `configKey` are both unset. OpenRouter ships `keyFallbacks: [OPENAI_API_KEY]`.

`url` can refer to environment variables, for example `https://api.cloudflare.com/client/v4/accounts/${CLOUDFLARE_ACCOUNT_ID}/ai` for Cloudflare.

To add a different OpenAI-compatible provider, write one such file. During development, put it into `$KDEPS_ASSETS_SRC/providers/`. Or publish it to the asset set.

Anthropic, Google, Cohere, Bedrock and WatsonX have their own protocols and stay built in.

## Unified models list

The `models:` list under `llm:` in `~/.kdeps/config.yaml` is either a plain list (model names) or a router table (with routing metadata). `strategy:` under `llm:` switches between them.

## Plain list (no strategy)

Without `strategy:`, `models:` lists the model names that you use:

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: ollama
  models:
    - llama3.2:1b        # plain string entry
    - nomic-embed-text
```

Each entry is a plain model name. You can give models as strings (as above) or as objects with only the `model` field:

```yaml
# ~/.kdeps/config.yaml
llm:
  models:
    - model: llama3.2:1b  # object form (equivalent to "llama3.2:1b")
```

A `chat:` without a model uses the first one. The list does not limit the names: a `chat:` can name a model that is not in it. If an entry has a `backend` or a `base_url`, a `chat:` that names its model and no backend uses them. Models listed here are pre-pulled into Docker/ISO artifacts.

## Routing mode (with strategy)

When you set `strategy`, the models list is the list of router routes:

```yaml
# ~/.kdeps/config.yaml
llm:
  strategy: token_threshold
  models:
    - model: gpt-6-luna
      backend: openai
      max_tokens: 500
      default: true
    - model: gpt-6.2-sol
      backend: openai
      min_tokens: 501
```

You can also use plain string entries in routing mode (no `model:` key). They use the default `backend:` under `llm:`:

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: ollama
  strategy: fallback
  models:
    - llama3.2:1b          # plain string, uses backend: ollama
    - model: gpt-6.2-sol
      backend: openai
      priority: 1
```

## Entry fields

Each model entry supports these fields:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `model` | string | yes | Model identifier (e.g. `gpt-6.2-sol`, `llama3.2:1b`) |
| `backend` | string | no | Backend for this model (overrides `backend:` under `llm:`) |
| `base_url` | string | no | Custom API URL for this backend |
| `priority` | int | no | Fallback order (lower = tried first) |
| `min_tokens` | int | no | Minimum prompt tokens for token_threshold |
| `max_tokens` | int | no | Maximum prompt tokens for token_threshold |
| `cost_per_input_token` | float | no | Cost per 1K input tokens for cost_optimized |
| `cost_per_output_token` | float | no | Cost per 1K output tokens for cost_optimized |
| `default` | bool | no | Catch-all route when no other rule matches |

## Routing

Routing moves model selection from resource YAML to `~/.kdeps/config.yaml`. Set a resource's `model` to `router`, or `auto-router` for a zero-config version that ignores the `models:` list. The config's `strategy` then picks: `token_threshold`, `fallback`, `cost_optimized`, `round_robin`, or `auto` (hardware fit with `llmfit`).

See [Routing](/workflow/resources/llm-routing) for every strategy's config shape and resolution order.

## Supported backends

kdeps supports local backends (Llamafile, GGUF/llama.cpp, Ollama) and OpenAI-compatible APIs. The APIs are OpenAI, Anthropic, Google, Mistral, Groq, Together AI, Perplexity, Cohere, DeepSeek, xAI (Grok), OpenRouter, AWS Bedrock, IBM WatsonX, and self-hosted servers (vLLM, TGI, LocalAI, LlamaCpp). Per-provider snippets and model names: [LLM Provider Reference](/reference/llm-server/providers).

## Vertex AI (google cloud)

Target Google's Vertex AI endpoint instead of the standard AI Studio endpoint by setting `googleCloudProject` and `googleCloudLocation` on the `chat:` resource. The backend in `config.yaml` stays `google`. The two resource-level fields route the call to the regional Vertex endpoint.

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: google
  google_api_key: ...   # or use Application Default Credentials (ADC)
```

```yaml
# resources/example.yaml
chat:
  model:
    name: gemini-3.8-flash
    googleCloudProject: my-gcp-project   # GCP project ID
    googleCloudLocation: us-central1     # Vertex AI region
  context:
    prompt: "{{ get('q') }}"
```

Vertex AI uses Application Default Credentials when no `google_api_key` is present. Run `gcloud auth application-default login` to authenticate locally.

## Google: cached content and safety threshold

`googleCachedContent` names a Google AI CachedContent resource to attach to the request - pre-cache large context with the `google_cache_create` built-in tool, then reference it here. `googleHarmThreshold` controls how aggressively Google's safety filters block responses.

```yaml
# resources/example.yaml
chat:
  model:
    name: gemini-3.8-flash
    googleCachedContent: "cachedContents/my-cached-doc"   # CachedContent resource name
    googleHarmThreshold: 1   # 0 provider default, 1 block none, 2 few, 3 some, 4 most
  context:
    prompt: "{{ get('q') }}"
```

## OpenAI: legacy token param

Older OpenAI-compatible servers (Azure, some self-hosted) expect `max_tokens` instead of `max_completion_tokens`. Set `openAILegacyMaxTokens: true` to send the old parameter name. For the models that kdeps runs itself (llamafile and GGUF), kdeps always sends `max_tokens`.

```yaml
# resources/example.yaml
chat:
  model:
    openAILegacyMaxTokens: true   # send max_tokens instead of max_completion_tokens
    maxTokens: 1000
  context:
    prompt: "{{ get('q') }}"
```

## OpenAI: web search

`openAIWebSearch: true` attaches langchaingo's `llms.WithWebSearch` to each request, so OpenAI runs its server-side web search. Use it with a search-capable model such as `gpt-4o-search-preview`. Other models ignore the option. Only the `openai` backend applies it.

```yaml
# resources/example.yaml
chat:
  model:
    backend: openai
    name: gpt-4o-search-preview
    openAIWebSearch: true   # OpenAI performs web search before answering
  context:
    prompt: "{{ get('q') }}"
```

## Anthropic: prompt caching and extended output

You set Anthropic options on each resource, not in `config.yaml`.

### Prompt caching

`promptCaching: true` adds the `anthropic-beta: prompt-caching-2024-07-31` header. Anthropic caches the first qualifying prefix of the prompt (system + long context). Reduces latency and cost on repeated long system prompts.

```yaml
# resources/example.yaml
chat:
  model:
    name: claude-sonnet-5-5
    promptCaching: true
  context:
    scenario:
      - role: system
        prompt: |
          You are an expert assistant with access to the following reference material:
          [... long document ...]
        cacheControl: "ephemeral"   # mark this message as the cache boundary
```

### Extended output (128k tokens)

`anthropicExtendedOutput: true` enables 128K output tokens and adds the `interleaved-thinking-2025-05-14` beta header automatically.

```yaml
# resources/example.yaml
chat:
  model:
    name: claude-sonnet-5-5
    anthropicExtendedOutput: true
    maxTokens: 16000
  context:
    prompt: "{{ get('q') }}"
```

### Custom beta headers

Give beta feature strings with `anthropicBetaHeaders`:

```yaml
# resources/example.yaml
chat:
  model:
    name: claude-sonnet-5-5
    anthropicBetaHeaders:
      - output-128k-2025-02-19
      - interleaved-thinking-2025-05-14
```

## Ollama: native options

Extra controls for the Ollama backend, set per resource.

```yaml
# resources/example.yaml
chat:
  model:
    ollamaThink: true          # enable extended thinking (requires a thinking-capable model)
    ollamaKeepAlive: "5m"      # keep model in memory for 5 min after the request completes
    ollamaPullModel: true      # pull the model automatically if it is not present
    ollamaPullTimeout: "10m"   # how long to wait for the pull before failing
  context:
    prompt: "{{ get('q') }}"
```

These options work together with tools, pictures and JSON answers.

A prompt that is longer than the context:

- Ollama's OpenAI endpoint drops the start of such a prompt, with no error. kdeps does not let that happen: it [makes a summary](/reference/workflow/tools#longer-than-the-context-of-the-model) of the older messages, or the call fails.
- If the default context of your Ollama is smaller than 8192 tokens and a prompt does not fit, kdeps asks for 8192.
- For a longer prompt, set `contextLength`.

`ollamaKeepAlive` accepts Go duration strings: `"0"` unloads immediately. `"-1"` keeps the model loaded indefinitely. `"5m"`, `"1h"`, and other durations set a timed expiry.

## Streaming

`streaming: true` sends the reply of a chat to the HTTP caller while the model writes it. It works with every backend. See [Stream the reply](/reference/resources/llm#stream-the-reply).

## Feature support

| Feature | Ollama | OpenAI | Anthropic | Google | Mistral | Groq |
|---------|--------|--------|-----------|--------|---------|------|
| JSON Response | Yes | Yes | Partial | Yes | Yes | Yes |
| Tools/Functions | Yes | Yes | Yes | Yes | Yes | Yes |
| Vision | Yes* | Yes | Yes | Yes | Yes | Yes |
| Streaming | Yes | Yes | Yes | Yes | Yes | Yes |

*Needs a model with vision support (for example, `llama3.2-vision`)

## Troubleshooting

### Ollama connection issues

If kdeps cannot connect to Ollama:
1. Check Ollama is running: `ollama list`
2. Verify the URL in config.yaml (default: `http://localhost:11434`)
3. Check firewall settings

### API key issues

If you get authentication errors:
1. Make sure that the key is in `~/.kdeps/config.yaml`
2. Or export the env var: `export OPENAI_API_KEY=sk-...`
3. Check the key has the correct permissions

### Model not found

If the model is not available:
1. For Ollama: Pull the model first with `ollama pull model-name`
2. For APIs: Verify the model name matches the provider's documentation
3. Check you have access to the model in your API account

### Rate limiting

kdeps retries a rate-limited model by itself (see [Busy model](#busy-model-retries-and-fallback)). To repeat the whole resource after that, configure `onError`.

::: warning Each repeat makes all the calls of the chat again
A chat makes 4 calls to a model that stays busy: one call and 3 retries. So `maxRetries: 3` is 12 calls. Set `retries: 0` on the model to make it 3, as in this example.
:::

<div v-pre>

```yaml
# resources/example.yaml
flow:
  onError:
    action: retry
    maxRetries: 3
    retryDelay: 5s
chat:
  model:
    retries: 0         # onError does the retries
  context:
    prompt: "{{ get('q') }}"
```

</div>

### Model provider error in the stream

Some hosts accept a streamed request with HTTP 200 and then send the failure as a stream line. OpenRouter does this when the host of a free model is busy:

```text
data: {"error":{"code":503,"message":"Provider returned error","metadata":{"raw":"..."}}}
```

kdeps fails the chat with this line. It does not return an empty answer.

- **The error** names the code, the provider and the message, for example `model provider error (code 503, provider Venice): Provider returned error: ...`.
- **A retry:** if this line is the first data line, kdeps sends the request again (see [Busy model](#busy-model-retries-and-fallback)).
- **If the error stays,** wait, or select a different model with `kdeps model <name>`.
- **Not streamed:** an answer of HTTP 200 whose body is only an error object fails the same way.

### Busy model: retries and fallback

A model is busy or rate-limited in two cases:

- The provider answers with a status in the `chat-retries` event (429, 500, 502, 503, 504, 520-524, 529).
- The first data line of a stream is an error with such a code.

kdeps then sends the same request again before any answer text reaches the chat, so streamed text is never doubled. An error after some answer text is not retried this way.

- The number of retries is `model.retries`, else the `chat-retries` event (3).
- The first wait is 2 seconds. Each retry doubles it, up to 30 seconds.
- A `Retry-After` header from the provider replaces the wait. If it is longer than 60 seconds, kdeps stops the retries at once.
- OpenRouter free models keep their own rule: a provider 429 moves the call to the next free model.

The retry block of `~/.kdeps/events/chat-retries.yaml` changes these values:

```yaml
# ~/.kdeps/events/chat-retries.yaml
name: chat-retries
items: 3                      # retries
run: cap
retry:
  statuses: [429, 500, 502, 503, 504, 520, 521, 522, 523, 524, 529]
  backoffMs: 2000             # first wait; each retry doubles it
  maxBackoffMs: 30000         # longest wait
  retryAfterMaxSeconds: 60    # a longer Retry-After stops the retries
```

When the retries run out, the `model-busy-fallback` event selects what the chat does:

| `fallback` | Result |
|---|---|
| `error` (default) | The chat fails with `MODEL_UNAVAILABLE` or `MODEL_RATE_LIMITED` and a next step. A served API answers 503. |
| `pybot` | PyBot (the built-in rule-based bot) answers. The reply starts with the notice, and the log shows it. |
| `pybot-quiet` | PyBot answers. The reply has no notice. The log shows it at info level. |

```yaml
# ~/.kdeps/events/model-busy-fallback.yaml
name: model-busy-fallback
fallback: pybot
notice: "Model {model} is busy (provider status {status}), so PyBot answered instead."
```

- **PyBot answers only the busy request.** The next request goes to the model again.
- **PyBot calls no tools,** so its answer ends the chat's tool rounds.
- **Only a busy model falls back.** A bad key, an unknown model or a timeout fails with its own error. A chat on PyBot does not fall back.
- **If PyBot cannot start** (for example, offline and not downloaded), the chat fails with the busy model's error.

### Served API: model errors

When the model call fails, a served workflow does not answer `500 Internal server error`. It answers with the status, the code and a next step below, and `error.details` names the provider status, the model and the backend:

```json
{
  "success": false,
  "error": {
    "code": "MODEL_UNAVAILABLE",
    "message": "Model x/y:free failed (provider status 503): provider Venice: Provider returned error: upstream is busy. The model host is busy or down. Retry later, or pick another model with: kdeps model OTHER_MODEL_ID",
    "details": {
      "providerStatus": 503,
      "model": "x/y:free",
      "backend": "openrouter",
      "nextStep": "The model host is busy or down. Retry later, or pick another model with: kdeps model OTHER_MODEL_ID"
    }
  }
}
```

| Provider status | Served status | `error.code` |
|---|---|---|
| 429 | 503 | `MODEL_RATE_LIMITED` |
| 500, 502, 503, 504, 520-524, 529 | 503 | `MODEL_UNAVAILABLE` |
| 401, 403 | 502 | `MODEL_AUTH_FAILED` |
| 402 | 502 | `MODEL_QUOTA_EXCEEDED` |
| 404 | 502 | `MODEL_NOT_FOUND` |
| the messages are longer than the context of the model | 502 | `MODEL_CONTEXT_TOO_LONG` |
| [`deploy.limits`](/workflow/usage#limits) was reached, so kdeps made no call | 429 or 422 | `USAGE_LIMIT_REACHED` |
| 400, 413, 422 | 502 | `MODEL_REQUEST_REJECTED` |
| host not reachable | 503 | `MODEL_UNREACHABLE` |
| time limit reached | 504 | `MODEL_TIMEOUT` |
| local model (PyBot, llamafile, GGUF) could not be downloaded or started | 503 | `MODEL_NOT_STARTED` |
| any other | 502 | `MODEL_ERROR` |

`error.message` keeps at most 300 characters of the provider message and removes values that look like keys or tokens. The map is `pkg/executor/llm/model_errors.yaml`.

## Self-hosted LLM appliance

Deploy a dedicated OpenAI-compatible server with `kdeps model-server` (Docker, ISO, Kubernetes), then point this host at it with `backend: openai` and `base_url`.

Stock engines: `ollama`, `llamafile`, `llama-server` / `gguf`, `llamacpp`, `vllm`, `tgi`, `sglang`, `localai`, `openai-compat`.

```bash
kdeps model-server engines
kdeps model-server build --engine ollama --model llama3.2 --tag myorg/llm:1
kdeps model-server client-config --save --url http://192.168.1.50:8000/v1   # on this host
```

```yaml
llm:
  backend: openai
  base_url: http://192.168.1.50:8000/v1
```

See [LLM server appliance](/llm-server/) and [Model server commands](/reference/llm-server/cli).

## See also

- [LLM provider reference](/reference/llm-server/providers) - Per-provider config snippets and model names
- [LLM resource](/workflow/resources/llm) - Complete LLM resource documentation
- [Function calling](/workflow/tools) - LLM function calling
- [Docker deployment](/deploy/docker) - Deploying with local models

