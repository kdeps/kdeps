# Dev commands

Commands for work on a project: run, validate, test, scaffold and add steps. The commands for this computer (settings, secrets, disk space, upgrades, `kdeps doctor`) are on [Machine commands](/reference/cli-machine).

## Find it on this page

| You want to | Command |
|---|---|
| Start a new project | [`kdeps new my-agent`](#kdeps-new) |
| Add a step to a project | [`kdeps add python`](#kdeps-add) |
| Make a new agent or step from one that you have | [`kdeps copy shop shop-nl`](#kdeps-copy) |
| Rename a step in every file that names it | [`kdeps rename llm answer`](#kdeps-rename) |
| Give an agent another name, and keep its data | [`kdeps rename shop store`](#kdeps-rename) |
| Remove a step | [`kdeps remove fetch`](#kdeps-remove) |
| See the steps of a project, or draw them | [`kdeps map`](#kdeps-map) |
| Change the model of a project | [`kdeps model llama3.2`](#kdeps-model) |
| Find mistakes before a run | [`kdeps validate`](#kdeps-validate) |
| Fill in the keys and variables that a project needs | [`kdeps env`](#kdeps-env) |
| Try an expression without a project | [`kdeps eval "slug('Hello World')"`](#kdeps-eval) |
| Find the function for a task | [`kdeps explain functions distinct`](#kdeps-explain-functions) |
| See what a key does, or find the key for a task | [`kdeps explain chat.loop`](#kdeps-explain) |
| Run the project and reload on each save | [`kdeps run --dev`](#kdeps-run) |
| Start an agent and get the terminal back | [`kdeps run --background`](#kdeps-run) |
| Ask an agent that runs | [`kdeps ask "Hello!"`](#kdeps-ask) |
| See which agents run, and stop one | [`kdeps running`](#kdeps-running), [`kdeps stop`](#kdeps-stop) |
| See what a run does, and start nothing | [`kdeps run --plan`](#plan-a-run) |
| Run the test cases of the project | [`kdeps test`](#kdeps-test) |
| Record a run for a model to debug | [`kdeps run --instrument=NAME`](#kdeps-instrument) |
| Answer a step that waits for a person | [`kdeps approve`](#kdeps-approve) |
| See what people said about answers | [`kdeps feedback`](#kdeps-feedback) |
| Read what people asked, and the answers | [`kdeps chats`](#kdeps-chats) |
| Find out how many people it can serve | [`kdeps measure "Hello!"`](#kdeps-measure) |
| Run a failed request again after a change | [`kdeps replay`](#kdeps-replay) |
| Take back a change that broke the project | [`kdeps undo`](#kdeps-undo) |
| Find out which model or which prompt is better | [`kdeps compare`](#kdeps-compare) |
| See or cancel the reminders that wait | [`kdeps later`](#kdeps-later) |
| See what fails in an agent that runs by itself | [`kdeps alerts`](#kdeps-alerts) |
| Change a setting, store a key, free disk space, upgrade | [Machine commands](/reference/cli-machine) |

## `kdeps run`

Run a workflow locally (default execution mode).

```bash
kdeps run [PROJECT] [flags]
```

**Arguments:**
- `workflow.yaml` - Path to a workflow file
- `directory` - Path to a directory containing `workflow.yaml`
- `package.kdeps` - Path to packaged workflow file
- `installed agent` - Name of an agent that `kdeps install` put on this computer. A file or a folder of that name comes first

With no path, `kdeps run`, `kdeps validate` and `kdeps test` use the current folder.

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--dev` | Reload on each save. A save that `kdeps validate` rejects is not served: kdeps run prints `Reload failed:` with the file and the error (a mistyped key gets a did-you-mean), the last good workflow keeps answering, and each answer carries the error in a `Kdeps-Reload-Error` header until a save loads again. A save that loads can have warnings, such as `get('lm')` where the step is `llm`: kdeps run prints `Reloaded, with warnings:` and the warnings of `kdeps validate`, each with its file and line. It prints the same list when it starts. A failed request answers with its cause, not only `Internal server error`. Without `--dev`, find the `requestID` of the response in the run log to see the cause. | `false` |
| `--port, -p` | The port of the API server, in place of the port in `workflow.yaml`. With no API server, the web server takes it. A web server on the same port moves with it. A port in use gives the next free port, as for the port in `workflow.yaml`. `KDEPS_BIND_PORT`, when set, takes priority. | The port in `workflow.yaml` |
| `--share`, `--share=ADDRESS` | Print a link and a QR code that open the agent on a phone or another computer. Each person gets a token of their own. Link and tokens end when kdeps stops. The server then listens for other computers, also when `hostIp` or `KDEPS_BIND_HOST` is `127.0.0.1`. `ADDRESS` is another address of this computer (`192.168.1.20`), or the one of a tunnel (`https://my.example.com`). With a tunnel, `hostIp` stays as it is. See [Show your agent to other people](/workflow/share). | |
| `--background` | Start the agent, and give the terminal back when it is ready. It runs until `kdeps stop`, also after you close the terminal. It does not work with a flag that needs the terminal or ends by itself, such as `--interactive`, `--share` or `--tick`. See [Run agents in the background](/workflow/background). | `false` |
| `--verbose` | Show each step of the start (load, validation, environment, models) and the log lines of each step of a request. Without it, `kdeps run` prints the workflow, warnings, the models that it starts and the address, and then one log entry for each request | `false` |
| `--debug` | Enable debug logging | `false` |
| `--interactive` | Open an [interactive prompt](/reference/workflow/input-sources#interactive-source) alongside the running workflow | `false` |
| `--file` | File path to process (file input source only). Takes priority over stdin, `KDEPS_FILE_PATH`, and `input.file.path` config | |
| `--events` | Emit structured NDJSON execution events to stderr (resource lifecycle, failure classification) | `false` |
| `--mcp` | Serve each POST route of `apiServer` as an MCP tool on stdin and stdout, for an MCP client that starts kdeps. Other output goes to stderr. Set one of `--mcp` and `--a2a`. | `false` |
| `--a2a` | Serve each POST route of `apiServer` as an A2A skill on stdin and stdout, for an A2A client that starts kdeps. Other output goes to stderr. It opens no port and needs no auth token. Set one of `--mcp` and `--a2a`. | `false` |
| `--memory` | Turn the [long-term memory](/workflow/agent-loop/memory) on for each chat with `loop:` that does not set `loop.memory` | `false` |
| `--tick` | Run one tick of this [schedule, poll, folder or later listener](/reference/workflow/listeners#try-a-schedule) now, print the result, and stop. `--plan` shows the listener names. | |
| `--event` | Run the workflow once with this event of a [listener](/reference/workflow/listeners#try-an-event), print the result, and stop. The value is a JSON object, or `@` and the name of a file that contains one. | |
| `--listener` | The listener that `--event` is for. You need it only when the workflow has more than one listener. | |
| `--plan` | Show what `kdeps run` does, and start nothing. See [Plan a run](#plan-a-run). | `false` |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project, such as `.env.staging`. `kdeps validate`, `kdeps test`, `kdeps model` and `kdeps doctor` have the same flag. `KDEPS_ENV_FILE` does the same. | `.env` |
| `--prompt TEXT` | Run one task from a prompt template. The first word is the name of the template, and the other words are its arguments. A name that kdeps does not find stops the run: `prompt "NAME" was not found`. | |
| `--skill TEXT` | Run one task from a [skill](/reference/agent-loop/skills). The first word is the name of the skill, and the other words are its arguments. A name that kdeps does not find stops the run: `skill "NAME" was not found`. | |

**Examples:**

```bash
kdeps run --dev                            # While you build: load again on each save, make a token
kdeps run workflow.yaml                    # Run from file
kdeps run ./my-agent/                      # Run from a directory containing workflow.yaml
kdeps run myapp.kdeps                      # Run from package
kdeps run --share                          # a link and a QR code for a phone or a colleague
kdeps run --background                     # give the terminal back; kdeps stop ends it
kdeps run workflow.yaml --debug            # Debug logging
kdeps run workflow.yaml --port 8080        # Serve on port 8080
kdeps run workflow.yaml --interactive      # prompt alongside server
kdeps run workflow.yaml --plan             # show the plan, start nothing
kdeps run . --env-file .env.staging        # variables from another file
kdeps run workflow.yaml --tick daily       # run the schedule listener `daily` once, now
kdeps run . --event '{"text": "hello"}'     # run once with this event of the listener
kdeps run . --event @event.json            # the event is in a file
```

A project with `apiServer` needs an API token: `KDEPS_API_AUTH_TOKEN`, or `api_auth_token` in `~/.kdeps/config.yaml`. When there is none, `kdeps run --dev` makes one. `kdeps run` asks for one in a terminal (press Enter to get one), and stops with an error where there is no terminal, such as a server or a script. Both save it in `config.yaml`, and `kdeps config --token` prints it. Clients must send `Authorization: Bearer <token>` on workflow routes. See [Security reference](/reference/security).

### Plan a run

`kdeps run --plan` reads and validates the workflow, shows what `kdeps run` does, and stops. For a project with a mistake it shows the steps and the error (see [below](#the-steps-of-a-project-with-a-mistake)). It starts no server and no model, downloads nothing, and changes no project file. It does not ask for missing configuration.

```text
Plan for my-agent v1.0.0, nothing is started:
  Runs: a server on 0.0.0.0:16395 (free now)
  Steps, in the order they run:
    fetch     calls http_request
    llm       asks the model ministral3; reads fetch
    response  gives the answer; reads llm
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
- **Steps** lists the steps in the order of a run, each with what it does and how it is joined to the others, in the words of [`kdeps map`](/workflow/see-the-steps#read-the-list): `reads llm`, `runs after fetch` for a step that is in its `requires:` and that it does not read, and `no step reads its result`. So you need not open each file of `resources/` to know them. A model or a request that no step reads does not change the answer. A step that no step on the way to the last one lists in `requires:` is named in a line `Not in this order`: it does not run. The steps that a chat gives to its model are in a line `A model can call as a tool`. The names are the ones that [`kdeps rename`](#kdeps-rename), [`kdeps remove`](#kdeps-remove) and `kdeps add --before` take. The words `steps` and `status` after `kdeps` are no commands: the error for them names `kdeps map`, which also shows where each step is and who reads it.
- **Listeners** shows the name and the kind of each listener. For a schedule, it shows the next tick in the time zone of the schedule. For a poll, it shows the tool and the interval.
- **Models** lists the model of each chat step. A local model gets the disk and RAM check of [`kdeps model`](#kdeps-model).
- **Connects to** lists the hosts that the steps name, with the steps that use each: where the data of a run goes. A host that [`deploy.allowedHosts`](/reference/workflow/configuration#allowed-hosts) does not allow shows `REFUSED`.
- **Configuration** lists missing connections, cloud API keys and environment variables. `kdeps run` stops on them. The block `Missing runtime configuration` above the plan has the line to type for each, and the last line is then `Next: set what is listed under "Missing runtime configuration", then kdeps run workflow.yaml without --plan starts it`.
- If the project has `.j2` templates of other files, such as `index.html.j2`, the plan counts them. `kdeps run` renders them first.
- `--plan` reads a workflow. For an agency, run it on the `workflow.yaml` of each agent.

#### The steps of a project with a mistake

A project that does not validate has no plan. `kdeps run --plan` still shows its steps, above the error, because the names of the steps are what you need to correct it. This is so right after `kdeps add`, when the new step has an input to fill in:

```text
Steps of my-agent, in the order they run:
  llm       asks the model ministral3
  fetch     calls http_request; no step reads its result
  response  gives the answer; reads llm; runs after fetch
Error: workflow validation failed: resources/fetch.yaml:7:5: component "http_request" requires input "url" but it is empty: set it under with
```

- A file of `resources/` that does not parse has the line `resources/NAME.yaml has a mistake, so kdeps cannot read it` in place of what the step does. kdeps reads each other file alone.
- When a mistake in `requires:` leaves no order (a name of no step, a circle), the block is `Steps of my-agent:` and lists the steps by name.
- The command ends with the error and a status that is not 0, as before.

A workflow with `deploy.scale.min: 0` scales to zero. `kdeps run` holds the port and starts the workflow in a worker process. The worker stops after `deploy.scale.idle` with no request, and the next request starts it again. A cold start with no model takes about 0.7s. `--dev`, `--interactive` and `--file` serve directly. See [Scale](/reference/workflow/configuration#scale).

---

## `kdeps [path]` (run a workflow)

`kdeps` with no command runs a workflow, as `kdeps run` does: the one at `path`, or `./workflow.yaml` in the current folder. With neither, it prints help.

A word that is not a file is a mistyped command. kdeps names it and suggests a close command, for example `"instal" is not a kdeps command or a file. Did you mean kdeps install?`. For a word that people try, such as `init`, `steps`, `components` or `keys`, it names the command that does it: for `steps`, the line is `To see the steps of a project: kdeps map. To see what a run does: kdeps run --plan. To add a step: kdeps add. The keys of a step: kdeps explain`. `kdeps help` with such a word says the same. An unknown subcommand of a group, such as `kdeps model-server nosuch`, also fails with exit 1.

A command with a missing argument says what it needs, shows examples, and names what fits on this computer when the list is short. Type the command alone when you do not know its arguments:

```text
$ kdeps add
Error: kdeps add needs COMPONENT, chat or agent
For example:
  kdeps add http_request fetch     # call an HTTP API
  kdeps add chat summarize         # ask a model
  kdeps add python transform       # run a Python script
Run kdeps add --help for more
```

`kdeps rename` and `kdeps remove` with no name list the steps of the project:

```text
$ kdeps remove
Error: kdeps remove needs STEP
For example:
  kdeps remove fetch               # the step fetch of this project
  kdeps remove fetch --dir agents/helper
The steps of this project: fetch, llm, response
Run kdeps remove --help for more
```

A command with one argument too many names it: `kdeps doctor does not use "b"`.

A bad flag value and an unknown help topic also fail with exit 1. The message names the problem and the correct usage, for example `--port needs a whole number, not "abc"`.

```bash
kdeps                    # runs ./workflow.yaml
kdeps ./my-agent/        # runs that workflow
```

---

## `kdeps validate`

Validate workflow configuration against schema and business rules.

```bash
kdeps validate [PROJECT...] [flags]
```

A path is a `workflow.yaml`, `agency.yaml` or `component.yaml`, a project folder, a package (`.kdeps`, `.kagency`, `.komponent`), or one file of `resources/` or `evals/`. With no path, it is the current folder. For a folder that is no project itself, kdeps checks every project below it, each with its own `.env`. For one file of a project, kdeps reads the whole project and shows the mistakes of that file.

| Flag | Description |
|---|---|
| `--format text` | For a person (default) |
| `--json`, `--format json` | For an editor, a coding agent or a script. The short form needs a release after 3.50.0 |
| `--format github` | For GitHub Actions: the mistakes show on the lines of a pull request |
| `--skip-env` | Check only the files: a variable, key or secret that is not set here, or a model name that this computer does not know, is a warning, not a mistake |
| `--fix` | First correct what kdeps can: a near name, a step that is missing in `requires:` (after 3.50.0), and the format of an older kdeps. See [Let kdeps correct a mistake](#let-kdeps-correct-a-mistake) |
| `--dry-run` | With `--fix`: show the changes and write nothing |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project |

When a project has a mistake, kdeps shows its steps above the error, as [`kdeps run --plan`](#kdeps-run) does: `Steps of NAME, in the order they run:` with what each step does and the steps that it reads. The mistake is often a name of a step, and the list has the names. `--format json` and `--format github` have no such list.

**What it validates:**
- YAML syntax
- Schema compliance (JSON Schema)
- Resource dependencies
- Expression syntax
- Circular dependency detection
- Business rules
- Static analysis (unreachable resources, bad expression refs, missing component inputs, chat tools that no resource runs)
- A wrong field on the reply of a chat step: `get('llm').message.contnt` and `get('llm').content` are mistakes that name the correct read, `get('llm').message.content`. kdeps checks a chat step that gives the reply of the model as it is. A chat with `harness.output` (JSON, choices, extract, cite) has the fields of its own data, and kdeps does not check those
- A wrong field on the result of a component that names its fields (`http_request`, `exec`, `sheet_read`, `table_query`, `feed_read`, `search_local`, `data_read`, the calendar tools, the PDF, picture, archive and site tools, the write tools such as `sheet_write` and `pdf_write`, `email_send`, `compare_files`, `office_texts`, `jev_decide`, the `later_` and `file_server_` tools, `sql` with one statement and the format `table`, which is the default, and a component of your own with `interface.outputFields`; `kdeps explain NAME` shows the fields): `get('fetch').boddy` is an error that names `get('fetch').body`. Below the first field kdeps checks a field that is a list with known items (next point); `get('fetch').data.title` is not checked below `data`
- A field read on the result of a component that gives a list (`email_read`, and a component of your own with `interface.outputItemFields`): `get('mail').subject` is an error that names `get('mail')[0].subject`, and `get('mail')[0].subjct` is an error that names the field `subject`. At a run the first read fails with `cannot fetch subject from []interface {}`
- A field of an item of a list that is a field of the result (`items` of `feed_read`, `events` of `calendar_read`, `slots` of `calendar_free`, `jobs` of `later_list`, `files` of `file_server_list`, `codes` of `qr_read`, `pages` of `site_pages`, `broken` of `site_check`, `files` and `notRead` of `archive_read`, `pages`, `documents` and `notRead` of `site_read`, `conflicts` of `calendar_write`, and a component of your own with `interface.outputListFields`): `get('news').items[0].titel` is an error that names `get('news').items[0].title`, and `get('news').items.title` is an error that names the read with `[0]`. At a run the first read is empty with no error
- A field read on the result of a component that gives a text (`read_file`, `list_files`, `sql_query`, `web_scraper` and each component whose `interface.output` is the answer of its tool as it came): `get('page').content` is an error that names `get('page')`. At a run such a read fails with `cannot fetch content from string`.
- A read of a step that the project does not have: `get('summarize').message` gets a warning with the list of the steps, for example after `kdeps remove summarize`. A value of the request can have fields too, so this is a warning. A name under `validations` (`required`, `rules`, `params`, `headers`) gets none
- A step with the name `llm`, `python`, `exec` or `http` that an expression reads as a name alone: <span v-pre>`{{ llm.message.content }}`</span> gets a warning that names <span v-pre>`{{ get('llm').message.content }}`</span>. `llm` alone is a value of kdeps (`llm.response('ID')`), not the step, so the read is empty.
- Answer quality settings of each `chat`: the names in `judgePreset`, `harness.sections` and `tools.skills`, and the pattern of each judge grader
- The `events/`, `harness/`, `actions/` and `presets/` files of the project: a file that does not parse is an error. An unknown key, or an event that kdeps does not have, is a warning
- Runtime configuration: each named connection (`sql`, `http` and others) and each cloud LLM API key that the workflow uses
- Local model names: the model of each `chat` step that runs as a file on this computer is a model name of kdeps (`kdeps model --list`), an address, a path, or a file in the models folder (`~/.kdeps/models`)
- Environment variables: each `env('NAME')` with no fallback in a workflow resource, and each value that a called tool declares in its `env:` list (for example `WHATSAPP_ACCESS_TOKEN` or the vault secret `whatsapp_access_token`)

`kdeps validate` exits non-zero when one of these values is not set. Use `env('NAME', 'default')` for a value that may stay unset. It prints the variables to export, the same block that `kdeps run` prints:

```text
Missing runtime configuration. kdeps env asks for each value and saves it in .env. To set one yourself, in the shell or as NAME=VALUE in .env next to workflow.yaml:
  export KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION="<secret>"   # sql connection "main"
  or, for a SQLite file that kdeps makes in the project, add to workflow.yaml:   databases: {main: {}}

Error: missing runtime configuration: sql connection "main"
```

A value that a component needs, such as the key of `exa_search`, is one line of the same block: the first variable that sets it, then the component and the other places that kdeps reads. The error names the variable and the component.

```text
Missing runtime configuration. kdeps env asks for each value and saves it in .env. To set one yourself, in the shell or as NAME=VALUE in .env next to workflow.yaml:
  export EXA_API_KEY="<value>"   # exa_search, or set METAPHOR_API_KEY

Error: missing runtime configuration: EXA_API_KEY for exa_search
```

A project that keeps its own data needs no connection string: with `databases:` in `workflow.yaml`, kdeps makes a SQLite file in the project. See [Store data](/workflow/databases).

A typing mistake in a local model name is a mistake with its file and line. Without this check, `kdeps run` starts and every chat request fails:

```text
Error: resources/llm.yaml:22:11: model "lama3.2" is no model name of kdeps and no file in ~/.kdeps/models; did you mean "llama3.2"? Set a model that kdeps knows with: kdeps model NAME (the names: kdeps model --list)
```

kdeps does not check the name of a model that another server answers: a cloud model, a model of Ollama or of another backend, or a model of `llm.models` in `config.yaml`. With `--skip-env` the mistake is a warning, because the models folder is that of this computer.

A warning does not change the exit code. The last line counts the warnings: `Validation successful, with 2 warnings: read them above.`

`kdeps validate` does not test the API token. See [the token of `kdeps run`](#kdeps-run).

`kdeps run` stops before it starts, with the same lines, when a tool that the workflow calls lacks its value (for example `TYPESAFE_API_KEY` for `jev_decide`), so the first request does not fail.

A check of a pull request has no keys, and needs none: `kdeps validate --skip-env` passes when the files are correct.

To fill in what is missing, run [`kdeps env`](#kdeps-env).

**Examples:**

```bash
kdeps validate                              # the project in the current folder
kdeps validate resources/llm.yaml           # one step, with the project around it
kdeps validate agents/a agents/b            # several projects
kdeps validate agents/                      # every project below agents/
kdeps validate my-agent-1.0.0.kdeps         # a package
kdeps validate --json                       # for a program
```

**Output:**

```text
Validating workflow: workflow.yaml

  warning: resources/response.yaml:15:13: the value "output('llm')" has no {{ }}, so the caller gets this text. ...
Error: resources/llm.yaml:20:5: chat.model.timeout: "60 seconds" is not a duration: write a number and a unit, such as 60s or 5m
```

Each mistake has its place: file, line and column. Several mistakes are listed together. The exit code is 1 when there is an error, and 0 when there are only warnings.

`--format json` prints one object. `line`, `column`, `file` and `step` are left out when kdeps does not know them. A problem whose message says "did you mean" has a `fix`: the text `old` of that line becomes `new`. A problem about a line that is missing has a `fix` too: the text `add` goes into the file at the `line` and `column` of the `fix`, and `title` says what it adds. An editor offers both as a [quick fix](/reference/editors#quick-fix):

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
    },
    {
      "file": "resources/response.yaml",
      "line": 18,
      "column": 12,
      "severity": "error",
      "step": "response",
      "message": "get('llm').modl: the output of the chat step llm has no field modl; did you mean get('llm').model?",
      "fix": {"old": "get('llm').modl", "new": "get('llm').model"}
    },
    {
      "file": "resources/fetch.yaml",
      "line": 3,
      "column": 9,
      "severity": "error",
      "step": "fetch",
      "message": "component \"http_request\" requires input \"url\" but it is not provided in 'with'",
      "fix": {"title": "Add url: \"\" to with", "add": "\n  with:\n    url: \"\"", "line": 3, "column": 21}
    }
  ]
}
```

### Let kdeps correct a mistake

`kdeps validate --fix` makes the changes that an [editor](/reference/editors) offers as a quick fix, and then validates the project (after 3.50.0):

```text
$ kdeps validate --fix
resources/llm.yaml:35:32: get('wether') is now get('weather')
resources/llm.yaml:35:32: Add weather to flow.requires
Changed 1 file(s). See the changes with git diff.
```

- A name with a typing mistake, where the message says `did you mean`: a step, a key, a field, a function, a component or a model.
- A step that another step reads, and that is not in its `requires:`. So you can write `{{ get('weather').body }}` in a prompt, and kdeps makes `weather` run first.
- The format of an older kdeps. See [Update an old project](/workflow/update-project).

When kdeps can correct a mistake, the line `To let kdeps correct what it can: kdeps validate --fix` is below the list of mistakes. An input that is missing is yours to fill in. `--dry-run` shows the changes and writes nothing. One correction can show the next one, so `--fix` can make more changes than `--dry-run` shows. [`kdeps undo`](/workflow/undo) takes them back. kdeps keeps a copy, `NAME.bak`, of a file that git does not have.

---

## `kdeps env`

Fill in the API keys and other variables that a project needs. In a terminal, `kdeps env` asks for each variable that is not set. It says what the value is, where to get it, which step uses it and which values it takes. It saves each answer in `.env` next to `workflow.yaml`. The questions need a release after 3.50.0: older releases only print the lines for the shell.

```bash
kdeps env                            # asks for what this project still needs
kdeps env --all                      # also what is set or may stay empty, to change it
kdeps env --example > .env.example   # the names, for the other people of a team
kdeps env > env.sh                   # lines for the shell: fill in the values, then source env.sh
```

```text
my-bot needs 1 value. Each answer goes into .env at once.
Enter with no answer skips a value. Ctrl-C stops.

TELEGRAM_BOT_TOKEN
  The token of your Telegram bot, so that the agent can read and answer its messages.
  Get it: In Telegram, write /newbot to @BotFather and answer its questions
  Example: 1234567890:AAH...
  Used by: telegram_post, telegram_get
  Or use: TELEGRAM_TOKEN or the vault secret telegram_bot_token
  Value (it does not show while you type):
```

- A variable with known values has a list. Type the number of a line, or another value:

  ```text
  IMAP_HOST
    The server that the agent reads email from. kdeps knows it for the addresses of large providers.
      1  imap.gmail.com         Gmail and Google Workspace
      2  outlook.office365.com  Outlook and Microsoft 365
    A number, or another value:
  ```

- A key, a token or a password does not show while you type. If it does not start as such a key does, kdeps asks again. This finds a token that you copied from the wrong place.
- For a token that can be any text, Enter makes one.
- A variable that is set in the shell or in `~/.kdeps/config.yaml` gets no question.
- `kdeps run` in a terminal asks the same questions when a component or a listener lacks its token.
- With no terminal, as in a script or a coding agent, `kdeps env` asks nothing. It prints `export` lines, with the same explanations as comments.
- `--env-file .env.staging` reads that file in place of `.env`, and saves the answers in it.
- A package has no folder for a `.env`, so for a package `kdeps env` prints the lines too.

### Explain a variable of your own

`kdeps env --example` lists every variable that the project reads, set or not, and never a value. Commit the result as `.env.example`. `kdeps env` reads that file, so the comment above a variable is what the other people of your team see:

```bash
# The shop that the agent reads.
# Get it: ask Ann
# One of: https://eu.shop.example, https://us.shop.example
SHOP_URL=https://eu.shop.example
```

| Line | What `kdeps env` does with it |
| :--- | :--- |
| A comment right above the name | Shows it as the explanation |
| `# Get it:` | Shows where the value comes from |
| `# Example:` | Shows what a value looks like |
| `# One of:` | Gives the values to pick from, with a comma between them |
| A value after `=` | Enter takes it. For a key, a token or a password it is only an example |

`kdeps env --example > .env.example` writes the file again without your comments. Add a new variable by hand when the file has comments of yours.

## `kdeps schema`

Print the JSON Schema of a kind of file, for completion and checks in an editor. See [Editors](/reference/editors).

```bash
kdeps schema [workflow|resource|component|agency|evals] [flags]
```

| Flag | Description | Default |
|------|-------------|---------|
| `--output`, `-o` | Folder to write `KIND.json` files to: the kind you name, or all of them | |
| `--dir` | Project folder. The components in its `components/` are in the schema | `.` |

## `kdeps lsp`

Show the mistakes of [`kdeps validate`](#kdeps-validate) in an editor, while you type. An editor starts this command: it is a language server that reads the standard input and writes the standard output. It is not in `kdeps commands`, because you name it one time, in a setting of the editor. See [Editors](/reference/editors#every-mistake-while-you-type).

```bash
kdeps lsp [flags]
```

| Flag | Description | Default |
|------|-------------|---------|
| `--vscode` | Add kdeps to VS Code, and then stop. For an editor made from VS Code, give its command: `--vscode=cursor`, `--vscode=codium` | `code` |

```bash
kdeps lsp --vscode            # one time: VS Code marks the mistakes from now on
kdeps lsp                     # what an editor runs
```

Each time a file changes, kdeps checks the project of the file with the text that is in the editor, saved or not. A mistake that says "did you mean", and a line that is missing, have a [quick fix](/reference/editors#quick-fix) in the editor. A value that this computer does not have is a warning, as with `kdeps validate --skip-env`.

## `kdeps eval`

Try an expression and print its result. No project, no model and no network are needed.

```bash
kdeps eval [EXPRESSION...] [flags]
```

Write the expression as it stands between <span v-pre>`{{`</span> and <span v-pre>`}}`</span> in a workflow file. A text with <span v-pre>`{{ }}`</span> in it works too. Put the expression in double quotes, so that the shell leaves the single quotes of a text alone.

```bash
kdeps eval "slug('Hello World')"                  # hello-world
kdeps eval "range(3)" "sum(range(3))"             # [1,2,3] and 6
kdeps eval "Hello {{ upper('ann') }}"             # Hello ANN
```

A text is printed as it is, a number as a number, and a list or a record as JSON. A long list or record gets a line for each value. An expression that fails prints why, the expressions after it still run, and the exit code is 1.

| Flag | Description |
|------|-------------|
| `--set`, `-s` | Store a value before the expressions run: `NAME=VALUE`, `NAME=@FILE` for the content of a file, or `NAME=-` for stdin. A value that is JSON is a number, a list or a record. Any other value is text |
| `--json` | Print every result as one line of JSON, a text too |

```bash
kdeps eval --set name=Ann --set 'prices=[5, 12.5]' "upper(name)" "sum(prices)"
kdeps eval --set rows=@orders.json "pluck(rows, 'total')"
cat letter.txt | kdeps eval --set text=- "wordCount(text)"
```

With no expression, `kdeps eval` reads one from each line that you type or pipe in. A value that one line stores with `set()` is there for the next line. A line that starts with `#` is a comment. `exit` or Ctrl+D ends it.

```text
$ kdeps eval
> set('order', {id: 7, items: [{price: 5}, {price: 12.5}]})
true
> sum(order.items, 'price')
17.5
```

[`kdeps explain functions`](#kdeps-explain-functions) finds the function for a task. There is no request and no earlier step, so `input()` and `output()` give nothing: give such a value a name with `--set`. `env()` reads the variables of the shell, not the `.env` file of a project. (`explain functions` is new after 3.50.0. In 3.50.0 and older, the command is `functions`.)

## `kdeps explain functions`

List the functions that an expression can call, find the one for a task, and show what a function takes and gives.

```bash
kdeps explain functions [NAME | WORD...] [flags]
```

| You write | You get |
|---|---|
| `kdeps explain functions` | The name of every function, group by group |
| `kdeps explain functions formatMoney` | The arguments of one function, what it gives, and an example with its result. An argument with `?` can be left out |
| `kdeps explain functions distinct`, `kdeps explain functions list sort` | The functions that have every word in their name or description |
| `kdeps explain functions "web addresses"` | The functions of one group |

```text
$ kdeps explain functions slug
slug(text, separator?)
  A text for a web address: small letters and digits with - between the words.

  Group:    Text forms
  Example:  slug('Crème Brûlée & Co.')
  Gives:    creme-brulee-co

  Try it:   kdeps eval "slug('Crème Brûlée & Co.')"
  Docs:     https://kdeps.com/reference/function-list#text-forms
```

A name from another language gets the function of kdeps: `kdeps explain functions toFixed` says `write formatNumber(number, digits)`. The exit code is 1 when nothing matches.

| Flag | Description |
|------|-------------|
| `--json` | Print the functions as JSON, for a script, an editor or a model: `name`, `signature`, `group`, `summary`, `example` and `result` |

The same list is on the [function list](/reference/function-list) page.

## `kdeps explain`

Show what a key of a kdeps file does, what it holds and which keys go below it, and find the key for a task. It reads the descriptions that an [editor](/reference/editors) shows, so it needs no editor. Only a component that is not on your computer yet needs the network: kdeps downloads it when you ask for it by name.

```bash
kdeps explain [KEY | WORD...] [flags]
```

| You write | You get |
|---|---|
| `kdeps explain` | The names of the first keys of a step and of `workflow.yaml`: the keys that say what a step does (`chat`, `httpClient`, `exec`, ...) first |
| `kdeps explain --verbose` | The same keys, each with what it holds and what it does |
| `kdeps explain chat`, `kdeps explain chat.loop.maxRounds` | What one key does, the values that it knows, its default, where it goes in the file, and the keys below it |
| `kdeps explain deploy.apiServer.routes` | A key of `workflow.yaml`. A key of `component.yaml` or `agency.yaml` is found the same way |
| `kdeps explain component.metadata.name` | The key of one file, when more than one file has it: `workflow`, `component`, `agency` or `step` goes in front |
| `kdeps explain http_request`, `kdeps explain http_request.retry` | The inputs of a component: one that comes with kdeps, or one in `components/` of the project. For a component of kdeps, also what it gives to a later step. Of more than 7 inputs, it shows the ones that most steps use, and the names of the others (after 3.50.0): add `--verbose` to see each of them |
| `kdeps explain fetch`, where `fetch` is a step of the project | What the step does, how a later step reads it, which steps read it, each line that names it, and the key or the component that it uses. `--verbose` also shows the keys and the components with that word (after 3.50.0) |
| `kdeps explain timeout`, `kdeps explain retry attempts` | The keys that have every word in their name or description, and the components that have them. When a function of an expression fits the words too, the last line names the functions and the command that shows them: for `upload`, that is `get`, `file` and `info` with `kdeps explain functions upload` |

```text
$ kdeps explain flow.onError
flow.onError
  In a step: resources/NAME.yaml, or an entry of resources: in workflow.yaml

  Error handling configuration for the resource

  Holds:     group of keys

  Where it goes:
    flow:
      onError:

Keys below it (9):
  action      text           Action to take when an error occurs: continue (proceed with...
  backoff     number         Multiply the delay after each failed attempt (2: 1s, 2s, 4s)
  expr        list           Expressions to execute when an error occurs (has access to 'error'...
  fallback    any value      Fallback value to use when error occurs and action is 'continue'
  jitter      true or false  Wait a random time between half the delay and the delay
  maxDelay    text           Cap for the delay that backoff grows
  maxRetries  number         Total number of attempts, the first one included, so 3 is 2 retries (only for action: retry)
  retryDelay  text           Delay between retry attempts (e.g., '1s', '500ms')
  when        list           Conditions for when to apply this error handler (has access to...

Show one:  kdeps explain flow.onError.action
Docs:  https://kdeps.com/reference/key-list
```

Write a key with its parents and a dot between them. Capital letters do not matter, and a space can stand for the dot. In a path that kdeps prints, `[]` stands for the entries of a list and `*` for a name of your own: you can leave them out, so `kdeps explain validations.fields.type` finds `validations.fields.*.type`. A step in `before:`, `after:` or `resources:` has the keys of a step.

For a component of kdeps, `kdeps explain` also says what the step gets back, so you know what `get('ID')` holds and need not guess the name of a field:

```text
$ kdeps explain sheet_read
...
  What it gives:
    {"sheet", "sheets": [names], "columns": [names], "rows": [{column: value}], "count": rows
    returned, "total": rows in the sheet}

    Fields: rows, columns, sheet, sheets, count, total, note
    A later step reads a field of it, such as get('ID').rows, where ID is the actionId of the step.
```

The line `Fields:` has every field of the result, and the first one is the field that a step reads most. They are the fields that [`kdeps validate`](#kdeps-validate) accepts. A component whose result is text says so, because a text has no fields:

```text
$ kdeps explain read_file
...
    It is text, with no fields. A later step reads it with get('ID'), where ID is the actionId of
    the step.
```

A component whose result is a list, such as `email_read`, has a line `Fields of each item:` and a read of a field of the first item, `get('ID')[0].text`.

A component with no `Fields:` line and no such sentence has fields that change with its inputs or with the service that it calls, such as `github_get`. `kdeps explain NAME --json` has the names as the list `fields`, or `itemFields` for a list.

`kdeps explain` also takes the name of a step of your project, so you can ask about a step by the name that you gave it. It says what the step does and how a later step reads it, and shows the component or the key that the step uses:

```text
$ kdeps explain page
page is a step of this project (resources/page.yaml): it calls http_request. A later step reads it with get('page').body.

http_request
  In the component http_request: a step calls it with component:
...
```

A key or a component with that name wins: in a project with a step `chat`, `kdeps explain chat` shows the key. When the name is also a word in the text of some keys, kdeps prints the sentence, a line `Its keys: kdeps explain NAME`, and those keys.

`kdeps info sheet_read` shows the same text under "Result". Every component of kdeps says what it gives. A component of your own shows its fields when its `component.yaml` names them with [`interface.outputFields`](/reference/agencies/component-reference).

A few components have the name of a key of a step: `exec`, `python`, `embedding`. `kdeps explain exec` shows the key and names the component in its last lines; `kdeps explain component.exec` shows the component.

A wrong name gets the nearest one: `kdeps explain chat.loop.maxRuonds` says `did you mean "maxRounds"?` and lists the keys of `chat.loop`. The exit code is 1 when nothing matches.

| Flag | Description |
|------|-------------|
| `--dir` | Project folder whose `components/` kdeps explain knows too (default: the current folder) |
| `--json` | Print the keys as JSON, for a script or a model that writes workflows: `file`, `path`, `type`, `description`, `values`, `default`, `required` and `keys`, and for a component `gives`, `read` and `notes` (what a step gets back from it). With no argument, every key and every input of each component |

The same keys are on the [key list](/reference/key-list) page. [`kdeps schema`](#kdeps-schema) prints them as JSON Schema for an editor, and [`kdeps info components`](/reference/cli-machine) lists the components.

## `kdeps test`

Run the `evals:` cases from `workflow.yaml` and the [`evals/` folder](/reference/workflow/testing#put-the-cases-in-a-folder) against the router of the workflow, in the process. kdeps does not bind a port.

```bash
kdeps test [PROJECT...] [flags]
```

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--fail-fast` | Stop at the first failing case | `false` |
| `--run TEXT` | Run only the cases whose name contains the text, in upper or lower case | every case |
| `--junit FILE` | Also write the results to the file as JUnit XML, for a CI server | |
| `--model NAME` | Use this model in each chat step, and change no file. To see two models next to each other, use [`kdeps compare`](#kdeps-compare) | the model of the step |
| `--step ID` | With `--model`: only this chat step gets the model | every chat step |
| `--backend NAME` | With `--model`: the backend of a model that is not in the catalog, such as `groq` | |
| `--repeat N` | Run each case this many times | `repeat:` of the case |
| `--timeout TIME` | Time for a case that sets no `timeout:`, such as `2m` | `30s` |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project | `.env` |

**Examples:**

```bash
kdeps test ./my-agent/                   # Every case in workflow.yaml
kdeps test workflow.yaml                 # Single file
kdeps test myapp.kdeps                   # Packaged workflow
kdeps test --fail-fast                   # Stop at the first failure
kdeps test --run login                   # The cases with "login" in the name
kdeps test --junit results.xml           # Also write a report for CI
kdeps test components/greeter            # The evals of a component
kdeps test --verbose                     # Also show the engine log
kdeps test agency.yaml                   # The evals of each agent
kdeps test --model ministral3 --repeat 5 # Each case 5 times with another model
```

The result of a case shows as soon as the case ends, not after the last one.

The request path is the same one a live client gets: middleware, bearer auth, route matching, executors, and `apiResponse` formatting. If a case sends no `Authorization` or `X-API-Key` header, kdeps sends it with `KDEPS_API_AUTH_TOKEN` as a bearer token. When that variable is not set, `kdeps test` makes a random token for the run. No port is bound, so the token does not leave the process. Setup matches `kdeps run`: `.j2` rendering, schema validation and environment setup. The model starts only when an eval can reach a chat step: an eval of `/health`, or one that expects a 4xx or 5xx status, needs no model.

To test a workflow with a listener, give the eval an [`event:`](/reference/workflow/testing#test-a-listener) in place of `request:`. A workflow with no `apiServer` and no evals has nothing to test: `kdeps test` prints `nothing to test` and exits 0. A workflow with `apiServer` and no evals fails and names the `evals:` list to add. On an `agency.yaml`, `kdeps test` runs the evals of each agent and names the agents whose evals fail.

**Output:**

```text
Running 2 eval(s) for my-agent

  PASS  health (200, 0s)
  FAIL  chat: expected status 200, got 500
        status: 500
        error: step calc failed: python component: python execution failed: exit status 1, stderr: Traceback (most recent call last):
                 script: line 3, in <module>
               KeyError: 'items'

1 passed, 1 failed
```

Exits `0` when every case passes and `1` when any case fails or the workflow defines no `evals:`. A failing case prints each check that failed and its status, then the error of an error response (each line indented under it), or else the first 400 bytes of the response.

When a step that can change files or run commands ran and no `KDEPS_PERMISSION_MODE` is set, a warning follows the results: the steps had [full access](/reference/safety#the-default-is-unrestricted). The first `kdeps test` of a project in a day prints the whole warning. The later ones that day print one short line, so that many runs in a row stay easy to read:

```text
Warning: Running with full access. Limit it: KDEPS_PERMISSION_MODE=workspace-write (https://kdeps.com/reference/safety).
```

Set the variable, also to `danger-full-access`, and neither line is printed.

See [Test a workflow](/workflow/testing) for the `evals:` format and assertion reference.

---

## `kdeps new`

Create a new agent, agency or component.

```bash
kdeps new [name] [flags]
```

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--template, -t` | Template to use, or the name of an agent of `kdeps search` (after 3.50.0) | `api-service` |
| `--force` | Make the project also when the folder exists. The old folder stays, with the name `NAME.bak`. kdeps 3.50.0 and older delete it, with each file in it | `false` |

**Available templates:** `api-service`, `sql-agent` (an API that stores users in its own [database](/workflow/databases), with evals), `agency`, `email-bot` (the `email_inbox` listener: a draft for each new email, after 3.50.0), `github-bot` (the `github_inbox` listener: a label and an answer for each new issue, after 3.51.0), `telegram-bot` (the `telegram_updates` listener: messages answered by an LLM that remembers each chat, sent back with the `telegram_post` connector, and evals that need no token), `whatsapp-bot` (the `whatsapp_webhook` listener: verification handshake, signed messages answered by an LLM and sent back with the `whatsapp_post` connector), `assistant` (a coding assistant: an `interactive` prompt and a `chat` with `loop:` over the file and shell tools), `component` (a `component.yaml` with one input and one `chat` on PyBot; inside a workflow directory it goes under `components/<name>/`)

**Examples:**

```bash
kdeps new my-agent                           # Uses api-service template
kdeps new my-agent --template sql-agent      # SQL agent template
kdeps new my-mail --template email-bot       # Email agent (email_inbox listener + a draft with email_send; after 3.50.0)
kdeps new my-issues --template github-bot    # GitHub agent (github_inbox listener + github_answer; after 3.51.0)
kdeps new my-bot --template telegram-bot     # Telegram bot (telegram_updates listener + telegram_post)
kdeps new my-bot --template whatsapp-bot     # WhatsApp bot (whatsapp_webhook listener + whatsapp_post)
kdeps new my-helper --template assistant     # coding assistant; then cd my-helper && kdeps
kdeps new my-agency --template agency        # agency: an entry agent (POST /api/v1/chat) that asks a helper agent
kdeps new my-tool --template component       # component; in a workflow: components/my-tool/
kdeps new my-chat --template chatgpt-clone   # a project with the files of a ready-made agent
kdeps new my-agent --force                   # the old folder my-agent is my-agent.bak then (3.50.0: deleted)
```

With the name of an agent that is no template, such as `chatgpt-clone`, `kdeps new` makes a project of that agent, so that you can change it. It takes the installed agent, or downloads it. The name is the one that you give, the version is 1.0.0, and the commands in the README are for a project folder. An agent of another registry is `OWNER/REPO/NAME`. It does not copy a paid package. See [Ready-made agents](/registry/ready-made#change-an-example).

`kdeps new` prints the folder, the commands to run next and the files to read:

```text
Created my-agent/

Next steps:
  cd my-agent
  kdeps run --dev

More: my-agent/README.md (for a coding agent: my-agent/AGENTS.md)
```

A template that needs a variable before its first run prints it between the two commands. With `--verbose`, `kdeps new` also lists the files that it wrote, and says how to build on the project with a coding agent or with `kdeps add`.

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

`.env.example` lists the variables that the template reads. Copy it to `.env` and put your values in it. `.gitignore` keeps `.env`, the databases of the project and the output of `kdeps build` out of git.

`public/index.html` is a web page on the port of the API (`webServer` in `workflow.yaml`). It asks for the API token once and keeps it in the browser: the file has no token, and the API route needs one as before. In a terminal, `kdeps run --dev` also prints a [sign-in link](/reference/security#sign-in-link-of-a-page), so you do not have to enter the token. The page shows the Markdown of an answer: headings, lists, tables, code and links. It makes each element itself, so an answer cannot add a script or a picture of its own (more in [Markdown and web pages](/workflow/markdown-html#show-the-answer-in-the-web-page-of-your-project)). If you do not want a page, delete the `webServer` block and the folder.

Every new project has an `AGENTS.md` for coding agents (Claude Code, Cursor, Codex, and others read it on their own). It tells them to use the [kdeps skill](/reference/ai-assisted-authoring) when it is installed, and lists the rules to follow without it. An `AGENTS.md` the template already has is kept.

---

## `kdeps add`

Add a step to a project. Run it in the project folder.

```bash
kdeps add http_request fetch     # call an HTTP API
kdeps add chat summarize         # ask a model
kdeps add python transform       # run a Python script
kdeps add web_search search      # search the web (DuckDuckGo, no key)
kdeps add http_request fetch --with url=https://example.com   # with its url set
kdeps add http_request fetch --before llm   # the step llm reads it, not the last step
kdeps add ../mycomp ask          # a component you wrote, from its folder
kdeps add connector crm          # a new connector to a web service of your own
kdeps add page                   # a web page with a form for each route
kdeps add widget                 # a chat button for a website (after 3.50.0)
kdeps add curl https://api.example.com/items -H 'Authorization: Bearer KEY'   # a step from a curl command
kdeps add openapi openapi.json   # the calls of an API from its OpenAPI file
```

```text
Created resources/fetch.yaml (calls the http_request component)
Added fetch to the requires: of response (resources/response.yaml), so it runs first.

Next:
  fill in the required inputs in resources/fetch.yaml: url
  read its output in response: get('fetch').body (all fields: kdeps explain http_request)
  or give it to the model, in the prompt of llm: {{ get('fetch').body }}
  kdeps validate
```

The line `read its output` has an expression that works as it is. For a component that names the fields of its result, it reads the field that a step needs most: `get('fetch').body` for `http_request`, `get('sheet').rows` for `sheet_read`. For a component whose result is text, such as `read_file`, the line is `read its output, a text, in response: get('doc')`. For another component it is `get('ID')`. When a chat step reads the new step (`--before llm`), the line says `read its output in the prompt of llm: {{ get('fetch').body }}`, because an expression in a prompt needs `{{ }}`. The line `or give it to the model` comes when one chat step runs before the last step (after 3.50.0). If you use it, [`kdeps validate --fix`](#let-kdeps-correct-a-mistake) makes the new step run before the model.

**Flags:**

| Flag | Description | Default |
|---|---|---|
| `--with NAME=VALUE` | Set an input of the component. Give the flag again for each input | none |
| `--before STEP` | The step that reads the new step | the last step (`metadata.targetActionId`) |
| `--env-file FILE` | Read the variables from this file, to see which keys are not set yet | the `.env` of the project |
| `--dir` | The project folder | `.` |

- kdeps 3.47.0 and older have no `--with`: run the command without it and set the value in the new file.
- `--with` writes the value into the new file, so the step is ready with no edit: `kdeps add http_request fetch --with url=https://example.com` gives a project that `kdeps validate` accepts, and an open `kdeps run --dev` loads it at once. The next steps then have no "fill in" line. A text input gets the value as text. An input of a different type gets the value as YAML: `--with failOnError=true`, `--with 'query={q: kdeps}'`. A name that is not an input of the component is an error that names the closest input and lists them all, and kdeps writes no file. A `chat` step has no inputs: edit its file.
- An input that the component gives a value for a new step is written with that value, not as a comment: `kdeps add http_request` writes `failOnError: true`, so an answer such as 404 stops the run at the new step. `--with failOnError=false` writes your value. See [A response that is an error](/reference/resources/http-client#a-response-that-is-an-error).
- The new step has a comment line for each optional input. A component with more than 7 inputs, such as `http_request`, has lines for the ones that most steps use, and one line `# more inputs:` with the names of the others. `kdeps add --verbose` writes a line for each (after 3.50.0).
- In a terminal, `kdeps add` asks for each required input that no `--with` sets: `url (The web address to call, such as https://api.example.com/items; Enter to set it later):`. Type the value, or press Enter to fill it in later. A script, a pipe or a coding agent gets no question.
- The Tab key completes the name of a step after `--before`, as it does for `kdeps rename` and `kdeps remove`, and the name of a component for `kdeps add`, `kdeps explain` and `kdeps info`, also one that kdeps has not downloaded yet.
- For `chat`, the next steps say `get('NAME').message.content`: the text of the answer is in `message.content`.
- The first argument is a component (one in `components/`, or a kdeps component) or `chat`. `kdeps info components` lists the names of the kdeps components, one line for each family of names (`kdeps info components --verbose` has each with its purpose, and with `not installed` for one that kdeps downloads on its first use), and `kdeps info NAME` shows how a step calls one, with the inputs that most steps use. `--verbose` shows all of them, and where kdeps runs the component (after 3.50.0).
- A name that no component has gives an error with the closest name, also for a component that is not on this computer yet: `no component named "htp_request" (did you mean "http_request"?)`. An everyday word gives the steps for that task, each with what it does: `kdeps add weather` shows `http_request` and `web_search`, and `kdeps add database` shows `sql` (after 3.50.0). `kdeps validate` gives the same help for a `component:` name in a resource file. A correct name needs no install: kdeps downloads the component the first time a project uses it.
- The first argument can also be the folder of a component you wrote (`kdeps new NAME --template component`): a path with a `/`, or starting with `.` or `~`. kdeps copies it into `components/NAME/` (leaving out `.git`) and adds a step that calls it. When `components/NAME/` is already there, kdeps uses it as it is: delete it to copy the folder again.
- `kdeps add connector NAME` writes `components/NAME/tool.yaml`, a call of a web service with a token, and a step that calls it. Edit the address, the token and the inputs in that file. See [Your own connector](/reference/resources/connectors#your-own-connector).
- `kdeps add curl` and a curl command write an `http_request` step with the same request, and put the keys in `.env`. Its own options are `--try` (send the request now and show the fields of the answer), `--id NAME`, `--before STEP` and `--dir`; all others are those of curl. With no command, it reads one from the terminal or from stdin. An option of curl that it does not know is an error, and kdeps writes no file. See [Use an API from its documentation](/workflow/use-an-api).
- `kdeps add openapi FILE|URL` lists the calls of an OpenAPI 3 or Swagger 2 file. With names of calls, it writes `components/NAME/tool.yaml` and a step for each. `--chat STEP` makes them tools of a chat step in place of steps, `--name` sets the first word of the names, and `--server` the address of the service.
- `kdeps add page [ROUTE...]` writes `public/index.html`, a web page with a form for each route, and adds `deploy.webServer` to `workflow.yaml` when it does not serve that folder. Run it again after a change of the fields: it writes only the forms. `--output public/form.html` names another file, `--replace` writes over a page that it did not make, `--feedback` lets people [rate an answer](/workflow/feedback), and `--dir` is the project folder. See [Make a web page for your agent](/workflow/web-page).
- `kdeps add widget [ROUTE]` writes `public/chat.js`, a chat button for a website that you have, and `public/chat.html`, a page to try it. It sets `public: true` for the route, and `cors.allowOrigins` to the websites of `--site`. A simple chat step gets `loop.session` and `streaming`. `--title`, `--greeting`, `--question` and `--color` set how it looks, `--output` names another file, `--replace` writes the code of the script again, and `--dir` is the project folder. New in the releases after 3.50.0: see [Put a chat button on your website](/workflow/chat-button).
- A required input that has no value is written with an empty value to fill in. `kdeps validate` fails until each one is set, and an open `kdeps run --dev` serves the last version that loaded until then. Each optional input is a comment with its description. When no input is required, the first one is written.
- The second argument is the step's `actionId` and file name. It defaults to the component name (`chat`, `chat2`, ... for chat steps).
- kdeps adds the step to the `requires:` of the workflow's `targetActionId` step, in that list's own style, and keeps the other lines of that file.
- `--before STEP` names a different reader: `kdeps add http_request fetch --before llm` adds `fetch` to the `requires:` of `llm`, so that the prompt of `llm` can read `get('fetch')`. The last step then does not require `fetch`. A name that is no step of the project is an error with the closest name and the list of the steps, and kdeps writes no file.
- A name that is not a component is an error that names the closest one.
- In an agent of an agency whose target step is inline in `workflow.yaml` (under `resources:`), kdeps adds the new step to that step's `requires:` in `workflow.yaml`.
- In an agency folder (it has `agency.yaml`), `kdeps add agent NAME` writes `agents/NAME/workflow.yaml`, adds it to the `agents:` list of `agency.yaml` (an agency with no list finds it by itself), and prints the `agent:` resource that calls it. Add steps to an agent with `--dir agents/NAME`. Any other `kdeps add` in an agency folder names its agent folders.

---

## `kdeps map`

Show how the steps of a project fit together, as a list, a diagram or a picture. Nothing runs, and no key or model is necessary. See [See how the steps fit together](/workflow/see-the-steps).

```bash
kdeps map                                # the steps of the project in this folder
kdeps map my-agency/ --output steps.svg  # a picture of an agency
kdeps map --output README.md             # a diagram in the README
kdeps map --output README.md --check     # fail when the diagram is old
```

The argument is a folder, a `workflow.yaml`, an `agency.yaml`, a `.kdeps` or `.kagency` package, or the name of an installed agent. The default is the current folder.

| Flag | Description | Default |
|---|---|---|
| `--output`, `-o` | Write this file. `.md` gets a diagram between two comment lines, and the rest of the file stays. `.svg` is a picture, `.mmd` is Mermaid text, `.json` has everything | stdout |
| `--format` | `text`, `mermaid`, `svg` or `json` | `text`, or from the name of `--output` |
| `--json` | The same as `--format json` (after 3.50.0) | `false` |
| `--check` | With `--output`: write nothing, and fail when the file is not as kdeps would write it now | `false` |

A project with a mistake shows the steps that kdeps can read, and the error below them.

---

## `kdeps copy`

Make a new agent, or a new step, from one that you have: [Make a second agent from one that you have](/workflow/copy-agent). It needs a kdeps release after 3.50.0.

```bash
kdeps copy shop shop-nl             # a second agent, with its own name and port
kdeps copy . ../shop-nl             # the same, from inside the project
kdeps copy agents/greeter agents/closer   # in an agency: one more agent
kdeps copy llm translate            # a second step like llm
kdeps copy invoice --from ../shop   # a step of another project, with what it needs
```

| Flag | Description | Default |
|---|---|---|
| `--data` | For an agent: copy its databases too | `false` |
| `--from` | For a step: take it from the project in this folder | |
| `--before` | For a step: the step that reads the new one | the last step, `metadata.targetActionId` |
| `--dir` | For a step: the project folder that gets it | `.` |

A name that is a step of this project and also a folder is the step. Write the folder as `./NAME`. [`kdeps undo`](#kdeps-undo) takes back a copy of a step. To take back a copy of an agent, delete its folder.

---

## `kdeps rename`

Rename a step of a project in every file that names it. Run it in the project folder.

In a release after 3.50.0, it also gives an agent or an agency another name, with everything that kdeps keeps for it: [Give an agent another name](/workflow/rename-agent).

```bash
kdeps rename shop store          # the agent in shop/, with its folder and its data
kdeps rename . store             # the agent of this folder
kdeps rename --from shop         # it has a new name already: get its data back
```

A step:

```bash
kdeps rename llm answer          # the step llm is now answer
```

```text
Renamed the step llm to answer in 3 files: workflow.yaml, resources/answer.yaml, resources/response.yaml
resources/llm.yaml is now resources/answer.yaml

Next:
  kdeps validate
```

- kdeps changes the `actionId` of the step, the `requires:` lists, `get('llm')` and `output('llm')` in expressions, `metadata.targetActionId`, `script:` of a chat tool, and `mock:`, `fail:`, `assert.steps` and `assert.approvals` of the tests in `workflow.yaml` and `evals/`. Every other line stays as it is.
- A file `resources/llm.yaml` gets the new name. A file with a different name keeps its name.
- A <span v-pre>`{{ }}`</span> block can read a step as a name alone: <span v-pre>`{{ fetch.body }}`</span> in place of <span v-pre>`{{ get('fetch').body }}`</span>. kdeps changes that name too. kdeps 3.47.0 and older list each such line and change none.
- A value of `apiResponse.response` with no <span v-pre>`{{ }}`</span> is an expression, so kdeps changes the name there too: `answer: fetch.body` becomes `answer: page.body`.
- kdeps lists a line as `FILE:LINE` below `Not changed` when it cannot tell if the name is the step: a value with no <span v-pre>`{{ }}`</span> around it in another place (`file: fetch.txt` can be a file), a block that has a `let fetch = ...` of its own, and a step with the name of a value of kdeps (`llm`, `python`, `exec`, `http`, `request`, `item`). Correct each of those lines yourself.
- An error names the closest step when OLD is no step of the project. A NEW that a different step has is an error too, and kdeps changes nothing.
- A name that is a step of this project and also an agent is the step. Write the folder of the agent as `./NAME`.

| Flag | Description | Default |
|---|---|---|
| `--from` | For an agent that has its new name or folder already: the name or the folder that it had before | |
| `--data` | For an agent: take the data along when another agent has the old name too | `false` |
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |

---

## `kdeps remove`

Remove a step of a project. Run it in the project folder. To remove an installed package, use [`kdeps uninstall`](/reference/cli-machine#assets-kdeps-install-update-upgrade-uninstall-list-profile).

```bash
kdeps remove fetch               # the step fetch of this project
```

```text
Removed the step fetch (resources/fetch.yaml)
Took fetch out of the requires: in resources/llm.yaml

Still names fetch. Change each by hand:
  resources/llm.yaml:26

Next:
  kdeps validate
```

- kdeps deletes the file of the step and takes the step out of every `requires:` list. A `requires:` or a `flow:` that is then empty goes too.
- kdeps does not change a line that reads the step, such as `get('fetch')` in a prompt, or a `mock:` of a test. Only you know what the line must read now, so kdeps lists each one as `FILE:LINE`.
- A file that is not committed to git keeps a copy, `resources/fetch.yaml.bak`. kdeps does not load it. To take back the whole change, run [`kdeps undo`](#kdeps-undo).
- The step that gives the answer (`metadata.targetActionId`) cannot go: set a different step there first. A step that is inline in `workflow.yaml` is yours to delete there.

| Flag | Description | Default |
|---|---|---|
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |

---

## `kdeps ask`

Ask an agent that runs, and show its answer: [Ask your agent in the terminal](/workflow/ask-your-agent). kdeps knows the address, the token and the fields. This command needs a kdeps release after 3.50.0.

```bash
kdeps ask "What can you do?"        # the agent of this folder
kdeps ask                           # a chat, or a question for each field
kdeps ask city=Paris days=3         # FIELD=VALUE
kdeps ask invoice.pdf               # a file
kdeps ask /orders/42 --json         # another route, the full answer
```

| Flag | Description | Default |
|---|---|---|
| `--agent`, `-a` | The agent to ask: a name, a port or a folder of `kdeps running` | The one of this folder, or the only one |
| `--session`, `-s` | Go on with the conversation of this name | A new one |
| `--output`, `-o` | Write the answer to this file | stdout |
| `--json` | Print the full answer of the API | `false` |
| `--curl` | Print the `curl` command of the request, and send nothing | `false` |
| `--method` | The method, for a route with more than one | The first one that fits |
| `--data` | Send this JSON as the body, or `@FILE`, in place of fields | |
| `--url` | The address of an agent on another computer. Its token is in `AGENT_TOKEN` | |

The command ends with code `1` when the agent answers with an error.

---

## `kdeps running`

Show the agents that run on this computer: [See what runs](/workflow/background#see-what-runs). It lists each `kdeps run` of your account, in a terminal or in the background.

```bash
kdeps running
kdeps running --json
```

| Flag | Description | Default |
|---|---|---|
| `--json` | Print the list as JSON, in which `status` is `running`, `starting` or `ended`. After 3.50.0; before, it was `--format` with the value `json` | `false` |

---

## `kdeps stop`

Stop an agent, and wait until its requests in progress are done: [Stop an agent](/workflow/background#stop-an-agent).

```bash
kdeps stop                          # the agent of this folder
kdeps stop my-agent                 # a name, a folder or a port of kdeps running
kdeps stop --all
```

| Flag | Description | Default |
|---|---|---|
| `--all` | Stop every agent | `false` |
| `--now` | End the requests in progress. An agent that does not answer ends after 20 seconds | `false` |

The command ends with code `1` when there is no such agent.

---

## `kdeps restart`

Start an agent in the background again with the same flags, after a change or when it ended: [Load a change](/workflow/background#load-a-change). With a mistake in the project, the agent that runs goes on as it was. This check and `--all` need a kdeps release after 3.50.0.

```bash
kdeps restart                       # the agent of this folder
kdeps restart my-agent
kdeps restart --all                 # each agent in the background, but not one that you stopped
```

---

## `kdeps logs`

Show the output of an agent that `kdeps run --background` started: [Read the output](/workflow/background#read-the-output).

```bash
kdeps logs                          # the agent of this folder
kdeps logs my-agent --follow
```

| Flag | Description | Default |
|---|---|---|
| `--lines`, `-n` | How many of the last lines to show | `50` |
| `--follow`, `-f` | Show each new line, until Ctrl+C or the end of the agent. It goes on after `kdeps restart` | `false` |

---

## `kdeps undo`

Go back to an earlier version of a project, after a change that broke it: [Go back after a change](/workflow/undo). kdeps keeps a version when `kdeps run --dev` loads a change, and before and after each command that changes the project.

```bash
kdeps undo                          # take back the last change
kdeps undo --working                # the last version that worked
kdeps undo 12                       # the version 12 of kdeps history
kdeps undo --redo                   # forward again
```

| Flag | Description | Default |
|---|---|---|
| `--redo` | Go forward again to the version that you came from | `false` |
| `--working` | Go to the last version that answered a request of `kdeps run --dev` or passed its tests | `false` |
| `--file FILE` | Change only this file of the project | all files |
| `--dry-run` | Show which files would change, and change nothing | `false` |
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |

The command ends with code `1` when there is no version to go to.

---

## `kdeps history`

Show the earlier versions of a project, and what changed since one: [See the versions](/workflow/undo#see-the-versions).

```bash
kdeps history                       # the versions, the newest first
kdeps history 12                    # what changed since version 12
kdeps history --save "good answers" # name the project as it is now
```

| Flag | Description | Default |
|---|---|---|
| `--save NAME` | Give the project as it is now this name. A version with a name stays | |
| `--json` | Print the list as JSON. After 3.50.0; before, it was `--format` with the value `json` | `false` |
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |

---

## `kdeps model`

Show or switch the model of each chat step in a project. Run it in the project folder.

```bash
kdeps model                          # show the model of each chat step in resources/
kdeps model --list                   # the local models that kdeps knows; needs no project
kdeps model mistral                  # a part of a name: shows the models that have it (after 3.50.0)
kdeps model --list qwen              # those with qwen in the name, each with its other sizes
kdeps model llama3.2                 # local llamafile: 1B, 1.1 GB, offline
kdeps model ministral3               # local llamafile: 3B, 3.2 GB, calls tools
kdeps model claude-sonnet-5-5        # cloud model from the catalog: also writes backend: anthropic
kdeps model google/gemma-4-26b-a4b-it:free  # a free OpenRouter model (kdeps model with no name prints one from the daily catalog)
kdeps model ./my-model.gguf          # a model file, or its URL
kdeps model my-model --backend groq  # a model that is not in the catalog
kdeps model pybot                    # back to the default
kdeps model llama3.2 --dry-run       # show the change and the disk and RAM check, write nothing
kdeps model --stop                   # stop the local model servers that no running agent uses; needs no project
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
- An unknown name with no `--backend` is an error. kdeps suggests a close name. Run `kdeps model --list` for the local names.
- For a local model with a size in the catalog, kdeps checks this computer. If the model needs a download, it compares the free disk of the models folder with the download size plus 1 GiB. It also compares the RAM with the model size plus 2 GiB. The RAM check is an estimate, not a measurement for each model.
- A model that does not fit gives a warning. kdeps does not refuse the model. If kdeps cannot read a value, the line says "not checked".
- `--dry-run` shows the same lines and the change to each file, and writes nothing.
- `--stop` stops each local model server in the models folder that no running agent uses, and prints `Stopped: pybot`. After an agent stops, its model server stays for 10 more seconds (see [Server lifetime](/reference/start/local-models#server-lifetime)); on Windows it keeps `kdeps.exe` in use for that time. A model that a running agent uses keeps running: the line is `Still runs, a running agent uses it: pybot` and the exit code is `1`. With nothing to stop, the line is `No local model server runs.`

| Flag | Description | Default |
|---|---|---|
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |
| `--backend` | Backend for a model that is not in the catalog | |
| `--dry-run` | Show the change and the disk and RAM check, and write nothing. After 3.50.0; before, it was `--plan` | `false` |
| `--list` | List the local models that kdeps knows by name; with a name, those that contain it | `false` |
| `--type` | With `--list`: only `llamafile` or `gguf` models | |
| `--stop` | Stop the local model servers that no running agent uses | `false` |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project | `.env` |

---

## `kdeps replay`

Run a request again, from the step that failed or that you changed: [Debug an agent on your computer](/workflow/debug#run-the-request-again). `kdeps run --dev` keeps the last 20 requests of the project for it.

```bash
kdeps replay                      # the last request, from the step that failed or changed
kdeps replay --show               # what each step returned, run nothing
kdeps replay --only summarize     # one step, such as a prompt that you work on
kdeps replay --list               # the requests, 1 is the last one
kdeps replay 3 --all              # the third one, every step
```

| Flag | Description | Default |
|---|---|---|
| `--from STEP` | Start at this step. The steps before it give what they gave before | the first step that failed or changed |
| `--only STEP` | Run this step, print what it returns and stop | |
| `--all` | Run every step again | `false` |
| `--list` | List the kept requests, and run nothing | `false` |
| `--show` | Show what came in and what each step returned, and run nothing | `false` |
| `--save NAME` | Also write the request as a test in `evals/`. The steps that do not run become its `mock:` | |
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project | `.env` |

The command ends with code `1` when a step fails, or when there is nothing to run.

---

## `kdeps feedback`

Show what people said about the answers of your agent, when `deploy.apiServer.feedback` is `true`: [Hear when an answer is wrong](/workflow/feedback).

```bash
kdeps feedback                  # the numbers, and what people said
kdeps feedback 3f2a9c           # one answer in full
kdeps feedback 3f2a9c --save "return time" --expect "30 days"
```

| Flag | Description | Default |
|---|---|---|
| `--all` | Also the good answers without a comment | `false` |
| `--since` | `today`, `month`, a number of days (`7d`) or a date (`2026-12-01`) | all |
| `--save NAME` | Write the question of ID as a test with this name in `evals/` | |
| `--expect TEXT` | With `--save`: a text that the answer must have | |
| `--remove` | Delete ID from the list | `false` |
| `--format` | `text`, `json` or `csv` | `text` |
| `--json` | The same as `--format json` (after 3.50.0) | `false` |
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`), or a `.kdeps` file | `.` |

---

## `kdeps chats`

Read the conversations that people have with your agent, when the chat step has `loop.session`: [Read what people ask your agent](/workflow/conversations). It needs a kdeps release after 3.50.0.

```bash
kdeps chats                     # the last conversations
kdeps chats 3f2a9c              # one of them in full
kdeps chats --questions         # what people ask, the most frequent first
```

| Flag | Description | Default |
|---|---|---|
| `--questions` | Only what people asked, the most frequent question first | `false` |
| `--search TEXT` | Only the conversations with this text | |
| `--follow`, `-f` | Show each new question and answer until Ctrl+C. With an ID: of that conversation | `false` |
| `--save NAME` | Write the questions of ID as a test with this name in `evals/` | |
| `--expect TEXT` | With `--save`: a text that the last answer must have | |
| `--since` | `today`, `month`, a number of days (`7d`) or a date (`2026-12-01`) | all |
| `--all` | The whole list, not only the first 20 | `false` |
| `--remove` | Delete the conversation ID | `false` |
| `--agent NAME` | Only this agent (`metadata.name`), also outside its project | |
| `--format` | `text`, `json` or `csv` | `text` |
| `--json` | The same as `--format json` (after 3.50.0) | `false` |
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |

---

## `kdeps measure`

Ask an agent that runs as more and more people at the same time, and show how long they wait: [Find out how many people your agent can serve](/workflow/how-many-people). It needs a kdeps release after 3.50.0.

```bash
kdeps measure "When are you open?"
kdeps measure --questions questions.txt --people 100
kdeps measure /quote city=Paris days=3 --within 5s
```

| Flag | Description | Default |
|---|---|---|
| `--people` | The most people at once to try, up to 1000 | `32` |
| `--within` | The longest wait for an answer that is good enough | `10s` |
| `--questions FILE` | A file with one question on each line | |
| `--yes` | Do not ask before the start: for a script | `false` |
| `--agent`, `-a` | The agent to measure: a name, a port or a folder of `kdeps running` | the one of this folder |
| `--time` | How long to send requests for each number of people | `30s` |
| `--json` | Print the results as JSON | `false` |
| `--method`, `--data`, `--url` | As for [`kdeps ask`](#kdeps-ask) | |

For each number of people it sends at most 3 requests for each person, and at least 10 in total if the time is enough. With `--url`, the [rate limit](/reference/security#rate-limiting) of the agent counts.

---

## `kdeps compare`

Run the evals of a project with two or more models, or with two versions of the project, and show the results next to each other: [Find the better model or prompt](/workflow/compare-models).

```bash
kdeps compare [MODEL...] [flags]
```

```bash
kdeps compare ministral3                  # this model and the one that you use now
kdeps compare llama3.2 claude-haiku-5-5   # these models
kdeps compare                             # your files and the last commit
kdeps compare --commit main               # your files and another branch, tag or commit
kdeps compare ministral3 --ask "Where is my parcel?"   # one question, no evals
```

| Flag | Description | Default |
|---|---|---|
| `--commit REV` | Compare your files with this commit, branch or tag | the last commit, when you name no model |
| `--with FOLDER` | Compare your files with the version of the project in this folder | |
| `--step ID` | Only this chat step gets the model | every chat step |
| `--backend NAME` | The backend of a model that is not in the catalog, such as `groq` | |
| `--ask TEXT` | Send this question in place of the evals, and show the answers. Repeat the flag for more questions. A JSON object is the whole body of the request | |
| `--run TEXT` | Run only the cases whose name contains the text | every case |
| `--repeat N` | Run each case this many times | `repeat:` of the case |
| `--timeout TIME` | Time for a case that sets no `timeout:`, such as `2m`. A question of `--ask` has 5 minutes | `30s` |
| `--answers` | Show every answer, also those of the evals that pass | `false` |
| `--json` | Print the results as JSON | `false` |
| `--dir` | Project folder (it has `workflow.yaml` and `resources/`) | `.` |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project | `.env` |

The results go to stdout, and the progress goes to stderr. The command ends with code `0` also when evals fail: to stop a CI job on a failed eval, use [`kdeps test`](#kdeps-test).

---

## `kdeps later`

Show, cancel or start the jobs that a step or a chat made with `later_add`: [Reminders and follow-ups](/workflow/later).

```bash
kdeps later                    # the jobs of this project, the next one first; elsewhere those of every workflow
kdeps later --all              # those of every workflow, also in a project folder
kdeps later cancel order-12    # it does not run
kdeps later run order-12       # it runs now, when kdeps run is on; also a job that failed
```

## `kdeps alerts`

Show what fails now in the agents of this computer, and what failed in the last 7 days: [Get a message when an agent fails](/deploy/alerts). In a project folder you see that project, elsewhere every agent.

```bash
kdeps alerts           # what fails now, since when, and the whole error
kdeps alerts --test    # send a test message to each address, and say if it arrived
```

| Flag | Description | Default |
|------|-------------|---------|
| `--test` | Send a test message to each address of `KDEPS_ALERT_TO`, and call `KDEPS_ALERT_PING` one time | |
| `--clear` | Remove what is shown, for example after you removed a listener | |
| `--all` | Every agent, also in a project folder | |
| `--env-file FILE` | Read the variables from this file in place of the `.env` of the project | `.env` |

## `kdeps approve`

Answer a step with [`approval:`](/reference/workflow/resources#approval) that waits for a person in a running `kdeps run` on this machine.

```bash
kdeps approve            # list what waits: ID, step, message, folder
kdeps approve apt-3      # the step runs
kdeps reject apt-3       # the run fails: "approval NAME: rejected"
```

When a step starts to wait, `kdeps run` prints a `Waiting for approval` line with the step and the two commands; `kdeps approve` shows the message (the log leaves it out: it can hold request data). Each `kdeps run` writes the address and token of its kdeps API to `~/.kdeps/run/api-<pid>.json` (readable only by you) and removes it when it stops; `kdeps approve` reads those files. When two runs use the same ID, the list names them `PID/ID`. In the interactive prompt, kdeps asks `Approve ...? [y/N]` in the terminal instead.

## `kdeps edit`

Open the project or one of its steps in your editor. Run it in the project folder. This needs a kdeps release after 3.50.0: in 3.50.0, `kdeps edit NAME` opens a formula.

```bash
kdeps edit                                   # workflow.yaml
kdeps edit fetch                             # the file of the step fetch
KDEPS_EDITOR=code kdeps edit fetch llm       # two steps, in VS Code
```

| Flag | Description |
|------|-------------|
| `--dir` | Project folder (default: this folder) |
| `--formula` | Open the registry entry of each package NAME |

A ready-made agent of kdeps.io is not a project of yours: `kdeps upgrade` replaces its files. Make a project of it, and edit that: `kdeps new my-chatgpt-clone --template chatgpt-clone`.

`--formula` opens a formula in the local copy of its registry (`~/.kdeps/registries/<owner>/<repo>/formulas/<name>.yaml`), and so does a name with its registry. `kdeps install` reads the changed file at once, so you can test the change. `kdeps upgrade --check` replaces the copy, so publish the change on GitHub: kdeps prints the link.

```bash
kdeps edit --formula chatgpt-clone           # a formula by name
kdeps edit acme/tools/scraper                # a formula of another registry
```

**Editor resolution:** `$KDEPS_EDITOR` > `$VISUAL` > `$EDITOR` > `vi`

## `kdeps instrument`

List, show and remove sessions recorded with [`--instrument`](/reference/recording).

```bash
kdeps run workflow.yaml --instrument=billing-bug
kdeps instrument list                   # saved sessions, newest first
kdeps instrument show billing-bug       # session.md and events.ndjson
kdeps instrument show billing-bug --trace   # also trace.log
kdeps instrument show billing-bug --steps   # each step, what it received and returned
kdeps instrument path billing-bug       # the folder
kdeps instrument remove billing-bug
```

The folder is `~/.kdeps/instrument/<name>/`. [Recording of a run](/reference/recording) has its files and events.

---

## See also

- [CLI overview](/reference/cli) - global flags, exit codes, env vars, workflows
- [Registry commands](/reference/registry/cli) - search, install, publish
- [Packaging commands](/reference/deploy/cli) - build, export
