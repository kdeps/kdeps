# LLM commands

Overview: [kdeps LLM server](/llm-server/).


`kdeps llm` provisions standalone LLM server appliances. These are not agent packages - there is no workflow path argument.

Architecture, stock recipes, and client wiring: [LLM server appliance](/llm-server/).

## Stock engines

```bash
kdeps llm list
```

| ID | Typical use |
|----|-------------|
| `ollama` | Ollama downloads and serves the model |
| `llamafile` | One llamafile, in the image |
| `llama-server` / `gguf` / `llamacpp` | One GGUF file, in the official llama.cpp image |
| `vllm` | GPU high-throughput (requires `--gpu`) |
| `tgi` | Hugging Face TGI (requires `--gpu`) |
| `sglang` | SGLang (requires `--gpu`) |
| `localai` | LocalAI OpenAI drop-in |
| `openai-compat` | Template for any OpenAI-compat image |

Override or add recipes in `~/.kdeps/llm-servers/*.yaml` or `./llm-servers/*.yaml`.

## kdeps llm models

List the llamafile and GGUF models that kdeps knows by name. Give a text to see only the names that contain it. The `FROM` column is the HuggingFace repository of the file.

```bash
kdeps llm models
kdeps llm models qwen
kdeps llm models --type gguf
kdeps llm models --type llamafile
kdeps upgrade models      # newest registries (GGUF + Chinese labs: Qwen, DeepSeek, Yi, ...)
```

## kdeps llm list

List stock and user/project recipes.

```bash
kdeps llm list
```

## kdeps llm show

```bash
kdeps llm show ollama
kdeps llm show vllm
```

Prints ports, health path, model strategy, engine command, and a `client-config` example.

## kdeps llm client-config

Point kdeps at an appliance, or at any server with an OpenAI-compatible `/v1`. The command prints the lines for `~/.kdeps/config.yaml`, or with `--save` writes them there.

| Flag | Description |
|------|-------------|
| `--url` | OpenAI-compat base URL (required), e.g. `http://host:8000/v1` |
| `--save` | Write the settings to `~/.kdeps/config.yaml`. Your comments and your other settings stay |
| `--api-key` | The key of the server, when it asks for one |
| `--model` | The model of a chat that names none. With `--save`, kdeps uses the model of the server when it has only one |
| `--format` | `yaml` (default), `env`, or `export` |

```bash
kdeps llm client-config --save --url http://192.168.1.50:8000/v1
kdeps llm client-config --url http://192.168.1.50:8000/v1
kdeps llm client-config --url http://llm:8000/v1 --format export
kdeps llm client-config --url http://host:8000/v1 --model llama3.2 --api-key secret
```

`--save` asks the server for its models first. When the server refuses the key, nothing is saved. When it does not answer, kdeps saves the settings and shows a warning. `--save` never replaces another `openai_api_key` or your own `models:` list. It says what to change.

## kdeps llm build

Build a Docker image for an appliance.

