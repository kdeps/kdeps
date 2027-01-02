# CLI reference

The `kdeps` CLI creates, runs, tests, packages, and deploys agents. All commands follow `kdeps [command] [options]`.

## Global flags

All commands support these global flags:

| Flag | Description |
|---|---|
| `--verbose` | Show the INFO lines of kdeps itself (default: WARN), each step of the start of `kdeps run`, and the log lines of each step of a request. Without this flag, the run log of `kdeps run` has one entry for each request, and the warnings and errors |
| `--debug` | Enable DEBUG-level log output with source locations |
| `--instrument[=<name>]` | Record the run as a named session in `~/.kdeps/instrument/<name>/` (prompts, model and tool calls, workflow events, every log line) for a model to debug; bare `--instrument` (or `--instrument=auto`) names it by time. See [Recording of a run](/reference/recording) and `kdeps instrument` |

### Structured logging

kdeps writes its log to stderr through the Go package `log/slog`, as lines for a person to read. Set `KDEPS_LOG_FORMAT=json` for structured JSON.

| Flag / Env | Level | Output |
|---|---|---|
| (none) | WARN | Warnings and errors of kdeps itself. The run log also shows INFO: one entry for each request (`Run completed` or `Request refused`), and the model servers |
| `--verbose` | INFO | Informational messages + above, and the run log entries of each step of a request (`Executing resource`, `Resource completed`) |
| `--debug` or `KDEPS_DEBUG=true` | DEBUG | Debug details + above |
| `KDEPS_LOG_FORMAT=json` | (any) | Structured JSON output on stderr, one object per line: kdeps's own lines and the run server's (steps, requests, model servers) |

**JSON format:**

```bash
export KDEPS_LOG_FORMAT=json
kdeps run workflow.yaml
# Output: {"time":"...","level":"WARN","msg":"experimental software",...}
#         {"time":"...","level":"INFO","msg":"Run completed","route":"POST /api/v1/chat","duration_ms":3,"request_id":"..."}
```

The startup lines (`Workflow: ...`, `Server ready!`) stay plain text on stdout; the log lines on stderr are JSON.

## Commands

