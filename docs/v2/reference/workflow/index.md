# kdeps workflow reference

This page lists every field and option. The [overview](/workflow/) shows what it does and a first example.


A kdeps workflow is a deterministic YAML pipeline. A request arrives, resources run in
dependency order, and kdeps returns the result. The same input always has the
same execution path. For this reason, the workflow is auditable and testable, and it can
run safely without supervision. Serve it as an HTTP
API, a file processor, an interactive prompt, or with listeners (a chat bot, a webhook, a followed file).

```bash
kdeps run ./my-agent/      # run once / serve on :16395
```

A `chat` with `loop:` in this file is an agent. To run several workflows as one system, see [Agencies](/agencies/). To ship the file, see [Deploy](/deploy/).

---

If the workflow has no `chat:` resource, kdeps does not download a model or start an LLM server. `/health` binds immediately. If it has one, `kdeps run` downloads and starts each local model before the server is ready, so the first chat request gets a fast reply.

## How it works

```d2
direction: down

A: "incoming request\nPOST /api/v1/chat" {shape: oval}
B: "resolve dep graph\nwalks backward from targetActionId"
C: "resource: validate\nfails fast if input invalid"
D: "resource: llm\nreads get('q'); calls the model"
E: "resource: resp\nreads get('llm'); builds the response"
F: HTTP response {shape: oval}

A -> B -> C
C -> D: "output stored as get('validate')"
D -> E: "output stored as get('llm')"
E -> F
```

A resource runs only after everything in its `requires:` has produced output. Resources with no shared dependency path run concurrently.

## One file

The same `workflow.yaml` runs as an HTTP API, a file processor, an interactive prompt, or with listeners (a chat bot, a webhook, a followed file). A failed check returns 400 before any model call. A `chat` with `loop:` is one step. `maxRounds` stops that step.

## Minimal example

The two-resource chat API, the auth token, and the curl are on the [workflow quickstart](/workflow/quickstart). `/health` is exempt from that token. `/_kdeps/*` management routes use `KDEPS_MANAGEMENT_TOKEN` instead. See [Security reference](/reference/security).

## Input sources

A workflow gets input from four places. Set them in `deploy`:

```yaml
# API (default) - starts an HTTP server
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /api/v1/chat
        methods: [POST]

# Listeners - one run per event; blocks until SIGINT
deploy:
  input:
    listen:
      - listener: telegram_updates   # a chat bot; reply with the telegram_post component

# File - reads one file from disk or stdin, runs once, exits
deploy:
  input:
    sources: [file]
    file:
      path: /data/input.txt

# Interactive - each line runs the workflow
deploy:
  input:
    sources: [interactive]
```

See [Input sources](/workflow/input-sources) for full configuration.

## Memory functions

A workflow can keep facts from one run to the next. These functions work in each expression, in `before:`, `after:` and in a prompt. No flag is necessary:

| Function | Description |
|---|---|
| `memory_save(key, value)` | Save a value. A value that is not a text is saved as JSON. Returns `true`, or `false` when the note cannot be written |
| `memory_search(query)` | The entries that match, best first |
| `memory_list()` | All entries |
| `memory_delete(key)` | Delete one entry |

An entry has the fields `key`, `value`, `type`, `createdAt` and `updatedAt`. For example, `memory_search('color')[0].value` is the best match, and `map(memory_list(), .key)` lists the keys.

Each entry is a note in the knowledge vault: `~/.kdeps/notes/projects/<project>/memory/`. The project is the folder that you start kdeps in. All callers of the workflow share one memory. For values of one caller, use [`set(..., 'session')`](/reference/workflow/sessions).

<div v-pre>

```yaml
# resources/llm.yaml
actionId: llm
before:
  - memory_save('last_query', get('q'))
chat:
  model:
    name: llama3.2:1b
  context:
    prompt: |
      Previous questions: {{ map(memory_search('last_query'), .value) }}
      Answer: {{ get('q') }}
```

</div>

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [llm]
before:
  - memory_save('last_response', get('llm').message.content)
apiResponse:
  success: true
  response:
    answer: get('llm').message.content
```

To give a chat with `loop:` this memory, set [`loop.memory: true`](/workflow/agent-loop/memory), or start any workflow with `kdeps run --memory`.

## See also

- [Workflow configuration](/workflow/configuration) - Full `workflow.yaml` reference
- [Resources overview](/workflow/resources) - Resource types and fields
- [Agent loop](/workflow/agent-loop/) - a chat with `loop:`
