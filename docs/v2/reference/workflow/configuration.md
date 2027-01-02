# Workflow configuration reference

This page lists every field and option. The [overview](/workflow/configuration) shows what it does and a first example.


`workflow.yaml` is the entry point for a kdeps workflow. It declares metadata, the HTTP server or input source, agent settings, and SQL connections. Resources live in separate files under `resources/`. Credentials (HTTP auth, search API keys) live in `~/.kdeps/config.yaml` or the [vault](/workflow/secrets) - not here.

## Find it on this page

| You want to | Go to |
|---|---|
| Set the name, the version and the step that gives the result | [Basic structure](#basic-structure) |
| Give one agent its own settings in `config.yaml` | [Metadata and config profiles](#metadata-and-config-profiles) |
| Set the port and the routes of the API | [API server](#api-server) |
| Limit how long a run can go, and how many run at the same time | [Run limits](#run-limits) |
| Limit the hosts that the steps can call | [Allowed hosts](#allowed-hosts) |
| Serve a web page or files | [Web server](#web-server) |
| Set the time zone, Python packages or `.env` values | [Runtime](#runtime) |
| Connect a database | [Databases](#databases) and [SQL connections](#sql-connections) |
| Keep values between the requests of one caller | [Session](#session) |

## How the pieces fit together

```d2
direction: down

A: incoming request {shape: oval}
B: "apiServer\nHTTP server: TLS, auth, rate limit, routes"
C: "resources/\nDAG pipeline: chat, sql, http, python, exec, file, git"
D: "apiResponse\nterminal resource; builds the HTTP response"
E: HTTP response {shape: oval}

A -> B -> C -> D -> E

deploy: workflow.yaml deploy {
  B2: "webServer\nstatic files or subprocess proxy"
  B3: "runtime\nPython, OS packages, env vars"
}
session: "session\ncross-request key-value store"

global: "~/.kdeps/config.yaml" {
  G2: "http_connections\nHTTP auth + proxy"
  G3: "search_connections\nweb search API keys"
  G4: "sql_connections\nnamed DB connections"
}

deploy.B3 -> C: configures runtime
session -> C: provides session store
deploy.B2 -> B: runs alongside
global.G2 -> C: provides connections
global.G3 -> C: provides connections
global.G4 -> C: provides connections
```

## Basic structure

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
kdeps: ">=3.43.0"          # optional; the oldest kdeps that can run the project

metadata:
  name: my-agent           # required; must be alphanumeric + hyphens
  description: My agent    # optional
  version: "1.0.0"         # required; semantic version
  targetActionId: response # required; the resource whose output becomes the HTTP response

deploy:
  apiServer: { ... }       # HTTP REST server settings
  webServer: { ... }       # static file or app proxy settings
  runtime: { ... }         # runtime environment (Python, OS packages, LLM backend)
  limits: { ... }          # per-run timeout, concurrency, tokens and cost
  scale: { ... }           # copies: scale to zero (default where a request can wake it) or a fixed count
session: { ... }           # per-session key-value store: set(k, v, 'session')
repl: { ... }              # look of the interactive prompt (prompt, sessionId)
```

Credentials and named connections (HTTP auth, search API keys) belong in `~/.kdeps/config.yaml`, not `workflow.yaml`. `deploy:` is a closed set. kdeps does not ignore an unknown or removed key (a typo, or the old `sqlConnections`). `kdeps validate` fails with `Additional property <key> is not allowed`. See [Global Config](/reference/advanced-config) for the full reference.

## The kdeps version a project needs

`kdeps:` names the oldest kdeps that can run the project. An older one stops before it reads the rest, and says which version to get: `this project needs kdeps >=3.43.0, and this is kdeps 3.42.0: run kdeps upgrade --self`. Without it, a person with an old kdeps sees errors about keys that it does not know. The only form is `>=` and a version. `agency.yaml` and `component.yaml` take it too. A kdeps before 3.43.0 ignores the key and warns about it.

## Metadata and config profiles

The workflow's `name:` under `metadata:` maps to a per-agent profile in `~/.kdeps/config.yaml`. When the workflow runs, kdeps merges that profile on top of global config - only the fields you specify override. Everything else inherits.

```yaml
# ~/.kdeps/config.yaml
agents:
  my-agent:           # matches metadata.name: my-agent in workflow.yaml
    llm:
      backend: openai
      openai_api_key: sk-...
    defaults:
      timezone: America/New_York
```

A variable of the shell or of `.env` wins over the profile, and the profile wins over the rest of `config.yaml`. `kdeps run` names the variables that replace a value of `config.yaml`:

```text
  From the environment, not from config.yaml: OPENAI_API_KEY
```

In an [agency](/reference/glossary#agency), kdeps runs the entry agent with its full profile. An agent that another agent calls gets from its own profile:

- `http_connections`, `sql_connections` and `search_connections`
- `identity` and `knowledge`
- `defaults.permission_mode`, as a limit: a called agent never gets more than the agent that calls it

The other settings (`llm`, the other `defaults`, `resource_defaults`) come from the profile of the entry agent, because all agents of a run share one process. `kdeps validate` names the settings of a profile that have no effect there. Set them on the step instead, for example `timeout:`.

If no profile matches, kdeps uses the global configuration with no change. On startup, kdeps warns about profiles that do not match any installed workflow name (non-fatal).

## Interactive prompt

`interactive` under `deploy.input.sources` makes `kdeps run` a prompt: each line runs the target resource. `repl:` sets its `prompt` and `sessionId`. See [Input sources](/reference/workflow/input-sources#interactive-source).

## API server

`apiServer` starts an HTTP server. TLS certificate paths go in `deploy` (not under `apiServer`).

```yaml
# workflow.yaml
deploy:
  certFile: "/etc/certs/server.crt"   # TLS certificate PEM -- omit for plain HTTP
  keyFile:  "/etc/certs/server.key"   # TLS private key PEM
  # Or automatic certs for a custom domain (Let's Encrypt):
  # letsEncrypt:
  #   domain: api.example.com
  #   email: ops@example.com
  # See /deploy/tls-https
  apiServer:
    hostIp: "127.0.0.1"        # this machine only (default: 0.0.0.0, every network interface)
    portNum: 16395              # port (default: 16395)
    trustedProxies:
      - "10.0.0.0/8"           # IPs/CIDRs whose X-Forwarded-For header is trusted
    routes:
      - path: /api/v1/chat
        methods: [POST]        # GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD
        public: true           # opt out of API auth for this route - use for endpoints
                               # called by a browser frontend (it cannot hold a bearer
                               # token; anything shipped in JS is public anyway)
      - path: /api/v1/report
        methods: [POST]
        background: true       # answer 202 at once, and run after that: for work that takes
                               # minutes (see /workflow/long-requests)
    cors:
      allowOrigins:
        - http://localhost:16395
    # auth token (required, the server does not start with none): KDEPS_API_AUTH_TOKEN env var or api_auth_token in ~/.kdeps/config.yaml
    # routes without public: true require: Authorization: Bearer <token>
    rateLimit:
      requestsPerMinute: 60    # sustained per-IP rate; default 600, 0 = off
      burst: 10                # burst allowance above the sustained rate
    maxBodyBytes: 1048576      # 1 MB -- excludes multipart file uploads
    maxConcurrent: 50          # max in-flight requests; 0 = unlimited
    feedback: true             # people can rate an answer (see /workflow/feedback)
```

See [Security](/reference/advanced-config#security) for the full security reference.

### Let's encrypt (custom domain)

```yaml
deploy:
  letsEncrypt:
    domain: api.example.com          # cert hostname; its A/AAAA record must point here
    email: ops@example.com           # Let's Encrypt registration email
  apiServer:
    hostIp: "0.0.0.0"                # listen on every interface
    portNum: 443                     # HTTPS + TLS-ALPN-01; also open port 80 for HTTP-01
```

DNS must point at this host. Open ports 80 and 443. Full guide: [TLS and HTTPS](/deploy/tls-https). If you set both, static `certFile`/`keyFile` have priority.

## Alerts

When a failure of a workflow that runs by itself is worth a message. Where the message goes is a setting of the computer, `KDEPS_ALERT_TO`: see [Get a message when an agent fails](/deploy/alerts).

```yaml
# workflow.yaml (part)
deploy:
  alerts:
    after: 3       # three failed runs in a row (default: 1)
    remind: 2d     # while it still fails, one more message after two days (default: 24h)
```

## Run limits

`limits` bounds each workflow run, for every input: an API request, a listener event, a file or a prompt line.

```yaml
# workflow.yaml
deploy:
  limits:
    timeout: 60s       # stop a run after 60s; the error names deploy.limits.timeout
    concurrency: 4     # 4 runs at once in this process; other runs wait for a slot
    drain: 2m          # on a stop, the runs in progress get 2m to finish
    tokens: {run: 50000, day: 1000000}   # model calls stop above this
    cost: {month: 100}                   # USD
```

| Key | Default | Meaning |
|---|---|---|
| `timeout` | no limit | A Go duration (`30s`, `2m`). The timer starts when the run gets its slot. |
| `concurrency` | no limit | Runs at once in one process, across all inputs. A run that waits does not start when its caller goes away. |
| `drain` | `60s` | How long the runs in progress get to finish when kdeps stops (Ctrl+C, SIGTERM). After it, kdeps ends them. |
| `tokens` | no limit | The most tokens that model calls may take: `run`, `day`, `month`, `clientDay`. See [Usage and cost](/workflow/usage#limits). |
| `cost` | no limit | The most USD that model calls may cost, with the same keys. Each cloud model needs a [price](/workflow/usage#prices). |

Set `drain` to more than your slowest answer. A second Ctrl+C ends the runs at once. `kdeps build --to package` and `kdeps build --to k8s` write a stop time that fits `drain` in `docker-compose.yml` and in the manifests.

`apiServer.maxConcurrent` is a different control. It answers `503` at once when too many HTTP requests are open. `limits.concurrency` makes runs wait in a queue. Together, they bound the queue: at most `maxConcurrent` minus `concurrency` runs wait. A local model works on `models.parallel` requests at once (see [Parallel requests](/reference/start/local-models#parallel-requests)).

## Allowed hosts

`allowedHosts` names the only hosts that a workflow connects to. Use it for an agent that handles personal data: a prompt from a stranger, or a mistake in a step, then cannot make kdeps send the data to another place. The list does not limit code that a step or a tool runs, such as `python`, `exec` and `bash_exec`: see [what the list does not limit](#what-the-list-does-not-limit).

```yaml
# workflow.yaml
deploy:
  allowedHosts:
    - api.openai.com      # one host
    - "*.example.com"     # every host below example.com, not example.com itself
    - 10.0.0.0/8          # a range of addresses
    - local               # the local network
```

| Entry | What it allows |
|---|---|
| (always) | This computer: `localhost` and `127.0.0.1`. The model servers that kdeps starts run there. |
| `api.example.com` | This host |
| `*.example.com` | Every host below this name |
| `10.1.2.3`, `10.0.0.0/8` | An address, or a range of addresses |
| `local` | Private addresses, names with no dot (`redis`), `host.docker.internal`, and names that end in `.local`, `.lan` or `.home.arpa` |
| `[]` | Only this computer |

With no `allowedHosts`, a workflow can connect to any host. An entry is only a host: no `https://`, no port and no path. The list applies to redirects also.

Set a list for all agents of a computer in `~/.kdeps/config.yaml` (`defaults.allowed_hosts: [api.openai.com]`), or in the environment (`KDEPS_ALLOWED_HOSTS=api.openai.com,local`). When both that list and the list of the workflow are set, a host must be in both. The agents of an agency run in one process, so a host must be in the list of each agent that has one.

kdeps refuses the connection and the step fails:

```text
kdeps does not connect to example.com: it is not in deploy.allowedHosts of shop (allowed: this computer, api.openai.com). Add the host there to allow it
```

**What the list does not limit** {#what-the-list-does-not-limit}

- **Code.** `python` and `exec` steps, `bash` tools, browser tools, tools that are Python scripts (such as `web_search`), and MCP or A2A servers that a command starts make their own connections. kdeps checks the URLs that it gives to a tool, not what the tool does with them. `kdeps validate` and `kdeps run` name these steps. To limit them too, use the firewall or the network rules of the container.
- **Downloads of kdeps itself**: models, packages and assets. No data of the agent goes with them. `defaults.offline_mode` stops the download of models.

To see where the data of a workflow goes, with or without a list, use [`kdeps run --plan`](/reference/cli-dev#plan-a-run). It shows the hosts under `Connects to:`.

## Scale

`scale` sets how many copies of the workflow run: one machine (`kdeps run`) or a cluster (`kdeps build --to k8s`). With no `scale`, a workflow that one HTTP port can wake scales to zero. Any other workflow keeps one copy up. A workflow with a webhook, schedule or later listener scales to zero on one machine only when you set `min: 0`.

```yaml
# workflow.yaml
deploy:
  scale:
    min: 0            # 0 = scale to zero: the first request starts a copy; 1 or more = always up
    max: 5            # Kubernetes only; 0 or unset = no limit
    idle: 5m          # stop the last copy 5m after the last request (unset: 5m on one machine)
    engine: knative   # Kubernetes only: knative (default) or keda; min equal to max = a fixed Deployment
```

On one machine, `kdeps run` holds the port and starts the workflow once in a worker process. kdeps sends each request to the worker. After `idle` with no request and no run in progress, kdeps stops the worker. A run in progress is a request, a webhook run that answered `202`, or an event in a listener queue. A health check (`GET /health`) is no request here: it gets its answer, but it does not start the workflow or keep it up. A long job (an agent loop that commits at the end of its last round) finishes before the stop, and `idle` counts from its end. The local model server stays up, so the next worker uses the loaded model. When `kdeps run` stops, in any way, the model server stops 10s later (see [Server lifetime](/reference/start/local-models#server-lifetime)).

A `webhook` listener wakes the workflow too: `kdeps run` holds the webhook address as well. A `schedule` listener wakes it at each tick: `kdeps run` keeps the timer, so a workflow can sleep all week and run on Monday. A webhook answers `202` and runs after. The idle stop waits for those runs. Only a stop of `kdeps run` itself (Ctrl+C, SIGTERM) limits them to `deploy.limits.drain` (60s by default).

```yaml
# workflow.yaml: a WhatsApp agent that runs only while messages come in
deploy:
  input:
    listen:
      - listener: whatsapp_webhook   # POST /whatsapp on :16396
  scale:
    min: 0                           # a listener keeps one copy up unless you set min: 0
    idle: 10m
```

A cold start takes about 0.7s on a laptop. The model loads once, on the first request after `kdeps run` starts. A woken worker has 60s to open its port (`scale.start_timeout` in the executor defaults), else the request gets `503`. The first start at `kdeps run` has 30m (`scale.first_start_timeout`), because it can download and start the model first. The log shows each start:

```text
  No request for 5m0s: stopping the workflow (the model server stays up)
  Starting the workflow
  The workflow started in 562ms
```

```text
request -> kdeps run (holds the port) -> worker (starts on demand, stops after idle)
```

Each start reads the project again. After a change to `workflow.yaml`, start `kdeps run` again, or the change comes in at the next wake.

`min: 0` needs a request to wake on. `kdeps validate` fails, and names the cause, when the workflow has no `apiServer`, `webServer`, webhook or schedule, two server ports, or a listener that cannot wake it (file, fifo, poll, websocket). `kdeps run` checks a `listener:` asset when it starts.

See [Scale to zero](/reference/deploy/kubernetes#scale-to-zero) for the Kubernetes output of each setting and the cluster it needs.

## Web server

`webServer` serves static files or proxies to a running app process. Use it alongside `apiServer` to serve a frontend next to your API.

```yaml
# workflow.yaml
deploy:
  webServer:
    hostIp: "127.0.0.1"
    portNum: 16395
    trustedProxies:
      - "10.0.0.0/8"         # honor X-Forwarded-For from load balancer peers
    rateLimit:
      requestsPerMinute: 120   # default 600, 0 = off; applies even without apiServer
      burst: 20
    maxBodyBytes: 1048576      # 1 MB -- excludes multipart file uploads
    maxConcurrent: 50          # max in-flight requests; 0 = unlimited
    permissions: [microphone]  # camera, microphone, geolocation; default: all off in the browser
    routes:
      - path: "/"
        serverType: "static"   # serve files from publicPath
        publicPath: "./public"
        spa: false             # true: unknown pages answer index.html (React, Vue)
      - path: "/app"
        serverType: "app"      # proxy to a subprocess on appPort
        appPort: 8501
        command: "streamlit run app.py"
```

## Runtime

`runtime` controls the runtime environment. These settings affect Docker image builds and local execution.

```yaml
# workflow.yaml
deploy:
  runtime:
    timezone: Etc/UTC
    pythonVersion: "3.12"
    pythonPackages:
      - pandas
      - requests
    osPackages:
      - ffmpeg
    baseOS: alpine               # alpine (default) or ubuntu
    installOllama: true          # opt-in: bake the ollama server into Docker images (default backend is llamafile, no server)
    env:
      APP_MODE: production       # environment variables available to all resources; no keys or passwords here
```

`runtime.timezone` is the time zone of the run: of `now()`, `date()` and
`formatDate()`, of commands and Python scripts, of `loop.at` and of a `schedule.at` or `schedule.cron` that
names no zone. Write a name such as `Europe/Amsterdam`. Without it, the run has
`defaults.timezone` of `~/.kdeps/config.yaml`, or else the time zone of the computer. A `TZ`
variable of the shell or `.env` wins. In an agency, the time zone of the entry agent is the
one of the run.

`runtime.env` applies everywhere the workflow runs: local `kdeps run`,
Docker images (as `ENV` directives), ISO services, and Kubernetes manifests.
On local runs an already-set process variable always wins, so you can override
per invocation: `APP_MODE=test kdeps run workflow.yaml`. This is also how an
example pins a backend, e.g. `KDEPS_DEFAULT_BACKEND: ollama`.

Model selection goes in `model:` under each resource's `chat:`. Backend and API keys go in `~/.kdeps/config.yaml`.

### The project `.env` file

`kdeps run`, `validate`, `test`, `env`, `doctor` and `model` read `.env` from the project
folder (next to `workflow.yaml` or `agency.yaml`, or the folder of the path you
pass). An agency also reads the `.env` of each agent: see [Running an agency](/reference/agencies/#running-an-agency).
Put API keys and other per-project values there:

```bash
# .env
ANTHROPIC_API_KEY=sk-ant-...
export SEARCH_URL="https://example.com"   # export and quotes are fine
```

A variable set in the shell wins over `.env`, and `.env` wins over
`~/.kdeps/config.yaml`. `kdeps run` lists the names it took from `.env` (never
the values) when it starts. `kdeps build --to package`
leaves `.env` (and every other dot file) out of the package, so a deployed
agent gets its values from its own environment. See [LLM backends](/workflow/resources/llm-backends) for routing.

#### A file for each environment

Keep the values of staging in a file of its own, and name it with `--env-file`. The commands that read `.env` all have this flag:

```bash
kdeps run --env-file .env.staging
kdeps test --env-file .env.staging
```

kdeps reads this file in place of `.env`, so no value of your own computer gets into staging. A variable set in the shell still wins. If the file does not exist, the command stops. `KDEPS_ENV_FILE` does the same as the flag. For an agency, the one file gives every agent its values.

The `.gitignore` of `kdeps new` leaves out `.env` and each `.env.*`, except `.env.example`. A project made by an earlier version ignores only `.env`: add the line `.env.*`, and below it `!.env.example`. `kdeps publish --check` names each such file that git would publish. (`publish --check` is new after 3.50.0. In 3.50.0 and older, the command is `verify`.)

## Databases

`databases` gives the project SQLite databases of its own. A [`sql`](/reference/resources/sql) step and the `sql_read` tool use one by its name, with no connection string. [Store data](/workflow/databases) has a full example.

```yaml
# workflow.yaml
databases:
  main:                    # connectionName: main
    file: data/shop.db     # default: data/main.db (data/ and the name)
    setup: db/             # a folder, an SQL file, or a list of them
```

| Key | Default | Description |
|---|---|---|
| `file` | `data/NAME.db` | Path of the database, from the folder of `workflow.yaml`. kdeps makes the file and its folder. |
| `setup` | | SQL files that make the tables. In a folder, the `.sql` files run in the order of their names. |

- Each setup file runs once for a database, all of it or nothing. kdeps writes the names of the files that ran in the table `kdeps_setup`. To change a table, add a file.
- `kdeps validate` and `kdeps run` first try the setup files on an empty database in memory, so a mistake in the SQL does not reach your data. `kdeps validate` also warns about a query of a step that names a table or a column that is not there.
- `kdeps test` uses a new, empty database for each run. It never opens your data, or the database of the environment variable below.
- Foreign keys count (`PRAGMA foreign_keys` is on). In a database of `sql_connections`, SQLite ignores them unless the connection string ends with `?_foreign_keys=on`.
- `KDEPS_SQL_CONNECTIONS_<NAME>_CONNECTION` in the environment or in `.env` puts another database in its place, such as a PostgreSQL server. kdeps does not run the setup files there. An entry with the same name in `~/.kdeps/config.yaml` does not count: it can belong to another project.
- When you run a package (`.kdeps`, `.kagency` or one binary), the database is in the folder where you run it, at the same path.

## SQL connections

The connection string (DSN) lives in `~/.kdeps/config.yaml` (machine-local, never committed). The [`sql` component](/workflow/resources/sql) names it with `connectionName`.

`~/.kdeps/config.yaml` - DSN (credentials stay here):

```yaml
sql_connections:
  analytics:
    connection: "postgres://user:pass@localhost:5432/analytics"
  cache:
    connection: "sqlite:///path/to/cache.db"   # absolute path; sqlite://./cache.db: where kdeps runs, else the project folder
```

The [`sql` component](/workflow/resources/sql) references a connection by name: `connectionName: analytics`. The name must match the key in `sql_connections` in `~/.kdeps/config.yaml`.

Supported: PostgreSQL, MySQL/MariaDB, SQLite, SQL Server and Oracle.

## Files and folders

A relative path in a workflow means the folder where you run kdeps. When a file or folder that a step reads is not there, kdeps looks in the project folder, the one that holds `workflow.yaml`. So `kdeps run ../my-project` finds the scripts, documents, and SQLite files of the project.

This applies to `scriptFile`, `workingDir`, `requirementsFile`, `file()`, the files that `file`, `git`, `load_document`, and `http_request` read, and SQLite connections.

A step always writes relative to the folder where you run kdeps. To write to the project folder from any place, use an absolute path.

## Session

Session storage persists values set with `set('key', val, 'session')` across requests from the same caller.

```yaml
# workflow.yaml
session:
  ttl: "30m"     # how long a session lives without activity
  type: sqlite   # storage backend
```

## See also

- [Global config](/reference/advanced-config) - Backend, defaults, named connections, and agent profiles
- [Resources overview](/workflow/resources) - Resource types and fields
- [Agencies](/agencies/) - Multi-agent orchestration
