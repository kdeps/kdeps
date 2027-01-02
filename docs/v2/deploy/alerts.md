---
title: Get a message when an agent fails
description: Hear in Slack, Teams, Telegram, Discord or by email that an agent that runs by itself fails, and when it works again.
searchWords: alert alerts alerting notify notification message monitor monitoring failure fails failed down outage error slack teams telegram discord google chat ntfy webhook email healthchecks uptime heartbeat dead man switch cron silent night email me when it breaks tell me when it fails agent stopped
---

# Get a message when an agent fails

An agent that runs on a schedule can fail each night, and nobody sees it: the error is only in the log. Give kdeps an address, and it sends one message when a failure starts and one when it is over.

Make a webhook URL in Slack, and put it in the `.env` file of the project:

```ini
# .env
KDEPS_ALERT_TO=https://hooks.slack.com/services/...
```

```bash
kdeps alerts --test    # Sent  Slack
kdeps run              # from now on, a failure gives a message
```

```text
news-digest: listener morning fails
Step fetch failed: the service that it calls answered 401.
Time: 2027-01-04 08:00 CET
Computer: home-server
The whole error, on that computer: kdeps alerts
```

The message names the step and the kind of failure. It does not have the text of the error, which can hold data of a request or a key. `kdeps alerts` shows that text, on the computer of the agent:

```text
news-digest:
  FAILS  listener morning
         3 failures, from Mon 2027-01-04 08:00 to Wed 2027-01-06 08:00
         step fetch failed: http_request component: HTTP 401 Unauthorized from GET https://news.example.com/api: ...
```

`kdeps run --dev` and `kdeps test` send no message and keep nothing.

## Where the message can go

Write one address, or more with a comma between them.

| Service | Address in `KDEPS_ALERT_TO` |
| :--- | :--- |
| Slack | `https://hooks.slack.com/services/...`, from an app with Incoming Webhooks |
| Microsoft Teams | The URL of a workflow in Teams that starts "when a Teams webhook request is received" |
| Discord | `https://discord.com/api/webhooks/...`, from the settings of the channel |
| Google Chat | `https://chat.googleapis.com/v1/spaces/...`, from the settings of the space |
| Telegram | `https://api.telegram.org/bot<TOKEN>/sendMessage?chat_id=<ID>` |
| Phone, with the app ntfy | `https://ntfy.sh/a-long-name-that-nobody-guesses` |
| Email | `you@example.com`, and [a mail server](#email) |
| Your own program | Any other URL. It gets a POST with JSON: `text`, `agent`, `machine`, and the list `alerts` |

A webhook URL is a secret: who has it can write in your channel. Keep `.env` out of git. To use one address for every agent of a computer, set it in `~/.kdeps/config.yaml`:

```yaml
# ~/.kdeps/config.yaml
alerts:
  to: https://hooks.slack.com/services/...
```

If the workflow has [`allowedHosts`](/workflow/personal-data), add the host of the address there. `kdeps run` prints a warning for an address that it cannot use.

### Email

kdeps sends through your mail server, the same one as for [approval emails](/reference/workflow/resources#approval):

```ini
# .env
KDEPS_ALERT_TO=you@example.com
KDEPS_SMTP_HOST=smtp.example.com
KDEPS_SMTP_USERNAME=agent@example.com
KDEPS_SMTP_PASSWORD=...
```

## When you get a message

| What happens | Message |
| :--- | :--- |
| A run of a schedule, or of another listener, fails | At the first failure. Then again when a run completes |
| A route of the API fails | At the first answer of 500 or higher. Then again after 5 good answers in a row, or a good answer 10 minutes after the last failure |
| A listener cannot read its events, for example with a token that does not work any more | After 5 minutes |
| `kdeps run` cannot start, or stops with an error | At once |
| The agent was killed or crashed, and runs again | When it runs again |
| `kdeps run` of a workflow with no server fails, for example from cron | At the first failure. Then again when it completes |
| Something still fails after 24 hours | One reminder at the next failure |

These are no failures: a request that [a check of a step](/workflow/validation) refuses, a step with [`onError`](/workflow/error-handling) that goes on, an approval that a person rejects, and a stop with `Ctrl+C` or by the service manager.

For one listener or route, there is at most one new alert in an hour. If a run that ends by itself, or a start, fails in a terminal, you see the error there and get no message.

If one failure is normal for your agent, wait for more of them:

```yaml
# workflow.yaml (part)
deploy:
  alerts:
    after: 3       # three failed runs in a row (default: 1)
    remind: 2d     # one more message after two days (default: 24h)
```

## When the whole computer is off

An agent cannot tell you that its computer has no power or no network. For that, a service outside has to miss it. Make a check at a monitor such as [healthchecks.io](https://healthchecks.io), with a period of 5 minutes and some minutes of extra time, and give kdeps its URL:

```ini
# .env
KDEPS_ALERT_PING=https://hc-ping.com/...
```

`kdeps run` calls the URL each 5 minutes while it runs. When the calls stop, the monitor sends you a message. The calls say only that kdeps runs: a failed run comes through `KDEPS_ALERT_TO`.

### A computer that you switch off each evening

There, a call each 5 minutes gives an alarm each night. Leave `KDEPS_ALERT_PING` out, and let the agent call the monitor one time, after its work:

<div v-pre>

```yaml
# resources/done.yaml, the last step: put its name in targetActionId
actionId: done
flow:
  requires: [list]
validations:
  skip:
    - output('list') == nil               # no work in this run
component:
  name: http_request
  with:
    url: "{{ env('MONITOR_URL') }}"        # https://hc-ping.com/... in .env
```

</div>

In the monitor, set the days of the schedule and enough extra time, such as 10:00 for a list that must be there at 7:00. You then get a message on each day with no list, whatever the cause: a failed step, a program that does not start, or a computer that is off.

## In a container

`kdeps build` and `kdeps build --to k8s` put the names of these variables in the files that they make when they are set on your computer. Give the values to the container as for your [other secrets](/workflow/secrets). To see the errors, run `kdeps alerts --all` in the container. More copies of one agent each send their own messages.

## When no message comes

1. Run `kdeps alerts --test` in the folder of the project. It says for each address if the message arrived, and if not, what the service answered.
2. Read the first lines of `kdeps run`. The line `Alerts:` names the addresses.
3. Run `kdeps alerts`. If a message did not arrive, the last line says why. kdeps tries each message three times.

Did you remove a listener that failed? It stays in the list, because no run of it completes. `kdeps alerts --clear` empties the list.

## Read next

- [Look after a running agent](/deploy/operate) - the log, and what a failed request did
- [Keep an agent running](/deploy/keep-running) - start the agent with the computer, and again after a crash
- [Hear when a service goes down](/workflow/watch#hear-when-a-service-goes-down) - an agent that watches a service of yours
