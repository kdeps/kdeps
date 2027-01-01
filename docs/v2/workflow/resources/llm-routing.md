---
searchWords: second model takes over when the first model fails fallback
---

# Routing

Routing delegates model selection from resource YAML to [config](/workflow/resources/llm-backends). It applies wherever a `chat:` resource runs. Set a resource's `model` field to `router`:

```yaml
# resources/llm.yaml
chat:
  model:
    name: router       # delegate to config.yaml router
  context:
    role: user
    prompt: "{{ get('q') }}"
```

The router in `~/.kdeps/config.yaml` selects which model to use based on the configured strategy.

## Strategy: `token_threshold`

Routes by estimated prompt token count. The first entry where `min_tokens <= tokens <= max_tokens` wins. Falls through to the entry with `default: true` when no range matches.

```yaml
# ~/.kdeps/config.yaml
llm:
  strategy: token_threshold
  models:
    - model: gpt-6-luna
      backend: openai
      max_tokens: 500         # short prompts use this
      default: true
    - model: gpt-6.2-sol
      backend: openai
      min_tokens: 501         # long prompts use this
```

kdeps estimates token counts with tiktoken.

## Strategy: `fallback`

Tries the routes in priority order. When a call fails, the log shows the error, and kdeps calls the next route. The step fails only when all routes fail.

```yaml
# ~/.kdeps/config.yaml
llm:
  strategy: fallback
  models:
    - model: claude-sonnet-5-5
      backend: anthropic
      priority: 1
    - model: gpt-6.2-sol
      backend: openai
      priority: 2
    - model: llama3.2:1b
      backend: ollama
      priority: 3
      default: true
```

kdeps tries lower `priority` values first. A route without `priority` has the value 0, so it comes before 1.

- A route that is not the last one gets one try, with no wait. To repeat a busy model first, set `retries` in `model:` of the `chat:`.
- The step stays on the route that answered, also for its tool rounds and its judges.
- Each route uses its own `base_url`. A route without one uses `llm.base_url` only if its backend is `llm.backend`.
- A local route (`file`, `gguf`, `ollama`) starts its model when its turn comes, so the first answer can take longer.

## Strategy: `cost_optimized`

Selects the cheapest route based on cost per 1K input tokens.

```yaml
# ~/.kdeps/config.yaml
llm:
  strategy: cost_optimized
  models:
    - model: gpt-6-luna
      backend: openai
      cost_per_input_token: 0.0001    # $0.10 for 1M tokens
    - model: claude-sonnet-5-5
      backend: anthropic
      cost_per_input_token: 0.002     # $2 for 1M tokens
      default: true
```

kdeps uses zero for a nil cost. If two routes have the same cost, kdeps uses `default: true`.

## Strategy: `round_robin`

Distributes requests evenly across models using an atomic counter.

```yaml
# ~/.kdeps/config.yaml
llm:
  strategy: round_robin
  models:
    - model: gpt-6.2-sol
      backend: openai
    - model: claude-sonnet-5-5
      backend: anthropic
```

The key of each counter is a fingerprint of the model list. As a result, different route configurations keep independent counters.

In a chat with `loop:`, each [subagent](/reference/agent-loop/subagent#many-model-servers) also gets the next route. Thus many subagents use all the model servers of the list, not only the one of the chat.

## Strategy: `auto`

Picks the best hardware-fit model among `models` using [`llmfit`](https://github.com/AlexsJones/llmfit) (`brew install AlexsJones/llmfit/llmfit`), instead of a fixed rule like `token_threshold`/`cost_optimized`/`round_robin`.

```yaml
# ~/.kdeps/config.yaml
llm:
  strategy: auto
  models:
    - model: llama3.2
      backend: file
    - model: qwen2.5:7b
      backend: gguf
    - model: gpt-6.2-sol
      backend: openai
      default: true          # only ever used as the fallback -- see below
```

kdeps gives a score only to entries on a local backend (`file`, `gguf`, `ollama`), because `llmfit` measures hardware fit. kdeps uses a cloud entry only through `default: true`, when no local entry gets a score. If `llmfit` is not installed, routing uses the fallback in the same way. kdeps calculates the `llmfit` index one time for each process and keeps it in a cache.

## Which route answered

The `meta` of the answer names the model and the backend of the route that the chat called, not `router`. With `fallback`, it is the route that answered.

```json
{"success": true, "data": {}, "meta": {"model": "qwen2.5-coder", "backend": "openai"}}
```

## Check the settings

`kdeps validate` and `kdeps run` read the settings before the first request:

- `name: router` under `model:` without a `strategy` or without `models` stops with an error.
- A wrong key, strategy or backend gives a warning, with the nearest correct name.
- A `cost_optimized` list without costs gives a warning.

## `auto-router`: zero-config, fully automatic

`auto` scores *your* `models:` list under `llm:`: you pick the candidates, `auto` picks among them. `auto-router` needs no `models:` entry. Set a resource's `model` field to `auto-router` and kdeps discovers everything itself, every time it runs:

```yaml
# resources/llm.yaml
chat:
  model:
    name: auto-router   # zero config -- ignores llm.models/router entirely
  context:
    role: user
    prompt: "{{ get('q') }}"
```

Resolution order, with no config required:

1. **Best-fit installed local model** - `llmfit` gives a score to each cached llamafile, loadable GGUF, and pulled Ollama tag, as in the local tier of `auto`. This step needs `llmfit` on `PATH`. If `llmfit` is not installed, kdeps skips this step (no cost).
2. **Cloud fallback** - the first provider that has an API key env var (`OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, ...) and a known representative model (`gpt-6.2-sol` for OpenAI, `claude-sonnet-5-5` for Anthropic, ...). kdeps does not use providers with no single default model (OpenRouter, Hugging Face, Bedrock, Watsonx, ...). The list includes the free models of OpenRouter, from `models/openrouter`.
3. **Built-in default** - if the two steps above find nothing, kdeps uses PyBot, the small built-in stand-in. This is the same model that kdeps uses when you do not set `model:`.

## See also

- [LLM backends & routing](/workflow/resources/llm-backends) - backend configuration and the unified models list