| Command | Page | Description |
|---|---|---|
| `kdeps run` | [Dev commands](/reference/cli-dev#kdeps-run) | Run a workflow locally |
| `kdeps [path]` | [Dev commands](/reference/cli-dev#kdeps-path-run-a-workflow) | Run `path` or `./workflow.yaml`, as `kdeps run` |
| `kdeps validate` | [Dev commands](/reference/cli-dev#kdeps-validate) | Validate workflow config |
| `kdeps ask` | [Dev commands](/reference/cli-dev#kdeps-ask) | Ask an agent that runs, and show its answer (in a release after 3.50.0) |
| `kdeps running` | [Dev commands](/reference/cli-dev#kdeps-running) | Show the agents that run on this computer, with their addresses |
| `kdeps stop` | [Dev commands](/reference/cli-dev#kdeps-stop) | Stop an agent that runs on this computer |
| `kdeps restart` | [Dev commands](/reference/cli-dev#kdeps-restart) | Start an agent in the background again, after a change or a stop |
| `kdeps logs` | [Dev commands](/reference/cli-dev#kdeps-logs) | Show the output of an agent that runs in the background |
| `kdeps env` | [Dev commands](/reference/cli-dev#kdeps-env) | Fill in the API keys and other variables that a project needs (the questions: in a release after 3.50.0) |
| `kdeps eval` | [Dev commands](/reference/cli-dev#kdeps-eval) | Try an expression and print its result, without a project |
| `kdeps explain functions` | [Dev commands](/reference/cli-dev#kdeps-explain-functions) | List the functions of expressions, find one by a word, and show its example |
| `kdeps explain` | [Dev commands](/reference/cli-dev#kdeps-explain) | Show what a key of a workflow or a step does and the keys below it, find a key by a word, and show the inputs of a component |
| `kdeps schema` | [Dev commands](/reference/cli-dev#kdeps-schema) | Print the JSON Schema of a kdeps file, for an [editor](/reference/editors) |
| `kdeps lsp` | [Dev commands](/reference/cli-dev#kdeps-lsp) | Show the mistakes of `kdeps validate` in an [editor](/reference/editors#every-mistake-while-you-type), while you type |
| `kdeps test` | [Dev commands](/reference/cli-dev#kdeps-test) | Run the `evals:` of a workflow or a component in-process, no port bound |
| `kdeps new` | [Dev commands](/reference/cli-dev#kdeps-new) | Scaffold a new agent |
| `kdeps add` | [Dev commands](/reference/cli-dev#kdeps-add) | Add a step to a project: a component call, a chat, a `curl` command, a call of an OpenAPI file or a web page |
| `kdeps map` | [Dev commands](/reference/cli-dev#kdeps-map) | Show how the steps of a project fit together, as a list or a diagram |
| `kdeps copy` | [Dev commands](/reference/cli-dev#kdeps-copy) | Make a new agent or a new step from one that you have (in a release after 3.50.0) |
| `kdeps rename` | [Dev commands](/reference/cli-dev#kdeps-rename) | Rename a step of a project in every file that names it, or an agent with its data (an agent: in a release after 3.50.0) |
| `kdeps remove` | [Dev commands](/reference/cli-dev#kdeps-remove) | Remove a step of a project, and list what still reads it |
| `kdeps undo` | [Dev commands](/reference/cli-dev#kdeps-undo) | Go back to an earlier version of a project, after a change that broke it |
| `kdeps history` | [Dev commands](/reference/cli-dev#kdeps-history) | Show the earlier versions of a project, and what changed since one |
| `kdeps model` | [Dev commands](/reference/cli-dev#kdeps-model) | Show or switch the model of each chat step |
| `kdeps config` | [Machine commands](/reference/cli-machine#kdeps-config) | Print the setup and the settings in use, and change a setting (`--set`) |
| `kdeps usage` | [Machine commands](/reference/cli-machine#kdeps-usage) | Show the tokens and the cost of the model calls of your agents |
| `kdeps forget` | [Machine commands](/reference/cli-machine#kdeps-forget) | Find what kdeps keeps about a person, and delete it |
| `kdeps clean` | [Machine commands](/reference/cli-machine#kdeps-clean) | Show what kdeps keeps on this computer, and remove what you name |
| `kdeps backup` / `kdeps restore` | [Machine commands](/reference/cli-machine#kdeps-backup) | Write your settings, secrets, agents and notes to one file, and put them back |
| `kdeps edit` | [Dev commands](/reference/cli-dev#kdeps-edit) | Open the project or a step in your editor (after 3.50.0) |
| `kdeps secret` | [Machine commands](/reference/cli-machine#kdeps-secret) | Set, list, remove and edit secrets in the encrypted vault |
| `kdeps compare` | [Dev commands](/reference/cli-dev#kdeps-compare) | Compare models, or your changes with the last commit, on the tests of a project |
| `kdeps replay` | [Dev commands](/reference/cli-dev#kdeps-replay) | Run a request again, from the step that failed or that you changed |
| `kdeps feedback` | [Dev commands](/reference/cli-dev#kdeps-feedback) | Show what people said about the answers of your agent |
| `kdeps chats` | [Dev commands](/reference/cli-dev#kdeps-chats) | Read the conversations that people have with your agent (in a release after 3.50.0) |
| `kdeps measure` | [Dev commands](/reference/cli-dev#kdeps-measure) | Find out how many people your agent can serve at once (in a release after 3.50.0) |
| `kdeps later` | [Dev commands](/reference/cli-dev#kdeps-later) | Show, cancel or run the reminders and jobs that wait for their time |
| `kdeps alerts` | [Dev commands](/reference/cli-dev#kdeps-alerts) | Show what fails in your running agents, and try the messages about it. |
| `kdeps approve` / `kdeps reject` | [Dev commands](/reference/cli-dev#kdeps-approve) | List the steps that wait for a person, and approve or reject one |
| `kdeps commands` | [Machine commands](/reference/cli-machine#kdeps-commands) | List the names of the commands by task; `kdeps commands WORD` finds one by a word |
| `kdeps completion` | [Machine commands](/reference/cli-machine#kdeps-completion) | Print the script that makes Tab complete commands, flags and names in bash, zsh, fish or PowerShell |
| `kdeps doctor` | [Machine commands](/reference/cli-machine#kdeps-doctor) | System health checks |
| `kdeps telemetry [on\|off]` | [Machine commands](/reference/cli-machine#kdeps-telemetry) | Show or change whether kdeps sends anonymous usage reports to kdeps.io |
| `kdeps instrument` | [Dev commands](/reference/cli-dev#kdeps-instrument) | List, show and remove sessions recorded with `--instrument` |
| `kdeps upgrade --self` | [Machine commands](/reference/cli-machine#kdeps-upgrade) | Check for and install a newer kdeps release |
| `kdeps install/upgrade/uninstall/list` | [Machine commands](/reference/cli-machine#assets-kdeps-install-update-upgrade-uninstall-list-profile) | Install, update or remove harness, tool definitions, recipes, model registries and templates; `kdeps list <shelf>` filters by shelf; `kdeps install --profile list` picks what is installed |
| `kdeps model --list` | [Machine commands](/reference/cli-machine#kdeps-llamafile) | List the local models that kdeps knows by name |
| `kdeps knowledge` | [Machine commands](/reference/cli-machine#kdeps-knowledge) | Knowledge vault: `init`, `add`, `move`, `build`, `check`, `recall`, `report` |
| `kdeps install/search/info/verify/mirror` | [Registry commands](/reference/registry/cli) | Search, install, publish packages (and the assets above) |
| `kdeps store buy` | [Registry commands](/reference/registry/cli#paid-packages) | Show the price of a paid package and the page on kdeps.io to buy it |
| `kdeps store activate` / `kdeps store deactivate` | [Registry commands](/reference/registry/cli#paid-packages) | Save or remove the license key of your paid packages |
| `kdeps store license` | [Registry commands](/reference/registry/cli#paid-packages) | Show what your license key covers |
| `kdeps store trust` | [Registry commands](/reference/registry/cli#what-a-paid-package-can-do) | Let a package that you bought run without asking before each step that can change something |
| `kdeps publish` | [Share](/registry/#share-your-own-agent), [sell](/registry/sell) | Share a package: free from a GitHub release, or paid with a price |
| `kdeps store seller` | [Sell your agent](/registry/sell) | Sign in as a seller, and show your sales, balance and payouts |
| `kdeps run NAME` | [Registry commands](/reference/registry/cli#what-kdeps-installs) | Run an installed agent by name |
| `kdeps build --to package` | [Packaging commands](/reference/deploy/cli#kdeps-bundle-package) | Make one file of a project |
| `kdeps build` | [Packaging commands](/reference/deploy/cli#kdeps-bundle-build) | Build Docker image |
| `kdeps build --to binary` | [Packaging commands](/reference/deploy/cli#kdeps-bundle-prepackage) | Make a program that runs with no kdeps installed |
| `kdeps build --to iso` | [Packaging commands](/reference/deploy/cli#kdeps-export-iso) | Export bootable image |
| `kdeps build --to k8s` | [Packaging commands](/reference/deploy/cli#kdeps-export-k8s) | Generate Kubernetes manifests |
| `kdeps export openapi` | [Packaging commands](/reference/deploy/cli#kdeps-export-openapi) | Write an OpenAPI file for the API routes |
| `kdeps export ci` | [Packaging commands](/reference/deploy/cli#kdeps-export-ci) | Write the file that checks and tests a project on GitHub or GitLab |
| `kdeps export action` | [Packaging commands](/reference/deploy/cli#kdeps-export-action) | Write the file with which GitHub runs an agent for each new issue |
| `kdeps export mcp` | [Packaging commands](/reference/deploy/cli#kdeps-export-mcp) | Connect an agent to Claude, Cursor, VS Code or Codex as a tool |
| `kdeps model-server` | [Model server commands](/reference/llm-server/cli) | Run or ship a server that answers model calls |
| `kdeps worker` | [Subagents](/reference/agent-loop/subagent#subagents-on-other-computers) | Run subagents here for a chat on another computer |

### Names that changed

kdeps 3.47 gave these commands a new name, and does not have the old ones. An old name fails and prints the new one. Change each script that calls an old name.

| Old | New |
|---|---|
| `bundle build` | `kdeps build` |
| `bundle package`, `bundle prepackage` | `kdeps build --to package`, `kdeps build --to binary` |
| `export iso`, `export k8s` | `kdeps build --to iso`, `kdeps build --to k8s` |
| `exec NAME` | `kdeps run NAME` |
| `update` | `kdeps upgrade --check` |
| `--upgrade` | `kdeps upgrade --self` |
| `create` | `kdeps publish` |
| `llm`, `llm list` | `kdeps model-server`, `kdeps model-server engines` |
| `llamafile list`, `llm models` | `kdeps model --list` |
| `login`, `logout` | `kdeps store activate`, `kdeps store deactivate` |
| `buy`, `license`, `seller` | `kdeps store buy`, `kdeps store license`, `kdeps store seller` |

The release after 3.50.0 gives six more a new name. kdeps 3.50.0 and older have only the old ones.

| Old | New |
|---|---|
| `verify` | `kdeps publish --check` |
| `functions`, `functions WORD` | `kdeps explain functions`, `kdeps explain functions WORD` |
| `profile NAME`, `profile` | `kdeps install --profile NAME`, `kdeps install --profile list` |
| `trust NAME` | `kdeps store trust NAME` |
| `token grant SCOPE`, `token list`, `token revoke ID` | `kdeps allow SCOPE`, `kdeps allow`, `kdeps allow --remove ID` |
| `secret rm`, `instrument rm` | `kdeps secret remove`, `kdeps instrument remove` |

## Command workflow

### Typical development flow

```bash
# 1. Create new agent
kdeps new my-agent

# 2. Validate configuration
cd my-agent
kdeps validate workflow.yaml

# 3. Run the workflow's tests in-process
kdeps test

# 4. Run locally with hot reload (an error response names its cause)
kdeps run workflow.yaml --dev

# 5. Package for deployment
kdeps build --to package . --output dist/

# 6. Build Docker image (optional)
kdeps build dist/my-agent-1.0.0.kdeps --tag my-agent:latest
```

### Production deployment flow

```bash
# 1. Validate before packaging
kdeps validate workflow.yaml

# 2. Run the workflow's tests
kdeps test

# 3. Package workflow
kdeps build --to package . --output dist/

# 4. Build Docker image
kdeps build dist/my-agent-1.0.0.kdeps \
  --tag registry.com/my-agent:v1.0.0 \
  --gpu cuda

# 5. Push to registry
docker push registry.com/my-agent:v1.0.0
```

### Kubernetes deployment flow

```bash
# 1. Build Docker image
kdeps build . --tag registry.com/my-agent:v1.0.0
docker push registry.com/my-agent:v1.0.0

# 2. Generate Kubernetes manifests
kdeps build --to k8s . \
  --image registry.com/my-agent:v1.0.0 \
  --output k8s.yaml

# 3. Deploy to cluster
kubectl apply -f k8s.yaml
```

Without `deploy.scale` in `workflow.yaml`, the file holds a Knative Service, so the cluster needs Knative Serving. See [Scale to zero](/reference/deploy/kubernetes#scale-to-zero).

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Success. A `kdeps validate` with warnings only is also `0` |
| `1` | An error: a file that does not validate, a test case that fails, a run that cannot start, a command that kdeps does not know |

`kdeps doctor` gives `1` when a check has the FAIL status. A script can thus use `kdeps validate && kdeps test` as a gate.

`TestExitCodeContract` in `exit_codes_test.go` checks these codes on each change: help, an unknown command, and `kdeps validate` of a valid and of a broken project.

## Environment variables

A variable in the shell has priority over the [`.env` file of the project](/reference/workflow/configuration#the-project-env-file), and `.env` has priority over `~/.kdeps/config.yaml`. `kdeps config` shows each setting and where its value comes from.

| Variable | Description |
|---|---|
| `KDEPS_API_AUTH_TOKEN` | The token that a client sends to the API server (`Authorization: Bearer ...`). In place of `api_auth_token` in config.yaml. `kdeps config --token` prints it |
| `KDEPS_BIND_PORT` | The port of the server, in place of the port in `workflow.yaml` and of `--port` |
| `KDEPS_BIND_HOST` | The address of the server, for example `127.0.0.1`, in place of the address in `workflow.yaml`. Also for a webhook whose `addr` names no host |
| `KDEPS_ALLOWED_HOSTS` | The only hosts that the steps can connect to, with commas between them. See [Allowed hosts](/reference/workflow/configuration#allowed-hosts) |
| `KDEPS_CONFIG_PATH` | A config file to read in place of `~/.kdeps/config.yaml` |
| `KDEPS_DEFAULT_BACKEND` | The LLM backend, in place of `llm.backend` in config.yaml |
| `KDEPS_LLM_BASE_URL` | The address of the backend, in place of `llm.base_url` |
| `KDEPS_LLM_MODELS` | The models, with commas between them, in place of `llm.models` |
| `KDEPS_MODELS_DIR` | Where kdeps keeps local models. Default: `~/.kdeps/models` |
| `KDEPS_SECRET_<NAME>` | The value of `secret('NAME')`. It has priority over the vault |
| `KDEPS_KNOWLEDGE_VAULT` | The folder of the knowledge vault, in place of `knowledge.vault` |
| `KDEPS_FILE_PATH` | The file to process for a file input source, when `--file` is not given |
| `KDEPS_YES` | Set `1` to answer yes to a question of kdeps, such as a model download or `kdeps upgrade --self`, when there is no terminal |
| `KDEPS_DEBUG` | Set `true` to enable debug logging (equivalent to `--debug`). Only the value `true` works |
| `KDEPS_LLM_PRICES` | Prices of the models as JSON, as `llm.prices` in config.yaml. See [Usage and cost](/workflow/usage#prices) |
| `KDEPS_ALERT_TO` | Who [hears that an agent fails](/deploy/alerts): email addresses and webhook URLs, with a comma between them. Also `alerts.to` in `config.yaml` |
| `KDEPS_ALERT_PING` | A URL that `kdeps run` calls each 5 minutes, [for a monitor](/deploy/alerts#when-the-whole-computer-is-off). Also `alerts.ping` in `config.yaml` |
| `KDEPS_USAGE_DIR` | Folder of the history of `kdeps usage`. Default: `~/.kdeps/usage`; `off` keeps none |
| `KDEPS_TELEMETRY` | `off` sends no [usage report](/privacy#usage-reports) from this process, also when you turned the reports on. `on` sends them, also from a CI server |
| `KDEPS_TELEMETRY_URL` | Another address for the usage reports than `https://kdeps.io/api/v1/telemetry` |
| `DO_NOT_TRACK` | Set `1` to send no usage report. It has priority over `KDEPS_TELEMETRY` |
| `KDEPS_LOG_FORMAT` | Set `json` for structured JSON log output |
| `KDEPS_EDITOR` | Editor for `kdeps edit` and `kdeps config --edit` (overrides `VISUAL`/`EDITOR`) |
| `KDEPS_VAULT_PASSWORD` | The password of the secrets vault (`secrets.age`) |
| `KDEPS_VAULT_PASSWORD_FILE` | A file whose first line is the vault password |
| `KDEPS_PYTHON_VERSION` | Global Python version (e.g., `3.12`) |
| `KDEPS_OFFLINE_MODE` | Set `true` to download no models and no GitHub skills. PyBot can still come from the mirror in `KDEPS_REGISTRY_MIRROR`. A call to a model provider still goes out |
| `KDEPS_KEEP_REQUESTS` | `false`: `kdeps run --dev` keeps no requests for [`kdeps replay`](/workflow/debug#where-the-requests-are) |
| `KDEPS_KEEP_VERSIONS` | `false`: kdeps keeps no versions of your projects for [`kdeps undo`](/workflow/undo#where-the-versions-are) |
| `KDEPS_ENV_FILE` | A file to read in place of the `.env` of the project, as `--env-file` does |
| `KDEPS_LLM_OVERRIDE_URL` | An OpenAI-compatible endpoint that gets all model calls from workflow chat resources and agent sessions, for all backends and models. kdeps does not download or start a local model, and you do not need an API key. Use it to test workflows and agents against a stub or mock server (CI, offline). Give the address without `/v1`: kdeps adds `/v1/chat/completions` |
| `KDEPS_PERMISSION_MODE` | `read-only`, `workspace-write`, `danger-full-access`, or `ask` (a person approves each call that changes state). Unset is `danger-full-access`. Another value stops `kdeps run` and `kdeps validate` |
| `KDEPS_WORKER_KEY` | The key of `kdeps worker`, the same on the workers and on the computer with the chat |
| `KDEPS_ASK_JUDGE` | `jev`: in ask mode, JEV judges each call first, and a person is asked only when JEV is unsure (needs `TYPESAFE_API_KEY`). `off` or `none` turns it off |
| `KDEPS_ASK_JUDGE_MIN_CONFIDENCE` | the JEV confidence that lets a call run without asking, from 0 to 1 (default 0.9) |
| `OLLAMA_HOST` | Ollama server URL |
| `TZ` | Timezone applied to all workflow runs |
| `KDEPS_CHAT_TIMEOUT` | Default timeout for LLM chat resources (see [Built-in time limits](/reference/advanced-config#built-in-time-limits)). Agent-loop internal calls (compaction, judging) use a 10m default instead, and this variable caps them when set |
| `KDEPS_HTTP_TIMEOUT` | Default timeout for HTTP requests |
| `KDEPS_PYTHON_TIMEOUT` | Default timeout for Python resources |
| `KDEPS_EXEC_TIMEOUT` | Default timeout for the exec component |
| `KDEPS_SQL_TIMEOUT` | Default timeout for SQL resources |
| `KDEPS_ON_ERROR_ACTION` | Default error action: `fail`, `continue`, `retry` |
| `KDEPS_ON_ERROR_MAX_RETRIES` | Default max retries for `retry` action |
| `KDEPS_ON_ERROR_RETRY_DELAY` | Default delay between retries |
| `KDEPS_ASSETS_URL` | Where `kdeps install` and `kdeps upgrade` download assets from (a mirror laid out like `assets/` in kdeps/packages); `off` disables asset downloads |
| `KDEPS_REGISTRY_MIRROR` | A folder or URL written by `kdeps mirror`; registries, packages, assets and PyBot come from it (offline and air-gapped installs) |
| `KDEPS_REQUIRE_SIGNED` | `1` or `true`: install only formulas with a signature by a key in `registry_keys` (see [Signed formulas](/reference/registry/cli#signed-formulas)) |
| `KDEPS_KEY` | The license key of your paid packages, in place of the file that `kdeps store activate` writes. Use it in CI. See [Paid packages](/reference/registry/cli#paid-packages) |
| `KDEPS_SELLER_TOKEN` | The token of a seller of paid packages, in place of the file that `kdeps store seller login` writes. See [Selling a package](/reference/registry/cli#selling-a-package) |
| `KDEPS_MARKET_URL` | The address of the marketplace that sells paid packages. `kdeps install` also reads [the list of hidden packages](/reference/registry/cli#packages-that-kdeps-hid) from it. Default: `https://kdeps.io` |
| `KDEPS_ASSETS_DIR` | Where downloaded assets and `lock.json` live (default `~/.kdeps/assets`) |
| `KDEPS_ASSETS_SRC` | A directory laid out like `assets/` in the kdeps repo, loaded under the store; to develop assets. Set empty to turn off the automatic checkout fallback |
| `KDEPS_PROFILE` | Install profile for a first run without a terminal: `minimum`, `workflows`, `agent`, `deploy`, `full`, or a comma-separated list of sets and `set/name` items; unset installs only the sets the command loads |

## Tips

- Use `--dev` flag for hot reload during development
- Turn on [Tab completion](/reference/start/installation#tab-completion) to see the names that a command takes
- Use `--debug` flag to troubleshoot issues
- Validate frequently with `kdeps validate`
- Always validate before you package: `kdeps validate workflow.yaml`
- Use `--gpu cuda` for GPU workloads
- Tag images with version numbers: `--tag my-agent:v1.0.0`

## See also

- [Dev commands](/reference/cli-dev) - run, validate, test, new, add, undo
- [Registry commands](/reference/registry/cli) - search, install, publish
- [Packaging commands](/reference/deploy/cli) - build, export
- [Installation](/start/installation)
