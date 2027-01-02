# Browser component

The `browser` component drives a real browser with Playwright: it opens a page, runs ordered steps (fill, click, press, wait, screenshot and more) and returns the page URL, title and text. Use it for a page that needs JavaScript, a login or a form. For a plain page, the `web_scraper` component is faster.

**Needs:** [uv](/workflow/resources/python#install-uv) on the computer that runs kdeps. The first call downloads Playwright and the browser, which takes about a minute.

```yaml
# resources/page.yaml
actionId: page
component:
  name: browser
  with:
    url: "https://example.com/login"
    actions:
      - {action: fill, selector: "#user", value: "{{ get('user') }}"}
      - {action: fill, selector: "#password", value: "{{ secret('site_password') }}"}   # kdeps secret set site_password
      - {action: click, selector: "button[type=submit]"}
    extract: "main"                 # the output text is this element's text
```

The `browser_session` component keeps a Chromium open between runs. It returns a CDP URL for any Playwright or Puppeteer client, and a live view URL that shows the screen and takes your mouse and keyboard. With `record: true`, it saves an MP4 replay when it stops. A `browser` call with the same `sessionId` drives that window.

## Read next

- [Browser component reference](/reference/resources/browser) - every step, input and output field, the page watch, and browser sessions
- [Listeners](/workflow/input-sources) - `browser_cdp` starts a run for each tab change in a running Chrome
- [Web scraper](/workflow/resources/web-scraper) - page text with no browser
- [Computer use](/workflow/resources/computer-use) - a task in plain words on any app, with Agent S
