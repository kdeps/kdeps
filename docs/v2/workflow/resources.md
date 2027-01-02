---
searchWords: resource resources step steps what is a resource
---

# Resources overview

A resource is one step of a workflow, in its own YAML file under `resources/`. It has a name, the steps that it needs, and one action.

<div v-pre>

```yaml
# resources/summary.yaml
actionId: summary             # the name of this step
flow:
  requires: [fetch]           # run after the step fetch
validations:
  check:
    - get('fetch') != nil     # false: stop here with an error
chat:                         # the one action
  context:
    prompt: "Summarize: {{ get('fetch') }}"
```

</div>

## The parts of a resource

| Part | What it does | Read |
| :--- | :--- | :--- |
| `actionId` | The name. Other steps read the output with `get('summary')`. | [Data access](/workflow/data-access) |
| `flow.requires` | The steps that must run first. | [Execution flow](/workflow/execution-flow) |
| `validations` | When the step runs, and the checks before it runs. | [Validation](/workflow/validation) |
| `before:`, `after:` | Small expressions around the action. | [Expressions](/workflow/expressions) |
| The action | What the step does. A resource has one. | The table below |

## The actions you use most

| You want to | Action | Read |
| :--- | :--- | :--- |
| Ask a model | `chat:` | [LLM](/workflow/resources/llm) |
| Let the model call tools | `chat:` with `loop:` | [Agent loop](/workflow/agent-loop/) |
| Return JSON to the caller | `apiResponse:` | [API response](/workflow/resources/api-response) |
| Call an HTTP API | `component: http_request` | [HTTP client](/workflow/resources/http-client) |
| Post to Slack, Telegram, Discord, GitHub | `component: slack_post`, ... | [Connectors](/workflow/resources/connectors) |
| Query a database | `component: sql` | [SQL](/workflow/resources/sql) |
| Run a Python script | `component: python` | [Python](/workflow/resources/python) |
| Run a shell command | `component: exec` | [Exec](/workflow/resources/exec) |
| Read or write a file | `component: file` | [File](/workflow/resources/file) |
| Read a web page | `component: web_scraper` | [Web scraper](/workflow/resources/web-scraper) |
| Answer from your documents | `component: load_document`, `embedding` | [RAG: search first, then answer](/workflow/resources/rag) |
| Send or read email | `component: email_send`, `email_read`, `email_update` | [Email](/workflow/resources/email) |
| Call another agent | `agent:` | [Agent resource](/agencies/agent-resource) |

A `component:` is a ready-made step that you call by name and give values under `with:`. kdeps has more than 100 of them: [Find a component](/workflow/components) lists each one by its task.

## Add a resource

```bash
kdeps info components           # list the components
kdeps add http_request fetch --with url=https://example.com   # write resources/fetch.yaml with its url
kdeps add chat summary          # add a model step
```

`kdeps add` also makes the last step require the new one. `--with NAME=VALUE` sets an input. In a terminal, `kdeps add` asks for a required input that you did not set. Then run `kdeps validate`: it names each required input that is empty.

When a step that is not the last one reads the new step, name that step with `--before`:

```bash
kdeps add http_request fetch --with url=https://example.com --before summary
```

This puts `fetch` in the `requires:` of `summary`, so `get('fetch')` has a value when `summary` runs. Without `requires:`, `get('fetch')` can be empty there. For a step that is already in the project, write `requires: [fetch]` under `flow:` in `resources/summary.yaml`, as in the example at the top of this page.

## Rename, remove or copy a resource

```bash
kdeps copy llm translate        # a second step like llm
kdeps rename llm answer         # the new name in every file: requires:, get('llm'), the tests
kdeps remove fetch              # delete the step, and list the lines that still read it
```

`kdeps rename` changes each place that names the step, and gives `resources/llm.yaml` the new name. `kdeps remove` deletes the file and takes the step out of each `requires:`. It does not change a line that reads the step, such as `get('fetch')` in a prompt: it lists each one for you. Run `kdeps validate` after both. See [`kdeps rename`](/reference/cli-dev#kdeps-rename) and [`kdeps remove`](/reference/cli-dev#kdeps-remove).

`kdeps copy` also takes a step from another project, with what it needs: `kdeps copy invoice --from ../shop`. See [Copy a step](/workflow/copy-agent#copy-a-step). It needs a kdeps release after 3.50.0.

## Read next

- [Find a component](/workflow/components) - each component, sorted by task
- [Resources overview reference](/reference/workflow/resources) - every key, every resource type, and approval
- [Quickstart](/workflow/quickstart) - a project with two resources
- [Inline resources](/workflow/inline-resources) - a small action inside another resource
