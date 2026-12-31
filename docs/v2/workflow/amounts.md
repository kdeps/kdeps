# Money, units and durations

An agent tells a person what an order costs, how large a file is, how long a job ran, and when a ticket came in. A number such as `1234.5`, `1536000` or `5400` does not say that to a reader. A model that writes the amount itself often gets a digit or a sign wrong. kdeps writes the amount in a step.

| You want | Write | Result |
|---|---|---|
| A price | [`formatMoney(1234.5, 'EUR')`](#money) | `€1,234.50` |
| A percentage | [`formatPercent(0.256)`](#percentages) | `25.6%` |
| A short number | [`formatNumber(1234567, 'compact')`](#short-numbers) | `1.2M` |
| The size of a file | [`formatBytes(1536000)`](#file-sizes) | `1.5 MB` |
| A length of time | [`formatDuration(duration('90m'))`](#lengths-of-time) | `1 hour, 30 minutes` |
| How long ago | [`timeAgo(date)`](#how-long-ago) | `3 hours ago` |
| The days between two dates | [`dateDiff(from, to)`](#days-between-two-dates) | `6` |
| Another unit | [`convert(5, 'mi', 'km')`](#units) | `8.04672` |
| A count with its word | [`plural(3, 'file')`](#counts-and-places) | `3 files` |
| A number that a person typed | [`parseNumber('€ 1.234,50')`](#read-a-number-that-a-person-wrote) | `1234.5` |

Each function that writes a text takes the code of a language, such as `'de'` or `'pt-BR'`, and then writes the amount as readers of that language expect it. kdeps knows 81 languages; the names and signs come from the Unicode CLDR data. Without a language, the text is in English.

## Money

`formatMoney(amount, currency)` writes an amount with the sign of its currency and the digits that the currency has.

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
apiResponse:
  response:
    total: "{{ formatMoney(sum(get('prices')), 'EUR') }}"    # €1,234.50
    german: "{{ formatMoney(1234.5, 'EUR', 'de') }}"         # 1.234,50 €
    yen: "{{ formatMoney(1234.5, 'JPY') }}"                  # ¥1,235
    franc: "{{ formatMoney(5, 'CHF') }}"                     # CHF 5.00
```

</div>

The currency is a code of three letters: `EUR`, `USD`, `GBP`, `JPY`. A yen has no cents, so `JPY` has no digits after the decimal point; a Kuwaiti dinar has three.

The third value is a language, or a record with settings:

| Setting | Meaning |
|---|---|
| `language` | The code of a language. It sets the decimal sign, the sign between thousands, and the place of the currency sign. |
| `symbol` | `'symbol'` (default) writes `CA$` for a Canadian dollar in English and `$` in `en-CA`. `'narrow'` always writes `$`. `'code'` writes `CAD`. `'none'` writes the number alone. |
| `digits` | The digits after the decimal point, in place of the ones of the currency. |

```yaml
formatMoney(19.9, 'CAD', {symbol: 'narrow', digits: 0})   # $20
formatMoney(5, 'USD', {language: 'en-CA'})                # US$5.00
```

kdeps has no exchange rates. To change euros into dollars, get the rate with an [HTTP request](/reference/resources/http-client) and multiply.

### Calculate with money

A computer cannot hold `0.1` exactly, so in most languages `0.1 + 0.2` is `0.30000000000000004` and `1.15 * 100` is `114.99999999999999`. In a kdeps expression they are `0.3` and `115`: the result of `+`, `-`, `*`, `/`, `sum()` and `mean()` is rounded to the 15 digits that a number holds for certain. So `sum(map(get('lines'), .price * .count))` is the amount that a calculator shows.

To round to cents, write `round(amount, 2)`. `formatMoney` rounds by itself.

An expression that divides by zero stops with an error that says so. Test the divisor first:

```yaml
get('total') > 0 ? get('part') / get('total') : 0
```

## Percentages

`formatPercent(ratio)` writes a part of a whole as a percentage. `0.256` is `25.6%`, and `1` is `100%`.

```yaml
formatPercent(0.256)                             # 25.6%
formatPercent(get('done') / get('all'))          # 33.33%: at most two digits
formatPercent(1 / 3, 0)                          # 33%
formatPercent(0.256, 1, 'de')                    # 25,6 %
```

## Short numbers

`formatNumber(number, 'compact')` writes a large number in the short form of a headline.

```yaml
formatNumber(1234567, 'compact')         # 1.2M
formatNumber(12345, 'compact')           # 12K
formatNumber(1234567, 'compact', 'de')   # 1,2 Mio.
formatNumber(1234567, 'compact', 'ja')   # 123万
```

For all digits, see [`formatNumber(number, digits)`](/reference/expression-functions#formatnumber-number-digits-thousands-decimal).

## File sizes

`formatBytes(size)` writes a number of bytes with the unit that fits.

```yaml
formatBytes(1536000)                # 1.5 MB
formatBytes(1536000, 2)             # 1.54 MB
formatBytes(1536000, 2, 'binary')   # 1.46 MiB
formatBytes(999)                    # 999 B
```

A megabyte (MB) is a million bytes, as on a disk label. With `'binary'`, the units are steps of 1024 and have the names KiB, MiB and GiB.

`parseBytes(text)` reads a size back: `parseBytes('1.5 MB')` is `1500000`, and `parseBytes('512 KiB')` is `524288`. It gives no value for a text that is not a size, so `parseBytes(get('limit')) ?? 0` never stops the run.

## Lengths of time

`formatDuration(length)` writes a length of time in words. The length is a duration, a number of seconds, or the difference of two dates.

```yaml
formatDuration(duration('90m'))                   # 1 hour, 30 minutes
formatDuration(3725)                              # 1 hour, 2 minutes, 5 seconds
formatDuration(3725, 'short')                     # 1 hr, 2 min, 5 sec
formatDuration(3725, 'narrow')                    # 1h 2m 5s
formatDuration(3725, 'clock')                     # 1:02:05
formatDuration(now() - date(get('started')), 2)   # 5 days, 4 hours: the two largest units
formatDuration(duration('26h'), 'long', 'de')     # 1 Tag, 2 Stunden
```

A number after the length is the most units to write; the rest is rounded. The settings can also be a record: `{style: 'short', parts: 2, language: 'fr'}`.

`duration()` reads the length in words too: `duration('2 hours')`, `duration('1 hour 30 minutes')` and `duration('2 weeks')`. A month and a year have no fixed length, so write days.

## How long ago

`timeAgo(date)` says how long before or after now a time is.

```yaml
timeAgo(get('ticket').created)                 # 3 hours ago
timeAgo(now() + duration('49h'))               # in 2 days
timeAgo('2026-12-25', 'es')                    # hace 5 días
timeAgo(get('sent'), {now: get('opened')})     # counted from another time than now
```

The date is all that [`date()`](/reference/expression-functions#date-value-format-zone-language) reads. The text uses one unit, rounded: 90 minutes is `2 hours ago`, and 45 days is `1 month ago`.

## Days between two dates

`dateDiff(from, to)` counts the days from one date to another. It counts days on the calendar: from 23:00 today to 01:00 tomorrow is 1 day. The result is below zero when `to` comes first.

```yaml
dateDiff(now(), get('deadline'))                  # 6
dateDiff(get('born'), now(), 'years')             # 41: the age of a person
dateDiff(get('start'), get('end'), 'hours')       # 1.5
```

The unit is `seconds`, `minutes`, `hours`, `days`, `weeks`, `months` or `years`. Weeks, months and years count only the ones that have passed in full.

## Units

`convert(value, from, to)` writes a measure in another unit.

```yaml
convert(5, 'mi', 'km')          # 8.04672
convert(100, 'f', 'c')          # 37.7777777777778
round(convert(72, 'kg', 'lb'))  # 159
convert(2, 'cups', 'ml')        # 473.176473
```

| Kind | Units |
|---|---|
| Length | `mm`, `cm`, `dm`, `m`, `km`, `in`, `ft`, `yd`, `mi`, `nmi` |
| Weight | `mg`, `g`, `kg`, `t`, `oz`, `lb`, `st`, `ton` (2000 lb) |
| Temperature | `c`, `f`, `k` |
| Volume | `ml`, `cl`, `dl`, `l`, `m3`, `tsp`, `tbsp`, `floz`, `cup`, `pt`, `qt`, `gal` (the measures of the USA) |
| Area | `mm2`, `cm2`, `m2`, `km2`, `ha`, `in2`, `ft2`, `yd2`, `acre`, `mi2` |
| Speed | `m/s`, `km/h`, `mph`, `kn`, `ft/s` |
| Time | `ms`, `s`, `min`, `h`, `d`, `wk` |
| Data | `bit`, `B`, `KB`, `MB`, `GB`, `TB`, `PB`, `KiB`, `MiB`, `GiB`, `TiB`, `kbit`, `Mbit`, `Gbit` |
| Energy | `J`, `kJ`, `cal`, `kcal`, `Wh`, `kWh`, `BTU` |
| Pressure | `Pa`, `kPa`, `bar`, `psi`, `atm` |
| Power | `W`, `kW`, `MW`, `hp` |

The words work too: `'miles'`, `'kilometers'`, `'pounds'`, `'celsius'`, `'°F'`, `'m²'`. Both units have to be of one kind; `kdeps validate` reports `convert(n, 'mi', 'kg')` before the first run.

## Counts and places

`plural(count, word)` writes a count with its word, in the singular or the plural.

```yaml
plural(1, 'file')                  # 1 file
plural(3, 'file')                  # 3 files
plural(2, 'entry')                 # 2 entries
plural(2, 'cactus', 'cacti')       # 2 cacti: your own plural
plural(0, {zero: 'no files', one: '# file', other: '# files'})    # no files
```

kdeps makes the plural of an English word by itself. For another language, give each form that the language has, and its code. `#` is the place of the number.

```yaml
plural(get('n'), {one: '# Datei', other: '# Dateien'}, 'de')                       # 1.234 Dateien
plural(get('n'), {one: '# plik', few: '# pliki', many: '# plików', other: '# pliku'}, 'pl')   # 3 pliki, 5 plików
```

`ordinal(3)` is `3rd`: the place in a row, in English.

## Read a number that a person wrote

A form, a CSV file and a model give numbers as people write them: `1,234.50`, `€ 1.234,50`, `12 %`. `float()` and `int()` read only a plain number such as `1234.5`. `parseNumber(text)` reads the others.

```yaml
parseNumber('1,234.50')         # 1234.5
parseNumber('€ 1.234,50')       # 1234.5
parseNumber('12 %')             # 12
parseNumber('(250)')            # -250, as a bookkeeper writes it
parseNumber('1.234', 'de')      # 1234: in German the point stands between thousands
parseNumber('about ten') ?? 0   # 0: a text that is not one number gives no value
```

Without a language, the sign that stands last is the decimal sign, unless three digits follow it and nothing else says what it is: `1,234` is 1234 and `12,5` is 12.5. When you know the language of the writer, give it.

To find every number or amount in a longer text, use [`extract(text, 'amount')`](/workflow/extract-text).

## More for numbers

| Function | Result |
|---|---|
| `sqrt(16)` | `4` |
| `2 ** 10` | `1024`: a power |
| `clamp(get('page'), 1, 100)` | The number, but not below 1 and not above 100 |
| `int('12.7')` | `12`: the number without its fraction |
| `int(a / b)` | A division without a fraction. `//` starts a comment in an expression, and `kdeps validate` warns about it. |
| `round(2.675, 2)` | `2.68` |
| `mean(list)`, `median(list)` | The average and the middle value |

## See also

- [Deadlines, working days and opening hours](/workflow/deadlines): a date that is later, working days, is the shop open
- [Make a report](/workflow/reports): tables, CSV and dates
- [Work in any language](/workflow/languages): sorting, dates and numbers in 81 languages
- [Expression functions reference](/reference/expression-functions#amounts)
