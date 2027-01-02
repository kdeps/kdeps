---
searchWords: nightly build stable release beta prerelease uninstall kdeps remove kdeps delete kdeps upgrade kdeps update kdeps go back to old version downgrade
---

# Installation reference

This page lists every field and option. The [overview](/start/installation) shows what it does and a first example.


Install the `kdeps` CLI to start building agents locally. Docker is optional - only needed if you want to build container images for deployment.

Already installed? [Quickstart](/workflow/quickstart).

## Installing the kdeps CLI

## macOS (Homebrew)

```bash
brew install kdeps/tap/kdeps
```

## Windows (Scoop)

If you do not use Scoop yet, take the [PowerShell script](#windows-powershell): it needs no other program.

```powershell
scoop bucket add kdeps https://github.com/kdeps/scoop-bucket
scoop install kdeps
```

## Linux packages (deb, rpm, apk, Arch)

Each release attaches native CLI packages, so the package manager tracks the install. Pick the file for your distro from the [newest stable release](https://github.com/kdeps/kdeps/releases/latest):

```bash
sudo apt install ./kdeps_<version>_linux_amd64.deb            # Debian, Ubuntu
sudo dnf install ./kdeps_<version>_linux_amd64.rpm            # Fedora, RHEL
sudo pacman -U kdeps_<version>_linux_amd64.pkg.tar.zst        # Arch
sudo apk add --allow-untrusted ./kdeps_<version>_linux_amd64.apk   # Alpine
```

Use `linux_arm64` in the name on ARM machines.

## Linux, macOS, and Windows (curl)

```bash
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh
```

The script installs the newest stable release into `~/.local/bin`. It checks the download against the checksums of the release, and adds the folder to the `PATH` of your shell. It prints the file it changed. If the folder is already in your `PATH`, it changes no file.

To install one version, or to use another folder, put the options after `sh -s --`:

```bash
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh -s -- 3.50.0
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sudo sh -s -- -b /usr/local/bin   # all users
```

A new release gets its files some minutes after it is published. In that time, the script installs the release before it.

## Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
```

Installs `kdeps.exe` into `%USERPROFILE%\.local\bin` and adds it to your user `PATH`. To pin a version or choose a different directory:

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1))) -Tag v3.50.0 -BinDir C:\tools\bin
```

## Nightly builds {#nightly-builds}

A nightly build has the newest code after the last stable release. It did not pass the full release tests. Take one only to try a change that is not in a release yet. No install command gives you one until you ask for it:

::: code-group

```bash [macOS or Linux]
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh -s -- nightly
```

```powershell [Windows (PowerShell)]
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1))) -Tag nightly
```

```bash [kdeps is installed]
kdeps upgrade --self --nightly
```

:::

- `kdeps --version` shows a name such as `3.48.0-nightly202701010948`: the code after 3.48.0. Before 3.49.0, the install script gave a nightly build on most days. If you have one, the next stable release replaces it: `kdeps upgrade --self`.
- To go back to the stable release before that, run `kdeps upgrade --self --target-version 3.50.0`.
- Homebrew and Scoop have stable releases only. For them, `kdeps upgrade --self --nightly` prints the commands to run.

## Windows (wget in WSL or Git Bash)

```bash
wget -qO- https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh
```

> Note: [Git Bash](https://git-scm.com/downloads/win) or [WSL](https://learn.microsoft.com/en-us/windows/wsl/install) also work if you prefer the shell-based installer above. Git Bash has `curl` and no `wget`, so use the `curl` command there.

## From source

Recommended: `go install`. It needs Go and a C compiler (`gcc` or `clang`).

```bash
go install github.com/kdeps/kdeps/v3@latest
```

Releases up to v3.40.0 do not install this way.

Or build manually:

```bash
git clone https://github.com/kdeps/kdeps.git
cd kdeps
make build
./kdeps --version
```

On Windows without `make` (or Git Bash/WSL), `build.ps1` and `build.bat` in the
repo root do the same build with version/commit info embedded, matching
`make build`:

```powershell
.\build.ps1
```
```cmd
build.bat
```

## Computers behind a proxy

Set the proxy, and the certificate of your company if the proxy opens HTTPS connections, before the first run. See [Company network](/workflow/company-network).

## Computers with no internet

Copy the archive of kdeps to the computer, then use a copy of everything that kdeps downloads. See [Offline mirror](/reference/registry/cli#offline-mirror).

## Verify installation

```bash
kdeps --version
```

The output is similar to this:
```
kdeps version 3.50.0 (commit: ...)
```

## Tab completion

With the Tab key, the shell completes the commands and flags of kdeps, and the names that they take: components for `kdeps add`, installed agents for `kdeps run`, models for `kdeps model`, templates for `kdeps new --template`, waiting approvals for `kdeps approve`, the keys of a workflow file for `kdeps explain`, functions for `kdeps explain functions`. Load it when a shell starts:

::: code-group

```bash [bash]
# on macOS: ~/.bash_profile
echo 'eval "$(kdeps completion bash)"' >> ~/.bashrc
```

```bash [zsh]
echo 'autoload -Uz compinit; compinit; source <(kdeps completion zsh)' >> ~/.zshrc
```

```bash [fish]
mkdir -p ~/.config/fish/completions
kdeps completion fish > ~/.config/fish/completions/kdeps.fish
```

```powershell [PowerShell]
New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
Add-Content $PROFILE 'kdeps completion powershell | Out-String | Invoke-Expression'
```

:::

Open a new terminal, type `kdeps add ` and press Tab. `kdeps completion bash --help` prints these lines for bash, and so for each shell.

- **bash** needs no other package.
- **fish**: write the file again after an update of kdeps.
- Tab also works after an open quote: `kdeps eval 'upp` gives `kdeps eval 'upper(`, and `kdeps eval '1 + upp` gives `kdeps eval '1 + upper(`.
- After an update from kdeps 3.46 or older, open a new terminal: the shell then loads the new script.

See [`kdeps completion`](/reference/cli-machine#kdeps-completion) for what Tab offers for each command.

## Update kdeps

```bash
kdeps upgrade --self
```

This installs the newest stable release, or prints the command of your package manager. `kdeps upgrade`, with no dashes, is a different command: it updates the prompts, tools and packages that kdeps downloaded, not kdeps. See [`kdeps upgrade --self`](/reference/cli-machine#kdeps-upgrade) for older versions, and [Nightly builds](#nightly-builds).

- On kdeps 3.46.0 or older, the command is `kdeps --upgrade`. `kdeps upgrade --self` is new in 3.47.0. The install command also updates each version, also an older one: run it again.
- To find out if there is a newer kdeps, run `kdeps upgrade --self --check`. kdeps also says so at the end of `kdeps upgrade` and `kdeps upgrade --check`, after `kdeps install` in a terminal, and in `kdeps doctor`. It asks GitHub for the newest release only in these commands, and not in offline mode or with a mirror.
- [Before you upgrade](/reference/stability#before-you-upgrade) has the steps for an agent that people use.
- With `--target-version`, kdeps asks before it installs. With an install from Homebrew or Scoop, it installs nothing: it prints the commands that get that version.
- With Homebrew, the command is `brew update && brew upgrade kdeps`. Homebrew lists what it updates and asks `Do you want to proceed with the upgrade?`: type `y`.
- With Scoop, stop your agents (`kdeps stop --all`), then run `kdeps model --stop`, `scoop update` and `scoop update kdeps`. Scoop does not update a program that runs, and the program that holds the model of an agent stays for 10 seconds after the agent. On kdeps 3.48.0 and older, which have no `--stop`, wait these 10 seconds. Without the first `scoop update`, Scoop can say that your old version is the latest one.
- On Windows with kdeps 3.48.0 or older, update with no agent running: stop your agents and wait 10 seconds. The first update while an agent runs works, but the next one fails with `Access is denied` and keeps the version that you had. Newer releases update any number of times while an agent runs. The agent and its local model keep the version that they started with until you start the agent again.

## Uninstall kdeps {#remove-kdeps}

1. Look at what is in `~/.kdeps`, and keep what you need, while kdeps is still there. The folder holds your settings and API keys (`config.yaml`), the secrets vault, installed agents, saved memory, and downloaded models. kdeps cannot bring them back.

   ```bash
   kdeps clean            # lists what is in there, and its size; it removes nothing until you name something
   kdeps backup           # writes kdeps-backup-DATE.tar.gz in this folder: settings, keys, vault, agents, notes
   ```

   Without `--encrypt`, the backup file holds your API keys as plain text.

2. Stop all agents with [`kdeps stop --all`](/workflow/background#stop-an-agent), or each one with `Ctrl+C` in its terminal. The program that holds its local model, or PyBot, stays for 10 more seconds. On macOS and Linux, that does not stop the next steps. On Windows, that program keeps `kdeps.exe` and a file in `.kdeps` in use: you get `Access to the path ... is denied`, or Scoop says that kdeps is still running. Stop it at once:

   ```bash
   kdeps model --stop
   ```

   ```text
   Stopped: pybot
   ```

   - `Still runs, a running agent uses it: pybot` means that an agent is still up. The command does not stop a model that an agent uses. Stop that agent, then run the command again.
   - `kdeps model --stop` is new in 3.49.0. On 3.48.0 and older, wait 10 seconds after the last agent stopped. If a file is still in use, `Stop-Process -Name kdeps` in PowerShell stops every kdeps program.
   - If you removed `kdeps.exe` before this step, wait 10 seconds, or run `Stop-Process -Name kdeps`.

3. Remove the binary the way you installed it:

   | Installed with | Command |
   |---|---|
   | `install.sh` | `rm ~/.local/bin/kdeps` |
   | `install.ps1` | `Remove-Item "$env:USERPROFILE\.local\bin\kdeps.exe"` |
   | Homebrew | `brew uninstall kdeps` |
   | Scoop | `scoop uninstall kdeps` |
   | winget | `winget uninstall Kdeps.Kdeps` |
   | `.deb` | `sudo apt remove kdeps` |
   | `.rpm` | `sudo dnf remove kdeps` |
   | `.apk` | `sudo apk del kdeps` |
   | Arch package | `sudo pacman -R kdeps` |
   | `go install` | `rm "$(go env GOPATH)/bin/kdeps"` |

   After an upgrade on Windows, the folder can also have hidden files: `.kdeps.exe.old`, `.kdeps.exe.old.1` for a version that still ran at the next upgrade, and, after an upgrade that failed, `.kdeps.exe.new`. kdeps removes the old ones when it starts and no program uses them. Remove them with `Remove-Item -Force "$env:USERPROFILE\.local\bin\.kdeps.exe.*"`.

4. If you used `install.sh`, remove the line that it added to your shell file. The line has `.local/bin` in it. Keep it if other programs are in that folder. `install.ps1` added the folder to the `PATH` of your Windows user. To remove it there:

   ```powershell
   $dir = "$env:USERPROFILE\.local\bin"
   $rest = [Environment]::GetEnvironmentVariable('Path', 'User') -split ';' | Where-Object { $_ -and $_ -ne $dir }
   [Environment]::SetEnvironmentVariable('Path', ($rest -join ';'), 'User')
   ```

5. Delete the folder: `rm -r ~/.kdeps`. The same command works in PowerShell.

Your projects are not in `~/.kdeps`. They stay where you made them.

## First run: assets

The binary ships no prompts, schemas, templates or tool definitions. The first command downloads only the parts it needs from kdeps.io, with no question, and prints one line:

```text
Downloading the parts of kdeps that this command needs (first time only)...
```

To install more at once, run `kdeps install --profile list` (a picker in the terminal) or `kdeps install --profile NAME`. The profiles are `minimum`, `workflows`, `agent`, `deploy` and `full`. `KDEPS_PROFILE=<name>` installs one on the first run. (`install --profile` is new after 3.50.0. In 3.50.0 and older, the command is `profile`.)

`kdeps run` installs the harness, the events, and the actions only when the workflow has a chat resource. A chat with `loop:` also installs the tools, presets, memory, and policy sets. A workflow with no chat loads the schemas, the defaults, and the model lists.

If a later command needs more, kdeps installs only the parts that its loader needs. `kdeps new` installs the project template it writes. It upgrades the schema when that template needs a source the installed schema does not list. A small profile stays small and does not stop you. With `minimum`, a chat with `loop:` adds these core tools:

- Files: `read_file`, `write_file`, `edit_file`, `list_files`, `tail_file`.
- Shell: `bash_exec` and its job tools.
- `search_local` and memory. Install `tools/knowledge_recall` when a chat lists it.

- Web and search tools: `kdeps install tools`, or one at a time (`kdeps install tools/web_search`).
- `kdeps install <set>` adds a set. `kdeps install --profile NAME` switches profile and prunes the rest.
- CI or Docker: the same, with no prompt. Set `KDEPS_PROFILE=agent` (or another profile) to install one up front.
- A [shelf](/reference/glossary#shelf) files the same items by category: `kdeps list rag` shows one. The id stays `set/name`.

## Docker (optional)

You need Docker only to build container images for deployment. For local development and tests, kdeps runs natively without Docker.

### Install Docker

- **macOS**: [Docker Desktop for Mac](https://docs.docker.com/desktop/install/mac-install/)
- **Windows**: [Docker Desktop for Windows](https://docs.docker.com/desktop/install/windows-install/)
- **Linux**: [Docker Engine](https://docs.docker.com/engine/install/)

### Verify Docker installation

```bash
docker --version
```

## Local LLMs (no install needed)

A chat with no `model:` runs on PyBot, a small stand-in that needs no API key.
For a real local model, name one. The default backend is llamafile: no server,
no GPU, no API key. The alias `llama3.2:1b` (~1.1 GB) downloads on its first run. Full aliases, Ollama, and GGUF:
[Local models](/start/local-models).

```bash
kdeps model --list      # see all known model aliases
kdeps upgrade models       # newest registry (harvested nightly from HuggingFace)
```

On a Mac with an Apple chip and no Command Line Tools of Apple, a llamafile model such as `llama3.2` runs on the processor only. With the tools, it also uses the graphics chip: `xcode-select --install`. kdeps 3.48.0 and older need the tools to start such a model.

## First-run setup

The first time you run kdeps in a terminal with no `~/.kdeps/config.yaml`, it
asks if you want to set up language models. Press Enter to skip the setup. If
you select yes, kdeps opens the backend list and writes the configuration:

```text
  Set up language models in ~/.kdeps/config.yaml?
    [1] Yes
    [0] Not now

  Enter number [0]: 1

  How should kdeps run language models?
    [1] llamafile  local, self-contained, no server install (recommended)
    [2] gguf       local GGUF models via llama.cpp
    [3] cloud      OpenAI, Anthropic, DeepSeek, Groq, xAI, ... (needs an API key)
    [4] ollama     connect to an Ollama server
    [5] router     route across multiple models by strategy (advanced)
    [0] Skip (configure later)
```

Each choice fills in the matching `llm:` fields:

- **llamafile / gguf** - sets `backend` and a default model.
- **cloud** - sets `backend`, prompts for the provider's API key, and stores it under `llm.<provider>_api_key`.
- **ollama** - sets `backend: ollama` and the host URL.
- **router** - collects the models to route across and a strategy (`fallback`, `round_robin`, `token_threshold`, `cost_optimized`), written as `models:` and `strategy:` under `llm:`.

In non-interactive environments (CI, pipes) kdeps skips the wizard and writes a
fully commented template instead. To run the wizard again, move
`~/.kdeps/config.yaml` to another name first: the file holds your API keys and the API token. Or edit it directly with `kdeps config --edit`.

## Ollama (optional)

To use [Ollama](https://ollama.com) instead of the default llamafile backend:

```bash
# macOS / Linux
curl -fsSL https://ollama.com/install.sh | sh
ollama pull llama3.2:1b
```

Then select it in `~/.kdeps/config.yaml`:

```yaml
llm:
  backend: ollama  # default is "file" (llamafile)
```

## Upgrading from v2

A project that was made for kdeps v2 needs a new format. One command changes the files:

```bash
kdeps validate --fix
```

See [Update an old project](/workflow/update-project).

## Troubleshooting

### Permission denied error

If the script cannot write to the folder, install into your own folder (the default) or use `sudo` with a system folder:

```bash
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sudo sh -s -- -b /usr/local/bin
```

Do not use `sudo` without `-b`: kdeps then goes to the home folder of `root`.

### Command not found

If `kdeps` is not found after installation, open a new terminal. If it is still not found, add `~/.local/bin` to your PATH:

```bash
# Add to ~/.bashrc or ~/.zshrc
export PATH="$HOME/.local/bin:$PATH"
```

Then reload your shell:
```bash
source ~/.bashrc  # or source ~/.zshrc
```

In PowerShell on Windows, the message is `The term 'kdeps' is not recognized as the name of a cmdlet`. `install.ps1` puts `kdeps.exe` in `%USERPROFILE%\.local\bin`. To add that folder to the `PATH` of your Windows user:

```powershell
$dir = "$env:USERPROFILE\.local\bin"
$old = [Environment]::GetEnvironmentVariable('Path', 'User')
[Environment]::SetEnvironmentVariable('Path', ($old.TrimEnd(';') + ";$dir"), 'User')
```

Then open a new terminal.

### Docker permission issues (Linux)

If you get permission errors when you run Docker commands:

```bash
sudo usermod -aG docker $USER
# Log out and back in for changes to take effect
```

## See also

- [Quickstart](/workflow/quickstart) - build your first workflow API
- [Agent loop](/workflow/agent-loop/) - a chat that calls tools
- [CLI reference](/reference/cli) - Complete command reference
- [Workflow configuration](/workflow/configuration) - Learn about workflow settings
- [Examples](https://github.com/kdeps/kdeps/tree/main/examples) - Browse example workflows
