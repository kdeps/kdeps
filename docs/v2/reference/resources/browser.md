# Browser component reference

This page lists every field and option. The [overview](/workflow/resources/browser) shows what it does and a first example.

The `browser` component drives a real browser with Playwright for Python. It comes from the `components` asset set. Call it with a `component:` resource. The `browser` tool does the work: a `python:` block in `tools/browser.yaml` with the `playwright` package, served by the kdeps API.

```text
component: browser -> POST http://kdeps.api/apis/tools.kdeps.io/v1/tools/browser/call
                   -> start the browser, open url, run each step in order
                   -> {url, title, text, hash, changed, actionResults}
```

## Where it runs

The workflow runs this component as a step. In a chat loop, the same tool is `browser`, with the aliases `browse` and `playwright`. Each call starts a new browser process. The component needs [uv](/workflow/resources/python#install-uv) on the computer. The first call installs `playwright` into the kdeps Python environment and downloads the engine's browser, so it needs network one time and takes about a minute. Later calls take about a second. If the download of Chromium fails, kdeps uses an installed Google Chrome or Microsoft Edge.

## Inputs

| Input | Default | Description |
|---|---|---|
| `url` | (none) | Page to open first. With a `sessionId` and no `url`, the session's last page |
| `actions` | `[]` | Steps in order. See [Steps](#steps) |
| `engine` | `chromium` | `chromium`, `firefox` or `webkit`: kdeps downloads this browser. `chrome` or `msedge`: the browser that is installed on the computer |
| `headless` | `true` | `false` opens a window |
| `sessionId` | (none) | Keep cookies, storage and the current page between calls with the same id, under `~/.kdeps/browser-sessions`. With an open [browser session](#browser-sessions) of this id, drive its window |
| `viewport` | 1280x720 | `{width, height}` |
| `timeout` | `30s` | Per-step timeout, such as `500ms`, `30s` or `2m` |
| `waitFor` | (none) | Selector to wait for after the first page loads |
| `userAgent` | Playwright's | User-Agent override |
| `stealthMode` | `false` | Launch flags and context settings that make automation less detectable |
| `acceptDialogs` | `false` | `true` presses OK in the dialogs of the page, such as "Delete this item?". `false` presses Cancel |
| `extract` | `body` | Selector of the element whose text goes in `text` |
| `maxText` | `20000` | Most characters of `text` |
| `since` | (none) | A `hash` from an earlier call. While the text keeps that hash, `changed` is empty |

## Steps

Each step is an object with `action` and the fields that action uses. A failed step stops the call with an error that names the step. kdeps finds a wrong `action`, or a field that no step has, before the browser starts.

| `action` | Fields | Does |
|---|---|---|
| `navigate` | `url` | Open another page |
| `click`, `check`, `uncheck`, `hover`, `clear` | `selector` | Act on the element |
| `fill` | `selector`, `value` | Set the field value |
| `type` | `selector`, `value` | Type the value key by key |
| `select` | `selector`, `value` | Pick an option |
| `upload` | `selector`, `files` | Set the files of a file input |
| `download` | `selector`, optional `outputFile` | Click the element and save the file the page sends. The step result has `file`, `name` and `size`. Without `outputFile`, the file goes to `~/.kdeps/browser-sessions/downloads/<sessionId>/` |
| `press` | `key`, optional `selector` | Press a key, such as `Enter` |
| `scroll` | `selector`, or `value` (pixels) | Scroll the element into view, or scroll the page |
| `evaluate` | `script` | Run JavaScript; its value goes in the step result |
| `screenshot` | optional `selector`, `outputFile`, `fullPage` | Save a PNG; the path goes in the step result |
| `wait` | `wait`: a duration (`500ms`) or a selector | Pause, or wait for the element |
| `tab` | `value`: `last` (default) or a number from 1 | Go to a different tab. The next steps, and the output, use that tab |

A selector must match one element. If more than one matches, the error gives the number. Use a selector for one of them, or add `>> nth=0` to take the first: `".card button >> nth=0"`.

A link can open its page in a new tab. The steps stay on the old tab until a `tab` step:

```yaml
actions:
  - {action: click, selector: "#invoice"}   # opens a new tab
  - {action: tab, value: last}
  - {action: screenshot, outputFile: invoice.png}
```

## Output

```yaml
url: https://example.com/home        # the page the steps ended on
status: 200                          # HTTP status of that page; null when nothing was loaded
title: Home
text: "Welcome back"                 # the extract element's text, cut at maxText
hash: 9f2c...                        # sha256 of text
changed: [{url, title, text, hash}]  # [] when hash equals since
sessionId: ""
actionResults:                       # one entry for each step
  - {action: fill, selector: "#user", value: kdeps, success: true}
  - {action: fill, selector: "#pass", value: "********", success: true}   # a password field
tabs: [...]                          # the URLs, when more than one tab is open
dialogs: [{type: confirm, message: "Delete?"}]   # when the page showed a dialog
```

Read a field with `get('page').text` or `get('page').title`.

A page with an error status, such as 404, is not a failed step. To stop there, check the status in the next resource:

```yaml
validations:
  check:
    - "get('page').status < 400"
```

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

The run reads the page with `input('text')`, `input('url')` and `input('title')`. The first poll starts a run for the current text. For a page that needs no JavaScript, see [Watch for changes](/workflow/watch).

## Browser sessions

The `browser_session` component opens a long-lived Chromium. Any CDP client (Playwright, Puppeteer, the `browser` component) connects to its CDP URL. The live view URL shows the screen and sends your mouse and keyboard input to the page. With `record: true`, the session writes an MP4 replay when it stops.

```d2
direction: right
open: "browser_session\naction: open" {shape: oval}
server: "session server\n127.0.0.1:<port>"
chrome: "Chromium\n(profile per sessionId)"
cdp: "CDP clients\nPlaywright, browser"
live: "live view\nhttp://127.0.0.1:<port>/"
idle: "no client for\nidleTimeout" {shape: diamond}
open -> server: "start"
server -> chrome: "forward CDP"
cdp -> server: "cdpUrl"
live -> server: "screencast, input"
server -> idle
idle -> chrome: "stop"
```

```yaml
# resources/session.yaml
actionId: session
component:
  name: browser_session
  with:
    sessionId: shop                  # one open session per id
    headless: true                   # the live view works in both modes
    record: true                     # MP4 replay of the first tab when the session stops
    idleTimeout: 10m                 # stops 10m after the last client leaves; 0 = until close
```

```yaml
# resources/page.yaml - drives the open window; the session stays open after the run
actionId: page
flow:
  requires: [session]
component:
  name: browser
  with:
    sessionId: shop
    url: "https://example.com/cart"
```

| Input | Default | Description |
|---|---|---|
| `action` | `open` | `open`, `list`, `close` or `replays` |
| `sessionId` | `default` | Session name. Cookies and storage stay in `~/.kdeps/browser-sessions/profiles/<sessionId>` for the next open |
| `headless` | `true` | `false` opens a window |
| `viewport` | 1280x720 | `{width, height}` of the page |
| `record` | `false` | Record the first tab. At stop, an MP4 goes to `~/.kdeps/browser-sessions/replays/<sessionId>/` |
| `idleTimeout` | `5m` | Stop after this long with no CDP or live view client. `0` keeps it open until `close` |

```yaml
# action: open
success: true
sessionId: shop
cdpUrl: http://127.0.0.1:53211          # pw.chromium.connect_over_cdp(cdpUrl)
webSocketDebuggerUrl: ws://127.0.0.1:53211/devtools/browser/...
liveViewUrl: http://127.0.0.1:53211/    # open in a browser to watch and take over
headless: true
recording: true
reused: false                           # true when the session was already open
```

`list` returns `sessions` with the same fields. `close` returns `closed: true` (`false` when no session was open) and `replay`, the path of the new MP4. `replays` returns the MP4 paths of the `sessionId`, oldest first. A session that stops on `idleTimeout` also writes its replay. All URLs listen on `127.0.0.1`. Put a proxy with authentication in front to reach a session from another host. The tool is `browser_session` in a chat loop, with the aliases `browser_server`, `cdp_session` and `live_browser`.

## Tab events from a running Chrome

The `browser_cdp` listener connects to a Chrome that runs with `--remote-debugging-port=9222`. It starts a run each time a tab opens or its URL or title changes. See [Listeners](/workflow/input-sources).

## See also

- [Web scraper](/workflow/resources/web-scraper) - page text with no browser
- [Listeners](/reference/workflow/input-sources) - `poll:` and `browser_cdp`
- [Resources overview](/workflow/resources) - all resource types
