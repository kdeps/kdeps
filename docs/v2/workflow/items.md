---
title: Items iteration
description: Run a step one time for each entry of a list - one after the other or at the same time - and go on after a stop.
searchWords: list batch bulk each every row rows csv run a step for each row current item previous item values iterate foreach for-each resume continue restart interrupted checkpoint progress crash skip done continue a stopped list process many files records many texts batch stops in the middle
---

# Items iteration

With `items:`, a step runs one time for each entry of a list. The entries run in order, one at a time, or [at the same time](#items-at-the-same-time).

<div v-pre>

```yaml
# resources/answers.yaml
actionId: answers
flow:
  items: ["{{ input('questions') }}"]     # a list in the request
chat:
  model:
    name: llama3.2
  context:
    prompt: "{{ item }}"                  # the entry of this run
```

</div>

A later step reads all results with `get('answers')`: a list, in the order of the entries.

## Give the list

`items:` is always a YAML list. Write the entries, or one expression in <code v-pre>{{ }}</code> that gives a list:

<div v-pre>

| The list is | Write |
|---|---|
| In the file | `items: ["apple", "banana"]` |
| A field of the request | `items: ["{{ input('questions') }}"]` |
| The result of a step | `items: ["{{ get('fetch').data.products }}"]` |
| The rows of a CSV file | `items: ["{{ fromCSV(get('tickets.csv', 'file')) }}"]` |
| A part of a list | `items: ["{{ filter(get('orders'), .status == 'active') }}"]` |

</div>

Without the braces, an entry is plain text, and the step runs one time with that text. `kdeps validate` warns about it. When the expression has no value, the step does not run, and the log has a warning.

## Read the entry

| Write | You get |
|---|---|
| `item` | The entry: a text, a number, a list or an object |
| `item.name` | The field `name` of an entry that is an object |
| `item.index()` | Its number. The first one is 0 |
| `item.count()` | How many entries there are |
| `item.prev()`, `item.next()` | The entry before and after it, or null |

`get('current')`, `get('index')` and others give the same values: see [every form](/reference/workflow/items#the-item-object).

For example, this step writes a document one section at a time:

<div v-pre>

```yaml
# resources/sections.yaml
actionId: sections
flow:
  items: ["Introduction", "Main content", "Conclusion"]
chat:
  model:
    name: llama3.2
  context:
    prompt: |
      Write the section "{{ item }}", number {{ item.index() + 1 }} of {{ item.count() }}.
      {{ item.prev() != nil ? 'The section before it was: ' + item.prev() : 'This is the first section.' }}
```

</div>

## Leave out some entries

<div v-pre>

```yaml
# resources/urgent.yaml
actionId: urgent
flow:
  items: ["{{ input('tickets') }}"]
validations:
  skip:
    - item.priority != 'high'
chat:
  context:
    prompt: "Answer this ticket: {{ item.text }}"
```

</div>

An entry that is left out has no place in the results, and the log names it. When a [`check`](/workflow/validation) fails for an entry, the run stops. A condition that does not read the entry counts one time, for the full step.

## Items at the same time

With `parallel: true`, four entries run at the same time. Ten model calls of 2 seconds then take about 6 seconds, not 20:

<div v-pre>

```yaml
# resources/classify.yaml
actionId: classify
flow:
  items: ["{{ input('tickets') }}"]
  parallel: true
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ item }}"
  harness:
    output:
      choices: [billing, bug, question]     # the output of each item is {choice: LABEL}
```

</div>

- **Another number:** `parallel: 8`. Use it when the service that you call allows more, or fewer, calls.
- **The results** stay in the order of the entries.
- **Do not use it** when an entry needs the answer to the one before, or adds to a total with `set()`.
- **A local model** answers only [some calls at once](/reference/start/local-models#parallel-requests). The others wait, and that time counts for `timeout`.

[More about `parallel`](/reference/workflow/items#parallel): `set()`, files, and the default of four.

## When an item fails

The first entry that fails stops the step, and the error names it: `item execution failed (item 2 of 5): ...`. To go on with the others, set [`onError`](/reference/workflow/error-handling):

<div v-pre>

```yaml
# resources/fetch.yaml
actionId: fetch
flow:
  items: ["{{ input('urls') }}"]
  onError:
    action: continue
    fallback:
      failed: "{{ item }}"       # which entry failed
component:
  name: http_request
  with:
    url: "{{ item }}"
    method: GET
    failOnError: true            # an answer such as 404 is a failure too
```

</div>

A failed entry gets the `fallback` as its result. With no `fallback`, that is `{"_error": {"message": "...", "handled": true, "item": ...}}`. With `action: retry`, only the failed entry runs again. At the end, the log says how many failed: `failed: "3 of 400"`.

The `timeout` of a step counts for each entry, not for the full list.

## Long lists that stop

A list of 400 rows can take an hour. When row 300 fails, or when you press Ctrl+C, the results of the first 299 rows are lost. With `resume: true`, the next run goes on from row 300:

<div v-pre>

```yaml
# resources/classify.yaml
actionId: classify
flow:
  items: ["{{ fromCSV(get('tickets.csv', 'file')) }}"]
  resume: true
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ item.text }}"
  harness:
    output:
      choices: [billing, bug, question]
```

</div>

```text
$ kdeps run .          # the same command again
[ INFO] Goes on from an earlier run: these items are done
  actionID: "classify"  done: "299 of 400"
```

Later steps get the full list of results.

| `resume` | After a stop | After a run that completed |
|---|---|---|
| not set, `false` | the list starts again | the list starts again |
| `true` | goes on. The results count for 7 days | the list starts again |
| a time, such as `30d` or `12h` | goes on | only new, changed and failed items run. The others keep their result for that time |

Use a time for a file that grows: each run does only the rows that are new.

- **An entry that was in progress runs again.** Its work can be done two times, for example an email that it sent just before the stop.
- **A change of the entry or of the step** makes the entry run again. kdeps does not see a change in a web page, a database or `config.yaml`. To start the list again, run `kdeps clean items`.
- **In a container,** keep [its `~/.kdeps` on a volume](/deploy/docker#keep-the-data).

[When a kept result counts](/reference/workflow/items#when-a-kept-result-counts) has all the rules.

### See how far a list is

After 15 seconds, and then each minute, the log says how far the list is:

```text
[ INFO] Items done
  actionID: "classify"  done: "120 of 400"  time_left: "about 12m"
```

For a program, the state of a [background run](/workflow/long-requests#show-the-progress) has the same numbers.

## Read next

- [Items reference](/reference/workflow/items) - every form of `item`, more sources of a list, and the rules of `parallel` and `resume`
- [Lists of records](/workflow/lists) - sort, filter and count without a loop
- [Loop](/workflow/loop) - repeat a step until a condition is true
- [Error handling](/workflow/error-handling) - try again, or go on with a fallback
