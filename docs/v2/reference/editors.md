---
title: Set up your editor
description: Let VS Code, Cursor, Neovim, Helix or a JetBrains editor complete the keys of a kdeps file, mark each mistake while you type, and repair it with a quick fix.
searchWords: editor vs code vscode extension plugin cursor windsurf neovim helix jetbrains autocomplete yaml completion intellisense lint linter language server lsp schema quick fix light bulb squiggle mark mistakes
---

# Set up your editor

An editor can find your mistakes before you run the agent. It completes the keys of a kdeps file, shows what each key does, marks a mistake while you type, and repairs many of them with a [quick fix](#quick-fix).

In VS Code, this takes two steps:

1. Install the [YAML extension](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml) of Red Hat. It completes the keys and describes them.
2. Run this command one time. It marks [every mistake](#every-mistake-while-you-type) that `kdeps validate` finds:

```bash
kdeps lsp --vscode        # or --vscode=cursor, codium, windsurf
```

Then open the folder of your project. To try it, write `get('llm').modl` in `resources/response.yaml`: the editor marks it and offers `Change to get('llm').model`.

For another editor, see [Neovim](#neovim), [Helix](#helix) and [the rest](#other-editors).

## VS Code

The YAML extension needs no settings: the files that `kdeps new` and `kdeps add` write name their schema in the first line.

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
- What a component gives, when the mouse is on `with:` of its step: the fields of the result and how a later step reads one, such as `get('ID').body`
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

A component that the schema does not know is not a mistake for the schema. `kdeps validate` checks it, and [`kdeps lsp`](#every-mistake-while-you-type) shows its result in the editor.

## Every mistake while you type

The schema looks at one file, and it does not read expressions. [`kdeps validate`](/reference/cli-dev#kdeps-validate) looks at the whole project: a field that a step does not give, a step that is gone, the names in `flow.requires`, routes, and more. `kdeps lsp` shows these mistakes in the editor while you type, on the line of each one. It checks the text that is in the editor, saved or not.

```yaml
model: get('llm').modl     # the output of the chat step llm has no field modl; did you mean get('llm').model?
```

`kdeps lsp` is a language server. The editor starts it, so you name it one time. Use it together with the YAML language server, which gives completion and descriptions.

### Quick fix

A mistake whose message ends with "did you mean" has a quick fix: the editor writes the proposed text for you. The mark is under the text that changes.

```yaml
model: get('llm').modl     # quick fix: Change to get('llm').model
```

| Editor | How |
|---|---|
| VS Code, Cursor, VSCodium, Windsurf | The cursor on the mark, then `Ctrl+.` (`Cmd+.` on a Mac), or click the light bulb |
| Neovim | The cursor on the mark, then `gra`, or `:lua vim.lsp.buf.code_action()` |
| Helix | The cursor on the mark, then `Space` `a` |
| Other editors | The command for a code action of the language server |

The quick fix is for a typo of a name that kdeps knows: a step, a field of a result, a key, a function, an input of a component, a value of a list. It changes the one place of the mark, and the file is not saved.

A line that is missing has a quick fix too. The mark is at the text that needs the line, and the editor adds the line where it belongs:

| The mistake | The quick fix |
|---|---|
| A step reads `get('llm')` and does not require `llm` | `Add llm to flow.requires` adds `- llm` to the list. With no list, it writes `flow:` and `requires:` below the `name` of the step. |
| A component does not get an input that it needs | `Add url: "" to with` adds the input with an empty value, as `kdeps add` does. Then write your value. |

There is no quick fix when kdeps cannot be certain of the place, as in a file that a template changes or a value that comes from a YAML alias.

### Go to a step

Put the cursor on the name of a step: in `get('llm')`, in `requires:`, in `targetActionId`, in a test.

| You want to | VS Code | Neovim | Helix |
|---|---|---|---|
| Go to the step | `F12` | `:lua vim.lsp.buf.definition()` | `g` `d` |
| See each line that names it | `Shift+F12` | `grr` | `g` `r` |
| See what it does, when it runs and who reads it | The mouse on the name | `K` | `Space` `k` |

After `get('` and in a `requires:` list, the editor offers the names of the steps of the project. In a terminal, [`kdeps map`](/workflow/see-the-steps) shows the same.

### VS Code, Cursor, VSCodium, Windsurf

```bash
kdeps lsp --vscode            # VS Code
kdeps lsp --vscode=cursor     # or: codium, windsurf, code-insiders
```

The command adds a small extension to the editor from a file. The extension is in no marketplace. It starts `kdeps lsp` for a folder that has a `workflow.yaml`, an `agency.yaml` or a `component.yaml`. The mistakes are in the **Problems** list, with `kdeps` after each.

If the editor says that it cannot start kdeps, give the whole path of the program in the setting `kdeps.path`. Run the command again after you install a new kdeps, to get the extension of that version.

### Neovim

Neovim 0.11 or later, in `init.lua`:

```lua
vim.lsp.config('kdeps', {
  cmd = { 'kdeps', 'lsp' },
  filetypes = { 'yaml' },
  root_markers = { 'agency.yaml', 'workflow.yaml', 'component.yaml' },
})
vim.lsp.enable('kdeps')
```

### Helix

In `~/.config/helix/languages.toml`:

```toml
[language-server.kdeps]
command = "kdeps"
args = ["lsp"]

[[language]]
name = "yaml"
language-servers = ["yaml-language-server", "kdeps"]
```

### Other editors

Each editor that can start a language server can use `kdeps lsp`: Sublime Text with the LSP package, Emacs with eglot or lsp-mode, a JetBrains editor with LSP4IJ. Give it these values:

| Value | Set it to |
|---|---|
| Command | `kdeps lsp` (it reads the standard input and writes the standard output) |
| Files | YAML |
| Folder of the project | The folder that has `workflow.yaml`, `agency.yaml` or `component.yaml` |

### What it checks

- The project of the file: the agency above it, else the workflow above it, else its component. A YAML file of no project gets no marks.
- Each change, after you stop for a moment. A mistake that kdeps cannot place on a line is at the top of `workflow.yaml`.
- A value that this computer does not have, such as an API key, is a warning and not an error, as with `kdeps validate --skip-env`.
- `kdeps lsp` gives the marks, the quick fixes and the names of the steps. It writes no file: a quick fix changes the text in the editor. It does not run the project.

### With no language server

Each mistake of `kdeps validate` starts with its place, `file:line:column`, so an editor can jump to it. To have them in the Problems list of VS Code with no extension, save this as `.vscode/tasks.json` and run the task with **Terminal > Run Build Task**:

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
