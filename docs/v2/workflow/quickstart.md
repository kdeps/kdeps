# Quickstart

Build a two-resource LLM API from one `workflow.yaml`. With `loop:` on the chat, the same file is an [agent loop](/workflow/agent-loop/).

```bash
kdeps new my-agent        # create the project
cd my-agent
kdeps run --dev           # makes an API token on the first run, serves :16395
```

When the server is ready, `kdeps run` prints a `curl` command for the first route:

```text
Try it:
  curl -X POST http://localhost:16395/api/v1/chat \
    -H "Authorization: Bearer $(kdeps config --token)" \
    -H "Content-Type: application/json" -d '{"q":"Hello!"}'
```

The body holds each field that `validations.required` names on the route. A field with an `enum` rule gets its first value. The command works as printed.

In PowerShell on Windows, the command uses `curl.exe` and sends the body on stdin. bash and zsh, also Git Bash, get the form above. The text for each shell is in the `defaults/shell` asset.

The template answers with `pybot`, a rule-based chatbot (14 MB). For a language model, run one command in the project folder:

```bash
kdeps model llama3.2            # 1B llamafile, 1.1 GB, offline
kdeps model ministral3          # 3B llamafile, 3.2 GB: better answers and tool calls
kdeps model claude-sonnet-5-5   # a cloud model: kdeps validate names the missing key
```

`kdeps model` changes the `name:` line of each chat step in `resources/` and keeps the comments.

## Test it

The template has three evals in `workflow.yaml`. They need no model and no API token: the third gives the chat step a fixed reply with `mock:`.

```bash
kdeps test .
```

```text
  PASS  health (200, 1ms)
  PASS  rejects an empty question (400, 4ms)
  PASS  answers a question (200, 3ms)

3 passed, 0 failed
```

Add a case for each behavior that you want to keep. See [Evals: test a workflow](/workflow/testing).

## Add a step

`kdeps add` writes a new step to `resources/` and makes the response step require it:

```bash
kdeps add http_request fetch    # then set url: in resources/fetch.yaml
```

Read the step's output in `resources/response.yaml` with `get('fetch')`. `kdeps info components` lists the components you can add, and `kdeps add chat NAME` adds another model step. See [`kdeps add`](/reference/cli-dev#kdeps-add).

## Read next

- [Full walkthrough](/reference/workflow/quickstart) - every step, file and command
- [Workflow](/workflow/) - how the pipeline runs
- [Agent loop](/workflow/agent-loop/) - a chat with `loop:`
