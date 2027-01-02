# kdeps LLM server reference

This page lists every field and option. The [overview](/llm-server/) shows what it does and a first example.


kdeps LLM server builds a standalone OpenAI-compatible inference appliance, with no
kdeps agent or workflow. Build it one time (Docker, ISO, or Kubernetes). Each kdeps host on your
network connects to it over `/v1`.

```bash
kdeps model-server run --engine ollama --model llama3.2 -p 8000   # build and run one engine and model
```

**Not this?** `kdeps model-server` deploys *only* the model server. To package an agent
(workflow + model) as an image, that is [kdeps deploy](/deploy/). To run a model
locally with no server at all, the default llamafile backend already does that -
see [Local models](/start/local-models).

---

Serves workflow hosts. On each host, set `backend: openai` and `base_url` under `llm:`. `models:` names one model or several.

## How it fits

```d2
direction: right

A: "Recipe catalog" {shape: rectangle}
B: "kdeps model-server build" {shape: rectangle}
C: Docker {shape: rectangle}
D: ISO {shape: rectangle}
E: Kubernetes {shape: rectangle}
F: "kdeps client" {shape: rectangle}

A -> B: select
B -> C
B -> D
B -> E
C -> F: serve
D -> F: serve
E -> F: serve
```

## Commands

No workflow path argument - select engine and model only.

```bash
kdeps model-server engines     # stock and user recipes (the engines)
kdeps model --list   # the llamafile and GGUF models that kdeps knows by name

# Inspect a recipe
kdeps model-server show ollama
kdeps model-server show vllm

# Print client config for a running appliance
kdeps model-server client-config --url http://192.168.1.50:8000/v1
kdeps model-server client-config --url http://llm:8000/v1 --format export
```

Build and export:

```bash
# Local / Docker
kdeps model-server build --engine ollama --model llama3.2 --tag myorg/llm:1
kdeps model-server build --engine ollama --model llama3.2 --show-dockerfile
kdeps model-server run --engine ollama --model llama3.2 -p 8000

# GPU engines (required for vllm / tgi / sglang)
kdeps model-server build --engine vllm --model meta-llama/Llama-3.2-1B-Instruct --gpu cuda --tag myorg/vllm:1

# Kubernetes
kdeps model-server export k8s --image myorg/llm:1 --engine ollama --model llama3.2 -o llm.yaml   # --model: the pod downloads it, because the image above does not hold it

# ISO / bootable (LinuxKit)
kdeps model-server export iso --engine ollama --model llama3.2 --show-config
kdeps model-server export iso --engine ollama --model llama3.2 -o llm.iso
kdeps model-server export iso --engine ollama --model llama3.2 --config-only -o llm.yml
```

## Client contract

Every appliance exposes OpenAI-compatible chat completions. On the client kdeps host:

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: openai
  base_url: http://192.168.1.50:8000/v1
  # openai_api_key: "..."   # if appliance auth enabled
  models:
    - llama3.2              # optional allowlist
