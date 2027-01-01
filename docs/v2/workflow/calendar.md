---
title: Calendars and appointments
description: Make an agent that reads your calendar, offers free times, makes appointments and sends invitations.
---

# Calendars and appointments

An agent can read a calendar, find the times that are free, make an appointment and invite people. It works with every calendar that has an address for iCal, with an `.ics` file, and with a calendar server (CalDAV).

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

For iCloud, Nextcloud, Fastmail and other servers with CalDAV, an agent can also [write in the calendar](#use-a-calendar-on-a-server).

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

## Make an appointment

`calendar_write` adds an event to an `.ics` file. The file is made when it is not there.

<div v-pre>

```yaml
# resources/visit.yaml
actionId: visit
component:
  name: calendar_write
  with:
    calendar: data/bookings.ics
    title: "Visit of {{ get('name') }}"
    start: 2027-01-04T10:30
    minutes: 30
    if_free: true
```

</div>

`get('visit').done` is `added`, and `get('visit').event` is the event with its `id`. With `if_free: true`, `done` is `busy` when there is another event at that time. Then nothing is written, and `conflicts` has the other events. `if_free` looks in the file, and in `CALENDAR_URL` when it is set.

| To do this | Write |
|---|---|
| An event of whole days | `start: 2027-01-04` and `end: 2027-01-06`, the last day |
| An event that repeats | `repeat: weekly`, or `daily`, `weekdays`, `monthly`, `yearly`, or a rule such as `FREQ=WEEKLY;BYDAY=TU;COUNT=10` |
| Change an event | `id` and only what changes |
| Cancel an event | `id` and `cancel: true` |
| Change or cancel one day of an event that repeats | `id` and `occurrence`, the `start` that `calendar_read` gives |
| Get a reminder | `reminder: 15`, in minutes |
| Prevent a second event when a call comes twice | An `id` of your own, such as `order-12` |

Runs that write to the same file at the same time wait for each other.

## Use a calendar on a server

With CalDAV, an agent reads and changes the calendar that you see on your phone. iCloud, Nextcloud, Fastmail, Radicale and many other providers have it. Google and Microsoft do not take a password for it: for these, read the iCal address and [send invitations](#take-bookings-and-send-invitations) to your own address.

```bash
kdeps secret set caldav_url         # or CALDAV_URL, CALDAV_USERNAME and CALDAV_PASSWORD in .env
kdeps secret set caldav_username
kdeps secret set caldav_password    # iCloud, Fastmail, Nextcloud: an app password
```

| Provider | `caldav_url` |
|---|---|
| iCloud | `https://caldav.icloud.com` |
| Fastmail | `https://caldav.fastmail.com` |
| Nextcloud | `https://cloud.example.com/remote.php/dav` |
| Another one | The CalDAV address in the help of the provider, or the address of one calendar |

kdeps finds the calendars of the account. `calendar_read` and `calendar_free` use all of them, and `caldav:` with a name is one of them:

<div v-pre>

```yaml
# resources/visit.yaml
actionId: visit
component:
  name: calendar_write
  with:
    calendar: "caldav:Work"       # not necessary when the account has one calendar
    title: "Visit of {{ get('name') }}"
    start: "{{ get('start') }}"
    minutes: 30
    if_free: true
```

</div>

- The inputs are the same as for a file. `if_free` looks in all calendars of the account.
- To change or cancel, the `id` is sufficient. kdeps finds the calendar.
- When somebody else changes the same event at that moment, kdeps reads it again and makes the change in the new version.
- Some servers, such as iCloud, send the invitations to `attendees` themselves. Then do not send one with `email_send` too.
- The password goes only to the site in `caldav_url`, and only over `https`, or to a server on this computer or the local network.

## Take bookings and send invitations

This API books a visit when the time is one of the free times. The visitor gets an email with buttons to accept, and the mail program puts the visit in their calendar. It uses the [account for email](/workflow/resources/email).

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: booking
  version: "1.0.0"
  targetActionId: answer
deploy:
  runtime:
    timezone: Europe/Amsterdam
  apiServer:
    routes:
      - path: /book
        methods: [POST]
```

```yaml
# resources/slots.yaml
actionId: slots
component:
  name: calendar_free
  with:
    calendar: data/bookings.ics
    minutes: 30
```

```yaml
# resources/book.yaml
actionId: book
flow:
  requires: [slots]
validations:
  required: [name, email, start]
  check:
    - get('start') in map(get('slots').slots, .start)
  error:
    code: 409
    message: This time is not free
component:
  name: calendar_write
  with:
    calendar: data/bookings.ics
    title: "Visit of {{ get('name') }}"
    start: "{{ get('start') }}"
    minutes: 30
    attendees: "{{ [{email: get('email'), name: get('name')}] }}"
    if_free: true                             # two visitors can ask at the same moment
    invite: "data/invite-{{ info('ID') }}.ics"
```

```yaml
# resources/mail.yaml
actionId: mail
flow:
  requires: [book]
validations:
  skip:
    - get('book').done == 'busy'
component:
  name: email_send
  with:
    to: "{{ get('email') }}"
    subject: "Your visit on {{ formatDate(get('start'), 'D MMMM, HH:mm') }}"
    text: See you then.
    attachments: ["{{ get('book').invite }}"]
```

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [book, mail]
apiResponse:
  statusCode: "{{ get('book').done == 'busy' ? 409 : 200 }}"
  response:
    done: "{{ get('book').done }}"
    start: "{{ get('book').event.start }}"
```

</div>

- `email_send` sees that the `.ics` file is an invitation, and sends it as one. The sender is `EMAIL_ADDRESS`.
- To move or cancel a visit, call `calendar_write` with its `id` and `invite`, and send the new file. The mail program of the visitor changes or removes the visit.
- To see the visits in your own calendar too, add yourself to `attendees` and to `to`. Use an address that is not `EMAIL_ADDRESS`.
- For your other appointments, use `calendar: data/bookings.ics, https://...` in `calendar_free`.

## Let a chat answer questions about the calendar

<div v-pre>

```yaml
# resources/assistant.yaml
actionId: assistant
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ get('q') }}"
    scenario:
      - role: system
        prompt: "You plan appointments. It is now {{ formatDate(now(), 'dddd D MMMM YYYY HH:mm') }}."
  loop:
    tools: [calendar_read, calendar_free]
```

</div>

With `calendar_write` in `tools`, the chat can also make appointments. It needs the [permission mode](/reference/agent-loop/tools) `workspace-write`, as `write_file` does.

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
| `an iCal address is only to read` | Write to a file and send the invitation by email, or use a calendar on a server |
| `... refused the sign-in` | Make an app password in the security settings of the account |
| `... is not a calendar server, or CALDAV_URL needs a longer address` | Look for CalDAV in the help of the provider |
| `the account has more than one calendar` | Set `calendar: "caldav:Work"` with one of the names |
| `... is not there yet, so it has no events` in `notes` | The file is made by the first `calendar_write`. If you expected events, look at the path |

## Read next

- [Email components](/workflow/resources/email) - the account, and the other inputs of `email_send`
- [Expression functions](/reference/expression-functions#date-time) - write and compare dates
- [Watch for changes](/workflow/watch) - start a run when something changes
