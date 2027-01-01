# Editors

An editor can complete the keys of a kdeps file, show what each key does, and mark a mistake while you type.

## VS Code

Install the [YAML extension](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml) of Red Hat. That is all: the files that `kdeps new` and `kdeps add` write name their schema in the first line.

```yaml
# yaml-language-server: $schema=https://kdeps.com/schemas/v1/resource.json
actionId: fetch
component:
  name: http_request     # Ctrl+Space lists the components
  with:
    url: https://example.com   # and the inputs of the one you chose
```

You get:

- Completion of every key, and of the values of keys such as `flow.onError.action`
- The names of the components of kdeps, and the inputs of each
- The names of the models that run on your computer
- A description when the mouse is on a key
- What a component gives, when the mouse is on `with:` of its step: the fields of the result and how a later step reads one, such as `get('ID').body` (with the schemas of a kdeps release after 3.47.0)
- A mark at a key that kdeps does not read, and at an input that a component needs and does not get

Files that you made before have no such line. Add the one for the kind of file:

| File | First line |
|---|---|
| `workflow.yaml` | `# yaml-language-server: $schema=https://kdeps.com/schemas/v1/workflow.json` |
| `resources/*.yaml` | `# yaml-language-server: $schema=https://kdeps.com/schemas/v1/resource.json` |
| `component.yaml` | `# yaml-language-server: $schema=https://kdeps.com/schemas/v1/component.json` |
| `agency.yaml` | `# yaml-language-server: $schema=https://kdeps.com/schemas/v1/agency.json` |
| `evals/*.yaml` | `# yaml-language-server: $schema=https://kdeps.com/schemas/v1/evals.json` |

Or name the schemas one time for the whole project, in `.vscode/settings.json`:

```json
{
  "yaml.schemas": {
    "https://kdeps.com/schemas/v1/workflow.json": "workflow.yaml",
    "https://kdeps.com/schemas/v1/resource.json": "resources/*.yaml",
    "https://kdeps.com/schemas/v1/component.json": "component.yaml",
    "https://kdeps.com/schemas/v1/agency.json": "agency.yaml",
    "https://kdeps.com/schemas/v1/evals.json": "evals/*.yaml"
  }
}
```

## Other editors

The first line works in every editor that uses the [YAML language server](https://github.com/redhat-developer/yaml-language-server), such as Neovim, Helix, Zed, Emacs and Sublime Text. In a JetBrains editor, add the addresses above in **Settings > Languages & Frameworks > Schemas and DTDs > JSON Schema Mappings**.

## Your own components, or no network

`kdeps schema` writes the schemas on your computer. They also have the components in the `components/` folder of your project, with their inputs:

```bash
kdeps schema --output .kdeps-schema   # one file for each kind
kdeps schema resource                 # print one
```

Then use the path in place of the address, for example `# yaml-language-server: $schema=../.kdeps-schema/resource.json` in a file of `resources/`. Run the command again when you change the inputs of a component.

A component that the schema does not know is not a mistake in the editor. `kdeps validate` checks it.

## Every mistake at once

The editor looks at one file. [`kdeps validate`](/reference/cli-dev#kdeps-validate) looks at the whole project: the names in `flow.requires`, expressions, routes, and more. Each mistake starts with its place, `file:line:column`, so an editor can jump to it.

To have them in the Problems list of VS Code, save this as `.vscode/tasks.json` and run the task with **Terminal > Run Build Task**:

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "kdeps validate",
      "type": "shell",
      "command": "kdeps validate",
      "group": { "kind": "build", "isDefault": true },
      "problemMatcher": {
        "owner": "kdeps",
        "fileLocation": ["autoDetect", "${workspaceFolder}"],
        "pattern": {
          "regexp": "^\\s*(?:Error: )?(?:(warning): )?(.+?\\.ya?ml):(\\d+)(?::(\\d+))?: (.*)$",
          "severity": 1, "file": 2, "line": 3, "column": 4, "message": 5
        }
      }
    }
  ]
}
```

While you work on an agent, `kdeps run --dev` does the same check at each save.

## In a terminal

[`kdeps explain`](/reference/cli-dev#kdeps-explain) shows the same descriptions with no editor: `kdeps explain chat.loop` says what a key does and lists the keys below it, `kdeps explain timeout` finds a key by a word, and `kdeps explain http_request` shows the inputs of a component. The [key list](/reference/key-list) has every key on one page.

## Coding agents

A coding agent (Claude Code, Cursor, Codex) can read the same descriptions. [`kdeps explain chat.loop`](/reference/cli-dev#kdeps-explain) says what a key does and lists the keys below it, `kdeps explain --json` prints every key, `kdeps schema resource` prints the JSON Schema of a step, and `kdeps validate --format json` gives it the mistakes with their lines. The `AGENTS.md` that `kdeps new` writes tells it so. See [AI-assisted authoring](/reference/ai-assisted-authoring).
