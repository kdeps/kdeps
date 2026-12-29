# Web page summary

Send a web address and get back a summary of three to five sentences.

![A request with the address of a page, and the summary that comes back](./screenshot.png)

## Run

```bash
kdeps install scraper-native
kdeps exec scraper-native --dev
```

## Try it

In another terminal:

```bash
curl -s http://localhost:16402/summarize \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"url": "https://go.dev/doc/"}'
```

The model (about 1.1 GB) downloads on the first request.

## How it works

1. **fetch** -- `component: web_scraper` fetches the URL and extracts its readable text
2. **summarize** -- LLM condenses the scraped content into 3-5 sentences
3. **response** -- returns the URL and summary as a JSON API response

To pick parts of a page with a CSS selector, fetch it with the `http_request`
component and pass the body to `htmlText()`.

## Structure

```
scraper-native/
├── workflow.yaml
└── resources/
    ├── fetch.yaml      # component: web_scraper
    ├── summarize.yaml  # LLM summarization
    └── response.yaml   # API response
```
