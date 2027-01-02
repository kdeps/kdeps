# Resources overview reference

This page lists every field and option. The [overview](/workflow/resources) shows what it does and a first example.


A resource is a single step in a workflow. It has an ID, optional dependencies, optional validation, and exactly one action. kdeps builds a dependency graph from all resources and runs them in order.

## Where it runs

Every resource type runs in the workflow. `requires:` sets the order.

## The shape of a resource

```yaml
# resources/my-resource.yaml
actionId: myResource        # required: unique ID -- used by requires: and get()
name: My Resource           # optional: shown in logs and errors; default: the actionId
description: What it does   # optional
category: api               # optional grouping label

flow:
  requires:                   # like imports -- these run first and must produce output
    - otherResource           # myResource will not run until otherResource is done

  items:                      # optional: run this resource once per item -- see /workflow/items
    - item1
    - item2
  resume: true                # optional: a list that stopped goes on from there in the next run

  loop:                       # optional: repeat while a condition holds -- see /workflow/loop
    while: "loop.index() < 5"

# When the resource runs and what it reads -- see /workflow/validation
validations:
  methods: [POST]                # only run on POST requests
  routes: [/api/v1/endpoint]    # only run on this route
  headers: [Authorization]      # get() reads only these headers; this is not a gate, the step runs without the header
  params: [q, limit]            # get() reads only these parameters; the step runs without them
  skip:
    - get('skip') == true       # skip silently if true
  check:
    - get('q') != ''            # fail with the error below if false
  error:
    code: 400
    message: Query required

# Expressions that run around the action -- see /workflow/expressions
before:                 # prepare values the action reads
  - set('pre', 'value')
after:                  # process the output for downstream resources
  - set('post', 'value')
```

## The one action

```yaml
# resources/my-resource.yaml
actionId: myResource        # required: unique ID -- used by requires: and get()

# Exactly one primary action per resource (apiResponse: may accompany it
# on the same resource to format the HTTP response):
chat: { ... }        # send a prompt to an LLM; reply text at .message.content
agent: { ... }       # run another agent's full workflow; output is its apiResponse
apiResponse: { ... } # build the HTTP response returned to the caller
component:           # call a shipped or installed component:
  name: http_request #   make an HTTP request; the JSON of the answer is at .data
  with:
    method: GET
    url: https://api.example.com/data
```

