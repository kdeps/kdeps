# embedding component reference

This page lists every field and option. The [overview](/workflow/resources/embedding) shows what it does and a first example.


The `embedding` component runs one embedding operation and returns a structured result. It uses a SQLite keyword store for `index`, `search`, `upsert`, `replace`, and `delete`. It uses an embedding backend for `vectorize` and `embed_query`, and Cohere for `rerank`.

It comes from the `components` asset set. Call it with a `component:` resource. You do not install it. It calls the `embedding` tool of the kdeps API. This tool runs the native executor. kdeps rejects a workflow that uses `embedding:` directly, as primary or in a `before:`/`after:` step.

It runs as a workflow step.

```d2
direction: right
call: "component: embedding" {shape: oval}
api: "POST /tools/embedding/call"
sqlite: "SQLite keyword store\nindex, search, upsert, replace, delete"
backend: "embedding backend\nvectorize, embed_query"
cohere: "Cohere\nrerank"
out: "result map" {shape: oval}
call -> api
api -> sqlite: "operation index/search/upsert/replace/delete"
api -> backend: "operation vectorize/embed_query"
api -> cohere: "operation rerank"
sqlite -> out
backend -> out
cohere -> out
```

## Configuration

<div v-pre>

```yaml
# resources/store.yaml
actionId: store
name: Store Document
component:
  name: embedding                   # from the components asset set; a components/embedding/ of your own wins
  with:
    operation: index                # required: index | search | upsert | replace | delete | vectorize | embed_query | rerank
    text: "{{ get('text') }}"       # text to index, search for, upsert or delete
    collection: docs                # optional namespace (default: "default")
    dbPath: /data/store.db          # optional SQLite path; default from the kdeps embedding defaults
    limit: 5                        # optional max search results
```

</div>

