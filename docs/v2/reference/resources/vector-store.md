# Vector store component reference

This page lists every input, database and result. The [overview](/workflow/resources/vector-store) shows what the component does and a first example.

The component calls the `vector_store` tool of the kdeps API. The tool makes the vectors with `embedModel` on `embedBackend`, and then adds to the collection or searches it.

## Inputs

| Input | Description |
|---|---|
| `operation` | `add_documents` or `similarity_search` (required) |
| `collection` | Collection / index / table name (required) |
| `provider` | Backend (see below); `qdrant` when omitted |
| `url` | Endpoint or DSN for the store |
| `apiKey` | Auth token. For `mongodb`/`mongo`: the database name (default `"kdeps"`). For `opensearch`/`elasticsearch`: `"user:pass"` |
| `documents` | `add_documents`: list of `{ content, metadata }` documents to add |
| `query` | `similarity_search`: natural language search query |
| `topK` | `similarity_search`: number of results; default 5 |
| `embedModel` | Model used to vectorize documents and queries, e.g. `text-embedding-3-small` (required, unless `bedrock` or `system`). Use the same model to add and to search |
| `embedBackend` | Embedding provider: `openai`, `ollama`, `google`, `cohere`, `huggingface`, `jina`, `voyageai`, `bedrock`, or `system` (follow `KDEPS_DEFAULT_BACKEND` / the machine config). Only `ollama` needs no key |
| `embedBaseURL` | Custom base URL for an OpenAI-compatible embedding backend |

The component has no operation to delete a document, to change a document, or to filter a search by metadata. Use the tools of the database for those.

## Supported providers

| `provider` | Connection via `url` | What kdeps makes when it is not there |
|---|---|---|
| `qdrant` (default) | `http://localhost:6333` | The collection, with the vector size of the embedding model and cosine distance |
| `chroma` | `http://localhost:8000` (default if `url` is empty). `apiKey` is not sent, so a Chroma server that asks for a key is not supported | The collection |
| `opensearch` / `elasticsearch` | `http://localhost:9200`. `apiKey` is `"user:pass"` | The index, with a vector field of the size of the embedding model |
| `weaviate` | `http://localhost:8080`. kdeps writes the first letter of `collection` as a capital letter, as Weaviate does | The class. Weaviate makes it from the first documents |
| `pgvector` / `postgres` / `postgresql` | PostgreSQL DSN, e.g. `postgres://user:pass@localhost/db`. The server must have the pgvector extension | The extension in the database and two tables, `langchain_pg_collection` and `langchain_pg_embedding`. `collection` is a row in the first table |
| `mariadb` | MySQL DSN, e.g. `user:pass@tcp(localhost:3306)/dbname`. MariaDB 11.7 or newer | Two tables, `<collection>` and `<collection>_collections` |
| `dolt` | MySQL DSN, e.g. `user:pass@tcp(localhost:3306)/dbname` | Two tables, `<collection>` and `<collection>_collections` |
| `redis` | Redis URI (default `redis://localhost:6379`). The server must have the search module (Redis Stack) | The index. `collection` is its name |
| `mongodb` / `mongo` | MongoDB URI, e.g. `mongodb://localhost:27017`. `apiKey` is the database name (default `kdeps`) | Nothing. See [MongoDB](#mongodb) |
| `pinecone` | `https://<index-host>.svc.<env>.pinecone.io` | Not run |
| `azureaisearch` | `https://<service>.search.windows.net`, or `AZURE_AI_SEARCH_ENDPOINT` env var | Not run |
| `alloydb` / `cloudsql` | PostgreSQL DSN. kdeps uses the same code as for `pgvector` | Not run |
| `bedrock` | AWS Bedrock Knowledge Base - `collection` is the knowledge base ID; no `url` or `embedModel` needed, embedding happens server-side. Uses the standard AWS SDK credential chain (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_REGION`) | Not run |

The vector size comes from the embedding model. A collection, index or table that kdeps made for one model does not accept the vectors of a model with a different size. Use a new `collection` name when you change the model.

Each store connects when the resource runs. An unreachable `url` stops the step with a `vectorstore` error.

## MongoDB

A search needs MongoDB Atlas, or the `mongodb/mongodb-atlas-local` container. A plain MongoDB server stores the documents, and then a search fails with `SearchNotEnabled`.

kdeps does not make the search index. Make one with the name `vector_index` on the field `plot_embedding`, with the vector size of your embedding model (384 for `all-minilm`):

```js
db.getSiblingDB("kdeps").createCollection("docs")
db.getSiblingDB("kdeps").docs.createSearchIndex("vector_index", "vectorSearch", {
  fields: [{ type: "vector", path: "plot_embedding", numDimensions: 384, similarity: "cosine" }]
})
```

The index reads new documents some seconds after they are added. A search in the same run as `add_documents` can return no results.

## What was run

On 2027-01-01 each provider that runs in a container without an account was run on a Linux computer: `add_documents` with three documents, then `similarity_search`, with the local model `all-minilm` from Ollama.

| Provider | Server | Result |
|---|---|---|
| `qdrant` | `qdrant/qdrant` | Passed, with and without a collection made before |
| `chroma` | `chromadb/chroma` 0.5.23, 0.6.3 and the newest (1.x) | Passed |
| `opensearch` | OpenSearch 2 | Passed |
| `elasticsearch` | Elasticsearch 8.17 | Passed |
| `weaviate` | Weaviate 1.28 | Passed. A search returns the metadata that is plain text, numbers or true and false |
| `pgvector` | `pgvector/pgvector:pg17` | Passed |
| `mariadb` | MariaDB 11.8 | Passed |
| `redis` | `redis/redis-stack-server` | Passed. Each result has the Redis key of the document as `metadata.id` |
| `mongodb` | `mongodb/mongodb-atlas-local` | Passed, with the index above |
| `mongodb` | MongoDB 8 | `add_documents` passed. `similarity_search` failed, as written above |
| `mysql` | MySQL 9 | Failed. MySQL has a different vector index from MariaDB. Use MariaDB |
| `dolt` | `dolthub/dolt-sql-server` | Passed |

Not run, because each needs an account with a cloud provider: `pinecone`, `azureaisearch`, `bedrock`, `alloydb` and `cloudsql`. The embedding backends other than `ollama` were not run, because each needs a key.

## Output

**`add_documents`:**
```json
{ "added": 1, "ids": ["d2f1c0de-..."] }
```

**`similarity_search`:**
```json
{
  "count": 1,
  "results": [
    { "content": "kdeps is a YAML-based AI agent framework.", "metadata": { "source": "readme" } }
  ],
  "json": "[{\"content\":\"kdeps is a YAML-based AI agent framework.\",\"metadata\":{\"source\":\"readme\"}}]"
}
```

## See also

- [Vector store](/workflow/resources/vector-store) - the overview
- [Embedding component reference](/reference/resources/embedding) - the local keyword store
- [RAG](/workflow/resources/rag) - which one to use
