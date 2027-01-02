---
title: Watch for changes
description: Make an agent that looks at a web page, a price, a news feed, a folder or a service on a timer, and acts only when something changed.
searchWords: schedule scheduled cron timer every day every hour interval poll periodic job new file in a folder watch a folder process every file inbox drop folder agent
---

# Watch for changes

An agent can look at something every few minutes and stay quiet until it changes: a price, a page, a list of open tickets, a service that must stay up. A `poll:` listener looks, and its `watch:` block compares each look with the last one.

## Watch one value

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: price-watch
  version: "1.0.0"
  targetActionId: tell
deploy:
  input:
    listen:
      - id: price
        poll:
          tool: http_request
          every: 10m
          with:
            url: https://shop.example/api/items/42
          watch:
            value: data.price        # compare this field of the answer
```

```yaml
# resources/tell.yaml
actionId: tell
component:
  name: slack_post
  with:
    path: chat.postMessage
    body:
      channel: "#deals"
      text: "The price went from {{ input('watch').before }} to {{ input('watch').now }}"
```

</div>

The `slack_post` step needs the token of a Slack bot. Save it one time, or kdeps stops with `set SLACK_BOT_TOKEN`. [Chat bots](/workflow/chat-bots#slack) says how to get one:

```bash
kdeps secret set slack_token
```

Try it before you wait for a change. `--tick` looks one time and starts the run for what it finds, so this sends the message:

```bash
kdeps run --tick price
```

At this first look there is no last value, so `input('watch').before` is empty.

Then start the agent with `kdeps run`. It prints what the first look found, and is quiet until the value changes:

```text
[listen price] first look: 20. A change starts a run
```

kdeps saves the last value, so a change that comes while the agent is stopped starts a run at the next start.

## Watch a part of a web page

`selector` is a CSS selector. kdeps compares the text of the elements that match, so a new advertisement elsewhere on the page starts no run.

```yaml
# workflow.yaml (part)
poll:
  tool: http_request
  every: 30m
  with:
    url: https://shop.example/item/42
    failOnError: true
  watch:
    value: body                      # the HTML of the page
    selector: ".price"
```

A page that builds its text with JavaScript needs a real browser: see [Watch a page](/reference/resources/browser#watch-a-page).

## Watch a list

For a list, `id` is the field that names an item. Each new item starts one run, and the fields of the item are the input. The items that are there at the first look start no run.

```yaml
# workflow.yaml (part)
poll:
  tool: http_request
  every: 5m
  with:
    url: https://api.example/tickets?state=open
  items: data.tickets                # where the list is in the answer
  watch:
    id: number                       # a new number starts a run
    value: priority                  # optional: a changed priority starts one too
```

## Follow a news feed

`feed_read` reads the RSS, Atom or JSON feed of a blog, a news site, a podcast or a list of releases. Each new item starts one run. `url` can also be a page of the site that names its feed. A site without a feed: use [`site_pages`](/workflow/websites#watch-for-new-pages).

<div v-pre>

```yaml
# workflow.yaml (part)
poll:
  tool: feed_read
  every: 15m
  with:
    url: https://github.com/kdeps/kdeps/releases.atom
  items: items
  watch:
    id: id
```

```yaml
# resources/summary.yaml
actionId: summary
chat:
  model:
    name: llama3.2
  context:
    prompt: "Tell in one sentence why this matters: {{ input('title') }}. {{ input('summary') }}"
```

</div>

An item has `id`, `title`, `url`, `date`, `author` and `summary` (text without HTML). To read a feed in a step of a schedule, use the component `feed_read`, as the [news digest tutorial](/tutorials/news-digest#_2-read-the-feed) does. `feed_read` needs [Python 3](/workflow/programs#python) on the computer.

## Start a run for each new row of a Google Sheet

`listener: google_sheet_rows` starts one run for each new row, such as an answer of a Google Form. See [Answer a Google Form](/workflow/google-sheets#answer-a-google-form).

## Do something with each new file

A `folder:` listener starts one run for each file that comes into a folder, or that changes there: a scan, an invoice, an export.

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: tidy
  version: "1.0.0"
  targetActionId: move
deploy:
  input:
    listen:
      - id: inbox
        folder:
          path: ~/Scans
          match: ["*.pdf", "*.docx", "*.txt"]
```

```yaml
# resources/sort.yaml
actionId: sort
chat:
  model:
    name: ministral3             # llama3.2 puts more files in the wrong folder
  context:
    prompt: "The file {{ input('name') }}:"
    files: ["{{ input('path') }}"]   # the model reads the text of the file
  harness:
    output:
      choices:
        invoices: an invoice, a bill or a receipt
        letters: a letter to a person
        other: none of these
```

