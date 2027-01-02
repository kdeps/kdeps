---
title: Reminders and follow-ups
description: A step or a chat makes a run for later - a reminder, a follow-up, a check each day - and kdeps starts it at its time.
searchWords: reminder remind later follow-up followup delay postpone alarm timer once repeat daily job queue snooze
---

# Reminders and follow-ups

A bot that says "I will remind you tomorrow at 9", a mail three days after an order, a check that runs until it is good: in each case one run makes another run for later. The `later_add` component makes it, and a `later` listener starts it at its time.

| You want | Go to |
|---|---|
| A chat bot that takes reminders | [A bot that reminds you](#a-bot-that-reminds-you) |
| A follow-up that you can cancel | [Follow up after an order](#follow-up-after-an-order) |
| A job that comes again | [Again and again](#again-and-again) |
| To see, cancel or start what waits | [Look at the jobs](#look-at-the-jobs) |
| The same time each day or week, always | A [`schedule`](/reference/workflow/listeners#the-keys) in `workflow.yaml`: you need no job |

## Add the listener

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - id: reminders
        later: {}        # runs the jobs that later_add made
```

The workflow keeps its other listeners and its `apiServer:`. `kdeps run` must be on at the time of a job. A job that was missed runs when kdeps starts again.

## Make a job

<div v-pre>

```yaml
# resources/plan.yaml
actionId: plan
validations:
  skip: ["input('job') != nil"]      # not in the run of a job
component:
  name: later_add
  with:
    at: tomorrow 9:00                # or: friday at 17:30, in 2 hours, 2027-01-05 09:00
    text: Call Anna
    event: {order: 12}               # optional: more values for that run
```

</div>

The answer has the `id` of the job and its time: `get('plan').id`, `get('plan').when`.

At that time the whole workflow runs, with this input:

| In the later run | Value |
|---|---|
| `input('text')` | The `text` of the job |
| `input('order')` | A value of `event` |
| `input('from')` | The input of the run that made the job, such as the chat message. It is left out when it is larger than 64 KB |
| `input('job')` | `id`, `made`, `repeat`, `try`, and `late`: true when kdeps was stopped at the time |
| `input('time')` | The time of the job |

`input('job') != nil` says that the run comes from a job. Use it to skip the steps that are for new messages only.

`at` needs a time of the day. A time with no day, such as `17:30`, is the next one. A moment that is past is an error. The times are in the [time zone of the workflow](/reference/workflow/configuration#runtime), or in `timezone:`.

## A bot that reminds you

Start with `kdeps new my-bot --template telegram-bot` ([Chat bots](/workflow/chat-bots)). The `llama3.2` of the template does not call tools, so set `name: ministral3` in `resources/llm.yaml`. Add the listener from above, give the model the three tools, and send the reminder to the chat it came from:

<div v-pre>

```yaml
# resources/llm.yaml: in the chat
  loop:
    tools: [later_add, later_list, later_cancel]
    session: "telegram-{{ input('message').chat.id }}"
```

```yaml
# resources/reply.yaml
actionId: reply
flow: {requires: [llm]}
validations:
  skip:
    - "(input('message')?.text ?? '') == '' and input('job') == nil"
component:
  name: telegram_post
  with:
    path: sendMessage
    body:
      chat_id: "{{ (input('from') ?? input()).message.chat.id }}"
      text: "{{ input('job') != nil ? 'Reminder: ' + input('text') : get('llm').message.content }}"
```

</div>

The `llm` step already skips a run with no message, so a reminder costs no model call. Now write to the bot: "Remind me tomorrow at 9 to call Anna", "What do I have?", "Forget the one about Anna".

A model sees and cancels only the jobs of its own `loop.session`: one person never sees the reminders of another one. A conversation can have 200 jobs. Without `loop.session`, all chats and the steps share one list.

Test it with no wait and no model:

```yaml
# workflow.yaml
evals:
  - name: sends the reminder to the same chat
    event:
      job: {id: r1}
      text: Call Anna
      from: {message: {chat: {id: 42}}}
    mock:
      reply: {ok: true}
    assert:
      steps:
        reply:
          with:
            body: {chat_id: 42, text: "Reminder: Call Anna"}
```

`kdeps test` keeps the jobs of a case in memory: it makes no real reminder.

## Follow up after an order

Give the job an `id` of your own. A second `later_add` with the same `id` replaces the job, and `later_cancel` removes it:

<div v-pre>

```yaml
# resources/ask-review.yaml: three days after the order
component:
  name: later_add
  with:
    id: "review-{{ get('order_id') }}"
    at: in 3 days
    event: {order_id: "{{ get('order_id') }}"}
```

```yaml
# resources/no-review.yaml: the customer sent the order back
component:
  name: later_cancel
  with:
    id: "review-{{ get('order_id') }}"
```

</div>

`later_cancel` of a job that is not there is no error: its answer has `cancelled: false`.

## Again and again

```yaml
component:
  name: later_add
  with:
    id: standup
    at: tomorrow 9:00
    repeat: weekdays          # hourly, daily, weekdays, weekly, monthly, yearly, 2 hours, 3 days
    until: 2027-06-30         # optional
    text: Stand-up in five minutes
```

The time of the day stays the same when the clock changes. A job of the 31st comes on the last day of a shorter month. When kdeps was stopped, the times that passed give one run, not one for each.

A run can also make its own next run, for example to look again in ten minutes until a payment is there. Such a job keeps the `from` of the first run.

## Look at the jobs

```bash
kdeps later                      # the jobs of the project in this folder, the next one first
kdeps later cancel review-12     # it does not run
kdeps later run review-12        # it runs now; also one that failed
kdeps run --tick reminders       # try the next job now, once; it stays in the list
```

In a step, `later_list` gives `jobs`, a list with `id`, `at`, `when`, `text` and more.

## When a run fails

A job that fails runs again after one minute, and again after five. After three tries it stays in the list as `failed` for 30 days, and `kdeps later run ID` starts it. A job that repeats goes on at its next time. Set the number of tries with `later: {tries: 1}`.

If a reminder has no use when it is late, set `ttl` on the listener: with `ttl: 1h`, a job that is more than an hour late does not run.

## Good to know

- The jobs are in `~/.kdeps/later`, one file for each workflow name. They survive a restart and an update. In a container, keep [its `~/.kdeps` on a volume](/deploy/docker#keep-the-data).
- Two `kdeps run` of the same workflow share the jobs, and each job runs one time.
- With [`scale: {min: 0}`](/reference/workflow/configuration#scale), a job wakes the workflow on one machine.
- A step can set `owner:`, such as the id of a chat. `later_list` and `later_cancel` with the same `owner` find only those jobs.
- More than one `later` listener: name the one that you want with `listener:`.

## Read next

- [Listeners reference](/reference/workflow/listeners#the-keys) - `later`, `schedule` and the other listeners
- [Chat bots](/workflow/chat-bots) - Telegram, Slack, Discord and WhatsApp
- [Deadlines, working days and opening hours](/workflow/deadlines) - calculate the time of a job
- [Keep it running](/deploy/keep-running) - start the agent with the computer