```

Or:

```bash
export KDEPS_DEFAULT_BACKEND=openai
export KDEPS_LLM_BASE_URL=http://192.168.1.50:8000/v1
```

kdeps can write the settings to `config.yaml` for you. Your comments and your other settings stay:

```bash
kdeps model-server client-config --save --url http://192.168.1.50:8000/v1
kdeps model-server client-config --save --url http://192.168.1.50:8000/v1 --api-key my-key --model llama3.2
```

Without `--save`, the command prints the lines. Put them below the `llm:` that the file already has, because a second `llm:` is an error.

Chat resources keep their `model:` field. Only the backend URL changes.

To test a workflow or an agent session without any model, point every model call at a stub or mock OpenAI-compatible server. This is different from `KDEPS_LLM_BASE_URL`. It has priority over the `backend:` of a resource. It needs no API key, and kdeps starts no llamafile or ollama. Give the address without `/v1`, because kdeps adds `/v1/chat/completions` to it:

```bash
export KDEPS_LLM_OVERRIDE_URL=http://127.0.0.1:8099   # POST /v1/chat/completions; the resource's model name is sent as is
kdeps run my-agent/workflow.yaml                       # prints: Every chat call goes to http://127.0.0.1:8099
```

## Stock recipes

Stock recipes are the `recipes` asset set, installed and updated by `kdeps upgrade` (`kdeps model-server engines`):

| ID | Engine | Model strategy | GPU | Notes |
|----|--------|----------------|-----|-------|
| `ollama` | Ollama | pull | optional | Local models via Ollama; native `/v1` |
| `llamafile` | Llamafile | copy | optional | One `.llamafile`, in the image |
| `llama-server` | llama.cpp llama-server | copy | optional | One `.gguf` file, in the official llama.cpp image |
| `gguf`, `llamacpp` | llama.cpp llama-server | copy | optional | The same as `llama-server` |
| `vllm` | vLLM | pull | **required** | High throughput; pass `--gpu cuda` |
| `tgi` | Hugging Face TGI | pull | **required** | GPU; health on `/health` |
| `sglang` | SGLang | pull | **required** | GPU serving runtime |
| `localai` | LocalAI | pull | optional | OpenAI drop-in (CPU/GPU images) |
| `openai-compat` | custom template | pull | optional | A template: copy it and set `base_image`. It does not run as it is |

### Add or override a recipe

1. User: `~/.kdeps/llm-servers/<id>.yaml`
2. Project: `./llm-servers/<id>.yaml` (overrides user and stock for the same `id`)

A file ends in `.yaml` or `.yml`. When kdeps cannot read a file, it shows a warning and leaves that recipe out. It also shows a warning for a key that it does not know.

Custom engines use `engine.kind: custom` (or a stock kind) with `install` + `command` + `api.*`. Clients still use `backend: openai`.

```yaml
# ./llm-servers/my-vllm.yaml
id: my-vllm
name: My vLLM
description: vLLM OpenAI-compat server
version: 1.0.0   # version of this recipe file; bump when you change it
api:
  port: 8000
  base_path: /v1
  chat_path: /v1/chat/completions
  health:
    method: GET
    path: /v1/models
  auth:
    mode: none
engine:
  kind: vllm
  base_image: "vllm/vllm-openai:latest"
  command:
    - sh
    - -c
    - |
      if [ -n "$LLM_API_KEY" ]; then export VLLM_API_KEY="$LLM_API_KEY"; fi
      exec python3 -m vllm.entrypoints.openai.api_server --host 0.0.0.0 --port 8000 --model "${LLM_MODEL}"
  api_key: native
models:
  strategy: pull
  cache_dir: /root/.cache/huggingface
  token_env: HF_TOKEN
resources:
  gpu: required
  memory_hint: "16Gi"
capabilities:
  - chat
