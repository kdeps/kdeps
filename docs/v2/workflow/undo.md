---
description: A change broke your agent, and you want the version that worked. kdeps keeps a version of the files at each change, and kdeps undo goes back to one. You do not need git.
searchWords: undo redo go back revert restore rollback previous version earlier version history of a project versions checkpoint snapshot save a version agent stopped working after a change it worked before broke my workflow deleted a step by mistake get a file back no git diff what changed I made a mistake start over start again reset my project recover restore a deleted file it worked yesterday broke broken
---

# Go back after a change

Your agent worked. You changed a prompt, a step or the model, and now it does not. `kdeps undo` takes back the last change:

```bash
kdeps undo
```

```text
The project is in version 3 (10:42:03, kdeps add chat summarize) again:
  changed  resources/llm.yaml
Changed your mind: kdeps undo --redo
```

Run it again to take back the change before that one. You do not need git, and you do not save anything yourself. While `kdeps run --dev` runs, it loads the version that came back.

To go back to an older version of kdeps itself, see [Installation](/start/installation).

| You want to | Do this |
| :--- | :--- |
| Take back the last change | `kdeps undo` |
| See first what it would change | `kdeps undo --dry-run` |
| Go to the last version that worked | [`kdeps undo --working`](#go-to-the-last-version-that-worked) |
| See all versions, and what changed since one | [`kdeps history`](#see-the-versions) |
| Get one file back | [`kdeps undo --file resources/llm.yaml`](#get-one-file-back) |
| Give a good version a name before you try something | [`kdeps history --save "good answers"`](#name-a-good-version) |
| Go forward again | `kdeps undo --redo` |

## When kdeps keeps a version

- `kdeps new` keeps the first one.
- `kdeps run --dev` keeps one each time it loads a file that you saved. When you change a script or a prompt file, it keeps one at the next request.
- `kdeps add`, `copy` (a step), `rename` (a step), `remove`, `model` and `validate --fix` keep the project before and after their change. They print `Take it back: kdeps undo`.
- `kdeps test`, `kdeps undo` and `kdeps history` keep the project as it is at that time.

A project that did not change gets no new version. `kdeps run` without `--dev` keeps none.

## Go to the last version that worked

kdeps notes which version answered a request of `kdeps run --dev`, and which one passed `kdeps test`. After an hour of changes, go to the last one that did:

```bash
kdeps undo --working
```

When you save a file that does not load, `kdeps run --dev` prints the error and how to go back:

```text
  Reload failed: resources/answer.yaml:2:8: flow: Additional property requirs is not allowed; did you mean "requires"?
  Still serving the last version that loaded. Fix the file and save; kdeps reloads it.
    Go back to the version of 10:42:03, which loaded: kdeps undo
```

An answer can be wrong also when no step failed. kdeps cannot see that, so [write a test](/workflow/testing) for the answers that matter.

## See the versions

```bash
kdeps history
```

```text
* 5  11:03:40  resources/llm.yaml, total.py  a request failed
  4  10:51:12  "good answers": resources/llm.yaml  tests passed, answered
  3  10:42:03  kdeps add chat summarize
  2  10:40:31  resources/llm.yaml            answered
  1  10:39:58  kdeps new

Take back the last change: kdeps undo
What changed since a version: kdeps history VERSION
```

`*` is the version that the project is in. A line has the command that made the version, or the files that you changed.

With a number, kdeps shows each line that is different now. `-` is a line of that version, and `+` is a line of the project now:

```bash
kdeps history 4
kdeps undo 4       # go to it
```

If `kdeps undo` says `Nothing is different from version 5` and does not go back, name the version: `kdeps undo 3`. In kdeps 3.50.0, this can occur when a step read a text such as `notes.txt` before the change and does not read it now. It is corrected after 3.50.0.

A number stays with its version, and kdeps does not use it again. `kdeps history --json` is for a script (after 3.50.0; in 3.50.0 it is `--format` with the value `json`).

## Get one file back

```bash
kdeps undo --file resources/llm.yaml     # as it was before its last change
kdeps undo 2 --file resources/llm.yaml   # as it was in version 2
```

The other files stay as they are. This also gets back a step that you deleted.

## Name a good version

Before you try something large, give the project as it is now a name:

```bash
kdeps history --save "good answers"
```

Later, go back to it with `kdeps undo "good answers"`. kdeps does not delete a version with a name.

## What it changes, and what it does not

`kdeps undo` changes the files that make the agent:

- YAML files, `.j2` templates, scripts (such as `.py`, `.sh`, `.js`, `.sql`), and HTML and CSS pages, in each folder of the project.
- All files in `resources/`, `components/`, `evals/`, `prompts/`, `templates/`, `skills/`, `scripts/` and `public/`.
- A `.md` or `.txt` file that an expression reads, such as `file('notes/system.md')`.

It does not change:

- `.env`, and other files whose name starts with a dot. Keys do not go into a version.
- Databases, and data files such as `.csv`, `.json` and `.pdf` in other folders. An agent can write those.
- A file of more than 1 MB. `kdeps undo` names it.
- Folders such as `.git`, `node_modules` and `venv`.
- What a step did in another place. An email that the agent sent stays sent.

An agency has one history for all its agents.

Nothing is lost: before it goes back, `kdeps undo` keeps the project as it is now. `kdeps undo --redo` brings that back.

## Where the versions are

They are in `~/.kdeps/projects` on this computer, not in the project, and only you can read them. kdeps keeps the last 100 versions of a project, each version with a name, and the last one that worked.

- To delete them, run `kdeps clean versions`.
- To keep none, set `KDEPS_KEEP_VERSIONS=false`.
- If you move or rename the folder of the project, its history starts again.

This is for your own changes on one computer. To share a project, or to keep its history for years, use git: see [Work in a team](/workflow/teams). `kdeps undo` does not touch git, and git does not see the versions.

## See also

- [Debug on your computer](/workflow/debug) - find the step that fails, before you go back
- [Find the better model or prompt](/workflow/compare-models) - two versions next to each other
- [`kdeps undo`](/reference/cli-dev#kdeps-undo) and [`kdeps history`](/reference/cli-dev#kdeps-history) - all flags
