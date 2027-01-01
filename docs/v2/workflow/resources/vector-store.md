---
searchWords: vector database duplicate duplicates documents added twice qdrant api key
---

# Vector store

The `vector_store` component adds documents to a vector database, such as Qdrant, Chroma or pgvector, and finds the ones with a similar meaning. For a search with no database and no embedding model, use the [embedding component](/workflow/resources/embedding).

Most of this page needs a kdeps release after 3.48.0. In 3.48.0 and older, `embedBackend: ollama` fails, each other backend uses its default model in place of `embedModel`, and only Qdrant (with a collection that you made), Weaviate and Redis work.

## Basic usage

```yaml
# resources/index.yaml
actionId: index
name: Index Documents
validations:
  skip:
    - get('reindex', 'param') != true   # runs only for a request with "reindex": true
component:
  name: vector_store
  with:
    provider: qdrant              # the database; qdrant is the default
    url: http://localhost:6333    # its address
    collection: docs              # collection/index/table name in the store
    operation: add_documents      # add the documents below
    embedModel: text-embedding-3-small   # vectors are generated with this model
    embedBackend: openai          # which provider serves embedModel
    documents:
      - content: "kdeps is a YAML-based AI agent framework."
        metadata: { source: readme }
```

```yaml
# resources/search.yaml
actionId: search
name: Semantic Search
flow:
  requires: [index]
component:
  name: vector_store
  with:
    provider: qdrant
    url: http://localhost:6333
    collection: docs
    operation: similarity_search  # query the collection
    query: "{{ get('q') }}"       # natural language query
    topK: 5                       # how many matches to return; default 5
    embedModel: text-embedding-3-small
    embedBackend: openai
```

Send `"reindex": true` with the first request only. Each run of `add_documents` adds the documents again, with new ids, and a search then returns the same text two times. To correct that, fill a new `collection` one time.

If your Qdrant server needs a key, add <code v-pre>apiKey: "{{ secret('qdrant_api_key') }}"</code> to both steps.

The component returns the tool's JSON body as text. Read fields with `fromJSON`:

```yaml
# resources/respond.yaml
actionId: respond
name: Respond
flow:
  requires: [search]
apiResponse:
  success: true
  response:
    count: "{{ fromJSON(get('search')).count }}"
    results: "{{ fromJSON(get('search')).results }}"
```

## A local embedding model

With `embedBackend: ollama`, a local [Ollama](https://ollama.com) makes the vectors. No key is necessary and no text leaves the computer.

```bash
ollama pull all-minilm
```

```yaml
    embedModel: all-minilm
    embedBackend: ollama    # http://localhost:11434; set embedBaseURL for another address
```

## Choose a database

Set `provider` and `url`:

| Database | `provider` | `url` |
|---|---|---|
| Qdrant | `qdrant` (default) | `http://localhost:6333` |
| Chroma | `chroma` | `http://localhost:8000` |
| PostgreSQL with pgvector | `pgvector` | `postgres://user:pass@localhost/db` |
| MariaDB 11.7 or newer | `mariadb` | `user:pass@tcp(localhost:3306)/dbname` |
| Redis Stack | `redis` | `redis://localhost:6379` |

[All databases](/reference/resources/vector-store#supported-providers) also has Elasticsearch, OpenSearch, Weaviate, Dolt, MongoDB Atlas, Pinecone, Azure and Bedrock. MySQL does not work.

- kdeps makes the collection, with the vector size of the embedding model. When you change `embedModel`, use a new `collection` name.
- Use the same `embedModel` to add and to search.
- The component cannot delete a document, change one, or filter a search by metadata. Use the tools of the database for those.

## Feeding from the loader component

`load_document` returns documents with `content` and `metadata` fields that map directly onto the `documents` input:

```yaml
# resources/index.yaml
actionId: index
name: Index
flow:
  requires: [load]
component:
  name: vector_store
  with:
    provider: qdrant
    url: http://localhost:6333
    collection: docs
    operation: add_documents
    embedModel: text-embedding-3-small
    embedBackend: openai
    documents: "{{ fromJSON(get('load')).documents }}"  # load_document's Document list
```

See the [Loader component](/reference/resources/loader#rag-pipeline-example) for the full load-then-index pipeline.

## See also

- [Vector store reference](/reference/resources/vector-store) - every input, database and result
- [Loader component](/workflow/resources/loader) - load files into documents before you index them
- [Embedding component](/workflow/resources/embedding) - local SQLite-backed alternative, no external service required
- [Resources overview](/workflow/resources) - all resource types
