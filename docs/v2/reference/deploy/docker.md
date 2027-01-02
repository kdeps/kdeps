# Docker deployment reference

This page lists every field and option. The [overview](/deploy/docker) shows what it does and a first example.


`kdeps build` packages your workflow into a Docker image that starts an API server when run. No Dockerfile needed - kdeps generates one from your `workflow.yaml`.

## Overview

```bash
# Package workflow into .kdeps file
kdeps build --to package .

# Build Docker image
kdeps build myagent-1.0.0.kdeps --tag myregistry/myagent:latest

# Or with GPU support
kdeps build myagent-1.0.0.kdeps --gpu cuda --tag myregistry/myagent:latest-gpu
```

## Run the image

`kdeps build` prints the command to run the image:

```bash
export KDEPS_API_AUTH_TOKEN=$(openssl rand -hex 32)   # the token that callers send
docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN myagent:1.0.0
docker logs <container>   # kdeps output: Server ready!, the Try it command, errors
```

- An `apiServer` does not start without `KDEPS_API_AUTH_TOKEN`. The container then stops with exit code 1, and `docker logs` names the variable to set. `kdeps build` prints the `export` line only when your shell has no token.
- An image of a project that runs on PyBot has PyBot in it, so the container needs no download when it starts.
- `docker stop` stops the container with exit code 0.

## Packaging

The `package` command creates a `.kdeps` archive containing your workflow and resources:

```bash
kdeps build --to package path/to/my-agent
```

This creates `myagent-1.0.0.kdeps` (name and version from workflow metadata).

### What is included

```
myagent-1.0.0.kdeps
├── workflow.yaml          # workflow entry point
├── resources/             # all resource YAML files
├── data/                  # data files and scripts
├── requirements.txt       # Python dependencies (if present)
└── public/                # static files (if present)
```

Each other file in the folder is in the package too, but not hidden files such as `.env`. To leave a file out, name it in `.kdepsignore`.

## Building Docker images

### Basic build

```bash
kdeps build myagent-1.0.0.kdeps
```

Creates image: `myagent:1.0.0` (the `name` and `version` of `metadata`)

### Custom tag

```bash
kdeps build myagent-1.0.0.kdeps --tag myregistry/myagent:latest
```

### Show dockerfile

To see the generated Dockerfile with no build:

```bash
kdeps build myagent-1.0.0.kdeps --show-dockerfile
```

## GPU support

Build images with GPU acceleration:

```bash
# NVIDIA CUDA
kdeps build myagent-1.0.0.kdeps --gpu cuda

# AMD ROCm
kdeps build myagent-1.0.0.kdeps --gpu rocm

# Intel oneAPI
kdeps build myagent-1.0.0.kdeps --gpu intel

# Vulkan (cross-platform)
kdeps build myagent-1.0.0.kdeps --gpu vulkan
```

### GPU runtime

When you run GPU-enabled images:

```bash
# NVIDIA
docker run --gpus all myregistry/myagent:latest

# AMD
docker run --device=/dev/kfd --device=/dev/dri myregistry/myagent:latest
```

## Base OS auto-selection

kdeps automatically selects the base OS based on GPU requirements:

- **No `--gpu` flag** -> Alpine (CPU-only, smallest images, about 470 MB)
- **`--gpu` specified** -> Ubuntu (GPU support, glibc-based)

kdeps selects the OS automatically, for compatibility:

```bash
# CPU-only: Uses Alpine (smallest)
kdeps build myagent-1.0.0.kdeps

# GPU: Uses Ubuntu (required for GPU drivers)
kdeps build myagent-1.0.0.kdeps --gpu cuda
```

### Why auto-selection?

- **Alpine** uses musl libc and cannot run GPU workloads (NVIDIA CUDA, AMD ROCm require glibc)
- **Ubuntu** uses glibc and supports all GPU types
- Auto-selection prevents invalid combinations (e.g., Alpine + CUDA)

| Configuration | Base OS | Image Size | Use Case |
|---------------|---------|------------|----------|
| `kdeps build .` | **Alpine** | about 470 MB (190 MB to download) | CPU-only, edge deployment |
| `kdeps build . --gpu cuda` | **Ubuntu** | 800 MB or more | NVIDIA GPU inference |
| `kdeps build . --gpu rocm` | **Ubuntu** | 800 MB or more | AMD GPU inference |
| `kdeps build . --gpu intel` | **Ubuntu** | 600 MB or more | Intel GPU inference |
| `kdeps build . --gpu vulkan` | **Ubuntu** | 600 MB or more | Cross-platform GPU |

The model of a chat step, Python packages and system packages add to these sizes.

Override the auto-selected distro in `workflow.yaml`:

```yaml
deploy:
  runtime:
    baseOS: ubuntu  # alpine (default) or ubuntu
```

