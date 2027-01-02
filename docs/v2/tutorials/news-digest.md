---
title: Build a news digest
description: Build a kdeps agent from an empty folder that reads a news feed each morning, asks a model for a digest and sends it to you by email.
---

# Build a news digest

Build a job that runs each morning with no one there. It reads a news feed, keeps the items of the last day, asks a model for a digest, and sends the digest to you by email. On a day with no news, it sends nothing.

```d2
direction: right
tick: "schedule: 08:00" {shape: oval}
feed: "feed: read the feed"
news: "news: the last day"
digest: "digest: ask the model"
mail: "mail: send the email"
tick -> feed -> news -> digest -> mail
news -> mail: "no items: skip" {style.stroke-dash: 3}
```

**Needs:** kdeps, [Python 3](/start/installation#what-kdeps-needs) for the step that reads the feed, 3.2 GB of free disk for the model `ministral3`, and an email account for step 4. Steps 1 and 2 need no model and no account.

## 1. Make the project

If an agent still runs, stop it with `Ctrl+C`, and leave its folder with `cd ..`. [How to do the steps](/tutorials/#how-to) shows how to make the files on your computer.

```bash
mkdir news-digest
cd news-digest
mkdir resources
```

This project has no API. A `schedule:` listener starts a run at a fixed time:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: news-digest
  version: "1.0.0"
  targetActionId: news        # the last step, for now
deploy:
  input:
    listen:
      - id: morning
        schedule:
          at: "8:00"          # each day
          timezone: Europe/Amsterdam
```

## 2. Read the feed

The `feed_read` component reads an RSS, Atom or JSON feed. A feed is an address that gives the newest items of a site to programs. This one has the releases of kdeps. Later, use the feed of a site that you read: many sites have a link with the name RSS.

```yaml
# resources/feed.yaml
actionId: feed
component:
  name: feed_read
  with:
    url: https://github.com/kdeps/kdeps/releases.atom
```

The next step keeps the items of the last day. A step with only `apiResponse:` makes a value from an expression:

<div v-pre>

```yaml
# resources/news.yaml
actionId: news
flow:
  requires: [feed]
apiResponse:
  # the items of the last day
  response: "{{ filter(get('feed').items, date(.date) > now() - duration('1d')) }}"
```

</div>

Do not wait for 08:00. `--tick` runs the schedule one time, now, and prints the output of the last step:

```bash
kdeps run --tick morning
```

The output is the list of the new items, each with these fields:

```json
[
  {
    "author": "Ann",
    "date": "2026-12-29T10:00:00Z",
    "id": "urn:3",
    "summary": "Adds a dark mode and fixes the export of invoices.",
    "title": "Version 3.2",
    "url": "https://example.com/v32"
  }
]
```

If the output is `[]`, the feed has no item of the last day. To continue with the tutorial, change `'1d'` to `'30d'`. Change it back at the end. If you run the agent on weekdays only, write `'3d'`, or Monday has no news of the weekend.

## 3. Ask the model for a digest

A later step reads the list of the step `news` at `get('news').data`. The step `digest` gives the title and the first 60 words of each item to the model. A short prompt gets an answer sooner. `skip:` stops the step when the list is empty, so no model runs on a day with no news:

<div v-pre>

```yaml
# resources/digest.yaml
actionId: digest
flow:
  requires: [news]
validations:
  skip:
    - len(get('news').data) == 0   # no news: no model call
chat:
  model:
    name: ministral3
  context:
    prompt: |
      Write a digest of these news items for a busy reader.
      Write one line for each item. Start each line with the title.

      {{ toJSON(map(get('news').data, {title: .title, text: truncateWords(.summary, 60)})) }}
```

</div>

In `workflow.yaml`, change the target step:

```yaml
# workflow.yaml (change this line)
  targetActionId: digest
```

Then run the schedule again. The first run downloads the model:

```bash
kdeps validate
kdeps run --tick morning
```

The output is the reply of the model. The digest is at `message.content`. On a computer with 4 processor cores and no graphics card, the model needs about 30 seconds:

```json
{
  "done": true,
  "message": {
    "content": "**Version 3.2**\nAdds a dark mode and fixes the export of invoices.",
    "role": "assistant"
  },
  "model": "ministral3"
}
```

## 4. Send the email

Give kdeps the address and the password of the account that sends. Write them in the file `.env` in the project folder. Finder does not show this file: make it as in [How to do the steps](/tutorials/#how-to).

```bash
# .env
EMAIL_ADDRESS=you@gmail.com
EMAIL_PASSWORD=abcd efgh ijkl mnop
```

- **Gmail, iCloud, Yahoo and Fastmail need an app password.** This is a second password, for one program, that you make in the settings of your account. For Gmail, turn on 2-step verification, then make one at [App passwords](https://myaccount.google.com/apppasswords).
- **Outlook, Hotmail and Microsoft 365 do not work.** Microsoft accepts no password for them.

Do not give `.env` to other people, and keep it out of git. For a different mail provider, see [Email](/workflow/resources/email).

The step `mail` sends the digest to your own address, with the links of the items below it:

<div v-pre>

```yaml
# resources/mail.yaml
actionId: mail
flow:
  requires: [news, digest]
validations:
  skip:
    - len(get('news').data) == 0   # no news: no email
component:
  name: email_send
  with:
    to: "{{ env('EMAIL_ADDRESS') }}"      # your own address
    subject: "News of {{ formatDate(now(), 'D MMMM YYYY') }}"
    text: |
      {{ get('digest').message.content }}

      {{ join(map(get('news').data, .title + ': ' + .url), "\n") }}
```

</div>

In `workflow.yaml`, change the target step:

```yaml
# workflow.yaml (change this line)
  targetActionId: mail
```

Run the schedule one more time:

```bash
kdeps validate
kdeps run --tick morning
```

The output names the address that got the email. Look in your mailbox:

```json
{
  "message_id": "<179857021655.7240.17007440544289662976@gmail.com>",
  "refused": {},
  "to": [
    "you@gmail.com"
  ]
}
```

On a day with no news, the two last steps do not run, and kdeps prints this line in place of an output:

```text
The workflow skipped this event: the target step did not run.
```

## 5. Test it with no model and no email

An eval for a listener has an `event:` in place of a `request:`. These two evals mock the feed, the model and the email. `assert.steps` looks at what each step did:

```yaml
# workflow.yaml (add to the end)
evals:
  - name: sends the news of the last day
    event: {time: "2026-12-29T08:00:00Z"}
    mock:
      feed:
        items:
          - {title: Version 3.2, url: "https://example.com/v32", summary: A dark mode., date: "2099-01-01T00:00:00Z"}
          - {title: Version 1.0, url: "https://example.com/v10", summary: The first version., date: "2020-01-01T00:00:00Z"}
      digest: "Version 3.2: a dark mode."   # no model starts
      mail: {to: [you@example.com]}         # no email goes out
    assert:
      steps:
        digest: {prompt: Version 3.2}       # the new item is in the prompt
        mail: {ran: true}

  - name: sends nothing on a day with no news
    event: {time: "2026-12-29T08:00:00Z"}
    mock:
      feed:
        items:
          - {title: Version 1.0, url: "https://example.com/v10", summary: The first version., date: "2020-01-01T00:00:00Z"}
    assert:
      steps:
        digest: {ran: false}
        mail: {ran: false}
```

```bash
kdeps test
```

```text
  PASS  sends the news of the last day (9ms)
  PASS  sends nothing on a day with no news (3ms)

2 passed, 0 failed
```

## 6. Keep it running

Start the agent. It waits, and runs each day at 08:00:

```bash
kdeps run
```

The agent runs only while this command runs, and the computer must be on and awake at 08:00. For a computer that you switch on later, see [A computer that is not always on](/workflow/watch#a-computer-that-is-not-always-on). To start it with the computer, or to run it on a server, see [Keep an agent running](/deploy/keep-running).

## What you made

| File | What it does |
| :--- | :--- |
| `workflow.yaml` | Names the schedule, the last step and the evals |
| `resources/feed.yaml` | Reads the feed |
| `resources/news.yaml` | Keeps the items of the last day |
| `resources/digest.yaml` | Asks the model for the digest |
| `resources/mail.yaml` | Sends the email |
| `.env` | Has the mail account |

## Next steps

- Start a run for each new item, at the time it comes, in place of one email for each day. See [Watch for changes](/workflow/watch).
- Send the digest to a Slack or Telegram chat. See [Connectors](/workflow/resources/connectors).
- Send a table or an HTML email. See [Make a report](/workflow/reports).
- See all the listeners. See [Input sources](/workflow/input-sources).
- Do the next tutorial: [Build a notes helper](/tutorials/notes-helper).
