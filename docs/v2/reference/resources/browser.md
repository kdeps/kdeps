# Browser component reference

This page lists every field and option. The [overview](/workflow/resources/browser) shows what it does and a first example.

The `browser` component drives a real browser with Playwright for Python. It comes from the `components` asset set. Call it with a `component:` resource. The `browser` tool does the work: a `python:` block in `tools/browser.yaml` with the `playwright` package, served by the kdeps API.

```text
component: browser -> POST http://kdeps.api/apis/tools.kdeps.io/v1/tools/browser/call
                   -> start the browser, open url, run each step in order
                   -> {url, title, text, hash, changed, actionResults}
```

## Where it runs

The workflow runs this component as a step. In a chat loop, the same tool is `browser`, with the aliases `browse` and `playwright`. Each call starts a new browser process. The first call installs `playwright` into the kdeps Python environment and downloads the engine's browser, so it needs network one time and takes about a minute. Later calls take about a second.

## Inputs

| Input | Default | Description |
|---|---|---|
| `url` | (none) | Page to open first. With a `sessionId` and no `url`, the session's last page |
| `actions` | `[]` | Steps in order. See [Steps](#steps) |
| `engine` | `chromium` | `chromium`, `firefox` or `webkit` |
| `headless` | `true` | `false` opens a window |
| `sessionId` | (none) | Keep cookies, storage and the current page between calls with the same id, under `~/.kdeps/browser-sessions` |
| `viewport` | 1280x720 | `{width, height}` |
| `timeout` | `30s` | Per-step timeout |
| `waitFor` | (none) | Selector to wait for after the first page loads |
| `userAgent` | Playwright's | User-Agent override |
| `stealthMode` | `false` | Launch flags and context settings that make automation less detectable |
| `extract` | `body` | Selector of the element whose text goes in `text` |
| `maxText` | `20000` | Most characters of `text` |
| `since` | (none) | A `hash` from an earlier call. While the text keeps that hash, `changed` is empty |

## Steps

Each step is an object with `action` and the fields that action uses. A failed step stops the call with an error that names the step.

| `action` | Fields | Does |
|---|---|---|
| `navigate` | `url` | Open another page |
| `click`, `check`, `uncheck`, `hover`, `clear` | `selector` | Act on the element |
| `fill` | `selector`, `value` | Set the field value |
| `type` | `selector`, `value` | Type the value key by key |
| `select` | `selector`, `value` | Pick an option |
| `upload` | `selector`, `files` | Set the files of a file input |
| `press` | `key`, optional `selector` | Press a key, such as `Enter` |
| `scroll` | `selector`, or `value` (pixels) | Scroll the element into view, or scroll the page |
| `evaluate` | `script` | Run JavaScript; its value goes in the step result |
| `screenshot` | optional `selector`, `outputFile`, `fullPage` | Save a PNG; the path goes in the step result |
| `wait` | `wait`: a duration (`500ms`) or a selector | Pause, or wait for the element |

## Output

```yaml
url: https://example.com/home        # the page the steps ended on
title: Home
text: "Welcome back"                 # the extract element's text, cut at maxText
hash: 9f2c...                        # sha256 of text
changed: [{url, title, text, hash}]  # [] when hash equals since
sessionId: ""
actionResults:                       # one entry for each step
  - {action: fill, selector: "#user", value: kdeps, success: true}
```

Read a field with `get('page').text` or `output('page').title`.

## Watch a page

A `poll:` listener on the `browser` tool starts one run each time the page text changes. The cursor holds the last `hash`; the tool returns the page in `changed` only when the hash is new.

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - id: price
        poll:
          tool: browser
          every: 5m                       # one browser call each 5 minutes
          with:
            url: https://shop.example/item/42
            extract: "#price"
            since: "{{.cursor}}"          # the last hash; empty on the first poll
          items: changed                  # one event when the text changed, none when it did not
          cursor: "{{.item.hash}}"        # saved; the next poll sends it as since
```

The run reads the page with `input('text')`, `input('url')` and `input('title')`. The first poll starts a run for the current text.

## Tab events from a running Chrome

The `browser_cdp` listener connects to a Chrome that runs with `--remote-debugging-port=9222`. It starts a run each time a tab opens or its URL or title changes. See [Listeners](/workflow/input-sources).

## See also

- [Web scraper](/reference/resources/web-scraper) - page text with no browser
- [Listeners](/reference/workflow/input-sources) - `poll:` and `browser_cdp`
- [Resources overview](/workflow/resources) - all resource types
