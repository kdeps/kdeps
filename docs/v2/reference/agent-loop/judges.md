# Judge panel reference

This page lists every field and option. The [overview](/workflow/agent-loop/judges) shows what it does and a first example.

A judge panel reviews the answer of a `chat` before the chat returns it. You set it under `guardrails`. It works on each chat, with or without `loop:`.

```text
answer -> [judge 1] [judge 2] [judge 3] -> all approve? -> answer
                                 | one rejects
                                 v
              the chat writes a new answer with the feedback -> judges again
```

## Find it on this page

| You want to | Go to |
|---|---|
| Add judges to a chat | [Turn it on](#turn-it-on) |
| Know each key of a judge | [The keys of a judge](#the-keys-of-a-judge) |
| Check the answer with no model call | [Graders](#graders) |
| Know what occurs when a judge rejects | [One review, step by step](#one-review-step-by-step) |
| Stop an answer that the judges did not approve | [Read the decision](#read-the-decision) |
| Use the same panel in many chats | [Judge-panel presets](#judge-panel-presets) |

## Turn it on

A chat has no judges until you add one of these keys:

| Key under `guardrails` | What you get |
|---|---|
| `judges: auto` | kdeps asks the model for 1 to 3 judges that fit the request. This is one more model call for each request. |
| `judges:` with a list | The judges that you write. The list replaces the automatic judges. |
| `judgePreset: <name>` | The judges of a [preset](#judge-panel-presets). Do not also list judges. |

<div v-pre>

```yaml
# resources/notes.yaml
actionId: notes
chat:
  context:
    prompt: "Write release notes: {{ get('q') }}"
  guardrails:
    judges:
      - name: version
        criteria: The notes name the version number.
      - name: format
        graders:
          - kind: not_contains
            pattern: TODO
```

</div>

## The keys of a judge

| Key | What it does |
|---|---|
| `name` | The name of the judge. The log and the feedback show it. |
| `criteria` | What the answer must satisfy. The judge is a model call that reads the request and the answer, and approves or rejects with feedback. |
| `graders` | Checks that run with no model call. See [Graders](#graders). |
| `allowedTools` | The tools that the judge can call to check a claim, for example to read a file. It can name only the tools of the chat (`tools.list`, `tools.components`, or `loop.tools`). With no list, the judge only reads the answer. |
| `maxRounds` | The limit of tool rounds for this judge. With no value, the limit is 15 (the `judge-max-rounds` event). |

A judge needs `criteria`, `graders`, or both.

## Graders

A grader is a check with no model call. The graders of a judge run first. If one fails, the judge rejects the answer and makes no model call. A judge with graders and no `criteria` never calls the model.

| `kind` | The answer passes when |
|---|---|
| `exact` | it is equal to `pattern` (spaces at the start and the end do not count) |
| `contains` | it contains `pattern` |
| `not_contains` | it does not contain `pattern` |
| `regex` | it matches the regular expression in `pattern` |
| `json` | it is valid JSON. With a `pattern`, it must also be equal to that JSON |
| `expr` | the expression in `pattern` is true. `output` and `answer` are the text of the answer |

The automatic judges have criteria only, with no graders.

## One review, step by step

1. All judges read the same answer at the same time.
2. If each judge approves, the chat returns the answer.
3. If a judge rejects, the chat runs again with the feedback of each judge that rejected. Then all judges read the new answer.
4. The judges read an answer 2 times at most (the `judge-iterations` event). After the second rejection, the chat writes one more answer and returns it. No judge read that answer, and the log shows a warning.

The log shows each step:

```text
judge: reviewing output - version, format
judge: revision requested (1/2): version: The notes do not name the version.
judge: reviewing output - version, format
judge: approved by version, format
```

Judges never stop a workflow by themselves:

- A judge that fails, or that gives no verdict, counts as an approval. The log shows a warning with the reason.
- With `judges: auto`, if the model names no judge, the answer gets no review. The log shows a warning.
- If the new answer is empty, kdeps keeps the answer from before.

To stop a workflow on a rejected answer, [read the decision](#read-the-decision).

## Read the decision

The output of the chat has the decision in `judges`, next to `message`:

```json
{
  "approved": false,
  "reviews": 2,
  "feedback": ["format: not_contains: found \"TODO\""],
  "noVerdict": []
}
```

With `harness.output.json: true`, the output has only the keys of the model, so look in the log.

| Key | Value |
|---|---|
| `judges.approved` | `false` when a judge rejected the answer in the last review |
| `judges.reviews` | how many times the judges read an answer |
| `judges.feedback` | what the last review rejected: a list of `name: feedback` |
| `judges.noVerdict` | the judges that gave no verdict, each with the reason |

Use it to stop an answer that the judges did not approve:

<div v-pre>

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [notes]
validations:
  check:
    - get('notes').judges.approved
  error:
    code: 422
    message: The release notes did not pass the review.
apiResponse:
  success: true
  response:
    notes: "{{ get('notes').message.content }}"
```

</div>

## What a judge gets, and when the reviews end

- Each judge uses the model of the chat, or the `subagent` model when you set one, and replies with a JSON verdict. It gets the prompt as the model got it and the answer, not the conversation.
- When the reviews run out, the output is the last revision, which no judge read. The log shows a warning.
- A judge that fails, or that replies without a verdict, approves: judges never make the step fail. The log shows a warning with the reason.

## In a chat with `loop:`

- A listed judge, or the judge of a preset, can name the tools of the loop in `allowedTools`.
- The new answer after a rejection runs in the loop too, with its tools and its session.
- `judges: auto` makes no judges for a short and simple request, such as a one-line question. The judges and the call that selects them use the model of the chat, or the one in `subagent:` under `llm:` when you set it.

## Judge-panel presets

A preset holds a panel that many chats can use. A chat names it with `judgePreset:` under `guardrails`. kdeps has one preset with judges: `design-review`. It has four reviewers for a design document or plan: `scope`, `clarity`, `failure-modes` and `readiness`, each with `read_file`, `list_files` and `search_local`.

Write your own as `~/.kdeps/presets/<name>.yaml`, or in the `presets/` folder of the workflow:

```yaml
name: api-review
description: Two reviewers for an API change
judges:
  - name: compatibility
    criteria: No existing route, field or status code changes meaning.
    allowedTools: [read_file, search_local]   # tools of the chat that it can call
    maxRounds: 10                 # the limit of its tool rounds
  - name: errors
    criteria: Every new failure returns a documented status and message.
    graders:                      # checks with no model call
      - kind: not_contains
        pattern: TODO
```

Then use it in a chat:

```yaml
# resources/change.yaml
actionId: change
chat:
  context:
    prompt: "Describe the API change."
  guardrails:
    judgePreset: api-review
```

An unknown preset, or a preset with no judges, is an error of `kdeps validate` and `kdeps run`.

## From Go

A program that uses the agent loop as a Go library sets the same panel in `agent.Config`. It gets no panel until it sets one of these fields:

```go
cfg := agent.Config{
    // A list of judges. It wins when you set it.
    Judges: []domain.Judge{
        {Name: "correctness", Criteria: "every factual claim must be verifiable from the codebase"},
        {Name: "security", Criteria: "no secrets, credentials, or unsafe shell input"},
    },
    // Or: let the model select 1 to 3 judges for each turn.
    AutoJudges: true,
    JudgeMaxIterations: 2, // how many times the judges read an answer
}
```

Here each judge is an agent loop of its own. It gives its decision with one call to the tool `judge_verdict`.

## See also

- [LLM resource reference](/reference/resources/llm) - the other keys of a chat
- [Answer quality](/workflow/quality) - other ways to check an answer

- [Agent loop](/workflow/agent-loop/) - overview
