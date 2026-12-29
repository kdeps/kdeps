# kdeps LLM server

kdeps LLM server builds a standalone OpenAI-compatible inference appliance, with no
kdeps agent or workflow. Build it one time (Docker, ISO, or Kubernetes). Each kdeps host on your
network connects to it over `/v1`.

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: openai
  base_url: http://192.168.1.50:8000/v1
```

kdeps writes these lines for you:

```bash
kdeps llm client-config --save --url http://192.168.1.50:8000/v1
```

## When to use it

- One computer with a GPU serves the model, and the other computers have none.
- Prompts must stay on your network.
- More than one agent uses the same model, and you want one copy of it.

## Start one

On the computer that serves the model (it needs Docker):

```bash
kdeps llm list                                        # the engines: ollama, vllm, llamafile, ...
kdeps llm run --engine ollama --model llama3.2 -p 8000
```

The server listens on port 8000. Set `LLM_API_KEY` before the command if the server must ask for a key. On each computer that runs an agent, `kdeps llm client-config --url ...` shows the lines above, and `--save` writes them.

## More than one GPU

On Kubernetes, `kdeps llm export k8s` can split a large model over the GPUs of a pod (`--gpus`). It can also put the [llm-d](https://github.com/llm-d/llm-d) router in front of many pods (`--router llm-d`). See [Distributed inference](/reference/llm-server/#distributed-inference).

## Read next

- [kdeps LLM server reference](/reference/llm-server/) - every key, option and detail
- [Data sovereignty](/start/data-sovereignty) - prompts stay on your network
- [Agent loop](/workflow/agent-loop/) - a chat that calls tools, on this server
