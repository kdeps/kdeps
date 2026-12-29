# Skill agent

A headless agent from a skill. An agent skill is a `SKILL.md` file that tells a
coding agent how to do one type of task. This workflow loads one skill and does
what it says in the folder where kdeps runs. No person is in the loop, so it
can run in CI, on a schedule or behind an API.

The default skill is `code-review` of
[mattpocock/skills](https://github.com/mattpocock/skills) (MIT): a review of
the changes since a fixed point, against the standards of the repository and
against its spec.

## Run it

The agent works in the folder where you start kdeps. Start it in the
repository that you want to review:

```bash
kdeps install skill-agent               # once, from kdeps.io
cd ~/src/my-project                     # the target
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps exec skill-agent
```

```bash
curl -X POST http://127.0.0.1:17210/api/v1/run \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"task": "Review the changes since main"}'
```

The answer has the result of the skill as Markdown, in `data.result`.

## Use another skill

`SKILL` is a GitHub ref (`user/repo/path@ref`) of a public repository, or a
local folder with a `SKILL.md`:

```bash
SKILL=mattpocock/skills/skills/engineering/diagnosing-bugs kdeps exec skill-agent
SKILL=./my-skills/release-notes kdeps exec skill-agent
```

kdeps downloads a GitHub skill on the first request and keeps a copy for 24
hours. The text of a skill goes to the model as instructions. Name only
repositories that you trust, and pin a full commit id (`@<commit>`) when the
text must not change.

A skill that fits has these properties:

- It works on files or on a git repository.
- It can finish without a question to a person. Where the skill tells the
  agent to ask, this agent takes the most careful option and lists it under
  "Assumptions".
- It only reads. This agent has no tool that writes.

The agent stops after 40 model calls for one request (`loop.maxRounds` in `workflow.yaml`).

## What the agent can do

| Tool | Use |
|---|---|
| `load_skill` | Reads the text of the skill |
| `read_file`, `list_files`, `search_local` | Read the files of the folder |
| `git_read` | `status`, `diff`, `log` and `show` of the repository. No other git operation |
| `subagent` | Gives a part of the task to a new chat that only reads |

The agent cannot change a file, run a command, commit or push. The `gitRead`
step checks each call of `git_read`.

## Settings

| Variable | Default | Use |
|---|---|---|
| `SKILL` | `mattpocock/skills/skills/engineering/code-review` | The skill |

## Model

The workflow names no model: it uses the model of your `~/.kdeps/config.yaml`.
An agent loop with a skill needs a model that calls tools well. A small local
model such as `llama3.2:1b` is not sufficient. To set one for this project, run
`kdeps model <name>` in this folder.

## Test it

In the source folder (`~/.kdeps/agents/skill-agent` after an install):

```bash
kdeps validate .
kdeps test .        # 5 evals: a mock model calls the real tools
```

A mock model gets no skill, so the evals do not download one.