| Input | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `operation` | string | yes | - | `index`, `search`, `upsert`, `replace`, `delete`, `vectorize`, `embed_query`, or `rerank` |
| `text` | string | see below | - | Text to index, search for, upsert, or delete. Required for `search`, and for `index` and `upsert` without `documents`; empty deletes the whole collection on `delete` |
| `documents` | array | yes for `replace` | - | Many texts in one call, for `index`, `upsert` and `replace`: the `documents` of `load_document`, each with `content` and `metadata.source`, or a list of texts |
| `keep` | array | no | - | For `replace`: sources whose texts stay as they are |
| `source` | string | no | - | File or URL the text came from, for `index` and `upsert` (a loaded Document's `metadata.source`). `search` returns it in `sources` |
| `collection` | string | no | `"default"` | Namespace inside the SQLite database |
| `dbPath` | string | no | kdeps embedding default | SQLite database file path |
| `limit` | number | no | kdeps embedding default | Max results for `search` |
| `inputs` | array | yes for `vectorize`, `embed_query` | - | Texts to embed |
| `model` | string | no | backend default | Embedding model, e.g. `text-embedding-3-small` |
| `backend` | string | no | kdeps LLM backend | `openai`, `ollama`, or `google` |
| `baseURL` | string | no | - | Custom base URL for an OpenAI-compatible backend |
| `rerankQuery` | string | yes for `rerank` | - | Query the candidate documents are ranked against |
| `rerankDocuments` | array | yes for `rerank` | - | Candidate documents to rerank |
| `rerankTopN` | number | no | `0` (all) | Number of top reranked results |

## Operations

| Operation | Backing | Description |
|-----------|---------|-------------|
| `index` | SQLite | Insert text (ignored if duplicate) |
| `upsert` | SQLite | Insert or replace text |
| `replace` | SQLite | Make the collection hold the `documents` of this call and no other: adds the new texts, removes the ones that are gone. All of it, or nothing. With no documents it fails, and the collection stays as it is |
| `search` | SQLite | Texts holding a query word, matched by stem with the local search tokenizer (`search.yaml`), closest word overlap first |
| `delete` | SQLite | Delete by text, or the whole collection when `text` is empty. A `text` that reads a request field which the caller did not send is empty: put a `validations.required` rule on the step, or the call deletes each text |
| `vectorize` | embedding backend | Convert `inputs` into vectors |
| `embed_query` | embedding backend | Convert `text` into a query vector |
| `rerank` | Cohere | Rank `rerankDocuments` against `rerankQuery` |

## Output

```json
{
  "operation": "search",
  "collection": "docs",
  "query": "compiled language",
  "results": ["Go is a statically typed, compiled programming language."],
  "scores": [0.82],
  "sources": ["docs/languages.md"],
  "places": ["Languages > Go"],
  "count": 1,
  "json": "{\"collection\":\"docs\",...}"
}
```

Read fields with `get('store').results`, `get('store').count`, and so on.

| Key | Type | Description |
|-----|------|-------------|
| `operation` | string | The operation that was performed |
| `collection` | string | The collection used |
| `success` | bool | `true` on success |
| `results` | []string | Matching texts, best first (search only) |
| `sources` | []string | The file or URL each text came from; `sources[i]` belongs to `results[i]`, `""` when none was given (search only) |
| `places` | []string | Where in the file each text is: its headings, page, sheet and row, or `""` (search only). The search also finds words of these headings |
| `scores` | []number | How well each text matches, 0 to 1; `scores[i]` belongs to `results[i]` (search only) |
| `count` | integer | Number of results (search), or of texts (a call with `documents`; for `replace`, all the texts of the collection) |
| `added`, `removed` | integer | Texts that a `replace` added and removed |
| `affected` | integer | Rows deleted (delete only) |
| `json` | string | Full result as a JSON string |

A failed operation does not return this map: the call fails and `onError:` on the resource decides what happens next.

## Examples

### Build a RAG pipeline

<div v-pre>

```yaml
# resources/fetch.yaml
# Step 1: Read the page
actionId: fetch
component:
  name: load_document
  with:
    source: "{{ get('url') }}"   # a page on the web, or a file
    sections: true               # a document for each heading

---
# resources/store-doc.yaml
# Step 2: Index it
actionId: storeDoc
flow:
  requires: [fetch]
component:
  name: embedding
  with:
    operation: upsert
    documents: "{{ fromJSON(get('fetch')).documents }}"
    collection: knowledge
    dbPath: /data/store.db

---
# resources/find-docs.yaml
# Step 3: Search on user query
actionId: findDocs
flow:
  requires: [storeDoc]
component:
  name: embedding
  with:
    operation: search
    text: "{{ get('query') }}"
    collection: knowledge
    dbPath: /data/store.db
    limit: 5

---
# resources/answer.yaml
# Step 4: Answer with context
actionId: answer
flow:
  requires: [findDocs]
chat:
  model:
    name: llama3.2
  context:
    prompt: |
      Context: {{ get('findDocs').results }}
      Question: {{ get('query') }}
apiResponse:
  response: "{{ output('answer') }}"
```

</div>

### Vector embeddings

<div v-pre>

```yaml
# resources/embed.yaml
actionId: embed
component:
  name: embedding
  with:
    operation: vectorize
    inputs: ["{{ get('text') }}"]    # texts to embed
    model: text-embedding-3-small
    backend: openai                  # OPENAI_API_KEY or ~/.kdeps/config.yaml
```

</div>

## Collections

Use `collection` to namespace documents - useful for multi-tenant or multi-topic stores:

<div v-pre>

```yaml
# Index into separate collections
component:
  name: embedding
  with:
    operation: index
    text: "..."
    collection: contracts

# Search only within one collection
component:
  name: embedding
  with:
    operation: search
    text: termination clause
    collection: contracts
```

</div>

---

> **Note**: `index`, `search`, `upsert`, `replace`, and `delete` use keyword matching by stem, not vector similarity. A text matches when it holds any word of the query. Rare words count most: a word most texts hold ("how", "do") counts for little, so a question such as "How long do refunds take?" finds the text about refunds. A word no text holds finds nothing. Case and accents do not count, and texts and questions can be in any language, also one without spaces between words, such as Japanese. Use `vectorize` and `embed_query` with a backend for vector embeddings.

## See also

- [Search resource](/workflow/resources/search) - search local files and the web
- [LLM resource](/workflow/resources/llm) - use search results as context
