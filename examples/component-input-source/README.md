# component-input-source

A helper workflow that another agent of the same [agency](../agency/) calls with `agent:`.

It declares `sources: [api]` and has no `settings.apiServer`, so kdeps starts no HTTP server, bot listener, or file reader. All input arrives through the `params:` of the calling step.

## Structure

```
component-input-source/
├── workflow.yaml          # sources: [api], no apiServer
└── resources/
    └── transform.yaml     # transforms text via Python
```

## What It Does

Takes a `text` input and an optional `style` (`uppercase` | `lowercase` | `title`) and returns the transformed text as JSON.

## Call it from another agent

Copy this folder to `agents/` of an agency, and list it in `agency.yaml`. A step of another agent calls it:

```yaml
actionId: title
agent:
  name: component-input-source
  params:
    text: "hello world"
    style: title
```

Then a later step reads the result:
```yaml
"{{ output('title') }}"  # {"original":"hello world","style":"title","result":"Hello World"}
```

## Input Settings

```yaml
deploy:
  input:
    sources: [api]   # the only sources are api, bot and file
```

- `sources: [api]` names the input kind; the HTTP server starts only when `settings.apiServer` is set.
- With no `apiServer`, `webServer`, bot or file source, the workflow does not listen on anything; it runs when another agent calls it.
- `component:` cannot call a workflow: it needs a folder with a `component.yaml`. To make a component, see [Components](../../docs/v2/agencies/components.md).

## Validate

```bash
kdeps validate examples/component-input-source
```
