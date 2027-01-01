---
searchWords: structured output json schema always the same json fields keys format of the answer valid json response format prompt model force json answer structured output
---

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
    name: llama3.2  # leave out: the default model
    timeout: 60s                  # the call fails when there is no answer in 60s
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

## Structured output: always the same JSON fields

When a program reads the answer, give the chat a `schema` with the fields that you want:

<div v-pre>

```yaml
# resources/sort.yaml
actionId: sort
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ get('q') }}"
  harness:
    output:
      schema:
        type: object
        required: [topic, urgent]
        properties:
          topic: {type: string}
          urgent: {type: boolean}
```

</div>

Then the output of the step is the JSON itself: `get('sort').topic`. An answer with no JSON, or with a field missing or of the wrong type, fails the step. To ask the model again, or to use a fixed answer, see [Error handling](/workflow/error-handling).

- For a list of records, see [JSON shape](/reference/resources/llm#json-shape-timeout-and-streaming).
- For one of your own labels, a score or data from a document, kdeps has [ready-made jobs](/reference/resources/llm-output). They need no schema.

## Read next

- [LLM resource reference](/reference/resources/llm) - every key, option and detail
- [LLM backends](/workflow/resources/llm-backends) - local and cloud backends, API keys
- [Agent loop](/workflow/agent-loop/) - a chat that calls tools over many rounds
