---
title: kdeps LLM server
description: Run a language model on one computer, and let the agents on your other computers use it. Put a router in front of more than one model server.
searchWords: model server router load balancer load balancing llm-d two computers many computers several machines one model shared gpu server openai compatible scale slow
---

# kdeps LLM server

Run a language model on one computer, and let the agents on your other computers use it. The server holds only the model, with no agent, and it speaks the OpenAI API. You can also build it one time as a Docker image, a bootable ISO or a Kubernetes file.

Each computer that runs an agent connects to it over `/v1`:

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: openai
  base_url: http://192.168.1.50:8000/v1
```

kdeps writes these lines for you:

```bash
kdeps model-server client-config --save --url http://192.168.1.50:8000/v1
```

## When to use it

- One computer with a GPU serves the model, and the other computers have none.
- Prompts must stay on your network.
- More than one agent uses the same model, and you want one copy of it.

## Start one

On the computer that serves the model (it needs Docker):

```bash
kdeps model-server engines                                        # the engines: ollama, vllm, llamafile, ...
kdeps model-server run --engine ollama --model llama3.2 -p 8000
```

The server listens on port 8000. Set `LLM_API_KEY` before the command if the server must ask for a key. On each computer that runs an agent, `kdeps model-server client-config --url ...` shows the lines above, and `--save` writes them.

## Answer one query with many models

`kdeps model-server coordinator` runs one server in front of a pool of model servers. For each query, it picks models from the pool, asks them at the same time, and lets one model merge their answers.

```yaml
# coordinator.yaml
pick: 8                                     # how many models answer, or all
subagents:
  max: 5                                    # split a query with parts into tasks
merge:
  base_url: http://192.168.1.50:8000/v1
  model: llama3.2                           # merges the answers
pool:
  - base_url: http://192.168.1.51:8000/v1   # every model of this server
  - base_url: http://192.168.1.52:8000/v1
    model: qwen3-coder
    good_at: [code, math]
```

```bash
kdeps model-server coordinator --ask "Why is the sky blue?"    # one answer, no server
kdeps model-server coordinator                                 # a server on port 8100, for this computer only; add --host 0.0.0.0 for others
kdeps model-server client-config --save --url http://127.0.0.1:8100/v1 --model coordinator
```

One query costs one call for each model, and the calls to merge. A query with `pick: all` and 2,000 models costs more than 2,000 calls.

## More than one model server

When one model server is too slow for all your agents, start the same model on more computers and put a router in front of them. Your agents then call one address. The router sends each request to the server with the least work, and it sends a prompt with the same start to the server that has it in its cache.

`kdeps model-server router` starts the [llm-d](https://github.com/llm-d/llm-d) router with Docker on a Linux computer. Start a model server on each computer first. This example has two `vllm` servers:

```bash
kdeps model-server router --engine vllm --model Qwen/Qwen3-32B \
  --server 10.0.0.10:8000 --server 10.0.0.11:8000 --start
kdeps model-server client-config --save --url http://127.0.0.1:8081/v1 --model Qwen/Qwen3-32B
```

On a computer that runs an agent, use the address of the router in place of `127.0.0.1`. To add or remove a server, run the first command again with the new list. [The router without Kubernetes](/reference/llm-server/#router-without-kubernetes) has the limits, and the ports to close.

## More than one GPU {#more-than-one-gpu}

On Kubernetes, `kdeps model-server export k8s` can split a large model over the GPUs of a pod (`--gpus`) or of several machines (`--nodes`). It can also put the [llm-d](https://github.com/llm-d/llm-d) router in front of many pods (`--router llm-d`). See [Distributed inference](/reference/llm-server/#distributed-inference).

## Read next

- [Coordinator reference](/reference/llm-server/cli#kdeps-llm-coordinator) - every key and flag of the coordinator
- [kdeps LLM server reference](/reference/llm-server/) - every key, option and detail
- [Data sovereignty](/start/data-sovereignty) - prompts stay on your network
- [Agent loop](/workflow/agent-loop/) - a chat that calls tools, on this server
