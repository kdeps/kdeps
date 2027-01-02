# Model server commands

Overview: [kdeps LLM server](/llm-server/).


`kdeps model-server` runs a server that answers model calls, or makes one for another computer. It takes an engine and a model, not a project. To pick the model of a project, use [`kdeps model`](/reference/cli-dev#kdeps-model). kdeps before 3.47 had another name for it: see [Names that changed](/reference/cli#names-that-changed).

Architecture, stock recipes, and client wiring: [LLM server reference](/reference/llm-server/). For a first read: [LLM server](/llm-server/).

## Stock engines

```bash
kdeps model-server engines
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

## kdeps model --list {#kdeps-llm-models}

List the llamafile and GGUF models that kdeps knows by name, one row for each model at the size that its bare name gives. Give a text to see the names that contain it, with each size of a model such as `gemma2:9b-q5`. `--verbose` lists every name. The `FROM` column is the HuggingFace repository of the file.

```bash
kdeps model --list
kdeps model --list qwen
kdeps model --list --type gguf
kdeps model --list --type llamafile
kdeps upgrade models      # newest registries (GGUF + Chinese labs: Qwen, DeepSeek, Yi, ...)
```

## kdeps model-server engines {#kdeps-llm-list}

List the engines that can serve a model: the names that `--engine` takes.

```bash
kdeps model-server engines
```

## kdeps model-server show {#kdeps-llm-show}

```bash
kdeps model-server show ollama
kdeps model-server show vllm
```

Prints ports, health path, model strategy, engine command, and a `client-config` example.

## kdeps model-server client-config {#kdeps-llm-client-config}

Point kdeps at an appliance, or at any server with an OpenAI-compatible `/v1`. The command prints the lines for `~/.kdeps/config.yaml`, or with `--save` writes them there.

| Flag | Description |
|------|-------------|
| `--url` | OpenAI-compat base URL (required), e.g. `http://host:8000/v1` |
| `--save` | Write the settings to `~/.kdeps/config.yaml`. Your comments and your other settings stay |
| `--api-key` | The key of the server, when it asks for one |
| `--model` | The model of a chat that names none. With `--save`, kdeps uses the model of the server when it has only one. Only the `yaml` format has it |
| `--format` | `yaml` (default): lines for `config.yaml`. `env`: `NAME=value` lines for a `.env` file. `export`: the same lines with `export`, to paste into a shell |

```bash
kdeps model-server client-config --save --url http://192.168.1.50:8000/v1
kdeps model-server client-config --url http://192.168.1.50:8000/v1
kdeps model-server client-config --url http://llm:8000/v1 --format export
kdeps model-server client-config --url http://host:8000/v1 --model llama3.2 --api-key secret
```

`--save` asks the server for its models first. When the server refuses the key, nothing is saved. A `llamafile` server gives the list of its models with no key, so `--save` cannot see there that a key is missing or wrong: the first chat then fails with HTTP 401. When it does not answer, kdeps saves the settings and shows a warning. `--save` never replaces another `openai_api_key` or your own `models:` list. It says what to change.

## kdeps model-server build {#kdeps-llm-build}

Build a Docker image for an appliance.

| Flag | Description |
|------|-------------|
| `--engine` | The engine that serves the model, such as `ollama` (required). `kdeps model-server engines` lists them. |
| `--model` | The model to serve. See [Which model](#which-model) |
| `--tag` | Image tag (default `kdeps-llm-<engine>:latest`) |
| `--gpu` | `cuda` \| `rocm` \| `intel` \| `vulkan`. A recipe takes only the values that it has an image for: `kdeps model-server show ENGINE` lists them. Required when the recipe has `resources.gpu: required` |
| `--show-dockerfile` | Print the Dockerfile and its scripts; do not build |
| `--pull-at-build` | Download the model during the build. The server then starts with no network |
| `--api-key-env` | Name of the variable with the API key (default `LLM_API_KEY`) |
| `--require-auth` | The container does not start without an API key |
| `--no-client-hint` | Skip printing client-config after build |

```bash
kdeps model-server build --engine ollama --model llama3.2 --tag myorg/llm:1
kdeps model-server build --engine llama-server --model ./my-model.gguf --tag myorg/my-model:1
kdeps model-server build --engine vllm --model facebook/opt-125m --gpu cuda --tag myorg/vllm:1
kdeps model-server build --engine ollama --model llama3.2 --show-dockerfile
```

### Which model

| Engine | `--model` | Where the model is |
|--------|-----------|--------------------|
| `llama-server`, `gguf`, `llamacpp` | A name from `kdeps model --list --type gguf`, a URL, or a `.gguf` file | In the image |
| `llamafile` | A name from `kdeps model --list --type llamafile`, a URL, or a `.llamafile` file | In the image |
| `ollama` | A name from the Ollama library | Downloaded at the first start |
| `vllm`, `tgi`, `sglang` | A Hugging Face name, for example `Qwen/Qwen3-0.6B` | Downloaded at the first start |
| `localai` | A name from the LocalAI gallery. You can leave it out | Downloaded at the first start |

A name has one kind of file. `llama3.2:1b`, for example, is only a llamafile: with `--engine llama-server`, the error names the engine to use.

With `--pull-at-build`, the model of the last three groups is in the image too. For a gated Hugging Face model, set `HF_TOKEN` before you run the command. kdeps does not write the token into the image.

## kdeps model-server run {#kdeps-llm-run}

Build (optional) and run the appliance with Docker on the local daemon.

| Flag | Description |
|------|-------------|
| `--engine` | The engine that serves the model, such as `ollama` (required). `kdeps model-server engines` lists them. |
| `--model` | The model to serve. See [Which model](#which-model) |
| `--tag` | Image tag |
| `--host` | Address to listen on. The default is all addresses, so other computers can connect (the coordinator below has the opposite default). `127.0.0.1` lets in only this computer |
| `-p` / `--port` | Host port (default: recipe `api.port`) |
| `-d` / `--detach` | Background container |
| `--build` | Build before run (default true) |
| `--gpu` | GPU for the image and for the container |
| `--role` | `prefill` or `decode`: the part of the work that this `vllm` server does behind the llm-d router. Needs `--gpu cuda` and `--address`. See [Prefill servers without Kubernetes](/reference/llm-server/#prefill-without-kubernetes) |
| `--address` | With `--role`: the IPv4 address of this computer that the other servers can reach |

```bash
kdeps model-server run --engine ollama --model llama3.2 -p 8000
LLM_API_KEY=my-key kdeps model-server run --engine ollama --model llama3.2
kdeps model-server run --engine ollama --model llama3.2 --tag myorg/llm:1 --build=false
```

When `LLM_API_KEY` is set, the server asks each client for that key. With `llamafile`, the list of models (`/v1/models`) stays open. When `HF_TOKEN` is set, `vllm`, `tgi` and `sglang` can download gated models.

Downloaded models stay in the Docker volume `kdeps-llm-<engine>-models`, so the next start does not download them again. To delete them, run `docker volume rm kdeps-llm-ollama-models`.

## kdeps model-server coordinator {#kdeps-llm-coordinator}

Answer each query with many models. The coordinator is an OpenAI-compatible server in front of a pool of model servers. It needs no Docker.

| Flag | Description |
|------|-------------|
| `-f` / `--file` | File with the pool (default `coordinator.yaml`) |
| `--ask` | Answer this one question and stop. The answer goes to stdout, the numbers go to stderr |
| `--host` | Address to listen on (default `127.0.0.1`: only this computer). `0.0.0.0` lets in other computers |
| `-p` / `--port` | Port (default 8100) |

```bash
kdeps model-server coordinator --ask "Why is the sky blue?"
LLM_API_KEY=my-key kdeps model-server coordinator --file my-pool.yaml --host 0.0.0.0
```

When `LLM_API_KEY` is set, clients must send that key, also for `/v1/models`. `/health` needs no key.

### The coordinator file

| Key | Description |
|-----|-------------|
| `name` | The model name for clients (default `coordinator`) |
| `pick` | How many models answer one query: a number or `all` (default 8) |
| `enough` | Merge when this many models answered. The default waits for all |
| `timeout` | The cutoff for the answers (default `60s`). The coordinator merges the answers that it has then |
| `parallel` | How many models are asked at the same time (default 200). A lost connection is tried again two times |
| `subagents.max` | The most tasks for one query, from 2 to `merge.group`. The default 0 does not split |
| `subagents.pick` | How many models do each task (default 1) |
| `merge.base_url`, `merge.model` | The model that merges the answers (required) |
| `merge.group` | How many answers one merge reads (default 10). More answers take more rounds |
| `merge.max_chars` | How much of each answer a merge reads (default 6000 characters) |
| `merge.parallel` | How many merges run at the same time (default 4) |
| `merge.timeout` | The time limit of one round (default `5m`) |
| `pool[].base_url` | An OpenAI-compatible server (required) |
| `pool[].model` | One model of the server. The default is every model that the server lists |
| `pool[].good_at` | Topics. The coordinator prefers these models for a query about one of them |
| `api_key_env` | A key of `merge` and of each `pool` entry, next to `base_url`: the name of the variable with the API key of that server. When the variable is not set, the coordinator does not start |

### How a query is answered

1. If `subagents.max` is set, the merge model splits a query with parts into tasks. Each task goes to its own models.
2. If `pick` is smaller than the pool, the coordinator prefers models whose `good_at` fits the query. The merge model chooses the topics.
3. The coordinator asks the models at the same time. If a model fails, the next model of the pool gets the query.
4. The merge model merges the answers in groups, in rounds, until one answer is left. With `merge.group: 20`, 2,000 answers take 3 rounds.

A query that is split costs more. Each task goes to `subagents.pick` models, and the top `pick` is not used for it. The merge model makes one call for the plan, one for each task with more than one answer, and one for the last answer. With 3 tasks and `subagents.pick: 2`, the pool gets 6 calls and the merge model 5.

- The coordinator asks the servers for their models again every minute.
- A streamed answer comes in one piece, after the last merge.
- `usage` in the reply is the sum of the calls that answered. `coordinator` in the reply names the models and the tasks.

### Agent loops and tools

An [agent loop](/workflow/agent-loop/) sends its tools with each request. Only the merge model gets the tools, because calls of tools cannot be merged.

- For a new message of the user, the pool writes a draft first. The merge model gets the draft and the tools.
- After the result of a tool, the merge model continues alone.
- A [subagent](/workflow/agent-loop/subagent) of the loop is a loop too. Its task gets a draft in the same way.

## kdeps model-server router {#kdeps-model-server-router}

Put the [llm-d](https://github.com/llm-d/llm-d) router in front of model servers that run on plain computers, with no Kubernetes. Clients call one address. The router sends each request to the server with the least work, and a prompt with the same start to the server that has it in its cache.

| Flag | Meaning |
|------|---------|
| `--engine` | The engine of the model servers (required) |
| `--server` | A model server, as `HOST` or `HOST:PORT`. Give it for each server (required). The default port is the port of the engine, `8000` |
| `--prefill-server` | A `vllm` server that only reads prompts (`kdeps model-server run --role prefill`), as `HOST` or `HOST:PORT`. Each `--server` is then a server with `--role decode` |
| `--model` | The model that the servers serve. kdeps puts it in the client settings that it shows |
| `-p` / `--port` | The port where clients call the router (default `8081`) |
| `-o` / `--output` | The folder for the files of the router (default `llm-router`) |
| `--start` | Start the router on this computer with Docker Compose |
| `--watch` | Stay, and ask each server for its health page. A server that gives no answer two times in a row leaves the list of the router. It comes back when it answers again |
| `--watch-every` | How often `--watch` asks each server (default `5s`) |

```bash
kdeps model-server router --engine vllm --model Qwen/Qwen3-32B \
  --server 10.0.0.10:8000 --server 10.0.0.11:8000 --start
kdeps model-server client-config --save --url http://127.0.0.1:8081/v1 --model Qwen/Qwen3-32B
```

`--watch` and `--watch-every` need a kdeps release after 3.50.0, and so do `--prefill-server` and the flags `--role` and `--address` of `kdeps model-server run`. The command writes `docker-compose.yml` and the configuration of the router and of its proxy into the folder. Without `--start` it shows the command that starts them. How it works, and its limits: [The router without Kubernetes](/reference/llm-server/#router-without-kubernetes).

## kdeps model-server export k8s {#kdeps-llm-export-k8s}

Generate Deployment + Service YAML for a pre-built appliance image (for a project, use `kdeps build --to k8s`).

| Flag | Description |
|------|-------------|
| `--engine` | The engine that serves the model, such as `ollama` (required). `kdeps model-server engines` lists them. |
| `--image` | Container image (required) |
| `--model` | Model to download on the pod. Leave it out when the model is in the image |
| `--name` | Resource name (default `kdeps-llm-<engine>`) |
| `--replicas` | Replicas (default 1) |
| `-o` / `--output` | Write file (default stdout) |
| `--api-key-secret` | Secret with the API key in its key `api-key`. The server asks each client for that key |
| `--hf-token-secret` | Secret with a Hugging Face token in its key `token`, for gated models |
| `--gpu` | `cuda` \| `rocm` \| `intel`: ask the cluster for a GPU for each pod |
| `--gpus` | GPUs for each pod (default 1). The engine splits one model over them. Only for `vllm` and `sglang` |
| `--nodes` | Machines for each copy of the model (default 1). The engine splits one model over the GPUs of all of them. Only for `vllm` and `sglang`. The cluster needs [LeaderWorkerSet](https://lws.sigs.k8s.io) |
| `--router` | `llm-d`: put the llm-d router in front of the pods. Only for `vllm` and `sglang`, and only with `-o` |
| `--prefill` | Pods that only read prompts. The pods of `--replicas` then only write the answers. Only for `vllm`, with `--gpu cuda` and `--router llm-d` |
| `--rdma-resource` | Name of the fast network resource of the cluster, for example `rdma/ib`. Each pod asks for one. Only with `--prefill` or `--nodes` |
| `--storage` | Size of a volume that keeps downloaded models, for example `50Gi`. Only for one replica |
| `--no-client-hint` | Skip client-config hint |

```bash
kdeps model-server export k8s --engine ollama --image REG/llm:1 --model llama3.2 -o llm.yaml
kubectl apply -f llm.yaml

# A GPU, a key, and a volume for the model
kubectl create secret generic llm-key --from-literal=api-key=my-key
kdeps model-server export k8s --engine vllm --image REG/vllm:1 --model Qwen/Qwen3-0.6B \
  --gpu cuda --storage 50Gi --api-key-secret llm-key -o vllm.yaml
```

The pod has one hour to download its model before Kubernetes starts it again.

With `--router`, kdeps writes a second file next to the first: `llm.yaml` gets `llm-router-values.yaml`. See [Distributed inference](/reference/llm-server/#distributed-inference).

## kdeps model-server export iso {#kdeps-llm-export-iso}

Build (optional) Docker image and assemble LinuxKit config / bootable image.

| Flag | Description |
|------|-------------|
| `--engine` | The engine that serves the model, such as `ollama` (required). `kdeps model-server engines` lists them. |
| `--model` | Model name |
| `--tag` | Docker image tag |
| `-o` / `--output` | Output path for `.iso`, `.raw` or `.qcow2`, or YAML when `--config-only` |
| `--format` | `iso` (default), `raw` or `qcow2` |
| `--arch` | Architecture |
| `--hostname` | Hostname |
| `--size` | LinuxKit disk size (e.g. `8192M`) |
| `--show-config` | Print LinuxKit YAML and exit |
| `--config-only` | Write LinuxKit YAML only (no linuxkit build) |
| `--skip-build` | Assume `--tag` image already exists |
| `--gpu` | GPU profile for image build |
| `--require-auth` | Write the value of `LLM_API_KEY` into the image, and ask each client for it. Keep the image private |

```bash
kdeps model-server export iso --engine ollama --model llama3.2 --show-config
kdeps model-server export iso --engine ollama --model llama3.2 --config-only -o llm.yml
kdeps model-server export iso --engine ollama --model llama3.2 -o llm.iso
```

## See also

- [LLM server appliance](/llm-server/)
- [LLM backends](/workflow/resources/llm-backends)
- [Packaging commands](/reference/deploy/cli) - agent bundle/export (different product surface)
