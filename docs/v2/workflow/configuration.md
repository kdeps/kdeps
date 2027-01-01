---
searchWords: change the port portNum hostIp routes version name
---

# Workflow configuration

`workflow.yaml` is the main file of a project. It names the agent, says how a run starts, and names the step that makes the result. The steps are in `resources/`. Keys and passwords are not in this file.

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: my-agent
  description: Answers questions
  version: "1.0.0"
  targetActionId: response       # the step whose output is the result

deploy:
  apiServer:                     # an HTTP API
    hostIp: "127.0.0.1"
    portNum: 16395
    routes:
      - path: /api/v1/chat
        methods: [POST]

# evals: the tests of the workflow
```

## The parts

| Part | What it sets | Read |
| :--- | :--- | :--- |
| `metadata` | The name, the version and `targetActionId`. | This page |
| `deploy.apiServer` | The HTTP API: the address, the port and the routes. | [Input sources](/workflow/input-sources) |
| `deploy.input` | The other ways a run starts: listeners, a file, the terminal. | [Input sources](/workflow/input-sources) |
| `deploy.limits` | A time limit, and limits for runs, tokens and cost. | [Usage and cost](/workflow/usage) |
| `deploy.allowedHosts` | The hosts that the agent can connect to. | [Reference](/reference/workflow/configuration#allowed-hosts) |
| `deploy.runtime` | Python packages, OS packages and the time zone. | [Reference](/reference/workflow/configuration#runtime) |
| `session` | Values for one caller across requests. | [Sessions](/workflow/sessions) |
| `evals` | The tests of the workflow. | [Evals](/workflow/testing) |

## Limits that are good to set

```yaml
# workflow.yaml
deploy:
  limits:
    timeout: 60s        # stop a run after 60 seconds
    concurrency: 4      # 4 runs at the same time; other runs wait
```

## Where other settings go

| Setting | Place |
| :--- | :--- |
| Steps | `resources/*.yaml` |
| API keys and passwords | The vault. See [Secrets](/workflow/secrets). |
| Settings of one machine, such as a port or a URL | `.env` in the project. `.env.example` lists them. |
| The model backend and its keys | `~/.kdeps/config.yaml`. See [LLM backends](/workflow/resources/llm-backends). |

kdeps does not ignore a key that it does not know. `kdeps validate` names the key and the closest correct name.

## Read next

- [Workflow configuration reference](/reference/workflow/configuration) - every key, option and detail
- [Resources overview](/workflow/resources) - the parts of a step
- [Deploy](/deploy/) - ship the project
