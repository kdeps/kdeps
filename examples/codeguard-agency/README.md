# Code review by a team of agents

Paste code in your browser and get a review. One agent looks for security problems and one for quality, at the same time. A third sums up what they found, and you see what to fix first. Your code does not leave your computer.

![The page: a piece of Python code, and the review with what to fix first](./screenshot.png)

## You need

2.3 GB of disk space for the model, and a computer with 8 GB of memory. The model downloads at the first start.

## Run

```bash
kdeps install codeguard-agency
kdeps run codeguard-agency --dev
```

When kdeps prints `Server ready!`, open http://localhost:16408. Without a graphics card, a review takes half a minute to one minute.

## Use it from a program

```bash
curl -s http://localhost:16408/api/v1/review \
  -H "Content-Type: application/json" \
  -d '{"language": "python", "code": "import subprocess\ndef ping(host):\n    subprocess.call(\"ping -c 1 \" + host, shell=True)"}'
```

`language` is optional. The code can have 12000 characters. The answer has this form:

```json
{
  "success": true,
  "data": {
    "summary": "...",
    "fix_first": ["...", "..."],
    "security": { "severity": "high", "findings": [{ "line": "...", "severity": "high", "issue": "...", "fix": "..." }] },
    "quality": { "score": 6, "findings": [{ "issue": "...", "fix": "..." }] }
  }
}
```

The page cannot hold a token, so the route has `public: true` in `agents/intake/workflow.yaml`: anyone who can reach the port can use it. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`.

## How it works

```
             ┌─► security ─┐
page ─► intake             ├─► report ─► the review
             └─► quality ──┘
```

An agency is a folder of agents that work together and start with one command. Each agent is a `workflow.yaml` with one job:

| Agent | Job |
|---|---|
| `intake` | The only one with a web page and an API. It checks the request and calls the others |
| `security` | Looks for five risks: shell commands, SQL queries, passwords and keys, `eval`, weak cryptography. The model only points at the line. A rule checks that the line is in the code, and gives the severity and the fix |
| `quality` | Finds quality problems and gives a score from 1 to 10 |
| `report` | Writes the summary. It cannot change a finding: `intake` returns the findings as the reviewers gave them, and puts the fixes in order by rule: security first, the worst on top |

`security` and `quality` do not wait for each other, because neither has the other in `flow.requires`. `report` starts when both are ready.

## Change it

`kdeps info codeguard-agency` tells where it is installed. Start with these:

- **Another model.** `CODEGUARD_MODEL=llama3.1:8b kdeps run codeguard-agency --dev` finds more, and needs a stronger computer. `kdeps model --list` shows the names.
- **What the reviewers look for.** For quality, edit the text after `role: system` in `agents/quality/workflow.yaml`. For security, add a question and its rule in `agents/security/workflow.yaml`.
- **Check your change.** `kdeps test` in that folder runs the agency with no model.
- **One more reviewer.** Copy the folder `agents/quality`, give it another `metadata.name`, add it to `agency.yaml`, and call it in `agents/intake/workflow.yaml` as `callQuality` does.

## Limits to know

The picture above is a real run with `llama3.2:3b`. A small model misses problems, and can report one that is not there. Security covers only the five risks above, one line for each. Read the review as a first look, not as a security audit.
