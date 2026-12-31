# kdeps agencies reference

This page lists every field and option. The [overview](/agencies/) shows what it does and a first example.


A kdeps agency composes several agents into one system. Each agent is its own `kind: Workflow`
with its own model and resources, bundled under one `agency.yaml`. One agent
delegates to another with the `agent:` resource, which runs that agent's whole pipeline and returns its result.

```bash
kdeps run ./my-agency/     # run the entry-point agent's pipeline
```

**Not this?** For one pipeline, start with the [workflow](/workflow/). A `chat` with `loop:` is the [agent loop](/workflow/agent-loop/). To reuse one bundle of resources, use a [component](/agencies/components).

---

## Use cases

| Single AI Agent | Autonomous AI Agency |
|---|---|
| One workflow file, one port | Multiple specialized agents coordinated within one agency (optionally runnable standalone) |
| All resources coupled together | Each agent is independently deployable and testable |
| Hard to reuse logic across projects | Agents can be packaged as `.kdeps` archives and reused |
| No inter-agent delegation | Agents delegate work to each other via `agent:` resource |

## Directory structure

```
my-agency/
├── agency.yaml               # Agency manifest
├── .env                      # Variables for every agent (optional)
├── events/                   # Limits for every agent (optional; also harness/, actions/, presets/)
├── components/               # Components that every agent can call (optional)
└── agents/
    ├── greeter/
    │   ├── workflow.yaml     # Entry-point agent
    │   └── resources/
    ├── summariser/
    │   ├── workflow.yaml
    │   └── resources/
    └── packed-helper-1.0.0.kdeps   # Packed agent archive
```

## Agency manifest (agency.yaml)

```yaml
# agency.yaml
apiVersion: kdeps.io/v1
kind: Agency

metadata:
  name: my-agency
  version: "1.0.0"
  description: "A multi-agent pipeline"
  # Entry-point agent - resolved by metadata.name in an agent's workflow.yaml.
  # If omitted, kdeps run starts the first agent, with a warning: the first
  # entry of agents:, or with no agents: list the first folder by name.
  targetAgentId: greeter-agent

# Optional: explicit agent list.
# If omitted, all agents/ sub-directories and agents/*.kdeps are auto-discovered.
agents:
  - agents/greeter            # directory-based agent
  - agents/summariser         # directory-based agent
  - agents/packed-1.0.0.kdeps # packed agent archive
```

### Agent discovery

If you do not give the `agents:` list, kdeps finds agents automatically in two ways:

1. **Directory-based** - kdeps loads each `agents/**/workflow.yaml` (or `.yml`, `.yaml.j2`, ...).
2. **Packed archives** - kdeps extracts each `agents/*.kdeps` file and loads its `workflow.yaml`.

If you give the `agents:` list, kdeps loads only the listed entries (directories
or `.kdeps` archives). kdeps resolves all listed paths relative to the agency directory.

### Check an agency

`kdeps validate my-agency/` checks each agent, and then the calls between them. It shows the mistakes of all agents in one run. `kdeps run` makes the same checks before it starts.

| Mistake | Result |
|---|---|
| An `agent:` step calls a name that is not the `metadata.name` of an agent | Error, with the nearest name |
| `targetAgentId` names no agent | Error, with the nearest name |
| Two agents have the same `metadata.name` | Error |
| The `agents:` list does not have the folder of an agent | Warning. It is an error if a step calls that agent |
| `targetAgentId` is not set, and there is more than one agent | Warning, with the name of the agent that `kdeps run` starts: the first entry of `agents:`. With no `agents:` list, it is the first folder under `agents/` in the order of the alphabet |
| Agents call each other in a circle, and no step in it has a condition | Warning |
| `metadata` or an `agent:` step has an unknown key | Warning. kdeps ignores the key |
| Two agents set one variable to different values in their `.env` | Warning. Every agent gets the first value |
| An agent that is not the entry agent has `events/`, `harness/`, `actions/` or `presets/` | Warning. The agency does not use them |

## Running an agency

```bash
# Run from a directory containing agency.yaml
kdeps run my-agency/

# Run from an explicit manifest path
kdeps run my-agency/agency.yaml

# Show the server, the models and the Python packages of every agent, and start nothing
kdeps run my-agency/ --plan
```

`kdeps run` starts the entry agent as it starts a workflow. All flags of `kdeps run` apply to the entry agent, for example `--port`, `--dev`, `--events`, `--memory`, `--mcp` and `--prompt`. Before the server is ready, `kdeps run` also prepares each other agent: it checks the workflow and its secrets, installs its Python packages and its tools, and starts its local model.

The agents of an agency share one process:

