# retrieve_context component reference

More than one agent can use the same index. One agent holds the documents and answers `POST /v1/query`. The others call it with the `retrieve_context` component.

## The agent with the documents

It has two routes: `/update` reads the documents, and `/v1/query` searches them. A search is then fast, also with many documents.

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
      - path: /update           # call it one time, and after a document changes
        methods: [POST]
      - path: /v1/query
        methods: [POST]
```

```yaml
# resources/load.yaml
actionId: load
validations:
  routes: [/update]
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
validations:
  routes: [/update]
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
validations:
  routes: [/v1/query]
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
  requires: [index, find]
apiResponse:
  response:
    texts: "{{ output('index')?.count }}"      # of /update: how many texts the index has
    results: "{{ map(0..((output('find')?.count ?? 0) - 1), {text: output('find').results[#], score: output('find').scores[#], source: output('find').sources[#]}) }}"
```

</div>

Start it and fill the index:

```bash
kdeps run --dev
curl -X POST localhost:16396/update -H "Authorization: Bearer $(kdeps config --token)"   # in a second terminal
```

The index is a file on the disk, so it stays after a restart. To fill it again each night, use a [schedule](/workflow/watch).

## The other agents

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

## A service that is not kdeps

This works too. It gets `{"query": "...", "top_k": 3}` and answers `{"results": [{"text": "...", "score": 0.9, "source": "docs/shop.md"}]}`, best first.

## See also

- [RAG](/workflow/resources/rag) - which way to read your own documents
- [Embedding component](/workflow/resources/embedding) - the index of the first agent
