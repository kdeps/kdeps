---
title: Find the better model or prompt
description: Run the tests of your agent with two models, or with your changed prompt and the last commit, and see what passes, the answers, the time and the cost.
searchWords: which model is better choose model benchmark evaluate a/b test ab compare models prompts prompt engineering did my prompt improve regression faster cheaper cost quality score evals
---

# Find the better model or prompt

`kdeps compare` runs the tests of your agent with two models, or with two versions of your files, and puts the results next to each other. Your files do not change. This page needs a kdeps release after 3.48.0.

This agent sorts the messages of customers. Its project uses `llama3.2`. Does `ministral3` do it better?

```bash
kdeps compare ministral3
```

```text
                     llama3.2 (now)   ministral3
delivery 1           pass             pass
refund 2             pass             pass
account 3            pass             pass
other 4              pass             FAIL
refund 5             FAIL             pass
delivery 6           FAIL             FAIL

passed               4 of 6           4 of 6
time of a run        0.1s             0.5s
tokens in            42               567
tokens out           2                2

other 4
   llama3.2 (now)   Other
   ministral3       FAIL  jsonPath "$.data.answer": "refund" does not match the pattern "(?i)^other"
```

Both models pass four tests, but not the same ones, and `llama3.2` is faster. Below the table are the answers to each test that did not pass everywhere.

| You want to compare | Run |
|---|---|
| The model that you use now with another one | `kdeps compare ministral3` |
| Some models with each other | `kdeps compare llama3.2 ministral3 claude-haiku-5-5` |
| Your changed prompt with the last commit | [`kdeps compare`](#did-the-change-of-the-prompt-help) |
| The answers to one question, with no tests | [`kdeps compare ministral3 --ask "..."`](#ask-one-question) |
| One chat step of more than one | `kdeps compare ministral3 --step sort` |

## Write tests for a model

A test with [`mock:`](/workflow/testing#test-with-no-model) has a fixed answer, so it says nothing about a model. Write some tests without it, and check the part of the answer that must be right:

```yaml
# workflow.yaml
evals:
  - name: refund 5
    request:
      method: POST
      path: /api/v1/chat
      body: {q: "The box came but it was empty, pay me back please"}
    assert:
      status: 200
      body:
        jsonPath:
          - path: $.data.answer
            matches: '(?i)^refund'    # starts with "refund", in upper or lower case
```

- Use real messages, and those that go wrong now. Ten to twenty tests say more than three.
- For an answer in sentences, check a word or a number that it must have, or let a [judge](/reference/workflow/testing#score-with-judges) read it.
- `kdeps test` runs these tests too, with the model of the project. To run only the others, give them a name that [`--run`](/reference/workflow/testing#run-some-of-the-cases) can pick.

Tests that call no model are left out of the comparison of models, and the last lines say how many.

## Did the change of the prompt help?

Commit your project with git, change a prompt, and run `kdeps compare` with no model:

```bash
kdeps compare --repeat 3
```

```text
                            last commit   your files
refund 5                    FAIL 0/3      pass 3/3
delivery 6                  FAIL 0/3      FAIL 0/3

passed                      4 of 6        5 of 6
runs passed                 12 of 18      15 of 18

Passes now, and did not before: refund 5
```

kdeps puts the last commit in a temporary folder and runs the tests that you have now on both versions. The old version also gets the files that git ignores, such as `.env` and your data. A small file is a copy. A folder is the real one, so a step that writes there writes in your data, as in `kdeps test`.

- `--commit main` compares with another branch, tag or commit.
- `--with ../old-agent` compares with a folder, for a project without git.

## Ask one question

With `--ask`, you need no tests. kdeps sends the question to the first `POST` route and shows the answers:

```bash
kdeps compare llama3.2 qwen2.5 --ask "What is the capital of France?"
```

```text
What is the capital of France?
   llama3.2   The capital of France is Paris.
   qwen2.5    The capital of France is Paris.

                llama3.2   qwen2.5
time of a run   0.5s       0.3s
tokens in       30         28
tokens out      8          8
```

Write `--ask` more than one time for more questions. When the request has other fields, give the whole body: `--ask '{"q": "Where is it?", "lang": "nl"}'`.

## Read the numbers

| Row | What it is |
|---|---|
| `passed` | The tests that pass |
| `runs passed` | With `--repeat`: the runs that pass, of all tests |
| `time of a run` | How long a test takes, the middle one. The start of the model and the judges do not count |
| `tokens in`, `tokens out` | The tokens of one run, on average |
| `cost of 1,000 runs` | For a hosted model, from [your prices](/workflow/usage#prices). `no price` means that kdeps has none |

A model can answer the same question differently the next time. A difference of one test in a single run can be chance: `--repeat 5` runs each test 5 times. A test passes when all its runs pass, or the share in its [`threshold:`](/reference/workflow/testing#score-with-judges).

## Before you start

- Each run does the real work of each step, as `kdeps test` does. A hosted model costs money, and a step that sends an email sends one. Give such a step a `mock:`.
- A hosted model needs its key in `.env`. See [Secrets](/workflow/secrets).
- kdeps downloads a local model that is not on your computer. `kdeps model NAME --plan` shows the size first.
- A test stops after 30 seconds. For a slow model, add `--timeout 2m`. The chat step has a limit of its own, `model.timeout`.

To use the better model, run `kdeps model NAME`. To make the change safe for later, keep the tests: [`kdeps test --model NAME`](/reference/cli-dev#kdeps-test) runs them with one model and fails when a test fails.

## Read next

- [Test a workflow](/workflow/testing) - what a test can check
- [Choose a model](/start/local-models) - which ones there are, and what they need
- [`kdeps compare`](/reference/cli-dev#kdeps-compare) - every flag
