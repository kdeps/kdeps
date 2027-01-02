---
searchWords: requirements new version newer version latest version install setup set up download brew homebrew scoop windows linux macos mac upgrade update uninstall remove kdeps delete kdeps rollback roll back downgrade older version pin version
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

Each of these commands installs the newest stable release. The scripts put it into `~/.local/bin` (`%USERPROFILE%\.local\bin` on Windows) and add that folder to your `PATH`.

On macOS or Linux, use Homebrew if you have it, and the script if you do not. Homebrew asks `Do you want to proceed with the trust change?`: type `y`.

On Windows, pick the PowerShell script: it needs no other program, and `kdeps upgrade --self` updates it. Pick Scoop if you already use it. The script does not work in the Command Prompt (`cmd.exe`): open PowerShell. In Git Bash, use the script for macOS or Linux.

## Check the install

```bash
kdeps --version     # prints the version
kdeps doctor        # checks the setup: config, Python, disk, memory, port, network
```

If the terminal does not find `kdeps`, open a new one.

The first commands of kdeps ask two questions, one time each: if it may send [anonymous usage reports](/privacy#usage-reports), and if you want to [set up language models](/reference/start/installation#first-run-setup) now. Press Enter to answer no to both. You can do each of them later.

Then do the [Quickstart](/workflow/quickstart). The rest of this page is for later.

## What kdeps needs

- **Nothing else for your first agent.** PyBot, the rule-based chatbot of a new project, runs on Python. If the computer has no Python 3, kdeps downloads one for it (about 25 MB).
- **No account and no API key.** A cloud model needs the key of its provider.
- **Disk space for a model**, if you use a local language model. The smallest one is 1.1 GB. `kdeps model NAME` tells you if the disk and the memory are sufficient.
- **`python3`**, only for some ready-made steps, such as `feed_read` and `write_file`. On Windows: `winget install Python.Python.3.12`. On a Mac: `xcode-select --install`. With that command, [local models on a Mac with an Apple chip](/reference/start/installation#local-llms-no-install-needed) also use the graphics chip; if you have Homebrew, you have it already. A step that runs a Python script of yours needs [uv](/workflow/resources/python#install-uv), not `python3`: uv brings its own Python.

## Update or uninstall kdeps {#update-or-remove}

```bash
kdeps upgrade --self                           # the newest stable release
kdeps upgrade --self --target-version 3.50.0   # one version, also an older one
```

With Homebrew or Scoop, `kdeps upgrade --self` prints the command to run. If it says `unknown flag: --self`, run the install command of this page again. With Scoop, run `scoop update` before the printed command: without it, Scoop can say that your old version is the latest.

Then run `kdeps upgrade`, which gets the newest tools and templates. `kdeps upgrade --check` lists the installed agents that have a newer version, and `kdeps upgrade NAME` updates one.

Your projects, settings and downloaded models stay as they are. An installed agent keeps the files that you added. If you changed a file that the new version also changes, your copy stays as `<file>.bak`.

Before you update an agent that people use, read the [Upgrade notes](/reference/upgrade-notes). If the new version breaks it, `--target-version` is the way back. [Update kdeps](/reference/start/installation#update-kdeps) has the details for Homebrew, Scoop, Windows and old versions.

To uninstall kdeps, see [Uninstall kdeps](/reference/start/installation#remove-kdeps).

## Read next

- [Quickstart](/workflow/quickstart) - make and run your first agent
- [Full text](/reference/start/installation) - Linux packages, a build from source, a proxy, no internet, Tab completion
- [Local models](/start/local-models) - llamafile (a model in one file, the default) and Ollama
