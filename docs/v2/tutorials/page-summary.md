---
title: Build a page summarizer
description: Build a kdeps agent from an empty folder that reads a web page and returns a summary of it as JSON, then test it with no model.
---

# Build a page summarizer

Build an API, an agent that other programs can call, that gets the address of a web page and returns a summary of the page. You start with an empty folder and write four short files.

```text
POST /summary {"url": "..."} -> fetch -> summary -> answer -> JSON reply
```

**Needs:** kdeps, and 1.1 GB of free disk for the model `llama3.2`. Steps 1 and 2 need no model.

## 1. Make the project

A project is a folder with a `workflow.yaml` file and a `resources/` folder. If an agent still runs, stop it with `Ctrl+C`, and leave its folder with `cd ..`.

```bash
mkdir page-summary
cd page-summary
mkdir resources
```

Make each file of this tutorial in a text editor. Its first line is the name to save it with, in the folder `page-summary`. On Windows, `notepad workflow.yaml` makes the file with the correct name. On a Mac, use `touch workflow.yaml`, then `open -e workflow.yaml`. [How to do the steps](/tutorials/#how-to) has more help.

Write the workflow file. It names the project, the route of the API, and the step that makes the reply:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: page-summary
  version: "1.0.0"
  targetActionId: answer      # the step that makes the reply
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /summary
        methods: [POST]
```

## 2. Read the page

Each file in `resources/` is one step. The first step gets the page. A component is a ready-made step that you call by name. The `http_request` component makes the request:

<div v-pre>

```yaml
# resources/fetch.yaml
actionId: fetch
validations:
  required: [url]             # no url: 400, no request
component:
  name: http_request
  with:
    url: "{{ get('url') }}"   # url is a field of the JSON body
    failOnError: true         # an answer such as 404 stops the run
```

</div>

The second step makes the reply. For now, it returns the page as Markdown, so that you see what the model gets in the next step:

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [fetch]           # run after the step fetch
apiResponse:
  response:
    url: get('url')
    text: toMarkdown(get('fetch').body)
```

`toMarkdown()` keeps the headings, the lists, the tables and the links of a page. It leaves out the scripts, the styles and the forms. A model reads this text better than HTML, and the text is much shorter.

Start the project:

```bash
kdeps run --dev
```

The first run makes an API token. When the server is ready, kdeps prints the route:

```text
Routes:
  POST /summary

Server ready!
```

In a second terminal (any folder is good), send the address of a page:

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/summary \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://kdeps.com/start/why-kdeps"}'
```

```powershell [Windows (PowerShell)]
'{"url":"https://kdeps.com/start/why-kdeps"}' | curl.exe -X POST http://localhost:16395/summary `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

The reply has the text of the page in `data.text`:

```json
{
  "success": true,
  "data": {
    "url": "https://kdeps.com/start/why-kdeps",
    "text": "# Why kdeps?\n\n..."
  }
}
```

## 3. Add the model

Stop the server with `Ctrl+C`. Add a step between `fetch` and `answer`. A `chat:` step sends a prompt to a model:

<div v-pre>

```yaml
# resources/summary.yaml
actionId: summary
flow:
  requires: [fetch]           # run after the step fetch
chat:
  model:
    name: llama3.2
  context:
    prompt: |
      Summarize this page in three sentences.

      {{ toMarkdown(get('fetch').body) }}
```

</div>

Replace the text of the last step. It now requires `summary` and returns the text of the model:

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [summary]
apiResponse:
  response:
    url: get('url')
    summary: get('summary').message.content
```

kdeps reads `requires:` and finds the order: `fetch`, then `summary`, then `answer`. Check the files, then start the project again:

```bash
kdeps validate
kdeps run --dev
```

The first start downloads the model:

```text
  - Starting llama3.2 (the first start downloads it)...
```

Send the same `curl` command. The reply now has `summary` in place of `text`. The words are different each time:

```json
{
  "success": true,
  "data": {
    "url": "https://kdeps.com/start/why-kdeps",
    "summary": "..."
  }
}
```

On a computer with 4 processor cores and no graphics card, the summary of this page takes 10 to 20 seconds.

::: details A long page needs more time
A model call gets 60 seconds. A page that is too long for that fails with the error `MODEL_TIMEOUT`. For a long page, give the call more time and cut the text. With these two changes, a long Wikipedia article got its summary in 2 minutes:

<div v-pre>

```yaml
actionId: summary
flow:
  requires: [fetch]
chat:
  model:
    name: llama3.2
    timeout: 5m               # one call can take 5 minutes
  context:
    prompt: |
      Summarize this page in three sentences.

      {{ truncateWords(toMarkdown(get('fetch').body), 3000) }}
```

</div>
:::

With `--dev`, kdeps loads the files again when you save one. Change `three sentences` to `one sentence` in the prompt, save, and send the command again.

## 4. See what a bad request gets

A request with no `url` stops at the step `fetch`, because of `required: [url]`. No request goes out and the model does not run:

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/summary \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" -d '{}'
```

```powershell [Windows (PowerShell)]
'{}' | curl.exe -X POST http://localhost:16395/summary `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Input validation failed",
    "resourceId": "fetch",
    "details": {
      "errors": [
        {"field": "url", "message": "field 'url' is required", "type": "required"}
      ]
    }
  }
}
```

A page that does not exist stops the run too, because of `failOnError: true`. The reply has `"success": false` and the error of the step `fetch`.

## 5. Test it with no model

A test of a workflow is an eval. Add two evals to the end of `workflow.yaml`. `mock:` gives a step a fixed output, so the second eval needs no network and no model:

```yaml
# workflow.yaml (add to the end)
evals:
  - name: rejects a request with no url
    request: {method: POST, path: /summary, body: {}}
    assert: {status: 400}

  - name: summarizes a page
    request:
      method: POST
      path: /summary
      body: {url: "https://example.com/tea"}
    mock:
      fetch: {body: "<h1>Tea</h1><p>Tea is a drink.</p>"}   # no request
      summary: The page is about tea.                       # no model
    assert:
      status: 200
      body:
        jsonPath:
          - path: $.data.summary
            equals: The page is about tea.
```

Run them in the project folder:

```bash
kdeps test
```

```text
  PASS  rejects a request with no url (400, 3ms)
  PASS  summarizes a page (200, 5ms)

2 passed, 0 failed
```

## What you made

| File | What it does |
| :--- | :--- |
| `workflow.yaml` | Names the route, the last step and the evals |
| `resources/fetch.yaml` | Checks the request and gets the page |
| `resources/summary.yaml` | Asks the model for a summary |
| `resources/answer.yaml` | Makes the JSON reply |

## Next steps

- Use a larger model for a better summary: `kdeps model ministral3`. See [Local models](/start/local-models).
- Read only the article of a page: `toMarkdown(get('fetch').body, 'main')`. See [Markdown and web pages](/workflow/markdown-html).
- Read a page that needs JavaScript with the [`browser`](/workflow/resources/browser) component.
- Call the API from a program. See [Call your agent](/workflow/call-your-agent).
- Do the next tutorial: [Build a ticket sorter](/tutorials/ticket-desk).
