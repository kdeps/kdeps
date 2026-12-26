---
title: Watch for changes
description: Make an agent that looks at a web page, a price, a list or a service on a timer, and acts only when something changed.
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

Try it before you wait for a change. `--tick` looks one time and starts the run for what it finds, so this sends the message:

```bash
kdeps run --tick price
```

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

## What the run gets

The input of the run is the item, and `watch`:

| Field | Value |
|---|---|
| `input('watch').change` | `new`, `changed`, `failed`, or `works` (a service works again) |
| `input('watch').before`, `.now` | The last value and the value of this look |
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

If a run fails, for example because Slack does not answer, the next look starts it again, at most three times. Each step of the run then runs again too. A listener with `key:`, `delay:` or `debounce:` does not repeat a run.

## Read next

- [Input sources reference](/reference/workflow/input-sources#watch) - every key of `watch:`
- [Connectors](/workflow/resources/connectors) - where the message can go
- [Keep it running](/deploy/keep-running) - start the agent with the computer