The tables under [Resource types](#resource-types) are the allowlist. An action listed as `component:` runs only that way. Its native key (`exec:`, `python:`, `embedding:`, `searchLocal:`, `httpClient:`, `loader:`, `vectorStore:`, ...) is not valid as a primary action or in a `before:`/`after:` step. The parser rejects it, and the error gives the component. Actions listed as a plain YAML key have no bundled component and run natively.

## actionId and requires

[`actionId`](/reference/glossary#actionid) is the resource's unique name. It is what [`targetActionId`](/reference/glossary#targetactionid) points to, and the key you pass to `get()` to read the resource's output.

```yaml
# resources/response.yaml
actionId: response
name: API Response
flow:
  requires: [llm]          # response will not run until llm is done
apiResponse:
  response:
    answer: get('llm').message.content   # reply text from the llm resource
```

`requires:` lists direct dependencies only. kdeps resolves transitive dependencies automatically - you do not list the whole chain.

## Resource types

All executors are part of the `kdeps` binary. You do not install them. This page shows them in groups by function. Each executor has a link to its reference page.

## AI & language

| YAML key | Description | Page |
|---|---|---|
| `chat` | LLM interaction - responses, generation, tools, vision | [LLM](/workflow/resources/llm) |
| `chat` (routing) | Delegate model choice to config / auto-fit | [LLM routing](/workflow/resources/llm-routing) |
| - | Model backends, providers, API keys | [LLM backends](/workflow/resources/llm-backends) |
| `component: load_document` | Load PDF, HTML, CSV, text, or a directory into text chunks - a kdeps component, YAML only | [Loader](/workflow/resources/loader) |
| `component: embedding` | Local SQLite keyword store: index / search / upsert / delete - a kdeps component, YAML only | [Embedding](/workflow/resources/embedding) |
| `component: vector_store` | External vector DB: Qdrant, Chroma, Pinecone, pgvector, ... - a kdeps component, YAML only | [Vector store](/workflow/resources/vector-store) |
| `component: transcribe_audio` | Speech to text via a Whisper API (OpenAI, Groq, local) - a kdeps component, YAML only | [Transcribe](/workflow/resources/transcribe) |
| `component: transcribe_audio_offline` | Speech to text offline via whisper.cpp - a kdeps component, YAML only | [Transcribe](/workflow/resources/transcribe) |
| `component: generate_image` | Text to a picture (OpenAI, local) - a kdeps component, YAML only | [Image](/workflow/resources/image) |
| `component: email_send`, `email_read`, `email_update` | Send an email, read and sort a mailbox - kdeps components, YAML only | [Email](/workflow/resources/email) |
| `component: speak_text` | Text to a sound file with a speech API (ElevenLabs, Groq, local) - a kdeps component, YAML only | [Speech](/workflow/resources/speak) |
| `component: speak_text_offline` | Text to a WAV file with espeak-ng - a kdeps component, YAML only | [Speech](/workflow/resources/speak) |
| `component: ocr_image` | Text from an image via tesseract - local, no API key (a kdeps component, YAML only) | [OCR](/workflow/resources/ocr) |
| `component: ocr_pdf` | Text from a scanned PDF via tesseract - local, no API key (a kdeps component, YAML only) | [OCR](/workflow/resources/ocr) |

## Web

| YAML key | Description | Page |
|---|---|---|
| `component: http_request` | HTTP requests - APIs, webhooks, auth, retry, cache - a kdeps component, YAML only | [HTTP client](/workflow/resources/http-client) |
| `component: search_local` | Glob + keyword search across local files - a kdeps component, YAML only | [search_local](/workflow/resources/search-local) |

## Data & system

| YAML key | Description | Page |
|---|---|---|
| `component: sql` | Database queries and transactions - a kdeps component, YAML only | [SQL](/workflow/resources/sql) |
| `component: file` | Read, write, patch, list, delete, copy, move files - a kdeps component, YAML only | [File](/workflow/resources/file) |
| `component: git` | Status, diff, log, commit, branch, push, pull - a kdeps component, YAML only | [Git](/workflow/resources/git) |
| `component: python` | Run a Python script, stdout parsed as JSON - a kdeps component, YAML only | [Python](/workflow/resources/python) |
| `component: exec` | Run a shell command, structured `{success, exitCode, stdout, stderr, ...}` - a kdeps component, YAML only | [Exec](/workflow/resources/exec) |

## Messaging

| YAML key | Description | Page |
|---|---|---|
| `component: slack_post`, `telegram_post`, `discord_post`, `whatsapp_post` | Send a message to a chat - connector components, YAML only | [Connectors](/workflow/resources/connectors) |

## Orchestration

| YAML key | Description | Page |
|---|---|---|
| `agent` | Call another agent in an [agency](/reference/glossary#agency) | [Agent](/agencies/agent-resource) |
| `component` | Call a reusable resource bundle | [Component](/agencies/component-resource) |
| `apiResponse` | Return data to the HTTP caller | [API response](/workflow/resources/api-response) |

## Registry components (installable via `kdeps install`)

Some install names (`embedding`) are also kdeps components. The registry component is a separate package. When you install it, it replaces the shipped component.

| Install name | Description |
|-------------|-------------|
| `embedding` | Vector embeddings via OpenAI Embeddings API |
| `search` | Web search via Tavily API |

See the [Components guide](/agencies/components) for installation and usage details.

## Approval

`approval:` makes a step wait for a person before it runs. The step requests an approval token and waits. A grant runs the step. A reject, or no answer within `timeout`, fails the run. An API caller then gets `403` with `APPROVAL_REJECTED`, or `408` with `APPROVAL_TIMEOUT`, and the message names the approval (`approval deploy-prod: rejected`).

An approval does not go around `KDEPS_PERMISSION_MODE`: in `read-only`, the step waits for its approval and is then refused. Use `workspace-write` there, and put `approval:` on each step that changes something.

<div v-pre>

```yaml
# resources/deploy.yaml
actionId: deploy
name: Deploy
approval:
  name: deploy-prod                            # shown to the approver; approval_list shows it as step:deploy-prod
  message: "Deploy {{ input('version') }}?"    # expressions are allowed
  timeout: 2h                                  # default 24h (approval.timeout in the executor defaults)
  when: "{{ input('env') == 'prod' }}"         # optional: ask only when this is true
component:
  name: exec
  with:
    command: ./deploy.sh
```

</div>

Approve or reject the step in one of these ways:

| Way | How |
|---|---|
| The terminal | `kdeps approve` lists what waits; `kdeps approve ID` or `kdeps reject ID` answers it. `kdeps run` prints both commands when the step starts to wait. In the interactive prompt, kdeps asks `[y/N]` in the terminal. |
| The run URL | A webhook run that got `202`: `POST /_kdeps/runs/<id>/approve` or `/reject`, with `Authorization: Bearer $KDEPS_API_AUTH_TOKEN`. `GET /_kdeps/runs/<id>` shows `state: waiting` and the approval. |
| The kdeps API | `approval_grant` or `approval_revoke` with the token id. `approval_list` shows the waiting steps. |
| Email | With approval email set up, kdeps emails the question to a person when the step starts to wait. See [Ask by email](#ask-by-email). |
| A chat message | A step before the approval sends the run link with a connector. `info('ID')` is the run id. |

The [permission mode](/reference/agent-loop/tools#permission-modes) still counts after a grant. In `read-only`, a step that changes something waits for its approval and is then refused. So for an agent that must change nothing but for one step that a person approves, do not use `read-only`: use the lowest mode that lets that step run, and put `approval:` on the step.

<div v-pre>

```yaml
# resources/ask.yaml - runs before deploy; deploy requires it
actionId: ask
name: Ask for approval
component:
  name: slack_post
  with:
    path: chat.postMessage
    body:
      channel: C123
      text: "Deploy {{ input('version') }}? POST /_kdeps/runs/{{ info('ID') }}/approve"
```

</div>

A webhook run that waits is saved on disk: the event, the outputs of the finished steps, and the step that waits. The worker can stop while the run waits, and the run survives a restart. An approve runs only the steps that did not run, with the saved outputs. A deadline that passes while kdeps is stopped fails the run at the next start. A run resumes only on the workflow it started on: when a workflow file changes while the run waits, the approve fails the run, because its saved outputs came from other steps.

### Ask by email

kdeps can email a person each time a step waits for approval. It is off until you set an SMTP server and a recipient, in `~/.kdeps/config.yaml`:

```yaml
approval_email:
  to: ops@example.com, lead@example.com   # who gets the question (comma-separated)
  from: kdeps@example.com                 # default: smtp_username, else kdeps@<hostname> (with a warning)
  link_url: https://agent.example.com     # optional: the public URL of this kdeps server
  smtp_host: smtp.example.com
  smtp_port: 587                          # 587 uses STARTTLS (default), 465 uses TLS
  smtp_username: kdeps@example.com        # empty: send without logging in
  smtp_password: "${SMTP_PASSWORD}"
```

Or with environment variables, which win over the file: `KDEPS_APPROVAL_EMAIL_TO`, `KDEPS_APPROVAL_EMAIL_FROM`, `KDEPS_APPROVAL_EMAIL_LINK_URL`, `KDEPS_SMTP_HOST`, `KDEPS_SMTP_PORT`, `KDEPS_SMTP_USERNAME` and `KDEPS_SMTP_PASSWORD`.

The email names the workflow, the machine that runs it, the approval, and when it stops waiting. The subject is `kdeps <workflow>: approve <approval>?`. It leaves out the approval's `message`, which can hold request data, so a caller cannot put their own text in mail from your server: the page behind the link and `kdeps approve` show the message. It always gives the `kdeps approve ID` and `kdeps reject ID` commands. With `link_url`, it also links to a page on this kdeps server with **Approve** and **Reject** buttons. Opening the link only shows the question, so a mail scanner that opens links answers nothing. The link is signed for one question of this kdeps process: it stops working once the question is answered, times out, or kdeps restarts (a saved webhook run that still waits after a restart sends a new email). `link_url` must reach the server that serves the workflow: the API server, or the webhook listener's address. Put `{port}` in it, for example `http://localhost:{port}`, and kdeps puts in the port of the workflow it serves, so one `link_url` in `~/.kdeps/config.yaml` fits each project. When `link_url` names this machine with another port, `kdeps run` warns that the links would not reach the workflow. With neither `from` nor `smtp_username`, the email is sent from `kdeps@<hostname>`, which most mail servers refuse or file as spam: `kdeps run` warns about it, and `kdeps doctor` shows its `Approval email` check as a warning. A project can also set its own `KDEPS_APPROVAL_EMAIL_LINK_URL` in its `.env`.

The same email goes out for every question that waits for a person: steps with `approval:` (also when `when:` is true), and tool calls of an agent loop in `KDEPS_PERMISSION_MODE=ask` that JEV did not answer. A question asked as `[y/N]` in the terminal sends no email. `kdeps run` prints where the emails go (`Approval email: to ops@example.com from kdeps@example.com via smtp.example.com:587, links to ...`). To check the settings before a real approval waits, run `kdeps doctor`: it connects to the SMTP server, starts TLS, logs in, and sends no mail. A wrong host, port or password fails its `Approval email` check. When an email cannot be sent, kdeps logs `Approval email not sent` and the question still waits for the other ways.


Any other run (an API route, a file, a prompt) waits in the kdeps process; a restart fails it.

### Ask only when needed

`when:` is a condition. When it is false, the step runs with no wait. When it is true, or when `when:` is left out, the step asks. A condition that does not evaluate fails the step, so a typo never lets a step run without asking. An earlier step usually decides it: a score, a policy check, or a model's answer with its confidence.

<div v-pre>

```yaml
# resources/refund.yaml - ask a person only for large refunds
actionId: refund
name: Refund
approval:
  name: refund
  message: "Refund {{ input('amount') }} to {{ input('customer') }}?"
  when: "{{ float(input('amount')) > 100 }}"
component:
  name: exec
  with:
    command: ./refund.sh
```

</div>

A model can decide it too. The `jev_decide` component sends the whole context to TypeSafe's JEV model and returns a typed choice with a confidence from 0 to 1 (needs `TYPESAFE_API_KEY`). Send everything a person would look at: the request, earlier step outputs, the conversation. Here a person is asked unless JEV is sure the refund is within policy:

<div v-pre>

```yaml
# resources/decide.yaml
actionId: decide
name: Decide
flow:
  requires: [lookup-order]
component:
  name: jev_decide
  with:
    state:
      request: "{{ request.body }}"                # the whole request body
      order: "{{ get('lookup-order') }}"
      messages: "{{ input('messages') }}"
    question: Can this refund run without a person?
    choices:
      approve: Within the refund policy and safe to run
      ask: Unclear, unusual or risky; a person decides

---
# resources/refund.yaml
actionId: refund
name: Refund
flow: {requires: [decide]}
approval:
  name: refund
  message: "Refund {{ input('amount') }}? JEV: {{ get('decide').choice }} ({{ get('decide').confidence }})"
  when: "{{ get('decide').choice != 'approve' || get('decide').confidence < 0.9 }}"
component:
  name: exec
  with:
    command: ./refund.sh
```

</div>

If JEV does not answer (down, slow, refused or no network), the decide step returns `choice: null` and `confidence: 0` with an `error`, so the `when:` above asks a person. Set `on_error: fail` to stop the run instead. Without `TYPESAFE_API_KEY` (or `kdeps secret set typesafe_api_key`), `kdeps run` stops before it starts. State over 64k tokens needs `long_context: true` (262k); trim it rather than let JEV judge part of the story.

## Execution flow

```d2
direction: down

A: Request {shape: oval}
B: Route Matching
C: Build Dep Graph

loop: "For each resource (in order)" {
  D1: Check Route
  D1S: skip {shape: oval}
  D2: Check Skip
  D2S: skip silently {shape: oval}
  D3: Preflight Check
  D3E: error {shape: oval}
  D4: "execute before:"
  D5: Execute Action
  D6: "execute after:"
  D7: Store Output

  D1 -> D1S: not matching
  D1 -> D2
  D2 -> D2S: condition true
  D2 -> D3
  D3 -> D3E: validation fails
  DA: "approval: wait for a person"
  D3 -> DA -> D4 -> D5 -> D6 -> D7
}

E: Return Target
F: Response {shape: oval}

A -> B -> C -> loop -> E -> F
```

## See also

- [Validation and control flow](/workflow/validation) - the `validations:` block
- [Expressions](/workflow/expressions) - `before:`/`after:`, `get()`, `set()`
- [Items iteration](/workflow/items) and [Loop](/workflow/loop)
- [Error handling (onError)](/workflow/error-handling) - retry and fallback
- [Agencies](/agencies/) - multi-agent orchestration
- [Components](/agencies/components) - installable capability extensions
