# Skill agent

A headless agent from a skill. An agent skill is a `SKILL.md` file that tells a
coding agent how to do one type of task. This workflow loads one skill and does
what it says in the folder where kdeps runs. No person is in the loop, so it
can run in CI, on a schedule or behind an API.

The default skill is `code-review` of
[mattpocock/skills](https://github.com/mattpocock/skills) (MIT): a review of
the changes since a fixed point, against the standards of the repository and
against its spec.

## You need

A folder to work in, such as the repository to review, and about 3 GB of disk
space for one local model (`ministral3`), which downloads the first time. No
API key.

[git](https://kdeps.com/workflow/programs#git) and [Python 3](https://kdeps.com/workflow/programs#python), for the
steps and the tools that read the repository.

## Run it

The agent works in the folder where you start kdeps. Start it in the
repository that you want to review:

```bash
kdeps install skill-agent               # once, from kdeps.io
cd ~/src/my-project                     # the target
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run skill-agent
```

Leave it running. For the commands on this page, open a second terminal and set the same token there:

```bash
export KDEPS_API_AUTH_TOKEN=dev-token
```

```bash
curl -X POST http://127.0.0.1:17310/api/v1/run \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"task": "Review the changes since main"}'
```

In Windows PowerShell, the `curl` commands on this page fail as written. [Call your agent from a program](https://kdeps.com/workflow/call-your-agent#powershell) has the form that works.

The answer has the result of the skill as Markdown, in `data.result`.

## Use it in the browser

The package has its own web interface. Start it, and open <http://127.0.0.1:17310/> (kdeps prints
this address when it starts). The page has a form for each route, with examples
that you load in one click. Next to each result it shows the API request that it
sent, as HTTP or as a `curl` command that you can copy, and the API response that
came back. So you see at once how to call the same route from your own code.

Start kdeps in the repository that you want to review, as above: the page gives the task to the skill there.

![A review by the skill, with the API request and response](screenshots/web-run.png)

The page asks once for the API token, the value of `KDEPS_API_AUTH_TOKEN`, and keeps
it in your browser. `http://127.0.0.1:17310/#token=dev-token` sets it from the link. The page is
[`public/index.html`](public/index.html), the same file in every package; what it offers
for this one is in [`public/app.json`](public/app.json). It calls only the API of the
package, on the same port: no other server and no build step.

## Use another skill

`SKILL` is a GitHub ref (`user/repo/path@ref`) of a public repository, or a
local folder with a `SKILL.md`:

```bash
SKILL=mattpocock/skills/skills/engineering/diagnosing-bugs kdeps run skill-agent
SKILL=./my-skills/release-notes kdeps run skill-agent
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
| `SKILL_MODEL` | `ministral3` | The model. It must call tools |

## Model

The default model is `ministral3`, a local llamafile of 3.2 GB that calls
tools. kdeps downloads it on the first run. `SKILL_MODEL` names another local
model of `kdeps model --list` or a cloud model:

```bash
SKILL_MODEL=claude-sonnet-5-5 kdeps run skill-agent
```

What a test with the real model showed (4 CPU cores, no GPU): the agent
downloaded the skill from GitHub, loaded it, read the changes with `git_read`
and wrote the review below in 14 minutes.

![A review by the skill agent](https://raw.githubusercontent.com/kdeps/packages/main/workflows/skill-agent/screenshots/review.png)

The review has the form that the skill asks for, but it is not deep: the
change has a shell command that is made from an argument, and the review calls
that "straightforward". A model of 3B parameters proves that the agent works.
For a review that you can trust, use a larger model.

## Test it

In the source folder (`~/.kdeps/agents/skill-agent` after an install):

```bash
kdeps validate .
kdeps test .        # 6 evals: a mock model calls the real tools
```

A mock model gets no skill, so the evals do not download one.
