# LLM Backend Examples

This directory contains examples of different LLM backend configurations.

## Files

- **llm.yaml** - The chat of this example. It runs on Ollama because `workflow.yaml` sets `KDEPS_DEFAULT_BACKEND: ollama`
- **llm-backend-example.yaml** - A second chat with a context length. To use it, add the route `/api/v1/chat-backend` to `workflow.yaml` and name `llmWithBackend` in a response step
- **response.yaml** - API response resource example

## Docker Build Configuration

To use Ollama in Docker builds, set `installOllama: true` in your workflow:

```yaml
deploy:
  runtime:
    installOllama: true  # Install Ollama for local LLM support
```

For cloud-only workflows:
```yaml
deploy:
  runtime:
    installOllama: false  # Skip Ollama installation
```

## Backend Options

### Local Backend

#### Ollama
```yaml
chat:
  model:
    backend: ollama  # with no backend, kdeps uses its own: file (a llamafile)
    baseUrl: http://localhost:11434  # optional
  context:
    contextLength: 8192  # The context of the model in tokens (8192 is the default)
```

### Cloud Backends

#### OpenAI
```yaml
chat:
  apiKey: "{{ env('OPENAI_API_KEY') }}"
  model:
    backend: openai
    name: gpt-6.2-sol
```

#### Anthropic (Claude)
```yaml
chat:
  apiKey: "{{ env('ANTHROPIC_API_KEY') }}"
  model:
    backend: anthropic
    name: claude-sonnet-5-5
```

#### Google (Gemini)
```yaml
chat:
  apiKey: "{{ env('GOOGLE_API_KEY') }}"
  model:
    backend: google
    name: gemini-3.8-flash
```

#### Groq
```yaml
chat:
  apiKey: "{{ env('GROQ_API_KEY') }}"
  model:
    backend: groq
    name: llama-3.1-70b-versatile
```

#### Together AI
```yaml
chat:
  apiKey: "{{ env('TOGETHER_API_KEY') }}"
  model:
    backend: together
    name: meta-llama/Meta-Llama-3.1-70B-Instruct-Turbo
```

#### Cohere
```yaml
chat:
  apiKey: "{{ env('COHERE_API_KEY') }}"
  model:
    backend: cohere
    name: command-a-plus-05-2026
```

#### Mistral AI
```yaml
chat:
  apiKey: "{{ env('MISTRAL_API_KEY') }}"
  model:
    backend: mistral
    name: mistral-large-latest
```

#### Perplexity
```yaml
chat:
  apiKey: "{{ env('PERPLEXITY_API_KEY') }}"
  model:
    backend: perplexity
    name: sonar
```

#### DeepSeek
```yaml
chat:
  apiKey: "{{ env('DEEPSEEK_API_KEY') }}"
  model:
    backend: deepseek
    name: deepseek-chat
```

## Context Length Options

- 4096 (4k)
- 8192 (8k) - Default
- 16384 (16k)
- 32768 (32k)
- 65536 (64k)
- 131072 (128k)
- 262144 (256k)

## Automatic Model Management

When using the LLM executor with Ollama, models are automatically downloaded and served based on the backend configuration. This happens transparently when the workflow is executed.

### Manual Model Management

You can also manage models manually:

```go
import "github.com/kdeps/kdeps/v3/pkg/executor/llm"

manager := llm.NewModelManager(logger)

// Download a model
err := manager.DownloadModel("ollama", "llama3.2:1b")

// Serve a model
err := manager.ServeModel("ollama", "llama3.2:1b", "localhost", 11434)
```
