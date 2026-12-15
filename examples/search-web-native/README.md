# search-web-native

Web search with the **web_search component** (`component: web_search`): DuckDuckGo, no API key needed.

## Usage

```bash
kdeps run examples/search-web-native/workflow.yaml --dev
```

Search and get an AI-powered answer:
```bash
curl -X POST http://localhost:16398/search \
  -H "Content-Type: application/json" \
  -d '{"query": "What is the Go programming language?"}'
```

## How it works

1. **search** -- `component: web_search` queries DuckDuckGo and returns up to 5 results as text (title, description and URL of each)
2. **answer** -- LLM uses the results to answer the question
3. **response** -- returns the AI answer as an API response

`KDEPS_WEB_SEARCH_URL` points the search at another DuckDuckGo-compatible HTML endpoint.
For a search API with a key, call the `exa_search` component instead.
