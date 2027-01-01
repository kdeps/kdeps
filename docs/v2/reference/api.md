# kdeps API

The kdeps API is the control listener of `kdeps run`. It is not the workflow HTTP API (`apiServer`, port 16395) and it is not `/_kdeps/`.

```text
caller -> bearer check -> handler
```

The process calls the handler in memory. Another process calls the same handler over HTTP. Both send the same bearer token.

## Listen address

The listener binds `127.0.0.1` on a free port. It is not published on `0.0.0.0` when the workflow API is public. Set `KDEPS_API_LISTEN` to choose the address, for example `127.0.0.1:9095`.

`KDEPS_API_TOKEN` is the bearer token. When it is unset, kdeps generates a token and keeps it in the process. The token is not written to `workflow.yaml` and it is not printed.

```bash
export KDEPS_API_TOKEN=dev-token
export KDEPS_API_LISTEN=127.0.0.1:9095
kdeps run workflow.yaml
```

## Loop data sets

Five YAML sets configure the agent loop. They are configuration data, not callable work, so the API does not serve them. One loop code path reads each set. A client that needs the active values reads the configuration path, not a route:

| Set | Read by | What it configures |
|---|---|---|
| `harness/` | `pkg/agent/harness_yaml.go` | Prompt sections the loop sends to the model |
| `events/` | `assets/events/` (names generated into `pkg/agent/events_gen.go`) | Limits that start an action, such as compact, fold, and judge rounds |
| `actions/` | `pkg/agent/actions.go` | The action names an event can run |
| `presets/` | `pkg/agent/presets.go` | Named bundles of event and harness settings (`/harness preset`) |

Users override a set by name under `~/.kdeps/` (see the agent reference). The loop reads the merged result at start.

## Knowledge and code graph rules

Two more asset sets hold business rules for the graph features. kdeps reads each file one time, the first time that it needs it.

| Set | Read by | What it configures |
|---|---|---|
| `knowledge/` | `pkg/knowledge/` | `recall.yaml`: the word lengths and stopwords a recall query is matched on. `policy.yaml`: the graph's limits, thresholds and recall weights. `vault.yaml`: the vault's folder names, a project card's front matter keys, the front matter keys read from every note (summary, tags, aliases, links, canonical id) and a card's link kinds. `check.yaml`: which notes `kdeps knowledge check` requires a summary of, and the wording of each finding. `notes.yaml`: the templates of the notes kdeps writes (card, workflow run log, `GRAPH_REPORT.md`, `kdeps knowledge explain` lines). `extract.yaml`: the entity kinds and relations a model's extraction may name, the fallback for others, the notes never sent and the header the model reads. `search.yaml`: how the local search indexes split files and queries into terms (minimum length, stopwords, stem suffixes; rebuild an index after you change them), which folders and file types they read, which key and credential files they never read or return, and the share of a request's words a search-index file needs to join recall (`limits.recall_match_share`). `prompts.yaml`: what the model reads from recall and from `knowledge_recall` |
| `codegraph/` | `pkg/codegraph/codegraph.go` | The code graph's ranking weights, stopwords, result limits and path bounds, handed to Kartographer |

If a set's file is missing or broken, the knowledge recall keeps every word and prints a warning. Install rejects a `vault.yaml` that leaves any name empty, so a broken override never replaces a working one. The code graph reports that it has no rules until the file loads.
## Traceability: API to component to YAML

Every YAML file that runs reaches the kdeps API. A workflow uses a tool through a component. The agent loop reads a loop data set directly:

```d2
direction: right

workflow: "workflow.yaml\nresource: component" {shape: oval}
component: "components/X/component.yaml\nrequires: tools/X"
tools: "POST /apis/tools.kdeps.io/v1/tools/X/call"
spec: "ToolSpec (Go)" {shape: diamond}
declared: "assets/tools/X.yaml\nhttp: or exec:" {shape: diamond}
loop: "agent loop reads\nharness, events, actions,\npresets" {shape: oval}
loopdata: "assets/harness, events,\nactions, presets"

workflow -> component
component -> tools: "kdeps.api"
tools -> spec: "Go tool"
tools -> declared: "declared tool"
loop -> loopdata: "config data, not served"
```

Chains by asset set:

- **Tools**: the declared runner serves `tools/` assets with `http:`, `exec:`, `sql:`, or `python:`. Go-backed tools have a `ToolSpec`. The agent loop registers the session-only tools (`judge_verdict`, `knowledge_*`, `load_skill`, `load_tools`, `identity_get`, `subagent`, `ask_question`) itself. They have no route.
- **Components**: each `components/` asset declares `requires:` and calls `kdeps.api`. The component invariant tests enforce this for workflow tools.
- **Loop data**: configuration only, see [Loop data sets](#loop-data-sets).

## Routes

Every route requires the bearer token. A missing or wrong token is `401`.

| Method | Path | Body |
| --- | --- | --- |
| `GET` | `/api` | Core versions. `versions` is `["v1"]`. |
| `GET` | `/apis` | Group `tools.kdeps.io` at `v1`. Workflow execution is not an API group: a workflow runs through `kdeps run`. |
| `GET` | `/openapi/v3` | OpenAPI for the routes below. |
| `GET` | `/apis/tools.kdeps.io/v1/tools` | Tool list. `calendar_read`, `calendar_free`, `calendar_write`, `bash_exec`, `bash_job_list`, `bash_job_wait`, `bash_job_stop`, `sql_ops`, `sql_read`, `memory_save`, `memory_search`, `memory_delete`, `memory_query`, `http_request`, `exec`, `python`, `search_local`, `load_document`, `sheet_read`, `sheet_write`, `word_write`, `office_texts`, `pdf_write`, `pdf_form_read`, `pdf_form_fill`, `pdf_pages`, `archive_read`, `archive_write`, `data_read`, `data_write`, `image_read`, `image_write`, `html_write`, `chart_write`, `qr_write`, `qr_read`, `compare_files`, `table_query`, `file_server_list`, `file_server_get`, `file_server_put`, `file_server_move`, `file_server_delete`, `site_read`, `site_pages`, `site_check`, `later_add`, `later_list`, `later_cancel`, `vector_store`, `embedding`, `embedding_search`, `embedding_vectorize`, the four `approval_*` tools, `instruct`, and the tools whose implementation is declared in their own asset (`airtable_delete`, `airtable_get`, `airtable_patch`, `airtable_post`, `calculator`, `clipboard_copy`, `cohere_rerank`, `discord_get`, `discord_post`, `discord_send_file`, `edit_file`, `email_read`, `email_send`, `exa_search`, `feed_read`, `file_ops`, `generate_image`, `git_ops`, `github_delete`, `github_get`, `github_patch`, `github_post`, `github_put`, `google_cache_create`, `google_cache_delete`, `google_cache_list`, `hf_repo_files`, `hf_search`, `jev_decide`, `jina_rerank`, `jira_get`, `jira_post`, `jira_put`, `list_files`, `md5_file`, `notion_get`, `notion_patch`, `notion_post`, `ocr_image`, `ocr_pdf`, `read_file`, `retrieve_context`, `slack_get`, `slack_post`, `slack_send_file`, `slack_socket_open`, `speak_text`, `speak_text_offline`, `sql_describe_table`, `sql_list_tables`, `sql_query`, `stripe_get`, `stripe_post`, `tail_file`, `telegram_file`, `telegram_get`, `telegram_post`, `telegram_send_file`, `transcribe_audio`, `transcribe_audio_offline`, `voyageai_rerank`, `web_scraper`, `web_search`, `whatsapp_post`, `wikipedia`, `wolfram_alpha`, `write_file`). |
| `POST` | `/apis/tools.kdeps.io/v1/tools/{name}/call` | Tool result, `text/plain`. |

In PowerShell on Windows, the `curl` commands of this page have a different form: see [PowerShell on Windows](/workflow/call-your-agent#powershell).

```bash
curl -sS -H "Authorization: Bearer $KDEPS_API_TOKEN" \
  http://127.0.0.1:9095/api
```

```json
{"kind":"APIVersions","apiVersion":"v1","versions":["v1"]}
```

```bash
curl -sS -H "Authorization: Bearer $KDEPS_API_TOKEN" \
  http://127.0.0.1:9095/apis
```

```json
{
  "kind": "APIGroupList",
  "apiVersion": "v1",
  "groups": [
    {
      "name": "tools.kdeps.io",
      "versions": [{"groupVersion": "tools.kdeps.io/v1", "version": "v1"}],
      "preferredVersion": {"groupVersion": "tools.kdeps.io/v1", "version": "v1"}
    }
  ]
}
```

`POST /api` with a valid token is `405`. `GET` on a call route is `405` and `Allow` is `POST`. `GET /openapi/v3` lists `GET /api`, `GET /apis`, `GET /openapi/v3`, `GET /apis/tools.kdeps.io/v1/tools`, and `POST /apis/tools.kdeps.io/v1/tools/{name}/call`.

## Call read_file

`read_file` reads a file and returns numbered lines. The agent tool, a workflow component, and `curl` all call the same handler.

```text
component -> POST /apis/tools.kdeps.io/v1/tools/read_file/call -> handler
```

```yaml
# resources/read.yaml
actionId: readConfig
component:
  name: read_file
  with:
    file_path: workflow.yaml  # resolved from the process working directory
```

```yaml
# resources/respond.yaml
actionId: respond
flow:
  requires:
    - readConfig
apiResponse:
  success: true
  response: "{{ get('readConfig') }}"  # the numbered file text
```

The component POSTs to `http://kdeps.api/apis/tools.kdeps.io/v1/tools/read_file/call`. That host is not dialed. The HTTP executor hands the request to the in-process handler. Do not put the bearer token in the component.

```bash
curl -sS -H "Authorization: Bearer $KDEPS_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"file_path":"workflow.yaml"}' \
  http://127.0.0.1:9095/apis/tools.kdeps.io/v1/tools/read_file/call
```

A file whose text is `line 1`, `line 2`, and `line 3` comes back as:

```text
1	line 1$
2	line 2$
3	line 3$
```

An unknown tool name is `404` with message `tool not found`. A body without `file_path` is `400`.

## Other calls

These tools use the same call route: `calendar_read`, `calendar_free`, `calendar_write`, `bash_exec`, `bash_job_list`, `bash_job_wait`, `bash_job_stop`, `sql_ops`, `sql_read`, `memory_save`, `memory_search`, `memory_delete`, `memory_query`, `http_request`, `exec`, `python`, `search_local`, `load_document`, `sheet_read`, `sheet_write`, `word_write`, `office_texts`, `pdf_write`, `pdf_form_read`, `pdf_form_fill`, `pdf_pages`, `archive_read`, `archive_write`, `data_read`, `data_write`, `image_read`, `image_write`, `html_write`, `chart_write`, `qr_write`, `qr_read`, `compare_files`, `table_query`, `file_server_list`, `file_server_get`, `file_server_put`, `file_server_move`, `file_server_delete`, `site_read`, `site_pages`, `site_check`, `later_add`, `later_list`, `later_cancel`, `vector_store`, `embedding`, `embedding_search`, `embedding_vectorize`, the four `approval_*` tools, `instruct`, and the asset-declared tools. The handler is the implementation. The agent tool and the shipped component only POST the arguments.

The code-graph tools are the agent's `code_` tools: `code_find_symbol`, `code_callers`, `code_callees`, `code_impact`, `code_impact_and_risk` (files a symbol change touches, with the tests that reach it), `code_impact_of_diff` (symbols a unified diff touches and their dependents), `code_tests_for`, `code_rank_files`, `code_query`, `code_file_neighbors`, `code_node`, `code_trace`, `code_shortest_path`, `code_expand`, `code_find_seeds`, `code_search`, `code_render_subgraph`, `code_references`, `code_imports_exports` and `code_stats`. They run on the working directory and build the index on the first call. The `codegraph` asset set (`tools.yaml`) lists them. Each is the Kartographer tool with the same name and a `code_` prefix.

Asset-declared tools keep their `http:`, `exec:` or `python:` block in the tool asset, and the handler runs it: `airtable_delete`, `airtable_get`, `airtable_patch`, `airtable_post`, `calculator`, `clipboard_copy`, `cohere_rerank`, `discord_get`, `discord_post`, `discord_send_file`, `edit_file`, `email_read`, `email_send`, `exa_search`, `feed_read`, `file_ops`, `generate_image`, `git_ops`, `github_delete`, `github_get`, `github_patch`, `github_post`, `github_put`, `google_cache_create`, `google_cache_delete`, `google_cache_list`, `hf_repo_files`, `hf_search`, `jev_decide`, `jina_rerank`, `jira_get`, `jira_post`, `jira_put`, `list_files`, `md5_file`, `notion_get`, `notion_patch`, `notion_post`, `ocr_image`, `ocr_pdf`, `retrieve_context`, `slack_get`, `slack_post`, `slack_send_file`, `slack_socket_open`, `speak_text`, `speak_text_offline`, `sql_describe_table`, `sql_list_tables`, `sql_query`, `stripe_get`, `stripe_post`, `tail_file`, `telegram_file`, `telegram_get`, `telegram_post`, `telegram_send_file`, `transcribe_audio`, `transcribe_audio_offline`, `voyageai_rerank`, `web_scraper`, `web_search`, `whatsapp_post`, `wikipedia`, `wolfram_alpha`.

- A tool stays listed when its API key is unset. A call returns `<tool>: required environment variables are not set`. The agent offers it to the model only when the environment resolves.
- `ocr_image` (`file`, `language`, `psm`, `oem`), `ocr_pdf` (`file`, `language`, `pages`, `password`, `dpi`), `speak_text_offline` (`text`, `voice`, `speed`, `outputFile`) and `transcribe_audio_offline` (`file`, `language`, `model`, `modelPath`, `prompt`, `responseFormat`) run local programs. A missing `tesseract`, `espeak-ng` or `whisper-cli` is a `400`.
- `generate_image`, `speak_text` and `speak_text_offline` answer with the path of the file they made.

```text
component -> POST /apis/tools.kdeps.io/v1/tools/calculator/call -> handler
```

```bash
curl -sS -H "Authorization: Bearer $KDEPS_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"expression":"2 + 2"}' \
  http://127.0.0.1:9095/apis/tools.kdeps.io/v1/tools/calculator/call
```

The body is `4`. A missing required argument is a `400`.

| Tool | Arguments | Result and errors |
|---|---|---|
| `bash_exec` | `command` | `{"command":"echo hi"}` returns `hi`. With `KDEPS_ALLOW_BASH=false` it stays listed and returns `bash_exec: disabled (KDEPS_ALLOW_BASH=false)` |
| `exec` | `command`; optional `args`, `env`, `workingDir`, `timeout` | JSON `{success, exitCode, stdout, stderr, command, result, timedOut}`; non-zero exit is a `400` |
| `python` | `script` or `scriptFile`; optional `args`, `env`, `stdin`, `timeout`, `venvName`, `pythonVersion`, `packages` | a JSON object or list on stdout as data, else raw text; non-zero exit is a `400` |
| `embedding` | `operation` (`index`, `search`, `upsert`, `replace`, `delete`, `vectorize`, `embed_query`, `rerank`) plus its fields: `text`, `documents`, `keep`, `collection`, `dbPath`, `limit`, `inputs`, `model`, `backend`, `baseURL`, `rerankQuery`, `rerankDocuments`, `rerankTopN` | the embedding executor's result map; unknown operation is a `400` |
| `embedding_vectorize` | texts | no texts returns `embedding vectorize: no inputs provided` |
| `vector_store` | `operation` (`add_documents`, `similarity_search`), `collection`, then `documents` (`[{content, metadata}]`), `query`, `topK`; store and embedder: `provider`, `url`, `apiKey`, `embedModel`, `embedBackend`, `embedBaseURL` | `added`/`ids` or `results`/`count`/`json` |
| `list_files` | `path` (empty: working directory) | |
| `md5_file` | `file_path` | `<path>  <hex>` |
| `tail_file` | `file_path`, `lines` (default 20) | |
| `write_file` | `file_path`, `content` | |
| `edit_file` | `file_path`, `line` or `match`, `text` or `append` | |
| `web_search`, `wikipedia` | `query` | |
| `feed_read` | `url` | `limit`, `headers`, `timeout` |
| `web_scraper` | `url` | |
| `sql_query` | `query`, `db_path` (falls back to `KDEPS_SQL_DB_PATH`) | |
| `load_document` | `source` (a path or a web address) | `type`, `sections`, `columns`, `records`, `password`, `chunkSize`, `chunkOverlap`, `chunkSplitter` |
| `sheet_read` | `file_path` | `sheet`, `columns`, `headerRow`, `offset`, `maxRows` |
| `sheet_write` | `file_path`, `rows` or `cells` | `sheet`, `columns`, `append`, `key`, `headerRow` |
| `word_write` | `file_path`, `content` or `template` | `values` |
| `office_texts` | `file_path` | `texts` and `save_as`, together |
| `pdf_write` | `file_path`, `content` | `header`, `footer`, `logo`, `paper`, `landscape`, `size`, `font` |
| `pdf_form_read` | `file_path` | `password` |
| `pdf_form_fill` | `template`, `file_path`, `values` | `flatten`, `password` |
| `pdf_pages` | `file_path`, `sources` | `stamp`, `footer`, `new_password`, `split_every`, `password` |
| `archive_read` | `file_path` | `extract_to`, `files` |
| `archive_write` | `file_path`, `sources` | |
| `data_read` | `file_path` | `path`, `offset`, `limit`, `format` |
| `data_write` | `file_path`, and `data` or `rows` | `append`, `format`, `root`, `order` |
| `image_read` | `file_path` | |
| `image_write` | `file_path`, `source` | `width`, `height`, `cover`, `crop`, `rotate`, `flip`, `grayscale`, `quality`, `max_bytes`, `format` |
| `html_write` | `file_path`, `content` | `title`, `lang`, `embed` |
| `chart_write` | `file_path`, and `labels` with `series` or `values`, or `rows` with `x` | `type`, `title`, `y`, `x_label`, `y_label`, `stacked`, `horizontal`, `show_values`, `width`, `height`, `colors`, `min`, `max` |
| `qr_write` | `file_path`, and `text` or one of `url`, `wifi`, `contact`, `email`, `phone`, `sms`, `geo` | `type`, `size`, `width`, `height`, `level`, `margin`, `color`, `background`, `label` |
| `qr_read` | `file_path` | |
| `table_query` | `files` | `query`, `limit` |
| `site_read` | `url` | `include`, `exclude`, `limit`, `files`, `sections` |
| `site_pages` | `url` | `include`, `exclude`, `limit`, `titles` |
| `site_check` | `url` | `include`, `exclude`, `limit`, `outside` |
| `file_server_list` | none | `path`, `recursive`, `min_age`, `limit`, `server` |
| `file_server_get` | `path`, `save_to` | `recursive`, `min_age`, `server` |
| `file_server_put` | `files` | `to`, `overwrite`, `server` |
| `file_server_move` | `path`, `to` | `overwrite`, `server` |
| `file_server_delete` | `path` | `min_age`, `server` |
| `later_add` | `at`, and `text`, `event` or `id` | `repeat`, `until`, `timezone`, `listener`, `owner`. Only for a step or a chat of a workflow with a [`later` listener](/workflow/later) |
| `later_list` | none | `timezone`, `owner` |
| `later_cancel` | `id` | `owner` |
| `compare_files` | `old_path`, `new_path` | `by`, `key`, `ignore`, `ignore_case`, `ignore_space`, `format`, `context`, `as`, `sheet`, `limit`, `password` |
| `calendar_read` | | `calendar`, `from`, `to`, `query`, `limit`, `timezone` |
| `calendar_write` | | `calendar`, `title`, `start`, `end` or `minutes`, `location`, `description`, `url`, `attendees`, `repeat`, `reminder`, `busy`, `id`, `occurrence`, `cancel`, `if_free`, `invite`, `timezone` |
| `calendar_free` | | `calendar`, `from`, `to`, `minutes`, `hours`, `weekdays`, `gap`, `step`, `limit`, `timezone` |
| `search_local` | query or glob | neither: `search_local: give a query (or a glob) to search for`; path `/`: `search_local: operation on root directory '/' is blocked (set KDEPS_ALLOW_ROOT=true to permit)` |
| `memory_save`, `memory_search`, `memory_delete` | `key` and `value`, `query`, `key` | They use the [memory of the project](/reference/agent-loop/memory) that this kdeps process runs in |
| `memory_query` | `query` | empty: `memory_query: query is required` |