`--gpu` always forces Ubuntu. `debian` is not supported.

## LLM backend in images

By default, kdeps installs no LLM server. Chat resources run on the `file`
backend. At build time, kdeps downloads the llamafile model for each chat
resource into the image (`/app/.kdeps/models/`). The container is a standard
`alpine:latest` or `ubuntu:latest` base with kdeps and the models. The
llamafile serves itself in the container. You do not manage an extra process.
A chat step with another `backend`, or a project with the address of
[a model server](/reference/llm-server/#kubernetes) in `runtime.env`, gets no
model file.

```text
default (file backend)     -> FROM alpine:latest or ubuntu:latest
                             + pre-baked llamafile per chat model (~1.1 GB for llama3.2)
no chat resources          -> FROM alpine:latest or ubuntu:latest (vanilla)
```

## Ollama Docker images (opt-in)

kdeps puts Ollama in the image when one of these is true:

- A chat step has `backend: ollama` (after 3.49.0).
- A chat step names no backend, and the default is Ollama: `llm.backend: ollama` in `~/.kdeps/config.yaml`, or `KDEPS_DEFAULT_BACKEND: ollama` in `deploy.runtime.env` (after 3.49.0).
- `KDEPS_LLM_ROUTER` routes to Ollama.
- `deploy.runtime.installOllama` is `true`. This adds the server only: your chat steps must still name `backend: ollama`.

`installOllama: false` keeps Ollama out. Use it when your Ollama runs outside the image, and give the container its address: `-e OLLAMA_HOST=http://host.docker.internal:11434`.

The container downloads the models of these chat steps when it starts (after 3.49.0), and answers after that. The first start takes longer: `llama3.2:1b` is 1.3 GB. To keep the models for the next container, give them a volume:

```bash
docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN \
  -v ollama-models:/app/.ollama/models my-agent:1.0.0
```

Ollama listens only inside the container. Other programs call your agent, not Ollama.

```text
needs Ollama + alpine CPU  -> FROM alpine/ollama:<tag>   (~70MB third-party CPU image)
needs Ollama + ubuntu CPU  -> FROM ollama/ollama:<tag>   (official image)
needs Ollama + --gpu cuda  -> FROM ollama/ollama:<tag>   (runtime: docker run --gpus all)
needs Ollama + --gpu rocm  -> FROM ollama/ollama:rocm    (runtime: --device /dev/kfd --device /dev/dri)
no Ollama                  -> FROM alpine:latest or ubuntu:latest
```

| Image | Size | GPU | Source |
|-------|------|-----|--------|
| `alpine/ollama` | ~70MB | CPU only | [alpine-docker/ollama](https://github.com/alpine-docker/ollama) |
| `ollama/ollama` | ~4GB | CPU + NVIDIA | [Official Ollama Docker](https://hub.docker.com/r/ollama/ollama) |
| `ollama/ollama:rocm` | varies | AMD | Official `:rocm` variant |

When the base image already includes Ollama, kdeps does not `COPY --from` a second Ollama layer.

## Offline mode

The build puts the llamafiles that your chat steps name into the image, so an air-gapped machine can run it. There is nothing to set:

```bash
kdeps build myagent-1.0.0.kdeps
```

The container then downloads no model when it starts.

With Ollama, set `KDEPS_OFFLINE_MODE` for the build. The models are then in the image, in place of a download at each first start (after 3.49.0):

```bash
KDEPS_OFFLINE_MODE=true kdeps build .
```

## Python dependencies

### Using requirements.txt

```yaml
# workflow.yaml
deploy:
  runtime:
    requirementsFile: "requirements.txt"
```

The path is relative to `workflow.yaml`.

### Inline packages

```yaml
# workflow.yaml
deploy:
  runtime:
    pythonVersion: "3.12"
    pythonPackages:
      - pandas>=2.0
      - numpy
      - scikit-learn
```

The build installs this Python version and these packages with [uv](https://github.com/astral-sh/uv). After 3.49.0, the steps use them as they are, so the container needs no download. 3.49.0 and older download Python and the packages again at the first call.

A call with its own `packages:` or `venvName` gets an environment of its own, and the container downloads those packages at the first call. For a container with no network, name the packages in `pythonPackages` and leave `packages:` out.

## System packages

Install OS-level packages:

```yaml
# workflow.yaml
deploy:
  runtime:
    osPackages:
      - ffmpeg
      - imagemagick
      - tesseract-ocr
      - poppler-utils
```

## Package version pinning

On every `kdeps build`, kdeps resolves package versions before it generates the Dockerfile:

- **kdeps** - the image runs the kdeps that builds it: `kdeps build` puts this kdeps, with the package, in the image for linux/amd64 and linux/arm64 (the release binary of the same version when this one is a source build). Only for an arch where that fails (for example a version with no release yet) does the image install the latest [GitHub release](https://github.com/kdeps/kdeps/releases) with `install.sh` from that tag (never `main` + floating latest). The build output says which: `kdeps: this kdeps (3.33.0)`, or `kdeps on linux/arm64: 3.32.0, the newest GitHub release, not this kdeps (3.33.0)...`
- **ollama** - latest [ollama/ollama](https://github.com/ollama/ollama/releases) release as the Docker image tag for `ollama/ollama`, and the newest version that Docker Hub has for `alpine/ollama`, which comes some days later (never `:latest`). `--gpu rocm` uses the fixed `ollama/ollama:rocm` tag instead.
- **uv** - latest [astral-sh/uv](https://github.com/astral-sh/uv/releases) release as the `ghcr.io/astral-sh/uv` tag

Override any field with an explicit semver (`v1.2.3` or `1.2.3`). Use `latest` or omit a field to accept the resolved value at build time.

```yaml
# workflow.yaml
deploy:
  runtime:
    versions:
      kdeps: v3.49.0   # optional - default: the version of the kdeps that builds the image (for a source build: the newest stable release)
      ollama: 0.5.4    # optional - default: newest ollama/ollama release
      uv: 0.6.3        # optional - default: newest astral-sh/uv release
```

Preview resolved pins:

```bash
kdeps build myagent-1.0.0.kdeps --show-dockerfile
```

If you do not select an Ollama base image, kdeps uses `alpine:latest` or `ubuntu:latest`. If you do not set `pythonVersion`, Python is `3.12`.

## Environment variables

### Runtime environment

```yaml
# workflow.yaml
deploy:
  runtime:
    env:
      LOG_LEVEL: "info"
      API_TIMEOUT: "30"
```

Override at runtime:
```bash
docker run -e LOG_LEVEL=debug myregistry/myagent:latest
```

## Docker compose

`kdeps build --to package` also writes a `docker-compose.yml` next to the package. It runs the image that `kdeps build` makes (`NAME:VERSION`):

```yaml
# docker compose up -d runs the image that kdeps build makes.
services:
  myagent:
    image: myagent:1.0.0
    ports:
      - "16395:16395"
    environment:
      # The Bearer token of the API routes (web pages and /health need none): set it in the shell or in .env (openssl rand -hex 32 makes one).
      - "KDEPS_API_AUTH_TOKEN=${KDEPS_API_AUTH_TOKEN:?set KDEPS_API_AUTH_TOKEN to a long random text}"
    volumes:
      # This stays when the container goes.
      # What kdeps keeps: sessions, conversations, memory, saved values, planned jobs.
      - "myagent-state:/home/kdeps/.kdeps"
    restart: unless-stopped
    # The requests in progress finish before the container stops (deploy.limits.drain).
    stop_grace_period: 85s
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:16395/health"]
      interval: 30s
      timeout: 10s
      retries: 3
volumes:
  myagent-state:
    name: myagent-state
```

`docker stop` with no Compose file waits 10 seconds only and then kills the agent. Give it more time: `docker stop -t 85 myagent`.

The last line, `# kdeps:sha256=...`, marks the file as written by kdeps. The next `kdeps build --to package` writes it again only while it is unchanged. Once you edit it, kdeps keeps your copy and says `docker-compose.yml: kept`. Delete the file to get a new one, for example after adding a step that needs a token.

Run with:
```bash
kdeps build myagent-1.0.0.kdeps
export KDEPS_API_AUTH_TOKEN=$(openssl rand -hex 32)   # or put it in .env
docker compose up -d
```

- A workflow with an `apiServer` does not start without `KDEPS_API_AUTH_TOKEN`. When it is not set, `docker compose up` stops and prints the message after `:?`.
- Each value that a step reads gets a line of the same kind: `KDEPS_SECRET_<NAME>` for `secret('NAME')`, the token of a [connector](/reference/resources/connectors) (`GITHUB_TOKEN`), the API key of a cloud model (`OPENAI_API_KEY`), the address of a named SQL connection, and `env('NAME')` with no default. So does a [template](/workflow/templates#docker-and-kubernetes) with `env.NAME`. A name under `runtime.env` is in the image, and gets no line.
- A workflow with [databases of its own](/workflow/databases) gets a volume, such as `orders-data:/app/data`. The data stays when the container is replaced.
- What the agent saves (conversations, saved values, memory, reminders) gets a volume too: `myagent-state:/home/kdeps/.kdeps` (after 3.49.0).
- A web server with a port of its own gets a second line under `ports:`, and [Let's Encrypt](/deploy/tls-https) gets port 80 (after 3.49.0).
- A workflow with no `apiServer` gets no token line and no health check.
- With `kdeps build --tag`, change `image:` to that tag.

## Optimized build process

kdeps uses a simple build process with the official installation script. This gives the smallest possible image and the best compatibility.

kdeps renders the Dockerfile, entrypoint, and supervisord configuration from the `docker/image` asset (`kdeps upgrade docker` refreshes them; `kdeps build --show-dockerfile` prints the result). `kdeps build --to k8s` renders the `k8s/manifests` asset the same way.

```dockerfile
# Example of generated Dockerfile logic
FROM alpine:latest

# Upgrade base packages (security patches), then install dependencies
RUN apk upgrade --no-cache && \
    apk add --no-cache curl bash python3 py3-pip

# Install kdeps via official install script. Released CLIs pin both the
# script ref and the binary tag to their own version; dev builds use main.
RUN curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/v3.49.0/install.sh | sh -s -- -b /usr/local/bin v3.49.0

# kdeps assets (harness, tool definitions, model registries, ...) from the
# machine running kdeps build: the binary ships none, so the container needs
# no download at start
ENV KDEPS_ASSETS_DIR=/app/.kdeps/assets
COPY kdeps-assets/ /app/.kdeps/assets/

# Copy agent files
COPY workflow.yaml /app/workflow.yaml
COPY resources/ /app/resources/

WORKDIR /app
ENTRYPOINT ["kdeps"]
CMD ["run", "workflow.yaml"]
```

The build process also automatically handles:
- **Python environments**: `uv` installs the Python version and the packages of the workflow.
- **Model management**: Pre-pulling models for offline readiness.
- **Service orchestration**: Lightweight `supervisor` to manage API and LLM processes.

## Health checks

An agent with an `apiServer` answers `/health` by itself, with no token. Do not add a route for it.

In Docker Compose:
```yaml
# docker-compose.yml
services:
  myagent:
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:16395/health"]
      interval: 30s
      timeout: 10s
      retries: 3
```

## Kubernetes deployment

kdeps generates Kubernetes manifests directly from your `workflow.yaml` using `kdeps build --to k8s`. No manual YAML authoring needed.

```bash
# Build and push the Docker image first
kdeps build . --tag myregistry/myagent:1.0.0
docker push myregistry/myagent:1.0.0

# Generate manifests
kdeps build --to k8s . \
  --image myregistry/myagent:1.0.0 \
  --output k8s.yaml

# Apply to cluster
kubectl apply -f k8s.yaml
```

Configure Kubernetes settings in `workflow.yaml`:

```yaml
# workflow.yaml
deploy:
  apiServer:
    portNum: 16395
  scale:
    min: 3          # a fixed count: min equal to max writes a plain Deployment
    max: 3
  runtime:
    resources:
      cpuLimit: "2000m"
      memoryLimit: "4Gi"
      cpuRequest: "500m"
      memoryRequest: "1Gi"
    env:
      LOG_LEVEL: info
```

The generated manifest includes a `Deployment` with readiness/liveness probes and a `ClusterIP` `Service`, both derived from your workflow settings.

See the [Kubernetes deployment guide](/deploy/kubernetes) for the full reference.

## LLM server appliance (not an agent image)

This page packages agents (`workflow.yaml` + kdeps). For a standalone OpenAI-compatible model server:

```bash
kdeps model-server build --engine ollama --model llama3.2 --tag myorg/llm:1
kdeps model-server build --engine vllm --model facebook/opt-125m --gpu cuda --tag myorg/vllm:1
```

See [LLM server appliance](/llm-server/).

## HTTPS / custom domain

For automatic Let's Encrypt certificates on a custom domain, add `letsEncrypt:` under `deploy:` in the workflow and publish ports 80 and 443. Persist the certificate cache:

```bash
docker run -p 80:80 -p 443:443 \
  -v kdeps-le:/var/lib/kdeps/letsencrypt \
  -e KDEPS_API_AUTH_TOKEN="$KDEPS_API_AUTH_TOKEN" \
  myagent:1.0.0
```

```yaml
deploy:
  letsEncrypt:
    domain: api.example.com          # cert hostname; its A/AAAA record must point here
    email: ops@example.com           # Let's Encrypt registration email
    cacheDir: /var/lib/kdeps/letsencrypt   # ACME keys + certs; persist it so renewals survive restarts
  apiServer:
    hostIp: "0.0.0.0"                # listen on every interface
    portNum: 443                     # HTTPS + TLS-ALPN-01; also open port 80 for HTTP-01
```

See [TLS and HTTPS (custom domains)](/deploy/tls-https). kdeps also supports static PEM mounts with `certFile`/`keyFile`.

## See also

- [Docker reference](/reference/deploy/docker-reference) - production best practices, security hardening, troubleshooting
- [Workflow configuration](/workflow/configuration) - agent settings
- [Web server mode](/deploy/webserver) - serve frontends
- [LLM backends](/workflow/resources/llm-backends) - backend configuration
- [Management API](/reference/management-api) - live workflow updates with no rebuild
