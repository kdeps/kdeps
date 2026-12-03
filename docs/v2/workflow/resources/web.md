# Web resources

Five components reach the web: `http_request` for APIs, `web_scraper` for page text, `browser` for pages that need a real browser, `ui_tars` for a task in plain words, and `web_search` to find pages. Each has its own reference page.

| Resource | Use it for | Reference |
| :--- | :--- | :--- |
| `component: http_request` | Call a JSON API, webhook, or REST endpoint | [HTTP client](/workflow/resources/http-client) |
| `component: web_scraper` | Read the readable text of one page (title, headers, body, links) | [Web scraper](/workflow/resources/web-scraper) |
| `component: browser` | Drive a page that needs JavaScript, a login or a form (Playwright) | [Browser](/workflow/resources/browser) |
| `component: ui_tars` | Do a task in plain words; a vision model picks each click (UI-TARS) | [UI-TARS](/workflow/resources/ui-tars) |
| `component: web_search` | Find pages for a query (DuckDuckGo) | [Search resources](/workflow/resources/search) |

## Which one

- **Data from an API** - the `http_request` component. Built-in auth, retry, and cache.
- **Text from a page you already have a URL for** - the `web_scraper` component. It uses no browser. kdeps gets the page and converts it to markdown.
- **A page that needs JavaScript, a login or a form** - the `browser` component. It runs a real browser.
- **A task on a page whose selectors you do not know** - the `ui_tars` component. A vision model looks at each screenshot and picks the next action.
- **You need to find the right URL first** - the `web_search` component, then `web_scraper` on the result.

## See also

- [Authenticated API call tutorial](/examples/http-auth) - `http_request` auth, retry, cache
- [Search resources](/workflow/resources/search) - find pages to fetch
- [Resources overview](/workflow/resources) - all resource types
