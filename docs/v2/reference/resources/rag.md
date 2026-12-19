# RAG resources reference

This page lists every field and option. The [overview](/workflow/resources/rag) shows what it does and a first example.


Three resources that build a retrieval-augmented generation (RAG) pipeline.
Each has its own reference page.

```text
load_document (load + chunk)  ->  embedding or vector_store component (index)  ->  embedding or vector_store component (search)  ->  chat (answer with context)
```

| Resource | Role | Reference |
| :--- | :--- | :--- |
| `component: load_document` | Read files, URLs, or a directory into text chunks | [Loader](/workflow/resources/loader) |
| `component: embedding` | Local SQLite keyword store - index and search, no API key | [Embedding](/workflow/resources/embedding) |
| `component: vector_store` | External vector database - Qdrant, Chroma, pgvector, ... | [Vector store](/workflow/resources/vector-store) |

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
