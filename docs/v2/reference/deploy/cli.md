# Packaging commands

Overview: [kdeps deploy](/deploy/).


Package workflows for distribution and generate deployment artifacts.

## `kdeps bundle package`

Package workflow or component into an archive for distribution.

```bash
kdeps bundle package [directory] [flags]
```

With no directory, it packages the current folder, like `kdeps run`. `kdeps bundle build`, `kdeps export iso` and `kdeps export k8s` do the same.

**Output by detected manifest:**

| Detected file | Output format | Extension |
|---|---|---|
| `workflow.yaml` | Workflow package | `.kdeps` |
| `agency.yaml` | Agency package | `.kagency` |
| `component.yaml` | Component package | `.komponent` |

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--output, -o` | Output directory | `.` (current) |
| `--name` | Package name | From metadata (name-version) |

**What it packages:**
- Main manifest (`workflow.yaml`, `agency.yaml`, or `component.yaml`)
- All resource files (`resources/`)
- Python requirements (`requirements.txt`)
- Data files and scripts
- HTML/CSS/JS assets (for components)
- Respects `.kdepsignore` exclusions, and leaves out hidden files (`.env`, `.git`), earlier `.kdeps`/`.kagency`/`.komponent` packages and `prepackage` binaries

**Examples:**

```bash
kdeps bundle package my-agent/                # Creates my-agent-1.0.0.kdeps
kdeps bundle package my-agency/               # Creates my-agency-1.0.0.kagency
kdeps bundle package my-component/            # Creates greeter-1.0.0.komponent
kdeps bundle package my-agent/ --output dist/
kdeps bundle package my-agent/ --name custom-agent
```

---

## `kdeps bundle prepackage`

Bundle a `.kdeps` or `.kagency` package with the kdeps runtime into a single
self-contained executable per architecture. The produced binary needs no kdeps
installation: running it executes the embedded package directly, on the kdeps
assets (harness, tool definitions, model registries, ...) of the machine that
packaged it.

```bash
kdeps bundle prepackage [package.kdeps|package.kagency] [flags]
```

With no package, in a project folder it uses the one `kdeps bundle package` wrote there (`NAME-VERSION.kdeps` from `workflow.yaml`), and elsewhere the only `.kdeps` or `.kagency` file in the folder.

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--output, -o` | Output directory | `.` (current) |
| `--arch` | Single target (e.g. `linux-amd64`) | all targets |
| `--kdeps-version` | Runtime version to embed | running binary's version |
| `--include-models` | Pre-bake the chat models' llamafiles into the executable | off |

**`--include-models`** makes the binary fully offline. kdeps resolves each
literal `model:` of a `chat:` resource in the workflows of the package through
the llamafile registry. If the model is not in your local cache, kdeps downloads
it. Then kdeps embeds it under a reserved `.kdeps-models/` directory. At run
time, the embedded models are the llamafile cache, so aliases like
`llama3.2:1b` resolve without a network. Each model adds about 1.1 GB to the
output binary.

PyBot, the default chat model of a new project, is not a model file. kdeps
does not bundle it. Run `kdeps model llama3.2` first to use a local model.

```text
prepackage --include-models          run the binary
        |                                  |
        v                                  v
[kdeps runtime][workflow][model]  -->  model served from the
   one executable file                 embedded .kdeps-models/
```

**Examples:**

```bash
# All architectures
kdeps bundle prepackage my-agent-1.0.0.kdeps

# One target, fully offline (model embedded)
kdeps bundle prepackage my-agent-1.0.0.kdeps --arch linux-amd64 --include-models

# Agencies work the same way
kdeps bundle prepackage my-agency-1.0.0.kagency --include-models
```

---

## `kdeps bundle build`

Build Docker image from workflow.

```bash
kdeps bundle build [path] [flags]
```

**Accepts:** directory, workflow file, or `.kdeps` package.

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--gpu` | GPU type: `cuda`, `rocm`, `intel`, `vulkan` (auto-selects Ubuntu base) | None (CPU, Alpine) |
| `--tag, -t` | Docker image tag | From workflow metadata |
| `--no-cache` | Build without cache | `false` |

**Examples:**

```bash
kdeps bundle build examples/chatbot                            # CPU, Alpine
kdeps bundle build examples/chatbot --gpu cuda                 # NVIDIA GPU
kdeps bundle build examples/chatbot --gpu rocm                 # AMD GPU
kdeps bundle build examples/chatbot --tag my-agent:v1.0.0
kdeps bundle build myapp-1.0.0.kdeps                          # From package
```

---

## `kdeps export iso`

Export a workflow as a bootable image (ISO, raw disk, or qcow2) using LinuxKit.

```bash
kdeps export iso [path] [flags]
```

The ISO boots offline. It has no login console and installs no packages at boot.

An ISO cannot take env at boot. For a workflow with an `apiServer`, kdeps writes the API auth token into the image at build time:

```bash
export KDEPS_API_AUTH_TOKEN="$(openssl rand -hex 32)"
kdeps export iso .                               # reads KDEPS_API_AUTH_TOKEN

