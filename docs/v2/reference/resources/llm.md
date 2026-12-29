# LLM resource reference

This page lists every field and option. The [overview](/workflow/resources/llm) shows what it does and a first example.


The `chat:` resource sends a prompt to a language model and stores the response as the resource's output. The output is the raw response object - the reply text is at `get('id').message.content`. With `json: true` under `harness.output` the output is the parsed JSON object instead.

## Where it runs

The workflow runs this resource as a step.

## Find it on this page

This page is long. Most readers come for one of these:

| You want to | Go to |
|---|---|
| Choose the model, or see which one a chat uses | [Model resolution order](#model-resolution-order) |
| Put an API key or a default model in one place | [Where config lives](#where-config-lives) |
| Read the reply in the next step | [Accessing output](#accessing-output) |
| Get JSON back, with fixed keys | [JSON response](#json-response) |
| Give the model instructions and earlier turns | [Scenario (conversation history)](#scenario-conversation-history) |
| Let the model call tools | [Function calling](#function-calling) and [Agent loop](#agent-loop) |
| Send a picture or a file to the model | [Vision (file attachments)](#vision-file-attachments) |
| Show the reply word by word | [Stream the reply](#stream-the-reply) |
| Answer from your own documents | [RAG context injection](#rag-context-injection) |
| Pay less for a repeated question | [Keep answers](#keep-answers) |
| Set a timeout | [JSON shape, timeout, and streaming](#json-shape-timeout-and-streaming) |
| Have judges review the answer before it goes out | [Judges](#judges) |

## Key groups

A chat's keys sit in six groups:

| Group | Holds |
|---|---|
| `model` | `name`, `backend`, `timeout`, `streaming`, `thinking`, `cache`, provider caching, sampling (`temperature`, `maxTokens`, ...), provider fields (`ollama*`, `google*`, ...) |
| `context` | `prompt`, `role`, `messages`, `scenario`, `files`, `promptVars`, `goTemplate`, `contextLength`, `fewShot` |
| `harness` | `sections`, `promptMode`, `chainOfThought`, `output` (`json`, `keys`, `schema`, `parser`) |
| `tools` | `list`, `components`, `choice`, `maxRounds`, `skills` |
| `rag` | `knowledge`, `noteText`, `retriever` (`passages`, `topK`, `maxTokens`), `chunk` |
| `guardrails` | `judges`, `judgePreset`, `mask` |

`repo` sits beside the groups: it lists GitHub repositories for the chat (see [Skills](#skills)). So does `loop`: it runs the chat as the agent loop (see [Agent loop](#agent-loop)).

## Defaults and auto values

A chat gets the agent's quality defaults unless it sets a value. `auto` asks kdeps to choose.

```yaml
chat:
  model:
    name: auto            # best of your llm.models, else the best installed model
    retries: auto         # transient failures retry 3 times (chat-retries event); 0 = off
    thinking:
      mode: none          # default: auto on models that reason; none = off
  context:
    contextLength: auto   # the default size (8192 for a local model)
  tools:
    list: auto            # every built-in kdeps tool a workflow can call (default: none)
    maxRounds: auto       # the chat-max-rounds event, 25 (the default)
  guardrails:
    judges: auto          # one call picks up to 3 judges per request (default: none)
```

- On by default: thinking `auto` on models that reason, 3 retries after a transient failure, 25 tool rounds, a context sized for the backend.
- A transient failure is a 429, a 5xx, a refused, reset or dropped connection, a timeout, or a reply that is not JSON. A busy model (429 or 5xx) is retried before the first answer byte, with `Retry-After`, and a setting selects what happens when the retries run out: a named error (default) or a PyBot answer. See [Busy model: retries and fallback](/reference/resources/llm-backends#busy-model-retries-and-fallback). A chat that never gets an answer takes about `(retries + 1) x timeout`, plus 2s, 4s, 8s between attempts. The resource's `onError: retry` repeats all of that: set `retries: 0` when `onError` does the retrying.
- Opt-in: built-in tools (`tools.list: auto`) and the judge roster (`guardrails.judges: auto`). They add tool access or model calls, so a chat never gets them silently. The same keys work on a chat with `loop:`.

## Where config lives

Model selection goes in the resource file. Backend and API keys go in `~/.kdeps/config.yaml`. As a result, you can change backends with no change to your workflow.

```yaml
# resources/my-resource.yaml
chat:
  model:
    name: llama3.2:1b    # which model to call
  context:
    role: user
    prompt: "{{ get('q') }}"
```

```yaml
# ~/.kdeps/config.yaml
llm:
  backend: file                # default: local llamafile, no server install. Also: ollama, openai, anthropic, groq, ...
  # openai_api_key: sk-...
  # anthropic_api_key: sk-ant-...
```

With the default `file` backend, `name: llama3.2:1b` resolves to a local
llamafile. kdeps downloads it one time (about 1.1 GB) and serves it automatically. See
[LLM backends](/reference/resources/llm-backends#the-default-llamafile-file-backend).

Set `name: router` to delegate model selection to the router configured in `~/.kdeps/config.yaml`. See [LLM backends](/workflow/resources/llm-backends) for routing strategies.

Set `name: system` (and/or `backend: system`) to use the configuration of the machine in `~/.kdeps/config.yaml`. It resolves exactly as a field that you do not set, but it shows that this is intentional.

```yaml
# resources/chat.yaml
chat:
  model:
    backend: system   # use llm.backend from ~/.kdeps/config.yaml
    name: system     # use llm.models / the router
  context:
    prompt: "{{ get('q') }}"
```

A `chat` resource can use a cloud model (for example, `name: deepseek-chat`) with no provider key in `config.yaml`. In this condition, `kdeps run` asks for the key at startup. It saves the key as `<provider>_api_key` under `llm:`. If no default backend is set, it also sets `backend:` to that provider. This occurs only in interactive mode. CI and pipes skip the prompt.

## Model resolution order

`model.name` is optional. When omitted, kdeps resolves it in this order:

```text
resource model:  ->  config router (llm.models + strategy)  ->  first llm.models entry
  ->  best installed model by hardware fit (llmfit)  ->  built-in pybot (file backend)
```

- A resource with an explicit `name:` always wins - unless it is the literal `system`, which resolves down this same list.
- Omit `name:` to inherit the machine default, first match wins:
  1. the LLM router, when you set `strategy:` under `llm:`
  2. the first entry of `models:` under `llm:`
  3. on the local file backend, the downloaded model that best fits this machine, when you have [`llmfit`](https://github.com/AlexsJones/llmfit) and a downloaded local model
  4. the built-in `pybot` on the local file backend: a rule-based chatbot, see [Local models](/start/local-models)
- A cloud, gguf, or ollama backend with no model and no `models:` list gives an error at run time. kdeps does not guess a model, because the backend possibly cannot serve it. Set `name:` on the resource or `models:` under `llm:` in `config.yaml`.

## Basic usage

<div v-pre>

```yaml

actionId: llmResource
name: LLM Chat
chat:
  model:
    timeout: 60s                  # fail the resource if the model has not answered in 60s
  context:
    prompt: "{{ get('q') }}"
```

</div>

## Complete reference

<div v-pre>

```yaml
# resources/example.yaml
chat:
  model:
    name: llama3.2:1b    # model name, or "router" to delegate to config
    temperature: 0.7      # 0.0 = deterministic, 2.0 = very random
    maxTokens: 1000       # hard cap on generated tokens
    topP: 0.9             # nucleus sampling threshold (0.0 to 1.0)
    frequencyPenalty: 0.0 # penalises tokens that have appeared frequently (-2.0 to 2.0)
    presencePenalty: 0.0  # penalises any token that has appeared at all (-2.0 to 2.0)
    subagent: qwen3       # the model of this chat's subagents (default: this chat's model)
  context:
    role: user            # role for this message: user, assistant, system

    prompt: "{{ get('q') }}"  # the prompt; supports {{ }} interpolation

    contextLength: 8192   # the context of the model, in tokens
```

</div>

## History, tools, and files

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    # pre-fill the conversation history before the prompt
    scenario:
      - role: system
        prompt: You are a helpful assistant.
      - role: assistant
        prompt: I am ready to help!

    # images (for a model with vision) and text files
    files:
      - "{{ get('file', 'filepath') }}"
  tools:
    # let the LLM call other resources as functions
    list:
      - name: calculate
        description: Perform math
        script: calcResource   # actionId of the resource to call
        parameters:
          expression:
            type: string
            required: true

```

</div>

## JSON shape, timeout, and streaming

```yaml
# resources/example.yaml
chat:
  model:
    timeout: 60s               # limit for each model call; a timeout is a transient failure, so retries repeat the call
    streaming: true            # send the reply to the caller while the model writes it
  harness:
    output:
      json: true         # ask the model to return valid JSON
      keys:          # keys to extract from the JSON response
        - answer
        - confidence

      # JSON schema of the answer; kdeps checks each answer against it (implies json: true)
      schema:
        type: object
        properties:
          answer:
            type: string
          confidence:
            type: number
        required:
          - answer
          - confidence

```

With `json: true` or a `schema`, the output of the step is the JSON object or list itself: `get('llm').answer`. kdeps takes the JSON out of a code fence or out of the text around it. The step fails, so `flow.onError` applies, when:

- the answer has no JSON, or the JSON is broken or cut off (a higher `model.maxTokens` helps)
- the answer does not match the `schema`

A key from `keys` that the answer does not have is a warning in the log. If the answer has none of the keys, the output is the whole answer.

`schema` works with every provider. OpenAI also limits the model to the schema itself. For that, list all `properties` under `required`.

## Reasoning, few-shot, and extra sampling

```yaml
# resources/example.yaml
chat:
  model:
    # sampling extras
    candidateCount: 1          # number of independent completions (alias: n)
    n: 1                       # alias for candidateCount (OpenAI style)
    minLength: 10              # minimum response length in tokens
    maxLength: 500             # maximum response length in tokens (alias for maxTokens)
    thinking:
      mode: high               # none | minimal | low | medium | high | xhigh | auto
      # budgetTokens: 8000     # omit to use the thinking-budget-high event (16000)
  context:
    fewShot:
      embeddingModel: ""  # embedding model for semantic few-shot selection (requires selectK)
      embeddingBackend: "" # backend serving the embedding model above

  harness:
    # chain-of-thought / few-shot
    chainOfThought: false      # inject step-by-step reasoning prefix into system prompt
```

## Provider fields

```yaml
# resources/example.yaml
chat:
  model:
    # anthropic-specific
    promptCaching: false           # add prompt-caching beta header; Anthropic only
    anthropicExtendedOutput: false # enable 128K output; adds interleaved-thinking beta header
    anthropicBetaHeaders: []       # additional anthropic-beta header values

    # openai-specific
    openAILegacyMaxTokens: false   # send max_tokens instead of max_completion_tokens
    openAIWebSearch: false         # OpenAI server-side web search; search-capable models only

    # google-specific
    googleCachedContent: ""    # name of a Google AI CachedContent resource to attach
    googleHarmThreshold: 0     # safety filter: 0=unspecified, 1=block-none, 2=block-few, 3=block-some, 4=block-most
    googleCloudProject: ""     # Vertex AI GCP project ID
    googleCloudLocation: ""    # Vertex AI region (e.g. "us-central1")

    # ollama-specific
    ollamaThink: false         # enable Ollama extended thinking
    ollamaKeepAlive: ""        # keep model loaded after request (e.g. "5m", "1h")
    ollamaPullModel: false     # auto-pull model if not present
    ollamaPullTimeout: ""      # timeout for model pull (e.g. "10m")
```

## Advanced parameters

Full sampling control. All fields are optional. A field that you leave out takes its value from `resource_defaults.chat` in `~/.kdeps/config.yaml`, and then the default of the provider. The one exception is `temperature`: without a value, kdeps sends `0`, so the same prompt gives answers that are as equal as possible. OpenAI reasoning models take no `temperature`, so kdeps leaves it out there.

`topK`, `repetitionPenalty` and `minLength` go to local models, OpenRouter, Together and a server of your own (`base_url`). OpenAI and the other cloud APIs reject them, so kdeps leaves them out. Anthropic and Google also take `topK`.

```yaml
# resources/example.yaml
chat:
  model:
    temperature: 0.9          # 0.0 = deterministic, 1.0+ = more random/creative
    maxTokens: 500            # hard cap on generated tokens; 0 = model default
    topP: 0.9                 # nucleus sampling -- lower = less diverse vocabulary
    topK: 40                  # top-K sampling -- limits vocabulary to K most likely tokens
    seed: 42                  # fixed seed for reproducible outputs (provider support varies)
    frequencyPenalty: 0.0     # penalises tokens repeated in the output (-2.0 to 2.0)
    presencePenalty: 0.6      # penalises any token that appeared at all (-2.0 to 2.0)
    repetitionPenalty: 1.1    # multiplicative penalty for repetition (1.0 = none; >1 = penalise)
    stopWords:                # stop generation when any of these strings appear
      - "END"
      - "###"
  context:
    prompt: "Write a creative story"
```

## Context length

The context of a model holds the prompt, the history and the answer. `contextLength` sets its size in tokens, from 1024. `model.contextSize` is another name for it.

```yaml
# resources/example.yaml
chat:
  context:
    contextLength: 32768
```

| Backend | What it does |
|---|---|
| `file`, `gguf` | kdeps starts the model server with this context. A larger context needs more memory. |
| `ollama` | Each request asks Ollama for this context (`num_ctx`). |
| Cloud models, your own server | The provider sets the real context. A chat with `loop:` makes a summary of the older turns before the conversation is longer than your value. |

If you do not set it, a local model has 8192 tokens. Change this default with `KDEPS_CTX_SIZE`, `llm.ctx_size`, or `resource_defaults.chat.context_length` in `~/.kdeps/config.yaml`.

All chats of a workflow with the same local model share one server. The server gets the largest context that these chats need. A chat with no `contextLength` needs the default.

## Knowledge recall

Every `chat` call adds [knowledge vault](/workflow/agent-loop/knowledge) notes related to its prompt by default. kdeps refreshes the structural graph (links, tags, frontmatter; no model call).

kdeps follows the graph from the words of the prompt. Then it puts the best notes in a system message after the system prompt: name and summary, and the path when the chat has the `read_file` tool. With `noteText: true`, the text of the notes is there too. The recall token budget sets the limit. kdeps adds nothing when the vault is off, the resource sets `knowledge: false`, or no note matches. Calls write to the vault only with `workflow_notes: true` under `knowledge:`, which logs each call to the workflow's project (see [Workflow mode](/reference/agent-loop/knowledge#workflow-mode)).

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
name: Answer
chat:
  model:
    name: llama3.2:1b
  context:
    prompt: "{{ get('q') }}"
  rag:
    noteText: true       # also the text of the notes, within the recall budget; default false
    # knowledge: false   # skip recall for this call; default true
```

</div>

`knowledge.enabled: false` in `~/.kdeps/config.yaml` turns recall off for every call.

## Scenario (conversation history)

`context.scenario` holds the messages that go before the prompt: the instructions and earlier turns of a conversation. The model gets the `system` messages first, then the `user` and `assistant` messages in the order of the list, then `context.messages`, and the prompt last.

Put instructions in a `system` message. An `assistant` message is text that the model said before, so `kdeps validate` warns when the list starts with one.

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    scenario:
      - role: system
        prompt: |
          You are an expert software developer.
          Always provide code examples.
          Be concise and practical.

      - role: user
        prompt: What is a REST API?

      - role: assistant
        prompt: |
          A REST API is an architectural style for web services.
          It uses HTTP methods (GET, POST, PUT, DELETE) to perform operations.
```

</div>

A prompt expression with no value, such as `get('q')` of a request without `q`, fails the step with `the prompt is empty`, and the caller gets a `400`. A chat with `context.files` or `context.messages` runs without a prompt.

## JSON response

To get structured JSON output:

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "Analyze: {{ get('q') }}"
  harness:
    output:
      json: true
      keys:
        - summary
        - sentiment
        - keywords
        - confidence
```

</div>

Output:
```json
{
  "summary": "...",
  "sentiment": "positive",
  "keywords": ["ai", "machine learning"],
  "confidence": 0.95
}
```

## Judges

`guardrails.judges` reviews the answer before the resource finishes. The judges run in parallel. If any rejects, the chat runs again with their feedback, and the panel reviews the revision. Agent mode's [judge panel](/workflow/agent-loop/judges) runs on the same engine.

```text
chat -> judges (parallel) -> all approve? -> output
              | any rejects
              v
        chat again with the feedback -> judges again
```

<div v-pre>

```yaml
# resources/notes.yaml
chat:
  context:
    prompt: "Write release notes for {{ get('version') }}"
  tools:
    list:
      - name: changelog            # a tool of this chat; judges may borrow it
        description: Read the changelog
        script: changelogTool      # the resource that runs the tool
  guardrails:
    judges:
      - name: complete
        criteria: Every change in the changelog is listed.   # the rubric the judge reviews against
        allowedTools: [changelog]         # only this chat's tools or tools.components
        maxRounds: 5               # its tool rounds; 0 = the judge-max-rounds event
      - name: format
        graders:                   # checks without a model call; a failure rejects
          - kind: not_contains     # exact | contains | not_contains | regex | json | expr
            pattern: TODO
```

</div>

- Each judge uses the chat's model and replies with a JSON verdict. It sees the rendered prompt and the answer, not the conversation.
- Reviews per answer: the `judge-iterations` event (2). When the reviews run out, the output is the last revision, which no judge read. The log shows a warning.
- A judge that fails or replies without a verdict approves: judges never fail the resource. The log shows a warning with the reason.
- In a chat with `loop:`, `allowedTools` can name the tools of the loop. The revision runs in the loop too, with its tools and its session.

The output has the decision of the judges in `judges`, next to `message`. With `harness.output.json: true`, the output has only the keys of the model, so look in the log.

| Key | Value |
|---|---|
| `judges.approved` | `false` when a judge rejected the answer in the last review |
| `judges.reviews` | how many times the judges read an answer |
| `judges.feedback` | what the last review rejected: a list of `name: feedback` |
| `judges.noVerdict` | the judges that gave no verdict, each with the reason |

Use it to stop an answer that the judges did not approve:

<div v-pre>

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [notes]
validations:
  check:
    - get('notes').judges.approved
  error:
    code: 422
    message: The release notes did not pass the review.
apiResponse:
  success: true
  response:
    notes: "{{ get('notes').message.content }}"
```

</div>

`judgePreset` uses the panel of a preset. Do not also list judges:

```yaml
chat:
  context:
    prompt: "Write a design for {{ get('feature') }}."
  tools:
    list:
      - name: read_file          # the preset's judges may use the chat tools they name
  guardrails:
    judgePreset: design-review   # assets/presets/design-review.yaml: scope, clarity, failure-modes, readiness
```

An unknown preset, a preset with no judges, or a grader with a pattern that it cannot read is an error of `kdeps validate` and `kdeps run`. A preset in the `presets/` folder of the workflow also works.

## Hide personal data

`guardrails.mask` hides personal data from the model. The model gets a placeholder in place of each value, and kdeps puts the values back in the answer:

<div v-pre>

```yaml
chat:
  model:
    name: gpt-4o-mini
  context:
    prompt: "Answer this customer: {{ get('q') }}"
  guardrails:
    mask: true
```

</div>

```text
request    I am ann@example.com, call me at +31 6 1234 5678.
model gets I am [EMAIL_1], call me at [PHONE_1].
model says I will write to [EMAIL_1].
answer     I will write to ann@example.com.
```

| `mask:` | What the model does not get |
|---|---|
| left out, or `false` | Nothing is hidden (the default) |
| `true` | Every kind in the next table |
| a list, such as `[email, phone]` | These kinds |
| a mapping: `kinds`, `words`, `patterns` | The kinds (all of them without `kinds`), and also your own words and patterns |

| Kind | What kdeps finds |
|---|---|
| `email` | Email addresses |
| `iban` | Bank account numbers with correct check digits |
| `card` | Payment card numbers with a correct check digit |
| `ssn` | Social security numbers of the United States, as `123-45-6789` |
| `ip` | IPv4 and IPv6 addresses |
| `phone` | Phone numbers with a country code (`+31 ...`), with a first `0`, or as `555-123-4567` |

kdeps does not know which words are names. Give the names, and the numbers of your own company:

<div v-pre>

```yaml
  guardrails:
    mask:
      words: ["{{ get('name') }}", "{{ get('names') }}"]   # one text, or a list from an earlier step
      patterns:
        CUSTOMER: 'C-\d{6}'                                # C-123456 becomes [CUSTOMER_1]
```

</div>

- The mask covers every call of the chat: the system prompt, the history, tool results, files of text, judges, subagents, and each round of a chat with `loop:`. The arguments of a tool call have the values again, so the tools work.
- The answer has the values while it streams too. The reasoning of the model keeps the placeholders.
- `words` match whole words, and capital letters make no difference.
- kdeps finds a value by its form, so it can miss one, or hide a number that only looks like a phone number. Pictures go to the model as they are, and `kdeps validate` warns about them.
- A conversation that `loop.session` keeps has the values, because it stays on your computer.
- A chat on PyBot gets the values, because PyBot runs on your computer and does not know what a placeholder is.

In an [eval](/reference/workflow/testing), the `prompt` of `assert.steps` is what the model gets, so a test can check that a value is hidden. To hide values in a text that goes to another place, such as a log or a database, use [`mask()`](/reference/expression-functions#mask-text-kind).

## Harness sections

`harness.sections` adds the agent loop's system-prompt sections to the chat, in the order listed, ahead of its other instructions:

```yaml
chat:
  context:
    prompt: "Summarize {{ get('url') }}."
  harness:
    sections: [accuracy, honesty, output]   # assets/harness/<name>.yaml, kind: preamble-section
```

Any `preamble-section` entry works (`accuracy`, `honesty`, `output`, `scope`, `safety`, ...), including your overrides in `~/.kdeps/harness/` and in the `harness/` folder of the workflow. Your own file needs `kind: preamble-section`. A section you disabled adds nothing. An unknown name is an error of `kdeps validate` and `kdeps run`.

## Prompt mode

`promptMode` sets how the `harness.sections` text goes on the requests after the first in a tool loop:

```yaml
chat:
  harness:
    sections: [accuracy, honesty]
    promptMode: summary          # full (default): every request; summary: one line per section; auto: summary except on anthropic and openai
```

The first request always sends the full sections. A summary line is the section's `summary:` field.

## Skills

`tools.skills` gives the chat skills. kdeps reads each listed folder of `SKILL.md` files (or one skill file). The skill names and descriptions go into the system prompt. The model reads one skill in full with the `load_skill` tool:

```yaml
chat:
  context:
    prompt: "Release {{ get('version') }}."
  tools:
    skills: [skills]   # skills/deploy/SKILL.md -> skill "deploy"; relative to the run's working folder
```

Start each `SKILL.md` with its name and description. The model reads the description to decide when to use the skill:

```markdown
---
name: deploy
description: How to deploy a release. Use it when the user asks for a deploy.
---

1. Run the tests ...
```

Without `name:`, the folder names the skill. Without `description:`, `kdeps validate` shows a warning. A path with no skills is an error. A skill marked `hidden: true` is not offered.

An entry can also be a [GitHub ref](/reference/workflow/input-sources#skill-and-github-sources), such as `acme/skills/deploy@v1.2.0`. A local path with the same name wins.

`repo` gives the chat whole GitHub repositories:

```yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  repo:
    - acme/skills            # has SKILL.md files: they join tools.skills
    - acme/handbook@main     # has none: its README.md joins the system prompt
```

The skills and the text of a repository go to the model as instructions. Name only repositories you trust, and pin a commit when the text must not change.

## Agent loop

`loop:` runs the chat as the kdeps agent loop: the model calls built-in tools over many rounds, with compaction, and requests with the same session id continue one stored conversation.

```yaml
# resources/assistant.yaml
chat:
  model:
    name: llama3.2:1b
  context:
    prompt: "{{ get('q') }}"
  loop:
    tools: [read_file, edit_file, bash_exec]   # built-in tools by name; omit to offer all of them
    maxRounds: 25                              # model calls per request, the answer included; 0 = the agent default
    session: "{{ get('session') }}"            # same id = same conversation; omit for a fresh one each request
  harness:
    promptMode: auto                           # harness text after the first request (default full)
  guardrails:
    judges: auto                               # opt-in: automatic judge roster; a listed roster replaces it
```

`loop:` takes three forms:

| `loop:` | What the chat does |
|---|---|
| left out, or `false` | One model call (the default) |
| `true` | The agent loop with its defaults: every built-in tool, the default round limit, a fresh conversation each request |
| a mapping | The agent loop with the rules you set: `tools`, `maxRounds`, `session`, `memory` |

```yaml
chat:
  model:
    name: llama3.2:1b
  context:
    prompt: "{{ get('q') }}"
  loop: true
```

`tools: none` offers the model no tools. The loop then only keeps the conversation, and kdeps sends none of its tool instructions. Use it for a chat that remembers the conversation:

<div v-pre>

```yaml
chat:
  model:
    name: llama3.2:1b
  context:
    prompt: "{{ get('message') }}"
    scenario:
      - role: system
        prompt: You are a helpful assistant.
  loop:
    tools: none
    session: "{{ info('sessionId') }}"   # one conversation for each browser (session cookie)
```

</div>

`session` keeps one conversation, in `~/.kdeps/sessions`. A chat with no `session` is not saved. `keep: 30d` deletes a conversation 30 days after its last message. When the chats of a workflow have different times, kdeps uses the longest one for conversations that nobody opens again. When one of them has `session` and no `keep`, it keeps those. `memory: true` keeps facts across all sessions of the project, as notes in `~/.kdeps/notes`. All callers share those facts, so do not turn it on for a public chat. See [Persistent memory](/workflow/agent-loop/memory).

The loop is off unless you ask for it: with `loop: true` and no `tools:` list, the model can call every built-in tool, including `bash_exec` and `edit_file`. List the tools a chat needs when its prompt carries text you do not control. `kdeps validate` and `kdeps run` warn when a `public: true` route reaches a loop with no `tools:` list.

```text
request -> chat (loop) -> tool rounds -> reply -> next resource
                 ^                |
                 +-- session -----+   stored under the workflow name + session id
```

- `tools` can also name a [connector of the project](/reference/resources/connectors#your-own-connector) (`components/NAME/tool.yaml`). A loop with no `tools:` list does not offer it.
- The loop uses the rest of the chat too: the system prompt in `context.scenario`, `context.messages`, `context.files`, `skills`, the settings under `model`, and `harness.output`. kdeps adds the system prompt to its own instructions for the loop. On each request, `context.messages` goes before the stored conversation of `session`, so set one or the other for history.
- `model.timeout` limits each model call, not the full turn.
- The model can also call the steps, components, MCP servers and A2A agents under `tools`. See [Your own tools in a loop](#your-own-tools-in-a-loop).
- The loop does not use `tools.list: auto`, `tools.choice`, `tools.maxRounds` or `rag.chunk`. `kdeps validate` warns about them. Use `loop.tools` and `loop.maxRounds`.
- The output has the plain chat shape: the reply is at `get('id').message.content`. Judges under `guardrails` review it as usual.
- How many tool rounds a turn takes depends on the task. A one-step task ends after that action. A larger task keeps going. Each round adds what happened to the context, and the task at hand stays in front of that context. After 8 tool rounds, the loop waits for a done signal before the next resource runs. The model ends with a line that is exactly `OK: everything is done`, or a line that is only `OK`. kdeps then marks the job and every task finished. A reply without that signal gets `nudge-done-signal` (twice) and then one tool-free request. If the signal is still missing, the reply says the job is not finished.
- File tools stay inside the workspace: the working directory of `kdeps run`, or `KDEPS_WORKSPACE_ROOT`. For a path outside it, the run waits for a person: `kdeps approve` lists the path.
- With the `interactive` input source, each line of the prompt is one request to this chat. See [Input sources](/reference/workflow/input-sources#interactive-source).
- `loop.maxRounds` counts the model calls. The last one has no tools, because it must give the answer: `maxRounds: 5` is at most 4 tool rounds and the answer. In a chat without `loop:`, `tools.maxRounds: 5` is 5 tool rounds.
- An unknown tool name fails the resource and lists the built-in tools. `subagent`, `ask_question` and `load_tools` come with every loop that has tools, so you do not need to list them.

### Subagents in a loop

`loop.subagents` sets what the [subagents](/workflow/agent-loop/subagent) of the loop can do. With `tools: all`, each one has the tools of the loop and works in its own copy of the git repository.

```yaml
chat:
  loop:
    subagents:
      tools: all        # read-only (default) | all
      parallel: 29      # how many run at the same time
      workers: [http://192.168.1.60:8200]   # run them on other computers (kdeps worker)
```

The [subagents reference](/reference/agent-loop/subagent#settings-of-the-subagents) lists every key.

### Your own tools in a loop

`loop.tools` names built-in tools and components of the project. `tools.list` and `tools.components` work as in a [chat without a loop](/reference/workflow/tools), so a step, an MCP server or another agent can be a tool of the loop:

<div v-pre>

```yaml
# resources/support.yaml
actionId: support
chat:
  context:
    prompt: "{{ input('message') }}"
  loop:
    tools: [read_file]      # built-in tools, and names from components/
  tools:
    list:
      - name: find_order
        description: Find an order by its number
        script: findOrder                  # actionId of a step
        parameters:
          id: {type: integer, description: The order number, required: true}
```

</div>

- With `loop.tools: none`, the loop has the tools under `tools` and no other built-in tool than `subagent`, `ask_question` and `load_tools`.
- A tool of the project replaces a built-in tool that has the same name.
- The [permission mode](/reference/safety) is checked for each step that the tool runs, as in a chat without a loop. To set the tier of the tool itself, name it under `tools:` in your policy file.

## Stream the reply

With `model.streaming: true`, a caller can read the reply while the model writes it. The caller asks for it with the header `Accept: text/event-stream`. Any other caller gets the usual JSON answer.

<div v-pre>

```yaml
# resources/chat.yaml
actionId: chat
chat:
  model:
    name: llama3.2:1b
    streaming: true
  context:
    prompt: "{{ get('message') }}"
```

</div>

```bash
curl -N http://localhost:16395/api/v1/chat \
  -H "Accept: text/event-stream" \
  -H "Content-Type: application/json" \
  -d '{"message": "Say hi."}'
```

```text
event: text
data: {"actionId":"chat","text":"Hi"}

event: text
data: {"actionId":"chat","text":" there."}

event: done
data: {"success":true,"data":{"reply":"Hi there."},"meta":{...}}
```

| Event | Data |
|-------|------|
| `text` | The next piece of the reply of the step `actionId` |
| `restart` | Remove the text of this `actionId`: the model answers again, after a tool call or a failed attempt |
| `done` | The full answer: the same JSON that a caller without a stream gets. The last event |
| `error` | The full error answer, when the request fails after the first `text`. The last event |

The `text` events are a preview. Show the answer of `done` when it comes.

- A request that fails before the first event gets the usual error status and JSON, not a stream.
- Every chat with `streaming: true` sends its text, also one that is not the last step. Set it only on the chat whose text the caller may see.
- kdeps sends no `text` events for a chat with judges, `harness.output` as JSON, an output parser or `streamThinking`: the text is not final or not text. The caller gets `done`.
- While a chat offers tools, its text stops at the first `{`, `[`, `<` or backtick, because a tool call can start there. `done` has the full reply.
- A chat in a `before:` or `after:` step sends no text.

In a browser, read the body of `fetch`, because `EventSource` cannot send a `POST`:

```js
const r = await fetch('/api/v1/chat', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json', Accept: 'text/event-stream' },
  body: JSON.stringify({ message }),
});
if (!r.headers.get('Content-Type').startsWith('text/event-stream')) {
  throw new Error((await r.json()).error.message);
}
const reader = r.body.pipeThrough(new TextDecoderStream()).getReader();
let buffer = '';
for (;;) {
  const { value, done } = await reader.read();
  if (done) break;
  buffer += value;
  const events = buffer.split('\n\n');
  buffer = events.pop();                      // the last part is not complete yet
  for (const event of events) {
    const [, name, data] = event.match(/^event: (.*)\ndata: (.*)$/);
    console.log(name, JSON.parse(data));
  }
}
```

The `chatgpt-clone` example shows each reply this way.

## Vision (file attachments)

Process images (set a vision-capable `name:` under the resource's `model:`):

<div v-pre>

```yaml
# resources/example.yaml
chat:
  model:
    name: llama3.2-vision
  context:
    prompt: "Describe this image"
    files:
      - "{{ get('file', 'filepath') }}"  # From upload
      - "./images/example.jpg"            # From filesystem
```

</div>

kdeps sends each file in the form that the provider needs:

| File | What the model gets |
|---|---|
| JPEG, PNG, GIF, WebP and other images | The image |
| Text: `.txt`, `.md`, `.csv`, `.json`, code | The text, below the prompt, with the file name |
| PDF, Word, Excel, PowerPoint, OpenDocument | The text, below the prompt, with the file name. A sheet is CSV, other text and the tables of a PDF are Markdown |
| ZIP, sound, a scanned PDF and other files without text | Nothing. The step fails with an error |

- A PDF or an Office file is sent in full. For a long one, use [`load_document`](/reference/resources/loader) and send only the parts that you need.
- One entry can give a list of paths: `"{{ info('files') }}"` attaches all uploads.
- If the request has no such upload, the answer is a 400 error. To make the file optional, use `"{{ default(get('file', 'filepath'), '') }}"`.
- An entry is a path, not a URL.

## Function calling

Enable LLMs to call other resources:

<div v-pre>

```yaml
# resources/llm-with-tools.yaml
actionId: llmWithTools
chat:
  context:
    prompt: "{{ get('q') }}"
  tools:
    list:
      - name: calculate
        description: Perform mathematical calculations
        script: calcTool
        parameters:
          expression:
            type: string
            description: Math expression (e.g., "2 + 2")
            required: true

      - name: search_db
        description: Search the database
        script: dbSearchTool
        parameters:
          query:
            type: string
            description: Search query
            required: true
          limit:
            type: integer
            description: Max results
            required: false
```

</div>

### Tool loop behavior

kdeps runs the tool loop one call at a time, on all backends. If a model
returns many tool calls in one turn, kdeps runs only the first call. In a batch,
later calls use a state that the model only guessed. The model did not see the
real results of the earlier calls. With one call for each turn, the loop is a
real step-by-step loop. Each call uses the real output of the previous tool.

To run calls in batches again, set `KDEPS_ALLOW_MULTI_TOOL=1`.
`tools.maxRounds` on the `chat:` resource sets the maximum number of rounds.
Without it (or with `auto`), the `chat-max-rounds` event sets the maximum (25).

The loop's call guard applies per chat call: a [call-budget event](/reference/agent-loop/events-guards#call-budget-events) (`web-call-budget`, or your own with `tools:` and `distinctCalls:`) blocks new different calls to its tools when the budget is empty. If the model repeats a call, it gets the first result again, and the tool does not run again. After a call that can change something (`write_file`, `bash_exec`, `http_request`), reads, searches and commands run again. A call that acts, such as `email_send`, still runs only once for the same arguments. If a call repeats more than `identical-tool-calls` (3) times, the chat answers. kdeps cuts a tool result to the `tool-result-truncate` event (8192 bytes, and keeps the start and the end). It cuts a tool error to `tool-error-truncate` (500).

A model can write a tool call as text, not as a structured call (`<tool_call>`, `<invoke>`, `<function=...>`, DeepSeek DSML, or a bare JSON call). kdeps parses and runs this call (see [Fenced tools](/workflow/agent-loop/fenced-tools)). A call in a markdown fence is an example and does not run. kdeps ignores a call to a tool that the chat does not list.

kdeps cleans the answer of a chat with tools. It removes `[MEMORY: ...]` markers, tool-call markup, a `<tool_response>` that the model wrote, and `<File>` wrappers. For a `harness.output.json` chat, the JSON parser does this work.

kdeps does not always accept a text answer that ends the tool loop:

- A failed call that the model reports as done gets `nudge-unresolved-failure`.
- A limit that the model invents ("I can't access the files") gets `nudge-self-limit`.
- An action that the model claims with no tool call gets `nudge-unbacked-claim`.
- After 8 tool rounds, a text answer with no done signal gets `nudge-done-signal`. The signal is a line `OK: everything is done` (or a line that is only `OK`). kdeps marks the job and every task finished, then the workflow runs the next resource. A shorter task ends on its answer.

Each nudge occurs a maximum of `maxOccurrences` times (from its harness entry). The model then answers again.

First, kdeps checks each model call against the [request body limit](/reference/security#request-body-size-preflight) of the backend. A request above the limit fails with a clear error. It never goes to the model.

A failed tool call in a workflow chat gets a failure brief after its error. The brief names the folder of a missing path or the lines around a failed `edit_file`. It tells the model to fix the cause and call again. The `failure-briefs` event caps the briefs on one chat call. The default is 5. Later failures return the plain error. The agent loop sends the same brief on its hidden channel. `failure-context-bytes`, `failure-dir-entries`, and `failure-error-bytes` size the brief.

### Longer than the context of the model

If a call is larger than the context of the model, kdeps makes a summary of the older messages and tries again:

- **`context.messages`:** the summary replaces the older messages. The newest messages (at most a quarter of the context) and the prompt stay word for word.
- **Tool results:** the model continues from a summary of the work and the original prompt.
- **`loop.session`:** the summary replaces the older turns in the stored conversation. kdeps learns the size of the context from the first refusal, and later makes the summary before the call.

The harness prompts `compaction-system`, `compaction-user` and `compaction-update-user` make the summary. kdeps summarizes a conversation that is longer than the context in parts. The log shows a warning when a summary replaces messages.

A prompt that is too large by itself fails. If the model cannot make the summary, the call fails too. The model never answers without the conversation.

### kdeps tools (by name)

A tool with no `script` or `mcp` is the kdeps tool of that name. Its description, parameters and code come from its asset, and the call runs through the kdeps API.

```yaml
# resources/research.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  tools:
    list:
      - name: web_search     # asset tool: no script needed
      - name: calculator
      - name: http_request
        description: Fetch one of our status pages   # optional: overrides the asset's description
```

An unknown name fails the resource.

The memory tools (`memory_save`, `memory_search`, `memory_delete`, `memory_query`) use the [memory of the project](/workflow/agent-loop/memory). `knowledge_recall` reads the [knowledge vault](/workflow/agent-loop/knowledge) notes related to a query.

A chat can use an OpenRouter free model (`backend: openrouter`, an id ending in `:free`). If the provider rate-limits or refuses the request, the chat moves to the next free id (`openrouter-provider-limit`, `openrouter-refusal` events). It stays on the id that answered. Free-model requests share the `openrouter-free-per-minute` queue.

`subagent` hands a task to a fresh chat call. It has not seen this chat and gets only the chat's read-only tools (`read_file`, `web_search`, `calculator`, ...), never a write tool or another subagent. It returns a plain-text report as the tool result.

```yaml
chat:
  context:
    prompt: "Review {{ get('path') }} for security issues."
  tools:
    list:
      - name: subagent     # the model calls it with task, optional instructions and tools
      - name: read_file    # read-only: the subagent may use it
      - name: write_file   # not read-only: only this chat may use it
```

A subagent uses the model of the chat. Set another one in `model.subagent`, for example a smaller model for simple reading work. Without it, `subagent:` under `llm:` in `~/.kdeps/config.yaml` counts. The [subagents reference](/reference/agent-loop/subagent#the-subagent-channel) lists the values.

When a reply of the model opens with two or more `subagent` calls, they run at the same time. Other calls run one at a time: the model gets the result of the first and the names of the calls that did not run. The tokens of a subagent count in the `usage` of the chat.

Its prompt is the `subagent-system` harness. Its tool rounds are the `subagent-max-rounds` event.

### Component tools (opt-in allowlist)

Expose shipped or installed components as LLM function-calling tools:

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "Research {{ get('q') }} and summarize the findings."
  tools:
    components:
      - web_scraper
      - web_search
```

## Chain-of-thought

`chainOfThought: true` injects a "think step-by-step" system prompt prefix before the first system message. The model reasons explicitly before answering. Works with any provider.

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  harness:
    chainOfThought: true   # prepend CoT instruction to the system prompt
```

## Semantic few-shot selection

When you have many examples and want semantic (embedding-based) selection instead of word-overlap, set `fewShot.embeddingModel` and `fewShot.embeddingBackend`. kdeps selects the K most similar examples by embedding cosine similarity.

```yaml
# resources/classifier.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    fewShot:
      selectK: 3
      embeddingModel: text-embedding-3-small   # embedding model for similarity ranking
      embeddingBackend: openai                 # backend that serves the embedding model
      examples:
        - role: user
          prompt: What color is the sky?
        - role: assistant
          prompt: blue
        # ... many more examples
```

You must set `fewShot.selectK`. If you do not configure an embedding model, kdeps uses word-overlap.

## Provider-specific options

Some `chat:` fields apply to one backend only: Anthropic prompt caching and beta headers, Google cached content and safety thresholds, Vertex AI routing, Ollama native options and streaming, the OpenAI legacy token parameter. You set them on each resource, not in `config.yaml`. The page of each backend documents them:

- [LLM backends](/workflow/resources/llm-backends) - `promptCaching`, `cacheControl`, `anthropicExtendedOutput`, `anthropicBetaHeaders`, `googleCachedContent`, `googleHarmThreshold`, `googleCloudProject` / `googleCloudLocation`, `ollamaThink` / `ollamaKeepAlive` / `ollamaPullModel`, `openAILegacyMaxTokens`, `openAIWebSearch`, Ollama `streaming`
- [LLM provider reference](/reference/llm-server/providers) - per-provider config snippets and model names

## Sampling: candidate count

`candidateCount` (or its alias `n`) requests N independent completions from the model. `message.content` is the first one, and `candidates` lists the text of all of them. Not all providers support multiple candidates.

```yaml
# resources/example.yaml
chat:
  model:
    candidateCount: 3   # generate 3 independent completions
  context:
    prompt: "{{ get('q') }}"
  # model.n: 3 is the same (OpenAI style)
```

## Sampling: length bounds

`minLength` and `maxLength` set lower and upper bounds on generated token count. `maxLength` is an alias for `maxTokens`.

```yaml
# resources/example.yaml
chat:
  model:
    minLength: 50      # minimum response length in tokens
    maxLength: 500     # maximum response length in tokens (alias for maxTokens)
  context:
    prompt: "{{ get('q') }}"
```

## Few-shot prompting

Inject example user/assistant pairs before the conversation to demonstrate the expected output format. The model follows the pattern in the examples.

<div v-pre>

```yaml
# resources/classifier.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    fewShot:
      examples:
        - role: user
          prompt: What color is the sky?
        - role: assistant
          prompt: blue
        - role: user
          prompt: What color is grass?
        - role: assistant
          prompt: green
```

</div>

### Dynamic example selection

When you have many examples, `fewShot.selectK` picks the K most relevant to the current prompt using word-overlap similarity:

<div v-pre>

```yaml
# resources/classifier.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    fewShot:
      selectK: 3   # pick 3 most similar examples
      examples:
        - role: user
          prompt: What color is the sky?
        - role: assistant
          prompt: blue
        # ... many more examples
```

</div>

### Token budget for examples

`fewShot.maxTokens` caps the total tokens used by examples, implementing the LengthBasedExampleSelector pattern. Useful when your example pool is large and you want to stay within context limits:

<div v-pre>

```yaml
# resources/classifier.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
    fewShot:
      selectK: 10          # pick up to 10 similar examples
      maxTokens: 500       # but never use more than 500 tokens total
      examples:
        - role: user
          prompt: What color is the sky?
        - role: assistant
          prompt: blue
        # ... large example bank
```

</div>

You can use the two fields together. First, `fewShot.selectK` ranks examples by similarity. Then `fewShot.maxTokens` cuts the result to the token budget. kdeps always keeps pairs (user + assistant) complete.

## RAG context injection

`rag.retriever.passages` gives the model text that an earlier step found. kdeps puts the passages in one system message, `Retrieved context:`, after your own system messages. An entry is one text, or an expression that gives a list of texts. The example reads the results of a [`vector_store`](/reference/resources/vector-store) step with the name `search`, so the step needs `flow.requires: [search]`.

<div v-pre>

```yaml
# resources/rag-chat.yaml
actionId: ragChat
flow:
  requires: [search]
chat:
  context:
    prompt: "{{ get('q') }}"
    scenario:
      - role: system
        prompt: Answer using only the retrieved context.
  rag:
    retriever:
      passages:
        - "{{ map(fromJSON(get('search')).results, #.content) }}"
```

</div>

### Contextual compression

`retriever.topK` keeps only the K chunks most relevant to the current prompt (Jaccard word-overlap similarity). Useful when a vectorstore returns many results but you only want the most relevant ones:

<div v-pre>

```yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  rag:
    retriever:
      passages:
        - "{{ map(fromJSON(get('search')).results, #.content) }}"
      topK: 5   # keep 5 most relevant chunks
```

</div>

### Token budget for retriever chunks

`retriever.maxTokens` sets the maximum total tokens of all added chunks. kdeps adds chunks in the order of their similarity score, until it gets to the budget:

<div v-pre>

```yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  rag:
    retriever:
      passages:
        - "{{ map(fromJSON(get('search')).results, #.content) }}"
      topK: 10           # pick 10 most relevant
      maxTokens: 1000    # but never use more than 1000 tokens
```

</div>

When combined, `retriever.topK` selects by relevance first, then `retriever.maxTokens` prunes the result to the token budget.

## Long documents in parts

A document can be longer than the context of the model. Give it in `rag.chunk.text`, and put only the task in `context.prompt`. kdeps splits the text and asks the model about each part.

<div v-pre>

```yaml
chat:
  context:
    prompt: List the risks in this contract.
  rag:
    chunk:
      text: "{{ input('fileContent') }}"
      combine: true         # one final answer from the answers to all parts
```

</div>

Each call has the prompt, then the number of the part, then the part. A text that fits in one part goes in one call.

| Field | Meaning |
|---|---|
| `text` | The text to split. Without it, kdeps splits `context.prompt`, and each call has only its part of the prompt. |
| `combine` | `true` asks the model for one final answer from the answers to the parts. You can also write your own instruction: `combine: Keep the five largest risks.` Many answers go in more than one round. |
| `size` | The length of a part in characters (or in tokens with `splitter: token`). The default is made for the context of the model, with a maximum of 40000 characters. |
| `overlap` | The characters that two adjacent parts share. The default is 0. |
| `splitter` | `recursive` (default), `markdown` or `token`. |

- Without `combine`, the answer is all replies in order, with an empty line between them. With `harness.output.json: true`, it is a list with one object for each part.
- With `combine` and `harness.output.json: true`, the answer is one object.
- kdeps asks about more than one part at the same time. A local model gets only as many calls as it can answer at once.
- Without `size`, kdeps makes the parts smaller when the model says that a part is too long. With `size`, the step fails and the error names the part.
- `usage` adds up all calls.

## Prompt variables

`context.promptVars` gives names to values. `{{ name }}` in the prompt or in a `scenario` message is replaced by the value. The value is data: an expression inside it does not run.

<div v-pre>

```yaml
chat:
  context:
    promptVars:
      tone: friendly
      customer: "{{ get('customer') }}"
    prompt: "Write a {{ tone }} reply to {{ customer }} about: {{ get('q') }}"
```

</div>

With `goTemplate: true`, the prompt is a [Go template](https://pkg.go.dev/text/template) over the same names, with conditions and loops: `{{if .customer}}Dear {{.customer}}{{end}}`. Put kdeps expressions in `promptVars`, not in the template.

## Output parsers

`harness.output.parser` tells the model which form the answer must have, and changes the answer to that form. The result is in `message.content`.

| `parser` | `message.content` |
|---|---|
| `simple` | The text without spaces around it |
| `boolean` | `true` or `false` |
| `csv` | A JSON list of the values |
| `enum:red,blue` | One of the listed values |
| `regex:(?P<year>\d{4})` | A JSON object with the named groups |
| `regex_dict:city=City,year=Year` | A JSON object with one field for each label in the text |
| `structured` | The JSON object of a fenced `json` block. Each value must be text: an object with a number stays as the model wrote it |
| `combining:boolean,simple` | The first parser that can read the answer |

An answer that the parser cannot read stays as the model wrote it, and the log shows a warning.

## Examples

### Simple q&A

<div v-pre>

```yaml
# resources/example.yaml
chat:
  model:
    name: llama3.2:1b
    timeout: 30s
  context:
    prompt: "{{ get('q') }}"
    scenario:
      - role: system
        prompt: Answer questions concisely.
  harness:
    output:
      json: true
      keys:
        - answer
```

</div>

### Code generation

<div v-pre>

```yaml
# resources/example.yaml
chat:
  model:
    name: llama3.2:1b
    timeout: 60s
  context:
    prompt: "Write a Python function that {{ get('task') }}"
    scenario:
      - role: system
        prompt: |
          You are an expert Python developer.
          Write clean, documented code with type hints.
  harness:
    output:
      json: true
      keys:
        - code
        - explanation
```

</div>

### Multi-resource pipeline

<div v-pre>

```yaml
# resources/classifier.yaml
# Fast classification resource
actionId: classifier
chat:
  context:
    prompt: "Classify this query: {{ get('q') }}"
  harness:
    output:
      json: true
      keys:
        - category
        - confidence

---
# resources/detailed-response.yaml
# Detailed response (only runs when confidence >= 0.8)
actionId: detailedResponse
flow:
  requires: [classifier]
validations:
  skip:
  - get('classifier').confidence < 0.8

chat:
  model:
    timeout: 120s
  context:
    prompt: |
      Category: {{ get('classifier').category }}
      Query: {{ get('q') }}
      Provide a detailed response.
```

</div>

## Keep answers

Set `model.cache` to keep the answer to a request. When the same request comes again within that time, kdeps gives the same answer and does not call the model. Use it for questions that many callers ask, or for a list with repeated items.

```yaml
# resources/example.yaml
chat:
  model:
    name: gpt-4o-mini
    cache: 1h                    # 30s, 5m, 1h or 7d; not set: each request calls the model
  context:
    prompt: "Give the category of this ticket: {{ input('ticket') }}"
```

- The request is the same when the prompt after interpolation, the messages before it, the model, the tools and the settings are all the same. A date in the prompt, or the history of a session, makes it a new request.
- The output has `cached: true`, and `usage` is 0. A JSON answer has only the keys of the model.
- kdeps does not keep an error, an answer that is cut off, or an answer that is not the JSON you asked for.
- All callers of the workflow share the answers. If an answer must differ for each caller, put what makes it differ in the prompt.
- The answers are only in memory, at most 1000 of them. They are gone when the workflow stops or restarts.
- Tools run again each time. Only the answers of the model are kept.
- Two requests that come at the same time both call the model.
- A chat with `loop:` does not use `cache`.

## Accessing output

```yaml
# resources/example.yaml
flow:
  requires: [llmResource]
apiResponse:
  response:
    answer: get('llmResource').message.content   # reply text
    raw: get('llmResource')                      # full response object
    tokens: get('llmResource').usage.totalTokens # also promptTokens and completionTokens
    parsed: get('llmResource').answer            # if output.json: true with key "answer"
```

`usage` adds up all model calls of the step, tool rounds included. It is there when the provider reports token counts. A JSON answer has only the keys of the model: read its tokens with `usage('llmResource')`. See [Usage and cost](/workflow/usage).

`cached: true` is in the output when the answer comes from [`model.cache`](#keep-answers).

`truncated: true` is in the output when the model stopped at its limit for the length of an answer, so the end of the answer is missing. kdeps also writes a warning to the log. Set a larger `model.maxTokens`, or ask for a shorter answer.

A failed call fails the resource. The backend can return an HTTP error, have a
timeout, or be unreachable. In these conditions, the resource gives the error
`LLM call failed: <cause>`. The cause is the error text of the provider, if it
sends one. The resource never gives an empty result, so
`get('llmResource').message.content` never resolves to `<nil>`. Use `onError:`
to try again or to use a fallback.

## See also

- [LLM backends](/workflow/resources/llm-backends) - Configure model, backend, API keys, and routing
- [Function calling](/workflow/tools) - LLM function calling
- [Docker deployment](/deploy/docker) - Deploying with local models
