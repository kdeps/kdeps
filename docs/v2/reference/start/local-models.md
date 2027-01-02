---
title: Local Models (Llamafile & Ollama)
description: Run kdeps entirely offline with local models. Your code and prompts never leave your machine.
---

# Local models (llamafile & Ollama) reference

This page lists every field and option. The [overview](/start/local-models) shows what it does and a first example.


kdeps can run fully offline. With a local model backend, kdeps sends no data to external APIs. Your prompts, code, and responses stay on your machine. For the full self-hosted picture (your own LLM server, air-gapped bundles), see [Data sovereignty](/start/data-sovereignty).

kdeps supports two local backends: llamafile (the default, with no installation) and Ollama (a model manager with a larger catalog).

---

## Llamafile (default backend)

Llamafile is a model + server packaged into a single self-contained binary. It runs on any OS - Mac, Linux, Windows - without a GPU requirement, no server to install separately.

kdeps uses the file backend by default. It downloads a model on first use and caches it in `~/.kdeps/models/`.

### Download check

After each llamafile or GGUF download, kdeps calculates the sha256 of the file.

- When the catalog entry of the model has a `sha256`, kdeps compares the two. A file that is different is removed, and the chat step fails with `is not the file in the catalog`. Run again to download the file again.
- kdeps adds one line for each download to `~/.kdeps/models/downloads.jsonl`: the file, the URL, the size, the sha256, `checked` (`true` when kdeps compared it with the catalog) and the time.
- The catalogs get the `sha256` of each file from HuggingFace. A catalog without a `sha256` for a model gives `"checked": false`.
- For a model that you register yourself in `~/.kdeps/llamafile_versions.yaml` or `~/.kdeps/gguf_versions.yaml`, add `sha256:` to the entry to check it.

kdeps also checks the `llama-server` archive that it installs for the GGUF backend. It uses the sha256 that GitHub gives for the release asset.

## PyBot (the model when a chat names none)