- **Variables**: kdeps reads the `.env` next to `agency.yaml`, then the `.env` of each agent. The shell wins over a file, and an earlier file wins over a later one.
- **Components**: an agent finds a component in its own `components/`, then in the `components/` next to `agency.yaml`, then in the installed components.
- **Limits and prompts**: kdeps uses `events/`, `harness/`, `actions/` and `presets/` next to `agency.yaml`. The same folders of the entry agent win over them.

### Work on one agent

```bash
kdeps run my-agency/agents/summariser    # run one agent
kdeps test my-agency/agents/summariser   # run the evals of one agent
kdeps test my-agency/                    # run the evals of every agent
kdeps model llama3.2                     # in my-agency/: set the model of every agent
kdeps env my-agency/                     # print the variables that the agents need
```

An agent that runs by itself can call the other agents of its agency. It also uses the `.env`, the components and the limits of the agency.

## Inter-agent calls (agent:)

The `agent:` resource runs the target agent's full pipeline and returns its `apiResponse.response` as the output of the calling resource.

```d2
direction: right

A: "calling agent\nactionId: draft\nagent: name: summariser-agent\nparams: text: ..."
B: "target agent\nworkflow.yaml\nname: summariser-agent\nresources/...\napiResponse: ..."

A -> B: params
B -> A: output
```

```yaml
# resources/example.yaml
agent:
  name: summariser-agent   # matches metadata.name in the target's workflow.yaml
  params:
    text: "{{ get('body') }}"   # becomes get('text') inside the target agent
```

- `name:` resolves to the target agent by `metadata.name` in its `workflow.yaml`.
- `params:` are key-value pairs that the target reads with `get('key')`.
- The caller reads the result with `get('actionId')`.

## Packaging an agency (.kagency)

You can pack a full agency (`agency.yaml`, all `agents/` sub-trees, and the `components/` and `events/` folders next to `agency.yaml`; hidden files such as `.env` are left out, each other file in the folder is included) into one
portable `.kagency` archive (a gzip-compressed tar).

```bash
# Pack the agency -> produces my-agency-1.0.0.kagency
kdeps build --to package my-agency/

# Custom name / output directory
kdeps build --to package my-agency/ --name my-agency-1.0.0 --output dist/
```

You can then use the `.kagency` archive as a directory:

```bash
kdeps run     my-agency-1.0.0.kagency
kdeps build   my-agency-1.0.0.kagency   # build Docker image
kdeps build --to iso my-agency-1.0.0.kagency # export bootable ISO
```

## Running as Docker

```bash
# Build a Docker image from the entry-point agent (greeter-agent in this example)
kdeps build my-agency/

# Or from a packed archive
kdeps build my-agency-1.0.0.kagency --tag myregistry/my-agency:latest
```

The generated Docker image runs the entry-point agent (`targetAgentId`) inside a
minimal Alpine/Ubuntu container with all dependencies pre-installed. The image has
the Python packages, the OS packages, the models and the `env:` values of every agent.

## Exporting as a bootable ISO

```bash
# Export to a bootable EFI ISO
kdeps build --to iso my-agency/

# Export from a packed archive
kdeps build --to iso my-agency-1.0.0.kagency --output my-agency.iso
```

The ISO boots a minimal LinuxKit system that runs the agency's entry-point agent as a
containerised service.

## Creating a self-contained binary

You can embed a `.kagency` archive (or a plain `.kdeps` workflow archive) directly
into the kdeps binary. The result is one binary with no dependencies:

```bash
kdeps build --to binary my-agency-1.0.0.kagency --output dist/

# The binary auto-detects the embedded archive and runs it
./dist/my-agency-linux-amd64
```

When the binary runs, it reads its own bytes and extracts the embedded archive to a
temp directory. Then it runs the archive exactly as `kdeps run` does.

## Example: two-agent greeter

The `examples/agency/` directory ships a minimal two-agent example:

```
examples/agency/
├── agency.yaml
└── agents/
    ├── greeter/workflow.yaml    # API server, calls responder
    └── responder/workflow.yaml  # Builds the greeting string
```

```bash
# Run the example
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run examples/agency/agency.yaml

# Query the API
curl "http://localhost:17100/api/v1/greet?name=Alice" \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"
# -> {"success":true,"data":"Hello, Alice! (from responder-agent)"}
```

## See also

- [Agent resource](/agencies/agent-resource) - `agent:` resource reference
- [`examples/agency/`](https://github.com/kdeps/kdeps/tree/main/examples/agency) - runnable example
- [Packaging commands](/reference/deploy/cli) - `.kdeps` and `.kagency` formats
- [Docker deployment](/deploy/docker) - building Docker images
- [Standalone executables](/deploy/binaries) - exporting self-contained binaries
