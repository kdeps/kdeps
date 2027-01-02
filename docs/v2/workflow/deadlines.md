# Deadlines, working days and opening hours

A support agent says when a ticket is due. An order agent says when a parcel ships. A chat bot says whether the shop is open, and when it opens again. A model that counts days itself forgets the weekend or the holiday. kdeps counts in a step.

| You want | Write | Result |
|---|---|---|
| A date some days later | [`dateAdd('2026-12-30', 3)`](#a-date-that-is-later) | 2 January 2027 |
| One month later | [`dateAdd('2026-01-31', 1, 'month')`](#a-date-that-is-later) | 28 February 2026 |
| Three working days later | [`addWorkingDays('2026-12-30', 3)`](#working-days) | Monday 4 January 2027 |
| The working days until a date | [`workingDays(now(), get('due'))`](#working-days) | `7` |
| Is it a working day? | [`isWorkingDay(date)`](#working-days) | `true` |
| The same, without the holidays of a country | [`addWorkingDays('2026-12-30', 3, 'NL')`](#the-holidays-of-a-country) | Tuesday 5 January 2027 |
| The holidays of a year | [`publicHolidays('NL', 2027)`](#the-holidays-of-a-country) | A list with dates and names |
| Four working hours later | [`addWorkingHours(now(), 4, 'Mon-Fri 09:00-17:00')`](#working-hours) | A date |
| The working hours between two moments | [`workingHours(from, to, 'Mon-Fri 09:00-17:00')`](#working-hours) | `2.5` |
| The first day of the month | [`startOf(now(), 'month')`](#the-start-and-the-end-of-a-period) | 1 December 2026, 00:00 |
| The end of the quarter | [`endOf(now(), 'quarter')`](#the-start-and-the-end-of-a-period) | 31 December 2026, 23:59:59 |
| The day of the week, the week, the quarter | [`weekday(date)`, `weekNumber(date)`, `quarter(date)`](#the-day-of-the-week-the-week-and-the-quarter) | `3`, `53`, `4` |
| Is the shop open? | [`isOpen('Mon-Fri 09:00-17:00')`](#opening-hours) | `true` |
| When does it open again? | [`nextOpen('Mon-Fri 09:00-17:00')`](#opening-hours) | Monday 09:00 |
| A date in words | [`date('tomorrow')`, `date('next friday')`](#dates-in-words) | A date |

Each function takes a date as `now()`, `date(...)`, or a text or Unix time that [`date()`](/reference/expression-functions#date-value-format-zone-language) can read. A function that gives a date gives one that you can compare, calculate with and write with [`formatDate`](/reference/expression-functions#formatdate-date-format-zone-language). Try one in a terminal:

```bash
kdeps eval "formatDate(addWorkingDays('2026-12-30', 3), 'dddd D MMMM YYYY')"
# Monday 4 January 2027
```

## An example: when is the ticket due?

A ticket is due three working days after it came in. The holidays of the Netherlands are not working days. The answer also says whether the support desk is open now.

<div v-pre>

```yaml
# resources/due.yaml
actionId: due
before:
  - set('holidays', 'NL')
  - set('hours', 'Mon-Fri 09:00-17:30, Sat 10:00-14:00')
apiResponse:
  response:
    due: "{{ formatDate(addWorkingDays(get('created'), 3, get('holidays')), 'dddd D MMMM YYYY') }}"
    daysLeft: "{{ workingDays(now(), addWorkingDays(get('created'), 3, get('holidays')), get('holidays')) }}"
    openNow: "{{ isOpen(get('hours'), now(), 'Europe/Amsterdam', get('holidays')) }}"
    opensAt: "{{ formatDate(nextOpen(get('hours'), now(), 'Europe/Amsterdam', get('holidays')), 'dddd HH:mm', 'Europe/Amsterdam') }}"
```

</div>

## A date that is later

`dateAdd(date, amount, unit?)` gives the date that is `amount` units later. An amount below zero gives an earlier date. Without a unit, the amount is in days. The amount can also be a text with its unit: `dateAdd(now(), '2 hours')`, `dateAdd(get('start'), '1 day and 3 hours')`.

```yaml
dateAdd(now(), 3)                        # three days from now, at the same time of day
dateAdd('2026-12-30', 2, 'weeks')        # 2027-01-13
dateAdd('2026-01-31', 1, 'month')        # 2026-02-28: February has no day 31
dateAdd(get('start'), 1, 'year')         # one year later
dateAdd(now(), -90, 'minutes')           # an hour and a half ago
```

The unit is `seconds`, `minutes`, `hours`, `days`, `weeks`, `months`, `quarters` or `years`. A month, a quarter and a year keep the day of the month. When the new month is too short, the result is its last day. `now().AddDate(0, 1, 0)`, the way of Go, gives 3 March for one month after 31 January.

A day later is the same time on the next day, also on the day that the clock changes. `now() + duration('24h')` is 24 hours later, which is then another time of day.

## Working days

A working day is a day that is not in the weekend and not a holiday.

```yaml
addWorkingDays('2026-12-30', 3)                      # 2027-01-04: Thursday, Friday, then Monday
addWorkingDays('2026-12-30', 3, ['2027-01-01'])      # 2027-01-05: 1 January is a holiday
addWorkingDays(now(), -2)                            # two working days ago
workingDays('2026-12-30', '2027-01-08')              # 7
workingDays(now(), get('due'), get('holidays'))      # the working days that are left
isWorkingDay('2027-01-02')                           # false: a Saturday
```

- `addWorkingDays(date, days, holidays?, weekend?)` keeps the time of day. With `0` days it gives the date when that is a working day, else the next working day.
- `workingDays(from, to, holidays?, weekend?)` counts the working days after the day of `from`, up to and with the day of `to`: Monday to Friday of one week is 4, as the days between them. It is below zero when `to` comes first.
- **holidays** is a [country](#the-holidays-of-a-country) such as `'NL'`, a date, or a list of these: `['NL', '2026-12-24']` adds a day that your company is closed.
- **weekend** is a list of days, for a week that does not rest on Saturday and Sunday: `['fri', 'sat']`. Give `nil` for no holidays: `addWorkingDays(date, 3, nil, ['fri', 'sat'])`.

## The holidays of a country

kdeps knows the public holidays of 250 countries and territories, and of their regions, from 2020 to 2040. Write the country where a function takes holidays:

```yaml
addWorkingDays('2026-12-30', 3, 'NL')                # 2027-01-05: 1 January is a holiday
workingDays(now(), get('due'), 'DE-BY')              # Bavaria has more holidays than Germany as a whole
isWorkingDay('2027-01-03', 'SA')                     # true: a Sunday in Saudi Arabia
addWorkingDays(now(), 5, ['NL', 'BE'])               # a day counts when both countries work
addWorkingDays(now(), 5, ['NL', '2026-12-24'])       # and one more day off
isOpen(get('hours'), now(), 'Europe/Amsterdam', 'NL')
publicHolidays('NL', 2027)                           # [{date: '2027-01-01', name: "New Year's Day"}, ...]
holidayName('2027-04-27', 'NL')                      # King's Day; nothing on another day
```

- A country is its code of two letters (`NL`) or its name (`Netherlands`, `Japan`). A region is its code after a dash: `DE-BY`, `US-CA`, `CA-QC`, `GB-SCT`. A region that kdeps does not know is an error that lists the regions of the country.
- `GB` is England. Write `GB-SCT`, `GB-WLS` or `GB-NIR` for Scotland, Wales or Northern Ireland.
- The country also sets the weekend: Friday and Saturday in Saudi Arabia. The `weekend` that you give comes first. Weekend days that people work for a longer holiday, as in China, are working days.
- `publicHolidays(country, year?)` gives the holidays of this year when you leave out the year.
- A date outside the years that kdeps knows is an error, so a count is never wrong without a word.

::: warning Check the days that matter
The dates are those of the open source package [holidays](https://github.com/vacanza/holidays). A government can still add or move a holiday, and China publishes its working weekends once a year. Holidays that follow the moon are estimates in later years: their name says `(estimated)`. A public holiday is also not always a day off in each company. Add your own days to the list, or give a list of only your days.
:::

## Working hours

A support contract often counts in hours that the desk is open: an answer within four working hours.

```yaml
addWorkingHours('2026-12-31 16:00', 4, 'Mon-Fri 09:00-17:00')               # 2027-01-01 12:00
addWorkingHours('2026-12-31 16:00', 4, 'Mon-Fri 09:00-17:00', '', 'NL')     # 2027-01-04 12:00
workingHours(get('created'), now(), 'Mon-Fri 09:00-17:00')                  # the working hours that a ticket waits
workingHours(get('created'), now(), get('hours'), 'Europe/Amsterdam', 'NL') > 8   # is it late?
```

- `addWorkingHours(date, amount, hours, zone?, holidays?)` gives the moment at which the desk has been open for that many hours. `1.5` is an hour and a half.
- `workingHours(from, to, hours, zone?, holidays?)` counts the hours that the desk is open between two moments. It is below zero when `to` comes first.
- **hours** is a text as in [Opening hours](#opening-hours), and **zone** is the time zone of the desk.

## The start and the end of a period

`startOf(date, unit)` gives the first moment of the period that the date is in, and `endOf(date, unit)` its last second. The unit is `hour`, `day`, `week`, `month`, `quarter` or `year`. A week starts on Monday.

```yaml
startOf(now(), 'day')                    # today at 00:00
endOf(now(), 'month')                    # the last day of this month, 23:59:59
filter(get('orders'), date(.date) >= startOf(now(), 'month'))                 # the orders of this month
filter(get('orders'), date(.date) < startOf(now(), 'week') && date(.date) >= dateAdd(startOf(now(), 'week'), -1, 'week'))   # of last week
formatDate(endOf(dateAdd(now(), 1, 'month'), 'month'))                        # the last day of next month
```

## The day of the week, the week and the quarter

```yaml
weekday('2026-12-30')                    # 3: 1 is Monday, 7 is Sunday
weekday(now()) > 5                       # is it Saturday or Sunday?
weekNumber('2026-12-30')                 # 53: the ISO week
quarter('2026-12-30')                    # 4
formatDate(now(), 'dddd')                # Wednesday: the name of the day
```

These read the date in the time zone of the workflow, or in the zone of the date. For another zone: `weekday(now().In(timezone('Asia/Tokyo')))`.

## Opening hours

Write the opening hours as a text: the days, then the times.

```yaml
isOpen('Mon-Fri 09:00-17:00')                                   # is it open now?
isOpen('Mon-Fri 09:00-17:00, Sat 10:00-14:00', get('when'))     # at another moment
isOpen('Mon-Fri 9am-5pm', now(), 'Europe/Amsterdam')            # the hours are those of Amsterdam
nextOpen('Mon-Fri 09:00-17:00')                                 # now when it is open, else the next opening
closesAt('Mon-Fri 09:00-12:00 13:00-17:00')                     # 12:00 in the morning; nothing when it is closed
isOpen(get('hours'), now(), 'Europe/Amsterdam', get('holidays'))   # closed on the holidays
```

| In the text | Meaning |
|---|---|
| `Mon`, `Monday`, `Mon-Fri`, `Mon, Wed` | A day, a range of days, or some days. The names are English. |
| `daily`, `weekdays`, `weekends` | Every day, Monday to Friday, Saturday and Sunday |
| `09:00-17:00`, `9-17`, `9am-5:30pm` | A time. More than one for a day with a break: `09:00-12:00 13:00-17:00` |
| `22:00-02:00` | A time that ends after midnight, on the next day |
| `closed` | The days before it are closed: `daily 9-17, Sun closed` |
| `24/7` | Always open |
| `,` or `;` | Between the parts. Times with no day before them are for every day. |

- **date**: the moment to check. Left out, it is now.
- **zone**: the time zone of the place, such as `Europe/Amsterdam`. Left out, it is the time zone of the workflow ([`deploy.runtime.timezone`](/reference/workflow/configuration#runtime)), or the zone of the date. Set it when the server and the place are not in the same zone.
- **holidays**: a [country](#the-holidays-of-a-country) or a list of dates on which the place is closed.

`nextOpen` gives the date itself when the place is open at it. `closesAt` gives nothing when the place is closed, so `closesAt(hours) ?? 'closed'` writes a word for that.

<div v-pre>

```yaml
# resources/reply.yaml
actionId: reply
before:
  - set('hours', 'Mon-Fri 09:00-17:30')
apiResponse:
  response:
    message: "{{ isOpen(get('hours')) ? 'We are open until ' + formatDate(closesAt(get('hours')), 'HH:mm') + '.' : 'We are closed. We open again ' + timeAgo(nextOpen(get('hours'))) + '.' }}"
```

</div>

## Dates in words

`date()` reads these English words, counted from now in the time zone of the workflow. A day in words is at 00:00.

| Text | Date |
|---|---|
| `now`, `today`, `tomorrow`, `yesterday` | The moment now, and the three days at 00:00 |
| `friday`, `next friday`, `on friday` | The first Friday after today |
| `this friday` | Today when today is a Friday, else the first Friday after today |
| `last friday` | The last Friday before today |
| `in 3 days`, `in 2 weeks`, `in a month`, `in 90 minutes`, `in 1 hour and 30 minutes` | That much later |
| `9:00`, `at 5pm`, `noon` | That time today |
| `tomorrow 9:00`, `friday at 5pm`, `2027-01-05 at 9` | That day at that time |
| `3 days ago`, `a year ago` | That much earlier |

```yaml
date('tomorrow')                         # tomorrow at 00:00
dateDiff('today', get('due'))            # the days until the due date
addWorkingDays('today', 5)               # five working days from today
date(get('when')) ?? now()               # what a model or a person wrote, else now
```

Every function that takes a date reads these words. A text that kdeps cannot read is an error, as before: `date('someday')`.

## Check before a run

`kdeps validate` reports a unit, a country or opening hours in quotes that kdeps cannot read, and names the function of kdeps for a name from another language:

```text
dateAdd(): unknown unit "fortnights": write seconds, minutes, hours, days, weeks, months, quarters or years
isOpen(): "25:00" is not a time of day: write opening hours as 'Mon-Fri 09:00-17:00, Sat 10:00-14:00'
addBusinessDays() is not a function of kdeps: write addWorkingDays(date, 3), or addWorkingDays(date, 3, 'NL') with the holidays of a country
```

## See also

- [Money, units and durations](/workflow/amounts): `dateDiff`, `timeAgo`, `formatDuration`
- [Calendars and appointments](/workflow/calendar): free times and invitations
- [Expression functions reference](/reference/expression-functions#date-time)
- `kdeps explain functions deadlines` lists these functions in a terminal (`explain functions` is new after 3.50.0. In 3.50.0 and older, the command is `functions`.)
