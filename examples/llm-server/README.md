# LLM server appliance example

Standalone OpenAI-compatible inference: no workflow path.

## Quick start

```bash
# See the engines, and the model files for the llamafile and GGUF engines
kdeps model-server engines
kdeps model --list
kdeps model-server show ollama
kdeps model-server show vllm

# Preview Dockerfile
kdeps model-server build --engine ollama --model llama3.2 --show-dockerfile
kdeps model-server build --engine vllm --model facebook/opt-125m --gpu cuda --show-dockerfile

# Build and run (requires Docker)
kdeps model-server build --engine ollama --model llama3.2 --tag kdeps-llm-ollama:dev
kdeps model-server run --engine ollama --model llama3.2 --tag kdeps-llm-ollama:dev --build=false -p 8000

# The same, for clients that send a key
LLM_API_KEY=my-key kdeps model-server run --engine ollama --model llama3.2 -p 8000

# A model file of your own
kdeps model-server run --engine llama-server --model ./my-model.gguf

# Kubernetes manifests
kdeps model-server export k8s --engine ollama --image kdeps-llm-ollama:dev --model llama3.2 -o llm.yaml

# Four vLLM pods with two GPUs each, behind the llm-d router
kdeps model-server export k8s --engine vllm --image kdeps-llm-vllm:dev --model Qwen/Qwen3-32B \
  --gpu cuda --gpus 2 --replicas 4 --router llm-d -o llm.yaml

# One large model over two machines with eight GPUs each (needs LeaderWorkerSet)
kdeps model-server export k8s --engine vllm --image kdeps-llm-vllm:dev --model REPLACE/WITH-A-LARGE-MODEL \
  --gpu cuda --gpus 8 --nodes 2 --rdma-resource rdma/ib -o llm.yaml

# The llm-d router in front of two model servers on plain computers, with no Kubernetes (a release after 3.49.0)
kdeps model-server router --engine vllm --model Qwen/Qwen3-32B \
  --server 10.0.0.10:8000 --server 10.0.0.11:8000 --start

# A server that reads the prompts and a server that writes the answers, with no Kubernetes (a release after 3.50.0)
kdeps model-server run --engine vllm --model Qwen/Qwen3-32B --gpu cuda -d --role prefill --address 10.0.0.10
kdeps model-server run --engine vllm --model Qwen/Qwen3-32B --gpu cuda -d --role decode --address 10.0.0.11
kdeps model-server router --engine vllm --model Qwen/Qwen3-32B \
  --server 10.0.0.11:8000 --prefill-server 10.0.0.10:8000 --start

# Client host config
kdeps model-server client-config --save --url http://127.0.0.1:8000/v1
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

Many models for one query: put your servers in `coordinator.yaml`, then run `kdeps model-server coordinator --file coordinator.yaml`.

Docs: [LLM server](../../docs/v2/llm-server/index.md) - [CLI](../../docs/v2/reference/llm-server/cli.md)