```

These keys are optional:

| Key | What it does |
|-----|--------------|
| `engine.api_key` | Who checks the API key. `native`: the command reads `LLM_API_KEY` and the engine checks the key. `gateway`: the engine cannot check a key, so kdeps puts a small proxy on `api.port`. The engine then listens on `127.0.0.1` and `engine.internal_port`. With no value, nobody checks a key, and kdeps refuses `LLM_API_KEY` and `--require-auth` for this recipe |
| `engine.gpu_images` | The base image for each `--gpu` value, for example `cuda: "org/image:cuda"` |
| `models.cache_dir` | The folder where the engine keeps its downloads. `kdeps model-server run` and `--storage` put a volume there |
| `models.pull_script` | The shell script that downloads `$LLM_MODEL` for `--pull-at-build` |
| `models.token_env` | The variable with the token for gated models |

`gateway` needs a Debian or Ubuntu image, because kdeps installs `nginx` in it.

## Docker

```bash
kdeps model-server build --engine ollama --model llama3.2 --tag myorg/llm:1
docker run --rm -p 8000:8000 myorg/llm:1
```

Preview with no build:

```bash
kdeps model-server build --engine ollama --model llama3.2 --show-dockerfile
```

GPU profiles:

```bash
kdeps model-server build --engine vllm --model facebook/opt-125m --gpu cuda --tag myorg/vllm:1
```

A model file of your own:

```bash
kdeps model-server run --engine llama-server --model ./my-model.gguf
```

Example compose: `examples/llm-server/docker-compose.yml`.

## Kubernetes

```bash
kdeps model-server build --engine ollama --model llama3.2 --tag REG/llm:1
docker push REG/llm:1
kdeps model-server export k8s --engine ollama --image REG/llm:1 --model llama3.2 -o llm.yaml
kubectl apply -f llm.yaml
```

The file has a Deployment and a Service (ClusterIP). The probes use the health path of the recipe, and the pod has one hour for the first download. Add `--gpu cuda` for a GPU, `--storage 50Gi` to keep the model when the pod starts again, and `--api-key-secret` for a key.

Each pod asks the cluster for 8 GB of memory. To change that, set `memory:` in `llm.yaml`.

An agent [in the same cluster](/deploy/kubernetes) finds the server by the name of the Service. Put the address in the `workflow.yaml` of the agent, and the name of the model in its chat step:

```yaml
# workflow.yaml
deploy:
  runtime:
    env:
      KDEPS_DEFAULT_BACKEND: openai
      KDEPS_LLM_BASE_URL: http://kdeps-llm-ollama:8000/v1
```

If the server asks for a key, give it to the agent in the secret `NAME-env`, where NAME is the name of the agent:

```bash
kubectl create secret generic my-agent-env --from-literal=OPENAI_API_KEY=my-key
```

The agent reads this secret in kdeps 3.49.0 and newer. Older releases read it only when the chat step has `backend: openai`, and they also put the model file into the image of the agent.

## Distributed inference

One server has a limit: the model must fit on its GPU, and its GPU answers all clients. The engines `vllm` and `sglang` can go past both limits on Kubernetes. Without Kubernetes, [`kdeps model-server router`](#router-without-kubernetes) puts the router in front of servers on plain computers.

| You want | Use |
|----------|-----|
| A model that is too large for one GPU | `--gpus N`: the engine splits the model over N GPUs of one pod |
| A model that is too large for one machine | `--nodes N`: the engine splits the model over the GPUs of N machines |
| More requests at the same time | `--replicas N --router llm-d`: N pods serve the same model, and a router picks one for each request |
| Long prompts that do not slow down the answers of other clients | `--prefill N`: N more pods read the prompts, and the other pods write the answers. Without Kubernetes: [`--role`](#prefill-without-kubernetes) |

You can use `--gpus` and `--router` in one command:

```bash
kdeps model-server build --engine vllm --model Qwen/Qwen3-32B --gpu cuda --tag REG/vllm:1
docker push REG/vllm:1
kdeps model-server export k8s --engine vllm --image REG/vllm:1 --model Qwen/Qwen3-32B \
  --gpu cuda --gpus 2 --replicas 4 --router llm-d -o llm.yaml
```

kdeps writes `llm.yaml` (the model servers) and `llm-router-values.yaml` (the settings of the router). It also shows the two commands that install them:

```bash
kubectl apply -f llm.yaml
helm install kdeps-llm-vllm oci://ghcr.io/llm-d/charts/llm-d-router-standalone \
  --version v1.1.0 -f llm-router-values.yaml
