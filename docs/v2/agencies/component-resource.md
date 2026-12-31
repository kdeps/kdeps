# Component resource

The `component:` resource calls a reusable resource bundle - a component that kdeps ships (no install), a registry component installed with `kdeps install`, or a custom component in your project's `components/` directory. You pass typed inputs in `with:`, the component's resources run, and its result comes back.

## Where it runs

It runs in a workflow. See [Components](/agencies/components) for registry components, custom components, and how to build one.

## Basic usage

```yaml
# resources/scrape.yaml
actionId: scrape
name: Extract Page Content
component:
  name: web_scraper             # from the components asset set
  with:
    url: "https://example.com"
```

```yaml
# resources/reply.yaml
actionId: reply
name: Send Telegram Reply
component:
  name: telegram_post           # a connector component
  with:
    path: sendMessage
    body: { chat_id: 42, text: "Hello!" }
```

## Configuration options

| Option | Description |
|---|---|
| `name` | Component name (required): a component of kdeps, an installed one, or a folder under `components/` |
| `version` | The version that the component must have. kdeps does not pick a version with it: when the `metadata.version` of the component is another one, the step fails |
| `with` | Key-value inputs passed to the component. Inside the component, `input('<key>')` reads the value of this call, so the same component can be called multiple times with different inputs in one workflow |

## Output

The output of the resource that the component names in `metadata.targetActionId`, or of its last resource. The shape changes with the component. Check the component's own documentation or `component.yaml` for its output contract.

## See also

- [Components](/agencies/components) - registry vs. custom components, how to build and publish one
- [Agent resource](/agencies/agent-resource) - call a full sibling agent instead of a component
- [Resources overview](/workflow/resources) - all resource types
