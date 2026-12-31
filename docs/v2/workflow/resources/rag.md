# RAG resources

RAG (retrieval-augmented generation) lets a model answer from your own documents: a step searches the documents first, and the model gets only the parts that fit the question.

Three resources build this. Each has its own reference page.

```text
load_document (load + chunk)  ->  embedding or vector_store component (index)  ->  embedding or vector_store component (search)  ->  chat (answer with context)
```

| Resource | Role | Reference |
| :--- | :--- | :--- |
| `component: load_document` | Read files, a directory or a web page into text chunks | [Loader](/workflow/resources/loader) |
| `component: embedding` | Local SQLite keyword store - index and search, no API key | [Embedding](/workflow/resources/embedding) |
| `component: vector_store` | External vector database - Qdrant, Chroma, pgvector, ... | [Vector store](/workflow/resources/vector-store) |

To fill the index from a website, use [`site_read`](/workflow/websites#answer-from-a-website).

For a full agent that answers from a folder and shows its sources, see [Answer from your own documents](/workflow/answer-from-documents).

## Which way to read your own documents

There are two ways. With RAG, you index the documents one time, and each question searches the index. With the [agent loop](/workflow/agent-loop/), the model opens the files itself with [tools](/workflow/agent-loop/tools) such as `read_file`, `search_local` and `load_document`.

| | Agent loop tools | RAG |
| :--- | :--- | :--- |
| Setup | None: name the folder in the question | A step that indexes the documents first |
| Documents | A few files, or files that change often | Many files, or long files |
| What the model reads | The full files that it opens | Only the parts that fit the question |
| Model | One that calls tools, such as `ministral3` | Any model, also a small one |
| Model calls for one answer | Several | One |

- Start with the agent loop tools when you have a small folder and want an answer today.
- Change to RAG when the files do not fit in the context of the model, when answers become slow, or when many people ask questions.
- With RAG, add a document to the index again after it changes.

## embedding or vector store

| | `component: embedding` | `component: vector_store` |
| :--- | :--- | :--- |
| Storage | Local SQLite file | External vector DB service |
| Matching | Keyword by stem, rare words count most | Vector similarity |
| Setup | None | Run and configure the DB |
| API key | Not needed | Needed for the embedding model |
| Best for | On-prem, small corpora | Production scale, semantic ranking |

## See also

- [Document search tutorial](/examples/rag-search) - `component: embedding` upsert and search
- [Search resources](/workflow/resources/search) - keyword file and web search
- [LLM resource](/workflow/resources/llm) - answer with the retrieved context
- [Resources overview](/workflow/resources) - all resource types
