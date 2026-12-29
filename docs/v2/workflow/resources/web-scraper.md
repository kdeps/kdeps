# Web scraper component

The `web_scraper` component fetches one URL and returns its readable text: title, headers, body and links, without navigation and script noise.

```yaml
# resources/scrape.yaml
actionId: scrape
name: Read Page
component:
  name: web_scraper               # a kdeps component
  with:
    url: "https://example.com/article"  # required, with https://
```

## Add it to a project

```bash
kdeps add web_scraper scrape
```

The command writes `resources/scrape.yaml` with each input as a line to fill in. It also adds `scrape` to the `requires:` list of the last step, so the new step runs first.

## Read the result

The output is one text: the address, the title, the headings and the content of the page. Give it to a chat step:

<div v-pre>

```yaml
# resources/summary.yaml
actionId: summary
flow:
  requires: [scrape]
chat:
  context:
    prompt: "Summarize this page: {{ get('scrape') }}"
```

</div>

A page that only renders with JavaScript comes back nearly empty. Use the [`browser`](/workflow/resources/browser) component for such a page.

## Read next

- [Web scraper component reference](/reference/resources/web-scraper) - every key, option and detail
- [Search resources](/workflow/resources/search) - find URLs with `web_search` first
- [HTTP client](/workflow/resources/http-client) - JSON APIs, auth, retry, cache