```yaml
# resources/move.yaml
actionId: move
flow:
  requires: [sort]
component:
  name: file
  with:
    operation: move
    source: "{{ input('path') }}"
    path: "~/Sorted/{{ get('sort').choice }}/{{ input('name') }}"
```

</div>

This agent reads each new file and moves it to the folder for its kind. `kdeps run --tick inbox` does it for one file, so you can try it. `kdeps run` does it for each file that is there, and then for each new one. A move replaces a file with the same name in the new folder, so try it with copies of your files first.

To write a result file for each new file in place of the move, use this as the last step. Its output goes in `results/` of the project:

<div v-pre>

```yaml
# resources/save.yaml
actionId: save                     # also set targetActionId: save
flow:
  requires: [sort]
component:
  name: file
  with:
    operation: write
    path: "results/{{ input('name') }}.txt"
    content: "{{ get('sort').choice }}"
```

</div>

With kdeps 3.48.0 and older, write the whole path in `path:` of a step, such as `/home/ann/Sorted/...`. There, `~/` in a step makes a folder with the name `~` in the project.

- The input is `path` (the whole path), `name`, `size`, `modified` and `watch`.
- kdeps waits until a file stops growing. It leaves out hidden files and unfinished downloads (`.part`, `.crdownload`, `.tmp`).
- The files that are there at the first start run too. To leave them out, set `first: skip`.
- kdeps remembers the files, so a restart does not run them again.
- For the lines of one file that grows, such as a log, use [`file:`](/reference/workflow/listeners).

## Hear when a service goes down

With `failures: 3`, three failed looks in a row start one run, and the first look that works again starts one more. One lost request starts no run.

<div v-pre>

```yaml
# workflow.yaml (part)
- id: site
  poll:
    tool: http_request
    every: 1m
    with:
      url: https://www.example.com/health
      failOnError: true              # an answer such as 500 is a failure too
    watch:
      value: statusCode
      failures: 3
```

```yaml
# resources/tell.yaml (part)
text: >-
  {{ input('watch').change == 'failed'
     ? 'The site is down: ' + input('watch').error
     : 'The site works again. It was down since ' + input('watch').since }}
```

</div>

## Run on a schedule

A `schedule:` listener starts a run at a time, with nothing to compare. This one runs at 08:00 on each weekday:

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - id: morning
        schedule:
          at: "8:00"                   # or 5pm, or a list: ["8:00", "17:00"]
          days: weekdays               # optional: without it, each day
          timezone: Europe/Amsterdam
```

| You want a run | Write |
|---|---|
| Each day at 8:00 | `at: "8:00"` |
| On some days of the week | `at: "8:00"` and `days: monday`, `days: mon-fri` or `days: [tuesday, friday]` |
| On the first or the last day of the month | `at: "8:00"` and `days: 1` or `days: last` |
| One time | `at: "2027-01-05 09:00"` |
| Each 15 minutes | `every: 15m` |
| On a pattern that these cannot say | `cron: "0 9 * 1-6 1"` (Mondays from January to June), with five fields: minute, hour, day of the month, month, day of the week |

The time is that of `timezone:`, or else of [the workflow](/reference/workflow/configuration#runtime). `kdeps run` must stay on for the schedule to work. To try the run now, use `kdeps run --tick morning`. [Listeners](/reference/workflow/listeners) has every key, and the [news digest tutorial](/tutorials/news-digest) builds a full project.

### A computer that is not always on

kdeps does not run the times that it missed while the computer was off. Let the schedule look each 10 minutes, and do the work one time a day:

<div v-pre>

```yaml
# workflow.yaml (part)
deploy:
  input:
    listen:
      - id: morning
        schedule:
          cron: "*/10 7-18 * * mon-fri"   # each 10 minutes, from 7:00 to 18:50
```

```yaml
# resources/list.yaml
actionId: list
validations:
  skip:                                   # today's work is done
    - get('lastDay', 'saved', '') == formatDate(now(), 'YYYY-MM-DD')
component:
  name: write_file
  with:
    file_path: list.txt
    content: "The list of {{ formatDate(now(), 'D MMMM') }}"
after:                                    # only when the step worked
  - set('lastDay', formatDate(now(), 'YYYY-MM-DD'), 'saved')
