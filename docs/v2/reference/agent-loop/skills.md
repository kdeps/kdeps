# Skills and instructions reference

This page lists every field and option. The [overview](/workflow/agent-loop/skills) shows what it does and a first example.


Markdown files that shape how the agent behaves: skills and instructions. They are not the [kdeps skill for coding agents](/reference/ai-assisted-authoring) that scaffolds YAML in Claude Code or Cursor.

## Skills

Skills are markdown files with optional YAML frontmatter that teach the agent how to behave in specific contexts. A workflow chat lists its skill folders in `tools.skills` (see [Skills](/reference/resources/llm#skills)).

```markdown
---
name: code-review
description: Guidelines for reviewing Go code
---

Always check for error handling. Prefer early returns over nested conditions.
```

### Progressive disclosure

The system prompt lists only the name and description of each skill. It never has the full body. kdeps sends the system prompt again on each LLM call. With the full bodies of many skills, each turn uses many tokens. For this reason, the agent calls the built-in `load_skill` tool with a skill name. This tool gets the full instructions of that skill only when a task needs them.

### Related skills

When it loads or reloads, kdeps records the related skills, without a model call:

- **A skill in the [knowledge vault](/workflow/agent-loop/knowledge):** from the vault graph, refreshed first. A `references` edge either way (markdown or wiki link) or a shared tag relates two skills.
- **Any other skill:** from a reference/topic graph over each skill-library root, the graph `search_local` builds outside the vault. Two skills are related if the `SKILL.md` of one skill links to the other (`[other](/workflow/other/SKILL)`). They are also related if both have the same `topics:` or `tags:` in frontmatter:

```markdown
---
name: code-review
description: Guidelines for reviewing Go code
topics: [go, quality]
---

Always check for error handling. See [testing](/workflow/testing/SKILL) for coverage expectations.
```

If the graph of a skill has related skills, `load_skill` adds a hint with their names. The model can then decide if it loads them too. This only adds data. A skill with no links or topics has the same behavior as before.

## Skills of a workflow chat

`tools.skills` gives the chat skills. A chat with no `loop:` gets only these: it does not get the skills of `~/.kdeps/skills` or the instruction files. kdeps reads each listed folder of `SKILL.md` files (or one skill file). The skill names and descriptions go into the system prompt. The model reads one skill in full with the `load_skill` tool:

```yaml
chat:
  context:
    prompt: "Release {{ get('version') }}."
  tools:
    skills: [skills]   # skills/deploy/SKILL.md -> skill "deploy"; relative to the run's working folder
```

Start each `SKILL.md` with its name and description. The model reads the description to decide when to use the skill:

```markdown
---
name: deploy
description: How to deploy a release. Use it when the user asks for a deploy.
---

1. Run the tests ...
```

Without `name:`, the folder names the skill. Without `description:`, `kdeps validate` shows a warning. A path with no skills is an error. A skill marked `hidden: true` is not offered.

An entry can also be a [GitHub ref](/reference/workflow/input-sources#skill-and-github-sources), such as `acme/skills/deploy@v1.2.0`. A local path with the same name wins.

`repo` gives the chat whole GitHub repositories:

```yaml
chat:
  context:
    prompt: "{{ get('q') }}"
  repo:
    - acme/skills            # has SKILL.md files: they join tools.skills
    - acme/handbook@main     # has none: its README.md joins the system prompt
```

The skills and the text of a repository go to the model as instructions. Name only repositories you trust, and pin a commit when the text must not change.

## One file or a folder

For a chat with [`loop:`](/reference/resources/llm#your-own-tools-in-a-loop), kdeps looks for skills in `~/.kdeps/skills`, `~/.agents/skills` and the `.kdeps/skills` folder of the project. A skill is one of these:

- a folder with a `SKILL.md`: `skills/review/SKILL.md`. The folder can hold other files that the skill needs
- one file directly in the skills folder: `skills/review.md`. It must have `name:` or `description:` at the top, so a `README.md` is not a skill

## Instructions

The agent automatically discovers instruction files by walking up the directory tree from the current directory:

- `KDEPS.md`, `KDEPS.local.md` at any ancestor directory
- `CLAUDE.md`, `CLAUDE.local.md`, `AGENTS.md`, `GEMINI.md` at any ancestor directory
- every `*.md` file directly in a `.kdeps/` folder at any ancestor directory (`.kdeps/KDEPS.md` first, then the rest by name)

`KDEPS.md` is kdeps' own instruction file and has the highest priority. kdeps finds it first, and it keeps its full character budget. The agent gets an instruction that `KDEPS.md` has priority over `CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, and the other files.

kdeps removes duplicate content (by hash). The maximum added context is about 12 KB. kdeps adds the instructions to the system prompt at startup.

## The .kdeps folder

A project's `.kdeps/` folder holds Markdown you write for the agent. kdeps only reads it, never writes to it, so it is safe to commit. Everything kdeps generates (memory, chat history, indexes) lives in `~/.kdeps`.

```text
my-project/
  KDEPS.md              # project rules, read first
  .kdeps/
    style.md            # read as instructions, like KDEPS.md
    architecture.md     # every *.md here is read
    skills/
      review.md         # a skill
```

## See also

- [Skill for coding agents](/reference/ai-assisted-authoring) - YAML scaffolding for Claude Code, Cursor, Grok
- [Agent loop](/workflow/agent-loop/) - overview
