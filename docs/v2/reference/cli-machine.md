---
title: Machine commands
description: The kdeps commands for this computer - settings, secrets, usage, disk space, backup, doctor, upgrades, assets, local models and the knowledge vault.
searchWords: config secret doctor upgrade clean backup forget completion llamafile knowledge usage
---

# Machine commands

Commands for this computer and your kdeps install: settings, secrets, disk space, upgrades and checks. The commands for work on a project (`run`, `validate`, `test`, `new`, `add`) are on [Dev commands](/reference/cli-dev).

## Find it on this page

| You want to | Command |
|---|---|
| See or change a setting of kdeps | [`kdeps config`](#kdeps-config) |
| Print the API token for a `curl` command | [`kdeps config --token`](#kdeps-config) |
| Let an agent use an Outlook mailbox | [`kdeps secret sign-in ADDRESS`](#kdeps-secret) |
| Store an API key | [`kdeps secret set NAME`](#kdeps-secret) |
| See the tokens and the cost of the model calls | [`kdeps usage`](#kdeps-usage) |
| See or change if kdeps sends usage reports | [`kdeps telemetry`](#kdeps-telemetry) |
| Check this computer when a run does not start | [`kdeps doctor`](#kdeps-doctor) |
| Free disk space | [`kdeps clean`](#kdeps-clean) |
| Move kdeps to another computer | [`kdeps backup`](#kdeps-backup) |
| Delete what kdeps keeps about a person | [`kdeps forget`](#kdeps-forget) |
| Get a newer kdeps | [`kdeps upgrade --self`](#kdeps-upgrade) |
| Update prompts, tools and templates | [`kdeps upgrade`](#assets-kdeps-install-update-upgrade-uninstall-list-profile) |
| Write and search notes for a chat | [`kdeps knowledge`](#kdeps-knowledge) |
| Make Tab complete the commands | [`kdeps completion bash`](#kdeps-completion) |
| List every command | [`kdeps commands`](#kdeps-commands) |

## `kdeps config`

Print the kdeps setup: version and platform, the config file, the LLM backend and models, the asset, model and registry folders, the asset profile, and each registry with its download time. Below them is each setting that has a value, and where the value is from.

```bash
kdeps config          # print the setup
kdeps config --edit   # open ~/.kdeps/config.yaml in your editor (created when missing)
kdeps config --agent shop                                    # the settings of one agent
kdeps config --set resource_defaults.http.timeout=20s        # change a setting, keep the comments
kdeps config --agent shop --set defaults.permission_mode=ask # change it for one agent only
kdeps config --set resource_defaults.http.timeout=           # take a setting away
kdeps config --token  # print the apiServer auth token only (KDEPS_API_AUTH_TOKEN, else api_auth_token)
kdeps config --add-client billing-app   # make an API token for one client, save it and print it
```

```text
kdeps:      3.5.0 (commit 1a2b3c4) darwin/arm64
Config:     /Users/me/.kdeps/config.yaml
Backend:    ollama
Models:     llama3.2
Assets:     /Users/me/.kdeps/assets
Profile:    agent
Models dir: /Users/me/.kdeps/models
Registries: /Users/me/.kdeps/registries
  kdeps/registry               downloaded 2026-11-23T10:00:00Z
  acme/tools                   not downloaded yet
Settings:
  llm.models                      llama3.2  config.yaml
  llm.backend                     ollama    config.yaml
  llm.openai_api_key              (set)     OPENAI_API_KEY
  resource_defaults.http.timeout  20s       config.yaml
```

The last column is the source: a variable of the environment, the profile of the agent (`agents.shop`), or `config.yaml`. This is also the order of priority. A setting that is not in the list has the default of kdeps. A secret shows as `(set)`. A `.env` in a project folder also sets variables, but only for the commands that run that project.

`--set` checks the name and the value first, and writes nothing when one of them is wrong. You can use it more than one time in a command. It does not take a secret, because a value on the command line stays in the shell history: the error names the command that stores it. `--set llm.models=a,b` sets the list of models, and `--set llm.prices.MODEL.input=0.25` a [price](/workflow/usage#prices). For connections, accounts and entries with routing data, use `kdeps config --edit`.

`--add-client NAME` gives one client its own API token: see [A token for each client](/reference/security#a-token-for-each-client).

`--edit` takes an editor with arguments, for example `KDEPS_EDITOR="code --wait"`. When you close the editor, kdeps checks the file and prints what is wrong in it. `--token --agent shop` prints the `api_auth_token` of that profile.

---

## `kdeps usage`

Show the tokens and the cost of the model calls of your agents on this computer.

```bash
kdeps usage                                  # the last 30 days, by agent and model
kdeps usage --since today --by step          # what each step took today
kdeps usage --since month --by day --agent shop
kdeps usage --by client --format csv         # table (default), json or csv
kdeps usage --json                           # as --format json (after 3.50.0)
```

See [Usage and cost](/workflow/usage#over-time).

## `kdeps clean`

Show what kdeps keeps on this computer and its size. With a name, remove it.

```bash
kdeps clean                                  # what is there; removes nothing
kdeps clean models --dry-run                 # each model and its size
kdeps clean models/NAME                      # one item
kdeps clean chats --older-than 30d           # only what did not change for 30 days
kdeps clean --all                            # everything that kdeps can get again
```

| Flag | Description |
|---|---|
| `--all` | Remove each kind that comes back when kdeps needs it |
| `--dry-run` | List the items and remove nothing |
| `--older-than` | Only items that did not change for this time: `30d`, `12h` |
| `--yes` | Do not ask before removing what does not come back. A script needs it |

The names, and what is behind them: [Your data on disk](/workflow/data-on-disk).

## `kdeps forget`

Find what kdeps keeps about a person on this computer, and delete it.

```bash
kdeps forget ann@example.com --dry-run       # list it; deletes nothing
kdeps forget ann@example.com "Ann Smith"     # what has one of the texts; asks first
```

| Flag | Description |
|---|---|
| `--dry-run` | List what has the text and delete nothing |
| `--yes` | Do not ask before the delete. A script needs it |

Where it looks, and what it leaves alone: [Personal data](/workflow/personal-data#delete-what-is-kept-about-one-person).

## `kdeps backup`

Write what kdeps cannot get again to one file: settings, secrets, installed agents with their data, components, notes, conversations and usage. `kdeps restore` puts it back.

```bash
kdeps backup                                 # kdeps-backup-DATE.tar.gz in this folder
kdeps backup /media/usb                      # the same, in another folder
kdeps backup --encrypt                       # with the vault password
kdeps restore FILE --dry-run                 # list the files that would change
kdeps restore FILE
```

What is in it, and how to move to another computer: [Your data on disk](/workflow/data-on-disk#back-up).

## `kdeps secret`

Keep API keys and passwords in an encrypted vault (age, scrypt password). Details: [Secrets reference](/reference/workflow/secrets).

```bash
kdeps secret set NAME        # value from a hidden prompt, or from stdin
kdeps secret list            # names only: the vault, secrets: in config.yaml, and the lookup order
kdeps secret remove NAME
kdeps secret edit            # decrypt into your editor, encrypt again on exit
kdeps secret sign-in me@outlook.com   # sign in to an Outlook or Microsoft 365 mailbox
```

(`remove` is new after 3.50.0. In 3.50.0 and older, it is `rm`.)

`kdeps secret set NAME VALUE` fails: a value on the command line stays in the shell history. The error shows the two forms to use: the prompt, or `printf %s "$VALUE" | kdeps secret set NAME`.

| Flag | Description |
|---|---|
| `--global` | Use `~/.kdeps/secrets.age`. Without it, the vault is `./secrets.age` when the folder holds `workflow.yaml` or `agency.yaml`. |
| `--client-id ID` | `sign-in`: the app registration at Microsoft. [Register the app](/workflow/outlook-mail#register-the-app) says how to make it |
| `--tenant DOMAIN` | `sign-in`: the company whose accounts sign in |
| `--device` | `sign-in`: show a code to type in the browser of another computer or phone |
| `--app` | `sign-in`: sign in as the app, with a client secret. Needs `--tenant` |

## `kdeps commands`

List the names of the commands by task, two lines for each task, so that the list fits a screen. With a word, list the commands that have the word in their name, their summary or their task, each with its summary. It also lists the flags that have the word in their name, such as `kdeps run --share`. If no command has the word, it looks in the descriptions of the flags too. `--verbose` lists every command with its summary.

```bash
kdeps commands             # the names, by task
kdeps commands backup      # the commands for a word, with what each does
kdeps commands --verbose   # every command with what it does
```

`kdeps`, `kdeps help` and `kdeps --help` print the short help: the five commands to start with, and where to find the others. `kdeps help COMMAND` and `kdeps COMMAND -h` print the short help of one command: what it does, a few examples and the flags that you need most. `kdeps COMMAND --help` prints every flag and example.

---

## `kdeps completion`

Print the script that makes the Tab key complete kdeps commands in your shell: `bash`, `zsh`, `fish` or `powershell`. [Installation](/reference/start/installation#tab-completion) has the line for each shell.

```bash
eval "$(kdeps completion bash)"   # this terminal only
kdeps completion bash --help      # how to load it in every new terminal
```

The bash script works without the `bash-completion` package: without it, a file name with a space in it is not completed. In fish, Tab offers only folders and project files where a command takes them, as in bash and zsh.

`--no-descriptions` gives a script that shows the names only, with no summary next to each name.

Tab completes the names that a command takes:

| Command | Tab offers |
|---|---|
| `kdeps add` | `chat`, `connector`, the components of the project, the installed ones, and the ones that kdeps downloads on their first use (from the list that kdeps last downloaded) |
| `kdeps model` | Model names; the sizes of a local model (`qwen3:4b`) after you type its name |
| `kdeps explain` | The keys of a workflow file, one part of the path at a time: `ch` gives `chat`, and `chat.` gives `chat.loop`, `chat.model` and the other keys below it. Also the components and their inputs |
| `kdeps explain functions` | The functions of expressions, each with what it gives |
| `kdeps eval` | A function for a name that you started: `upp` gives `upper(`, and `'1 + upp` gives `'1 + upper(` |
| `kdeps info`, `kdeps uninstall`, `kdeps upgrade` | Installed components, agents and assets. `kdeps info` also takes a component of kdeps by its name alone, such as `http_request` |
| `kdeps install`, `kdeps store buy`, `kdeps edit --formula` (after 3.50.0) | The packages of the registries that are on this computer (`kdeps upgrade --check` downloads the lists), and for `kdeps install` the assets, such as `tools/calculator`. Tab does not ask the registry: use `kdeps search` |
| `kdeps store trust` | The installed packages that you bought |
| `kdeps run` | The installed agents (`kdeps run shop`), with the folders and the project files of this folder. After `./` or another path, files only |
| `kdeps test`, `kdeps validate`, `kdeps export ...` | Folders and the files of a project: `.yaml`, `.kdeps`, `.kagency` |
| `kdeps approve`, `kdeps reject` | The runs that wait for a person |
| `kdeps compare` | Model names, as `kdeps model`. `--step` takes a chat step |
| `kdeps replay` | The kept requests of the project. `--from` and `--only` take a step |
| `kdeps feedback` | The rated answers of the project |
| `kdeps chats` | The conversations of the project (in a release after 3.50.0) |
| `kdeps later cancel`, `kdeps later run` | The jobs that wait for their time |
| `kdeps secret remove` | Secrets in the vault, when `KDEPS_VAULT_PASSWORD` or `KDEPS_VAULT_PASSWORD_FILE` is set |
| `kdeps instrument show`, `kdeps instrument remove` | Recorded sessions |
| `--template`, `--format`, `--gpu`, `--engine`, `--backend`, `--for`, `--type` | The values of the flag |
| `kdeps run --listener`, `kdeps run --tick` | The listeners of the project in the folder, or of the project that the line names |
| `kdeps run --skill`, `kdeps run --prompt` | The skills and the prompt templates on this computer and in the folder |
| `kdeps config --set` | The names of the settings, each with `=` after it |
| `--dir`, `--vault` | Folders |

Where a command takes a file, Tab completes files. Where it takes nothing, or a value of your own such as a port or a text to search for, Tab offers nothing: the files of the folder are not what the command wants. Tab does not ask a question and does not download anything.

## `kdeps telemetry`

This command is new in kdeps 3.48.0.

Show or change whether kdeps sends anonymous usage reports to kdeps.io. The reports are off until you turn them on.

```bash
kdeps telemetry       # the state, the reason for it, and an example of a report
kdeps telemetry on    # send the reports
kdeps telemetry off   # send none, and delete the install number
```

The first time that you run `kdeps new` or `kdeps run` in a terminal, kdeps asks one time if it can send the reports. The answer `n`, or only Enter, keeps them off. kdeps keeps the answer in `~/.kdeps/telemetry.json` and does not ask again.

kdeps does not ask and sends nothing in these cases:

- There is no terminal: a script, a pipe, a container or a service.
- The `CI` variable is set. On a CI server, only `KDEPS_TELEMETRY=on` sends reports.
- `DO_NOT_TRACK=1`, `KDEPS_TELEMETRY=off` or `KDEPS_OFFLINE_MODE=true` is set.
- The program is one that `kdeps build --to binary` made. The users of your agent get no question and send no report.

A report goes out when a command ends. kdeps waits for the answer for 1.5 seconds at most, and a report that does not arrive is lost: it never makes a command fail. [Privacy policy](/privacy#usage-reports) lists each field of a report.

These reports are not the OpenTelemetry traces. The traces go to the endpoint that you set in `OTEL_EXPORTER_OTLP_ENDPOINT`, and never to kdeps.io.

## `kdeps doctor`

Run system health checks to diagnose common configuration and environment issues.

```bash
kdeps doctor [PROJECT] [flags]
```

**Checks:**

| Check | Description |
|---|---|
| Config file | Existence of `~/.kdeps/config.yaml` |
| Config validation | Each mistake in `config.yaml`: unknown keys at any depth (also in `agents.<name>`), and values that kdeps does not accept |
| LLM backend | Models dir and cached llamafiles (file backend) or TCP connectivity (ollama) |
| Python | `python3` availability in PATH |
| Backend/API key | Cloud backend configured without its API key |
| Agents | Installed agent count |
| Env vars | Critical environment variables set |
| Disk | Free space where kdeps keeps models (`~/.kdeps/models`), 2048 MB or more |
| RAM | Total RAM, 4096 MB or more for a local language model |
| Port | The default port 16395 is free |
| PyBot | PyBot is downloaded or not yet, and has a Python 3: one on PATH, or one that kdeps downloads for it. Fails only when it can get none, for example in offline mode |
| Network | kdeps can reach `codeload.github.com:443`. Skipped when `KDEPS_OFFLINE_MODE` is `true`. With `KDEPS_REGISTRY_MIRROR`, kdeps can read the mirror |
| Model downloads | kdeps can reach `huggingface.co:443`, the host that local language models download from. Not there when `KDEPS_OFFLINE_MODE` is `true` or `KDEPS_REGISTRY_MIRROR` is set |
| Version | There is no newer release of kdeps. Not there when `KDEPS_OFFLINE_MODE` is `true`, when `KDEPS_REGISTRY_MIRROR` is set, or when GitHub gives no answer. |
| Knowledge vault | The [knowledge vault](/workflow/agent-loop/knowledge) folder, when there is one |
| Tool policy | The tool policy in use: the built-in one, or your file |
| Variables | Only with a workflow: each variable that the steps read is set |
| MCP server | Only with a workflow: kdeps connects to the server and finds each tool that the workflow calls |

Exits with code 1 when any check has FAIL status.

`kdeps doctor` prints the checks that need your attention and how many passed. `--verbose` lists those too. A check that does not pass prints one command that fixes it:

```text
  [WARN] Disk: 1.2 GB free at ~/.kdeps/models, want 2048 MB or more
         fix: kdeps clean
  [WARN] Port: 16395 is in use: kdeps run cannot serve on it
         fix: kdeps run --port 16396

Run each fix line above, then run kdeps doctor again.
```

A network can let `codeload.github.com` through and refuse `huggingface.co`. PyBot and cloud models then work, and a local language model does not download. `kdeps doctor` says so with the `Model downloads` check:

```text
  [WARN] Model downloads: cannot reach huggingface.co:443. A local language model (kdeps model NAME) cannot download. PyBot and cloud models do not need this host
         fix: The proxy proxy.example.com:8080 does not allow this address. Ask your IT department to allow it (https://kdeps.com/workflow/company-network)
  15 checks passed (kdeps doctor --verbose lists them)

Overall: kdeps works, with 1 warning (the [WARN] lines above)
Run each fix line above, then run kdeps doctor again.
```

The last line counts what is above it: `Overall: healthy` when every check passed, `Overall: kdeps works, with 1 warning` when a check warns, and `Overall: 1 problem to fix` when a check failed. Only a failed check makes the exit code 1.

On Windows, a fix command is for PowerShell (for example
`$env:OPENROUTER_API_KEY = "<your key>"`). The disk, RAM, port and network
limits are in `cmd/doctor_checks.yaml`. kdeps reads them from its own binary,
so `kdeps doctor` loads no asset and downloads nothing.

With [approval email](/reference/workflow/resources#ask-by-email) set up,
`kdeps doctor` also checks the SMTP server: it connects, starts TLS, logs in
and quits, and sends no mail.

When `kdeps run` cannot start a model or a backend, it ends with the line
`To check this computer and get a fix command for each problem, run: kdeps doctor`.

### Check the MCP servers of a workflow

Give a workflow, its folder, a `.kdeps` package or an agency. kdeps then also
checks each [MCP server](/reference/workflow/tools#external-mcp-tools) that a chat tool
names:

```bash
kdeps doctor .
kdeps doctor workflow.yaml
kdeps doctor . --env-file .env.staging   # variables from another file
```

For each server, kdeps lists the tools with the `mcp_call` kdeps API tool, the
same tool that `kdeps run` uses. It also names each variable that a step reads and that
is not set. kdeps starts a `server:` command for the check
and stops it after. Each server gets one line:

```text
  [PASS] MCP server npx -y @modelcontextprotocol/server-filesystem /tmp: connected, has read_file, list_directory (14 tool(s) in all)
  [FAIL] MCP server https://mcp.example.com/mcp: cannot connect: mcp_call: https://mcp.example.com/mcp answered 401: ...
  [FAIL] MCP server uvx my-server: connected, but it has no tool search (it has: fetch, read)
```

A server that does not start or does not answer, and a tool name that the
server does not have, are FAIL. An [A2A agent](/reference/workflow/tools#external-a2a-skills)
of a chat tool gets the same check of its skills. For an agency, each line starts with the
agent name. A workflow with no MCP tool gives one PASS line. The check needs
`python3`, as `kdeps run` does for MCP tools.

kdeps evaluates `env()` and `secret()` in the `mcp:` values before the check,
as the chat step does. The line shows the values as written, so a token does
not show. A value that needs a request, such as `input()` or `get()`, cannot
be evaluated without one: that server is WARN, "not checked".

---

## `kdeps upgrade --self` {#kdeps-upgrade}

Check for a newer kdeps release and, for a standalone install, download, verify and install it. `--nightly` checks the nightly channel. `--target-version <v>` installs that exact version, also an older one.

```bash
kdeps upgrade --self
```

What happens next depends on how you installed kdeps:

| Installed with | `kdeps upgrade --self` |
|---|---|
| `install.sh`, `install.ps1` or a downloaded archive | asks, then replaces the binary |
| Homebrew, Scoop, winget or `go install` | prints the command of that tool |
| A `.deb`, `.rpm`, `.apk` or Arch package | prints the commands that download and install the new package |

With no terminal, it installs nothing. To install without a question, set `KDEPS_YES=1`:

```bash
KDEPS_YES=1 kdeps upgrade --self
```

A nightly build has the code after the stable release whose number it has: `v3.40.0-nightly202612250200` is newer than `v3.40.0`. kdeps does not offer an older build as an update. See [Nightly builds](/reference/start/installation#nightly-builds).

On Windows, a program that runs cannot be removed. kdeps gives the old program a hidden name next to the new one (`.kdeps.exe.old`, then `.kdeps.exe.old.1` when the one before still runs), and removes it at a later start. So an update works while an agent runs, and the agent keeps its version until you start it again. Releases up to 3.48.0 fail at the second update in that time, with `Access is denied`.

`kdeps upgrade --self` changes the binary only. To update the prompts, tools and templates, run [`kdeps upgrade`](#assets-kdeps-install-update-upgrade-uninstall-list-profile).

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--self` | Upgrade the kdeps program, not the packages and the assets | `false` |
| `--check` | Only say what is newer, and install nothing. It also works without `--self` | `false` |
| `--nightly` | Check the nightly channel instead of the latest stable release | `false` |
| `--target-version` | Install this exact version instead of the latest, skipping the update check - can be older than the running build (a downgrade); takes priority over `--nightly` | `""` |

```bash
kdeps upgrade --self --nightly
kdeps upgrade --self --target-version 3.47.0
```

---

## Assets: `kdeps install`, `upgrade`, `uninstall`, `list`, `profile` {#assets-kdeps-install-update-upgrade-uninstall-list-profile}

`kdeps install`, `kdeps upgrade`, and `kdeps uninstall` manage registry packages and the versioned assets of kdeps. The assets are harness, events, actions, presets, tool definitions, LLM server recipes, model registries, templates, schemas, and components. An argument that names an asset set (`tools`) or item (`tools/bash_exec`) is an asset. All other arguments are packages.

```bash
kdeps upgrade --check                 # newest registries; list what is newer, install nothing
kdeps upgrade                         # the chosen profile and every asset installed since; lists the agents that have a newer version
kdeps upgrade harness                 # every item in one set
kdeps install harness/safety          # one item at its newest version (unpins it), with what it requires
kdeps install harness/safety@1.0.0    # exactly that version, pinned (older = downgrade)
kdeps uninstall presets/frugal            # remove one item (restore with: kdeps install presets/frugal)
kdeps list --assets                   # one line for each shelf: how many assets, their ~context tokens, how many are pinned or removed
kdeps list --assets --verbose         # every item, its version, state, shelf and ~context tokens
kdeps list rag                        # one shelf (model, context, harness, tools, memory, rag, agent, guardrails, evals, components, templates, schemas, defaults, listeners, deploy)
kdeps install --profile agent         # install a profile: minimum, workflows, agent, deploy, full (or sets and items: docker,tools/bash_exec)
kdeps install --profile list          # choose the profile again, or tick sets and single items yourself (custom); needs a terminal
```

| Command | Assets |
|---|---|
| `kdeps install <ref>...` | Install sets or items (`@version` pins), and what they require; `--group` installs one group of an [asset pack](/reference/registry/formula-spec#asset-pack); each line shows the item's estimated LLM context tokens, and the total is printed last |
| `kdeps upgrade --check` | Download every registry again and list the installed packages and assets that have a newer version; installs nothing. Parts of kdeps that are not on this computer yet are one line; `--verbose` names them |
| `kdeps upgrade [ref]...` | No args: every installed asset and the profile; a package: the version its formula names. See [Upgrading a package](/reference/registry/cli#upgrading-a-package) |
| `kdeps uninstall <ref>...` | Remove items (comma-separated or several args); required items cannot be removed |
| `kdeps list --assets` | One line for each shelf: how many assets it holds, their estimated LLM context tokens, and how many are pinned or removed. The installed total is the last number |
| `kdeps list <shelf>` | The assets on one shelf, each with its version, state (`source`, `downloaded`, `pinned`, `removed`) and estimated LLM context tokens. Item ids stay `set/name` |
| `kdeps list --assets --verbose` | Every asset of every shelf, in the same form |
| `kdeps install --profile NAME` | Install a profile (`minimum`, `workflows`, `agent`, `deploy`, `full`, `custom`, or a comma-separated list of sets and `set/name` items) and record it as what `upgrade` keeps current; `list` opens the picker. The `custom` checklist lists the [paid asset packs](/reference/registry/cli#paid-packages) too |

[Installation](/start/installation) lists the profiles and what each profile installs.

## Local model list {#kdeps-llamafile}

The list of the local models that kdeps knows by name. Covers llamafile, GGUF (llama.cpp), and Ollama models. Aliases like `llama3.2:1b` resolve to cached model files in `~/.kdeps/models/`. kdeps downloads models on first use with aria2c (fast parallel downloads), or without it when aria2c is not installed. Ctrl+C cancels a download immediately.

When the connection breaks, kdeps waits a moment and continues the download from the point where it stopped. It does the same when a connection stays open and brings no data for one minute. You do not need aria2c for this. After five tries with no new data, kdeps stops and keeps the part that it has.

The next attempt also continues from there: after Ctrl+C, after a download that stopped, or after a restart of the computer. The part is in the models folder, with the end `.part`. kdeps never uses it as a model. `kdeps clean models` removes it.

kdeps continues a file only when the server has the same version of it. When the file on the server changed, or when the server cannot send a part of a file, the download starts from the beginning. kdeps compares each complete file with the sha256 in the model list, when the list has one.

A download that stops fails the chat step with the cause, for example `model llama3.2: the download stopped: the connection closed before the whole file arrived`. `kdeps run` prints the same cause at startup. The next chat request continues the download.

```bash
kdeps model --list         # one row for each model (LF + GGUF) with size, quant and source
kdeps model --list gemma2  # each size of the models with gemma2 in the name
kdeps model --list --verbose   # every name
kdeps upgrade models       # refresh the registries (llamafile + GGUF) from kdeps.io
```

The TYPE column is LF (llamafile) or GGUF. The registries are the `models/llamafile` and `models/gguf` assets. A job collects them each night from HuggingFace and publishes them as new versions. Install them with `kdeps upgrade models`. Models that you register yourself (HuggingFace search or a custom URL) are in `~/.kdeps/llamafile_versions.yaml` and `~/.kdeps/gguf_versions.yaml`. kdeps adds them on top. kdeps compares each download with the `sha256` of its catalog entry, and records it in `~/.kdeps/models/downloads.jsonl`. See [Download check](/reference/start/local-models#download-check).

kdeps finds Ollama models in the local `ollama list` output.

The free text models of OpenRouter are a separate registry, `models/openrouter`. `tools/openrouter-harvester/harvest.py` (`make harvest-openrouter`) collects them each day from the public models API. Install them with `kdeps upgrade models/openrouter`.

---

## `kdeps knowledge`

Manages the [knowledge vault](/workflow/agent-loop/knowledge): markdown notes that a workflow `chat` recalls on each call, with no full read. On by default in `~/.kdeps/notes`, as soon as `init` or `add` makes that folder. The structural graph refreshes before a chat call's recall, on a vault search with `graphBoost`, and on skill linking. `kdeps knowledge build` runs that build by hand. `--extract` adds the model step and is off unless set.

```bash
kdeps knowledge init [folder]       # make the folder for the notes (default ~/.kdeps/notes)
kdeps knowledge add "Refunds" "The refund window is 45 days."   # write a note; without the text argument it reads stdin
kdeps knowledge move                # list the projects whose folder is gone
kdeps knowledge move shop ~/work/shop   # give a project its new folder; without a folder, the current one
kdeps knowledge build               # graph under ~/.kdeps/knowledge/<vault-id>; changed notes only
kdeps knowledge build --extract     # the subagent model reads changed notes first: inferred edges with confidence
kdeps knowledge build --export      # also copy GRAPH_REPORT.md and graph.html into the vault
kdeps knowledge check               # facts in two places, and links to no note
kdeps knowledge recall "why monthly billing"   # what recall would give a chat, with the relation chain
kdeps knowledge explain "billing"   # matching edges, with the file and line each one came from
kdeps knowledge report              # print GRAPH_REPORT.md (deterministic communities)
```

kdeps writes the graph, `GRAPH_REPORT.md`, and `graph.html` under `~/.kdeps/knowledge/<vault-id>/`. `<vault-id>` is a hash of the vault path.

| Flag | Description | Default |
|---|---|---|
| `--vault` | Vault folder | `knowledge.vault` in `~/.kdeps/config.yaml`, else `~/.kdeps/notes`. A relative folder is below the current folder |
| `--project` (add) | Put the note in this project's `notes/` | `shared/` |
| `--summary` (add) | The line that recall shows | the first line of the text |
| `--tag` (add) | A tag; repeat the flag for more | |
| `--extract` (build) | Have the subagent model read changed notes first | `false` |
| `--export` (build) | Copy the report and the explorer page into the vault | `false` |
| `--model` (build) | Model for `--extract` | `llm.subagent` when it names a model, else `knowledge.extract.model`, else the current model |
| `--limit` (build) | Most notes `--extract` reads | `0` (all changed) |

`build` also moves each project whose card has `status: archived` to `archive/`.

`check` exits non-zero when it reports anything. It reports structural duplicates. It does not decide that two different wordings are the same fact.

---

## See also

- [Dev commands](/reference/cli-dev) - run, validate, test, new, add
- [CLI reference](/reference/cli) - every command in one table, and the environment variables
- [Troubleshooting](/reference/troubleshooting)
