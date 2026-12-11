# Quickstart

Build a two-resource LLM API from one `workflow.yaml`. With `loop:` on the chat, the same file is an [agent loop](/workflow/agent-loop/).

```bash
kdeps new my-agent        # create the project
cd my-agent
kdeps run workflow.yaml   # asks for an API token (blank generates one), serves :16395
```

When the server is ready, `kdeps run` prints a `curl` command for the first route:

```text
Try it:
  curl -X POST http://localhost:16395/api/v1/chat \
    -H "Authorization: Bearer <api_auth_token in ~/.kdeps/config.yaml>" \
    -H "Content-Type: application/json" -d '{"q":"Hello!"}'
```

The body holds each field that `validations.required` names on the route. A field with an `enum` rule gets its first value. The command works as printed.

The template answers with `pybot`, a rule-based chatbot (14 MB). For a language model, change one line in `resources/llm.yaml`:

```yaml
chat:
  model:
    name: llama3.2   # 1B llamafile, 1.1 GB, offline; ministral3 (3.2 GB) gives better answers
```

## Read next

- [Full walkthrough](/reference/workflow/quickstart) - every step, file and command
- [Workflow](/workflow/) - how the pipeline runs
- [Agent loop](/workflow/agent-loop/) - a chat with `loop:`