A `chat` with no `model:` runs on [PyBot](https://github.com/huggingface/pybot). PyBot is a rule-based chatbot in plain Python, with no model weights. kdeps downloads a pinned copy (14 MB) on first use and runs it on a local port. During the download, `kdeps run` prints the percent and the time left (GitHub sends the archive with no size, so the percent comes from the size kdeps expects and says "about"). If PyBot cannot be downloaded or started, a served chat answers 503 `MODEL_NOT_STARTED` and points to `kdeps doctor`. In a log or a pipe, it prints one line at most every 5 seconds. `kdeps doctor` tells you if PyBot is downloaded.

```yaml
chat:
  context:
    prompt: "{{ get('q') }}"   # no model: -> pybot answers; set model: for a language model
```

- PyBot runs on the `python3` of the computer. If no Python 3 on `PATH` starts, kdeps downloads one for it (about 25 MB, from the [python-build-standalone](https://github.com/astral-sh/python-build-standalone) releases on `github.com`, checked against its sha256). It goes into `pybot-python-<version>` in the models folder, and nothing else on the computer uses it. A `python` step still needs a Python of your own. kdeps has no such download for Alpine Linux, and makes none in offline mode: install `python3` there.
- PyBot reads only the user turns. It ignores system prompts.
- PyBot does not call tools. A chat with `loop:` on PyBot only answers, and kdeps logs a warning. Set `model:` (for example `ministral3`) for an agent.
- An image built for such a workflow contains PyBot, so it answers offline.
- To switch each chat step of a project to a language model, run `kdeps model llama3.2`. See [`kdeps model`](/reference/cli-dev#kdeps-model).

## Pick a llamafile

**Pick a model by alias** in the chat resource:

```yaml
chat:
  model:
    name: llama3.2    # ~1.1 GB; llama3.2:3b is 2.2 GB, llama3.1:8b is 5.2 GB
```

**See all available aliases:**

```bash
kdeps model --list              # known model aliases and sizes
kdeps model --list llama        # only the names that contain llama
kdeps upgrade models           # newest registry (harvested nightly from HuggingFace)
```

Known aliases and their sizes:

| Alias | Model | Size |
|-------|-------|------|
| `llama3.2` / `llama3.2:1b` | Llama 3.2 1B Instruct | ~1.1 GB |
| `ministral3` / `ministral3:3b` | Ministral 3 3B Instruct (default of the `assistant` template; calls tools) | ~3.2 GB |
| `llama3.2:3b` | Llama 3.2 3B Instruct | ~2.2 GB |
| `llama3.1:8b` | Llama 3.1 8B Instruct | ~5.2 GB |

In kdeps, `llama3.2` and `llama3.2:1b` are one model. In Ollama, `llama3.2` is the larger 3B model, so an example for Ollama says `llama3.2:1b`.

A chat with `loop:` needs a model that calls tools. A 1B model does not. Use `ministral3` or larger.

The registry has 500+ names. `kdeps model --list` has one row for each model, `kdeps model --list NAME` has the other sizes of a model, and `kdeps model --list --verbose` has every name.

**Use llamafile in a workflow:**

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: file    # default -- no change needed unless you switched backends
```

```yaml
# resources/llm.yaml
chat:
  model:
    name: llama3.2    # kdeps downloads this if not already cached
  context:
    role: user
    prompt: "{{ get('q') }}"
```

**Point to a local file directly:**

If you have a `.llamafile` binary you downloaded yourself:

```yaml
# resources/llm.yaml
chat:
  model:
    name: /path/to/mistral-7b-instruct.llamafile    # absolute path to the file
  context:
    role: user
    prompt: "{{ get('q') }}"
```

Or use a URL: the `model` field also accepts a direct download URL.

---

## Ollama

[Ollama](https://ollama.com) is a model manager that runs a local OpenAI-compatible server. It has a larger model catalog than the llamafile registry and supports GPU acceleration when available.

**Install Ollama:**

```bash
# macOS
brew install ollama

# Linux
curl -fsSL https://ollama.com/install.sh | sh
```

**Pull a model:**

```bash
ollama pull llama3.2        # Meta Llama 3.2 3B
ollama pull deepseek-r1     # DeepSeek R1 reasoning model
ollama pull qwen2.5:7b      # Qwen 2.5 7B
```

**Set Ollama as the default backend in config:**

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: ollama
  base_url: http://localhost:11434/v1    # Ollama OpenAI-compatible endpoint
```

**Use Ollama in a workflow resource:**

```yaml
# resources/llm.yaml
chat:
  model:
    name: llama3.2          # must be already pulled via `ollama pull`
    ollamaPullModel: true    # pull automatically if not present (adds startup time)
    ollamaKeepAlive: "5m"   # keep model warm in memory for 5 min after request
  context:
    role: user
    prompt: "{{ get('q') }}"
```

**Extended thinking with Ollama (DeepSeek R1, QwQ):**

```yaml
# resources/llm.yaml
chat:
  model:
    name: deepseek-r1
    ollamaThink: true    # enable reasoning/thinking output for supported models
  context:
    role: user
    prompt: "{{ get('q') }}"
```

---

## GGUF backend (llama.cpp)

The `gguf` backend is a third option. It serves GGUF model files through `llama-server` (llama.cpp). kdeps installs `llama-server` the first time, when it is not in your `PATH`. This backend has more models and more quantizations than llamafile.

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: gguf
```

Some GGUF aliases are `qwen3`, `qwen3.5`, `qwen3.5:9b`, `gemma4`, `glm4` and `yi1.5`. Many have quantization variants (`-q4`, `-q6`, `-q8`). The registry changes each night, so look for a name first:

```bash
kdeps model --list qwen --type gguf
kdeps model qwen3.5 --dry-run       # the size, and a check of your disk and RAM
```

`--dry-run` needs a kdeps release after 3.50.0. In 3.50.0 and older, this flag is `--plan`.

The name of a family (`qwen3.5`) is its smallest original model. The `FROM` column shows who made the file. Some files are changed copies, and their repository name says so (for example `Uncensored` or `Distilled`).

Environment overrides:
- `KDEPS_LLAMA_SERVER_BIN` - path to the `llama-server` binary
- `KDEPS_CTX_SIZE` - the default context of the local model server. Without it, the default is 8192 tokens. A chat sets its own with [`contextLength`](/reference/resources/llm#context-length). A chat with `loop:` needs about 4000 tokens for its own prompt.

---

## Server lifetime

A local model server (llamafile, `llama-server`, PyBot, and an `ollama serve` that kdeps starts) never outlives kdeps. kdeps starts each one under a model guard: a small kdeps process that holds the server's port. Each kdeps process that uses the model holds a lease on the guard. The lease ends when that process exits in any way, a kill included.

```text
kdeps (lease) -> model guard (holds the port) -> model server (private port)
```

The guard stops the server:

- 10s after the last lease ends (`models.linger` in the executor defaults). A second kdeps process that starts in that time uses the loaded model.
- after 30m with no request and no run in progress (`models.idle`; `"0"` = never). A long tool step in a job (a scan between two model calls) does not unload the model. The next request loads the model again.
- when the server exits, or the guard gets SIGINT or SIGTERM.
- at once, when you run `kdeps model --stop` and no kdeps process holds a lease. A server that a running agent uses keeps running.

kdeps does not touch an Ollama that you started. It guards only an `ollama serve` that it starts on this machine (`OLLAMA_HOST` on `localhost` or `127.0.0.1`).

The server also stops when the guard itself is killed, a `kill -9` included.

---

## Parallel requests

`models.parallel` in the executor defaults sets how many requests a llamafile, `llama-server` or Ollama server works on at once. Other requests wait in the server. The default `0` keeps the server's own slot count. PyBot ignores this value.

```yaml
# ~/.kdeps/assets/defaults/executors.yaml (the executor defaults)
models:
  parallel: 4   # 4 slots; each slot gets the full context, so the server needs about 4x the context memory
```

To bound the requests that wait, set `deploy.limits.concurrency` and `deploy.apiServer.maxConcurrent` in the workflow. See [Run limits](/reference/workflow/configuration#run-limits).

---

## Privacy

When you use the `file` (llamafile), `ollama`, or `gguf` backends:

- kdeps sends no request to an external API
- kdeps keeps model weights locally in `~/.kdeps/models/`
- All inference happens in your process or a local server process

This makes kdeps suitable for working with sensitive codebases, proprietary documents, or any environment where data must not leave the machine.

---

## See also

- [LLM backends reference](/workflow/resources/llm-backends) - Full backend config, routing strategies, all provider options
- [LLM providers reference](/reference/llm-server/providers) - Per-provider snippets for cloud backends
- [Quickstart](/workflow/quickstart) - build your first workflow API
- [Agent loop](/workflow/agent-loop/) - a chat that calls tools
