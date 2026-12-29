# Quickstart: full text

This page has every step and detail. The [overview](/workflow/quickstart) is the short version.


Build a two-resource LLM API from one `workflow.yaml`. With `loop:` on the chat, the same file is an [agent loop](/workflow/agent-loop/).

## The mental model

A **resource** is one step in its own YAML file (here: an LLM call, then a
response). A **workflow** is a folder of resources plus a `workflow.yaml`
manifest. Each resource names what it `requires:`, and kdeps runs the steps in
that dependency order (a DAG). The next step reads the output of a step with
`get('<actionId>')`. This fixed order is the pipeline, and it is what you deploy.

## Overview

This quickstart guides you through:

- Creating a project
- Writing a two-resource workflow (an LLM call and a response)
- Running it as an HTTP API

It is for developers who have used a terminal and an HTTP API before. For install
options (Windows, source, Docker), see [Installation](/start/installation).

## Before you start

- kdeps installed (`kdeps --version`)
- `python3`. The project starts on PyBot, a rule-based chatbot with no model
  weights. kdeps downloads it (14 MB) on the first request and runs it on a
  local port. See [Local models](/start/local-models).

## Create a project

```bash
kdeps new my-agent
cd my-agent
```

`kdeps new` also writes `public/index.html`, a web page that asks the API a question, and the `webServer` block that serves it at `/`. The files below leave them out.

Or create the structure manually:

```bash
mkdir -p my-agent/resources && cd my-agent
```

## Define your workflow

`workflow.yaml`:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: my-agent
  version: "1.0.0"
  targetActionId: response

deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 16395
    routes:
      - path: /api/v1/chat
        methods: [POST]
```

## Add an LLM resource

`resources/llm.yaml`:

<div v-pre>

```yaml
# resources/llm.yaml
actionId: llm
name: LLM Chat
validations:
  methods: [POST]
  routes: [/api/v1/chat]
  check:
    - get('q') != ''
  error:
    code: 400
    message: "'q' is required"
chat:
  model:
    name: pybot          # rule-based chatbot; set ministral3 for a language model
    timeout: 60s
  context:
    role: user
    prompt: "{{ get('q') }}"
```

</div>

## Add a response resource

`resources/response.yaml`:

```yaml
# resources/response.yaml
actionId: response
name: API Response
flow:
  requires: [llm]
apiResponse:
  success: true
  response:
    # chat output is the raw response object; the reply text is at .message.content
    answer: get('llm').message.content
```

## Run it

When you configure `apiServer`, kdeps needs an API auth token. `kdeps run --dev` makes one on the first run, with no question, terminal or not:

```bash
kdeps run --dev
#   Made an API auth token and saved it as api_auth_token in ~/.kdeps/config.yaml (print it: kdeps config --token)
```

kdeps saves it as `api_auth_token` in `~/.kdeps/config.yaml` and never prints it. Plain `kdeps run` asks for one in a terminal (blank generates one). Without a terminal (CI, a container), set `KDEPS_API_AUTH_TOKEN`. Never put the token in `workflow.yaml`. See [Security reference](/reference/security).

When the server is ready, `kdeps run` prints a `curl` command for the first route. Paste it as it is: it reads the saved token with `kdeps config --token`.

```bash
curl -X POST http://localhost:16395/api/v1/chat \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" -d '{"q":"Hello!"}'
```

Expected response (PyBot; a language model gives a different text):

```json
{
  "success": true,
  "data": {
    "answer": "Hi there - what do you need?",
    "model": "pybot"
  }
}
```

## How it works

```d2
direction: down

A: "POST /api/v1/chat\n{\"q\": \"Hello!\"}" {shape: oval}
B: "resource: llm\nvalidates get('q') != ''; calls pybot"
C: "resource: response\nrequires: [llm]; reads get('llm').message.content"
D: "{\"success\": true, \"data\": {\"answer\": \"...\"}}" {shape: oval}

A -> B
B -> C: "output stored as get('llm')"
C -> D
```

`requires: [llm]` means `response` will not run until `llm` has finished. This two-resource DAG is the simplest pipeline.

## Next steps

- [Call your agent from a program](/workflow/call-your-agent) - Python, JavaScript and web pages
- [Workflow](/workflow/) - how the pipeline runs
- [Agent loop](/workflow/agent-loop/) - a chat with `loop:`
- [workflow.yaml reference](/workflow/configuration) - every field
- [Resources overview](/workflow/resources) - all resource types
- [CLI reference](/reference/cli) - all commands and flags