```

</div>

- The list is ready some minutes after you switch the computer on. When the step fails, kdeps tries again 10 minutes later.
- In a project with more steps, save `lastDay` in the last one, and write the same `skip:` in each step that does work.
- The agent must start with the computer: see [Keep an agent running](/deploy/keep-running).

## On a schedule and by hand, with a value that stays

One project can start by itself on a schedule and also when you ask, and each run can read what the last run saved. This agent gets a price list every 15 minutes, and tells if it changed since the last run. `POST /check` starts the same steps by hand.

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: stock-check
  version: "1.0.0"
  targetActionId: report
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /check              # by hand: POST /check
        methods: [POST]
  input:
    listen:
      - id: timer                 # by itself: every 15 minutes
        schedule:
          every: 15m
evals:
  - name: tells when a price changed
    request: {method: POST, path: /check}
    mock:
      fetch: {data: {items: [{name: tea, price: 3}]}}
    assert:
      status: 200
    then:
      - request: {method: POST, path: /check}
        mock:
          fetch: {data: {items: [{name: tea, price: 4}]}}
        assert:
          body:
            jsonPath:
              - {path: $.data.changed, equals: true}
```

```yaml
# resources/fetch.yaml
actionId: fetch
component:
  name: http_request
  with:
    url: https://shop.example/api/prices
    failOnError: true
```

<div v-pre>

```yaml
# resources/report.yaml
actionId: report
flow:
  requires: [fetch]
before:
  - set('old', get('prices', 'saved', []))      # what the run before this one saved
  - set('new', get('fetch').data.items)
  - set('count', get('count', 'saved', 0) + 1)
after:
  - set('prices', get('new'), 'saved')          # for the next run
  - set('count', get('count'), 'saved')
apiResponse:
  response:
    run: "{{ get('count') }}"
    changed: "{{ get('old') != get('new') }}"
    before: "{{ get('old') }}"
    now: "{{ get('new') }}"
```

</div>

```bash
kdeps test                 # the eval: no network, and it does not change the saved values
kdeps run --tick timer     # one run of the schedule now, then stop
kdeps run                  # the schedule and the API together
```

Start a run by hand while `kdeps run` is on:

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/check \
  -H "Authorization: Bearer $(kdeps config --token)"
```

```powershell [Windows (PowerShell)]
curl.exe -X POST http://localhost:16395/check `
  -H "Authorization: Bearer $(kdeps config --token)"
```

:::

```json
{"data":{"before":[{"name":"tea","price":3},{"name":"coffee","price":4}],"changed":true,"now":[{"name":"tea","price":3},{"name":"coffee","price":5}],"run":3},"success":true}
```

- A run of the schedule prints its result in the terminal of `kdeps run`, after `[listen timer]`. To send it somewhere, add a step such as `slack_post` or `email_send`.
- Both kinds of run read and write the same saved values, and the values stay after a restart. They are in `~/.kdeps/saved/stock-check.json`.
- Read a value that you set with `get('old')`. A bare name such as `last` or `now` can be the name of a function of kdeps, and then the expression fails.
- A step with `validations.routes` runs only for a request to that route, so leave it out of a step that the schedule needs too.

## What the run gets

The input of the run is the item, and `watch`:

| Field | Value |
|---|---|
| `input('watch').change` | `new`, `changed`, `failed`, or `works` (a service works again) |
| `input('watch').before`, `.now` | The last value and the value of this look. `diff(input('watch').before, input('watch').now)` gives the lines that changed: see [Compare two versions](/workflow/compare) |
| `input('watch').error`, `.since` | For `failed` and `works`: the error, and the time of the first failure |

`input()` is the whole input, which helps when you do not know the names of its fields yet.

## Remember something yourself

`watch:` compares one value. When your steps must remember more, such as the lowest price until now, keep it with `'saved'`:

<div v-pre>

```yaml
# resources/tell.yaml
actionId: tell
validations:
  skip:
    - get('lowest', 'saved') != nil and input('watch').now >= get('lowest', 'saved')
after:
  - set('lowest', input('watch').now, 'saved')
component:
  name: slack_post
  with:
    path: chat.postMessage
    body: {channel: "#deals", text: "A new lowest price: {{ input('watch').now }}"}
```

</div>

The value is there in the next run, also after a restart. See [Keep a value for the next run](/reference/workflow/data-access#keep-a-value-for-the-next-run).

## When the alert itself fails

To get a message when a run of the agent fails, or when it cannot reach what it watches, see [Get a message when an agent fails](/deploy/alerts).

If a run fails, for example because Slack does not answer, the next look starts it again, at most three times. Each step of the run then runs again too. A listener with `key:`, `delay:` or `debounce:` does not repeat a run.

## Read next

- [Input sources reference](/reference/workflow/listeners#watch) - every key of `watch:`
- [Reminders and follow-ups](/workflow/later) - look again at a time that a step chooses
- [Connectors](/workflow/resources/connectors) - where the message can go
- [Keep it running](/deploy/keep-running) - start the agent with the computer
