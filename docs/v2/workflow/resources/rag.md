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
| Documents | A few short files, or files that change often | Many files, or long files |
| What the model reads | The full files that it opens | Only the parts that fit the question |
| Model | One that calls tools well, such as `qwen3.5:4b` (3.9 GB) | A small one, such as `llama3.2` (1.1 GB) |
| Model calls for one answer | Several | One |
| Wait for one answer, with no graphics card | Minutes | Seconds |

- Start with RAG when the agent answers questions for other people, or when the computer has no graphics card.
- Use the agent loop tools when you want an answer from a small folder today and can wait, or when the model must also do something with the files, such as write a note.
- With RAG, add a document to the index again after it changes.

### What a test showed

We asked the same 12 questions of a handbook of 11 files (7,900 words, three of the files long) in both ways, with the local models on a computer with 4 processor cores and no graphics card.

| Way | Model | Right answers | Time for one answer |
| :--- | :--- | :--- | :--- |
| RAG | `qwen3.5:4b` | 12 of 12 | 7 to 21 seconds |
| RAG | `llama3.2:3b` | 11 of 12 | 2 to 6 seconds |
| RAG | `llama3.2` | 11 of 12 | 2 to 5 seconds |
| Agent loop tools | `qwen3.5:4b` | 14 of 16 | 1 to 5 minutes |

- The keyword search of the `embedding` component found the right part for each of the 12 questions. The index of 80 parts was ready in 14 seconds.
- The agent loop run had 8 short files only (540 words), and 8 questions two times. The 7 questions that the files answer were right each time. For the one question that the files do not answer, the model looked for 10 to 13 minutes and then did not say that the answer is not there. The [notes helper tutorial](/tutorials/notes-helper) measured 1 to 6 minutes for one answer with the same model.
- The prompt matters for a small model. With the rule "if the parts do not have the answer, say that the handbook does not have it", `llama3.2` and `ministral3` said that for about half of the questions that the parts did answer. `llama3.2:3b` and `qwen3.5:4b` followed the rule correctly. For `llama3.2`, leave that rule out: it then says by itself that the parts do not name the answer.
- A cloud model or a computer with a graphics card makes both ways faster. The agent loop then needs several model calls where RAG needs one.

## embedding or vector store

| | `component: embedding` | `component: vector_store` |
| :--- | :--- | :--- |
| Storage | Local SQLite file | External vector DB service |
| Matching | Keyword by stem, rare words count most | Vector similarity |
| Setup | None | Run and configure the DB |
| API key | Not needed | Needed for the embedding model |
| Best for | On-prem, small corpora | Production scale, semantic ranking |

## Share one search between agents

More than one agent can use the same index. One agent holds the documents and answers `POST /v1/query`. The others call it with the `retrieve_context` component.

The agent with the documents:

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: handbook-search
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16396
    routes:
      - path: /v1/query
        methods: [POST]
```

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    source: docs/
    sections: true
```

```yaml
# resources/index.yaml
actionId: index
flow:
  requires: [load]
component:
  name: embedding
  with:
    operation: replace
    collection: handbook
    documents: "{{ get('load') }}"
```

```yaml
# resources/find.yaml
actionId: find
flow:
  requires: [index]
validations:
  required: [query]
component:
  name: embedding
  with:
    operation: search
    collection: handbook
    text: "{{ get('query') }}"
    limit: "{{ get('top_k') }}"
```

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [find]
apiResponse:
  response:
    results: "{{ map(0..(get('find').count - 1), {text: get('find').results[#], score: get('find').scores[#], source: get('find').sources[#]}) }}"
```

</div>

In each other agent, set the address, and the token that `kdeps config --token` prints on the computer of the first one:

```bash
# .env
KDEPS_RAG_BASE_URL=http://localhost:16396
KDEPS_RAG_API_KEY=the token
```

```yaml
# resources/context.yaml
actionId: context
component:
  name: retrieve_context
  with:
    query: Can I send an order back?
    top_k: 3                        # 5 without it, and up to 32
```

`get('context')` is a text for the prompt of a `chat` step:

```text
[1] score=1.000 source=docs/shop.md
# Returns

You can send an order back within 30 days.
```

A service that is not kdeps works too. It gets `{"query": "...", "top_k": 3}` and answers `{"results": [{"text": "...", "score": 0.9, "source": "docs/shop.md"}]}`, best first.

## See also

- [Document search tutorial](/examples/rag-search) - `component: embedding` upsert and search
- [Search resources](/workflow/resources/search) - keyword file and web search
- [LLM resource](/workflow/resources/llm) - answer with the retrieved context
- [Resources overview](/workflow/resources) - all resource types
