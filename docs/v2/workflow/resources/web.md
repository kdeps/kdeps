# Web resources

These components reach the web: `http_request` for APIs, `web_scraper` and `load_document` for page text, `browser` for pages that need a real browser, and `web_search` to find pages. Each has its own reference page.

| Resource | Use it for | Reference |
| :--- | :--- | :--- |
| `component: http_request` | Call a JSON API, webhook, or REST endpoint | [HTTP client](/workflow/resources/http-client) |
| `component: web_scraper` | Read the readable text of one page (title, headers, body, links) | [Web scraper](/workflow/resources/web-scraper) |
| `component: load_document` | Read one page as Markdown, with its headings and tables, without the menu and the footer. Also a PDF or another file on the web | [Loader](/workflow/resources/loader#read-a-web-page) |
| `component: site_read` | Read all the pages of a website. `site_pages` lists them, `site_check` finds the broken links | [Read a whole website](/workflow/websites) |
| `component: browser` | Drive a page that needs JavaScript, a login or a form (Playwright) | [Browser](/workflow/resources/browser) |
| `component: web_search` | Find pages for a query (DuckDuckGo) | [Search resources](/workflow/resources/search) |

## Which one

- **Data from an API** - the `http_request` component. Built-in auth, retry, and cache.
- **Text from a page you already have a URL for** - the `web_scraper` component. It uses no browser. The answer also has the links of the page.
- **The same text as Markdown, or in parts for a search** - the `load_document` component with the address as `source`.
- **A page that needs JavaScript, a login or a form** - the `browser` component. It runs a real browser.
- **You need to find the right URL first** - the `web_search` component, then `web_scraper` on the result.

## See also

- [Authenticated API call tutorial](/examples/http-auth) - `http_request` auth, retry, cache
- [Search resources](/workflow/resources/search) - find pages to fetch
- [Resources overview](/workflow/resources) - all resource types
