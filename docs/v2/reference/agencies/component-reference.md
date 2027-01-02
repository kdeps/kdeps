# Component file reference

Overview: [Components](/agencies/components).


Full schema, lifecycle, and packaging reference for kdeps components. For an introduction, see [Components](/agencies/components).

## component.yaml reference

```yaml
# component.yaml
apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: greeter              # Required: component name
  description: "A greeting component"
  version: "1.0.0"
  targetActionId: greet      # Optional: the resource whose output the call returns
interface:
  inputs:
    - name: message            # Required: input parameter name
      type: string             # Required: string, integer, number, boolean, array, object
      required: true           # Optional (default: false)
      description: "Message to greet with"
      default: "Hello"         # Optional: used when the caller omits this input
resources:
  - actionId: greet
    name: Greet
    # ... resource definition
```

### Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `apiVersion` | string | yes | Must be `kdeps.io/v1` |
| `kind` | string | yes | Must be `Component` |
| `metadata.name` | string | yes | Unique component name within the workflow |
| `metadata.description` | string | no | Human-readable description |
| `metadata.version` | string | no | Component version for packaging |
| [`metadata.targetActionId`](/reference/glossary#targetactionid) | string | no | The [`actionId`](/reference/glossary#actionid) of the resource whose output the call returns. Without it, or when `skip:` leaves that resource out, the call returns the output of the last resource that ran. All resources run |
| `setup.pythonPackages` | `[]string` | no | Python packages installed via `uv pip install` |
| `setup.osPackages` | `[]string` | no | OS packages installed via system package manager |
| `setup.commands` | `[]string` | no | Shell commands run after package installs |
| `teardown.commands` | `[]string` | no | Shell commands run after every component invocation |
| `interface.inputs[].name` | string | yes | Input parameter name |
| `interface.inputs[].type` | enum | yes | Data type: `string`, `integer`, `number`, `boolean`, `array`, `object`. See [Interface and inputs](#interface-and-inputs) |
| `interface.inputs[].required` | bool | no | Whether input is required (default: false) |
| `interface.inputs[].description` | string | no | Human-readable description |
| `interface.inputs[].default` | any | no | Value used when the caller omits the input; a declared default satisfies `required: true` |
| `interface.inputs[].suggest` | any | no | The value that `kdeps add` writes for the input in a new step, in place of a commented line. Use it for a value that is right for a new step and is not the `default`. `http_request` has `failOnError` with `default: false` and `suggest: true` |
| `interface.requireOneOf` | `[][]string` | no | Groups of inputs. A call must set one input of each group, for example `- [script, scriptFile]`. `kdeps add` writes the first input of the group |
| `interface.output` | any | no | The result of the component, evaluated after its resources run. Without it, the result is the output of the last resource. When it is <span v-pre>`"{{ output('call').body }}"`</span> with nothing around it, the result is a text: `kdeps validate` gives an error for a read of a field on it, such as `get('ID').content` |
| `interface.outputFields` | `[]string` | no | The names of all fields of the result, when the result is an object with the same fields for each call. `kdeps validate` then gives an error for a read such as `get('ID').NAME` of a field that is not in the list. Write the field that a step reads most first: `kdeps explain NAME`, `kdeps info NAME` and `kdeps add NAME` show a read of it, such as `get('ID').rows`. Leave it out when the fields change with the inputs |
| `interface.outputItemFields` | `[]string` | no | For a result that is a list: the names of all fields of an item of it. `kdeps validate` then gives an error for a field read on the list itself, such as `get('ID').subject` where `get('ID')[0].subject` is meant, and for a read of a field that an item does not have. Write the field that a step reads most first. `email_read` has it |
| `interface.outputListFields` | map of `[]string` | no | For the fields of the result that are lists: the name of such a field of `outputFields`, and the names of all fields of an item of it, such as `items: [title, url]`. `kdeps validate` then gives an error for a read of a field that an item does not have, such as `get('ID').items[0].titel`, and for a field of an item read on the list itself (`get('ID').items.title`). Write the field that a step reads most first. `feed_read` has it |
| `resources` | array | no | Inline resource definitions (same as workflow resources) |
| `evals` | array | no | Cases for `kdeps test`. See [Test a component](/reference/workflow/testing#test-a-component) |

## Dependency lifecycle: `setup` and `teardown`

### `setup` block

```yaml
# components/my-component/component.yaml (a part)
setup:
  pythonPackages:     # Python packages installed into the workflow venv via uv
    - requests
    - beautifulsoup4
  osPackages:         # OS packages installed via apt-get / apk / brew
    - wkhtmltopdf
  commands:           # Shell commands run after package installation
    - "playwright install chromium"
```

**Behaviour:**
- `setup` runs one time for each component while `kdeps run` runs. It runs when the first call of the component comes, not when the server starts, so the first call is slower. When a command fails, the call fails and the next call runs `setup` again.
- kdeps installs `pythonPackages` with `uv pip install`, so the computer needs [uv](/workflow/resources/python#install-uv). It skips packages that are already installed.
- kdeps installs `osPackages` with the system package manager that it finds (apk on Alpine, apt-get on Debian/Ubuntu, brew on macOS). apt-get and apk need kdeps to run as root. If kdeps finds no supported package manager, it logs a warning and continues.
- `commands` run in order after package installs. A non-zero exit terminates setup with an error. They start in the working directory; `$COMPONENT_DIR` is the folder of the component. Expressions do not work in them. When the component has `pythonPackages`, `python`, `python3` and `pip` in a command are the ones of the environment that has those packages, so `python3 -c "import nltk"` works.

### `teardown` block

```yaml
# components/my-component/component.yaml (a part)
teardown:
  commands:           # Shell commands run after component resources finish
    - "rm -rf /tmp/mycomponent-*"
```

**Behaviour:**
- `teardown.commands` run after every invocation of the component (not cached). `$COMPONENT_DIR` works here too.
- kdeps logs errors in teardown commands as warnings. They do not stop the run. Teardown is best-effort.

### Deprecated: top-level `pythonPackages`

Do not use the top-level `pythonPackages:` field on `Component`. It is deprecated. For new components, use `setup.pythonPackages:`.

## Interface and inputs

The `interface` section defines the component's public contract. Inputs behave like function arguments:

```yaml
# components/my-component/component.yaml (a part)
interface:
  inputs:
    - name: user_query
      type: string
      required: true
    - name: temperature
      type: number
      required: false
      default: 0.7
```

Write the inputs that people use most first. Of a component with more than 7 inputs, `kdeps add`, `kdeps explain` and `kdeps info` show each input that a call must set, each input with a `suggest:` value, and the first others until there are 5. They only name the rest (after 3.50.0).

`type` is one of `string`, `integer`, `number`, `boolean`, `array`, `object`. Before the component runs, kdeps converts each `with:` value to its declared type:

| Value in `with:` | What the component gets |
|---|---|
| `limit: 3`, `dry_run: true` | The number `3`, the boolean `true` |
| A list or a map | The list or map. Strings inside are interpolated |
| <span v-pre>`tags: "{{ get('tags') }}"`</span>, one expression that gives a list or a map | The list or map. A `string` input gets it as JSON text |
| JSON text for an `array` or `object` input | The list or map in the text |
| An expression with no value, such as a request field that the caller left out | The `default:` of the input, or nothing. A `required` input without a default is an error |
| Text that does not fit the type, such as `limit: many` | `kdeps validate` gives a warning. The run passes the text with no change, and the component or tool then rejects it |

Inside component resources, reference inputs with `input()`:

```yaml
# component.yaml
resources:
  - actionId: greet
    name: Greet
    chat:
      context:
        prompt: "{{ input('message') }}"
```

An input that the caller did not set has no value: `input('x') == ''` is true. kdeps does not read a request field of the same name in its place.

## Input validation

When a resource calls a component, kdeps validates `with:` against the interface:

| Condition | Behaviour |
|---|---|
| Required input omitted, no default | Error - validation fails |
| No input of a `requireOneOf` group set (an empty string is not set) | Error - validation fails and names the group |
| Input omitted, default declared | The declared default is applied |
| Unknown key in `with:` | Warning logged; key is ignored |
| Scalar declared `integer`, `number` or `boolean` | Converted to that type before the component runs |

`kdeps validate` finds these mistakes before a run. On a project it checks each call and the components in `components/`; on the folder of a component it checks that component alone:

```bash
kdeps validate                      # the project
kdeps validate components/greeter   # one component
```

It also finds an `input()` or `get()` that reads no input of the component, a `default:` or a `with:` value that does not fit the type, a `targetActionId` that names no resource, two resources with one `actionId`, and a `version:` that is not the one of the component. A value of the wrong type is a warning, not an error.

## Input scoping

kdeps puts inputs from `with:` under two scoped keys. As a result, you can call the same component two times with different inputs:

| Key pattern | Example |
|---|---|
| `<callerActionId>.<inputName>` | `fetch-cv.url` |
| `<componentName>.<inputName>` | `web_scraper.url` |

## Accessing component output

After `component:` runs, kdeps stores the results under the `actionId` of the caller resource:

<div v-pre>

```yaml
# resources/fetch.yaml
actionId: fetch-article
name: Fetch Article
component:
  name: web_scraper
  with:
    url: "https://example.com/article"
```

```yaml
# resources/summarize.yaml
actionId: summarize
name: Summarize
flow:
  requires: [fetch-article]
chat:
  context:
    prompt: "Summarize: {{ get('fetch-article').content }}"
```

</div>

## Calling the same component twice

The scope of inputs is the `actionId` of the caller. As a result, the same component operates with different configurations:

<div v-pre>

```yaml
# resources/fetch-jd.yaml
actionId: fetch-jd
name: Fetch Job Description
component:
  name: web_scraper
  with:
    url: "{{ get('jd_url') }}"
```

```yaml
# resources/fetch-company.yaml
actionId: fetch-company
name: Fetch Company Page
component:
  name: web_scraper
  with:
    url: "{{ get('company_url') }}"
```

</div>

`get('fetch-jd')` and `get('fetch-company')` are independent.

## A call that fails

When a resource of the component fails, the resource that calls it fails. An `apiResponse` with `success: false` does the same. Its `statusCode` and message are then those of the failed step:

```yaml
# components/find-order/component.yaml (resources, abridged)
resources:
  - actionId: notFound
    validations:
      skip: ["input('id') != ''"]
    apiResponse:
      success: false
      statusCode: 404
      response: {error: no such order}
```

To go on after a failure, set [`flow.onError`](/reference/workflow/error-handling) on the resource that calls the component. Components can call each other. When they do that more than 32 calls deep, the call fails: give a `component:` step in the circle a `validations.skip` condition.

## Resources

You can define component resources inline in `component.yaml` or in a `resources/` subdirectory. A call runs the inline ones first, then the files by name. A resource with `requires:` runs after the ones it names. The `actionId` must be unique in the full workflow. Components cannot contain `deploy` (the `settings` of a workflow).

## Files of a component

A component can have scripts, prompts and data next to its `component.yaml`. `kdeps build --to package` puts them in the archive.

<div v-pre>

```
components/price/
├── component.yaml
├── scripts/price.py
└── data/rates.csv
```

```yaml
# components/price/component.yaml (resources, abridged)
resources:
  - actionId: rates
    component:
      name: python
      with:
        scriptFile: scripts/price.py      # found in the folder of the component
        args: ["{{ componentDir() }}/data/rates.csv"]
  - actionId: words
    exec:
      command: "wc -l \"{{ componentDir() }}/data/rates.csv\""
```

</div>

- `file()`, `scriptFile`, the files of a `chat` and the file inputs of the kdeps components look for a relative path in the working directory, then in the project folder, then in the folder of the component.
- A command starts in the working directory, not in the folder of the component. [`componentDir()`](/reference/expression-functions#componentdir) gives the full path of the component's folder.
- The commands of `setup` and `teardown` read the same path from the variable `COMPONENT_DIR`.

## Auto-discovery

At parse time, kdeps scans for `components/<name>/component.yaml` files in the same directory as the workflow. kdeps loads the resources of each component. They run only when a `component:` step calls the component.

- You do not declare them in `workflow.yaml`
- A component can have its own `components/` folder. kdeps loads those components too, so a component brings the ones that it calls along when you share it. When the project has a component of the same name, the project's one is used

### Names of steps {#resolution-order}

The steps of a component are apart from the steps of the project. A step of a component can have the same `actionId` as a step of the project: `kdeps validate` accepts it. Two steps of the project with one `actionId` are an error (`duplicate actionID`).

## Installing from the registry

```bash
kdeps search --type component                 # the components of the registries
kdeps install acme/tools/translate            # from a registry on GitHub
kdeps install acme/translate                  # from a public GitHub repository
kdeps install ./translate-1.0.0.komponent     # from a file
```

In a project folder, kdeps puts the component in `components/`. In any other folder it goes to `~/.kdeps/components`. Workflows find both. The install prints a step that calls the component, with all its inputs; `kdeps info translate` prints it again.

```bash
kdeps list                  # installed components, with their versions
kdeps upgrade translate     # the newest version
kdeps uninstall translate
```

## Components as LLM tools

To give installed components to the LLM as tools, use `tools.components` on `chat:` resources:

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "Research {{ get('q') }} and summarize."
  tools:
    components:
      - web_scraper
      - web_search
```

The component's `interface.inputs` become the tool's parameter schema. Rules:
- If `tools.components` is not set or is empty, kdeps registers no components (default).
- kdeps installs its own components (`web_search`, `calculator`, ...) on first use. A name that no component has is an error in `kdeps validate`.
- The model's arguments are the component's `with:` values. kdeps does not evaluate expressions in them.
- A chat with [`loop:`](/reference/resources/llm#your-own-tools-in-a-loop) takes component names in `tools.components` and in `loop.tools`.
- Explicit `tools.list` entries take precedence over `tools.components` entries.
- The schema does not mark an input with a declared `default` as required. The model can omit it, and the runtime applies the default.

| Priority | Source |
|---|---|
| 1 (highest) | The entries of `tools.list` |
| 2 | `tools.components` allowlist |

## Packaging (.komponent)

Create a portable `.komponent` archive:

```bash
kdeps build --to package ./my-component
# Output: my-component-1.0.0.komponent
```

Archive contents:
```
my-component-1.0.0.komponent
├── component.yaml
├── resources/
├── template.html
└── (other data files, scripts, etc.)
```

## Environment variable auto-derivation

When a component executes, kdeps first looks for a component-scoped env var. If it does not find one, it uses the plain name:

```
{COMPONENT_NAME_UPPER}_{VAR_NAME}
```

| Component name | `env('OPENAI_API_KEY')` checks first | then falls back to |
|---|---|---|
| `web_scraper` | `WEB_SCRAPER_OPENAI_API_KEY` | `OPENAI_API_KEY` |
| `my-bot` | `MY_BOT_TELEGRAM_TOKEN` | `TELEGRAM_TOKEN` |

### `.env` file support

Components auto-load a `.env` file from their directory as a lowest-priority fallback. Resolution order:

1. `{COMPONENT_PREFIX}_{VAR}` in the process env (scoped override)
2. Plain `{VAR}` in the process env
3. Value from the `.env` of the project or the agency
4. Value from the component's `.env` file

The scoped name works in the shell only. In the `.env` of the component, write the plain name.

`kdeps validate`, `kdeps test` and `kdeps env` look in the same places for a variable that a component reads. With kdeps 3.47.0 and older, they report a variable that is only in the `.env` of the component, or only under the scoped name, as missing, although `kdeps run` finds it. There, run `kdeps validate --skip-env`.

```
components/
  web_scraper/
    component.yaml
    .env            <- auto-loaded when web_scraper runs
```

Example `.env`:
```bash
OPENAI_API_KEY=sk-my-key
TIMEOUT=30
```

kdeps only reads a component's `.env`. It never creates or writes files in a component folder. The file holds keys, so keep it out of git (`echo '.env' >> .gitignore`).

## Example: greeter component

**`components/greeter/component.yaml`**

<div v-pre>

```yaml
# components/greeter/component.yaml
apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: greeter
  version: "1.0.0"
  targetActionId: greet
interface:
  inputs:
    - name: message
      type: string
      required: true
      description: Greeting message
    - name: recipient
      type: string
      required: false
      default: "World"
resources:
  - actionId: greet
    name: Greet
    exec:
      command: "echo '{{ input('message') }}, {{ input('recipient') }}!'"
```

</div>

**Workflow resource calling the component:**

```yaml
# resources/main.yaml
actionId: main
name: Call Greeter
component:
  name: greeter
  with:
    message: "Hello"
    recipient: "kdeps"
```

## Best practices

1. **Keep components focused**: single responsibility per component
2. **Version your components**: use semantic versioning in `version`
3. **Document inputs**: provide clear `description` fields
4. **Set targetActionId**: name the resource whose output the caller gets. All resources of the component still run
5. **Avoid actionId collisions**: prefix with component name
6. **Test in isolation**: run `kdeps validate` and [`kdeps test`](/reference/workflow/testing#test-a-component) on its folder before you use it in workflows
7. **Minimize env vars**: declare all required environment dependencies. Let auto-derivation detect them

## See also

- [Components overview](/agencies/components) - what components are and when to use them
- [Agencies](/agencies/) - agent-to-agent call pattern
- [Expression functions reference](/reference/expression-functions) - `get()`, `env()`
- [CLI: registry commands](/reference/registry/cli) - install, list, uninstall components
