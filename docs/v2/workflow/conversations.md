---
title: Read what people ask your agent
description: Read the conversations that people have with your agent, count their questions, follow them live, and make a test of one.
searchWords: conversations chats history transcript log messages questions visitors customers users ask read chat history follow live monitor export csv spreadsheet most asked frequent questions faq what do people ask review answers
---

# Read what people ask your agent

The questions of real people show what your agent must know. `kdeps chats` shows them with the answers, and counts the questions that come more than once. This needs a kdeps release after 3.50.0.

```bash
kdeps chats
```

```text
48 conversations, 131 questions

9e64a6  09:12:41  2 questions   When are you open?
920c98  08:55:02  5 questions   Can I return a parcel without the box?
...

One in full:            kdeps chats 9e64a6
What people ask most:   kdeps chats --questions
```

Run it in the project folder, on the computer where the agent runs. The agent can run at the same time.

## Keep the conversations

kdeps keeps a conversation only when the chat step has `loop.session`. A new project of `kdeps new` has it, [`kdeps add widget`](/workflow/chat-button) sets it, and the [chat bots](/workflow/chat-bots) have it. For another agent, add these lines:

<div v-pre>

```yaml
# resources/llm.yaml
chat:
  loop:
    tools: none                          # talk only: the model gets no tools
    session: "{{ info('sessionId') }}"   # one conversation for each visitor
    keep: 30d                            # then kdeps deletes the conversation
```

</div>

The agent then also remembers what a person said before. Tell people that you can read what they write.

## Read one

```text
$ kdeps chats 9e64a6
9e64a6  2 questions of shop, since 09:12:36
    session   5f0c7c1e-58a5-4f0e-9d7b-0c1f6a2f7a11
    model     llama3.2

09:12:36
    asked     When are you open?
    answered  We are open from Monday to Saturday, 9:00 to 18:00.

09:12:41
    asked     And on Sunday?
    answered  I do not know that.
```

`session` is the value of `loop.session`. You can also use it in place of the ID, such as `kdeps chats telegram-4711`. Do not give a session ID of a visitor to other people: who has it can go on with the conversation.

## Find what to improve

| You want | Run |
|---|---|
| What people ask, the most frequent question first | `kdeps chats --questions` |
| The answers where the agent did not know it | `kdeps chats --search "do not know"` |
| Each question and answer as it comes | `kdeps chats --follow` |
| Only the last week | `kdeps chats --since 7d` |
| A spreadsheet with each question and its answer | `kdeps chats --format csv > questions.csv` |
| All conversations as JSON | `kdeps chats --format json` |

`--questions` puts questions together when only the capitals, the spaces or the signs at the end are different. To put questions with the same meaning together, give the spreadsheet to an agent that [finds the themes](/workflow/themes).

## Turn a conversation into a test

```bash
kdeps chats 9e64a6 --save "sunday hours" --expect "closed"
kdeps test --run "sunday hours"
```

kdeps writes the questions to `evals/sunday_hours.yaml`, one request after the other. The test fails until the last answer has the text "closed". Put the opening hours in the prompt, and run it again. Read the file before you share the project: it has the words of a person.

The test needs a route that takes one text, and a prompt with only that value, such as <span v-pre>`prompt: "{{ get('q') }}"`</span>. Text around the value is no problem.

## Delete conversations

| You want | Run |
|---|---|
| Delete one | `kdeps chats 9e64a6 --remove` |
| Delete all that kdeps keeps about a person | `kdeps forget ann@example.com` |
| Delete the old ones each hour | `keep: 30d` in the chat step |
| Delete them all | `kdeps clean chats` |

See [Personal data](/workflow/personal-data).

## Other places

- **Docker:** run it in the container: `docker compose exec SERVICE kdeps chats --agent NAME`. NAME is `metadata.name` of the workflow.
- **An installed agent, or no project folder:** outside a project, `kdeps chats` lists the conversations of all agents on this computer. `--agent NAME` chooses one.
- **An agency:** in its folder, you get the conversations of all its agents.

## Limits

- In a long conversation, kdeps replaces the first messages with a summary, so that the model can still read all of it. `kdeps chats` then shows the summary in their place.
- Messages that an older kdeps saved all have the time of the last answer. 3.50.0 and older did not keep the time of each message.
- An answer that failed is not in the conversation. [`kdeps alerts`](/deploy/alerts) shows what failed.

## Read next

- [Hear when an answer is wrong](/workflow/feedback) - let people say it themselves
- [Test a workflow](/workflow/testing) - checks for an answer
- [Answers from your own documents](/workflow/answer-from-documents) - give the agent the facts that people ask for
