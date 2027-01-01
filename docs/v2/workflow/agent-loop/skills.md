# Skills and instructions

Skills and instructions are markdown files that tell the agent how to work.

| File | What the model gets |
| :--- | :--- |
| Instructions | The full text, in the system prompt of each request. |
| Skill | Only the name and the description. The model loads the full text with `load_skill` when a task needs it. |

So put a rule that must always hold in an instructions file, not in a skill. A small local model can still miss a rule: `qwen3.5:4b` got the text of `KDEPS.md` and did not follow it in our runs. To have kdeps check the answer, use a [judge with a grader](/workflow/agent-loop/judges).

A skill is one markdown file with a name and a description:

```markdown
---
name: code-review
description: Guidelines for reviewing Go code
---

Always check for error handling. Prefer early returns over nested conditions.
```

Put the file where kdeps looks for it:

```text
my-project/
  KDEPS.md              # rules for this project, read first
  .kdeps/
    style.md            # every *.md here is read as instructions
    skills/
      code-review.md    # a skill
```

- **Instructions** are rules that the agent always gets. kdeps reads `KDEPS.md`, and also `AGENTS.md`, `CLAUDE.md` and `GEMINI.md`, in the project folder and in each folder above it.
- **Skills** are for one type of task. kdeps also reads the skills in `~/.kdeps/skills`, for all your projects.

Which files a chat step gets depends on the step:

| Chat step | Skills | Instruction files |
| :--- | :--- | :--- |
| No `loop:` and no `tools.skills` | None | None |
| `tools.skills: [folder]` | Only the skills of the listed folders | None |
| `loop: true` | The skills of `.kdeps/skills`, `~/.kdeps/skills` and `~/.agents/skills` | `KDEPS.md` and the other files |

kdeps never writes to the `.kdeps/` folder, so it is safe to commit.

## Read next

- [Skills and instructions reference](/reference/agent-loop/skills) - every key, option and detail
- [Agent loop](/workflow/agent-loop/) - overview
