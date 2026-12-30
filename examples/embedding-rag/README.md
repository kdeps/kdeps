# Document search

Add your texts to a small database, then search them by keyword. It needs no model and no other service: the built-in `embedding` component keeps the texts in SQLite.

![Two texts go in, and a search for "compiled language" finds the right one](./screenshot.png)

## Run

```bash
kdeps install embedding-rag
kdeps exec embedding-rag --dev
```

## Try it

In another terminal:

```bash
curl -s http://localhost:16403/index \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"text": "Go is a compiled language made at Google."}'

curl -s http://localhost:16403/index \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"text": "Bread needs flour, water, salt and yeast."}'

curl -s http://localhost:16403/search \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"query": "compiled language"}'
```

## How it works

1. **index** -- calls the `embedding` component with `operation: upsert`; the component stores the text in a SQLite keyword index
2. **search** -- calls the `embedding` component with `operation: search`; the component retrieves the top-5 matching documents
3. **response** -- returns the results and match count

## Operations

| `operation` | Description |
|-------------|-------------|
| `index` | Add document to index |
| `upsert` | Add or update document |
| `search` | Keyword search, returns ranked results |
| `delete` | Remove document by text |

## Structure

```
embedding-rag/
├── workflow.yaml
└── resources/
    ├── index.yaml    # component: embedding, operation: upsert
    ├── search.yaml   # component: embedding, operation: search
    └── response.yaml # API response
```
