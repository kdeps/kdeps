# docker-config

A small chat API whose `workflow.yaml` shows the settings that shape its Docker image: the base system, system packages and Python packages.

## Run it on your computer first

```bash
kdeps run examples/docker-config --dev
```

The model (`llama3.2:1b`, about 1.1 GB) downloads on the first question. In another terminal:

```bash
curl -X POST 'http://localhost:16395/api/v1/chat?q=Hello' \
  -H "Authorization: Bearer $(kdeps config --token)"
```

```json
{
  "success": true,
  "data": {"answer": "Hello! How can I help you today?"}
}
```

## The settings

They are under `deploy.runtime` in `workflow.yaml`:

```yaml
deploy:
  runtime:
    baseOS: "alpine"        # alpine (the default) or ubuntu
    pythonVersion: "3.12"
    pythonPackages:         # installed with uv into /opt/venv
      - requests
      - numpy
      - pandas
    osPackages:             # apk packages on alpine, apt packages on ubuntu
      - git
      - vim
      - curl
      - jq
```

| Setting | What it does |
| :--- | :--- |
| `baseOS` | `alpine` gives the smallest image. `ubuntu` is for packages that need apt. `kdeps build --gpu cuda` always uses Ubuntu. |
| `osPackages` | System packages. A name must exist for the base system that you chose. |
| `pythonPackages` | Python packages for `python` steps. `requirementsFile: "requirements.txt"` takes them from a file. |
| `installOllama` | `true` puts an Ollama server into the image. Without it, the image holds the model file of each chat step and kdeps runs it. |

## See the Dockerfile

This needs no Docker. It prints the Dockerfile that kdeps makes from the settings:

```bash
kdeps build examples/docker-config --show-dockerfile
```

The lines that come from the settings above:

```dockerfile
FROM alpine:latest

# Install OS packages
RUN apk add --no-cache git vim curl jq

# Install Python packages
RUN /usr/local/bin/uv pip install requests numpy pandas

# Pre-bake llamafile models (file backend)
RUN mkdir -p /app/.kdeps/models && \
    curl -fL --retry 3 -o /app/.kdeps/models/Llama-3.2-1B-Instruct-Q4_K_M.llamafile ...

EXPOSE 16395
```

Change `baseOS` to `"ubuntu"` and print it again: the first line is `FROM ubuntu:latest` and the packages install with `apt-get`. Add `installOllama: true`: the first line is `FROM alpine/ollama:<version>` (`ollama/ollama:<version>` on Ubuntu), and port 11434 is in the image too.

## Build and run the image

Docker must be running (`docker info` shows a `Server` section).

```bash
kdeps build examples/docker-config --tag docker-config:latest
```

The API needs a token, and the container reads it from your shell:

```bash
export KDEPS_API_AUTH_TOKEN="$(kdeps config --token)"
docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN docker-config:latest
```

Then send the same `curl` command as above. Without the token, the container stops after a few seconds and `docker logs` shows `apiServer requires KDEPS_API_AUTH_TOKEN`.

## Read next

- [Deploy with Docker](https://kdeps.com/deploy/docker): the steps for your own project
- [Docker reference](https://kdeps.com/reference/deploy/docker): every setting, Ollama images and GPU builds
