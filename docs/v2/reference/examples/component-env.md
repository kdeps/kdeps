# Scope environment variables per component: full text

This page has every step and detail. The [overview](/examples/component-env) is the short version.


Build two components that read the same environment variable name. Each
component can have a different value, and the global variable does not change.
You can also give a component a `.env` file with its own values.

When a component runs, kdeps resolves `env('API_KEY')` in this order:

1. `{COMPONENT_NAME_UPPER}_API_KEY` in the process environment (scoped override)
2. Plain `API_KEY` in the process environment
3. `API_KEY` in the component's own `.env` file (lowest priority)

As a result, a `translator` component and a `summarizer` component can each get their
own key, with one variable name in the YAML.

## Step 1: create the structure

```bash
mkdir -p envdemo/components/translator
mkdir -p envdemo/components/summarizer
mkdir envdemo/resources
cd envdemo
```

## Step 2: two components that read the same variable

Create `components/translator/component.yaml`:

<div v-pre>

```yaml
# components/translator/component.yaml
apiVersion: kdeps.io/v1
kind: Component

metadata:
  name: translator
  version: "1.0.0"

interface:
  inputs:
    - name: text
      type: string
      required: true

resources:
  - actionId: translate
    name: Translate
    exec:
      command: "echo"
      args:
        - "translator using key: {{ env('API_KEY', 'none') }} -- text: {{ input('text') }}"
    apiResponse:
      success: true
      response:
        out: "{{ trim(get('translate').stdout) }}"   # the echoed line, not the whole exec result
```

</div>

Create `components/summarizer/component.yaml`, the same shape under its own name:

<div v-pre>

```yaml
# components/summarizer/component.yaml
apiVersion: kdeps.io/v1
kind: Component

metadata:
  name: summarizer
  version: "1.0.0"

interface:
  inputs:
    - name: text
      type: string
      required: true

resources:
  - actionId: summarize
    name: Summarize
    exec:
      command: "echo"
      args:
        - "summarizer using key: {{ env('API_KEY', 'none') }} -- text: {{ input('text') }}"
    apiResponse:
      success: true
      response:
        out: "{{ trim(get('summarize').stdout) }}"   # the echoed line, not the whole exec result
```

</div>

## Step 3: call both components

Create `resources/01-translate.yaml`:

<div v-pre>

```yaml
# resources/01-translate.yaml
actionId: runTranslate
name: Run translator
component:
  name: translator
  with:
    text: "hello"
```

</div>

Create `resources/02-summarize.yaml`:

<div v-pre>

```yaml
# resources/02-summarize.yaml
actionId: runSummarize
name: Run summarizer
component:
  name: summarizer
  with:
    text: "a long paragraph"
```

</div>

Create `resources/03-response.yaml`:

<div v-pre>

```yaml
# resources/03-response.yaml
actionId: response
name: Response
flow:
  requires: [runTranslate, runSummarize]
apiResponse:
  success: true
  response:
    translator: "{{ output('runTranslate').data.out }}"   # a component call returns its apiResponse
    summarizer: "{{ output('runSummarize').data.out }}"
```

</div>

## Step 4: add the route

Create `workflow.yaml`:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: envdemo
  version: "1.0.0"
  targetActionId: response

deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /run
        methods: [GET]
```

## Step 5: run with scoped keys

```bash
kdeps validate .
export KDEPS_API_AUTH_TOKEN=dev-token

# Shared default for both components
export API_KEY=global-key
# Override just the translator
export TRANSLATOR_API_KEY=translate-key

kdeps run .
```

```bash
curl "http://localhost:16395/run" -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"
```

Response:

```json
{
  "success": true,
  "data": {
    "translator": "translator using key: translate-key -- text: hello",
    "summarizer": "summarizer using key: global-key -- text: a long paragraph"
  }
}
```

The translator saw `TRANSLATOR_API_KEY`. The summarizer fell back to `API_KEY`.

## Step 6: give a component its own `.env` file

A `.env` file in the folder of the component has the lowest priority. kdeps uses
it when no variable of the process has the name:

```bash
echo 'API_KEY=file-key' > components/summarizer/.env
unset API_KEY
kdeps run .
```

The same request now answers `summarizer using key: file-key`. kdeps never
writes this file. It holds keys, so keep it out of git
(`echo '.env' >> .gitignore`).

## Next steps

- [Components reference](/reference/agencies/component-reference) - env derivation, `.env` details
- [Reusable component tutorial](/examples/custom-component) - building a component
- [Global config](/reference/advanced-config) - named connections with shared credentials
- [Jinja2 templates](/workflow/templates) - `env()` in YAML preprocessing
