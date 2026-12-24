# Search resources reference

This page lists every field and option. The [overview](/workflow/resources/search) shows what it does and a first example.


These components search: `web_search` and `exa_search` find pages on the web, `search_local` walks files on disk, and `embedding` ranks text by keyword in a local SQLite store. Each has its own reference page.

| Resource | Does | Reference |
| :--- | :--- | :--- |
| `component: web_search` | Query the web via DuckDuckGo, return titles, URLs, and snippets - a kdeps component, YAML only. | [web_search](#web_search) |
| `component: exa_search` | Query the web via the Exa API, with the passages that match. Needs a key. | [exa_search](#exa_search) |
| `component: search_local` | Walk a directory by filename glob and content keyword. Optional TF-IDF index for ranked results - a kdeps component, YAML only. | [search_local](/workflow/resources/search-local) |

## web_search

```yaml
# resources/find.yaml
actionId: find
name: Find Pages
component:
  name: web_search
  with:
    query: "kdeps workflow engine"   # required
    limit: 5                         # default 5
    format: json                     # a list; default text
```

```yaml
# resources/respond.yaml
actionId: respond
flow:
  requires: [find]
apiResponse:
  response:
    results: "{{ output('find') }}"
```

With `format: json`, the output is a list, and each result has `title`, `description` and `url`: `get('find')[0].url`. Feed a URL into `web_scraper` for the full page.

With `format: text` (the default), the output is a text for a model, three lines for each result:

```text
Title: Tutorial: Getting started with generics - The Go Programming Language
Description: Learn how to use generics in Go to declare and call functions ...
URL: https://go.dev/doc/tutorial/generics
```

The search is the `web_search` tool, a `python:` block in `tools/web_search.yaml` that reads DuckDuckGo's lite HTML page (`lite.duckduckgo.com`). Set `KDEPS_WEB_SEARCH_URL` to point it at another endpoint that serves the same page.

In a chat loop the same tool is `web_search`. The loop caps `web_search` and `web_scraper` calls per request with the `web-call-budget` event.

When DuckDuckGo takes the caller for a bot, it answers with a puzzle in place of results. The step then fails with `web_search: DuckDuckGo blocked this search`. This happens more often on servers in a data center. Try again later, or use `exa_search`. A search that finds nothing is not an error: the output is an empty list, or `No results for: ...`.

## exa_search

`exa_search` searches with the [Exa](https://exa.ai) API, and needs `EXA_API_KEY`. It has the inputs of `web_search`. Each result also has the passages of the page that match the query (`highlights` in the list).

```yaml
# resources/find.yaml
actionId: find
name: Find Pages
component:
  name: exa_search
  with:
    query: "kdeps workflow engine"   # required
    format: json
```

## See also

- [Web scraper](/workflow/resources/web-scraper) - read the text of a URL the search returned
- [Embedding component](/workflow/resources/embedding) - SQLite keyword store for on-prem RAG
- [LLM resource](/workflow/resources/llm) - use search results as context for chat resources
- [Resources overview](/workflow/resources) - all resource types
