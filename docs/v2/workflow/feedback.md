---
title: Hear when an answer is wrong
description: Let the people who use your agent say if an answer was good, read what they say, and turn a wrong answer into a test.
searchWords: feedback rating rate answer thumbs up down yes no good bad wrong answer review comment users complain satisfaction improve quality collect report meta.feedback what do my users ask the answers are wrong
---

# Hear when an answer is wrong

The people who use your agent see its wrong answers first. With `feedback: true`, they can say so, and `kdeps feedback` shows you the question, the answer and what they said.

```bash
kdeps add page --feedback
```

This makes [a web page for your agent](/workflow/web-page) that asks "Was this answer good?" below each answer. It also sets `feedback: true` in `workflow.yaml`. After "No", a person can write what is wrong.

## Read what people say

Run this in the project folder, on the computer where the agent runs:

```bash
kdeps feedback
```

```text
24 rated, 21 good (87%)
  version 1.1.0: 10 rated, 10 good (100%)
  version 1.0.0: 14 rated, 11 good (78%)

cf36c1  bad   2027-01-04 09:12:41  POST /ask
    asked     How long can I return a parcel?
    answered  You can return a parcel within 14 days.
    said      It is 30 days, not 14
```

The numbers of each version show if a change helped. Raise `version` in `workflow.yaml` when you change a prompt or a model.

| You want | Run |
|---|---|
| One answer in full | `kdeps feedback cf36c1` |
| Also the good answers without a comment | `kdeps feedback --all` |
| Only the last week | `kdeps feedback --since 7d` |
| A spreadsheet | `kdeps feedback --format csv > feedback.csv` |
| To delete one | `kdeps feedback cf36c1 --remove` |

With Docker, run it in the container: `docker compose exec SERVICE kdeps feedback`. With a management token, [`GET /_kdeps/feedback`](/reference/management-api) gives the same as JSON.

## Turn a wrong answer into a test

```bash
kdeps feedback cf36c1 --save "return time" --expect "30 days"
kdeps test --run "return time"
```

kdeps writes the question to `evals/return_time.yaml`. The test fails until the answer has the text "30 days". Change the prompt or the data, and run it again. The test stays in the project, so the same mistake does not come back.

Read the file before you share the project: it has the words of a person. kdeps does not keep uploaded files, so add those yourself.

## A page or a program of your own

Set the key in `workflow.yaml`:

```yaml
# workflow.yaml
deploy:
  apiServer:
    feedback: true
    routes:
      - path: /ask
        methods: [POST]
```

Each answer then has an address of its own in `meta.feedback`. An answer that is not JSON, such as a PDF, has it in the header `Kdeps-Feedback`.

```json
{"success": true, "data": {"answer": "..."}, "meta": {"feedback": "/_kdeps/feedback/cf36c1e48e8799c15efe9150ad616945"}}
```

Send what the person chose to that address. It needs no token, because only the caller of the answer knows it:

```javascript
await fetch(body.meta.feedback, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ good: false, comment: 'It is 30 days, not 14' }),
});
```

`good` is required, `comment` is optional. A second call for the same answer replaces the first one.

## What kdeps keeps

- **Only answers that a person rated.** The others stay in the memory of the server until they can no longer be rated.
- **The question, the answer, the comment**, the version of the workflow, and the name of the [client](/reference/security#a-token-for-each-client) whose token it was. Not the IP address, and no uploaded files. The value of a field such as `password` or `token` is not kept.
- **The last 1000 rated answers of a project, for 90 days**, in `~/.kdeps/projects` on the computer of the agent.

Tell people on your page who can read it. The page of `kdeps add page` does so. `kdeps forget ann@example.com` also looks here, and `kdeps clean feedback` deletes all of it. See [Personal data](/workflow/personal-data).

## Limits

- A person can rate an answer for 24 hours, and only while the server that gave it runs. After a restart, or after [scale to zero](/reference/reliability) stopped it, the address of an unrated answer gives `404`.
- An answer with an error, an answer on a chat bot, and a call over MCP or A2A cannot be rated.

## Read next

- [Read what people ask your agent](/workflow/conversations) - also the answers that nobody rated
- [Test a workflow](/workflow/testing) - checks for an answer, with and without a model
- [Find the better model or prompt](/workflow/compare-models) - your change and the last commit, on the same tests
- [Answer quality](/workflow/quality) - what to change when answers are wrong
