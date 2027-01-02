# kdeps examples

Each folder is a complete workflow. Copy one, then run it:

```bash
cd examples/chatbot
kdeps validate workflow.yaml   # checks the YAML, offline
kdeps run workflow.yaml --dev  # --dev reloads the workflow when a file changes
```

Each folder has a README with its inputs and a `curl` call.

## Chat and agents

| Example | What it shows |
|---------|---------------|
| [chatbot](./chatbot/) | A simple LLM chatbot on the ollama backend |
| [llm-chat](./llm-chat/) | An interactive prompt: each line you type runs the workflow |
| [llm-chat-tools](./llm-chat-tools/) | An interactive chat with 13 built-in tools |
| [llamafile-chat](./llamafile-chat/) | A chatbot on a local llamafile binary |
| [chatgpt-clone](./chatgpt-clone/) | A chat web UI on local LLMs |
| [tools](./tools/) | LLM tool calling: functions that the model can call |
| [mcp-tools](./mcp-tools/) | A web page to ask a model that calls the tools of an MCP server |
| [vision](./vision/) | Image analysis with a multimodal model |
| [telegram-bot](./telegram-bot/) | A Telegram bot that answers with a local LLM |
| [voice-assistant](./voice-assistant/) | Answer a question with a sound file (`apiResponse.file`) |
| [design-review](./design-review/) | A web page where four parallel reviewers check a design document |
| [agency](./agency/) | Two agents that call each other, packaged as an agency |
| [codeguard-agency](./codeguard-agency/) | A web page that reviews code: four agents, two of them at the same time |

## Inputs

| Example | What it shows |
|---------|---------------|
| [file-processor](./file-processor/) | Summarize a file from `--file`, stdin or `KDEPS_FILE_PATH` |
| [file-upload](./file-upload/) | Multipart form-data uploads |
| [input-component](./input-component/) | Named input slots, returned as structured JSON |
| [component-input-source](./component-input-source/) | A helper workflow that only another agent starts |
| [session-auth](./session-auth/) | Login sessions in persistent SQLite storage |

## Components

| Example | What it shows |
|---------|---------------|
| [components-unpacked](./components-unpacked/) | Load component directories |
| [component-komponent](./component-komponent/) | Load a packed `.komponent` file |
| [components-advanced](./components-advanced/) | Packed and unpacked components together |
| [component-setup-teardown](./component-setup-teardown/) | Install dependencies before a run, clean up after it |
| [auto-env](./auto-env/) | Environment variables scoped to each component |
| [ask-documents](./ask-documents/) | A web page that answers questions from your PDF and Word files |
| [embedding-rag](./embedding-rag/) | A web page to index documents and search them (RAG) |
| [search-local-files](./search-local-files/) | Search local files through `search_local` |

## Data, HTTP and code

| Example | What it shows |
|---------|---------------|
| [http-advanced](./http-advanced/) | HTTP auth, retries, caching and custom headers |
| [sql-advanced](./sql-advanced/) | Transactions, prepared statements and aggregations |
| [sort-email](./sort-email/) | Moves each new email of a mailbox to a folder, with a connector of its own |
| [batch-processing](./batch-processing/) | A web page that runs a resource once for each item of a list |
| [shell-exec](./shell-exec/) | Run shell commands |
| [fformat](./fformat/) | Convert and validate JSON, YAML, CSV, XML and TOML |
| [scraper-native](./scraper-native/) | Scrape a page and summarize it |
| [search-web-native](./search-web-native/) | Web search (DuckDuckGo by default) |
| [inline-resources](./inline-resources/) | Shell, SQL and Python steps before and after an LLM step |
| [complex-workflow](./complex-workflow/) | Many resources with dependencies |

## Expressions

| Example | What it shows |
|---------|---------------|
| [control-flow](./control-flow/) | Ternary, logical and list operators |
| [hybrid-expressions](./hybrid-expressions/) | `get()` calls mixed with operators |
| [optional-braces](./optional-braces/) | Direct expressions without `{{ }}` |
| [jinja2-expressions](./jinja2-expressions/) | Jinja2 templates in workflow and resource files |
| [config-namespace](./config-namespace/) | Read `~/.kdeps/config.yaml` and workflow metadata in expressions |

## Serve and deploy

| Example | What it shows |
|---------|---------------|
| [webserver-static](./webserver-static/) | Serve static files |
| [webserver-proxy](./webserver-proxy/) | A reverse proxy to a Flask app |
| [docker-config](./docker-config/) | Base OS, OS packages and Python packages for the Docker image |
| [k8s-deployment](./k8s-deployment/) | Scale to zero on Kubernetes, with resource limits |
| [llm-server](./llm-server/) | An OpenAI-compatible model server with no workflow |

## Published examples

kdeps publishes some examples to the registry, so that `kdeps install chatgpt-clone` finds them by name. The list is `Examples` in [`pkg/registry/publish`](../pkg/registry/publish/examples.go).

kdeps.io takes everything that it shows about an example from its folder:

| On kdeps.io | Comes from |
|---|---|
| Title | The first heading of `README.md` |
| Picture and caption | The first image of `README.md`: `![caption](./screenshot.png)` |
| "You need" | The section `## You need` of `README.md` |
| Run command and page to open | The section `## Run` of `README.md` |
| Description and tags | `kdeps.pkg.yaml` |

The Example Screenshots workflow takes the missing pictures with a real model and commits them to the branch of the pull request. It runs the commands of `## Try it`, then uses the page that `## Run` says to open, if there is one, so they show what a reader gets. A page with a form opens with an example in its field, and sets `data-state` of `#result` to `busy`, `done` or `error`. Look at them, then push a commit of your own: the checks do not start on the commit of the workflow.

A published version never changes. When you change a file of a published example, also raise `version` in its `workflow.yaml` and its `kdeps.pkg.yaml`. A merge to `main` then publishes the new version. The `lint` check of a pull request fails when the version stays the same.
