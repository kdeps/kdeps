# scraper-native

Web scraping + AI summarization with the **web_scraper component** (`component: web_scraper`): it fetches the page and keeps its title, description, headings, paragraphs and links as text.

## Usage

```bash
kdeps run examples/scraper-native/workflow.yaml --dev
```

Scrape and summarize a URL:
```bash
curl -X POST http://localhost:16402/summarize \
  -H "Content-Type: application/json" \
  -d '{"url": "https://go.dev/doc/"}'
```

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
