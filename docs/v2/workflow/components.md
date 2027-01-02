---
title: Find a component
description: Each ready-made kdeps component, sorted by the task that you have. Find the name, then add it to a project with kdeps add.
searchWords: component components list catalog plugin integration find
---

# Find a component

A component is a ready-made step. You call it by name in a resource and give it values under `with:`. This page lists each component by the task that it does.

```bash
kdeps info components              # the names of all components, in the terminal
kdeps info components --verbose    # each with what it does
kdeps info pdf_write               # the inputs of one component, as YAML to copy, and what it gives back
kdeps explain pdf_write            # the same, one line for each input; kdeps explain pdf_write.NAME shows one
kdeps explain excel                # the components and keys for a word
kdeps add pdf_write report         # write resources/report.yaml
```

kdeps downloads a component the first time that a project uses it. Some components also need a program that you install one time, such as Python 3 or tesseract: see [Programs that some steps need](/workflow/programs). A later step reads the result with `get('report')`.

## Find it on this page

| You want to | Section |
| :--- | :--- |
| Run a script or a command | [Run code](#run-code) |
| Call an API, read a page, search the web | [The web](#the-web) |
| Read, write, search or pack files, also on a server | [Files](#files) |
| Read or make JSON, Excel, Word, PDF, HTML, charts | [Data and documents](#data-and-documents) |
| Work with pictures, sound and scanned text | [Pictures and sound](#pictures-and-sound) |
| Query a database | [Databases](#databases) |
| Send email, read a calendar | [Email and calendar](#email-and-calendar) |
| Post to Slack, Telegram, Discord, WhatsApp | [Chat services](#chat-services) |
| Use GitHub, Jira, Notion, Airtable, Stripe | [Other services](#other-services) |
| Search your own documents by meaning | [Search your documents](#search-your-documents) |
| Keep facts between runs | [Memory and notes](#memory-and-notes) |
| Call another agent or an MCP server | [Other agents and tools](#other-agents-and-tools) |

## Run code

| You want to | Component | Read |
| :--- | :--- | :--- |
| Run a Python script | `python` | [Python](/workflow/resources/python) |
| Run a shell command and get its output and exit code | `exec` | [Exec](/workflow/resources/exec) |
| Run a shell command and get only its text | `bash_exec` | [Built-in tools](/workflow/agent-loop/tools) |
| Start a long command and wait for it later | `bash_exec` with `background`, `bash_job_list`, `bash_job_wait`, `bash_job_stop` | [Tool reference](/reference/agent-loop/tool-reference) |
| Do arithmetic | `calculator` | [Built-in tools](/workflow/agent-loop/tools) |
| Use git | `git` | [Git](/workflow/resources/git) |

## The web

| You want to | Component | Read |
| :--- | :--- | :--- |
| Call an HTTP API | `http_request` | [HTTP client](/workflow/resources/http-client) |
| Get the title, the text and the links of a page | `web_scraper` | [Web scraper](/workflow/resources/web-scraper) |
| Read all the pages of a website, list them, or find the broken links | `site_read`, `site_pages`, `site_check` | [Read a whole website](/workflow/websites) |
| Use a page that needs a real browser | `browser`, `browser_session`, `browser_cdp_open` | [Browser](/workflow/resources/browser) |
| Find pages on the web | `web_search`, `exa_search` | [Search](/workflow/resources/search) |
| Look up a subject or a computed answer | `wikipedia`, `wolfram_alpha` | [Built-in tools reference](/reference/agent-loop/tools) |
| Remind somebody, or run the workflow again at a later time | `later_add`, `later_list`, `later_cancel` | [Reminders and follow-ups](/workflow/later) |
| Read a news feed | `feed_read` | [Watch for changes](/workflow/watch) |
| Do a task on the screen of this computer | `computer_use` | [Computer use](/workflow/resources/computer-use) |

## Files

| You want to | Component | Read |
| :--- | :--- | :--- |
| Read, write, copy, move or delete a file, with a structured result | `file` | [File](/workflow/resources/file) |
| Read, write or change a text file, with a text result | `read_file`, `write_file`, `edit_file` | [Built-in tools](/workflow/agent-loop/tools) |
| List a folder, read the end of a log, get the MD5 of a file | `list_files`, `tail_file`, `md5_file` | [Tool reference](/reference/agent-loop/tool-reference) |
| List, fetch, send, move or delete files on an SFTP, FTP or WebDAV server or in an S3 bucket | `file_server_list`, `file_server_get`, `file_server_put`, `file_server_move`, `file_server_delete` | [Files on a server](/workflow/file-servers) |
| Search the files of a folder | `search_local` | [search_local](/workflow/resources/search-local) |
| See what changed between two versions of a file | `compare_files` | [Compare files](/workflow/compare) |
| Make or unpack a zip or tar.gz archive | `archive_write`, `archive_read` | [Zip files and saved emails](/workflow/zip-and-email) |

## Data and documents

| You want to | Component | Read |
| :--- | :--- | :--- |
| Read a Google Sheet, add or change its rows | `google_sheet_read`, `google_sheet_write` | [Google Sheets](/workflow/google-sheets) |
| Read or write JSON, XML, YAML or TOML | `data_read`, `data_write` | [Data files](/workflow/data-files) |
| Read or write an Excel sheet | `sheet_read`, `sheet_write` | [Office files](/workflow/office-files) |
| Ask a question over CSV and Excel files with SQL | `table_query` | [Combine and clean tables](/workflow/tables#ask-a-question-with-sql) |
| Make a Word file | `word_write` | [Office files](/workflow/office-files) |
| Make a PDF from Markdown | `pdf_write` | [PDF files](/workflow/pdf) |
| Join, split or protect PDF files | `pdf_pages` | [PDF files](/workflow/pdf) |
| Read or fill in a PDF form | `pdf_form_read`, `pdf_form_fill` | [PDF files](/workflow/pdf) |
| Put other texts in a Word, PowerPoint or Excel file, such as a translation | `office_texts` | [Translate texts and files](/workflow/translations#word-powerpoint-and-excel) |
| Make a web page from Markdown | `html_write` | [Markdown and HTML](/workflow/markdown-html) |
| Draw a chart | `chart_write` | [Charts](/workflow/charts) |
| Get the text of a PDF, Word, CSV or other document, or of a web page | `load_document` | [Loader](/workflow/resources/loader) |

## Pictures and sound

| You want to | Component | Read |
| :--- | :--- | :--- |
| Read the size and the data of a picture, or make a smaller copy | `image_read`, `image_write` | [Pictures](/workflow/pictures) |
| Make a picture from a text | `generate_image` | [Image](/workflow/resources/image) |
| Make or read a QR code or a barcode | `qr_write`, `qr_read` | [QR codes](/workflow/qr-codes) |
| Get the text of a picture or a scanned PDF | `ocr_image`, `ocr_pdf` | [OCR](/workflow/resources/ocr) |
| Turn text into sound | `speak_text`, `speak_text_offline` | [Speech](/workflow/resources/speak) |
| Turn sound into text | `transcribe_audio`, `transcribe_audio_offline` | [Recordings, transcripts and subtitles](/workflow/recordings) |
| Copy a text to the clipboard | `clipboard_copy` | [Built-in tools reference](/reference/agent-loop/tools) |

## Databases

| You want to | Component | Read |
| :--- | :--- | :--- |
| Run SQL on a named connection, also changes and transactions | `sql` | [SQL](/workflow/resources/sql) |
| Run one read-only statement on a named connection | `sql_read` | [SQL](/workflow/resources/sql) |
| Look into a SQLite file: its tables, one table, a read-only query | `sql_list_tables`, `sql_describe_table`, `sql_query` | [Tool reference](/reference/agent-loop/tool-reference) |

## Email and calendar

| You want to | Component | Read |
| :--- | :--- | :--- |
| Send an email, read or sort a mailbox | `email_send`, `email_read`, `email_update` | [Email](/workflow/resources/email), [Answer emails](/workflow/answer-emails) |
| Read the emails of a mailbox | `email_read` | [Email](/workflow/resources/email) |
| Read a calendar, find a free time, add an event | `calendar_read`, `calendar_free`, `calendar_write` | [Calendar](/workflow/calendar) |

## GitHub

| You want to | Component | Read |
| :--- | :--- | :--- |
| Read an issue or a pull request with its comments and its diff, or list the new ones | `github_read` | [GitHub issues and pull requests](/workflow/github) |
| Comment, set labels, write notes on lines, close | `github_answer` | [GitHub issues and pull requests](/workflow/github) |

## Chat services

Each service needs its token. See [Connectors](/workflow/resources/connectors) and [Chat bots](/workflow/chat-bots).

| Service | Components |
| :--- | :--- |
| Slack | `slack_post`, `slack_get`, `slack_send_file`, `slack_socket_open` |
| Telegram | `telegram_post`, `telegram_get`, `telegram_send_file`, `telegram_file` |
| Discord | `discord_post`, `discord_get`, `discord_send_file` |
| WhatsApp | `whatsapp_post` |

## Other services

Each component calls the API of the service with a path and a body. See [Connectors](/workflow/resources/connectors).

| Service | Components |
| :--- | :--- |
| GitHub | `github_get`, `github_post`, `github_patch`, `github_put`, `github_delete` |
| Jira | `jira_get`, `jira_post`, `jira_put` |
| Notion | `notion_get`, `notion_post`, `notion_patch` |
| Airtable | `airtable_get`, `airtable_post`, `airtable_patch`, `airtable_delete` |
| Stripe | `stripe_get`, `stripe_post` |
| HuggingFace model search | `hf_search`, `hf_repo_files` |
| Google AI cached content | `google_cache_create`, `google_cache_list`, `google_cache_delete` |

## Search your documents

A search of your documents before the model answers is named RAG. A model with tools can also open the files itself: [Which way to read your own documents](/workflow/resources/rag#which-way-to-read-your-own-documents) compares the two.

| You want to | Component | Read |
| :--- | :--- | :--- |
| Index documents and search them by meaning | `embedding`, `embedding_vectorize`, `embedding_search` | [Embedding](/workflow/resources/embedding) |
| Use a vector database | `vector_store` | [Vector store](/workflow/resources/vector-store) |
| Get the parts that fit a question from a search service that agents share | `retrieve_context` | [RAG](/reference/resources/retrieve-context) |
| Put search results in a better order | `cohere_rerank`, `jina_rerank`, `voyageai_rerank` | [RAG](/workflow/resources/rag) |

## Memory and notes

| You want to | Component | Read |
| :--- | :--- | :--- |
| Keep a fact and find it in a later run | `memory_save`, `memory_search`, `memory_query`, `memory_delete` | [Persistent memory](/workflow/agent-loop/memory) |
| Find notes of the knowledge vault | `knowledge_recall` | [Knowledge](/workflow/agent-loop/knowledge) |

## Other agents and tools

MCP (Model Context Protocol) and A2A (Agent2Agent) are two open standards. With MCP, a model calls the tools of another program. With A2A, an agent calls another agent.

| You want to | Component | Read |
| :--- | :--- | :--- |
| Call a tool of an MCP server | `mcp` | [Function calling reference](/reference/workflow/tools) |
| Call a skill of an A2A agent | `a2a` | [Function calling reference](/reference/workflow/tools) |
| Let a person approve a step | `approval_request`, `approval_list`, `approval_grant`, `approval_revoke` | [Approval tokens](/workflow/agent-loop/approvals) |
| Get one decision from a list of choices, with a confidence | `jev_decide` | [Tool reference](/reference/agent-loop/tool-reference) |
| Read one section of the instructions of the agent loop | `instruct` | [Built-in tools reference](/reference/agent-loop/tools) |

## Read next

- [Resources overview](/workflow/resources) - the parts of a resource and the actions that you use most
- [Connectors](/workflow/resources/connectors) - the services, their tokens and their limits
- [Built-in tools](/workflow/agent-loop/tools) - the same components as tools of a model
