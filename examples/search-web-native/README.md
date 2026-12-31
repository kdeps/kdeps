# Answers from the web

Ask a question in your browser. The agent searches DuckDuckGo and answers from the results. It needs no search API key.

![The page: a question, and the answer that the model writes from the search results](./screenshot.png)

## You need

- A connection to the internet. It needs no account and no key.
- 1.1 GB of disk space for the model, which downloads on the first question.

## Run

```bash
kdeps install search-web-native
kdeps exec search-web-native --dev
```

Then open http://localhost:16398. The first answer waits for the download of the model.

## Use it from a program

```bash
curl -s http://localhost:16398/search \
  -H "Content-Type: application/json" \
  -d '{"query": "What is the Go programming language?"}'
```

```json
{
  "success": true,
  "data": {"answer": "Go is an open source programming language that Google supports..."}
}
```

DuckDuckGo sometimes takes a program for a bot and gives no results. The reply then has `"success": false` and the message `DuckDuckGo blocked this search`: try again in some minutes.

The page cannot hold a token, so `/search` has `public: true` in `workflow.yaml`: anyone who can reach the port can use it. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`.

## Test

This needs no model and no internet. In a clone of this repository:

```bash
kdeps test examples/search-web-native
```

## How it works

1. **search** -- `component: web_search` queries DuckDuckGo and returns up to 5 results as text (title, description and URL of each)
2. **answer** -- LLM uses the results to answer the question
3. **response** -- returns the AI answer as an API response

`KDEPS_WEB_SEARCH_URL` points the search at another DuckDuckGo-compatible HTML endpoint.
For a search API with a key, call the `exa_search` component instead.
