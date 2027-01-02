# LLM provider reference

Overview: [LLM backends](/workflow/resources/llm-backends).


Per-provider configuration for all backends supported by kdeps. Backend and API keys go in `~/.kdeps/config.yaml`. See [LLM backends](/workflow/resources/llm-backends) for routing and streaming.

These OpenAI-compatible providers are YAML files in the `providers` asset set, not code: OpenAI, Mistral, Together, Perplexity, Groq, DeepSeek, OpenRouter, xAI, HuggingFace, Cloudflare, Maritaca, Ernie, AI API. `kdeps upgrade providers` refreshes their endpoints. To add a provider, add a file. See [OpenAI-compatible providers](/workflow/resources/llm-backends#openai-compatible-providers).

Every model here is probabilistic: the same prompt can return different text each call. Determinism comes from the [workflow](/workflow/) around the model, not from the model. See [Deterministic by design](/reference/start/why-kdeps#deterministic-by-design).

## Local backends

kdeps runs models locally with no API key: `file` (llamafile, and PyBot for a chat with no `model:`),
`gguf` (llama.cpp), or `ollama` (opt-in, requires the Ollama server). Setup,
model alias tables, and the Docker `installOllama` flag live on one page - see
[LLM backends - local backends](/workflow/resources/llm-backends#the-default-llamafile-file-backend).

## Cloud backends

Any API that implements the OpenAI chat completions API works with kdeps.

The tables show the models that kdeps knows, as of December 2026. Providers add and
remove models often. You can use each model that your provider has: put its name in
`name:` below `model:`. If a call fails with "model not found", see the model list of
the provider. The default is the model that `auto-router` uses when no local model is
installed.

## OpenAI

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: openai
  openai_api_key: sk-...
```

| Model | Description |
|-------|-------------|
| `gpt-6.3-astra` | Most capable |
| `gpt-6.2-sol` | Balanced capability and cost |
| `gpt-6-luna` | Fast, lowest cost. The default |

Azure and older-compat servers: see [LLM Backends - legacy token param](/reference/llm-server/providers#openai-legacy-token-param).

The GPT-5 and GPT-6 models think before they answer. They have these rules:

- They do not accept `temperature` and `topP`. kdeps leaves them out and writes a warning in the log.
- `gpt-6-luna` and the older `gpt-6-sol` and `gpt-5.6` call tools only without thinking (`gpt-6.2-sol` in the table is a later model with no such limit). When a chat has tools and no `thinking:`, kdeps turns thinking off for the call.

## Anthropic (claude)

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: anthropic
  anthropic_api_key: sk-ant-...
```

| Model | Description |
|-------|-------------|
| `claude-opus-5-6` | Most capable for general work |
| `claude-sonnet-5-5` | Balanced speed and capability. The default |
| `claude-haiku-5-5` | Fastest, lowest cost |

Prompt caching, extended 128K output, and custom beta headers: see
[LLM Backends - Anthropic](/reference/llm-server/providers#anthropic-prompt-caching-and-extended-output).

Claude Opus 4.7 and later, and the Claude 5 Opus, Sonnet and Fable models, do not
accept `temperature`, `topP` and `topK`. kdeps leaves them out and writes a warning in
the log. Without `maxTokens`, an answer can have 16,000 tokens, thinking included.

## Google (gemini / vertex AI)

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: google
  google_api_key: ...   # AI Studio key; omit to use Application Default Credentials for Vertex AI
```

| Model | Description |
|-------|-------------|
| `gemini-3.8-flash` | Fast, reads images. The default |
| `gemini-3.5-flash-lite` | Small, lowest cost |

**Vertex AI:** Set `googleCloudProject` and `googleCloudLocation` on the `chat:` resource to route to Vertex AI instead of AI Studio. See [LLM Backends - Vertex AI](/reference/llm-server/providers#vertex-ai-google-cloud).

CachedContent and safety threshold options (`googleCachedContent`, `googleHarmThreshold`): see [LLM Backends - Google](/reference/llm-server/providers#google-cached-content-and-safety-threshold).

## Mistral

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: mistral
  mistral_api_key: ...
```

| Model | Description |
|-------|-------------|
| `mistral-large-latest` | Most capable. The default |
| `mistral-5-flash` | Fast |
| `mistral-small-latest` | Small, lowest cost |

## Groq

Ultra-fast inference with Groq hardware.

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: groq
  groq_api_key: ...
```

| Model | Description |
|-------|-------------|
| `openai/gpt-oss-120b` | Most capable open model. The default |
| `openai/gpt-oss-20b` | Fastest |

## Together AI

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: together
  together_api_key: ...
```

| Model | Description |
|-------|-------------|
| `deepseek-ai/DeepSeek-V4.1-Flash` | Fast, long context. The default |
| `Qwen/Qwen3.5-9B` | Small, lowest cost |

## Perplexity

Search-augmented LLM responses.

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: perplexity
  perplexity_api_key: ...
```

| Model | Description |
|-------|-------------|
| `sonar` | Fast, with web search. The default |
| `sonar-pro` | Deeper web search |

Perplexity ended the support of this API on September 27, 2026. The Sonar models still
answer, but Perplexity can stop them at any time.

## Cohere

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: cohere
  cohere_api_key: ...
```

| Model | Description |
|-------|-------------|
| `command-a-plus-05-2026` | Most capable. The default |
| `command-a-03-2025` | Long context |
| `command-r7b-12-2024` | Fast and small |

## DeepSeek

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: deepseek
  deepseek_api_key: ...
```

| Model | Description |
|-------|-------------|
| `deepseek-flash` | Fast. The default |
| `deepseek-v4-pro` | Flagship |

## xAI (grok)

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: xai
  xai_api_key: xai-...
```

| Model | Description |
|-------|-------------|
| `grok-4.7` | Most capable. The default |
| `grok-4.6` | Previous generation |

## OpenRouter

One backend for the models OpenRouter hosts. `/model list` shows the free ones: text models whose prompt and completion prices are both zero. That list is `models/openrouter`, harvested daily from the public models API (`make harvest-openrouter`) and refreshed with `kdeps upgrade models/openrouter`. A model you name yourself still works, including a paid id and `openrouter/free`. OpenRouter has no single default model, so it stays out of auto-router's cloud fallback.

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: openrouter
  openrouter_api_key: sk-or-...   # or OPENROUTER_API_KEY; falls back to OPENAI_API_KEY when both are unset
```

Ids use the `provider/model` form, for example `google/gemma-4-31b-it:free`. The live catalog is at [openrouter.ai/models](https://openrouter.ai/models).

## AI API (aiapi.network)

One key for hosted models from several labs. Get a key at [aiapi.network/keys](https://aiapi.network/keys).

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: aiapi-network
  aiapi_network_api_key: ...   # or AIAPI_NETWORK_API_KEY
```

Put the model in `name:` below `model:`, for example `glm-5.3-flash` or `gpt-6.1-terra`. The provider file sets no default model, so it stays out of auto-router's cloud fallback.

## AWS bedrock

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: bedrock
```

Authenticates with the standard AWS SDK credential chain, not with a `config.yaml` API key. Set `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and `AWS_REGION` as environment variables (or use an IAM instance role). `model` is the Bedrock model ID for your region, for example `meta.llama3-1-70b-instruct-v1:0` (Anthropic models on Bedrock use the `anthropic.` prefix).

## IBM WatsonX

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: watsonx
  watsonx_api_key: ...
```

Also requires `WATSONX_PROJECT_ID` as an environment variable (no `config.yaml` field for it). `model` is a WatsonX model ID, e.g. `ibm/granite-13b-chat-v2` or `meta-llama/llama-3-70b-instruct`.

## Self-hosted solutions

kdeps works with any self-hosted solution that implements the OpenAI API: vLLM, Text Generation Inference (TGI), LocalAI, LlamaCpp Server, LM Studio.

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: openai
  base_url: http://your-vllm-server:8000/v1
```

## Custom base URL

To override the default API URL, use `base_url`:

```yaml
# Azure OpenAI
llm:
  backend: openai
  base_url: "https://my-resource.openai.azure.com/openai/deployments/my-deployment"
  openai_api_key: ...
```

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

## See also

- [LLM backends](/workflow/resources/llm-backends) - Routing, streaming, feature matrix
- [LLM resource](/workflow/resources/llm) - Complete LLM resource documentation
