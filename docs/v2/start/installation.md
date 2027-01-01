---
searchWords: install setup set up download brew homebrew scoop windows linux macos mac upgrade update uninstall remove kdeps delete kdeps rollback roll back downgrade older version pin version
---

# Installation

Install the `kdeps` CLI with one command. It needs no administrator rights. Docker is optional: you need it only to build container images.

::: code-group

```bash [macOS or Linux (Homebrew)]
brew install kdeps/tap/kdeps
```

```bash [macOS or Linux (script)]
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh
```

```powershell [Windows (PowerShell)]
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
```

```powershell [Windows (Scoop)]
scoop bucket add kdeps https://github.com/kdeps/scoop-bucket
scoop install kdeps
```

:::

The scripts install the latest release into `~/.local/bin` (`%USERPROFILE%\.local\bin` on Windows) and add that folder to your `PATH`.

On Windows, pick the PowerShell script: it needs no other program, and `kdeps upgrade --self` updates it. Pick Scoop if you already use it. The script does not work in the Command Prompt (`cmd.exe`): open PowerShell. In Git Bash, use the script for macOS or Linux.

## Check the install

```bash
kdeps --version     # prints the version
kdeps doctor        # checks the setup: config, Python, disk, memory, port, network
```

If the shell does not find `kdeps`, open a new terminal.

## What kdeps needs

- **`python3`** for steps that run Python, and for some components. A new project needs none: if no Python 3 on your computer starts, kdeps downloads one (about 25 MB) for PyBot, the rule-based chatbot of a new project. kdeps 3.48.0 and older do not, and need `python3` for PyBot too. On Windows: `winget install Python.Python.3.12`. On a Mac: `xcode-select --install`.
- **The Command Line Tools of Apple are optional** on a Mac with an Apple chip. Without them, a llamafile model such as `llama3.2` runs on the processor only. With them, it also uses the graphics chip: `xcode-select --install`. If you have Homebrew, you have them. kdeps 3.48.0 and older need the tools to start such a model.
- **Disk space for a model**, if you use a local language model. The smallest one is 1.1 GB. `kdeps model NAME` tells you if the disk and the memory are sufficient.
- **No account and no API key.** A cloud model needs the key of its provider.

## Update or uninstall kdeps {#update-or-remove}

```bash
kdeps upgrade --self                           # the newest release
kdeps upgrade --self --target-version 3.48.0   # one version, also an older one
```

- On kdeps 3.46.0 or older, the command is `kdeps --upgrade`. `kdeps upgrade --self` is new in 3.47.0.
- kdeps does not update itself. A server stays on its version until you run the command.
- `kdeps upgrade` without `--self` is a different command: it updates the assets and packages that kdeps downloaded, not kdeps.
- Before an upgrade, read the [Upgrade notes](/reference/upgrade-notes): what changed for a project that already runs, and what you must do. [Before you upgrade](/reference/stability#before-you-upgrade) has the steps, and [Update kdeps](/reference/start/installation#update-kdeps) has what is different with Homebrew, Scoop and Windows. If the new version breaks your agent, `--target-version` is the way back.

To uninstall kdeps, see [Uninstall kdeps](/reference/start/installation#remove-kdeps).

## Read next

- [Quickstart](/workflow/quickstart) - make and run your first agent
- [Full text](/reference/start/installation) - Linux packages, a build from source, a proxy, no internet, Tab completion
- [Local models](/start/local-models) - llamafile (a model in one file, the default) and Ollama
