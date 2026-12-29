# LLM server appliance example

Standalone OpenAI-compatible inference: no workflow path.

## Quick start

```bash
# See the engines, and the model files for the llamafile and GGUF engines
kdeps llm list
kdeps llm models
kdeps llm show ollama
kdeps llm show vllm

# Preview Dockerfile
kdeps llm build --engine ollama --model llama3.2 --show-dockerfile
kdeps llm build --engine vllm --model facebook/opt-125m --gpu cuda --show-dockerfile

# Build and run (requires Docker)
kdeps llm build --engine ollama --model llama3.2 --tag kdeps-llm-ollama:dev
kdeps llm run --engine ollama --model llama3.2 --tag kdeps-llm-ollama:dev --build=false -p 8000

# The same, for clients that send a key
LLM_API_KEY=my-key kdeps llm run --engine ollama --model llama3.2 -p 8000

# A model file of your own
kdeps llm run --engine llama-server --model ./my-model.gguf

# Kubernetes manifests
kdeps llm export k8s --engine ollama --image kdeps-llm-ollama:dev --model llama3.2 -o llm.yaml

# Four vLLM pods with two GPUs each, behind the llm-d router
kdeps llm export k8s --engine vllm --image kdeps-llm-vllm:dev --model Qwen/Qwen3-32B \
  --gpu cuda --gpus 2 --replicas 4 --router llm-d -o llm.yaml

# One large model over two machines with eight GPUs each (needs LeaderWorkerSet)
kdeps llm export k8s --engine vllm --image kdeps-llm-vllm:dev --model REPLACE/WITH-A-LARGE-MODEL \
  --gpu cuda --gpus 8 --nodes 2 --rdma-resource rdma/ib -o llm.yaml

# Client host config
kdeps llm client-config --save --url http://127.0.0.1:8000/v1
```

## Stock engines

| ID | Notes |
|----|--------|
| `ollama` | Local pull/serve |
| `llamafile` | One llamafile, in the image |
| `llama-server` / `gguf` / `llamacpp` | One GGUF file, in the official llama.cpp image |
| `vllm` / `tgi` / `sglang` | GPU: pass `--gpu cuda` |
| `localai` | OpenAI drop-in |
| `openai-compat` | Template for any `/v1` image |

Custom recipe: copy `custom-recipe.yaml` to `./llm-servers/` or `~/.kdeps/llm-servers/`.

Many models for one query: put your servers in `coordinator.yaml`, then run `kdeps llm coordinator --file coordinator.yaml`.

Docs: [LLM server](../../docs/v2/llm-server/index.md) - [CLI](../../docs/v2/reference/llm-server/cli.md)
