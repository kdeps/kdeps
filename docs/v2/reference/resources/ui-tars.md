# UI-TARS component reference

This page lists every field and option. The [overview](/workflow/resources/ui-tars) shows what it does and a first example.

The `ui_tars` component does a task in a real browser with the UI-TARS vision model. It comes from the `components` asset set. Call it with a `component:` resource. The `ui_tars` tool does the work: a `python:` block in `tools/ui_tars.yaml` with the `playwright` package, served by the kdeps API.

```d2
direction: right
task: "task + url" {shape: oval}
shot: "screenshot"
model: "UI-TARS model"
act: "run the action\n(click, type, scroll, hotkey)"
done: "finished?" {shape: diamond}
out: "{finished, answer, steps,\nurl, title, text}" {shape: oval}
task -> shot
shot -> model: "last 5 screenshots"
model -> act: "Thought + Action"
act -> done
done -> shot: "no, next step"
done -> out: "yes, or maxSteps"
```

## Where it runs

The workflow runs this component as a step. In a chat loop, the same tool is `ui_tars`, with the aliases `uitars`, `ui_agent` and `gui_agent`. Each step is one model call with one new screenshot. The first call installs `playwright` into the kdeps Python environment and downloads the engine's browser, so it needs network one time.

## Model

UI-TARS answers in a fixed format: a `Thought:` line and an `Action:` line. Any OpenAI-compatible `/chat/completions` endpoint that serves a UI-TARS model works.

```yaml
component:
  name: ui_tars
  with:
    task: "Open the pricing page and read the price of the Pro plan"
    url: "https://example.com"
    baseUrl: "http://127.0.0.1:8000/v1"   # a local vLLM server; default https://openrouter.ai/api/v1
    model: "ByteDance-Seed/UI-TARS-1.5-7B"  # the id the server knows the model by
    apiKey: "{{ secret('uitars_key') }}"   # default UI_TARS_API_KEY, then OPENROUTER_API_KEY
```

`coordinates: absolute` (the default) is for UI-TARS-1.5. It returns pixels of the screenshot. `coordinates: relative` is for UI-TARS 1.0. It returns 0-1000 on each axis.

## Inputs

| Input | Default | Description |
|---|---|---|
| `task` | (required) | What to do on the page, in plain words |
| `url` | (none) | Page to open first. With a `sessionId` and no `url`, the session's last page |
| `model` | `bytedance/ui-tars-1.5-7b` | Model id |
| `baseUrl` | `https://openrouter.ai/api/v1` | OpenAI-compatible endpoint |
| `apiKey` | `UI_TARS_API_KEY`, then `OPENROUTER_API_KEY` | Key for `baseUrl` |
| `coordinates` | `absolute` | `absolute` (UI-TARS-1.5) or `relative` (UI-TARS 1.0) |
| `maxSteps` | `15` | Most model calls before the component stops |
| `engine` | `chromium` | `chromium`, `firefox` or `webkit` |
| `headless` | `true` | `false` opens a window |
| `sessionId` | (none) | Keep cookies, storage and the current page between calls. The `browser` component uses the same sessions, so a `browser` step can log in first |
| `viewport` | 1288x728 | `{width, height}`. The default is a multiple of 28, so the model sees the screenshot at its real size |
| `extract` | `body` | Selector of the element whose text goes in `text` |
| `maxText` | `20000` | Most characters of `text` |
| `outputDir` | (none) | Folder for one screenshot per step: `step-01.png`, `step-02.png` |

## Actions

The model picks one action for each step. kdeps runs it with Playwright.

| Model action | kdeps does |
|---|---|
| `click`, `left_double`, `right_single` | Click, double-click or right-click at the point |
| `drag` | Press at the start point, move to the end point, release |
| `type(content='...')` | Type the text. A trailing `\n` presses Enter |
| `hotkey(key='ctrl c')` | Press the keys together |
| `scroll(direction='down')` | Scroll 500 pixels at the point |
| `wait()` | Wait 3 seconds, then take a new screenshot |
| `finished(content='...')` | Stop. `content` goes in `answer` |
| `call_user()` | Stop. `needsUser` is `true` |

An action that kdeps cannot parse goes in the step's `error`, and the loop continues.

## Output

```yaml
success: true
finished: true                        # the model called finished
answer: "The Pro plan costs 20 EUR"   # the finished content
needsUser: false                      # true when the model called call_user
steps:                                # one item for each model call
  - {step: 1, thought: "Click the Pricing link.", action: "click(start_box='(640,32)')", x: 640, y: 32}
  - {step: 2, thought: "The price is visible.", action: "finished(content='...')"}
url: https://example.com/pricing      # the page the task ended on
title: Pricing
text: "..."                           # the extract element's text, cut at maxText
sessionId: ""
```

Read a field with `get('agent').answer`.

## Read next

- [Browser component](/reference/resources/browser) - fixed steps with selectors
- [Secrets vault](/reference/workflow/secrets) - keep `apiKey` out of the YAML