```

Clients call the router, not the pods:

```bash
kdeps model-server client-config --url http://kdeps-llm-vllm-epp:8000/v1 --model Qwen/Qwen3-32B
```

### Why a router

A Kubernetes Service does not know how busy a model server is. The [llm-d](https://github.com/llm-d/llm-d) router reads the metrics of each pod. It prefers a pod with a short queue, with free cache, and with the start of the same prompt in its cache. An agent sends the same long prompt start many times, so the pod that has it answers sooner.

### Separate pods for the prompt and the answer

A model server does two kinds of work. It reads the prompt (prefill), and then it writes the answer one token at a time (decode). A long prompt stops the answers of other clients for a moment. With `--prefill`, different pods do the two kinds of work:

```bash
kdeps model-server export k8s --engine vllm --image REG/vllm:1 --model Qwen/Qwen3-32B \
  --gpu cuda --gpus 2 --prefill 4 --replicas 2 --router llm-d \
  --rdma-resource rdma/ib -o llm.yaml
```

This makes 4 prefill pods and 2 decode pods. The router picks one of each for a request. The decode pod takes the result of the prefill pod over the network and writes the answer.

Use it for a large model with long prompts, for example 10,000 tokens in and 1,000 tokens out. For short prompts, `--replicas` without `--prefill` is the better choice.

- **The network must be fast.** The pods send many gigabytes to each other. If the cluster has RDMA, give its resource name with `--rdma-resource`. Your administrator or your cloud provider has the name. Without RDMA, use `--prefill` only for tests.
- The cluster must have Kubernetes 1.29 or newer, because the decode pod has a sidecar.
- `llm.yaml` has a `NetworkPolicy`. Only the router and the pods themselves can connect to the pods. This works only if the network plugin of the cluster applies policies. Without it, any pod in the cluster can use the sidecar to call other addresses. If Prometheus reads the metrics of the pods, add it to the policy.
- If you installed the same name without `--prefill` before, delete that Deployment first: `kubectl delete deployment kdeps-llm-vllm`.
- If you change the image, update both Deployments. If a prefill pod restarts and requests then fail, restart the decode pods. llm-d lists this as a [known limit](https://github.com/llm-d/llm-d/blob/main/docs/operations/disaggregation/vllm.md#known-nixl-connector-issues-and-limitations) of vLLM.

### One model on several machines

Some models do not fit on the GPUs of one machine. With `--nodes`, several machines run one copy of the model together:

```bash
kdeps model-server export k8s --engine vllm --image REG/vllm:1 --model REPLACE/WITH-A-LARGE-MODEL \
  --gpu cuda --gpus 8 --nodes 2 --rdma-resource rdma/ib -o llm.yaml
```

This makes one group of 2 pods with 8 GPUs each, so the model has 16 GPUs. Only the first pod of a group answers requests. `--replicas N` makes N groups, and `--router llm-d` picks a group for each request.

- **The cluster needs [LeaderWorkerSet](https://lws.sigs.k8s.io).** It starts the pods of a group together. Its release 1.0 needs Kubernetes 1.34 or newer. An administrator installs it once: `kubectl apply --server-side -f https://github.com/kubernetes-sigs/lws/releases/download/v1.0.0/manifests.yaml`
- Set `--gpus` to all the GPUs of one machine. If it is less, Kubernetes can put two pods of a group on the same machine.
- **Use it only if the model does not fit on one machine.** The machines exchange data for each token, so a slow network makes each answer slow. If the cluster has RDMA, give its resource name with `--rdma-resource`.
- If one pod of a group stops, Kubernetes starts the whole group again. The other groups continue to answer.
- The pods of a group trust each other: they send data without a password or encryption. `llm.yaml` has a `NetworkPolicy` that opens only the API port to other pods. This works only if the network plugin of the cluster applies policies.
- `--nodes` does not work with `--prefill` or `--storage`.
- If you installed the same name without `--nodes` before, delete that Deployment first: `kubectl delete deployment kdeps-llm-vllm`.

### Before you start

