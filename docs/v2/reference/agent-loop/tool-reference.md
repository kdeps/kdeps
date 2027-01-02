# Tool reference

Overview: [Built-in tools](/workflow/agent-loop/tools).


The built-in tools of a chat with `loop:`, by group. The catalog and permission modes are on [Built-in tools](/workflow/agent-loop/tools).

## File tools

`read_file`, `write_file`, `edit_file`, `list_files`, `md5_file`, and `tail_file` run in the agent loop with no setup and no API key. All six are `python:` blocks in their tool assets (see [Built-in tools](/reference/agent-loop/tools#tool-definitions)) and run on the system python. Before the tool runs, kdeps compares each path argument with `KDEPS_WORKSPACE_ROOT` and the root-directory guard.

kdeps permits paths under `~/.kdeps` and `/tmp` with no prompt, also when the workspace root is a different folder. It asks for the files of `~/.kdeps` that hold keys or set the limits of the agent: `config.yaml`, `secrets.age`, `policy/`, `tokens/`, `run/`, `events/`, `tools/`, `bin/`, `letsencrypt/`, `http-sessions/`, the same folders in `assets/`, and `~/.kdeps` itself. On Windows, the permitted temp directory is the process temp directory. kdeps blocks a directory that has only the same name, and it always blocks `/`. kdeps converts a relative path to the absolute path in the working directory. Then it checks that path and gives it to the script.

Permission modes, lean mode, and harness reminders stay on [Built-in tools](/workflow/agent-loop/tools).

Each of these tools is also a workflow component. The component POSTs to `/apis/tools.kdeps.io/v1/tools/{name}/call` and passes `file_path` (`path` for `list_files`). The session's last file, `match_id`, and the colored diff stay in the agent loop.

### File operations

Always available. No environment variables required.

| Tool | Description |
|------|-------------|
| `read_file` | Read a text file with a 1-based line number on every line. PDF, Office, OpenDocument, EPUB and RTF files, archives and saved emails are refused with a pointer to `load_document`, which extracts their text |
| `write_file` | Write or overwrite a file with the exact bytes given (no newline translation), then read it back to verify |
| `edit_file` | Replace or append on one line: `line` or `match`, then `text` or `append` |
| `list_files` | List directory contents |
| `md5_file` | Compute a file's MD5 hash - a low-cost way to check if the content changed |
| `tail_file` | Read the last N lines of a file without loading the whole thing |

### Line numbers

`read_file` prefixes every line with its 1-based number and renders it `cat -A` style: tabs as `^I`, other control characters as `^X`, and `$` at the true line end (`  42⇥code$`). Indentation, trailing whitespace and stray control characters stay visible. `edit_file`'s `line` uses these numbers.

### Size cap

`read_file` refuses a file, and `write_file` refuses content, larger than the `file-read-limit` event (1 MiB by default). The agent loop passes the event's value to the script. A workflow component that calls the tool gets the 1 MiB default.

```yaml
# ~/.kdeps/events/file-read-limit.yaml
name: file-read-limit
on:
  bytes: 4194304  # read_file and write_file refuse anything past 4 MiB
run: reject
```

### Optional file_path

`read_file` treats `file_path` as optional: omit it and it reads the file most recently read, edited, or written this session. This helps when the model means "the file that I read last" and calls `read_file` with only `offset`/`limit`. `write_file`, `edit_file`, `md5_file`, and `tail_file` always need an explicit path.

### Colored diff

`write_file` and `edit_file` print a colored diff under the tool call: removed lines red, added green, with a few context lines. kdeps shortens large diffs (for example, a full new file). The diff shows only in the terminal. The model gets a short result.

### Jumping from search_local to read_file with match_id

A `search_local` result that finds its query in a file carries `match_id`, `line` and `revision` besides `path`/`snippet`. Pass `match_id` to `read_file` instead of `file_path` to jump to that hit. `context_before`/`context_after` (default 20 each, like `edit_file`'s `anchor` view) set how much code comes back:

```xml
<invoke name="search_local">
  <parameter name="path">/app</parameter>
  <parameter name="query">func handleLogin</parameter>
</invoke>
```

```json
{"results": [{"path": "/app/server.go", "match_id": "match-4a9f21bc", "line": 112, "revision": "sha256:...", "snippet": "..."}]}
```

```xml
<invoke name="read_file">
  <parameter name="match_id">match-4a9f21bc</parameter>
  <parameter name="context_after">40</parameter>
</invoke>
```

A `match_id` is local to the process. kdeps keeps a maximum number of them and removes the oldest first. Use it to connect a search to a read in the same session. It is not a permanent reference. If kdeps cannot find a `match_id` (removed, or from a different process), it gives a clear error with the ID. An explicit `file_path` always has priority over `match_id`.

Line edits with `edit_file` are on [Edit file](/reference/agent-loop/tool-reference#edit-file).

## Edit file

`edit_file` changes one line of an existing file. Give the line number (or words that are on the line). Then give the replacement text or the text to append. It is a [declared python tool](/reference/agent-loop/tools#declared-python-tools) in `tools/edit_file.yaml`. That YAML file contains all of its behavior. Reads, whole-file writes and `match_id` are on [File tools](/reference/agent-loop/tool-reference#file-tools).

```text
read_file (line numbers) -> edit_file {file_path, line | match, text | append} -> edited line(s), numbered
```

### Replace a line

```json
{"file_path": "/repo/app.py", "line": 12, "text": "    timeout = 30"}
```

Line 12 becomes `    timeout = 30`. `text` can have several lines. They replace the one line.

If `text` has no indentation, the tool adds the indentation of line 12 to each line. `"text": "timeout = 30"` gives the same result.

### Replace words on a line

```json
{"file_path": "/repo/app.py", "line": 12, "match": "30", "text": "60"}
```

Only the first `30` on line 12 becomes `60`. Without `line`, the tool uses the first line that contains `match`.

`line`, `match` and `text` together are the safe call, and the description of the tool tells the model to use it first: only the old words change. A model often gives a line number that is one or two off. When the words are not on `line` and exactly one line within 3 lines has them, the tool edits that line, and the result shows its number. When no line or more than one line within 3 lines has them, the call fails, and the error shows what `line` contains and which lines contain `match`. A small model that gives only `line` and `text` often writes only the new value, which then replaces the whole line.

### Append

```json
{"file_path": "/repo/app.py", "line": 12, "append": "    retries = 3"}
```

The tool inserts `    retries = 3` after line 12. If you give no `line` and no `match`, the text goes after the end of the file.

### Result and errors

The result is the edited line number, the line as it was, and the line(s) as they now read with the line before and after:

```text
edited /repo/app.py at line 12. The line was:
    12	    timeout = 30
The file now reads there:
    11	def connect():
    12	    timeout = 60
    13	    retries = 3
If this is the wrong line, or the line lost words that must stay, edit line 12 again with the whole line as text.
```

A model that gave the wrong line number, or only the new value as `text`, sees that here and can correct it. After an `append`, the result shows the added lines with the line before and after.

A call fails and leaves the file unchanged when:

- you give both `text` and `append`, or neither of them (an empty value is the same as no value, so `text` cannot clear a line)
- `line` is outside the file, or the line does not contain `match` and it is not true that exactly one line within 3 lines of it does
- no line contains `match`

To create or rewrite a whole file, use `write_file`.

## Shell execution

`bash_exec`, one of the [built-in tools](/workflow/agent-loop/tools), runs a shell command and returns its output to the model.

kdeps removes HTML escapes from a command before it validates and runs the command. If the text went through an HTML step before, some models write `&amp;&amp;` for `&&`, `&quot;` for `"`, or `&lt;`/`&gt;` for `<`/`>`. kdeps does the same for `sql_query`, because an escaped comparison (`WHERE x &lt; 5`) is the same problem there.

A non-zero exit returns that output with the error. The model sees stderr and the end of stdout, not only `exit status 1`. A long `go test` log keeps the summary at the end.

Each call starts in the working directory of the session. A `cd` or an `export` lasts for that call only, so write `cd web && npm test`.

| Parameter | Description |
|-----------|-------------|
| `command` | The shell command |
| `background` | `true` runs the command as a job. The call returns its `job_id` and its first output after one second. If the command ends before that, the call returns the result. |
| `timeout` | Stop the command, and the processes that it started, after this many seconds. The error has the end of the output. |

kdeps stops a command that has no `timeout` and prints nothing for 10 minutes. Such a command usually waits for input.

### Servers and long jobs

An agent can start a server, test it and stop it:

```text
bash_exec     {"command": "npm run dev", "background": true}  -> {"status":"backgrounded","job_id":1,"output":"..."}
bash_exec     {"command": "curl -s localhost:3000/health"}    -> ok
bash_job_wait {"job_id": 1, "timeout": 1}                     -> job 1 is still running after 4s. Output so far: ...
bash_job_stop {"job_id": 1}                                   -> job 1 stopped
```

| Tool | Description |
|------|-------------|
| `bash_job_list` | Show all background jobs with status (`running`/`done`/`failed`), elapsed time, and command |
| `bash_job_wait` | Wait until a job ends and return its output. After `timeout` seconds (default 300), return the output so far. The job goes on. |
| `bash_job_stop` | Stop a job and the processes that it started, and return the end of its output |

List the job tools in `loop.tools` next to `bash_exec`:

```yaml
# resources/assistant.yaml
chat:
  loop:
    tools: [read_file, edit_file, bash_exec, bash_job_list, bash_job_wait, bash_job_stop]
```

A command that leaves a process behind (`npm run dev &`) returns when the shell ends. The process becomes a job if it still writes to the output of the command. A process that writes to a file (`nohup npm run dev > log.txt 2>&1 &`) is not a job, and it goes on after kdeps ends.

Jobs belong to the kdeps process, not to one request or one conversation. When kdeps ends, it stops them.

On Windows, `bash_job_stop` cannot find the processes of a command that ended with `&`. Use `background: true` there.

Set `KDEPS_ALLOW_BASH=false` to disable all four `bash_*` tools.

## Memory and identity

`memory_save`, `memory_search`, `memory_delete`, and `memory_query` read and write the agent store during a turn. `identity_get` returns the configured name, email, and address. They are always registered. The rules for every tool are on [Built-in tools](/workflow/agent-loop/tools).

### Memory tools

Always available. You do not need environment variables.

`memory_save`, `memory_search`, and `memory_delete` run through the [kdeps API](/reference/api). They use the memory of the project, also in a workflow step or a `memory_save` component.

`memory_query` runs through the [kdeps API](/reference/api). An empty query returns `memory_query: query is required`. A call that is not in an agent loop has no `tool_calls`. The agent installs the loop before the call.

| Tool | Description |
|------|-------------|
| `memory_save` | Save a fact to persistent memory. Injected into every LLM call automatically. |
| `memory_search` | Search memory entries by key or value. At most 20 matches, best first (key hit, then more query words, then newer); each value cut at 500 characters. |
| `memory_delete` | Remove a memory entry by key. |
| `memory_query` | Run an expr-lang relational query over agent state: `memory` (persistent entries) and `tool_calls` (recent tool call history). Supports `filter()`, `map()`, `join()`, `union()`. String matching is infix: `.value contains "x"`, `.key startsWith "x"`, `.value matches "regex"`; `contains(...)` is a parse error. |

kdeps keeps memory for each project as markdown notes in the knowledge vault, `<vault>/projects/<project>/memory/` (see [Persistent memory](/workflow/agent-loop/memory)). Facts stay across sessions. kdeps extracts facts from each turn automatically. A `[MEMORY: key] value` line saves a fact with no call to `memory_save`.

The `memory_*` tools are how the *model* reads and writes memory during a turn.

### Identity tool

Always available. `identity_get` returns the agent's configured name, email, and address - see [Agent Identity](/reference/advanced-config#agent-identity) for how to set one. Returns "No identity configured for this agent." when unset. Never returns account credentials, even if configured. A model that can read a password can leak it in its own output.

## Data tools

`calculator`, the SQLite tools, and the local embedding store need no key. A tool that `loop.tools` names and that is not on this computer yet is installed the first time `kdeps validate` or `kdeps run` reads the workflow, the way a component is. A name no tool has stops validation, with the nearest tool name. The SQLite tools use `db_path`. If `db_path` is not set, they use `KDEPS_SQL_DB_PATH`. Wolfram, remote RAG, the rerankers and `jev_decide` register only when you set their key or URL. They are [declared HTTP tools](/reference/agent-loop/tools#declared-http-tools), and their tool asset fully defines them. Before `sql_query` text runs, kdeps removes its HTML escapes, as for [`bash_exec`](/reference/agent-loop/tool-reference#shell-execution).

Permission modes stay on [Built-in tools](/workflow/agent-loop/tools).

### Computation

| Tool | Required env var | Description |
|------|-----------------|-------------|
| `calculator` | (none) | Evaluate an arithmetic expression: numbers, `+ - * / // % **`, parentheses and the `math` module's functions and constants (`sqrt(16)`, `log(8, 2)`, `pi`). A `python:` block in `tools/calculator.yaml`; exponents above 10000 are rejected |
| `wolfram_alpha` | `WOLFRAM_APP_ID` | Wolfram Alpha queries |

### Data and SQL

For an agent that answers questions from a database, use `sql_read`. It reads the same named connections as the `sql` component (`sql_connections` in `~/.kdeps/config.yaml`, or `KDEPS_SQL_CONNECTIONS_<NAME>_CONNECTION`), on any database the `sql` component reaches. It runs only statements that read (`SELECT`, `WITH`, `VALUES`, `SHOW`, `EXPLAIN`, `DESCRIBE`), in a transaction that is read-only where the database supports it (PostgreSQL, MySQL; SQLite gets `query_only`) and is always rolled back. It needs only the read-only permission mode. With one connection set, the model can leave `connectionName` out. `sql_ops` runs any statement, writes included, and needs `workspace-write`.

```yaml
# resources/answer.yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  loop:
    tools: [sql_read]     # reads sql_connections; cannot change data
```

The three SQLite tools are `python:` blocks in their tool assets (Python's built-in `sqlite3`). Each tool opens the file read-only (`mode=ro`), so a query cannot write to it. First, the tool compares `db_path` with `KDEPS_WORKSPACE_ROOT`. Paths under `~/.kdeps` and `/tmp` are also permitted. `sql_ops` (named connections, any driver) stays in Go.

| Tool | Required env var | Description |
|------|-----------------|-------------|
| `sql_read` | a `sql_connections` entry | Run one statement that reads against a named connection, any database; it cannot change data |
| `sql_ops` | a `sql_connections` entry | Run any statement or a transaction against a named connection (writes included) |
| `sql_list_tables` | `db_path` or `KDEPS_SQL_DB_PATH` | List the tables in a SQLite file |
| `sql_describe_table` | same | The table's `CREATE TABLE` statement |
| `sql_query` | same | Run one `SELECT` or `WITH` query; tab-separated rows, column names first |

### Embeddings and reranking

| Tool | Required env var | Description |
|------|-----------------|-------------|
| `embedding_vectorize` | (none) | Convert texts to vectors with an embedding model of `openai`, `google` or `ollama`. In a workflow, `fromJSON(fromJSON(get('ID')).vectors)` is the list of vectors |
| `embedding_search` | (none) | Semantic search over the local embedding DB |
| `retrieve_context` | `KDEPS_RAG_BASE_URL` | Get chunks from a [search service of your own](/reference/resources/retrieve-context) (only registered when the URL is set). `KDEPS_RAG_API_KEY` is its key, if it checks one |
| `cohere_rerank` | `COHERE_API_KEY` | Rerank results using Cohere |
| `voyageai_rerank` | `VOYAGEAI_API_KEY` | Rerank results using VoyageAI |
| `jina_rerank` | `JINA_API_KEY` | Rerank results using Jina |

### Typed decisions

| Tool | Required env var | Description |
|------|-----------------|-------------|
| `jev_decide` | `TYPESAFE_API_KEY` | One typed decision from TypeSafe's JEV model: give it the whole context (`state`), a `question` and fixed `choices`. It returns `choice`, `confidence` (0 to 1) and `probabilities`. JEV writes no text, so the answer is always one of the choices. Up to 64k tokens of state, or 262k with `long_context: true`. The state goes to TypeSafe |

## Action tools

`http_request`, `search_local`, `transcribe_audio`, `transcribe_audio_offline`, `speak_text`, `speak_text_offline`, `generate_image`, `ocr_image`, `ocr_pdf`, `load_document`, `sheet_read`, `sheet_write`, `word_write`, `office_texts`, `pdf_write`, `pdf_form_read`, `pdf_form_fill`, `pdf_pages`, `archive_read`, `archive_write`, `data_read`, `data_write`, `image_read`, `image_write`, `html_write`, `chart_write`, `qr_write`, `qr_read`, `compare_files`, `table_query`, `google_sheet_read`, `google_sheet_write`, `github_read`, `github_answer`, `file_server_list`, `file_server_get`, `file_server_put`, `file_server_move`, `file_server_delete`, `site_read`, `site_pages`, `site_check`, `calendar_read`, `calendar_free`, and `calendar_write` are always on. The `later_*` tools register in a workflow with a [`later` listener](/workflow/later). Google cache registers when you set its credentials. Commits the agent creates carry a co-author trailer. Permission modes stay on [Built-in tools](/workflow/agent-loop/tools).

### Git commit attribution

Commits that the agent creates have a co-author trailer with the names of kdeps and the model that wrote them. The trailer records the model that made the commit:

```text
Co-Authored-By: kdeps (deepseek/deepseek-reasoner) <noreply@kdeps.com>
```

The model name changes with the location where the model runs:

| Model | Trailer |
|-------|---------|
| Cloud provider | `kdeps (deepseek/deepseek-reasoner) <noreply@kdeps.com>` |
| Cloud provider | `kdeps (openai/gpt-6-luna) <noreply@kdeps.com>` |
| Ollama | `kdeps (ollama/llama3.2) <noreply@kdeps.com>` |
| llamafile | `kdeps (hfuser/gemma4-2-9b llamafile) <noreply@kdeps.com>` |
| GGUF | `kdeps (hfuser/gemma4-2-9b gguf) <noreply@kdeps.com>` |

Cloud and Ollama model names start with the provider (`provider/model`). Local llamafile and GGUF names already have their HuggingFace namespace, so kdeps adds the runtime to the end. Often the same repository has both forms.

With no model configured, the trailer falls back to `Co-Authored-By: kdeps <noreply@kdeps.com>`.

A configured [identity](/reference/advanced-config#agent-identity) takes priority over all of the above: with `identity.name`/`identity.email` set, the trailer becomes `Co-Authored-By: Sales Bot <sales-bot@example.com>` and does not give the model name.

### Actions and integrations

| Tool | Required env var | Description |
|------|-----------------|-------------|
| `github_read` | none for a public repository, else `GITHUB_TOKEN`, `GH_TOKEN` or vault `github_token` | Read an issue or a pull request with its comments and its diff, or list the new ones. See [GitHub issues and pull requests](/workflow/github) |
| `github_answer` | `GITHUB_TOKEN`, `GH_TOKEN` or vault `github_token` | Comment on an issue or a pull request, set labels, write notes on lines, close it |
| `github_get` | `GITHUB_TOKEN`, `GH_TOKEN` or vault `github_token` | Read the GitHub REST API |
| `github_post` | `GITHUB_TOKEN`, `GH_TOKEN` or vault `github_token` | Create GitHub issues, comments and pull requests |
| `github_patch`, `github_put` | the same | Close and edit issues and pull requests, merge, write files |
| `github_delete` | the same | Delete comments, branches and files (asks a person) |
| `slack_get` | `SLACK_BOT_TOKEN`, `SLACK_TOKEN` or vault `slack_token` | Read Slack channels, messages and users |
| `slack_post`, `slack_send_file` | `SLACK_BOT_TOKEN`, `SLACK_TOKEN` or vault `slack_token` | Send and update Slack messages, send a picture or a file (scope `files:write`) |
| `notion_get` | `NOTION_TOKEN`, `NOTION_API_KEY` or vault `notion_token` | Read Notion pages and blocks |
| `notion_post` | `NOTION_TOKEN`, `NOTION_API_KEY` or vault `notion_token` | Search Notion, query databases, create pages |
| `notion_patch` | `NOTION_TOKEN`, `NOTION_API_KEY` or vault `notion_token` | Update and archive Notion pages, append blocks |
| `airtable_get`, `airtable_post`, `airtable_patch` | `AIRTABLE_TOKEN`, `AIRTABLE_API_KEY` or vault `airtable_token` | Read, create and change Airtable records; `airtable_delete` deletes one (asks a person) |
| `stripe_get` | `STRIPE_SECRET_KEY`, `STRIPE_API_KEY` or vault `stripe_secret_key` | Read Stripe customers, payments and invoices |
| `stripe_post` | same as `stripe_get` | Create and change Stripe objects; a person approves each call (T2) |
| `telegram_get`, `telegram_post`, `telegram_file`, `telegram_send_file` | `TELEGRAM_BOT_TOKEN`, `TELEGRAM_TOKEN` or vault `telegram_bot_token` | Read the Telegram Bot API, send and edit messages, save a file that a user sent, send a picture or a file |
| `discord_get`, `discord_post`, `discord_send_file` | `DISCORD_BOT_TOKEN` or vault `discord_bot_token` | Read Discord channels and messages, send messages, send a picture or a file |
| `whatsapp_post` | `WHATSAPP_ACCESS_TOKEN` or vault `whatsapp_access_token` | Send WhatsApp messages (Cloud API) |
| `jira_get`, `jira_post`, `jira_put` | `JIRA_URL`, `JIRA_EMAIL`, `JIRA_API_TOKEN` or their vault secrets | Read, create and edit Jira issues |
| `email_read`, `email_send`, `email_update` | `EMAIL_ADDRESS`, `EMAIL_PASSWORD` or vault `email_address`, `email_password`. Outlook: [sign in](/workflow/outlook-mail) | Read emails, send them, and move them to a folder (`email_update`, after 3.50.0); a person approves each `email_send` (T2) |
| `google_cache_create` | `GOOGLE_API_KEY` | Create a Google AI cached content object |
| `google_cache_list` | `GOOGLE_API_KEY` | List Google AI cached content objects |
| `google_cache_delete` | `GOOGLE_API_KEY` | Delete a Google AI cached content object |

`google_cache_create`, `google_cache_delete`, and `google_cache_list` run through the [kdeps API](/reference/api). The agent registers them for the model only when you set `GOOGLE_API_KEY`.

### Resource-backed tools

These always-on tools invoke the corresponding kdeps executor directly:

| Tool | Description |
|------|-------------|
| `http_request` | Make an HTTP request (GET/POST/PUT/DELETE/PATCH) |
| `search_local` | Search files in a folder (`path`), or, with no `path`, the working directory. Dot-directories, vendor/build folders (`node_modules`, `vendor`, `target`, caches), and files over 1 MiB are skipped. Key and credential files are never returned |
| `transcribe_audio` | Transcribe a sound or video file through a Whisper API (OpenAI, Groq, or a local HTTP server), as text, segments with times, or subtitles; a declared HTTP tool |
| `transcribe_audio_offline` | Transcribe offline with whisper.cpp (`whisper-cli`), no API key, as text, segments with times, or subtitles; a declared exec tool |
| `speak_text` | Turn text into a sound file with ElevenLabs, Groq or a local HTTP server; a declared HTTP tool |
| `speak_text_offline` | Turn text into a WAV file with `espeak-ng`, no API key; a declared exec tool |
| `generate_image` | Make a picture from a text with OpenAI or a local HTTP server; a declared HTTP tool |
| `ocr_image` | Extract text from an image via tesseract (local, no API key); a [declared exec tool](/reference/agent-loop/tools#declared-exec-tools) |
| `ocr_pdf` | Extract text from a scanned PDF via tesseract, page by page (local, no API key); a [declared python tool](/reference/agent-loop/tools#declared-python-tools) |
| `load_document` | Read the text of a PDF, Word, Excel, PowerPoint or OpenDocument file, a web page (a file or an address), a CSV file, a directory, the files in a zip or tar archive, or a saved email (`.eml`, `.msg`, `.mbox`) with its attachments. With `records`, one document for each record of a JSON, XML, YAML or TOML file. A web page comes back as Markdown; with `sections`, one document for each heading of a Markdown or HTML file |
| `sheet_read` | Read the rows of a sheet of an Excel or OpenDocument file |
| `sheet_write` | Write rows or cells to a sheet of an Excel file, or make the file |
| `word_write` | Make a Word file from Markdown, or fill in a Word template |
| `office_texts` | Read the texts of a Word, PowerPoint or Excel file, or make a copy with other texts and the same look |
| `pdf_write` | Make a PDF from Markdown, with a logo, a header and page numbers |
| `pdf_form_read` | List the fields of a PDF form, with their values and options |
| `pdf_form_fill` | Fill in a PDF form |
| `pdf_pages` | Join PDF files and pictures, take pages out, turn pages, split a PDF, add a stamp or a password |
| `archive_read` | List the files of a zip or tar archive, or the attachments of a saved email, and unpack them in a folder |
| `archive_write` | Make a zip or tar.gz archive of files and folders |
| `data_read` | Read a JSON, JSON lines, XML, YAML or TOML file as data: the value at a path, a list a part at a time, or an outline of a large file |
| `data_write` | Write a value as a JSON, JSON lines, XML, YAML or TOML file |
| `image_read` | Read the format and the size of a picture, and the date, the camera and the place of a photo |
| `image_write` | Make a smaller, cut, turned or converted copy of a picture |
| `html_write` | Make a web page from Markdown: one `.html` file with a title, a style and its pictures inside |
| `chart_write` | Draw a bar, line, area, pie or scatter chart from numbers, as a `.png` or `.svg` file |
| `qr_write` | Make a QR code or a barcode, as a `.png` or `.svg` file: a link, a Wi-Fi network, a contact, a product number |
| `qr_read` | Read the QR codes and the barcode in a picture, with what each text is for |
| `table_query` | Answer a question over tables in CSV, Excel and data files with one SQL query, also over two files together |
| `google_sheet_read` | Read the rows of a Google Sheet by its address. A public sheet needs no key. See [Google Sheets](/workflow/google-sheets) |
| `google_sheet_write` | Add rows to a Google Sheet, or change rows or cells |
| `site_read` | Read the pages of a whole website as Markdown, or in parts for a search index. See [Read a whole website](/workflow/websites) |
| `site_pages` | List the addresses of the pages of a website, from its sitemap or its links |
| `site_check` | Find the broken links and pictures of a website, with the pages that they are on |
| `file_server_list` | List the files on an SFTP, FTP or WebDAV server or in an S3 bucket, with their size and time |
| `file_server_get` | Fetch files from the server into a folder on this computer |
| `file_server_put` | Send files of this computer to the server |
| `file_server_move` | Move files on the server to another folder, or give one a new name |
| `file_server_delete` | Delete files on the server |
| `later_add` | Start the workflow again at a later time: a reminder, a follow-up. The three `later_*` tools are for a workflow with a [`later` listener](/workflow/later) |
| `later_list` | Show the runs that wait for their time |
| `later_cancel` | Cancel a run that waits |
| `compare_files` | Say what changed between two versions of a file: the lines of a document, the rows of a table, the fields of a data file |
| `calendar_read` | Read the events of a calendar (`.ics` file or address) in a period |
| `calendar_write` | Add, change or cancel an event in a calendar (`.ics` file or CalDAV server), and make the invitation |
| `calendar_free` | Find free times for an appointment in one or more calendars |

### Google AI cache tools

Available when you set `google_api_key` in `~/.kdeps/config.yaml`. They manage Google AI CachedContent. If you put large context (documents, long system prompts) in the cache first, repeated calls are faster and cost less.

| Tool | Description |
|------|-------------|
| `google_cache_create` | Create a Google AI CachedContent resource. Returns the cache name to use in `googleCachedContent` on a `chat:` resource. |
| `google_cache_delete` | Delete a CachedContent resource by name. |
| `google_cache_list` | List all cached content names in the current project. |

**Typical flow:**

```text
1. Agent calls google_cache_create with a large document
2. Google AI returns a CachedContent name (e.g. "cachedContents/abc123")
3. Agent calls google_cache_list to confirm the cache exists
4. Subsequent chat: resources reference the name via googleCachedContent
5. Agent calls google_cache_delete when the cache is no longer needed
```

The three tools are `http:` blocks in their tool assets: one call each to `https://generativelanguage.googleapis.com/v1beta/cachedContents`, with the key in the `x-goog-api-key` header. Without `GOOGLE_API_KEY` the agent does not list them and a kdeps API call returns `<tool>: required environment variables are not set`.

```yaml
# google_cache_create arguments
model: gemini-2.5-flash   # "models/" is added when missing
content: "<the long system prompt to cache>"   # Gemini rejects fewer than 1024 tokens
ttl: 3600s                # seconds with an s suffix; default 3600s (one hour)
```

Use `google_cache_delete` to remove a cache before its `ttl` ends and avoid storage charges.

## Agent session tools on the API

`judge_verdict`, `identity_get`, `load_skill`, `load_tools`, `subagent` and `ask_question` read or change the state of the chat that runs. Only the model of that chat can call them. They have no workflow component, and the kdeps API answers `404` (`tool not found`).

## Harness reminders

`remind: true` on a harness section puts its text onto every prompt and every tool result. Permission modes stay on [Built-in tools](/workflow/agent-loop/tools).

### Every prompt and every tool result

Each harness section has a normal place. A preamble section goes into the system prompt. A standalone entry operates only at its call site. Examples are a nudge, a praise line, and the compaction, judge, and refine prompts. `remind: true` overrides this.

The raw text of the section then goes onto each prompt, from the first turn. It also goes onto each tool result, also when its trigger does not occur.

```yaml
# ~/.kdeps/harness/tools-reminder.yaml (or harness/ in the workflow project)
name: tools-reminder
kind: standalone
remind: true        # add this text to every prompt and every tool result
body: >-
  Every capability you have is a kdeps tool. Call it.
```

Use it for a model that needs guidance more often than its normal place gives: a sandbox habit, a recurring unwanted pattern, a house style. Each reminder adds its tokens to every turn and every tool result, so keep the text short.

- Reminders are independent of `disabled:`. A disabled section can still be a reminder.
- An override file replaces the shipped entry of the same name, so copy the shipped `body:` when you only want to add `remind: true`.
