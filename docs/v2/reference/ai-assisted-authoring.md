# Skill for coding agents

Coding agents (Claude Code, Cursor, Grok, and others) can scaffold kdeps
projects for you when you install the kdeps skill. For the steps from an empty folder to a running agent, with requests to copy, see [Build an agent with an AI assistant](/workflow/ai-assistant).

This is the skill file for AI coding agents, not kdeps [agent skills](/workflow/agent-loop/skills). It covers the workflow file.

An assistant with no skill can start from [kdeps.com/llms.txt](https://kdeps.com/llms.txt). That file tells an assistant where to begin, and lists each page of this site with one sentence.

## Install the skill

**Skills CLI:**

```bash
npx skills add https://github.com/kdeps/skill --skill kdeps
```

**Git clone + symlink:**

```bash
git clone https://github.com/kdeps/skill ~/src/kdeps-skill
ln -sf ~/src/kdeps-skill/skills/kdeps ~/.claude/skills/kdeps
```

Both methods install the same skill from `skills/kdeps/`. Use `~/.cursor/skills/kdeps`
or `~/.grok/skills/kdeps` for other agents. Add `-y -g` to the `npx` command to
skip prompts and install globally.

The skill activates when you ask the agent to build a kdeps workflow, component,
or agency.

## Start from `kdeps new`

`kdeps new` writes an `AGENTS.md` into every workflow, agency and component it
creates. Coding agents read that file when they open the project. It tells them
to use the kdeps skill if it is installed, and gives the rules to follow by hand
if it is not, so the project stays valid either way:

```bash
kdeps new my-agent                        # workflow
kdeps new my-agency --template agency     # agency
kdeps new my-tool --template component    # component
```

The agent can also ask kdeps itself: `kdeps explain chat.loop` says what a key
does and lists the keys below it, `kdeps explain WORD` finds a key,
`kdeps explain --json` prints every key with its description, and `kdeps validate --format json` lists every
mistake with its file, line and column. See [Editors](/reference/editors).

## What it covers

- Choosing between a component, workflow (agent), or agency
- Each [action of a step](/workflow/resources), such as `chat`, `component`, `agent` and `apiResponse`, and the built-in components
- Where the input comes from: `api`, `file` or `interactive`, and [listeners](/workflow/watch) such as a schedule or a webhook
- Web pages (`webServer`), sessions, and the agent loop (`chat` with `loop:`)
- Expressions, validation, and error handling
- **Registry-ready packaging** - a `kdeps.pkg.yaml` with the license and tags for
  [kdeps.io](https://kdeps.io) distribution

## Publishing to kdeps.io

Projects the skill creates are distributable by default:

```bash
kdeps validate
kdeps publish --check
git tag v1.0.0
git push origin HEAD v1.0.0
kdeps publish   # in the folder of the project
# Then open a pull request at https://github.com/kdeps/registry with the printed formula
```

(`publish --check` is new after 3.50.0. In 3.50.0 and older, the command is `verify`.)

See the skill's [registry reference](https://github.com/kdeps/skill/blob/main/skills/kdeps/references/registry.md)
for the full publish checklist.

## Skill vs registry packages

| What you compare | kdeps skill | Your kdeps project |
|---|---|---|
| What it is | Instructions for coding agents | Runnable workflow / component / agency |
| Install | `npx skills add https://github.com/kdeps/skill --skill kdeps` | `kdeps install <name>` |
| Manifest | `skills/kdeps/SKILL.md` | `workflow.yaml`, `agency.yaml` or `component.yaml` |

The skill teaches agents how to write YAML that installs from
[kdeps.io](https://kdeps.io). It is not itself a registry package.

## See also

- [Registry](https://kdeps.io) - browse and install community packages
- [Components](/agencies/components) - reusable resource bundles
- [Agencies](/agencies/) - multi-agent orchestration
- [Skill repository](https://github.com/kdeps/skill) - source and test fixtures