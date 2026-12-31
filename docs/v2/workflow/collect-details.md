---
searchWords: form intake booking reservation appointment lead slot filling missing information follow-up question questionnaire
---

# Collect details in a chat

::: info Needs a kdeps release after 3.47.0
`harness.output.collect` is new. Release 3.47.0 does not have this yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

A booking needs a name, a date and a phone number. A support request needs an order number. People do not give all of it in one message: they write "a table for four tomorrow evening", and then ask if there is parking. This page shows how an agent takes the details out of the messages, asks for what is missing, and knows when it has everything.

With only a prompt and a JSON schema, a model fills every field, also with values that nobody gave, and forgets the name after two messages. With `harness.output.collect`, kdeps keeps what is known and checks each value.

| You want | Use |
|---|---|
| To say which details the agent needs | [`fields`](#a-booking) |
| Only good dates, numbers and phone numbers | [`type`, `min`, `max`, `enum`, `check`](#only-good-values) |
| Your own questions, in your language | [`ask` and `message`](#your-own-questions) |
| To ask "is this right?" at the end | [`confirm: true`](#ask-if-all-is-right) |
| To answer other questions in between | [A second chat step](#answer-other-questions-too) |
| A bot for Telegram, Slack, Discord or WhatsApp | [`session`](#in-a-chat-bot) |
| To see what is missing in an email or a letter | [One message](#one-message) |

## A booking

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: bookings
  version: 1.0.0
  targetActionId: reply
deploy:
  apiServer:
    routes: [{path: /chat, methods: [POST]}]
session:
  type: sqlite        # what is known stays when kdeps stops or starts again
  ttl: 24h
```

```yaml
# resources/collect.yaml
actionId: collect
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ get('message') }}"
  harness:
    output:
      collect:
        fields:
          name: the name of the person who books
          people:
            description: how many people come
            type: integer
            min: 1
            max: 12
          date:
            description: the day of the visit
            type: date
            min: today
          time:
            description: the time of the dinner
            type: time
            min: "17:00"
            max: "22:00"
          phone:
            type: phone
            country: NL
```

```yaml
# resources/reply.yaml
actionId: reply
flow:
  requires: [collect]
apiResponse:
  response:
    text: "{{ get('collect').question }}"
    booking: "{{ get('collect').values }}"
```

</div>

The prompt is only the message of the person. The output of the step after "Hi, a table for four tomorrow evening please" is:

```json
{
  "status": "asking",
  "complete": false,
  "values": {"people": 4, "date": "2027-01-01"},
  "question": "Please tell me: the name of the person who books",
  "field": "name",
  "told": ["date", "people"],
  "other": false,
  "missing": ["name", "time", "phone"],
  "problems": []
}
```

| Field | What it has |
|---|---|
| `question` | What to say to the person now. It is empty when the details are complete. |
| `values` | All that is known, from this message and the ones before it |
| `complete` | `true` one time: for the message that gave the last detail |
| `status` | `asking`, `complete` or `cancelled` |
| `field` | The field that `question` is about |
| `told` | The fields that this message gave or changed |
| `other` | `true` when the message is about something else, such as a question of the person |
| `missing` | The fields that the person must still give |
| `problems` | Values that are not good: `field`, `said` and `reason` |

- The person can give the details in any order, more than one at a time, and can change one later: "make it 5 people".
- The questions come in the order of `fields`. An empty message gets the first question, to start the conversation.
- A value counts only when its words are in the message. If the model makes up a name, kdeps leaves it out.
- kdeps itself reads dates and times in English, phone numbers, email addresses, web addresses and bank account numbers. A message with nothing else in it, such as `06 12345678` or `tomorrow 8pm`, does not go to the model.

kdeps keeps the values in the [session](/workflow/sessions) of the caller. A browser does that by itself with a cookie. Another client sends the same `X-Session-Id` header with each message. Without a session, each message starts again.

## Save it when it is complete

A step that saves or sends the details runs only when `complete` is true:

<div v-pre>

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [collect]
validations:
  skip:
    - "!get('collect').complete"
component:
  name: write_file
  with:
    file_path: "bookings/{{ uuid() }}.json"
    content: "{{ toJSON(get('collect').values) }}"
```

</div>

After that, kdeps forgets the values, so the next message starts a new booking and does not save this one again. When a step sends the details to a service that can fail for a moment, add [`flow.onError` with `retry`](/workflow/error-handling), so that the person does not have to start again. Give the person an answer of your own when `question` is empty:

<div v-pre>

```yaml
    text: "{{ get('collect').complete ? 'Thank you. See you then!' : get('collect').question }}"
```

</div>

The message `cancel` or `stop` ends it: `status` is `cancelled`, and kdeps forgets the values. For other words, write `stop: [cancel, annuleren]`.

## Only good values

| Key | What it does |
|---|---|
| `type` | `text` (the default), `integer`, `number`, `boolean`, `date`, `time`, `email`, `phone`, `url` or `iban` |
| `min`, `max` | The limits of a number, a date or a time. A date can be in words: `today`, `in 3 months`. Write a time in quotes. |
| `enum` | The only values that are good: `enum: [inside, terrace]` |
| `pattern` | A regular expression that a text must match |
| `country` | The country of a phone number with no country code |
| `optional` | `true`: the details are complete without it. With `ask`, the person gets the question one time. |
| `check` | An expression that is true for a good value. `value` is the value, and `values` has the other fields. |

A date is stored as `2027-01-01`, a time as `19:30` and a phone number as `+31612345678`. "Half past seven" is `19:30` when `min` and `max` allow only the evening.

When a value is not good, kdeps does not keep it. The question then starts with the reason: `It must be 12 or less. Please tell me: how many people come`.

<div v-pre>

```yaml
          date:
            type: date
            min: today
            check: formatDate(value, 'dddd') != 'Monday'
            message: "We are closed on Mondays."
```

</div>

`check` can also use the output of an earlier step, such as the days that are full: `not (value in get('fullDays'))`, with `fullDays` in `flow.requires`.

## Your own questions

`ask` is the question for a field, and `message` is what the person reads when the value is not good. They can use the values that are known:

<div v-pre>

```yaml
          people:
            type: integer
            max: 12
            ask: "Hello {{ values.name }}, with how many people?"
            message: "{{ value }} is too many: we have tables for 12."
```

</div>

In `message`, `value` is what the person said. The questions that kdeps makes itself are in English. For an agent in another language, write `ask`, `message`, `confirm` and `change` in that language.

## Ask if all is right

With `confirm: true`, kdeps shows the values and asks before it is complete:

```text
Is this right?
- name: Anna Smit
- people: 4
- date: 2027-01-01
- time: 19:30
- phone: +31612345678
```

After "yes", `complete` is true. After "no, with 5", kdeps changes the value and asks again. After only "no", it asks what to change. Write your own texts with `confirm` and `change`:

<div v-pre>

```yaml
      collect:
        confirm: "A table for {{ values.people }} on {{ formatDate(values.date, 'dddd D MMMM') }} at {{ values.time }}, right?"
        change: What must be different?
```

</div>

Use this for everything that costs money or time. A model can put a word in the wrong field, and the person sees it here.

## Answer other questions too

"Do you have parking?" gives no detail, so `other` is true. A second chat step answers it, and then asks the question again:

<div v-pre>

```yaml
# resources/talk.yaml
actionId: talk
flow:
  requires: [collect]
validations:
  skip:
    - "!get('collect').other"
chat:
  model:
    name: ministral3
  context:
    scenario:
      - role: system
        prompt: |
          You work for restaurant De Kade. Parking is free behind the building. We are closed on Mondays.
          Answer in one or two sentences. Do not ask a question.
    prompt: "{{ get('message') }}"
```

```yaml
# resources/reply.yaml
actionId: reply
flow:
  requires: [collect, talk]
apiResponse:
  response:
    text: "{{ trim((output('talk')?.message.content ?? '') + ' ' + get('collect').question) }}"
```

</div>

## In a chat bot

A bot has no HTTP session. Name the conversation with `session`, for example with the id of the chat:

<div v-pre>

```yaml
      collect:
        session: "{{ input('message').chat.id }}"
```

</div>

kdeps keeps these values with the [saved values](/reference/workflow/data-access#keep-a-value-for-the-next-run) of the workflow, in `~/.kdeps/saved`. A conversation with no message for 7 days is forgotten.

## What you know already

Do not ask a customer for a name that is in your database. `have` is a record with the names of the fields:

<div v-pre>

```yaml
      collect:
        have:
          name: "{{ get('customer').name }}"
          phone: "{{ get('customer').phone }}"
```

</div>

A value that is empty or not good for its field is left out, and the person gets the question.

## One message

`collect` also works for one email or letter, with no conversation. `missing` tells what to ask the sender for:

<div v-pre>

```yaml
# resources/check.yaml
actionId: check
flow:
  items: ["{{ fromCSV(file('emails.csv')) }}"]
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ item.text }}"
  harness:
    output:
      collect:
        fields:
          order: {description: the order number, pattern: '^\d{6}$'}
          problem: what is wrong with the product
```

</div>

With `flow.items`, each message stands on its own: kdeps keeps nothing for the next one.

## Test it with no model

In an [eval](/workflow/testing), the mock of the step has the values that the message gives. Your limits and checks apply to them:

```yaml
# workflow.yaml
evals:
  - name: a table for 20 is too large
    request: {method: POST, path: /chat, body: {message: a table for 20}}
    mock:
      collect: {people: 20}
    assert:
      status: 200
      body:
        contains: It must be 12 or less
```

## Which model

A model of 3 billion parameters such as `ministral3` is a good start. `llama3.2` (1 billion) is faster, but it misses details, so it asks for them again, and it can put words in the wrong field. Use `confirm: true` with it.

## Read next

- [LLM resource](/reference/resources/llm#details-from-a-conversation) - every key of `collect`
- [Chat bots](/workflow/chat-bots) - Telegram, Slack, Discord and WhatsApp
- [Email addresses, phone numbers and names](/workflow/contact-details) - check a value in a form
- [Calendars and appointments](/workflow/calendar) - put the booking in a calendar
