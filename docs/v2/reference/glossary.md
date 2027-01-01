---
searchWords: terms words meaning definition definitions vocabulary what is cheat sheet
---

# Glossary

This page defines the terms of the kdeps docs, in alphabetical order. For a first read, these are sufficient: [project](#project), [workflow](#workflow), [step](#step) and [resource](#resource), [component](#component), [agent](#agent), [agent loop](#agent-loop), [listener](#listener), [eval](#eval).

| Term | Definition | More |
| :--- | :--- | :--- |
| <a id="a2a"></a>A2A | Agent2Agent, an open standard with which one agent calls another. `kdeps run --a2a` serves each POST route as an A2A skill, and the `a2a` component calls a skill of another agent. | [Input sources](/workflow/input-sources) |
| <a id="actionid"></a>`actionId` | A unique string that identifies a resource within a workflow. Used as the target of `requires:` dependencies. | [Resources overview](/workflow/resources) |
| <a id="agency"></a>agency | Two or more agents in one project. Each agent is a workflow with its own job. One agent gives work to another with an `agent:` step and gets the result back. Declared as `kind: Agency` in `agency.yaml`. | [Agencies](/agencies/) |
| <a id="agent"></a>agent | What you make with kdeps: a project that gets an event, runs its steps and gives an answer. `kdeps new my-agent` makes one. An agent can be as simple as one model call. When its model calls tools over many rounds, it uses the [agent loop](#agent-loop). There is no `kind: Agent` - `kind:` is `Workflow`, `Component`, or `Agency`. | [Quickstart](/workflow/quickstart) |
| <a id="agent-loop"></a>agent loop | A `chat` step with a `loop:` block. The model calls tools over many rounds, until the task is done or a limit stops it. It keeps one conversation per `loop.session` id. | [Agent loop](/workflow/agent-loop/) |
| `apiResponse` | A resource action type that returns a structured JSON response to the client. Usually the terminal node of a workflow. | [API response](/workflow/resources/api-response) |
| <a id="appliance"></a>appliance | A machine or an image that does one task and needs no other setup. The kdeps LLM server builds one that only serves models. | [LLM server](/llm-server/) |
| `before` / `after` | Expression blocks that run before or after a resource's main action. Used for data preparation, normalization, and validation. Statements execute in order. | [Expression blocks](/reference/expr-blocks) |
| `chat` | A resource action type for LLM chat completion. Sends a prompt and returns the response. The most common action type. | [LLM resource](/workflow/resources/llm) |
| <a id="check"></a>`check` | A list of boolean expressions in `validations.check`. All must be true or the resource fails and the workflow stops. | [Validation and control flow](/workflow/validation) |
| <a id="component"></a>component | A ready-made step that you call by name in a resource, with values under `with:`. Examples: `http_request`, `sql`, `python`. kdeps has a catalog of them (`kdeps info components`), and you can write your own as `kind: Component` in a `components/` folder. | [Components](/workflow/components) |
| <a id="deterministic"></a>deterministic | Same input, same output, every time. In kdeps this describes the workflow-mode pipeline - route matching, `requires:` ordering, `validations`, and response shaping all resolve the same way for a given request. It does not describe the LLM's text output. Contrast [probabilistic](#probabilistic). | [Deterministic by design](/reference/start/why-kdeps#deterministic-by-design) |
| `embedding` | The shipped component around the native embedding executor: a local SQLite keyword store (index, search, upsert, delete), an embedding backend (vectorize, embed_query), and Cohere rerank. The search matches words by their stem, not by vector similarity. | [Embedding](/workflow/resources/embedding) |
| <a id="event"></a>event | What starts a run: an API request, a chat message, a new file, a time on a schedule, or a line in the terminal. | [Input sources](/workflow/input-sources) |
| <a id="eval"></a>eval | One test case in the `evals:` list of `workflow.yaml` or `component.yaml`, or in the `evals/` folder. `kdeps test` sends its request to the workflow in the process and checks the assertions. | [Evals: test a workflow](/workflow/testing) |
| `exec` | The kdeps component that runs a shell command through the kdeps API and returns the structured result (`success`, `exitCode`, `stdout`, `stderr`, `command`, `result`, `timedOut`). | [exec](/workflow/resources/exec) |
| <a id="expression"></a>expression (expr) | The small code in a field, such as `get('q') != ''`. Used in `before:` / `after:` blocks, `validations`, and <span v-pre>`{{ }}`</span> in a text. | [Expressions](/workflow/expressions) |
| `file` | A kdeps component (`component: file`) for filesystem operations: read, write, patch, list, delete, mkdir, copy, move, append. | [File](/workflow/resources/file) |
| `file()` | An expression function that reads uploaded or local files. Takes a glob pattern and an optional selector (`first`, `last`, `count`, `all`, `mime:<type>`). | [Data access](/workflow/data-access) |
| <a id="formula"></a>formula | A small YAML file in a registry. It tells `kdeps install` where to download one package and how to verify it. | [Registry](/registry/) |
| `get()` | The primary data access function. Reads from query params, headers, body, session, memory, environment, or resource outputs, with auto-detection. | [Data access](/workflow/data-access) |
| <a id="gguf"></a>GGUF | The usual file format of a local model. kdeps runs a GGUF file with its `gguf` backend. A [llamafile](#llamafile) has the model and the program that runs it in one file. | [Local models](/start/local-models) |
| `git` | A kdeps component (`component: git`) for version control: status, diff, log, commit, branch, push, pull. | [Git](/workflow/resources/git) |
| <a id="grader"></a>grader | A check attached to a judge with `graders:`. Kinds: `exact`, `contains`, `not_contains`, `regex`, `json`, `expr`. It runs on the answer in process. A failure rejects that judge before it calls the model. | [Judge panel](/workflow/agent-loop/judges) |
| <a id="harness"></a>harness | The part of kdeps around a model call: it prepares the prompt, and it checks and corrects the answer. The `harness:` group of a `chat` holds its keys. | [Answer quality](/workflow/quality) |
| `harness.output.json` | A boolean field on `chat` resources. When true, forces the LLM to return valid JSON with no markdown wrapping. | [LLM resource](/workflow/resources/llm) |
| `http_request` | A kdeps component (`component: http_request`) for HTTP requests. Supports all methods, headers, query params, body, retry, caching, and named connections. | [HTTP client](/workflow/resources/http-client) |
| `info()` | An expression function that returns request metadata: `ID`, `timestamp`, `path`, `method`, `IP`, `sessionId`, `filecount`, `files`, `filetypes`. | [Data access](/workflow/data-access) |
| <a id="input-source"></a>input source | How requests reach a workflow: `api` (HTTP), `bot`, `file`, or `interactive` (a terminal prompt where each line is one request). Set under `deploy.input.sources`. | [Input sources](/workflow/input-sources) |
| `items` | An array a resource iterates over. The resource runs once per item. Access the current item via `item.current()` or `get('current')`. | [Items iteration](/workflow/items) |
| <a id="judge"></a>judge | One reviewer in the judge panel. A chat turns the panel on with `judges:` or `judges: auto` under `guardrails`. It reviews the answer before the chat returns it. | [Judge panel](/workflow/agent-loop/judges) |
| <a id="kdeps-api"></a>kdeps API | The local control listener of `kdeps run`. It binds `127.0.0.1`, needs `KDEPS_API_TOKEN`, and serves the tool calls of components and the agent loop. It is not the workflow `apiServer`. | [kdeps API](/reference/api) |
| <a id="listener"></a>listener | The [input source](#input-source) that waits for events that are not API requests, such as a chat message, a webhook, a schedule or a new file, and starts one run for each. | [Listeners](/reference/workflow/listeners) |
| <a id="llamafile"></a>llamafile | A local model in one file that runs by itself. It is the default kind of local model. kdeps downloads it one time, and then it runs with no network. | [Local models](/start/local-models) |
| <a id="loop"></a>`loop` | A while-loop on a resource. The body runs while the `while` expression is true, up to `maxIterations`. `every:` turns it into a scheduled ticker. | [While-loop iteration](/workflow/loop) |
| <a id="mcp"></a>MCP | Model Context Protocol, an open standard with which a model calls the tools of another program. `kdeps run --mcp` serves your agent as a tool for apps such as Claude and Cursor, and the `mcp` component calls a tool of an MCP server. | [Use your agent in Claude and Cursor](/workflow/use-in-apps) |
| memory (expression) | Request-scoped key/value storage. Set with `set('key', value, 'memory')`; read with `get('key', 'memory')`. Cleared when the request completes. | [Data access](/workflow/data-access) |
| memory (persistent) | Project-scoped storage for the agent loop, kept as markdown notes in the knowledge vault, that survives across sessions. Built-in tools: `memory_save`, `memory_search`, `memory_delete`, `memory_query`. The graph is injected into the prompt. Workflow resources can still call `memory_list()`. | [Persistent memory](/workflow/agent-loop/memory) |
| memory graph | A directed graph of memory entries linked by their `References` fields and auto-linked by type. Inlined into the `<memory>` block in causal order. | [Memory internals](/reference/agent-loop/memory-internals#memory-graph) |
| `output()` | An expression function that reads the output of a completed resource by its `actionId`. `get()` does the same and is the usual form. | [Data access](/workflow/data-access) |
| <a id="project"></a>project | A folder with a `workflow.yaml` file and a `resources/` folder. `kdeps new NAME` makes one. | [Quickstart](/workflow/quickstart) |
| <a id="pybot"></a>PyBot | The stand-in model of a new project: a small rule-based chatbot that needs only `python3`. It gives short fixed answers, so that the first run needs no download. Select a real model with `kdeps model`. | [Quickstart](/workflow/quickstart) |
| <a id="probabilistic"></a>probabilistic | The same prompt can produce different output on each call. Every language model - Claude, GPT, Gemini, Groq, Ollama, local llamafile / GGUF - is probabilistic. A kdeps `chat:` resource inherits this; the pipeline around it stays [deterministic](#deterministic). | [LLM provider reference](/reference/llm-server/providers) |
| `python` | The kdeps component that runs a Python script through the kdeps API and returns stdout parsed as JSON when possible. Supports inline scripts, file paths, packages, and virtualenvs. | [python](/workflow/resources/python) |
| <a id="rag"></a>RAG | Retrieval-augmented generation. A step searches your documents first, and the model gets only the parts that fit the question. | [RAG](/workflow/resources/rag) |
| <a id="requires"></a>`requires` | A list of `actionId`s that must complete before this resource runs. Defines the DAG edges. Transitive dependencies resolve automatically. | [Execution flow](/workflow/execution-flow) |
| <a id="resource"></a>resource | One [step](#step) of a workflow, in its own YAML file under `resources/`. It has a name (`actionId`), the steps that it needs (`requires`), optional checks, and one action, such as `chat`, `component` or `apiResponse`. | [Resources overview](/workflow/resources) |
| <a id="run"></a>run | One pass through the steps for one event, from the event to the answer. | [Execution flow](/workflow/execution-flow) |
| `scenario` | A list of fixed messages (`role`, `prompt`) under a chat's `context:`, sent before the prompt. Use it for a system message or few-shot examples. | [LLM resource](/workflow/resources/llm) |
| `search_local` | A kdeps component (`component: search_local`) that searches local files by keyword and glob, optionally with a TF-IDF index and graph boost. | [search_local](/workflow/resources/search-local) |
| session | HTTP session storage across requests from the same client. Set with `set('key', value, 'session')`. Not the agent loop conversation (`loop.session`). | [Session configuration](/workflow/sessions) |
| `set()` | Stores a value in memory (this request) or session (across requests). | [Data access](/workflow/data-access) |
| <a id="shelf"></a>shelf | The engineering word an asset is filed under: `model`, `context`, `harness`, `tools`, `memory`, `rag`, `agent`, `guardrails`, `evals`, `components`, `templates`, `schemas`, `defaults`, `listeners`, `deploy`. The path stays the id (`harness/safety`). `kdeps list <shelf>` shows one. Install profiles are a separate axis. | [CLI reference](/reference/cli) |
| <a id="skip"></a>`skip` | A list of boolean expressions in `validations.skip`. If any is true, the resource is skipped silently and the workflow continues. | [Validation and control flow](/workflow/validation) |
| `sql` | A kdeps component (`component: sql`) for SQL against PostgreSQL, MySQL, SQLite, SQL Server or Oracle. Parameterized queries prevent injection. | [SQL](/workflow/resources/sql) |
| <a id="step"></a>step | One thing that a workflow does: a model call, an HTTP request, a SQL query, a script, the reply. The docs say step, and the files say [resource](#resource): they are the same thing. | [Resources overview](/workflow/resources) |
| <a id="streaming"></a>`streaming` | A boolean field on `chat` resources. When true, a caller that accepts `text/event-stream` gets the reply while the model writes it. | [Stream the reply](/reference/resources/llm#stream-the-reply) |
| <a id="targetactionid"></a>`targetActionId` | The entry-point resource of a workflow, set as `targetActionId:` under `metadata:`. Execution resolves the dependency graph backward from here. | [workflow.yaml](/workflow/configuration) |
| tools | Functions registered with the LLM. On a chat resource, tools are the functions in `tools:`. | [Built-in tools](/workflow/agent-loop/tools). [Function calling](/workflow/tools) |
| `tools.components` | Tools provided by a component that are exposed to the calling agent or workflow for the LLM to invoke. | [Components](/agencies/components) |
| <a id="validations"></a>`validations` | A resource-level block with `skip`, `check`, `routes`, `methods`, and `error`. Controls whether a resource runs and how it fails. | [Validation and control flow](/workflow/validation) |
| <a id="workflow"></a>workflow | The steps of a project and the order they run in. `workflow.yaml` names it, says how a run starts and names the last step. Declared as `kind: Workflow`. A project has one. | [Workflow](/workflow/) |

## See also

- [Execution flow](/workflow/execution-flow) - how kdeps finds the order of the steps
- [Expression functions reference](/reference/expression-functions) - every function available in expressions
- [Expression operators](/reference/expression-operators) - comparison and logical operators
