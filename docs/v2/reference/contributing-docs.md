# Contributing to kdeps docs

Add or change a page under `docs/v2/`. Read the
[style guide](./style-guide) first.

## 1. Pick one content type

A page is exactly one type. If your page answers two questions, split it.

| You want to... | Use type | Skeleton below |
| :--- | :--- | :--- |
| Explain an idea or how a subsystem works | Concept | [Concept](#concept-skeleton) |
| Build one working example end to end | Tutorial | [Tutorial](#tutorial-skeleton) |
| Give exact steps for one task the reader already understands | How-to | [How-to](#how-to-skeleton) |
| List fields, flags, functions, or values | Reference | [Reference](#reference-skeleton) |
| Get a new user to a working result fast | Quickstart | [Quickstart](#quickstart-skeleton) |
| Help a user fix a specific failure | Troubleshooting | [Troubleshooting](#troubleshooting-skeleton) |

## 2. Use the matching skeleton

### Concept skeleton

```markdown
# <Noun phrase>

<One sentence: "X does Y". State the mode only on shared pages.>

<Definition paragraph. What it is, what problem it solves.>

<D2 or ASCII diagram if the concept has 4+ parts or branching.>

## Background   <!-- optional -->
## Use cases
## Comparison of <alternatives>   <!-- optional -->
## See also
```

### Tutorial skeleton

```markdown
# <Verb phrase: "Build a ...">

<One or two sentences: what you build. Facts the reader needs, if any.>

**Needs:** <only real dependencies: a tool, an account, a model. Omit if none.>

## <Task 1>
1. <Verb-first step.>

## Next steps
```

### How-to skeleton

```markdown
# <Verb phrase: "Deploy kdeps to ...">

## Overview
<One or two sentences: what this achieves and when to do it.>

## Before you start   <!-- optional -->
## <Task>
1. <Verb-first step.>

## See also
```

### Reference skeleton

```markdown
# <Thing> reference

<Scope: what this covers and how it relates to other pages. State the mode(s).>

## <Group>
| Field | Description | Example |
| :--- | :--- | :--- |

## Commands   <!-- optional -->
| Command | Description | Argument | Example |
| :--- | :--- | :--- | :--- |

## Examples
## See also
```

Resource pages (`resources/*`) are reference pages. Use:
`Overview` -> `Fields` table -> `Examples` -> `See also`.

### Quickstart skeleton

```markdown
# <Product> quickstart

<One sentence: what you will have running at the end.>

## Install
## Part 1: <task>
### Step 1: <step>

## Next steps
```

### Troubleshooting skeleton

```markdown
# Troubleshooting <area>

<Scope in one or two sentences.>

## Symptom: <what the user sees>
### Cause
### Solution
### For more information
```

## 3. Validate

The build needs Node.js 20 or later and the [`d2`](https://d2lang.com) program on `PATH`.

```bash
cd docs/v2
npm ci            # one time, and after a change to package-lock.json
npm run build     # VitePress build - catches dead links and broken D2 blocks
python3 scripts/check-section-links.py   # links to a #section that does not exist
python3 scripts/check-menus.py           # menu links, and pages that are in no menu
python3 scripts/check-accessibility.py   # alt text, link text, headings, lang
cd ../..
go test ./cmd/ -run 'TestDocs' -count=1
```

Put a new page in a side menu in `.vitepress/config.ts`. A new task guide goes in a group of "Build an agent that..." there, and in the table [Find a guide](/workflow/#find-a-guide).

The Go tests read the pages. The first one gives each whole YAML example to `kdeps validate`. The second one compares the [CLI reference](/reference/cli) with the commands and flags of kdeps: each command and flag on the page must exist, and each command and each flag of a command with its own section must be on the page. The accessibility check reads each built page for the faults that a screen reader or a keyboard user hits: an image or icon with no text, a link with no text, a page with no language or title, an id used two times, and headings that jump a level. Give an image alt text (`![Login form](…)`), and go down one heading level at a time. The docs build in CI runs these checks, so a change to docs only does not need the full test suites.

### Something that the newest release does not have

The site shows the docs of the `main` branch, and a person installs the newest release. When a page shows a command, a flag, a key or a function that the newest release does not have, the page must say so with the words `after X.Y.Z`, where X.Y.Z is the newest release. For example: "`--steps` needs a kdeps release after 3.49.0." Give the form that works on the release when there is one.

```bash
scripts/check-docs-against-release.sh    # run from the root of the repository
```

The script runs the docs tests of the newest release tag against your pages, and names each page that has no such sentence. CI runs it for each pull request that changes the docs.

A third one reads every page and the README: each `kdeps ...` command in a shell block or between backticks must be a command that kdeps has, with flags that the command has. So a page cannot keep a command that kdeps removed.

One test builds each [tutorial](/tutorials/) as a reader does and runs `kdeps test` on the finished project. So in a tutorial, the first line of a code block names its file, and a later block for the same file has a note: `# workflow.yaml (add to the end)` or `# workflow.yaml (change this line)`. Do not tell the reader in a sentence only to change a file. The count in the `N passed, 0 failed` line that the page shows must be the count of evals.

Update `README.md` in the same change when a page changes behavior,
schema, or a CLI flag.