ISO_TOKEN=... kdeps export iso . --api-token-env ISO_TOKEN   # read another env var
```

| Flag | Default | Purpose |
|------|---------|---------|
| `--api-token-env` | `KDEPS_API_AUTH_TOKEN` | Env var that holds the API auth token. The export stops when the workflow has an `apiServer` and this var is empty. `--show-config` prints a placeholder, not the token. |

The token is inside the image. Store the ISO as a secret.

See `kdeps export iso --help` for the full list of formats and flags.

---

## `kdeps export openapi`

Write an OpenAPI 3.0 file (JSON) for the API routes of a workflow. Import it in Postman or Insomnia, or make a client in another language from it.

```bash
kdeps export openapi [path] [flags]
```

**Flags:**

| Flag | Short | Description | Default |
|---|---|---|---|
| `--server` | | The URL that clients call | `http://localhost:PORT`, or the `letsEncrypt` domain |
| `--output` | `-o` | Output file path | stdout |

```bash
kdeps export openapi . --server https://agent.example.com --output openapi.json
```

The file has each path and method of `deploy.apiServer.routes`, the fields from `validations.required`, `validations.rules` and `validations.params`, both token headers, and the answers. A field that a step reads with `get()` but no `validations:` names is not in it.

---

## `kdeps export mcp`

Print the settings that make an app start this agent and use it, or add them to the app with `--save`. Each POST route is one tool. [Use your agent in Claude and Cursor](/workflow/use-in-apps) has the steps.

```bash
kdeps export mcp [path] [flags]
```

The path is a project, an agency or a `.kdeps` file. The settings have absolute paths, so run the command again after you move the project or kdeps.

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--for` | The app: `claude-desktop`, `claude-code`, `cursor`, `vscode` or `codex` | `mcpServers` settings for any app |
| `--save` | Add the agent to the app. Needs `--for` | only print |
| `--name` | The name of the agent in the app | `metadata.name` |
| `--force` | With `--save`, replace another entry that has the same name | |

| `--for` | What `--save` does |
|---|---|
| `claude-desktop` | adds the agent to `claude_desktop_config.json` |
| `cursor` | adds the agent to `~/.cursor/mcp.json` |
| `claude-code` | runs `claude mcp add --scope user` |
| `vscode` | runs `code --add-mcp` |
| `codex` | runs `codex mcp add` |

kdeps keeps all other settings in a file, and does not change a file that is not plain JSON, such as one with comments. For an app that starts from the desktop, the entry has the `PATH` of your terminal (not on Windows), so that steps find the same programs.

---

## `kdeps export ci`

Write a CI file: on each push to `main` or `master` and each pull request it installs this version of kdeps, checks the files with `kdeps validate --skip-env` and runs the evals with `kdeps test`. [Work on an agent in a team](/workflow/teams) explains the parts.

```bash
kdeps export ci [path] [flags]
```

The path is a project, or a folder with several, in a git repository.

**Flags:**

| Flag | Short | Description | Default |
|---|---|---|---|
| `--for` | | `github` or `gitlab` | `github` |
| `--output` | `-o` | Output file path, or `-` for stdout | `.github/workflows/kdeps.yml` or `.gitlab-ci.yml` in the top folder of the repository |
| `--force` | | Replace the file when it exists | `false` |

---

## `kdeps export k8s`

Generate Kubernetes Deployment and Service manifests from a workflow.

```bash
kdeps export k8s [path] [flags]
```

**Arguments:** directory, workflow file, or `.kdeps` package.

**Flags:**

| Flag | Short | Description | Default |
|---|---|---|---|
| `--image` | `-i` | Container image name | `{name}:{version}` |
| `--output` | `-o` | Output file path | stdout |
| `--network-policy` | | Also generate an ingress-restricting NetworkPolicy | Off |

**Examples:**

```bash
kdeps export k8s examples/chatbot              # Print to stdout
kdeps export k8s examples/chatbot \
  --image my-registry/chatbot:v1.0.0 \
  --output k8s.yaml                            # Save to file
```

`deploy.scale` selects the output: a Knative Service that scales to zero (default), a KEDA `HTTPScaledObject` (`engine: keda`), or a fixed Deployment (`min` equal to `max`). A workflow that no request can wake gets one pod. See [Scale to zero](/reference/deploy/kubernetes#scale-to-zero).

`runtime` in `workflow.yaml` controls the container:
- `resources` - CPU/memory limits and requests
- `env` - container environment variables
- `networkPolicy: true` - appends a NetworkPolicy restricting ingress to the configured ports
- `portNum` inside `apiServer:`/`webServer:` - exposed ports
- `installOllama: true` - adds Ollama backend port (11434) to the manifest; Ollama listens on `127.0.0.1` in the pod only

See [Kubernetes deployment](/deploy/kubernetes) for full details.

## See also

- [CLI overview](/reference/cli) - global flags, exit codes, env vars
- [Dev commands](/reference/cli-dev) - run, serve, validate, new
- [Docker deployment](/deploy/docker)
- [Kubernetes deployment](/deploy/kubernetes)
