# kdeps LLM server

kdeps LLM server builds a standalone OpenAI-compatible inference appliance, with no
kdeps agent or workflow. An appliance is a machine or an image that does one task, here
to serve models, and that needs no other setup. Build it one time (Docker, ISO, or Kubernetes). Each kdeps host on your
network connects to it over `/v1`.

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

## More than one GPU

On Kubernetes, `kdeps model-server export k8s` can split a large model over the GPUs of a pod (`--gpus`) or of several machines (`--nodes`). It can also put the [llm-d](https://github.com/llm-d/llm-d) router in front of many pods (`--router llm-d`). See [Distributed inference](/reference/llm-server/#distributed-inference).

Without Kubernetes, `kdeps model-server router` (in a release after 3.50.0) puts the same router in front of model servers on plain computers. See [The router without Kubernetes](/reference/llm-server/#router-without-kubernetes).

## Read next

- [Coordinator reference](/reference/llm-server/cli#kdeps-llm-coordinator) - every key and flag of the coordinator
- [kdeps LLM server reference](/reference/llm-server/) - every key, option and detail
- [Data sovereignty](/start/data-sovereignty) - prompts stay on your network
- [Agent loop](/workflow/agent-loop/) - a chat that calls tools, on this server
