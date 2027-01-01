---
title: Local Models (Llamafile & Ollama)
description: Select a model for your agent. A local model runs on your machine with no account, no API key and no network.
searchWords: remove delete a model default model which model choose model change model free no api key offline model download ollama llamafile gguf llama how much memory ram hardware gpu speed run a model on my own computer run model
---

# Local models (llamafile & Ollama)

A local model runs on your machine. Your prompts and the replies do not leave it, and there is no bill for each call. kdeps downloads the model one time and starts it for you.

A llamafile is a model in one file that runs by itself, with nothing to install. It is the default. Ollama is a separate program that runs models. GGUF is the usual file format of a local model: use it when you have such a file from another source.

```text
kdeps model NAME -> first run: download -> runs offline
```

## Select a model

| Model | Size | Computer memory | Use it for |
| :--- | :--- | :--- | :--- |
| `pybot` | 14 MB | 1 GB | A first test. It is a rule-based chatbot, not a language model. If the computer has no Python 3, releases after 3.48.0 download one for it (about 25 MB). |
| `llama3.2` | 1.1 GB | 4 GB | Short answers and summaries on a small computer. It does not call tools. |
| `ministral3` | 3.2 GB | 8 GB | Better answers, and JSON with fixed fields, such as a category for a message. It can call tools. |
| `qwen3.5:4b` | 3.9 GB | 8 GB | Tool calls, and [questions about a picture](/examples/vision). Use it for an [agent loop](/workflow/agent-loop/). With no graphics card, an answer with tool calls needs minutes. |
| `llama3.1:8b` | 5.2 GB | 8 GB | Longer and harder tasks. |

A model needs about 2 GB of memory more than its size, and your other programs need memory too. No model of this table needs a graphics card, but one makes the answers faster. On a computer with 4 processor cores and no graphics card, a [question about a table](/reference/model-tests#questions-about-tables) took 3 to 11 seconds with `llama3.2`, and 15 to 50 seconds with `ministral3`.

A chat step that names no model runs on `pybot`. Set the model of a project with one command in the project folder:

```bash
kdeps model ministral3          # set it on each chat step
kdeps model ministral3 --plan   # show the change only
kdeps model                     # show the model of each chat step
kdeps model --list                # list every model that kdeps knows
```

`kdeps model` tells you the size of the download and if the disk and the memory are sufficient. The models are in `~/.kdeps/models`. To delete one, see [Free some space](/workflow/data-on-disk#free-some-space).

## How it looks in a resource

<div v-pre>

```yaml
# resources/llm.yaml
actionId: llm
chat:
  model:
    name: ministral3      # downloaded on the first run
  context:
    prompt: "{{ get('q') }}"
```

</div>

## Other places to run a model

| You want | Do this | Read |
| :--- | :--- | :--- |
| Use the models of Ollama | Set `backend: ollama` in `~/.kdeps/config.yaml` | [Full text](/reference/start/local-models#ollama) |
| Use a cloud model | `kdeps model claude-sonnet-5-5`, then `kdeps validate` names the key that it needs | [LLM backends](/workflow/resources/llm-backends) |
| Share one model server in your network | Build a kdeps LLM server | [LLM server](/llm-server/) |

The workflow does not change when you change where the model runs.

## Read next

- [Full text](/reference/start/local-models) - llamafile, Ollama, GGUF files, and the check of each download
- [LLM resource](/workflow/resources/llm) - the fields of a `chat` step
- [Data sovereignty](/start/data-sovereignty) - keep the full stack on your servers
