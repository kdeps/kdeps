# Built-in tools reference

This page lists every field and option. The [overview](/workflow/agent-loop/tools) shows what it does and a first example.


The [agent loop](/workflow/agent-loop/) has access to a set of built-in tools that the LLM can call without any YAML configuration. kdeps registers tools that need credentials only when you set the related environment variable. Workflow `tools:` blocks are [function calling](/reference/workflow/tools), a different page.

| Family | Tools | Page |
|---|---|---|
| Files | `read_file`, `write_file`, `edit_file`, `list_files`, `md5_file`, `tail_file` | [File tools](/reference/agent-loop/tool-reference#file-tools). [Edit file](/reference/agent-loop/tool-reference#edit-file) |
| Memory and identity | `memory_save`, `memory_search`, `memory_delete`, `memory_query`, `identity_get` | [Memory and identity](/reference/agent-loop/tool-reference#memory-and-identity) |
| Knowledge vault | `knowledge_recall` (list it in `loop.tools`) | [Knowledge vault](/reference/agent-loop/knowledge#tools) |
| Shell | `bash_exec`, `bash_job_list`, `bash_job_wait`, `bash_job_stop` | [Shell execution](/reference/agent-loop/tool-reference#shell-execution) |
| Web and search | `web_search`, `wikipedia`, `web_scraper`, `site_read`, `site_pages`, `site_check`, `feed_read`, `browser`, `browser_session`, plus keyed search APIs | Web and search |
| Data | `calculator`, `sql_*`, embeddings, rerank | [Data tools](/reference/agent-loop/tool-reference#data-tools) |
| Actions | `http_request`, `search_local`, `load_document`, `sheet_read`, `sheet_write`, `word_write`, `office_texts`, `pdf_write`, `pdf_form_read`, `pdf_form_fill`, `pdf_pages`, `archive_read`, `archive_write`, `data_read`, `data_write`, `image_read`, `image_write`, `html_write`, `chart_write`, `qr_write`, `qr_read`, `compare_files`, `table_query`, [`google_sheet_read`, `google_sheet_write`](/workflow/google-sheets), [`github_read`, `github_answer`](/workflow/github), `file_server_list`, `file_server_get`, `file_server_put`, `file_server_move`, `file_server_delete`, `calendar_read`, `calendar_free`, `calendar_write`, [`later_add`, `later_list`, `later_cancel`](/workflow/later), `transcribe_audio`, `speak_text`, `generate_image`, `ocr_image`, `ocr_pdf`, [`computer_use`](/reference/resources/computer-use), Google cache | [Action tools](/reference/agent-loop/tool-reference#action-tools) |
| Structured operations | `file_ops`, `git_ops`, `sql_ops` - the same tools behind the `file`, `git` and `sql` components | [File](/workflow/resources/file), [Git](/workflow/resources/git), [SQL](/workflow/resources/sql) |
| Harness | `instruct` (alias `help`) | [Built-in tools](/workflow/agent-loop/tools) |
| Subagents | `subagent`: a task for a fresh agent loop, read-only unless the chat sets `loop.subagents` | [Subagents](/workflow/agent-loop/subagent) |
| Questions | `ask_question`: show the user a question (with numbered options) and end the turn; their next message is the answer | [Asking the user](#asking-the-user) |

Permission modes stay on this page. The calling rules are their own pages: [Fenced tools](/workflow/agent-loop/fenced-tools) and [Harness reminders](/reference/agent-loop/tool-reference#harness-reminders).

## Asking the user

`ask_question` puts a choice to you and ends the turn. The question, with its options numbered, is the reply. What you type next is the answer. Skill packs with interactive steps call it by name. A subagent never gets it.

Every loop with tools has `ask_question`. In a served workflow, the question is the answer of the request, and the next request needs the same `session` to go on. A small model can ask when it already knows the answer. If nobody can reply, add a line to the system prompt: `Never call the tool ask_question. Give the answer as plain text.`

```json
{"question": "Which review mode?", "options": ["Interactive", "Consolidated report"]}
```

```text
Which review mode?

1. Interactive
2. Consolidated report

Reply with a number, or with your own answer.
```

## Tool definitions

Each built-in tool is a YAML definition in the `tools` asset set. `kdeps upgrade`
installs it. The definition has the description, category, usage notes, and
parameter schema that the model sees. Most built-ins also have their
implementation in the same file. The implementation is an `http:` or `python:`
block on one of the four kernel primitives (`http`, `exec`, `python`, `sql`).
Go code serves the other built-ins, because they need kernel state (memory,
embeddings, the agent session).

| Implemented in YAML | Block |
|---|---|
| `web_search`, `web_scraper`, `wikipedia`, `feed_read`, `calculator`, `read_file`, `write_file`, `list_files`, `md5_file`, `tail_file`, `git_ops`, `edit_file`, `file_ops`, `sql_list_tables`, `sql_describe_table`, `sql_query` | `python:` (standard library only; runs on the system python) |
| `google_cache_create`, `google_cache_delete`, `google_cache_list`, `exa_search`, `wolfram_alpha`, the rerankers, `retrieve_context`, `transcribe_audio`, `speak_text`, `generate_image` | `http:` |
| `ocr_image`, `transcribe_audio_offline`, `speak_text_offline` | `exec:` |
| `clipboard_copy`, `hf_search`, `hf_repo_files`, `ocr_pdf` | `python:` |
| `browser` | `python:` with `packages: [playwright]` (installed in the kdeps venv on first use) |
| `computer_use` | `python:` with `packages: [gui-agents]` (Agent S, installed in the kdeps venv on first use) |
| `browser_session` | `python:` with `packages: [playwright, websockets, imageio-ffmpeg]`; starts a session server that runs Chromium, records replays and stops on idle |

```yaml
# tools/md5_file.yaml (built-in, shown for reference)
version: 2.0.0       # bumped whenever the file changes
category: file       # section header in the tool list sent to the model
description: Compute the MD5 checksum of a file. Call once before and once after a change to prove whether the file's contents actually changed ...
seeAlso: read_file, tail_file, list_files   # shown as "See also: ..."
parameters:
  file_path:
    type: string
    description: Path to the file to hash (absolute, or relative to the working directory)
    required: true
python:
  paths: [file_path]  # workspace root, plus ~/.kdeps and /tmp; the root directory stays blocked
  script: |
    import hashlib, json, os, sys
    path = os.path.abspath(json.loads(sys.argv[1])["file_path"])
    ...                                   # hashes the file in 1 MiB chunks
    print("%s  %s" % (path, h.hexdigest()))  # the printed text is the answer
```

Copy one of these files to `~/.kdeps/tools/` and edit it to change what the
tool does. See [Your own tools](#your-own-tools).

Optional fields:

- `constraints`: limits and known problems, shown inline.
- `outputFormat`: what the tool returns.
- `name`: the tool name that the model sees, if it is different from the file name.
- `aliases`: see below.

## Tool aliases

A model trained on another agent often calls a tool by the name it knows - `bash`, `cat`, `grep`, `str_replace_editor` - and gets "tool not found". A definition lists those names under `aliases`, and a call to one runs the tool:

```yaml
# tools/bash_exec.yaml
version: 1.1.0
category: shell
aliases: [bash, shell, sh, terminal, run_command, execute_command, run_terminal_cmd, run_shell_command, exec_command]
```

```text
model calls:   bash {"cmd": "go test ./..."}
kdeps runs:    bash_exec {"command": "go test ./..."}   # the alias picks the tool, then the argument synonyms below map cmd -> command
```

The model sees only the name of the tool, so aliases add nothing to the prompt. Matching ignores case. The name of a real tool always has priority over an alias. If two tools have the same alias, kdeps gives the alias to neither tool and shows a warning at load. Permissions, logs, and the result all use the name of the tool. Shipped aliases:

| Tool | Aliases |
|---|---|
| `bash_exec` | `bash`, `shell`, `sh`, `terminal`, `run_command`, `execute_command`, `run_terminal_cmd`, `run_shell_command`, `exec_command` |
| `read_file` | `read`, `cat`, `view_file`, `open_file`, `read_text_file` |
| `write_file` | `write`, `create_file`, `save_file`, `write_to_file` |
| `edit_file` | `edit`, `str_replace_editor`, `str_replace_based_edit_tool`, `replace_in_file`, `edit_text_file` |
| `list_files` | `ls`, `list_dir`, `list_directory`, `dir` |
| `search_local` | `grep`, `rg`, `ripgrep`, `search_files`, `find_in_files`, `codebase_search`, `grep_search` |
| `tail_file` | `tail` |
| `web_search` | `websearch`, `search_web`, `internet_search` |
| `web_scraper` | `fetch`, `web_fetch`, `fetch_url`, `read_url` |
| `browser` | `browse`, `playwright`, `browser_ops` |
| `computer_use` | `agent_s`, `computer`, `desktop_agent`, `gui_agent` |
| `browser_session` | `browser_server`, `cdp_session`, `live_browser` |
| `memory_save` | `remember`, `save_memory` |

A name that is neither a tool nor an alias gives the model an error that says so and lists the tools it can call.

## Declared HTTP tools

A tool whose definition has an `http:` block needs no Go code. kdeps registers it when the block's `env` resolves and runs it as one HTTP call. `exa_search`, `wolfram_alpha`, the three rerankers and `retrieve_context` ship this way. A new HTTP tool is one YAML file that you publish to the `tools` set. During development, put it into `$KDEPS_ASSETS_SRC/tools/`.

```text
model calls tool -> args + parameter defaults -> render url/headers/body -> HTTP call -> render result -> model
```

```yaml
# tools/wolfram_alpha.yaml (shipped)
version: 1.2.0
description: Query Wolfram Alpha for factual computations ... Requires WOLFRAM_APP_ID.
parameters:
  query:
    type: string
    required: true           # a missing required argument fails with "wolfram_alpha: query is required"
http:
  env:
    APP_ID: [WOLFRAM_APP_ID]  # .env.APP_ID; first non-empty variable wins; unset -> tool not offered
  method: GET
  url: "https://api.wolframalpha.com/v1/result?i={{urlquery .args.query}}&appid={{urlquery .env.APP_ID}}"
```

`wolfram_alpha` is on the `web-call-budget` event's `tools:` list: a repeat call with the same arguments reuses the turn's answer, and each distinct call counts against the budget. Add a declared tool to this list for the same behavior. See [call-budget events](/workflow/agent-loop/events-guards#call-budget-events).

```yaml
# tools/cohere_rerank.yaml (shipped, abridged): JSON body and a result made from the answer
parameters:
  documents: {type: string, required: true}   # a JSON array, decoded with fromJSON
  model: {type: string, default: rerank-v3.5} # defaults fill missing arguments before rendering
  top_n: {type: number, default: 5}
http:
  env:
    API_KEY: [COHERE_API_KEY]
  method: POST
  url: https://api.cohere.com/v2/rerank
  headers:
    Authorization: "Bearer {{.env.API_KEY}}"
  body: '{"model": {{json .args.model}}, "query": {{json .args.query}}, "documents": {{json (fromJSON .args.documents)}}, "top_n": {{int .args.top_n}}}'
  result: |-                  # rendered over .response (the parsed JSON body)
    [{{range $i, $r := .response.results}}{{if $i}},{{end}}{"index": {{int $r.index}}, "score": {{json $r.relevance_score}}}{{end}}]
```

| Field | Meaning |
|---|---|
| `env` | Names templates read as `.env.NAME`, each mapped to the variables that may hold it. Templates see no other environment variable. |
| `method` | `GET`, `POST`, `PUT`, `PATCH` or `DELETE` |
| `url`, `headers`, `body` | Go templates over `.args` (arguments plus parameter `default`s) and `.env` |
| `result` | Template over `.args`, `.env` and `.response`. Empty, or a body that is not JSON: the body is returned as is. |
| `require` | Template over `.args` and `.env`. If it gives text, the call fails with that text and kdeps sends nothing. Use it for a missing key or for options that do not go together. |
| `save` | Write the body to a file. The answer is the path of the file. See below. |
| `pages` | Read the next pages of a list too. See below. |
| `cache` | Reuse the answer for identical arguments within the run |
| `timeout` | Per-call limit (Go duration, default `30s`) |

A block can upload files. `files` maps form fields to path templates. `form` has text fields, and kdeps does not send empty text fields. kdeps sends these fields as `multipart/form-data`, not as `body`.

`paths` lists the parameters that have file paths. kdeps checks them against the workspace boundary, as for `read_file`. `/tmp` and most of `~/.kdeps` are permitted: see [File tools](/reference/agent-loop/tool-reference#file-tools).

kdeps finds a relative path in the working directory first, then in the folder of the workflow that calls the tool.

`save` is for services that answer with a sound, a picture or a different file:

```yaml
http:
  save:
    path: "{{.args.outputFile}}"     # empty: a new file in the temporary folder, kept for one day
    ext: .mp3                        # the extension of the new file
    # base64: '{{get .response "data" 0 "b64_json"}}'   # the file is a base64 text in a JSON answer
```

`pages` is for a service that gives a list in pages. kdeps reads as many pages as `count` says (100 at most), and joins the items into one list:

```yaml
parameters:
  pages: {type: integer, description: Pages of the list to read}
http:
  pages:
    count: "{{.args.pages}}"
    link: true                       # the next address is in the Link header (GitHub)
    # query: {cursor: '{{.response.next}}'}         # or: what the next request adds to the address
    # body: {start_cursor: '{{.response.next}}'}    # or: to its JSON body; empty is the last page
    # items: results                 # the name of the list, when the answer holds more than one
```

kdeps sends a call again, 3 times in all, after status 429, and a `GET` also after 502, 503 and 504. It waits as long as `Retry-After` asks, up to 20 seconds. For a longer wait, the call fails and the error says when to try again.

If a parameter has an `enum` list and the call gives a different value, the call fails and the error lists the permitted values.

If the variable list of an `env` entry ends with `""`, the entry is optional. It can be empty, and the tool registers without it. kdeps does not send a header that is empty:

```yaml
# tools/transcribe_audio.yaml (shipped, abridged)
http:
  env:
    OPENAI: [OPENAI_API_KEY, ""]     # optional: a local server may take it or no key at all
    GROQ: [GROQ_API_KEY, ""]
  method: POST
  url: '{{if .args.baseURL}}{{trimSuffix .args.baseURL "/"}}{{else if eq .args.backend "groq"}}https://api.groq.com/openai/v1{{else if eq .args.backend "local"}}http://localhost:8080/v1{{else}}https://api.openai.com/v1{{end}}/audio/transcriptions'
  headers:
    Authorization: '{{if eq .args.backend "groq"}}{{with .env.GROQ}}Bearer {{.}}{{end}}{{else}}{{with .env.OPENAI}}Bearer {{.}}{{end}}{{end}}'   # omitted when empty
  files:
    file: "{{.args.file}}"           # uploaded as the "file" form field
  form:
    model: "{{.args.model}}"
    response_format: "{{.args.responseFormat}}"
  paths: [file]
```

Template helpers: `json` (encode), `fromJSON` (decode a string argument), `urlquery`, `urlpath`, `text` (a value as text: a large number with all its digits, a missing value as nothing), `query` (`{{query .args "limit" "page[size]=page_size"}}`: the part of an address after the `?`, with only the arguments that the call has), `pick` (`{{json (pick .args "name" "email")}}`: an object with only the arguments that the call has), `trimSuffix`, `trimPrefix`, `apiPath` (`apiPath .args.path "https://api.example/v1"`: the path of a call, also when the caller gives the whole address), `contains` (`contains .args.model "gpt"`), `isObject` (true when the answer is a JSON object), `int`, `add`, `min`, and `get` (nested lookup by key or index; a missing level gives nothing). A non-2xx status returns `<tool>: API error <status>: <body>` to the model. For a service that answers a failed call with status 200, set `error:`, a template over `.response`: when it renders text, the call fails with that text (`error: '{{if not .response.ok}}{{.response.error}}{{end}}'`). For a service with a limit on the text of one message, set `split:` with the dotted path of the text in the arguments and the limit (`split: {field: body.content, max: 2000}`): a longer text goes out in more than one call. For a service that takes more than one call for one action, set `before:`, a list of calls with `name`, `method`, `url` and the optional `headers`, `body`, `files`, `form` and `error`. They go out first, in order, and the templates that follow read the answer of each as `.steps.NAME` (the parsed JSON, or the text). A step that fails stops the call: `<tool>: step NAME: ...`. `slack_send_file` works this way. Helpers for uploads: `base` (the name of a file without its folders), `fileSize` (its size in bytes), `ext`, `lower`, `firstFile` (the first of some paths that is a file), and `answerURL` (an address from an answer, which must be an https address). `kdeps upgrade` rejects an `http:` block whose templates do not parse, so a broken download never replaces a working tool.

## Declared SQL tools

A tool can run one parameterized SQLite statement. The YAML sets the statement. kdeps binds each argument in `params` to a `?` placeholder, in order. kdeps never puts arguments into the text, so a value cannot change the statement.

```yaml
# assets/tools/note_get.yaml
version: 1.0.0
description: Read one note by id.
parameters:
  id:
    type: string
    required: true
sql:
  dsn: KDEPS_NOTES_DB           # environment variable holding the SQLite file path
  query: SELECT id, title FROM notes WHERE id = ?
  params: [id]                  # bound to the ? placeholders, in order
```

`mode: rows` (the default) returns a JSON array of row objects. `mode: exec` runs a write and returns `N rows changed`. kdeps registers the tool only when you set the environment variable.

## Declared exec tools

A tool whose definition has an `exec:` block runs one program directly (no shell) and needs no Go code. `ocr_image`, `transcribe_audio_offline` and `speak_text_offline` ship this way.

```yaml
# tools/ocr_image.yaml (shipped, abridged)
version: 1.1.0
description: Extract text from an image via tesseract OCR ...
parameters:
  file: {type: string, required: true}
  language: {type: string, default: eng}
exec:
  command: tesseract          # looked up on PATH when the tool runs
  install: tesseract-ocr      # the error names it when tesseract is missing
  paths: [file]               # workspace root, plus ~/.kdeps and /tmp
  args:                       # templates over .args; an arg that renders empty is dropped
    - "{{.args.file}}"
    - stdout
    - "-l"
    - "{{.args.language}}"
```

| Field | Meaning |
|---|---|
| `command` | Program to run, found on `PATH` |
| `args` | One template per argument; empty results are dropped, so an optional flag is two conditional args |
| `paths` | Parameters holding file paths; each is checked like `read_file`'s path |
| `install` | Package to name when `command` is missing |
| `env` | As in an `http:` block: names templates read as `.env.NAME` (a trailing `""` makes one optional) |
| `timeout` | Per-run limit (Go duration, default `60s`) |
| `result` | Template over `.args`, `.env` and `.stdout`; empty returns stdout trimmed |
| `save` | The program writes a file: `path` and `ext` as in an `http:` block. Give the program the path with `{{.save}}` in `args`. The answer is the path. |
| `help` | List of `match` and `text`. If the error output contains `match`, kdeps adds `text` (a template over `.args`) to the error. With `replace: true`, `text` takes the place of the error output. With `fail: true`, a match also fails a run that ended with exit code 0. |
| `audio` | For a program that turns speech into text, see [below](#tools-for-speech) |

A non-zero exit returns `<tool>: <command>: exit status N: <stderr>` to the model. A tool declares `http:` or `exec:`, not both.

### Tools for speech

An `http:` or `exec:` block for speech to text can have `audio:`. kdeps then changes a file that the service does not read with `ffmpeg`, cuts a long recording in a silence, makes one call for each part with the path of that part in the parameter, and joins the answers with the right times.

```yaml
# from tools/transcribe_audio.yaml (shipped)
http:
  audio:
    param: file                  # the parameter with the path of the recording
    reads: [flac, mp3, m4a, wav] # what the service reads
    format: mp3                  # what kdeps changes other files into: mp3 or wav
    maxMB: "24"                  # the most of one call. Templates over .args, empty for no limit
    maxSeconds: "1200"
    output: "{{.args.responseFormat}}"   # text, segments, srt, vtt, json or verbose_json
    # noOpus: true               # the program reads .ogg files, but not with Opus sound
```

For `segments`, `srt` and `vtt`, the service must answer with times: the JSON of Whisper with `segments`, SRT, VTT, or the lines that `whisper-cli` prints.

## Declared python tools

A tool whose definition has a `python:` block runs one Python script and needs no Go code. With no `packages:`, the script runs directly on the system `python3` (or `python`), with no venv. With `packages:`, it runs on the kdeps python runner behind the `python` tool, which installs them into a venv with [uv](/workflow/resources/python#install-uv). The script reads the call's arguments as a JSON object from `sys.argv[1]` and prints its answer. The script and its arguments reach python on stdin, so an argument of any size (a whole file's content) gets through.

```yaml
# tools/word_count.yaml (or ~/.kdeps/tools/word_count.yaml)
version: 1.0.0
description: Count the words in a text.
parameters:
  text:
    type: string
    required: true
python:
  script: |
    import json, sys
    args = json.loads(sys.argv[1])     # {"text": "..."}
    print(len(args["text"].split()))   # printed text is the tool's answer
  packages: []          # pip packages installed into the runner's venv first
  timeout: 30s          # optional; the runner's default when empty
```

The script's output is UTF-8 on every platform (`PYTHONIOENCODING=utf-8`). An `env:` block operates as in an `http:` block. kdeps gives each resolved value to the script as an environment variable with the same name. The shipped `web_search` uses one to make its endpoint replaceable:

```yaml
# tools/web_search.yaml (shipped, abridged)
python:
  timeout: 30s
  env:
    SEARCH_URL: [KDEPS_WEB_SEARCH_URL, ""]  # trailing "" = optional; unset uses lite.duckduckgo.com
  script: |
    ...
```

A tool declares at most one of `http:`, `exec:`, `sql:` or `python:`.

## Your own tools

A tool that belongs to one project goes in `components/NAME/tool.yaml` of that project, so it travels with it: see [Your own connector](/reference/resources/connectors#your-own-connector). A tool for all your projects on this computer goes in `~/.kdeps/tools/`. A file with an `http:`, `exec:`, `sql:` or `python:` block is a new tool. kdeps registers it for the agent and serves it on `/apis/tools.kdeps.io/v1/tools/<name>/call`, with no registry or lock entry and no Go code. A file named like a shipped tool replaces its definition.

```yaml
# ~/.kdeps/tools/git_version.yaml - the file name is the tool name
version: 1.0.0
description: Print the installed git version.
exec:
  command: git          # run directly, no shell
  args: ["--version"]
```

```bash
curl -s -X POST -H "Authorization: Bearer $KDEPS_API_TOKEN" -H "Content-Type: application/json" \
  -d '{}' http://127.0.0.1:9095/apis/tools.kdeps.io/v1/tools/git_version/call
# git version 2.47.0
```

## The call runs in the kdeps API

The kdeps API serves a declared `http:` or `exec:` tool, as it serves all other tools. The tool asset declares the call. The handler runs it. The agent loop and a workflow component both reach it the same way.

```text
workflow YAML -> component YAML -> POST http://kdeps.api/apis/tools.kdeps.io/v1/tools/{name}/call -> handler -> http: or exec: block
agent loop    -> POST http://kdeps.api/apis/tools.kdeps.io/v1/tools/{name}/call -> handler -> http: or exec: block
```

```yaml
# resources/ocr.yaml
actionId: ocrText
name: Extract text
component:
  name: ocr_image          # assets/components/ocr_image/component.yaml POSTs the tool's route
  with:
    file: /tmp/scan.png
```

A required `env` entry that is unset keeps the tool out of the agent's catalog. A direct API call returns `<tool>: required environment variables are not set`.

## Parameter-name synonyms

Sometimes a model gives an argument a name that is almost correct. Examples are `pattern` (from `grep`) for `query` of `search_local`, or `path` (from `cat`) for `file_path` of `read_file`. Before dispatch, kdeps changes these synonym keys to the key that the tool expects. It does not overwrite a real key that is already there. Alternate *tool* names are [tool aliases](#tool-aliases), declared in each tool's definition.

## Failed tool calls are fed back to the model

kdeps returns each tool failure to the model as `{"error": ...}` **with a
`[TOOL FAILED]` banner** ("nothing changed - fix the cause and retry, or say it
failed"). As a result, the model does not miss the error.

If a work tool fails, the turn does not end on a "done" claim immediately after
the failure. The loop asks for a real success or an honest "it failed". It
asks a maximum of two times, and the second request is a repeat. This is the
same limit as for the other corrective nudges.

If the model does not acknowledge the failure after the two requests, kdeps
adds a notice after the response. The notice gives the tool and its error.
As a result, kdeps keeps the claim, but clearly marks it as not resolved. kdeps accepts
an honest admission (in all words) immediately, with no nudge.

The loop makes notices about budget changes and context-window trims. kdeps
adds these notices to the context of the model as `[kdeps] ...` messages. The
model can adjust to them.

## Permission modes

To limit the tools that the agent can call, set `KDEPS_PERMISSION_MODE`:

```bash
KDEPS_PERMISSION_MODE=read-only ./kdeps          # reads, searches, lookups only
KDEPS_PERMISSION_MODE=workspace-write ./kdeps    # adds file writes and bash_exec
KDEPS_PERMISSION_MODE=danger-full-access ./kdeps # no restrictions (default)
```

Set the mode for one project in its `.env` file (`kdeps new` writes the lines, commented out, in `.env.example`), or for every project in `~/.kdeps/config.yaml`:

```yaml
defaults:
  permission_mode: ask            # KDEPS_PERMISSION_MODE
  ask_judge: jev                  # KDEPS_ASK_JUDGE
  ask_judge_min_confidence: 0.9   # KDEPS_ASK_JUDGE_MIN_CONFIDENCE
```

A variable in the shell wins over `.env`, and `.env` wins over `config.yaml`.

`kdeps run` and `kdeps validate` show the mode when you set one, for example `Tool permissions: read-only (calls that need more are refused)`. A value that kdeps does not know, such as `readonly`, stops them with the closest name (`did you mean "read-only"?`). An unknown `KDEPS_ASK_JUDGE` or a `KDEPS_ASK_JUDGE_MIN_CONFIDENCE` that is not a number from 0 to 1 also stops them. Where kdeps reads the mode without this check, an unknown value means `read-only`, not `danger-full-access`.

A blocked call does not run. It returns a `permission denied` tool error to the model, and the model explains the limit. Tools that are not in the built-in policy need `workspace-write`. These include workflow, component, and agency tools. As a result, `read-only` blocks all tools that can change state.

The tool-to-mode mapping is one YAML file, `policy/permission.yaml` in the policy asset set. Each tool names a tier, and each tier names the mode it needs:

```yaml
default: allow     # an unlisted tool needs workspace-write (the default); deny needs danger-full-access
tiers:
  T0: read-only
  T1: workspace-write
tools:
  read_file: T0
  bash_exec: T1
```

If kdeps cannot load the built-in policy (for example, the asset download is blocked) or cannot parse `~/.kdeps/policy/permission.yaml`, it says so on stderr and fails closed: each tool needs `danger-full-access`, so `read-only` and `workspace-write` refuse tool calls, ask mode asks a person about each call, and the JEV judge is off. In `danger-full-access`, the default, tools run as before.

A tier can also name `ask` (T2 in the built-in file, for example `email_send` and `stripe_post`): a tool on that tier needs a person to approve each call, in every permission mode. With no terminal and no approver, kdeps refuses the call. Set `default: deny` to run tools that are not listed only in `danger-full-access`. These include workflow, component, and agency tools.

### Ask mode with a judge

`KDEPS_PERMISSION_MODE=ask` asks you before each call that can change state (T1). Reads (T0) never ask. In the chat prompt of a project (`kdeps` in its folder), the question has three answers: `y` or Enter for one time, `a` for always in this session, and each other key to deny. A served workflow waits, as a step with `approval:` does: `kdeps approve` lists the call, and `kdeps approve ID` or `kdeps reject ID` answers it. A workflow chat asks the same way, with `loop:` or with only `tools:`, and a rejected call tells the model `permission denied by user`, with the instruction not to call it again or reach the same result another way, and to say in its answer that the call was refused. A tool on the `ask` tier (T2) asks the same way in every mode. To be asked less often, let TypeSafe's JEV judge each call first:

```bash
export TYPESAFE_API_KEY=...            # or: kdeps secret set typesafe_api_key
KDEPS_PERMISSION_MODE=ask KDEPS_ASK_JUDGE=jev ./kdeps
```

Before kdeps asks you, it sends JEV the whole conversation and the pending call, and asks whether the call can run without you. If JEV picks `approve` with at least 0.9 confidence, the call runs and the terminal shows `JEV: approve (0.97), runs without asking`. In every other case, kdeps asks you as before, and the line before the question shows why:

- JEV is unsure, or picks `ask`.
- JEV does not answer, or the key is missing.
- The conversation is too long to send whole (over about 262k tokens).

JEV never refuses a call. A tool on the `ask` tier (T2) always asks you. When no one can be asked (no terminal and no approver), kdeps does not call JEV.

A served workflow can also email the question, with Approve and Reject links: see [Ask by email](../workflow/resources.md#ask-by-email).

`KDEPS_ASK_JUDGE_MIN_CONFIDENCE=0.8` changes the threshold. The question, the choices, and the defaults are in the `askJudge` block of `policy/permission.yaml`.

### Your own policy file

To change the policy, write `~/.kdeps/policy/permission.yaml` with only what you want to change. The built-in policy stays for the rest, also for tools that a later version adds:

```yaml
tools:
  bash_exec: T2        # a person approves each shell command, in every mode
  write_file: T3       # needs a token: kdeps allow write_file
```

A file with `default:` replaces the built-in policy as a whole. Use it for a strict list, where each tool that you do not list needs `danger-full-access`:

```yaml
default: deny
tools:
  read_file: T0
  search_local: T0
```

Without `tiers:`, such a file uses the built-in tiers T0 to T3.

`kdeps run` and `kdeps validate` name the file when it is in use, and a refusal ends with its path. They and `kdeps doctor` warn about a key, a tier or a tool name in it that looks like a mistake:

```text
- Tool policy: the built-in policy and /home/me/.kdeps/policy/permission.yaml
  Warning: /home/me/.kdeps/policy/permission.yaml: tools: kdeps has no bash_exce; did you mean "bash_exec"?
```

A listed tool whose tier is not in `tiers:` needs `danger-full-access`. If kdeps cannot read the file, it uses `default: deny` with no tool list, so each tool needs `danger-full-access` (see [above](#permission-modes)). A tier that names an unknown mode needs `danger-full-access` too.

A tier can name `token` (T3 in the built-in file, unused by default). A tool or step on that tier runs only when a valid capability token exists for its scope:

```bash
kdeps allow bash_exec --ttl 1h   # scope: a tool name, or stage:<name> such as stage:exec
kdeps allow                      # each token and whether it is valid
kdeps allow --remove ID          # delete one
```

Tokens are YAML files in `~/.kdeps/tokens`. Without a valid token, kdeps refuses the call, and the error gives the grant command. `--ttl` takes a duration such as `30m`, `1h` or `7d`. `kdeps allow` warns when nothing in the policy asks for the token. A new token or `--remove` applies to an agent that runs, with no restart. A change of the policy file applies at the next start of `kdeps run`. (`kdeps allow` is new after 3.50.0. In 3.50.0 and older, the commands are `token grant`, `token list` and `token revoke`.)

### Limits for the steps of a workflow

The steps that you write have the same tiers, in the `resources` table of the file. The `tools` table is for the calls that a model makes. Each run, also plain `kdeps run`, checks each step, and each entry of `before:` and `after:`, against `KDEPS_PERMISSION_MODE` before it runs. If a step needs a higher mode, kdeps refuses it and the workflow stops.

A `component:` step goes by the name of the component. A name that is not in the table goes by `component`:

```yaml
resources:
  component: T1        # each component that is not listed
  exec: T3             # component: exec needs a token: kdeps allow stage:exec
  http_request: T0     # component: http_request also runs in read-only mode
```

In `read-only` mode, a step on a component that only reads also runs: `search_local`, `read_file`, `web_search`, `sql_read` and each other name of tier T0 in the `tools` table. A step on `file`, `sql` or `http_request` does not, whatever the step does with it. To read a file or a table, use `read_file` or `sql_read`.

`kdeps validate` and `kdeps run` name what the mode refuses before the first request:

```text
- Tool permissions: read-only (calls that need more are refused)
  Warning: the step save cannot run: stage "exec" requires permission "workspace-write" but run mode is "read-only" (set KDEPS_PERMISSION_MODE)
  Warning: the chat ask cannot use the tools bash_exec, write_file in KDEPS_PERMISSION_MODE=read-only
```

In `ask` mode, steps run without a question. Only the tool calls of a model ask. To make a step wait for a person, give it [`approval:`](/reference/workflow/resources#approval). kdeps refuses a step whose tier in the `resources` table is `ask` (`T2`); the built-in table has no such line. The tier of a name in the `tools` table does not count for a step: a step on `email_send` (`T2` as a tool) goes by `component` (`T1`), so it runs in `workspace-write` and sends with no approval.

The kdeps tool calls of a workflow chat (`write_file`, `bash_exec`, ...) go through the `tools` table in the same way. kdeps refuses a call above the run mode, an `ask`-tier tool, or a `token`-tier tool with no token. The model gets the refusal as the tool result.

When an instrument session records, each gate decision is a `permission_decision` event. The event has the tool, the mode that it needs (`required`), and the active mode (`mode`). It also has `decision` (`allow` or `deny`), and the `reason` if kdeps denies the call.

## See also

- [Fenced tools](/workflow/agent-loop/fenced-tools) - invoke blocks and narration
- [Harness reminders](/reference/agent-loop/tool-reference#harness-reminders) - force a guidance section onto every turn
- [File tools](/reference/agent-loop/tool-reference#file-tools) - read, write, list
- [Edit file](/reference/agent-loop/tool-reference#edit-file) - replace or append on one line
- [Memory and identity](/reference/agent-loop/tool-reference#memory-and-identity) - memory_save, memory_search, memory_query, identity_get
- [Shell execution](/reference/agent-loop/tool-reference#shell-execution) - bash_exec, jobs
- Web and search - web_search, wikipedia, web_scraper, feed_read, [browser](/reference/resources/browser)
- [Data tools](/reference/agent-loop/tool-reference#data-tools) - calculator, SQL, embeddings, rerank
- [Action tools](/reference/agent-loop/tool-reference#action-tools) - HTTP, local search, documents, git trailer
- [Agent loop](/workflow/agent-loop/) - overview
