# LLM resource

The `chat:` resource sends a prompt to a language model and stores the reply as the resource's output.

```text
inputs -> prompt -> model (local or cloud) -> reply -> next resource
```

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
chat:
  model:
    name: llama3.2:1b  # leave out: the default model
    timeout: 60s                  # one call fails with no answer in 60s; 3 retries follow
  context:
    prompt: "{{ get('q') }}"      # the request's q value
```

</div>

## Add it to a project

```bash
kdeps add chat answer
```

The command writes `resources/answer.yaml` with each input as a line to fill in. It also adds `answer` to the `requires:` list of the last step, so the new step runs first.

## Read the result

The output is the full reply of the model. The text is at `.message.content`:

```yaml
# resources/response.yaml
flow:
  requires: [answer]
apiResponse:
  response:
    answer: get('answer').message.content  # the reply text
    tokens: get('answer').usage.totalTokens  # if counted
```

A model that does not answer fails the step. It never gives an empty reply. To try again or to answer with a fixed text, see [Error handling](/workflow/error-handling).

## Read next

- [LLM resource reference](/reference/resources/llm) - every key, option and detail
- [LLM backends](/workflow/resources/llm-backends) - local and cloud backends, API keys
- [Agent loop](/workflow/agent-loop/) - a chat that calls tools over many rounds
