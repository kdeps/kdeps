# File component reference

This page lists every field and option. The [overview](/workflow/resources/file) shows what it does and a first example.


The `file` component runs one filesystem operation (read, write, patch, list, delete, exists, mkdir, copy, move, append) and returns a structured result: content and lines, entry lists, flags. It is a YAML component from the `components` asset set. Call it with a `component:` resource, no install step. The operations are the kdeps API's `file_ops` tool. The component only POSTs the arguments.

## Where it runs

The workflow runs this resource as a step.

## Requirements

[Python 3](/workflow/programs#python) on the computer that runs kdeps. The operations are the `file_ops` tool. This tool is a `python:` block in `tools/file_ops.yaml`. The kdeps API serves it in the kdeps process. The component makes one call and returns the result. First, kdeps checks `path` and `source` against `KDEPS_WORKSPACE_ROOT` and the root-directory guard. kdeps permits paths under `~/.kdeps` and `/tmp`.

With no `KDEPS_WORKSPACE_ROOT`, a step reads and writes each path that the user of kdeps can, also `~/.kdeps/config.yaml` and files in `/etc`. Do not take `path` from a request. On a server, set `KDEPS_WORKSPACE_ROOT` to the folder that the steps can use: a path outside it then fails with `escapes workspace root`.

## Basic usage

<div v-pre>

```yaml
# resources/read.yaml
actionId: readConfig
name: Read Configuration
component:
  name: file                   # from the components asset set; a components/file/ of your own wins
  with:
    operation: read
    path: config.json          # relative: the working directory, else the project folder
```

```yaml
# resources/write.yaml
actionId: writeReport
name: Write Report
flow:
  requires: [readConfig]
component:
  name: file
  with:
    operation: write
    path: out/report.txt       # parent directories are created
    content: "{{ get('readConfig').content }}"
    backup: true               # an existing out/report.txt is copied to out/report.txt.bak first
```

</div>

## Inputs

| Input | Operation | Description |
|---|---|---|
| `operation` | all | `read`, `write`, `patch`, `list`, `delete`, `exists`, `mkdir`, `copy`, `move`, `append` (required) |
| `path` | all | Target file or directory; the destination for `copy` and `move`. `~/` is your home folder |
| `source` | copy, move | Source path |
| `content` | write, append | Text to write or append |
| `patch` | patch | Unified diff to apply |
| `encoding` | read, write, append | `text` (default, UTF-8), `base64` (read), or the name of an encoding: `shift_jis`, `windows-1251`, or `utf-8-sig` for a CSV file that Excel opens. See [Work in any language](/workflow/languages) |
| `pattern` | list | Glob on entry names, e.g. `*.go` (case-sensitive) |
| `recursive` | list | Walk subdirectories |
| `backup` | write, patch | Copy the existing file to `<path>.bak` first. Default `false`: `write` replaces a file that is there with no copy. There is one `.bak` file: the next backup replaces it |
| `dryRun` | write, patch, delete, mkdir, copy, move, append | Report what would happen, change nothing |
| `mode` | write, mkdir | Octal permissions; default `0644` (write), `0755` (mkdir) |
| `appendNewline` | write, append | End the content with a newline |

## Output

Every result has `success` plus the operation's fields. A failing operation (missing file, patch that does not apply, missing required input) fails the resource with a `file component: ...` error. Two operations report instead of failing: `delete` of a missing path returns `deleted: false, reason: not_found`, and `exists` returns `success: false` when the path is missing.

| Operation | Fields |
|---|---|
| `read` | `content`, `encoding`, `path`, `exists`, `binary`, `size` (bytes), `lines` |
| `write` | `path`, `size`, `written`, `mode`, `exists` (before the write), `backup`, `backupPath` |
| `patch` | `path`, `patched`, `patchLines` |
| `list` | `path`, `entries` (`name`, `path`, `isDir`, `size`, `mode`, `modTime`), `count` |
| `delete` | `path`, `deleted`. A `path` that is a folder is deleted with all that is in it |
| `exists` | `exists`, `path`, and when it exists `isDir`, `size`, `mode`, `modTime` |
| `mkdir` | `path`, `created`, `mode` |
| `copy` | `source`, `dest`, `copied` |
| `move` | `source`, `dest`, `moved` |
| `append` | `path`, `appended`, `size` |

A dry run returns `dryRun: true` and the flag (`written`, `patched`, `deleted`, ...) as `false`.

```json
{
  "success": true,
  "content": "line1\nline2\n",
  "encoding": "text",
  "path": "notes.txt",
  "exists": true,
  "binary": false,
  "size": 12,
  "lines": ["line1", "line2", ""]
}
```

`write`, `append`, `copy`, and `move` make the parent folders that are missing. `binary: true` says that the file is not text (an image, a PDF): read it with `encoding: base64`.

`modTime` is ISO 8601 with the local offset, e.g. `2026-10-14T10:00:00+02:00`.

## Patch

`patch` applies a unified diff: `@@ -N,M +N,M @@` hunk headers, context lines (` `), removals (`-`), additions (`+`). A context or removed line that does not match the file fails the resource and leaves the file unchanged.

<div v-pre>

```yaml
# resources/fix.yaml
actionId: applyFix
name: Apply the fix
flow:
  requires: [suggestFix]
component:
  name: file
  with:
    operation: patch
    path: main.go
    patch: "{{ get('suggestFix').patch }}"   # the diff an LLM step produced
    backup: true                                # main.go.bak keeps the original
    dryRun: false                               # true: check the patch applies, write nothing
```

</div>

## List

```yaml
# resources/list.yaml
actionId: goFiles
name: List Go files
component:
  name: file
  with:
    operation: list
    path: src
    pattern: "*.go"            # matched against entry names, not full paths
    recursive: true            # entries from every subdirectory, sorted by path
```

Listing a file (not a directory) returns one entry for it.

## Errors

| Error | Cause |
|---|---|
| `file: path is required for read operation` (and the other operations) | `path` is empty |
| `file: source is required for copy operation` | `source` is empty for copy or move |
| `file: patch failed: patch context mismatch: ...` | The diff does not match the file |
| `file: cannot access path: ...` | `list` on a path that does not exist |
| `file: source does not exist: ...` | `move` from a missing path |
| `file: unsupported operation 'x'` | `operation` is not one of the ten |

## How it is built

```text
component: file -> POST /apis/tools.kdeps.io/v1/tools/file_ops/call -> {success, ...operation fields}
```

One `httpClient` POST carrying all twelve inputs to the `file_ops` tool, then an `interface.output` that decodes the tool's JSON body. The tool does each operation with the Python standard library (`os`, `shutil`) and returns the same fields. Copy `components/file/` into your project to change an input default. Copy `tools/file_ops.yaml` to `~/.kdeps/tools/` to change the operations themselves.

## See also

- [exec component](/workflow/resources/exec) - shell commands
- [Python resource](/workflow/resources/python) - complex data processing
- [Git component](/workflow/resources/git) - version control operations