- Install [Helm](https://helm.sh/docs/intro/install/) on the computer that has `kubectl`. The cluster needs no other parts of llm-d.
- The router pod asks the cluster for 12 CPUs and 16 GiB of memory. To change this, set `router.epp.resources` and `router.proxy.resources` in the values file.
- Build the image again if it is from an older kdeps. An older image does not read `--gpus` or `--nodes`, and an older `sglang` image has no metrics for the router.
- `--storage` works only for one pod. For more pods, build the image with `--pull-at-build`, so that each pod has the model at the start.
- A recipe of your own can use `--gpus` if its command reads the variable `LLM_GPUS`. It can use `--router` if its `engine.kind` is `vllm` or `sglang`. For `--nodes`, its command must also read `LWS_GROUP_SIZE`, `LWS_WORKER_INDEX` and `LWS_LEADER_ADDRESS`. For `--prefill`, it must read `LLM_API_PORT` and `LLM_KV_TRANSFER`. `kdeps model-server show vllm` shows an example.

`--api-key-secret` works with the router: the router sends the key of the client to the pod, and the pod checks it.

### The router without Kubernetes {#router-without-kubernetes}

`kdeps model-server router` puts the same llm-d router in front of model servers on plain computers. Start a model server on each computer first, for example with `kdeps model-server run`. Then run this on the computer that clients call:

```bash
kdeps model-server router --engine vllm --model Qwen/Qwen3-32B \
  --server 10.0.0.10:8000 --server 10.0.0.11:8000 --start
```

kdeps writes the files into the folder `llm-router`, and `--start` runs them with Docker Compose. Two containers start: the router, and the Envoy proxy that clients call on port `8081`. They come from llm-d's [guide for a deployment without Kubernetes](https://llm-d.ai/docs/infrastructure/no-kubernetes-deployment). Without `--start`, kdeps shows the `docker compose` command, so you can copy the folder to another computer.

- **To add or remove a server, run the command again with the new list.** A router that runs reads the new list by itself: it does not start again, and requests continue.
- A prompt with the same start goes to the same server, which has it in its cache. In a test with two servers of a 3B model on CPUs, the first request with a long prompt took 29 seconds, and the next three with the same start took less than 4 seconds each.
- `--server` takes a host name or an IPv4 address. kdeps writes the address of a name into the files, because the router resolves no names. Run the command again if the address of a name changes.
- The router reads the load of `vllm`, `sglang` and llama.cpp servers (`llama-server`, `gguf`, `llamacpp`), and sends nothing to a server that stopped. For the other engines it counts only its own requests, and a stopped server still gets requests (clients get the error 503).
- A llama.cpp server gives its load only when it has no API key, and when its image is from a kdeps release after 3.50.0 (build it again if it is older). kdeps tells you when the router cannot read the load of a server.
- **For the other engines, and for servers with a key, add `--watch`.** kdeps then stays and asks each server for its health page every 5 seconds (`--watch-every`). A server that gives no answer two times in a row leaves the list of the router, and it comes back when it answers again. Run it where it continues after you log out, for example as a systemd service. When you stop it, the router keeps its last list.
- The containers use the network of the computer, which Docker does on Linux. The router also uses the ports `9002`, `9003` and `9090` (its metrics, with no password), and the proxy uses `19000` on `127.0.0.1`. Close `9002`, `9003` and `9090` to other computers with the firewall.
- Tested with two `llama-server` servers on one Linux computer: start, an agent that asks through the router, a new list, a stopped server, and `--watch`. Not tested with real `vllm` or `sglang` servers on GPUs.

### Prefill servers without Kubernetes {#prefill-without-kubernetes}

A long prompt makes a server slow for its other clients while the server reads it. With `vllm` you can give this work to other computers: a prefill server reads the prompt, and a decode server takes the result (the KV cache) over the network and writes the answer. This needs a kdeps release after 3.50.0.

On each computer that reads prompts:

```bash
kdeps model-server run --engine vllm --model Qwen/Qwen3-32B --gpu cuda -d \
  --role prefill --address 10.0.0.10
```

On each computer that writes answers:

```bash
kdeps model-server run --engine vllm --model Qwen/Qwen3-32B --gpu cuda -d \
  --role decode --address 10.0.0.11
```

On the computer that clients call:

```bash
kdeps model-server router --engine vllm --model Qwen/Qwen3-32B \
  --server 10.0.0.11:8000 --prefill-server 10.0.0.10:8000 --start
```

- `--address` is the IPv4 address of the computer in the network of the servers. The other server connects to it to move the KV cache.
- For each request the router picks one prefill server and one decode server. It sends the request to the decode server. The llm-d sidecar there asks the prefill server to read the prompt, and then the engine takes the result.
- `--role decode` starts two containers: the engine on port `8200`, and the llm-d sidecar on the port of the server (`8000`). With `-d`, stop the sidecar yourself: `docker stop kdeps-llm-sidecar-8000`. Without `-d`, it stops with the server.
- A server with a role uses the network of its computer (Linux), and `--host` does not work with it. The engines agree on each transfer of the KV cache on port `5600`, and NIXL moves the data on ports that it selects.
- **Let only the router and the model servers reach these computers.** Use a firewall or a private network. The sidecar calls the prefill server that a request header names. A client that calls a decode server directly can thus make it call an address of its choice. A client that calls the router cannot: the router sets the header.
- With `LLM_API_KEY`, give all the servers the same key. The sidecar sends the key of the client to the two servers.
- `--watch` works here too. If all the prefill servers or all the decode servers are out, clients get an error.
- The engines move the KV cache over TCP by default. For a fast network (RDMA), set the variables of UCX in a recipe of your own.
- Only for `vllm` with `--gpu cuda`. A recipe of your own can use `--role` if its command reads `LLM_API_PORT` and `LLM_KV_TRANSFER`.
- **Not tested on real GPUs.** The test used the images of the llm-d router and of the llm-d sidecar with Docker, and stand-ins for the `vllm` servers: the router picked the two servers, and the sidecar asked the prefill server first and then gave its result to the decode server.

## ISO / bootable image

```bash
kdeps model-server export iso --engine ollama --model llama3.2 --show-config
kdeps model-server export iso --engine ollama --model llama3.2 --config-only -o llm.yml
kdeps model-server export iso --engine ollama --model llama3.2 -o llm.iso
```

Requires Docker and linuxkit (auto-downloaded, same tooling family as agent `export iso`). Formats: `iso` (default), and after 3.50.0 `raw` and `qcow2`.

## API key

A server without a key answers everyone who can reach its port. To ask for a key, set `LLM_API_KEY` when you start it:

```bash
LLM_API_KEY=my-key kdeps model-server run --engine ollama --model llama3.2
docker run --rm -p 8000:8000 -e LLM_API_KEY=my-key myorg/llm:1
```

A client without the key gets status 401. On each kdeps host, set `openai_api_key: my-key` below `llm:`. The health path stays open, so that Docker and Kubernetes can check the server. The llama.cpp engines also show the model name on `/v1/models` without a key.

- With `--require-auth` on `kdeps model-server build`, the container does not start without a key. On `kdeps model-server export iso` the flag does more: it writes the value of `LLM_API_KEY` into the image, so keep that image private.
- On Kubernetes, put the key in a Secret and use `--api-key-secret`.
- The key goes over plain HTTP. For clients outside your network, put [HTTPS](/deploy/tls-https) in front.

All stock engines check the key, except the template `openai-compat`.

## See also

- [Data sovereignty](/start/data-sovereignty) - prompts stay on your network
- [Agent loop](/workflow/agent-loop/) - a chat that calls tools, on this server
- [LLM backends](/workflow/resources/llm-backends) - client-side backend selection
- [Model server commands](/reference/llm-server/cli) - full CLI flag reference
- [Docker deployment](/deploy/docker) - agent images (not appliances)
- [Kubernetes deployment](/deploy/kubernetes) - agent manifests
- Example project: `examples/llm-server/`