| Flag | Description |
|------|-------------|
| `--engine` | Recipe id (required) |
| `--model` | The model to serve. See [Which model](#which-model) |
| `--tag` | Image tag (default `kdeps-llm-<engine>:latest`) |
| `--gpu` | `cuda` \| `rocm` \| `intel` \| `vulkan` (required when recipe `resources.gpu: required`) |
| `--show-dockerfile` | Print the Dockerfile and its scripts; do not build |
| `--pull-at-build` | Download the model during the build. The server then starts with no network |
| `--api-key-env` | Name of the variable with the API key (default `LLM_API_KEY`) |
| `--require-auth` | The container does not start without an API key |
| `--no-client-hint` | Skip printing client-config after build |

```bash
kdeps llm build --engine ollama --model llama3.2 --tag myorg/llm:1
kdeps llm build --engine llama-server --model ./my-model.gguf --tag myorg/my-model:1
kdeps llm build --engine vllm --model facebook/opt-125m --gpu cuda --tag myorg/vllm:1
kdeps llm build --engine ollama --model llama3.2 --show-dockerfile
```

### Which model

| Engine | `--model` | Where the model is |
|--------|-----------|--------------------|
| `llama-server`, `gguf`, `llamacpp` | A name from `kdeps llm models --type gguf`, a URL, or a `.gguf` file | In the image |
| `llamafile` | A name from `kdeps llm models --type llamafile`, a URL, or a `.llamafile` file | In the image |
| `ollama` | A name from the Ollama library | Downloaded at the first start |
| `vllm`, `tgi`, `sglang` | A Hugging Face name, for example `Qwen/Qwen3-0.6B` | Downloaded at the first start |
| `localai` | A name from the LocalAI gallery. You can leave it out | Downloaded at the first start |

With `--pull-at-build`, the model of the last three groups is in the image too. For a gated Hugging Face model, set `HF_TOKEN` before you run the command. kdeps does not write the token into the image.

## kdeps llm run

Build (optional) and run the appliance with Docker on the local daemon.

| Flag | Description |
|------|-------------|
| `--engine` | Recipe id (required) |
| `--model` | The model to serve. See [Which model](#which-model) |
| `--tag` | Image tag |
| `--host` | Address to listen on. The default is all addresses. `127.0.0.1` lets in only this computer |
| `-p` / `--port` | Host port (default: recipe `api.port`) |
| `-d` / `--detach` | Background container |
| `--build` | Build before run (default true) |
| `--gpu` | GPU for the image and for the container |

```bash
kdeps llm run --engine ollama --model llama3.2 -p 8000
LLM_API_KEY=my-key kdeps llm run --engine ollama --model llama3.2
kdeps llm run --engine ollama --model llama3.2 --tag myorg/llm:1 --build=false
```

When `LLM_API_KEY` is set, the server asks each client for that key. When `HF_TOKEN` is set, `vllm`, `tgi` and `sglang` can download gated models.

Downloaded models stay in the Docker volume `kdeps-llm-<engine>-models`, so the next start does not download them again. To delete them, run `docker volume rm kdeps-llm-ollama-models`.

## kdeps llm export k8s

Generate Deployment + Service YAML for a pre-built appliance image (not agent `export k8s`).

| Flag | Description |
|------|-------------|
| `--engine` | Recipe id (required) |
| `--image` | Container image (required) |
| `--model` | Model to download on the pod. Leave it out when the model is in the image |
| `--name` | Resource name (default `kdeps-llm-<engine>`) |
| `--replicas` | Replicas (default 1) |
| `-o` / `--output` | Write file (default stdout) |
| `--api-key-secret` | Secret with the API key in its key `api-key`. The server asks each client for that key |
| `--hf-token-secret` | Secret with a Hugging Face token in its key `token`, for gated models |
| `--gpu` | `cuda` \| `rocm` \| `intel`: ask the cluster for a GPU for each pod |
| `--gpus` | GPUs for each pod (default 1). The engine splits one model over them. Only for `vllm` and `sglang` |
| `--router` | `llm-d`: put the llm-d router in front of the pods. Only for `vllm` and `sglang`, and only with `-o` |
| `--prefill` | Pods that only read prompts. The pods of `--replicas` then only write the answers. Only for `vllm`, with `--gpu cuda` and `--router llm-d` |
| `--rdma-resource` | Name of the fast network resource of the cluster, for example `rdma/ib`. Each pod asks for one. Only with `--prefill` |
| `--storage` | Size of a volume that keeps downloaded models, for example `50Gi`. Only for one replica |
| `--no-client-hint` | Skip client-config hint |

```bash
kdeps llm export k8s --engine ollama --image REG/llm:1 --model llama3.2 -o llm.yaml
kubectl apply -f llm.yaml

# A GPU, a key, and a volume for the model
kubectl create secret generic llm-key --from-literal=api-key=my-key
kdeps llm export k8s --engine vllm --image REG/vllm:1 --model Qwen/Qwen3-0.6B \
  --gpu cuda --storage 50Gi --api-key-secret llm-key -o vllm.yaml
```

The pod has one hour to download its model before Kubernetes starts it again.

With `--router`, kdeps writes a second file next to the first: `llm.yaml` gets `llm-router-values.yaml`. See [Distributed inference](/reference/llm-server/#distributed-inference).

## kdeps llm export iso

Build (optional) Docker image and assemble LinuxKit config / bootable image.

| Flag | Description |
|------|-------------|
| `--engine` | Recipe id (required) |
| `--model` | Model name |
| `--tag` | Docker image tag |
| `-o` / `--output` | Output path for `.iso` / `.qcow2` or YAML when `--config-only` |
| `--format` | `iso` (default) or `qcow2` |
| `--arch` | Architecture |
| `--hostname` | Hostname |
| `--size` | LinuxKit disk size (e.g. `8192M`) |
| `--show-config` | Print LinuxKit YAML and exit |
| `--config-only` | Write LinuxKit YAML only (no linuxkit build) |
| `--skip-build` | Assume `--tag` image already exists |
| `--gpu` | GPU profile for image build |
| `--require-auth` | Write the value of `LLM_API_KEY` into the image, and ask each client for it. Keep the image private |

```bash
kdeps llm export iso --engine ollama --model llama3.2 --show-config
kdeps llm export iso --engine ollama --model llama3.2 --config-only -o llm.yml
kdeps llm export iso --engine ollama --model llama3.2 -o llm.iso
```

## See also

- [LLM server appliance](/llm-server/)
- [LLM backends](/workflow/resources/llm-backends)
- [Packaging commands](/reference/deploy/cli) - agent bundle/export (different product surface)
