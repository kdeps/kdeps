# Answers from the web

Ask a question in your browser. The agent searches DuckDuckGo and answers from the results. It needs no search API key.

![The page: a question, and the answer that the model writes from the search results](./screenshot.png)

## You need

- A connection to the internet. It needs no account and no key.
- [Python 3](https://kdeps.com/workflow/programs#python), for the search.
- 1.1 GB of disk space for the model, and a computer with 4 GB of memory. The model downloads at the first start.

Without a graphics card, an answer takes 3 to 5 seconds.

## Run

```bash
kdeps install search-web-native
kdeps run search-web-native --dev
```

When kdeps prints `Server ready!`, open http://localhost:16398. An answer takes some seconds.

## Change it

Make a copy, and change the files there:

```bash
cp -r ~/.kdeps/agents/search-web-native my-search
cd my-search
kdeps run --dev
```

- **The length, the tone or the language:** add a line above `Search results:` in `resources/answer.yaml`, such as `Answer in two sentences.` For an answer in another language, add `Answer in Dutch.` and change the model.
- **Another model:** run `kdeps model ministral3` in the folder. It is better in other languages than English. Without a graphics card, an answer takes 15 to 60 seconds.

To go back after a change, or for another port, see https://kdeps.com/registry/ready-made#change-an-example.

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
