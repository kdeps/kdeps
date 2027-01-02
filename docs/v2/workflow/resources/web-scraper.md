# Web scraper component

The `web_scraper` component fetches one URL and returns its readable text: title, headers, body and links, without navigation and script noise.

**Needs:** [Python 3](/workflow/programs#python) on the computer that runs kdeps.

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

The text is in UTF-8, whatever charset the page has. A page that only renders with JavaScript comes back nearly empty. Get its JSON API with `http_request`, or use the [`browser`](/workflow/resources/browser) component.

## Inputs

| Input | Default | Description |
|---|---|---|
| `url` | (required) | The full address, with `https://`. An address that needs a login, and a private address, fail. |

## Where it runs

You do not install the component: it comes from the `components` asset set, and a `components/web_scraper/` folder of your own wins. It gets the page one time and keeps the title, the meta description, the headings, the paragraphs and the links.

In a chat with `loop:`, the same tool is `web_scraper`, with the aliases `fetch`, `web_fetch`, `fetch_url` and `read_url`.

## Headings, tables and a search

The headings are in a list of their own, apart from the text below them. When you need them in their place, or a document for each heading, use [`load_document`](/workflow/resources/loader#read-a-web-page) with the address as `source`. It gives Markdown, and leaves out the menu and the footer.

## Read next

- [Search resources](/workflow/resources/search) - find URLs with `web_search` first
- [HTTP client](/workflow/resources/http-client) - JSON APIs, auth, retry, cache
