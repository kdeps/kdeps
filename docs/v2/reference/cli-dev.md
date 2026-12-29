# Dev commands

Commands for local development: run, validate, scaffold, configure, and diagnose.

## Find it on this page

| You want to | Command |
|---|---|
| Start a new project | [`kdeps new my-agent`](#kdeps-new) |
| Add a step to a project | [`kdeps add python`](#kdeps-add) |
| Change the model of a project | [`kdeps model llama3.2`](#kdeps-model) |
| Find mistakes before a run | [`kdeps validate`](#kdeps-validate) |
| Run the project and reload on each save | [`kdeps run --dev`](#kdeps-run) |
| See what a run does, and start nothing | [`kdeps run --plan`](#plan-a-run) |
| Run the test cases of the project | [`kdeps test`](#kdeps-test) |
| See or change a setting of kdeps | [`kdeps config`](#kdeps-config) |
| Print the API token for a `curl` command | [`kdeps config --token`](#kdeps-config) |
| Store an API key | [`kdeps secret set NAME`](#kdeps-secret) |
| See the tokens and the cost of the model calls | [`kdeps usage`](#kdeps-usage) |
| Check this computer when a run does not start | [`kdeps doctor`](#kdeps-doctor) |
| Record a run for a model to debug | [`kdeps run --instrument=NAME`](#kdeps-instrument) |
| Answer a step that waits for a person | [`kdeps approve`](#kdeps-approve) |
| Free disk space | [`kdeps clean`](#kdeps-clean) |
| Move kdeps to another computer | [`kdeps backup`](#kdeps-backup) |
| Delete what kdeps keeps about a person | [`kdeps forget`](#kdeps-forget) |
| Get a newer kdeps | [`kdeps --upgrade`](#kdeps-upgrade) |
| Update prompts, tools and templates | [`kdeps upgrade`](#assets-kdeps-install-update-upgrade-uninstall-list-profile) |
| Write and search notes for a chat | [`kdeps knowledge`](#kdeps-knowledge) |
| Make Tab complete the commands | [`kdeps completion bash`](#kdeps-completion) |
| List every command | [`kdeps commands`](#kdeps-commands) |

## `kdeps run`

Run a workflow locally (default execution mode).

```bash
kdeps run [workflow.yaml | directory | package.kdeps] [flags]
```

**Arguments:**
- `workflow.yaml` - Path to a workflow file
- `directory` - Path to a directory containing `workflow.yaml`
- `package.kdeps` - Path to packaged workflow file

With no path, `kdeps run`, `kdeps validate` and `kdeps test` use the current folder.

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--dev` | Reload on each save. A save that `kdeps validate` rejects is not served: kdeps run prints `Reload failed:` with the file and the error (a mistyped key gets a did-you-mean), the last good workflow keeps answering, and each answer carries the error in a `Kdeps-Reload-Error` header until a save loads again. A failed request answers with its cause, not only `Internal server error`. Without `--dev`, find the `requestID` of the response in the run log to see the cause. | `false` |
| `--port` | The port of the API server, in place of the port in `workflow.yaml`. With no API server, the web server takes it. A web server on the same port moves with it. A port in use gives the next free port, as for the port in `workflow.yaml`. `KDEPS_BIND_PORT`, when set, takes priority. `kdeps exec` has the same flag. | The port in `workflow.yaml` |
| `--debug` | Enable debug logging | `false` |
| `--interactive` | Open an [interactive prompt](/reference/workflow/input-sources#interactive-source) alongside the running workflow | `false` |
| `--file` | File path to process (file input source only). Takes priority over stdin, `KDEPS_FILE_PATH`, and `input.file.path` config | |
| `--events` | Emit structured NDJSON execution events to stderr (resource lifecycle, failure classification) | `false` |
| `--mcp` | Serve each POST route of `apiServer` as an MCP tool on stdin and stdout, for an MCP client that starts kdeps. Other output goes to stderr. Set one of `--mcp` and `--a2a`. | `false` |
| `--a2a` | Serve each POST route of `apiServer` as an A2A skill on stdin and stdout, for an A2A client that starts kdeps. Other output goes to stderr. It opens no port and needs no auth token. Set one of `--mcp` and `--a2a`. | `false` |
| `--memory` | Turn the [long-term memory](/workflow/agent-loop/memory) on for each chat with `loop:` that does not set `loop.memory` | `false` |
| `--tick` | Run one tick of this [schedule, poll or folder listener](/reference/workflow/input-sources#try-a-schedule) now, print the result, and stop. `--plan` shows the listener names. | |
| `--event` | Run the workflow once with this event of a [listener](/reference/workflow/input-sources#try-an-event), print the result, and stop. The value is a JSON object, or `@` and the name of a file that contains one. | |
| `--listener` | The listener that `--event` is for. You need it only when the workflow has more than one listener. | |
| `--plan` | Show what `kdeps run` does, and start nothing. See [Plan a run](#plan-a-run). | `false` |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project, such as `.env.staging`. `kdeps validate`, `kdeps test`, `kdeps model` and `kdeps doctor` have the same flag. `KDEPS_ENV_FILE` does the same. | `.env` |
| `--prompt TEXT` | Run one task from a prompt template. The first word is the name of the template, and the other words are its arguments. A name that kdeps does not find stops the run: `prompt "NAME" was not found`. | |
| `--skill TEXT` | Run one task from a [skill](/reference/agent-loop/skills). The first word is the name of the skill, and the other words are its arguments. A name that kdeps does not find stops the run: `skill "NAME" was not found`. | |

**Examples:**

```bash
export KDEPS_API_AUTH_TOKEN=dev-token      # Required when apiServer is configured
kdeps run workflow.yaml                    # Run from file
kdeps run ./my-agent/                      # Run from a directory containing workflow.yaml
kdeps run myapp.kdeps                      # Run from package
kdeps run --dev                            # Load the project again on each save
kdeps run workflow.yaml --debug            # Debug logging
kdeps run workflow.yaml --port 8080        # Serve on port 8080
kdeps run workflow.yaml --interactive      # prompt alongside server
kdeps run workflow.yaml --plan             # show the plan, start nothing
kdeps run . --env-file .env.staging        # variables from another file
kdeps run workflow.yaml --tick daily       # run the schedule listener `daily` once, now
kdeps run . --event '{"text": "hello"}'     # run once with this event of the listener
kdeps run . --event @event.json            # the event is in a file
```

When you configure `apiServer`, kdeps does not start without `KDEPS_API_AUTH_TOKEN` or `api_auth_token` in `~/.kdeps/config.yaml`. Clients must send `Authorization: Bearer <token>` on workflow routes. See [Security reference](/reference/security).

### Plan a run

`kdeps run --plan` reads and validates the workflow, shows what `kdeps run` does, and stops. It starts no server and no model, downloads nothing, and changes no project file. It does not ask for missing configuration.

```text
Plan for my-agent v1.0.0, nothing is started:
  Runs: a server on 0.0.0.0:16395 (free now)
  Models:
    llm: ministral3, a local llamafile, 3.2 GB, kdeps downloads it on the first run
      Disk: 54.0 GB free in /home/me/.kdeps/models, enough for the 3.2 GB download
      Memory: 16.9 GB of RAM, enough for a 3.2 GB model (estimate: the file plus 2.1 GB)
  Connects to:
    127.0.0.1 (llm), this computer
    api.example.com (fetch)
    kdeps cannot see or limit the connections of code: report
    No list of allowed hosts is set, so a step can connect to any host (deploy.allowedHosts)
  API token: not set. kdeps run asks for one (blank generates one), kdeps run --dev makes one, or set KDEPS_API_AUTH_TOKEN
  Configuration: complete
Next: kdeps run workflow.yaml without --plan starts it
```

- **Runs** is how the workflow takes requests. For a server, it shows the address and whether the port is free now. If the port is in use, `kdeps run` takes the next free port.
- **Listeners** shows the name and the kind of each listener. For a schedule, it shows the next tick in the time zone of the schedule. For a poll, it shows the tool and the interval.
- **Models** lists the model of each chat step. A local model gets the disk and RAM check of [`kdeps model`](#kdeps-model).
- **Connects to** lists the hosts that the steps name, with the steps that use each: where the data of a run goes. A host that [`deploy.allowedHosts`](/reference/workflow/configuration#allowed-hosts) does not allow shows `REFUSED`.
- **Configuration** lists missing connections, cloud API keys and environment variables. `kdeps run` stops on them.
- If the project has `.j2` templates of other files, such as `index.html.j2`, the plan counts them. `kdeps run` renders them first.
- `--plan` reads a workflow. For an agency, run it on the `workflow.yaml` of each agent.

A workflow with `deploy.scale.min: 0` scales to zero. `kdeps run` holds the port and starts the workflow in a worker process. The worker stops after `deploy.scale.idle` with no request, and the next request starts it again. A cold start with no model takes about 0.7s. `--dev`, `--interactive` and `--file` serve directly. See [Scale](/reference/workflow/configuration#scale).

---

## `kdeps [path]` (run a workflow)

`kdeps` with no command runs a workflow, as `kdeps run` does: the one at `path`, or `./workflow.yaml` in the current folder. With neither, it prints help.

A word that is not a file is a mistyped command. kdeps names it and suggests a close command, for example `"package" is not a kdeps command or a file. Did you mean kdeps bundle package?`. An unknown subcommand of a group, such as `kdeps llamafile nosuch`, also fails with exit 1.

A wrong argument count, a bad flag value and an unknown help topic also fail with exit 1. The message names the problem and the correct usage, for example `--port needs a whole number, not "abc"`.

```bash
kdeps                    # runs ./workflow.yaml
kdeps ./my-agent/        # runs that workflow
```

---

## `kdeps validate`

Validate workflow configuration against schema and business rules.

```bash
kdeps validate [path...] [flags]
```

A path is a `workflow.yaml`, `agency.yaml` or `component.yaml`, a project folder, a package (`.kdeps`, `.kagency`, `.komponent`), or one file of `resources/` or `evals/`. With no path, it is the current folder. For a folder that is no project itself, kdeps checks every project below it, each with its own `.env`. For one file of a project, kdeps reads the whole project and shows the mistakes of that file.

| Flag | Description |
|---|---|
| `--format text` | For a person (default) |
| `--format json` | For an editor, a coding agent or a script |
| `--format github` | For GitHub Actions: the mistakes show on the lines of a pull request |
| `--skip-env` | Check only the files: a variable, key or secret that is not set here is a warning, not a mistake |
| `--fix` | First change what the files have in the format of an older kdeps. See [Update an old project](/workflow/update-project) |
| `--dry-run` | With `--fix`: show the changes and write nothing |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project |

**What it validates:**
- YAML syntax
- Schema compliance (JSON Schema)
- Resource dependencies
- Expression syntax
- Circular dependency detection
- Business rules
- Static analysis (unreachable resources, bad expression refs, missing component inputs, chat tools that no resource runs)
- Answer quality settings of each `chat`: the names in `judgePreset`, `harness.sections` and `tools.skills`, and the pattern of each judge grader
- The `events/`, `harness/`, `actions/` and `presets/` files of the project: a file that does not parse is an error. An unknown key, or an event that kdeps does not have, is a warning
- Runtime configuration: each named connection (`sql`, `http` and others) and each cloud LLM API key that the workflow uses
- Environment variables: each `env('NAME')` with no fallback in a workflow resource, and each value that a called tool declares in its `env:` list (for example `WHATSAPP_ACCESS_TOKEN` or the vault secret `whatsapp_access_token`)

`kdeps validate` exits non-zero when one of these values is not set. Use `env('NAME', 'default')` for a value that may stay unset. It prints the variables to export, the same block that `kdeps run` prints:

```text
--- Missing runtime configuration ---
Set these environment variables or run 'kdeps env' to generate them:

# sql connection "main"
export KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION="<secret>"

Error: missing runtime configuration: sql connection "main"
```

`kdeps validate` does not test the API token. `kdeps run` makes one when it is not set.

`kdeps run` stops before it starts, with the same lines, when a tool that the workflow calls lacks its value (for example `TYPESAFE_API_KEY` for `jev_decide`), so the first request does not fail. `kdeps env` exports those variables too, and each `env('NAME')` of a step that is not set.

A check of a pull request has no keys, and needs none: `kdeps validate --skip-env` passes when the files are correct.

`kdeps env --example` prints the name of every variable that the project reads, set or not, and never a value. Commit the result, so that others who run the project know what to set:

```bash
kdeps env --example > .env.example
```

**Examples:**

```bash
kdeps validate                              # the project in the current folder
kdeps validate resources/llm.yaml           # one step, with the project around it
kdeps validate agents/a agents/b            # several projects
kdeps validate agents/                      # every project below agents/
kdeps validate my-agent-1.0.0.kdeps         # a package
kdeps validate --format json                # for a program
```

**Output:**

```text
Validating workflow: workflow.yaml

  warning: resources/response.yaml:15:13: the value "output('llm')" has no {{ }}, so the caller gets this text. ...
Error: resources/llm.yaml:20:5: chat.model.timeout: "60 seconds" is not a duration: write a number and a unit, such as 60s or 5m
```

Each mistake has its place: file, line and column. Several mistakes are listed together. The exit code is 1 when there is an error, and 0 when there are only warnings.

`--format json` prints one object. `line`, `column`, `file` and `step` are left out when kdeps does not know them:

```json
{
  "valid": false,
  "problems": [
    {
      "file": "resources/llm.yaml",
      "line": 20,
      "column": 5,
      "severity": "error",
      "step": "llm",
      "message": "chat.model.timeout: \"60 seconds\" is not a duration: write a number and a unit, such as 60s or 5m"
    }
  ]
}
```

---

## `kdeps schema`

Print the JSON Schema of a kind of file, for completion and checks in an editor. See [Editors](/reference/editors).

```bash
kdeps schema [workflow|resource|component|agency|evals] [flags]
```

| Flag | Description | Default |
|------|-------------|---------|
| `--output`, `-o` | Folder to write `KIND.json` files to: the kind you name, or all of them | |
| `--dir` | Project folder. The components in its `components/` are in the schema | `.` |

## `kdeps test`

Run the `evals:` cases from `workflow.yaml` and the [`evals/` folder](/reference/workflow/testing#put-the-cases-in-a-folder) against the router of the workflow, in the process. kdeps does not bind a port.

```bash
kdeps test [workflow.yaml | component.yaml | directory...] [flags]
```

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--fail-fast` | Stop at the first failing case | `false` |
| `--run TEXT` | Run only the cases whose name contains the text, in upper or lower case | every case |
| `--junit FILE` | Also write the results to the file as JUnit XML, for a CI server | |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project | `.env` |

**Examples:**

```bash
kdeps test ./my-agent/                   # Every case in workflow.yaml
kdeps test workflow.yaml                 # Single file
kdeps test myapp.kdeps                   # Packaged workflow
kdeps test . --fail-fast                 # Stop at the first failure
kdeps test --run login                   # The cases with "login" in the name
kdeps test --junit results.xml           # Also write a report for CI
kdeps test components/greeter            # The evals of a component
kdeps test . --verbose                   # Also show the engine log
kdeps test agency.yaml                   # The evals of each agent
```

The request path is the same one a live client gets: middleware, bearer auth, route matching, executors, and `apiResponse` formatting. If a case sends no `Authorization` or `X-API-Key` header, kdeps sends it with `KDEPS_API_AUTH_TOKEN` as a bearer token. When that variable is not set, `kdeps test` makes a random token for the run. No port is bound, so the token does not leave the process. Setup matches `kdeps run`: `.j2` rendering, schema validation and environment setup. The model starts only when an eval can reach a chat step: an eval of `/health`, or one that expects a 4xx or 5xx status, needs no model.

To test a workflow with a listener, give the eval an [`event:`](/reference/workflow/testing#test-a-listener) in place of `request:`. A workflow with no `apiServer` and no evals has nothing to test: `kdeps test` prints `nothing to test` and exits 0. A workflow with `apiServer` and no evals fails and names the `evals:` list to add. On an `agency.yaml`, `kdeps test` runs the evals of each agent and names the agents whose evals fail.

**Output:**

```text
Running 2 eval(s) for my-agent

  PASS  health (200, 0s)
  FAIL  chat: expected status 200, got 500
        status: 500
        error: resource execution failed for calc: python component: python execution failed: exit status 1, stderr: Traceback (most recent call last):
                 script: line 3, in <module>
               KeyError: 'items'

1 passed, 1 failed
```

Exits `0` when every case passes and `1` when any case fails or the workflow defines no `evals:`. A failing case prints each check that failed and its status, then the error of an error response (each line indented under it), or else the first 400 bytes of the response.

See [Test a workflow](/workflow/testing) for the `evals:` format and assertion reference.

---

## `kdeps new`

Create a new workflow, agency or component.

```bash
kdeps new [name] [flags]
```

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--template, -t` | Template to use | `api-service` |
| `--force` | Overwrite existing directory | `false` |

**Available templates:** `api-service`, `sql-agent` (an API that stores users in its own [database](/workflow/databases), with evals), `agency`, `telegram-bot` (the `telegram_updates` listener: messages answered by an LLM that remembers each chat, sent back with the `telegram_post` connector, and evals that need no token), `whatsapp-bot` (the `whatsapp_webhook` listener: verification handshake, signed messages answered by an LLM and sent back with the `whatsapp_post` connector), `assistant` (a coding assistant: an `interactive` prompt and a `chat` with `loop:` over the file and shell tools), `component` (a `component.yaml` with one input and one `chat` on PyBot; inside a workflow directory it goes under `components/<name>/`)

**Examples:**

```bash
kdeps new my-agent                           # Uses api-service template
kdeps new my-agent --template sql-agent      # SQL agent template
kdeps new my-bot --template telegram-bot     # Telegram bot (telegram_updates listener + telegram_post)
kdeps new my-bot --template whatsapp-bot     # WhatsApp bot (whatsapp_webhook listener + whatsapp_post)
kdeps new my-helper --template assistant     # coding assistant; then cd my-helper && kdeps
kdeps new my-agency --template agency        # agency: an entry agent (POST /api/v1/chat) that asks a helper agent
kdeps new my-tool --template component       # component; in a workflow: components/my-tool/
kdeps new my-agent --force                   # Overwrite existing
```

The first line of each YAML file names its schema, for completion and checks in an [editor](/reference/editors).

**Generated structure:**
```
my-agent/
├── workflow.yaml
├── resources/
│   ├── llm.yaml
│   └── response.yaml
├── public/
│   └── index.html
├── README.md
├── AGENTS.md
├── .env.example
└── .gitignore
```

`.env.example` lists the variables that the template reads. Copy it to `.env` and put your values in it. `.gitignore` keeps `.env`, the databases of the project and the output of `kdeps bundle` out of git.

`public/index.html` is a web page on the port of the API (`webServer` in `workflow.yaml`). It asks for the API token once and keeps it in the browser: the file has no token, and the API route needs one as before. In a terminal, `kdeps run --dev` also prints a [sign-in link](/reference/security#sign-in-link-of-a-page), so you do not have to enter the token. The page shows the Markdown of an answer: headings, lists, tables, code and links. It makes each element itself, so an answer cannot add a script or a picture of its own (more in [Markdown and web pages](/workflow/markdown-html#show-the-answer-in-the-web-page-of-your-project)). If you do not want a page, delete the `webServer` block and the folder.

Every new project has an `AGENTS.md` for coding agents (Claude Code, Cursor, Codex, and others read it on their own). It tells them to use the [kdeps skill](/reference/ai-assisted-authoring) when it is installed, and lists the rules to follow without it. An `AGENTS.md` the template already has is kept.

---

## `kdeps add`

Add a step to a project. Run it in the project folder.

```bash
kdeps add http_request fetch     # call an HTTP API
kdeps add web_search search      # search the web (DuckDuckGo, no key)
kdeps add python transform       # run a Python script
kdeps add chat summarize         # another model step
kdeps add ../mycomp ask          # a component you wrote, from its folder
kdeps add connector crm          # a new connector to a web service of your own
```

```text
Created resources/fetch.yaml (calls the http_request component)
Added fetch to the requires: of response (resources/response.yaml), so it runs first.

Next:
  fill in the required inputs in resources/fetch.yaml: url
  read its output in response: get('fetch')
  kdeps validate
```

- For `chat`, the next steps say `get('NAME').message.content`: the text of the answer is in `message.content`.
- The first argument is a component (one in `components/`, or a kdeps component) or `chat`. `kdeps info components` lists the kdeps components, each with its purpose and with `not installed` for one that kdeps downloads on its first use, and `kdeps info components/NAME` shows the inputs of one.
- A name that no component has gives an error with the closest name, also for a component that is not on this computer yet: `no component named "htp_request" (did you mean "http_request"?)`. A word that is part of other names gives those names: `kdeps add email` answers `with "email" in the name: email_read, email_send`. `kdeps validate` gives the same help for a `component:` name in a resource file. A correct name needs no install: kdeps downloads the component the first time a project uses it.
- The first argument can also be the folder of a component you wrote (`kdeps new NAME --template component`): a path with a `/`, or starting with `.` or `~`. kdeps copies it into `components/NAME/` (leaving out `.git`) and adds a step that calls it. When `components/NAME/` is already there, kdeps uses it as it is: delete it to copy the folder again.
- `kdeps add connector NAME` writes `components/NAME/tool.yaml`, a call of a web service with a token, and a step that calls it. Edit the address, the token and the inputs in that file. See [Your own connector](/reference/resources/connectors#your-own-connector).
- The file calls the component with each required input set to an empty value to fill in. `kdeps validate` fails until each one is set. Each optional input is a comment with its description. When no input is required, the first one is written.
- The second argument is the step's `actionId` and file name. It defaults to the component name (`chat`, `chat2`, ... for chat steps).
- kdeps adds the step to the `requires:` of the workflow's `targetActionId` step, in that list's own style, and keeps the other lines of that file.
- A name that is not a component is an error that names the closest one.
- In an agent of an agency whose target step is inline in `workflow.yaml` (under `resources:`), kdeps adds the new step to that step's `requires:` in `workflow.yaml`.
- In an agency folder (it has `agency.yaml`), `kdeps add agent NAME` writes `agents/NAME/workflow.yaml`, adds it to the `agents:` list of `agency.yaml` (an agency with no list finds it by itself), and prints the `agent:` resource that calls it. Add steps to an agent with `--dir agents/NAME`. Any other `kdeps add` in an agency folder names its agent folders.

| Flag | Description | Default |
|---|---|---|
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |

---

## `kdeps model`

Show or switch the model of each chat step in a project. Run it in the project folder.

```bash
kdeps model                          # show the model of each chat step in resources/
kdeps model llama3.2                 # local llamafile: 1B, 1.1 GB, offline
kdeps model ministral3               # local llamafile: 3B, 3.2 GB, calls tools
kdeps model claude-sonnet-5-5        # cloud model from the catalog: also writes backend: anthropic
kdeps model google/gemma-4-26b-a4b-it:free  # a free OpenRouter model (kdeps model with no name prints one from the daily catalog)
kdeps model ./my-model.gguf          # a model file, or its URL
kdeps model my-model --backend groq  # a model that is not in the catalog
kdeps model pybot                    # back to the default
kdeps model llama3.2 --plan          # show the change and the disk and RAM check, write nothing
```

```text
Model: llama3.2, a local llamafile, 1.1 GB, kdeps downloads it on the first run
Disk: 212.4 GB free in /home/me/.kdeps/models, enough for the 1.1 GB download
Memory: 17.2 GB of RAM, enough for a 1.1 GB model (estimate: the file plus 2.1 GB)
  resources/llm.yaml: pybot -> llama3.2
Next: kdeps validate, then kdeps run --dev
```

- It changes only the `name:` and `backend:` lines under `chat:` `model:` of each file in `resources/`. Comments and other lines stay.
- A local model removes a cloud `backend:` line and `backend: gguf`. The local backends `ollama` and `file` stay, and kdeps says so.
- When `llm.backend` in `~/.kdeps/config.yaml` is Ollama or [your own server](/llm-server/), a local name goes to that server, and any name is accepted. For the copy that kdeps runs itself, add `--backend file`.
- A cloud model with no key prints the key variable. `kdeps validate` then fails with the missing key.
- An unknown name with no `--backend` is an error. kdeps suggests a close name. Run `kdeps llm models` for the local names.
- For a local model with a size in the catalog, kdeps checks this computer. If the model needs a download, it compares the free disk of the models folder with the download size plus 1 GiB. It also compares the RAM with the model size plus 2 GiB. The RAM check is an estimate, not a measurement for each model.
- A model that does not fit gives a warning. kdeps does not refuse the model. If kdeps cannot read a value, the line says "not checked".
- `--plan` shows the same lines and the change to each file, and writes nothing.

| Flag | Description | Default |
|---|---|---|
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |
| `--backend` | Backend for a model that is not in the catalog | |
| `--plan` | Show the change and the disk and RAM check, and write nothing | `false` |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project | `.env` |

---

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
kdeps secret rm NAME
kdeps secret edit            # decrypt into your editor, encrypt again on exit
```

`kdeps secret set NAME VALUE` fails: a value on the command line stays in the shell history. The error shows the two forms to use: the prompt, or `printf %s "$VALUE" | kdeps secret set NAME`.

| Flag | Description |
|---|---|
| `--global` | Use `~/.kdeps/secrets.age`. Without it, the vault is `./secrets.age` when the folder holds `workflow.yaml` or `agency.yaml`. |

## `kdeps approve`

Answer a step with [`approval:`](/reference/workflow/resources#approval) that waits for a person in a running `kdeps run` on this machine.

```bash
kdeps approve            # list what waits: ID, step, message, folder
kdeps approve apt-3      # the step runs
kdeps reject apt-3       # the run fails: "approval NAME: rejected"
```

When a step starts to wait, `kdeps run` prints a `Waiting for approval` line with the step and the two commands; `kdeps approve` shows the message (the log leaves it out: it can hold request data). Each `kdeps run` writes the address and token of its kdeps API to `~/.kdeps/run/api-<pid>.json` (readable only by you) and removes it when it stops; `kdeps approve` reads those files. When two runs use the same ID, the list names them `PID/ID`. In the interactive prompt, kdeps asks `Approve ...? [y/N]` in the terminal instead.

## `kdeps edit`

Open a formula in the local copy of its registry (`~/.kdeps/registries/<owner>/<repo>/formulas/<name>.yaml`). `kdeps install` reads the changed file at once, so you can test the change. `kdeps update` replaces the copy, so publish the change on GitHub: kdeps prints the link.

```bash
kdeps edit invoice-bot                       # a formula by name
KDEPS_EDITOR=code kdeps edit acme/tools/scraper
```

**Editor resolution:** `$KDEPS_EDITOR` > `$VISUAL` > `$EDITOR` > `vi`

## `kdeps commands`

List every command with its one-line summary. `kdeps`, `kdeps help` and `kdeps --help` print the short help; `kdeps help COMMAND` prints the full help of one command.

```bash
kdeps commands
```

---

## `kdeps completion`

Print the script that makes the Tab key complete kdeps commands in your shell: `bash`, `zsh`, `fish` or `powershell`. [Installation](/reference/start/installation#tab-completion) has the line for each shell.

```bash
source <(kdeps completion bash)   # this terminal only
```

`--no-descriptions` gives a script that shows the names only, with no summary next to each name.

Tab completes the names that a command takes:

| Command | Tab offers |
|---|---|
| `kdeps add` | `chat`, `connector`, the components of the project and the installed ones |
| `kdeps model` | Model names; the sizes of a local model (`qwen3:4b`) after you type its name |
| `kdeps info`, `kdeps uninstall`, `kdeps update` | Installed components, agents and assets |
| `kdeps install` | Assets, such as `tools/calculator`. It does not ask the registry: use `kdeps search` |
| `kdeps approve`, `kdeps reject` | The runs that wait for a person |
| `kdeps secret rm` | Secrets in the vault, when `KDEPS_VAULT_PASSWORD` or `KDEPS_VAULT_PASSWORD_FILE` is set |
| `kdeps instrument show`, `kdeps instrument rm` | Recorded sessions |
| `--template`, `--format`, `--gpu`, `--engine`, `--backend` | The values of the flag |

Where a command takes a file, Tab completes files. Tab does not ask a question and does not download anything.

## `kdeps doctor`

Run system health checks to diagnose common configuration and environment issues.

```bash
kdeps doctor [workflow.yaml | folder | package.kdeps | agency.yaml] [flags]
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
| PyBot | `python3` is on PATH, and PyBot is downloaded or not yet |
| Network | kdeps can reach `codeload.github.com:443`. Skipped when `KDEPS_OFFLINE_MODE` is `true`. With `KDEPS_REGISTRY_MIRROR`, kdeps can read the mirror |
| Knowledge vault | The [knowledge vault](/workflow/agent-loop/knowledge) folder, when there is one |
| Tool policy | The tool policy in use: the built-in one, or your file |
| Variables | Only with a workflow: each variable that the steps read is set |
| MCP server | Only with a workflow: kdeps connects to the server and finds each tool that the workflow calls |

Exits with code 1 when any check has FAIL status.

A check that does not pass prints one command that fixes it:

```text
  [FAIL] PyBot: needs python3 on PATH: a new project runs on PyBot
         fix: brew install python
  [WARN] Port: 16395 is in use: kdeps run cannot serve on it
         fix: kdeps run --port 16396

Run each fix line above, then run kdeps doctor again.
```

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

## `kdeps instrument`

List, show and remove sessions recorded with [`--instrument`](/reference/troubleshooting#record-a-session-for-a-model-to-debug).

```bash
kdeps run workflow.yaml --instrument=api-500
kdeps instrument list                   # saved sessions, newest first
kdeps instrument show billing-bug       # session.md and events.ndjson
kdeps instrument show billing-bug --trace   # also trace.log
kdeps instrument path billing-bug       # the folder
kdeps instrument rm billing-bug
```

The session folder is `~/.kdeps/instrument/<name>/`:

```text
session.md      # command, folder, start and end, event counts, how to read the rest
events.ndjson   # one JSON object per prompt, model call, tool call, workflow event, and step input and output
trace.log       # every log line at debug level, and the call-chain trace
```

Bare `--instrument` names the session by its start time. Put the name after `=`. With a space, kdeps uses the next argument (the workflow path) as the name.

---

## `kdeps --upgrade`

Check for a newer kdeps release and, for a standalone install, download, verify and install it. `--nightly` checks the nightly channel. `--target-version <v>` installs that exact version, also an older one.

```bash
kdeps --upgrade
```

What happens next depends on how you installed kdeps:

| Installed with | `kdeps --upgrade` |
|---|---|
| `install.sh`, `install.ps1` or a downloaded archive | asks, then replaces the binary |
| Homebrew, Scoop, winget or `go install` | prints the command of that tool |
| A `.deb`, `.rpm`, `.apk` or Arch package | prints the commands that download and install the new package |

With no terminal, it installs nothing. To install without a question, set `KDEPS_YES=1`:

```bash
KDEPS_YES=1 kdeps --upgrade
```

A nightly build has the code after the stable release whose number it has: `v3.40.0-nightly202612250200` is newer than `v3.40.0`. kdeps does not offer an older build as an update.

`kdeps --upgrade` changes the binary only. To update the prompts, tools and templates, run [`kdeps upgrade`](#assets-kdeps-install-update-upgrade-uninstall-list-profile).

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--nightly` | Check the nightly channel instead of the latest stable release | `false` |
| `--target-version` | Install this exact version instead of the latest, skipping the update check - can be older than the running build (a downgrade); takes priority over `--nightly` | `""` |

```bash
kdeps --upgrade --nightly
kdeps --upgrade --target-version 2.35.0
```

---

## Assets: `kdeps install`, `update`, `upgrade`, `uninstall`, `list`, `profile`

`kdeps install`, `kdeps upgrade`, and `kdeps uninstall` manage registry packages and the versioned assets of kdeps. The assets are harness, events, actions, presets, tool definitions, LLM server recipes, model registries, templates, schemas, and components. An argument that names an asset set (`tools`) or item (`tools/bash_exec`) is an asset. All other arguments are packages.

```bash
kdeps update                          # newest registries; list what kdeps upgrade would change, install nothing
kdeps upgrade                         # the chosen profile and everything installed since, to their newest versions
kdeps upgrade harness                 # every item in one set
kdeps install harness/safety          # one item at its newest version (unpins it), with what it requires
kdeps install harness/safety@1.2.0    # exactly that version, pinned (older = downgrade)
kdeps uninstall presets/frugal            # remove one item (restore with: kdeps install presets/frugal)
kdeps list --assets                   # every item, its version, state, shelf and ~context tokens
kdeps list rag                        # one shelf (model, context, harness, tools, memory, rag, agent, guardrails, evals, components, templates, schemas, defaults, listeners, deploy)
kdeps profile agent                   # install a profile: minimum, workflows, agent, deploy, full (or sets and items: docker,tools/bash_exec)
kdeps profile                         # choose the profile again, or tick sets and single items yourself (custom); needs a terminal
```

| Command | Assets |
|---|---|
| `kdeps install <ref>...` | Install sets or items (`@version` pins), and what they require; each line shows the item's estimated LLM context tokens, and the total is printed last |
| `kdeps update` | Download every registry again and list the installed packages and assets that have a newer version; installs nothing |
| `kdeps upgrade [ref]...` | No args: every installed asset and the profile; a package: the version its formula names. See [Upgrading a package](/reference/registry/cli#upgrading-a-package) |
| `kdeps uninstall <ref>...` | Remove items (comma-separated or several args); required items cannot be removed |
| `kdeps list --assets` | Every asset with its version, state (`source`, `downloaded`, `pinned`, `removed`), shelf and estimated LLM context tokens, with the installed total |
| `kdeps list <shelf>` | Assets on one shelf. Item ids stay `set/name` |
| `kdeps profile [name]` | Install a profile (`minimum`, `workflows`, `agent`, `deploy`, `full`, `custom`, or a comma-separated list of sets and `set/name` items) and record it as what `upgrade` keeps current; no name opens the picker |

[Installation](/start/installation) lists the profiles and what each profile installs.

## `kdeps llamafile`

Manage the local model registry. Covers llamafile, GGUF (llama.cpp), and Ollama models. Aliases like `llama3.2:1b` resolve to cached model files in `~/.kdeps/models/`. kdeps downloads models on first use with aria2c (fast parallel downloads with resume) or built-in HTTP. Ctrl+C cancels a download immediately.

An interrupted aria2c download stops. It does not start again through the HTTP fallback. kdeps keeps the partial file, so the next attempt continues from it.

A download that stops halfway fails the chat step with the cause, for example `model llama3.2: the download stopped: ... unexpected EOF`. `kdeps run` prints the same cause at startup. The next chat request downloads the model again.

```bash
kdeps llamafile list      # all known aliases (LF + GGUF + Ollama) with size, quant, and URL
kdeps upgrade models       # refresh the registries (llamafile + GGUF) from kdeps.io
```

`list` shows a TYPE column (LF, GGUF, or model name) for each entry. The registries are the `models/llamafile` and `models/gguf` assets. A job collects them each night from HuggingFace and publishes them as new versions. Install them with `kdeps upgrade models`. Models that you register yourself (HuggingFace search or a custom URL) are in `~/.kdeps/llamafile_versions.yaml` and `~/.kdeps/gguf_versions.yaml`. kdeps adds them on top. kdeps compares each download with the `sha256` of its catalog entry, and records it in `~/.kdeps/models/downloads.jsonl`. See [Download check](/reference/start/local-models#download-check).

kdeps finds Ollama models in the local `ollama list` output.

The free text models of OpenRouter are a separate registry, `models/openrouter`. `tools/openrouter-harvester/harvest.py` (`make harvest-openrouter`) collects them each day from the public models API. Install them with `kdeps upgrade models/openrouter`.

---

## `kdeps knowledge`

Manages the [knowledge vault](/workflow/agent-loop/knowledge): markdown notes that a workflow `chat` recalls on each call, with no full read. On by default in `~/.kdeps/notes`, as soon as `init` or `add` makes that folder. The structural graph refreshes before a chat call's recall, on a vault search with `graphBoost`, and on skill linking. `kdeps knowledge build` runs that build by hand. `--extract` adds the model step and is off unless set.

```bash
kdeps knowledge init [folder]       # scaffold projects/, shared/, inbox/, archive/, KDEPS.md (default ~/.kdeps/notes)
kdeps knowledge add "Refunds" "The refund window is 45 days."   # write a note; without the text argument it reads stdin
kdeps knowledge move                # list the projects whose folder is gone
kdeps knowledge move shop ~/work/shop   # give a project its new folder; without a folder, the current one
kdeps knowledge build               # graph under ~/.kdeps/knowledge/<vault-id>; changed notes only
kdeps knowledge build --extract     # the subagent model reads changed notes first: inferred edges with confidence
kdeps knowledge build --export      # also copy GRAPH_REPORT.md and graph.html into the vault
kdeps knowledge check               # structural one-home: duplicate summaries, canonical ids, dangling links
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

- [CLI overview](/reference/cli) - global flags, exit codes, env vars, workflows
- [Registry commands](/reference/registry/cli) - search, install, publish
- [Packaging commands](/reference/deploy/cli) - bundle, export, build
