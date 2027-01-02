# Packaging commands

Overview: [kdeps deploy](/deploy/).


`kdeps build` makes what you need to run a project on another computer. `--to` picks it:

| Command | Makes |
|---|---|
| [`kdeps build`](#kdeps-bundle-build) | A Docker image (`--to docker`, the default) |
| [`kdeps build --to package`](#kdeps-bundle-package) | One file that `kdeps run` starts |
| [`kdeps build --to binary`](#kdeps-bundle-prepackage) | A program that runs with no kdeps installed |
| [`kdeps build --to iso`](#kdeps-export-iso) | An image that starts the agent on a virtual machine or a computer |
| [`kdeps build --to k8s`](#kdeps-export-k8s) | The files for Kubernetes |

Each flag belongs to some of these. `kdeps build --help` names them, and a flag that does nothing is an error. kdeps before 3.47 had other names for these: see [Names that changed](/reference/cli#names-that-changed).

## `kdeps build --to package` {#kdeps-bundle-package}

Package workflow or component into an archive for distribution.

```bash
kdeps build --to package [directory] [flags]
```

With no directory, it packages the current folder, like `kdeps run`. `kdeps build`, `kdeps build --to iso` and `kdeps build --to k8s` do the same.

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
- Respects `.kdepsignore` exclusions, and leaves out hidden files (`.env`, `.git`), earlier `.kdeps`/`.kagency`/`.komponent` packages and binaries from `--to binary`

**Examples:**

```bash
kdeps build --to package my-agent/                # Creates my-agent-1.0.0.kdeps
kdeps build --to package my-agency/               # Creates my-agency-1.0.0.kagency
kdeps build --to package my-component/            # Creates greeter-1.0.0.komponent
kdeps build --to package my-agent/ --output dist/
kdeps build --to package my-agent/ --name custom-agent
```

---

## `kdeps build --to binary` {#kdeps-bundle-prepackage}

Put a project, or a `.kdeps` or `.kagency` package, with the kdeps runtime into a single
self-contained executable, for the kind of computer that runs the command. The produced binary needs no kdeps
installation: running it executes the embedded package directly, on the kdeps
assets (harness, tool definitions, model registries, ...) of the machine that
packaged it.

```bash
kdeps build --to binary [directory|package.kdeps|package.kagency] [flags]
```

With no path, it takes the project in the current folder. It packs a project first, so you do not run `kdeps build --to package` before.

::: warning For a machine with no network, make the package first
On a new computer, `kdeps build --to binary` of a folder can leave out a part of kdeps that the binary needs (3.50.0 and older). The binary then downloads it at its start, and with no network it stops and says that [the kdeps assets are not installed](/reference/troubleshooting#kdeps-assets-are-not-installed). Make the package first, and give that file:

```bash
kdeps build --to package my-agent/
kdeps build --to binary my-agent-1.0.0.kdeps --include-models
```
:::

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--output, -o` | Output directory | `.` (current) |
| `--arch` | The target (`linux-amd64`, `linux-arm64`, `darwin-amd64`, `darwin-arm64`, `windows-amd64`), or `all` | this computer. In 3.50.0 and older: all |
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
--to binary --include-models         run the binary
        |                                  |
        v                                  v
[kdeps runtime][workflow][model]  -->  model served from the
   one executable file                 embedded .kdeps-models/
```

**Examples:**

```bash
# For this kind of computer
kdeps build --to binary my-agent-1.0.0.kdeps

# For each kind
kdeps build --to binary my-agent-1.0.0.kdeps --arch all

# One target, fully offline (model embedded)
kdeps build --to binary my-agent-1.0.0.kdeps --arch linux-amd64 --include-models

# Agencies work the same way
kdeps build --to binary my-agency-1.0.0.kagency --include-models
```

---

## `kdeps build` {#kdeps-bundle-build}

Build Docker image from workflow.

```bash
kdeps build [PROJECT] [flags]
```

**Accepts:** directory, workflow file, or `.kdeps` package.

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--gpu` | GPU type: `cuda`, `rocm`, `intel`, `vulkan` (auto-selects Ubuntu base) | None (CPU, Alpine) |
| `--tag` | Docker image tag | `NAME:VERSION` of the workflow |
| `--no-cache` | Build without cache | `false` |
| `--show-dockerfile` | Show the Dockerfile that kdeps writes | `false` |

**Examples:**

```bash
kdeps build examples/chatbot                            # CPU, Alpine
kdeps build examples/chatbot --gpu cuda                 # NVIDIA GPU
kdeps build examples/chatbot --gpu rocm                 # AMD GPU
kdeps build examples/chatbot --tag my-agent:v1.0.0
kdeps build myapp-1.0.0.kdeps                          # From package
```

---

## `kdeps build --to iso` {#kdeps-export-iso}

Make an image that starts your agent on a virtual machine or on a computer, with no other system on it. It needs Docker. kdeps downloads LinuxKit, the program that makes the image.

```bash
kdeps build --to iso [path] [flags]
```

The image starts with no network. It has no login console and installs no packages at boot.

**What to know before you build one:**

- **It keeps no data.** The image is read-only, so a database, a conversation and a saved file are gone after each restart. For an agent that stores data, use [Docker with a volume](/deploy/docker), or a [database server](/workflow/databases).
- **Choose the format for the place where it runs.** See the table. With kdeps 3.50.0 and older, only the ISO starts.
- **Build it on the same kind of processor.** An image for an ARM computer needs an ARM computer, or a GitHub runner such as `ubuntu-24.04-arm`.
- **An agency** works too, after 3.50.0. With older versions the build stops with `failed to add workflow.yaml`.

| `--format` | Use it for |
| :--- | :--- |
| `iso` (default) | The CD/DVD drive of a virtual machine. It does not start from a USB drive. |
| `raw` | A USB drive, the disk of a computer, or the disk of a virtual machine |
| `qcow2` | The disk of a virtual machine in QEMU, Proxmox or OpenStack |

An image cannot take env at boot. For a workflow with an `apiServer`, kdeps writes the API auth token into the image at build time:

```bash
export KDEPS_API_AUTH_TOKEN="$(openssl rand -hex 32)"
kdeps build --to iso .                               # reads KDEPS_API_AUTH_TOKEN

ISO_TOKEN=... kdeps build --to iso . --api-token-env ISO_TOKEN   # read another env var
```

| Flag | Default | Purpose |
|------|---------|---------|
| `--output`, `-o` | `NAME-VERSION.iso` in the current folder | The file to write |
| `--api-token-env` | `KDEPS_API_AUTH_TOKEN` | Env var that holds the API auth token. The export stops when the workflow has an `apiServer` and this var is empty. `--show-config` prints a placeholder, not the token. |
| `--hostname` | `kdeps` | The name of the virtual machine |
| `--size` | from the size of the Docker image | Size of the disk, such as `4096M` or `8G` |
| `--show-config` | `false` | Show the LinuxKit file, and build nothing |

The token is inside the image. Store the image as a secret.

See `kdeps build --to iso --help` for the full list of flags.

### Start the image {#start-the-image}

When the build ends, kdeps prints the file and one QEMU command that starts it on your computer:

```text
Image built successfully!
  File: /home/me/my-agent/my-agent-1.0.0.iso (988.2 MB)
  Ports: 16395
  The API token is in the file: keep the file as you keep a secret

Try it in QEMU:
  qemu-system-x86_64 -accel kvm -cpu host -m 4096 -smp 2 \
    -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd \
    -cdrom /home/me/my-agent/my-agent-1.0.0.iso \
    -net nic -net user,hostfwd=tcp::16395-:16395
Then, when it has started: curl http://localhost:16395/health
```

- An ISO starts with EFI firmware. A `raw` or `qcow2` image starts with EFI firmware or with BIOS. kdeps looks for the firmware file of QEMU on your computer and puts its path in the command. When it finds none, the command says so: install it with `brew install qemu` (macOS), `sudo apt install ovmf` (Ubuntu, Debian) or `sudo dnf install edk2-ovmf` (Fedora, RHEL).
- With `-accel kvm` (Linux) or `-accel hvf` (macOS) the image starts in some seconds. On a computer with neither, or with another processor than the image, the command has `-cpu max`: QEMU then emulates the processor, and the first answer of the agent can take more than a minute.
- `kdeps build --to iso --verbose` also prints the steps below.

**A USB drive, or the disk of a computer** (`--format raw`, after 3.50.0)

1. Write the file to it: `sudo dd if=my-agent-1.0.0.raw of=/dev/sdX bs=4M status=progress`. `/dev/sdX` is the drive: `dd` deletes what is on it.
2. Start the computer from it, in UEFI mode with Secure Boot off, or in BIOS (Legacy) mode. The agent starts by itself.

The image has drivers for common Intel network cards, and none for Wi-Fi. For other hardware, or for an agent that keeps data, install Linux on the computer and [keep the agent running](/deploy/keep-running) with systemd.

**VMware, VirtualBox, Proxmox and Hyper-V**

| Program | `--format iso` | `--format raw` or `qcow2` (after 3.50.0) |
| :--- | :--- | :--- |
| VMware | New VM: guest OS Other Linux (64-bit), firmware EFI. Attach the ISO as CD/DVD. For ESXi, upload the ISO to a datastore first. | `qemu-img convert -f raw -O vmdk FILE FILE.vmdk` (`-f qcow2` for qcow2), then attach the `.vmdk` as the disk. |
| VirtualBox | New VM: type Linux, version Other Linux (64-bit). Settings > System > Enable EFI. Settings > Storage > add the ISO as optical drive. | `VBoxManage convertfromraw FILE FILE.vdi --format VDI` (for qcow2: `qemu-img convert -f qcow2 -O vdi FILE FILE.vdi`), then attach the `.vdi` as the disk. |
| Proxmox VE | Upload the ISO (Datacenter > Storage > ISO Images). Create a VM: OS type Linux, BIOS OVMF (UEFI), machine q35. Add the ISO as CD/DVD drive. | `qm importdisk <vmid> FILE local-lvm`, then attach the disk to the VM. |
| Hyper-V | New VM: Generation 2. Settings > Security: Secure Boot off. Add the ISO as DVD drive, first in the boot order. | |

Give the virtual machine 1 GB of memory or more, and 4 GB or more with a model such as `llama3.2` inside. The agent answers within a minute after the start.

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

## `kdeps export action`

Write a file for GitHub Actions, so that GitHub runs the agent for each new issue, pull request or comment that its `github_inbox` listener takes. [GitHub issues and pull requests](/workflow/github#let-github-run-it) explains the steps. This needs a kdeps release after 3.51.0.

```bash
kdeps export action [path] [flags]
```

The path is one project, in the git repository whose issues it answers.

**Flags:**

| Flag | Short | Description | Default |
|---|---|---|---|
| `--output` | `-o` | Output file path, or `-` for stdout | `.github/workflows/NAME.yml` in the top folder of the repository, where `NAME` is the name of the workflow |
| `--force` | | Replace the file when it exists | `false` |

---

## `kdeps build --to k8s` {#kdeps-export-k8s}

Write the Kubernetes files of a workflow: a Knative Service that scales to zero, or a Deployment, as `deploy.scale` says.

```bash
kdeps build --to k8s [path] [flags]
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
kdeps build --to k8s examples/chatbot              # Print to stdout
kdeps build --to k8s examples/chatbot \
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
- [Dev commands](/reference/cli-dev) - run, validate, test, new
- [Docker deployment](/deploy/docker)
- [Kubernetes deployment](/deploy/kubernetes)
