# Document search

Add your texts to a small database in your browser, then search them by keyword. It needs no model and no other service: the built-in `embedding` component keeps the texts in SQLite. It finds the words that you type, not their meaning.

![The page: three texts go in, and a search for "compiled language" finds the right one](./screenshot.png)

## Run

```bash
kdeps install embedding-rag
kdeps run embedding-rag --dev
```

Then open http://localhost:16403. The texts stay in the file `kdeps-embedding.db`, in the folder where you started kdeps.

## Use it from a program

```bash
curl -s http://localhost:16403/index \
  -H "Content-Type: application/json" \
  -d '{"text": "Go is a compiled language made at Google."}'

curl -s http://localhost:16403/index \
  -H "Content-Type: application/json" \
  -d '{"text": "Bread needs flour, water, salt and yeast."}'

curl -s http://localhost:16403/search \
  -H "Content-Type: application/json" \
  -d '{"query": "compiled language"}'
```

The page cannot hold a token, so `/index` and `/search` have `public: true` in `workflow.yaml`: anyone who can reach the port can use it. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`.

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
├── public/index.html # the page
└── resources/
    ├── index.yaml    # component: embedding, operation: upsert
    ├── search.yaml   # component: embedding, operation: search
    └── response.yaml # API response
```
