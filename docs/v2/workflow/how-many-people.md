---
title: Find out how many people your agent can serve
description: Measure how many people can ask your agent at the same time, how long they wait, and what sets the limit.
searchWords: load test benchmark performance speed slow concurrent users how many people at once capacity throughput stress latency response time scale traffic busy queue parallel requests per minute
---

# Find out how many people your agent can serve

`kdeps measure` is a load test. It asks your agent as 1 person, then as 2 people at the same time, then 4, 8 and so on. It shows how long they wait, and stops when the wait is too long or a request fails. This needs a kdeps release after 3.50.0.

```bash
kdeps run --background
kdeps measure "When are you open?"
```

```text
shop at http://localhost:16395, POST /chat
The first answer took 1.1s. It is not in the table: a model can need time to start.

PEOPLE AT ONCE  TYPICAL WAIT  19 OF 20 WITHIN  ANSWERS A MINUTE  FAILED
             1         915ms            922ms                65       0
             2         915ms            921ms               131       0
             4          1.8s             1.8s               131       0
             8          3.6s             3.7s               131       0

Up to 4 people at once get an answer within 2s. With 8, 19 of 20 answers took up to 3.7s.
At most 131 answers a minute: enough for about 131 people who ask one question a minute.
It works on about 2 questions at the same time. The other people wait for a place.
deploy.limits.concurrency: 2 in workflow.yaml sets how many run at the same time. A higher number helps only when the model can do more at once.
The slowest step of each answer: kdeps logs shop
How to serve more people: https://kdeps.com/workflow/how-many-people
```

This example has `--within 2s` and an agent with `deploy.limits.concurrency: 2`. Your numbers are different: they depend on your computer and your model.

**Each request runs the steps for real.** A paid model costs money, and a step that sends an email sends one. kdeps says how many requests it sends, and asks before it starts.

## Read the table

| Column | What it says |
| :--- | :--- |
| `PEOPLE AT ONCE` | How many people ask at the same time. Each of them waits for the answer, then asks again. |
| `FIRST WORDS` | The typical wait for the first words, when the agent [streams its reply](/reference/resources/llm#stream-the-reply) |
| `TYPICAL WAIT` | Half of the people wait less than this for the full answer |
| `19 OF 20 WITHIN` | 19 of 20 answers come within this time |
| `ANSWERS A MINUTE` | When this number stays the same with more people, the agent is full |
| `FAILED` | Requests with no good answer |

Real people read an answer before they ask again. So an agent that serves 4 people at once is enough for more visitors than 4. The line with the answers a minute gives a number for that.

## Choose what to measure

```bash
kdeps measure --questions questions.txt      # another question each time, one on each line
kdeps measure "Hello!" --within 5s           # a wait of more than 5 seconds is too long
kdeps measure "Hello!" --people 100          # try up to 100 people, not 32
kdeps measure /quote city=Paris days=3       # another route, with its fields
```

- **Questions.** Write the question as for [`kdeps ask`](/workflow/ask-your-agent). Real people do not all ask the same, and a longer answer takes more time, so use a file with real questions. [`kdeps chats --questions`](/workflow/conversations) shows what people ask you. If a step keeps its answers (`cache`), one question gives numbers that are too good, and kdeps says so.
- **The computer.** Measure on the computer where the agent will run. Your laptop and your server give different numbers.
- **In a script.** `--yes` starts with no question, and `--json` prints the numbers.

kdeps makes a new conversation for each request, and deletes these conversations at the end. The requests count in [`kdeps usage`](/workflow/usage).

## Serve more people

First find the slowest step. `kdeps logs` shows it for each answer, as `slowest: "llm 977ms"`. Most of the time it is the model.

| What you see | What to do |
| :--- | :--- |
| One person alone waits too long | Use a smaller model (`kdeps model NAME`), or ask for shorter answers in the prompt |
| People wait, but the first words can come sooner | [Stream the reply](/reference/resources/llm#stream-the-reply) |
| `It works on about 1 question at the same time`, with a local model | Set [`models.parallel`](/reference/start/local-models#parallel-requests), if the computer has the memory for it. PyBot always works on one at a time. |
| kdeps names `deploy.limits.concurrency` | Use a [higher number](/reference/workflow/configuration#run-limits), if the model can do more at once |
| Many people ask the same | Keep the answers with [`cache`](/reference/resources/llm) in `model:` |
| An answer takes minutes | Let it [run in the background](/workflow/long-requests) |
| Nothing of this is enough | Use a faster computer or a cloud model |

## Stay up when it is full

Without a limit, each new request makes all people wait longer. These lines refuse the people above the number that you measured, so the others still get a good answer:

```yaml
# workflow.yaml
deploy:
  apiServer:
    maxConcurrent: 8     # the next request gets status 503 at once
  limits:
    timeout: 60s         # a run that hangs does not keep its place
```

See [Limit the load](/deploy/operate#limit-the-load) for the other limits.

## When it does not work

| Message | What to do |
| :--- | :--- |
| `the agent of this folder does not run` | Start it: `kdeps run --background` |
| `rate limit exceeded` | The agent takes all requests of your computer for one caller. This occurs with `--url`, or when an older kdeps runs the agent. Measure on the computer where the agent runs. |
| `server is at capacity` | `deploy.apiServer.maxConcurrent` refuses the other people |
| `more than one route takes this` | Put the address of the route first |

## See also

- [Ask your agent in the terminal](/workflow/ask-your-agent) - one question, with its answer
- [Find the better model or prompt](/workflow/compare-models) - compare how good the answers are
- [Get a message when an agent fails](/deploy/alerts) - for the time after the measurement
