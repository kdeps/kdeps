# Get values out of a text

A customer writes "my order #A-10293 never came, write me at ann@example.com". A supplier sends an invoice as plain text. A log line has a time and a code in it. An agent often needs one small value from such a text: the order number, the address, the amount. kdeps finds these values in a step. You need no Python and no model call for this. For documents that each look different, such as the invoices of all your suppliers, let a model find the values: see [Take data out of documents](/workflow/extract-data).

| You want | Write |
|---|---|
| The email addresses, links or phone numbers in a text | [`extract(text, 'email')`](#email-addresses-links-amounts-and-dates), `'link'`, `'phone'` |
| The amounts of money, numbers or dates in a text | `extract(text, 'amount')`, `'number'`, `'date'` |
| The first value that looks like a pattern, such as an order number | [`match(text, pattern)`](#one-value-with-a-pattern) |
| Every value that looks like a pattern | [`matchAll(text, pattern)`](#every-value-with-a-pattern) |
| To change every place that looks like a pattern | [`regexReplace(text, pattern, with)`](#change-what-a-pattern-finds) |
| To split a text where a pattern matches | `regexSplit(text, pattern)` |
| To know if a text looks like a pattern | `text matches pattern`, which gives true or false |

## Email addresses, links, amounts and dates

`extract(text, kind)` gives a list of the values of one kind, in the order they stand in the text. The list is empty when the text has none.

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
apiResponse:
  response:
    emails: "{{ extract(get('mail'), 'email') }}"
    links: "{{ extract(get('mail'), 'link') }}"
    paid: "{{ extract(get('mail'), 'amount') }}"
```

</div>

With this text:

```text
Hi, my order #A-10293 never came. Write me at Ann.Lee@example.com or bob@shop.co.uk.
I paid €1.299,50 on 12 March 2026. See https://shop.example.com/orders/10293.
```

the answer is:

```json
{
  "emails": ["Ann.Lee@example.com", "bob@shop.co.uk"],
  "links": ["https://shop.example.com/orders/10293"],
  "paid": [{"text": "€1.299,50", "value": 1299.5, "currency": "€"}]
}
```

| Kind | What it finds | Each value is |
|---|---|---|
| `email` | Email addresses | A text |
| `link` | Web addresses that start with `http://`, `https://` or `www.`. The full stop or bracket after an address is not a part of it | A text |
| `phone` | Phone numbers, with or without a country code | A text, as it is written |
| `number` | Numbers. `1,299.50`, `1.299,50` and `1'299.50` are all 1299.5 | A number |
| `amount` | A number with a currency sign (`€`, `$`, `£`) or code (`EUR`, `USD`) before or after it | A record with `text`, `value` and `currency` |
| `date` | Dates such as `2026-03-12`, `12/03/2026`, `12 March 2026` and `March 12th, 2026` | A text, as it is written |
| `hashtag`, `mention` | `#sale` and `@kdeps` | A text |
| `ip`, `iban`, `card` | Network addresses, bank account numbers and card numbers that pass their check | A text |

Some things to know:

- A value that stands twice is in the list twice. `uniq(extract(text, 'email'))` keeps each one once.
- `first(extract(text, 'email'))` is the first value, and it is nothing when there is none. Give a default with `??`: `first(extract(text, 'email')) ?? 'no address'`.
- A number with one `.` or `,` and three digits after it, such as `1.299`, is read as 1299. A number that starts with `0`, such as `0.125`, is a fraction.
- A date stays as it is written, because `03/04/2026` is March in one country and April in another. `formatDate()` reads the forms that have one meaning.
- The names of months are found in English. For other languages, use a pattern.
- `extract` reads the text as it is. It does not know that "twelve euro" is an amount or that "Ann at example dot com" is an address. For that, ask a model: see [JSON response](/reference/resources/llm#json-shape-timeout-and-streaming).

## One value with a pattern

A pattern is a regular expression. `\d` is a digit, `\w` a letter or digit, `\s` a space, `+` means one or more, and `( )` marks the part you want. `match(text, pattern)` gives the first place that the pattern matches:

```yaml
# resources/order.yaml
actionId: order
before:
  - set('whole', match(get('mail'), '[A-Z]-\d+'))              # A-10293
  - set('number', match(get('mail'), '[A-Z]-(\d+)'))           # 10293
  - set('parts', match(get('mail'), '([A-Z])-(\d+)'))          # ['A', '10293']
  - set('order', match(get('mail'), '(?P<series>[A-Z])-(?P<no>\d+)'))
  - set('series', get('order').series)                         # A
```

What you get depends on the `( )` in the pattern:

| The pattern has | `match` gives |
|---|---|
| No `( )` | The text that matched |
| One `( )` | The text of that part |
| Several `( )` | A list with the text of each part |
| Parts with a name, `(?P<name>...)` | A record with a field for each name |

When nothing matches, `match` gives nothing. Test it, or give a default:

```yaml
# resources/invoice.yaml
actionId: invoice
before:
  - set('invoice', match(get('mail'), 'invoice (\d+)') ?? 'none')
validations:
  skip:
    - match(get('mail'), 'invoice \d+') == nil
```

A capital letter and a small letter are different. The setting `ignore_case` makes them the same:

```yaml
match(get('mail'), 'INVOICE (\d+)', {ignore_case: true})
```

## Every value with a pattern

`matchAll(text, pattern)` gives a list with every match. Each one has the shape that `match` gives.

```yaml
# resources/orders.yaml
actionId: orders
before:
  - set('orders', matchAll(get('mail'), '[A-Z]-\d+'))          # ['A-10293', 'B-553']
  - set('count', len(get('orders')))
  - set('lines', matchAll(get('log'), '(?P<time>\d\d:\d\d) (?P<level>ERROR|WARN) (?P<text>.*)'))
  - set('errors', filter(get('lines'), .level == 'ERROR'))
```

`.` matches every sign but a line end, so `(.*)` takes the rest of the line. To run a step once for each match, give the list to [`items:`](/workflow/items).

## Change what a pattern finds

`replace(text, old, new)` looks for the text `old` as it is written. `regexReplace(text, pattern, with)` looks for a pattern:

```yaml
# resources/clean.yaml
actionId: clean
before:
  - set('oneSpace', regexReplace(get('text'), '\s+', ' '))
  - set('noDigits', regexReplace(get('text'), '\d', 'X'))
  - set('name', regexReplace('Lee, Ann', '(\w+), (\w+)', '$2 $1'))   # Ann Lee
  - set('parts', regexSplit('a, b;c', '\s*[,;]\s*'))                 # ['a', 'b', 'c']
```

In the new text, `$1` is the first `( )` part of the match, `$2` the second, and `${name}` a part with a name. A `$` before a number that the pattern does not have stays as it is, so a price such as `$5` needs no care. To hide personal data, [`mask()`](/workflow/personal-data) knows the kinds already.

## Where to write a pattern

A pattern has backslashes, and YAML has three ways to write a text. They read a backslash in different ways:

| You write the expression | A pattern in it |
|---|---|
| As a line of `before:` or `after:`, with no quotes around the line | `match(get('q'), '\d+')` works as it is |
| In single quotes, with double quotes inside | `'{{ match(get("q"), "\d+") }}'` works as it is |
| On the line below a <code v-pre>&#124;</code> | Works as it is |
| In double quotes | Write each backslash twice: <code v-pre>"{{ match(get('q'), '\\d+') }}"</code>. YAML reads `\d` in double quotes as a mistake |

Two more things that YAML does:

- A space and a `#` start a comment in a line with no quotes around it. A pattern such as `'order #\d+'` is cut there. Write the expression on the line below `- |`:

  ```yaml
  # resources/order-number.yaml
  actionId: order-number
  before:
    - |
      set('order', match(get('mail'), 'order #(\w-\d+)'))
  ```

- `: ` in a line with no quotes makes YAML read a key and a value. The line below `- |` solves this too.

`kdeps validate` checks every pattern that stands in quotes in an expression. It names a pattern that is not valid, a kind that `extract` does not have, and `replace()` or `split()` with a pattern in it.

## What a pattern cannot do

kdeps uses the regular expressions of Go ([the full list](https://pkg.go.dev/regexp/syntax)). They are fast on every text, and they leave out two things that some other languages have:

- A pattern cannot look ahead or back: `(?=...)`, `(?!...)`, `(?<=...)` and `(?<!...)` are errors. Put the part you want in `( )` and match the text around it: `match(text, 'total: (\d+)')` in place of `(?<=total: )\d+`.
- A pattern cannot point back to a part of itself with `\1`.

These help often:

| Write | For |
|---|---|
| `(?i)` at the start, or `{ignore_case: true}` | Capital and small letters count as the same |
| `(?m)` at the start | `^` and `$` match at the start and the end of each line |
| `(?s)` at the start | `.` matches a line end too |
| `\b` | The edge of a word: `\bcat\b` matches `cat` and not `category` |
| `+?` and `*?` | As few signs as can be: `<(.+?)>` stops at the first `>` |

## See also

- [Expression functions](/reference/expression-functions#patterns): every function with its settings
- [Agents that handle personal data](/workflow/personal-data): `mask()` and the `mask:` setting
- [Markdown and web pages](/workflow/markdown-html): `htmlFind()` gets values out of a web page by its tags
- [Compare two versions](/workflow/compare): what changed between two texts
