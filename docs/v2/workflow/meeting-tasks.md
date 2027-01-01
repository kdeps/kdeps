---
searchWords: meeting minutes action items tasks to-do todo decisions follow-up who does what deadline notes email thread whatsapp transcript standup
---

# Tasks and decisions from a meeting

After a meeting or a long email thread, you want to know who does what before when, and what was decided. If you ask a model to "write the minutes", a small one gives tasks to the wrong person, leaves tasks out, and works out the wrong day for "Thursday". With `harness.output.tasks`, the model reads each line and finds the tasks. kdeps checks that the names and the days are in the text, and works out the dates itself.

::: info Needs a kdeps release after 3.48.0
`harness.output.tasks` is new. Release 3.48.0 does not have it yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

| You have | Put in the prompt |
|---|---|
| Notes, or a transcript from Zoom, Teams or Meet | [`file('meeting.vtt')`](#a-meeting) |
| A recording | [The output of `transcribe_audio`](#from-a-recording) |
| A thread of emails, or the export of a chat | [The text, with who wrote it](#emails-and-chats) |

## A meeting

The prompt is the text itself, with no instruction:

<div v-pre>

```yaml
# resources/minutes.yaml
actionId: minutes
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ file('meeting.txt') }}"
  harness:
    output:
      tasks:
        date: 2027-01-04
```

</div>

`date` is the day of the meeting. For this text:

```text
Ann Lee: Do we launch the site on the first of February or wait for the photos?
Bo Smith: I would not wait. The old photos are fine.
Ann Lee: Okay, then we launch on February 1st with the old photos.
Ann Lee: Bo, can you book three rooms for the fair? Please do it before the end of the week.
Bo Smith: Sure, I'll do that.
```

the output is a record such as this one:

```json
{
  "tasks": [
    {
      "what": "Book three rooms for the fair",
      "who": "Bo Smith",
      "due": "2027-01-08",
      "when": "before the end of the week",
      "said": "Bo Smith: Sure, I'll do that."
    }
  ],
  "decisions": [
    {
      "what": "Launch the site on February 1st with the old photos",
      "said": "Ann Lee: Okay, then we launch on February 1st with the old photos."
    }
  ],
  "people": ["Ann Lee", "Bo Smith"],
  "check": []
}
```

| Field | What it has |
|---|---|
| `what` | The task or the decision, in the words of the model |
| `who` | Who does it. It is `null` when nobody takes it on. |
| `due` | The last day, as `2027-01-08`. It is `null` when nobody says it, or when kdeps does not know the day. |
| `when` | The words of the text that say so |
| `said` | The line of the text that the task comes from, so that you can look it up |
| `time` | When it was said in the recording or the chat, when the text has times |
| `check` | What a person should look at: `what`, and the `reason` |

What each task says, such as `what`, is still the work of a model. Let a person read the list before you send it. `said` makes that fast.

## Which day is it?

| In the text | `due`, for a meeting on Monday 4 January 2027 |
|---|---|
| `tomorrow` | 2027-01-05 |
| `by Thursday` | 2027-01-07: the first Thursday after the meeting |
| `this week`, `before the end of the week`, `before the weekend` | 2027-01-08: the Friday |
| `next week` | 2027-01-15: the Friday of that week |
| `Tuesday next week` | 2027-01-12 |
| `in two weeks` | 2027-01-18 |
| `end of the month` | 2027-01-31 |
| `the first week of February` | 2027-02-07 |
| `before 15 February` | 2027-02-15: the day that the text names |

- kdeps reads these words in English, Dutch, German, French, Spanish, Italian and Portuguese, and the names of days and months in about 70 languages. For other words, `when` has them, `due` is `null` and `check` says so.
- Without `date`, kdeps counts from the day that an email or a message was written. If the text has no such day, it counts from today.
- A task with a day in the past, such as `yesterday`, is probably done. It is in `check` and not in `tasks`.

## Settings

`tasks: true` has no settings. A map can have these:

| Key | What it does |
|---|---|
| `date` | The day of the meeting |
| `people` | Names of people who can get a task but do not speak in the text: `people: [Dana Cruz]`. Only these people and the speakers can be in `who`. |
| `language` | The language to write in, such as `nl`. The default is the language of the text. |
| `note` | More for the model: `note: This is the weekly meeting of the garden club.` |

## From a recording

<div v-pre>

```yaml
# resources/minutes.yaml
actionId: minutes
flow:
  requires: [transcribe]
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ transcriptText(output('transcribe')) }}"
  harness:
    output:
      tasks:
        people: [Ann Lee, Bo Smith]
```

</div>

See [Recordings, transcripts and subtitles](/workflow/recordings) for the step `transcribe`. Use `responseFormat: segments`, so that each task has its `time`.

The Whisper models do not say who speaks. Then `who` is only there when somebody says a name: "Bo, can you do that?". The transcript of Zoom, Teams or Meet has the names, so use that one when you can.

## Emails and chats

kdeps knows who wrote what in:

- a thread of emails, with the lines `From:` and `Date:` or `Sent:` before each one, also in Dutch, German, French, Spanish, Italian and Portuguese
- the export of a WhatsApp chat
- lines such as `Ann Lee: Good morning`

"Tomorrow" in an email of the 12th is the 13th, whatever `date` says.

For your own data, write the lines in this form first:

<div v-pre>

```yaml
    prompt: "{{ join(map(get('messages'), .user + ': ' + .text), '\n') }}"
```

</div>

## Use the tasks

A table in Excel:

<div v-pre>

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [minutes]
component:
  name: sheet_write
  with:
    file_path: tasks.xlsx
    columns: [who, what, due, when, said]
    rows: "{{ get('minutes').tasks }}"
```

</div>

The minutes as text:

<div v-pre>

```yaml
# resources/text.yaml
actionId: text
flow:
  requires: [minutes]
apiResponse:
  response:
    decisions: "{{ join(map(get('minutes').decisions, '- ' + .what), '\n') }}"
    tasks: "{{ join(map(get('minutes').tasks, '- ' + (.who ?? 'Nobody yet') + ': ' + .what + (.due ? ' (' + .due + ')' : '')), '\n') }}"
```

</div>

- <span v-pre>`{{ filter(get('minutes').tasks, .who == 'Bo Smith') }}`</span> has the tasks of one person, for an [email to each of them](/workflow/letters).
- [Reminders and later tasks](/workflow/later) and [calendars](/workflow/calendar) take `due` as it is.

## Long meetings

kdeps reads a long text in parts, and puts the lists together. A local model gets about 20 lines at a time, and 5 minutes for an answer when you set no `model.timeout`. When an answer is too late, kdeps asks for fewer lines, and the lists get worse. So give a slow computer more time, such as `timeout: 15m`. An hour of talk is about 500 lines. On a computer with no graphics card, that can take an hour or more, so give a long meeting to a model in the cloud, or run it [in the background](/workflow/long-requests).

## Test it with no model

In an [eval](/workflow/testing), the mock of the step has the lists. kdeps reads the names and the days of it as in a real run:

```yaml
# workflow.yaml
evals:
  - name: Bo has one week
    request: {method: POST, path: /minutes}
    mock:
      minutes:
        tasks:
          - {what: Book three rooms, who: Bo Smith, when: before the end of the week}
    assert:
      status: 200
      body:
        contains: "2027-01-08"
```

The words in `when` must be in the text, or the task has no `due`.

## Which model

We tried ten meetings, email threads and chats of 10 to 30 lines, in English, Dutch, German and French. `ministral3` (3 billion parameters) found 34 of 42 tasks with the right person, and 33 of those with the right day. It misses some tasks, and now and then lists one that is done already, or one task two times. Each text took 1 to 4 minutes on a computer with 4 processor cores and no graphics card.

`llama3.2` (1 billion) is too small for this, and kdeps says so in the log. A larger model finds more.

## Read next

- [LLM resource](/reference/resources/llm#tasks-from-a-meeting) - every key of `tasks`
- [Recordings, transcripts and subtitles](/workflow/recordings) - from a recording to text
- [Take data out of documents](/workflow/extract-data) - invoices, orders and forms
- [Write texts to your rules](/workflow/write-texts) - a summary of at most 100 words
