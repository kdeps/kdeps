# Web page summary

Give a web address in your browser and get back a summary of three to five sentences.

![The page: the address of a web page, and its summary](./screenshot.png)

## You need

- [Python 3](https://kdeps.com/workflow/programs#python), to read the page.
- 1.1 GB of disk space for the model, and a computer with 4 GB of memory. The model downloads at the first start.

## Run

```bash
kdeps install scraper-native
kdeps run scraper-native --dev
```

When kdeps prints `Server ready!`, open http://localhost:16402.

The model reads the first 2000 words of a page. Without a graphics card, a long page takes about half a minute. A page that needs a login does not work.

## Change it

Make a copy, and change the files there:

```bash
cp -r ~/.kdeps/agents/scraper-native my-summary
cd my-summary
kdeps run --dev
```

- **The length, the tone or the language:** change the line `Summarize the following web page content in 3-5 sentences.` in `resources/summarize.yaml`, for example to `Summarize the following web page content in Dutch, in one sentence.`
- **Another model:** run `kdeps model ministral3` in the folder. It is better in other languages than English. Without a graphics card, a long page takes 1 to 5 minutes.

To go back after a change, or for another port, see https://kdeps.com/registry/ready-made#change-an-example.

## Use it from a program

```bash
curl -s http://localhost:16402/summarize \
  -H "Content-Type: application/json" \
  -d '{"url": "https://go.dev/doc/"}'
```

The page cannot hold a token, so `/summarize` has `public: true` in `workflow.yaml`: anyone who can reach the port can use it. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`. Do not open the port to others: a visitor could read pages that only your computer can reach.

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
├── public/index.html   # the page
└── resources/
    ├── fetch.yaml      # component: web_scraper
    ├── summarize.yaml  # LLM summarization
    └── response.yaml   # API response
```
