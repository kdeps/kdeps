---
title: Calendars and appointments
description: Make an agent that reads your calendar and offers free times, with Google Calendar, Outlook, iCloud or an .ics file.
---

# Calendars and appointments

An agent can read a calendar and find the times that are free. It works with every calendar that has an address for iCal, and with an `.ics` file.

## Connect your calendar

Copy the address of the calendar:

| Calendar | Where the address is |
|---|---|
| Google Calendar | Settings, the name of the calendar, **Secret address in iCal format** |
| Outlook | Settings, Calendar, Shared calendars, **Publish a calendar**, the ICS link |
| iCloud | Calendar app, share the calendar as a **Public Calendar**, the `webcal://` link |
| Another program | The link to export or to subscribe, or an `.ics` file |

Everybody who has the address can read the calendar, so keep it as a secret:

```bash
kdeps secret set calendar_url      # or CALENDAR_URL in .env
```

For more than one calendar, put commas between the addresses. A program can need some minutes, and Google up to some hours, before a new event is at the address.

## Read the events

<div v-pre>

```yaml
# resources/agenda.yaml
actionId: agenda
component:
  name: calendar_read
  with:
    from: "{{ formatDate(now()) }}"
    to: "{{ formatDate(now()) }}"      # this day is in the period
```

</div>

`get('agenda').events` is the list:

```json
[{"id": "7k2", "title": "Standup", "start": "2027-01-04T09:00:00+01:00", "end": "2027-01-04T09:30:00+01:00",
  "allDay": false, "busy": true, "repeats": true, "calendar": "Work"}]
```

- An event that repeats is in the list for each day that it takes place. A day that was moved or cancelled is correct too.
- `location`, `description`, `url`, `organizer`, `attendees` and `status` are there when the event has them.
- For an event of whole days, `allDay` is `true`, and `start` and `end` are the first and the last day: `2027-01-08`.
- Without `from` and `to`, the period is the next 7 days, today included.
- `query: dentist` gives only the events with this text.
- `calendar: data/team.ics` reads a file, or another address.

This step writes the day as text:

<div v-pre>

```yaml
# resources/brief.yaml
actionId: brief
flow:
  requires: [agenda]
apiResponse:
  response: "{{ join(map(get('agenda').events, (.allDay ? 'All day' : formatDate(.start, 'HH:mm')) + ' ' + .title), '\\n') }}"
```

</div>

To get it every morning, add a [schedule](/reference/workflow/input-sources).

## Find free times

<div v-pre>

```yaml
# resources/free.yaml
actionId: free
component:
  name: calendar_free
  with:
    minutes: 45
    hours: "09:00-12:30, 13:30-17:00"
    weekdays: mon-thu
    gap: 15                            # minutes before and after each event
```

</div>

`get('free').slots` is a list such as `[{"start": "2027-01-04T09:45:00+01:00", "end": "2027-01-04T10:30:00+01:00"}]`.

| Input | What it does | Without it |
|---|---|---|
| `minutes` | How long the appointment takes | 30 |
| `from`, `to` | The period. The day in `to` is in it | From now, 7 days |
| `hours`, `weekdays` | When an appointment is possible | `09:00-17:00`, `mon-fri` |
| `gap` | Minutes that stay free around each event | 0 |
| `step` | Minutes between two offers: `step: 15` offers 9:00, 9:15 and 9:30 | The same as `minutes` |
| `limit` | The most free times | 50 |

With more than one calendar, a time is free when it is free in all of them. An event that does not block the time, such as a birthday, does not count.

## Let a chat answer questions about the calendar

<div v-pre>

```yaml
# resources/assistant.yaml
actionId: assistant
chat:
  context:
    prompt: "{{ get('q') }}"
    scenario:
      - role: system
        prompt: "You plan appointments. It is now {{ formatDate(now(), 'dddd D MMMM YYYY HH:mm') }}."
  loop:
    tools: [calendar_read, calendar_free]
```

</div>

The model does not see the address of the calendar. It does see the titles and the descriptions of the events, so for a chat with visitors give it only `calendar_free`.

## Time zones

The times are in the [time zone of the workflow](/reference/workflow/configuration#runtime), also when an event was made in another one. On a server, set it:

```yaml
# workflow.yaml
deploy:
  runtime:
    timezone: Europe/Amsterdam
```

`timezone: America/New_York` in a step gives the times, and the working hours, of another place.

## When it does not work

| Message | What to do |
|---|---|
| `it answered 404 Not Found` | The address changed or was reset. Copy it again |
| `it answered with something else than a calendar` | This is the address of a page. Copy the one for iCal or ICS |
| `the event "..." is not in the list` in `notes` | The event has a date or a repeat that kdeps cannot read. The other events are there |

## Read next

- [Email components](/workflow/resources/email) - send the times to somebody
- [Expression functions](/reference/expression-functions#date-time) - write and compare dates
- [Watch for changes](/workflow/watch) - start a run when something changes
