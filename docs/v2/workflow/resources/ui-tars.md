# UI-TARS component

The `ui_tars` component does a task in a real browser with the UI-TARS vision model. You write the task in plain words. kdeps sends a screenshot to the model, runs the click, type, scroll or hotkey that the model returns, and repeats until the model says the task is finished. Use it when you do not know the page's selectors. When you know them, the [`browser`](/workflow/resources/browser) component is faster and costs no model calls.

```yaml
# resources/agent.yaml
actionId: agent
component:
  name: ui_tars
  with:
    task: "Search for kdeps and open the first result"
    url: "https://duckduckgo.com"
    maxSteps: 10                     # stops after 10 model calls
```

The default model is `bytedance/ui-tars-1.5-7b` on OpenRouter, with the key in `OPENROUTER_API_KEY`. Set `baseUrl` to use a local vLLM or llama.cpp server.

## Read next

- [UI-TARS component reference](/reference/resources/ui-tars) - every input, the action space and the output
- [Browser](/workflow/resources/browser) - fixed steps with selectors, and the shared `sessionId`
- [Web scraper](/workflow/resources/web-scraper) - page text with no browser
