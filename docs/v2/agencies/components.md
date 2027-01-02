# Components

A component is a ready-made step that you call by name. Some come with kdeps, some come from other people (`kdeps install`), and you can build your own in a `components/` directory.

A resource calls a component with `component:`.

## Overview

A component puts resources, configuration, and dependencies into one package. Components are sub-workflows that you can call. Call them with `component:` from a resource, and give typed inputs with `with:`. You get structured output.

## Types of components

### Components that you do not write

- **Components that kdeps ships.** More than 100, such as [ocr](/workflow/resources/ocr), [transcribe](/workflow/resources/transcribe), [speech](/workflow/resources/speak), [image](/workflow/resources/image), [git](/workflow/resources/git), [file](/workflow/resources/file), [email](/workflow/resources/email) and [sql](/workflow/resources/sql). `kdeps list components` shows them, and [Find a component](/workflow/components) sorts them by task.
  - They need no install. They are in the `components` asset set, and kdeps downloads one the first time a workflow calls it.
  - A shipped component loads only when the workflow has no component of that name itself.
  - `web_search` and `web_scraper` are components and also tools of a model.
- **Components of other people.** Install one [from a registry, GitHub or a file](/reference/agencies/component-reference#installing-from-the-registry):

```bash
kdeps install acme/translate
kdeps add translate             # in a project folder: adds it as a step (after 3.50.0)
```

Call either kind with `component:`:

```yaml
# resources/component-resource.yaml
component:
  name: web_scraper
  with:
    url: "https://example.com"
```

### Custom components (user-defined)

Components you build: a `component.yaml` manifest plus resources in a `components/<name>/` directory. Auto-discovered at run time - no changes to `workflow.yaml` needed.

```
my-workflow/
├── workflow.yaml
└── components/                  <- auto-discovered
    └── greeter/
        ├── component.yaml       <- component manifest
        └── resources/           <- component-specific resources
```

## How components work

1. Put a `component.yaml` in `components/<name>/`, or install a component with `kdeps install`
   - `kdeps add PATH` in the project copies a component folder there and adds a step that calls it
   - A component that is one call of a web service, a program or a script can be a `tool.yaml` in place of a `component.yaml`: see [Your own connector](/reference/resources/connectors#your-own-connector)
2. At parse time, kdeps scans `components/` and loads all component manifests
3. kdeps loads the resources of each component. They run only when a `component:` step calls the component, and then all of them run, for each call
4. Resources call components with `component:` and typed inputs in `with:`
5. kdeps validates inputs against the `interface.inputs` declaration of the component
6. Get the component output with `get('<callerActionId>')`

### Select resources from the inputs

A component's resources run in order. kdeps skips a resource if its `skip:` condition (under `validations:`) is true. As a result, a component can select resources from its inputs. A false `check:` condition fails the call with its `error.message`:

```yaml
# components/fetch/component.yaml (resources, abridged)
resources:
  - actionId: viaAPI
    validations:
      skip:
        - "get('fetch.mode') != 'api'"     # an input is input('mode'), or get('<component>.<input>')
    httpClient: {method: GET, url: "{{ get('fetch.url') }}"}
  - actionId: viaCLI
    validations:
      skip:
        - "get('fetch.mode') != 'cli'"
    exec: {command: curl, args: ["-s", "{{ get('fetch.url') }}"]}
```

### An input that names a connection

An input whose value names a connection in `~/.kdeps/config.yaml` declares its kind with `connection:` (`search`, `sql`, `http`). `kdeps run` then asks for a missing connection before the workflow starts, as it does for a resource's `connectionName`:

```yaml
# components/my-search/component.yaml (interface, abridged)
interface:
  inputs:
    - name: connectionName
      type: string         # no required: true, so optional; a missing value is empty: input('x') == '' is true
      connection: search   # with: {connectionName: brave} -> search_connections.brave must exist
```

### The output of a component

- **With no `interface.output`,** the output is that of the resource that `metadata.targetActionId` names, or of the last resource that ran when it names none.
- **`interface.output` shapes it, and has priority.** kdeps evaluates it after the resources run. Strings are expressions, and kdeps goes through maps and lists.

As a result, the caller always gets fixed field names, for all step results:

<div v-pre>

```yaml
# components/fetch/component.yaml (interface, abridged)
interface:
  inputs:
    - {name: url, type: string, required: true}
  output:                                   # what get('<caller>') returns
    text: "{{ htmlText(output('viaAPI').body, 'article') }}"
    status: "{{ output('viaAPI').statusCode }}"
```

</div>

### Programs that a component needs

`kdeps build` installs the `osPackages` listed under `setup:` into the image. At run time the machine's package manager (apk, apt-get, brew) installs them. List the programs they provide under `provides:`. When all are already on `PATH`, no package manager runs.

```yaml
# components/my-tool/component.yaml
setup:
  osPackages: [tesseract-ocr]   # apt/apk package name, installed in images
  provides: [tesseract]         # on PATH already: skip the install
```

### What a shipped component requires

A shipped component lists what it needs from other asset sets under `requires:` in its asset header (`template.yaml`, next to `component.yaml`).

- `kdeps upgrade components/<name>` installs those first.
- Every shipped component calls kdeps API tools, so it requires each tool asset it calls.
- A component that you installed from a registry is a package: upgrade it with its name alone, `kdeps upgrade <name>`.

```yaml
# components/my-search/template.yaml
version: 1.0.0
requires:
  schemas/v1: ">=1.0.3"    # the schema that accepts connection: on an input
  tools/http_request: any  # the kdeps API tool this component calls; any version
```

A range is `any` or `>=X.Y.Z`. An empty range (`""`) fails at publish.

Components cannot contain `deploy` (no server modes, port bindings): `kdeps validate` refuses it. They are purely resource bundles.

## Calling a component

```yaml
# resources/fetch.yaml
actionId: fetch-article
name: Fetch Article
component:
  name: web_scraper
  with:
    url: "https://example.com/article"
```

After the run, get the results with `get('fetch-article')`.

## Components as LLM tools

To give installed components to the LLM as function-calling tools, use `tools.components` on a `chat:` resource. By default, kdeps registers no components. You must enable them explicitly:

```yaml
# resources/example.yaml
chat:
  model:
    name: ministral3         # a model that calls tools
  context:
    prompt: "Research {{ get('q') }} and summarize."
  tools:
    components:
      - web_scraper
      - web_search
```

The component's `interface.inputs` become the tool's parameter schema. The LLM uses this to decide when and how to call the tool. A tool call runs the component as a `component:` step does, with the model's arguments as `with:`.

## Use cases

- Pull in a pre-built capability (web scraping, search, embeddings).
  You do not write it, and a component of kdeps needs no install.
- Package logic you reuse across projects - a `component.yaml` plus a
  `components/<name>/` directory - and share it through the registry.
- Give an LLM a bounded, typed capability with a component as a tool
  through `tools.components`.

## See also

- [Components reference](/reference/agencies/component-reference) - full schema, input validation, env var auto-derivation, packaging
- [Agencies](/agencies/) - agent-to-agent call pattern
- [CLI: registry commands](/reference/registry/cli) - install, list, uninstall components
- [Glossary: component](/reference/glossary#component) - definition
