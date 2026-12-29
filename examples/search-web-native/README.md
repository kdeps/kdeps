# Answers from the web

Searches DuckDuckGo and answers your question from the results. It needs no search API key.

![A question, and the answer that the model writes from the search results](./screenshot.png)

## Run

```bash
kdeps install search-web-native
kdeps exec search-web-native --dev
```

## Try it

In another terminal:

```bash
curl -s http://localhost:16398/search \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"query": "What is the Go programming language?"}'
```

The model (about 1.1 GB) downloads on the first request.

## How it works

1. **search** -- `component: web_search` queries DuckDuckGo and returns up to 5 results as text (title, description and URL of each)
2. **answer** -- LLM uses the results to answer the question
3. **response** -- returns the AI answer as an API response

`KDEPS_WEB_SEARCH_URL` points the search at another DuckDuckGo-compatible HTML endpoint.
For a search API with a key, call the `exa_search` component instead.
