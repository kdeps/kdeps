# Advanced configuration

This reference covers security, rate limiting, trusted proxies, resource output caps, and other server-level settings that live in `workflow.yaml` under `deploy:`.

## Find it on this page

| You want to | Go to |
|---|---|
| Read the method, path or IP address of a request | [Request object](#request-object) |
| Set the time zone, Python packages or system packages of an agent | [Agent settings](#agent-settings) |
| Give a database a name and use it in SQL steps | [SQL connections](#sql-connections) |
| Get the real IP address of the caller behind a proxy | [Trusted proxies](#trusted-proxies) |
| Give values to a workflow through the environment | [Environment variables](#environment-variables) |
| Send traces to an OpenTelemetry collector | [OpenTelemetry traces](#opentelemetry-traces) |
| Use one route for many resources | [Multiple route definitions](#multiple-route-definitions) |
| Set a default timeout, retry or `onError` for all steps | [Global defaults](#global-defaults-defaults-resource-defaults) |
| Use kdeps behind a company proxy | [Company network](#company-network-network) |

## Request object

The `request` object provides access to HTTP request metadata in expressions.

### Available properties

| Property | Type | Description |
|----------|------|-------------|
| `request.method` | string | HTTP method (GET, POST, etc.) |
| `request.path` | string | Request path |
| `request.url` | string | The whole address of the request as the caller wrote it |
| `request.baseUrl` | string | The scheme and the host of that address, such as `https://agent.example.com` |
| `request.IP` | string | Client IP address |
| `request.ID` | string | Unique request ID. It is the `requestID` of the response and the `X-Request-ID` header. |
| `sessionId` | string | Session ID (if sessions enabled) |

### Usage examples

```yaml
# resources/log-request.yaml
actionId: logRequest
before:
  # Access request metadata
  - set('method', request.method)
  - set('path', request.path)
  - set('clientIp', request.IP)
  - set('requestId', request.ID)
  - set('session', info('sessionId'))

  # Build log entry
  - |
    set('logEntry', json({
      "timestamp": info('timestamp'),
      "method": get('method'),
      "path": get('path'),
      "ip": get('clientIp'),
      "requestId": get('requestId')
    }))
```

### Request-based routing

```yaml
# resources/example.yaml
validations:
  skip:
    # Different behavior based on request method. kdeps evaluates skip before
    # it runs before:, so use the request here, not a value from set().
    - request.method != 'POST'
```

### Logging and auditing

<div v-pre>

```yaml
# resources/example.yaml
component:
  name: sql
  with:
    connectionName: logs
    queries:
      - query: |
          INSERT INTO audit_log (request_id, method, path, ip, session_id, timestamp)
          VALUES (?, ?, ?, ?, ?, NOW())
        params:
          - "{{ request.ID }}"
          - "{{ request.method }}"
          - "{{ request.path }}"
          - "{{ request.IP }}"
          - "{{ info('sessionId') }}"
```

</div>

## Agent settings

The `runtime` section configures the runtime environment.

### Complete reference

```yaml
# workflow.yaml
deploy:
  runtime:
    # Timezone
    timezone: "America/New_York"

    # Python Configuration
    pythonVersion: "3.11"
    pythonPackages:
      - numpy==1.26.0
      - pandas>=2.0.0
      - requests
    requirementsFile: "requirements.txt"

    # System Packages
    osPackages:
      - ffmpeg
      - imagemagick
      - libpq-dev
      - libxml2-dev

    # Docker Configuration
    baseOS: "ubuntu"  # alpine or ubuntu

    # Environment
    env:
      LOG_LEVEL: info   # the value as written: no ${...}, no keys
```

### Field descriptions

#### Python settings

| Field | Description |
|-------|-------------|
| `pythonVersion` | Python version (e.g., "3.11", "3.12") |
| `pythonPackages` | List of pip packages for the `python` component, also installed into the built image |
| `requirementsFile` | Path to requirements.txt |

A script that runs through the [`python` component](/workflow/resources/python) uses `pythonVersion`, `pythonPackages`, and `requirementsFile`. A call that sets its own `packages:` gets only those packages.

#### System packages

| Field | Description |
|-------|-------------|
| `osPackages` | System packages in the built image, installed with apt or apk |

#### Docker settings

| Field | Description |
|-------|-------------|
| `baseOS` | Base Docker image OS (`alpine`, `ubuntu`) |
| `installOllama` | Force/suppress Ollama installation in Docker image (default: off - chat resources use the llamafile file backend) |

> You set the LLM model on each resource, in `model:` under `chat:`. You configure the backend, base URL, and API keys in `~/.kdeps/config.yaml`. See [LLM backends](/workflow/resources/llm-backends).

#### Environment

| Field | Description |
|-------|-------------|
| `args` | Build-time arguments |
| `env` | Runtime environment variables |

## SQL connections

SQL connection strings (DSNs) live in `~/.kdeps/config.yaml` - never in `workflow.yaml`, which is version-controlled.

### Configuration

`~/.kdeps/config.yaml` - credentials (machine-local, never committed):

```yaml
sql_connections:
  primary:                    # the name a resource's connectionName refers to
    connection: "postgres://user:pass@localhost:5432/mydb?sslmode=disable"
  analytics:
    connection: "mysql://analyst:pass@analytics-db:3306/analytics"
  cache:
    connection: "sqlite://./cache.db"
```

The [`sql` component](/workflow/resources/sql) opens one connection per call. There is no pool to configure.

### Using named connections

<div v-pre>

```yaml
# resources/example.yaml
component:
  name: sql
  with:
    connectionName: primary  # Reference by name -- must match key in sql_connections in ~/.kdeps/config.yaml
    queries:
      - query: "SELECT * FROM users WHERE id = ?"
        params:
          - "{{ get('userId') }}"
```

</div>

## Trusted proxies

Configure trusted proxies for accurate client IP detection behind load balancers. kdeps ignores `X-Forwarded-For` and `X-Real-IP` unless the direct peer matches an entry in this list.

### API server

```yaml
# workflow.yaml
deploy:
  apiServer:
    hostIp: "0.0.0.0"
    portNum: 16395
    trustedProxies:
      - "10.0.0.0/8"
      - "172.16.0.0/12"
      - "192.168.0.0/16"
```

### Web server

```yaml
# workflow.yaml
deploy:
  webServer:
    hostIp: "0.0.0.0"
    portNum: 16395
    trustedProxies:
      - "127.0.0.1"
      - "10.0.0.1"
```

## Environment variables

### In `workflow.yaml`

`deploy.runtime.env` sets default values. kdeps does not expand `${...}` in them, and `kdeps build` rejects a value that contains `$`, `"`, `\` or a backtick.

```yaml
# workflow.yaml
deploy:
  runtime:
    env:
      LOG_LEVEL: info   # literal default; an env var with the same name wins
```

A variable that is already set wins: the shell for `kdeps run`, `docker run -e LOG_LEVEL=debug` for an image. Keep API keys out of `workflow.yaml`: put them in the vault and read them with `secret('NAME')`. See [Secrets](/reference/workflow/secrets).

### In `~/.kdeps/config.yaml`

kdeps expands `${NAME}` from the environment and `${secret:NAME}` from `~/.kdeps/secrets.age` when it reads the file. `${NAME:-default}` is not supported here. A top-level `secrets:` map holds values for `secret('NAME')` that need no vault password; `secret('NAME')` looks in the project vault, then this map, then `~/.kdeps/secrets.age`. See [Secrets](/reference/workflow/secrets#where-secret-name-looks).

```yaml
# ~/.kdeps/config.yaml
sql_connections:
  primary:
    connection: "postgres://${POSTGRES_USER}:${secret:postgres_password}@${POSTGRES_HOST}:5432/${POSTGRES_DB}"
```

## OpenTelemetry traces

kdeps exports each run as an OpenTelemetry trace when an OTLP endpoint is set. The trace has one `workflow <name>` span, with a `step <actionId>` span for each step that ran. Without the variable, kdeps exports nothing. `kdeps run` prints the endpoint after `Traces:`, and a warning when it cannot send the traces. The endpoint must start with `http://` or `https://`.

```bash
OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:4318 \
OTEL_SERVICE_NAME=deploy-agent \
  kdeps run workflow.yaml          # OTLP over HTTP; default service name: kdeps
```

| Attribute | Span | Value |
|-----------|------|-------|
| `kdeps.workflow` | workflow | the workflow name |
| `kdeps.run.id` | workflow | the run id (a webhook run id, or the request id) |
| `kdeps.run.waiting` | workflow | `true` when the run waits for an approval |
| `kdeps.step`, `kdeps.step.type` | step | the action id and the resource type |
| `gen_ai.request.model` | step | the model of the step's last model call |
| `gen_ai.usage.input_tokens`, `gen_ai.usage.output_tokens` | step | the tokens of all model calls of the step |
| `kdeps.usage.cost_usd` | step | the cost, when the models have a [price](/workflow/usage#prices) |
| `kdeps.failure.class` | step | the failure class of a failed step |

A failed step and a failed run have the status `Error` with the error message. The other `OTEL_EXPORTER_OTLP_*` variables (headers, traces endpoint) apply as the OpenTelemetry SDK reads them.

## Multiple route definitions

Define multiple routes with different methods and paths.

```yaml
# workflow.yaml
deploy:
  apiServer:
    portNum: 16395
    routes:
      # Chat endpoint
      - path: /api/v1/chat
        methods: [POST]

      # Search endpoint
      - path: /api/v1/search
        methods: [GET, POST]

      # CRUD operations
      - path: /api/v1/users
        methods: [GET, POST]
      - path: /api/v1/users/:id
        methods: [GET, PUT, DELETE]
```

`/health` needs no route: kdeps answers it, with no token.

## Security

Auth, rate limiting, TLS (static certs or Let's Encrypt custom domains), body size cap, concurrency limits, and resource output caps. See [Security reference](/reference/security) for the full documentation.

## Company network (`network`)

`network` in `~/.kdeps/config.yaml` is for a computer that reaches the internet through a proxy. It counts for kdeps and for the programs that kdeps starts.

```yaml
# ~/.kdeps/config.yaml
network:
  proxy: http://proxy.example.com:8080   # sets HTTPS_PROXY and HTTP_PROXY
  no_proxy: .example.com,10.0.0.0/8      # sets NO_PROXY (hosts to reach without the proxy)
  ca_file: ~/example-root-ca.pem         # sets KDEPS_CA_FILE (root certificate of the company, PEM or DER)
```

A variable of the shell or of the `.env` file has priority over the file. `resource_defaults.http.proxy` is for `http_request` only. The steps are in [Company network](/workflow/company-network).

## Global defaults (`defaults`, `resource_defaults`)

`~/.kdeps/config.yaml` can set two types of global default. kdeps applies them
when a workflow does not set the same field. Edit the file with
[`kdeps config --edit`](/reference/cli-machine#kdeps-config), or change one value
with `kdeps config --set NAME=VALUE`. `kdeps config` shows the settings in use. [`kdeps doctor`](/reference/cli-machine#kdeps-doctor)
checks it (and Ollama, Python, and installed agents) before you run.

```yaml
# ~/.kdeps/config.yaml
defaults:
  timezone: "America/New_York"   # sets TZ env var for every agent
  python_version: "3.12"         # sets KDEPS_PYTHON_VERSION
  offline_mode: false            # sets KDEPS_OFFLINE_MODE (true: download no models)
  allowed_hosts: [api.openai.com]  # sets KDEPS_ALLOWED_HOSTS (the only hosts that agents connect to; [] = this computer)
  permission_mode: ask           # sets KDEPS_PERMISSION_MODE (tool calls; default danger-full-access)
  ask_judge: jev                 # sets KDEPS_ASK_JUDGE (in ask mode, JEV answers first)
  ask_judge_min_confidence: 0.9  # sets KDEPS_ASK_JUDGE_MIN_CONFIDENCE

resource_defaults:               # applied to every resource of that type
  chat:
    timeout: 60s                 # hard stop per LLM call
    context_length: 8192
    streaming: false
    max_output_bytes: 1048576
  http:
    timeout: 30s
    follow_redirects: true
    retry_max_attempts: 3
    retry_backoff: 1s
    max_response_bytes: 10485760
  python:
    timeout: 60s
    max_output_bytes: 1048576
  exec:
    timeout: 30s
    max_output_bytes: 1048576
  sql:
    timeout: 30s
    max_rows: 1000
  onError:
    action: fail                 # fail | continue | retry
    max_retries: 3
    retry_delay: 1s
```

`defaults` has the same fields as the `runtime` of a workflow (timezone, Python
version). `resource_defaults` has the same fields that a resource sets on
itself (for example, the `timeout:` of a `chat:` resource). You can override
both on each resource in `workflow.yaml`. `workflow.yaml` always has priority
over the global default. A variable of the shell or of `.env`, for example
`KDEPS_HTTP_TIMEOUT`, has priority over `config.yaml`.

A duration is a value such as `30s`, `5m` or `1h`. A number with no unit is
seconds, as in the `timeout:` of a step.

### Built-in time limits

These are the limits of kdeps when no file and no variable sets one. Other pages link to this table.

| What | Limit | Change it for one step | Change it for all |
|---|---|---|---|
| A model call (`chat`) | 60s | `model.timeout` | `resource_defaults.chat.timeout`, `KDEPS_CHAT_TIMEOUT` |
| An HTTP request | 30s | `timeout` | `resource_defaults.http.timeout`, `KDEPS_HTTP_TIMEOUT` |
| A Python script | 60s | `timeout` | `resource_defaults.python.timeout`, `KDEPS_PYTHON_TIMEOUT` |
| A command (`exec`) | 30s | `timeout` | `resource_defaults.exec.timeout`, `KDEPS_EXEC_TIMEOUT` |
| An SQL statement | 30s | `timeout` | `resource_defaults.sql.timeout`, `KDEPS_SQL_TIMEOUT` |
| A step that waits for a person (`approval:`) | 24h | `approval.timeout` | - |
| A whole run | no limit | - | [`deploy.limits.timeout`](/reference/workflow/configuration#run-limits) |
| Runs in progress when kdeps stops | 60s | - | `deploy.limits.drain` |
| A workflow with no request | Stops after 5m, and starts again with the next request | - | `deploy.scale` |

### Default retries for `http_request`

`resource_defaults.http.retry_max_attempts` repeats a request that got no
response, or a status in `retry_on` (for example `"429,500-599"`; default: 429 and each 5xx). It is the
number of attempts, the first included. A `retry:` block on the step has
priority, and `retry: {maxAttempts: 1}` turns the default off for one step.

The default does not repeat a `POST` or a `PATCH`, because the server can have
done the work of the request that failed. Set `retry:` on the step when the
request may run again.

### Default `onError`

`resource_defaults.onError` applies to each step of a workflow that has no
[`onError:`](/reference/workflow/error-handling) of its own:

- `retry` repeats the step, up to `max_retries` attempts in total. A step that
  calls an agent is not repeated, because the steps of that agent repeat.
- `continue` goes on with the next step. The output of the failed step is an
  object that describes the error.
- `fail` stops the run. This is what kdeps does with no default.

The default does not apply to an `apiResponse` step, to the steps inside a
component, or to a refusal: a request that does not pass `validations:`, an
approval that got a no, or a step that the permission mode denies. A step that
must run one time only, for example a payment, needs its own
`onError: {action: fail}`.

When a step has `onError: {action: retry}` without `maxRetries` or
`retryDelay`, it takes these values from `resource_defaults.onError`. Without
them, it makes 3 attempts and does not wait between them.

A default `onError` and an HTTP retry multiply: 3 attempts of each make up to
9 requests.

kdeps validates the configuration when it loads. It writes warnings to stderr
for unknown keys, missing API keys, and values that it does not accept, also in
the profiles of `agents:`. `kdeps doctor` lists all of them. It also writes a
warning for agent profiles under `agents:` that do not match the `name:` under
`metadata:` of an installed workflow.

## Subagent

The subagent channel is the model for knowledge-graph extraction, judges, and the `subagent` tool. Empty or `current` uses the chat's model.

```yaml
# ~/.kdeps/config.yaml
llm:
  subagent: current    # current | free | a model id
```

`free` chooses a large OpenRouter free model for each extraction call. Any other id pins that model. See [Subagent channel](/workflow/agent-loop/subagent).

## Knowledge vault

```yaml
# ~/.kdeps/config.yaml
knowledge:
  enabled: true               # on by default; false turns recall and notes off
  vault: ~/.kdeps/notes       # folder of markdown notes that chats recall from (default)
                              # Windows: single quotes, 'C:\Users\me\notes' - in double quotes \U is an escape
  workflow_notes: false       # workflow chat calls log to projects/<workflow>/sessions/ (default false)
  recall:
    hops: 2                   # how far from the matched notes to walk the link graph
    budget_tokens: 1500       # most tokens of recalled paths and summaries per call
  build: manual               # manual (default): kdeps knowledge build --extract | off
  extract:                    # model pass over changed notes
    model: llama3.2:3b        # used when --model and llm.subagent are not set
    workers: 2
```

`agents.<name>.knowledge` takes the same keys, for [one agent's own vault](/reference/agent-loop/knowledge#one-vault-for-each-agent). See [Knowledge vault](/workflow/agent-loop/knowledge).

## Formula registries

`kdeps search`, `info` and `install` read `kdeps/registry`, then each GitHub repository listed here, from a local copy under `~/.kdeps/registries`. See [Registry commands](/reference/registry/cli#registries).

```yaml
# ~/.kdeps/config.yaml
registries:
  - acme/tools   # github.com/acme/tools; downloaded on first use, again on kdeps upgrade --check
registry_keys:   # SSH keys trusted to sign each registry's formulas
  acme/tools:
    - ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA... alice
require_signed: false   # true: install only formulas with a trusted signature
```

See [Signed formulas](/reference/registry/cli#signed-formulas).

## Agent identity

An agent can have a configured identity - name, email, mailing address, and named accounts for services it authenticates with. Like HTTP/search/bot credentials, it lives in `~/.kdeps/config.yaml`, never in `workflow.yaml`, and follows the same [per-agent profile](/reference/workflow/configuration#metadata-and-config-profiles) merge: set it globally, override it under `agents.<name>`, or both.

```yaml
# ~/.kdeps/config.yaml
identity:                        # global default identity
  name: "kdeps bot"
  email: bot@example.com

agents:
  sales-bot:                     # matches metadata.name: sales-bot
    identity:
      name: "Sales Bot"
      email: sales-bot@example.com
      address: "123 Example St, Springfield"
      accounts:                  # named credentials for tools that log into a service
        crm:
          username: "${CRM_USER}"
          password: "${CRM_PASS}"
          url: https://crm.example.com
```

Identity is `name`/`email`/`address` (attribution - who the agent is) plus `accounts` (credentials - what the agent can log into). kdeps uses them in these places:

- **Git commits.** The `Co-Authored-By` trailer the agent adds to its own commits uses `"name <email>"` when configured, instead of the default `kdeps (<model>) <noreply@kdeps.com>`.
- **`identity_get` tool.** The agent loop registers this tool, so the model can answer "who are you" or sign its own output. It returns only `name`/`email`/`address`. No tool gives `accounts` (and its passwords) to the LLM. A model that can read a credential can leak it in its output.

The [`email_send` component](/reference/resources/email) does not use the identity: the sender is the mailbox in `EMAIL_ADDRESS`, and `from_name` is the name next to it.

Resources that must authenticate as the agent use `accounts`. An `http_request` component call with `accountName: crm` and no `connectionName` gets Basic Auth from `identity.accounts.crm`. If you set both, `connectionName` (a full [named HTTP connection](/workflow/resources/http-client)) always has priority.

## See also

- [Security reference](/reference/security) - Auth, rate limiting, TLS, concurrency, output caps
- [Workflow configuration](/workflow/configuration) - Basic workflow configuration
- [Session & storage](/workflow/sessions) - Session persistence
- [CORS](/workflow/cors) - Cross-origin configuration
- [Docker deployment](/deploy/docker) - Deployment options
