# Slugs, file names and tidy text

An agent often has a text in one form and needs it in another. A title has to become a part of a web address and the name of a file. A field name from a database has to become a label that a person reads. A text that someone pasted has line ends of Windows and three empty lines in a row. A number needs zeros in front. kdeps does this in an expression, with no model and no script.

| You want | Write | Result |
|---|---|---|
| A part of a web address, or an id | [`slug('Crème Brûlée & Co.')`](#slugs-and-file-names) | `creme-brulee-co` |
| A name that every system takes for a file | [`fileName('Report: Q3/Q4 results?.pdf')`](#slugs-and-file-names) | `Report Q3-Q4 results.pdf` |
| Letters without accents | [`stripAccents('Zoë Müller, São Paulo')`](#slugs-and-file-names) | `Zoe Muller, Sao Paulo` |
| A name in the style of code | [`snakeCase('Shipping Address')`](#name-styles), `camelCase`, `pascalCase`, `kebabCase`, `constantCase` | `shipping_address` |
| A label from a field name | [`sentenceCase('shippingAddress')`](#name-styles) | `Shipping address` |
| One space between words | [`squish('  a \n  b ')`](#tidy-a-pasted-text) | `a b` |
| A pasted text without what cannot be seen | [`cleanText(text)`](#tidy-a-pasted-text) | The same lines and paragraphs, tidy |
| To know that a value has nothing to read | [`isBlank('   ')`](#tidy-a-pasted-text) | `true` |
| The number of words, and the time to read them | [`wordCount(text)`](#words-sentences-and-lines), `readingTime(text)` | `36`, `1` |
| The words, sentences or lines as a list | [`words(text)`](#words-sentences-and-lines), `sentences(text)`, `lines(text)` | A list of texts |
| The first words of a text | [`truncateWords(text, 6)`](#words-sentences-and-lines) | `Crème brûlée is a custard with...` |
| How many times a part is in a text | [`countOf('a b a', 'a')`](#words-sentences-and-lines) | `2` |
| Zeros in front, or columns of one width | [`padLeft(42, 6, '0')`](#padding-wrapping-and-indenting), `padRight`, `center` | `000042` |
| Lines of at most 72 characters | [`wrap(text, 72)`](#padding-wrapping-and-indenting) | The text with line ends between words |
| A text before each line | [`indent(text, '> ')`](#padding-wrapping-and-indenting), `dedent(text)` | `> First line` |

Each function takes a number or another value as it takes a text: `padLeft(7, 3, '0')` is `007`. A value that is not there is an empty text.

A value can go to one function after another with `|`: `get('title') | squish | slug` is `slug(squish(get('title')))`.

## An example

This step takes an article and answers with what a site needs to store it.

<div v-pre>

```yaml
# resources/article.yaml
actionId: article
validations:
  check:
    - "!isBlank(get('title'))"
  error:
    code: 400
    message: Give the article a title
before:
  - set('title', squish(get('title')))
  - set('body', cleanText(get('body')))
apiResponse:
  response:
    title: "{{ title }}"
    address: "/articles/{{ slug(title) }}"
    file: "{{ fileName(title + '.md') }}"
    words: "{{ wordCount(body) }}"
    minutes: "{{ readingTime(body) }}"
    teaser: "{{ truncateWords(sentences(body)[0], 12) }}"
```

</div>

A request with the title `  Crème brûlée:   what can go wrong? ` and a body of two paragraphs gets this reply:

```json
{
  "title": "Crème brûlée: what can go wrong?",
  "address": "/articles/creme-brulee-what-can-go-wrong",
  "file": "Crème brûlée what can go wrong.md",
  "words": 36,
  "minutes": 1,
  "teaser": "Crème brûlée is a custard with a hard top of burnt sugar..."
}
```

A title of only spaces gets the error `Give the article a title`. The check starts with `!`, so it stands in quotes: YAML reads `!` at the start of a value as its own.

## Slugs and file names

`slug(text)` gives small letters and digits with a hyphen between the words. Accents go, an apostrophe goes without a gap, and every other character is a gap. `slug(text, '_')` uses another separator.

```yaml
slug('Über uns: Wer wir sind')        # uber-uns-wer-wir-sind
slug('Don’t stop!')                   # dont-stop
slug('order #1234 (paid)', '_')       # order_1234_paid
slug('日本語 のテスト')                 # 日本語-のテスト: letters of other alphabets stay
```

Two titles can give the same slug. When the slug is an id, add something that differs, such as a number of your own or `randomText(6)`.

`fileName(text)` keeps the text readable, with its spaces, capital letters and accents, and takes away what a file system refuses: `/ \ : * ? " < > |` and characters that cannot be seen. Such a character between two words becomes a hyphen. The extension stays. The name is at most 255 bytes long.

```yaml
fileName('Report: Q3/Q4 results?.pdf')   # Report Q3-Q4 results.pdf
fileName('../../etc/passwd')             # etc-passwd: a name never leaves its folder
fileName('con.txt')                      # _con.txt: Windows keeps CON for a device
fileName('???')                          # file
```

Use `fileName` for every name that comes from a request or from a model, before a step writes the file.

`stripAccents(text)` writes each letter without its accent, and `ß`, `æ`, `ø` and `ł` as `ss`, `ae`, `o` and `l`. Use it to compare or sort names that people type with and without accents.

## Name styles

The six functions read a name in any style: words with spaces, `snake_case`, `kebab-case`, `camelCase` or `PascalCase`.

| Function | `'shipping address'`, `'shipping_address'` or `'shippingAddress'` gives |
|---|---|
| `camelCase(text)` | `shippingAddress` |
| `pascalCase(text)` | `ShippingAddress` |
| `snakeCase(text)` | `shipping_address` |
| `kebabCase(text)` | `shipping-address` |
| `constantCase(text)` | `SHIPPING_ADDRESS` |
| `sentenceCase(text)` | `Shipping address` |

Use them when two systems name a field differently, or to show the fields of a record to a person:

<div v-pre>

```yaml
before:
  - set('labels', map(keys(get('customer')), sentenceCase(#)))    # ["First name", "Postal code"]
```

</div>

Capital letters in a row are one word until the last one before a small letter: `HTTPServer` is `http` and `server`. A digit stays with the letters before it: `address2` is one word. For a name of a person, use [`titleCase(text)`](/workflow/contact-details#names).

## Tidy a pasted text

`squish(text)` makes every run of spaces, tabs and line ends one space, and takes the ones at the ends away. Use it for a value of one line, such as a name or a title.

`cleanText(text)` is for a longer text from a form, a PDF or an email. It keeps the lines and the paragraphs:

- Line ends of Windows and old Mac become one kind.
- Characters that cannot be seen go: zero-width characters, soft hyphens, control characters.
- A space that does not break, and every other kind of space, becomes a plain space.
- Spaces at the end of a line go.
- Two or more empty lines become one. Empty lines at the start and the end go.

A model gets fewer tokens and a cleaner prompt this way:

<div v-pre>

```yaml
chat:
  model:
    name: ministral3
  context:
    prompt: "Summarize this email:\n\n{{ cleanText(get('email')) }}"
```

</div>

`isBlank(value)` is true for a value that is not there, for a text with only spaces, line ends or characters that cannot be seen, and for a list or a record with nothing in it. The number `0` and `false` are values, so they are not blank.

## Words, sentences and lines

```yaml
words('It’s a well-known fact: 3 of 4 agree.')   # ["It’s", "a", "well-known", "fact", "3", "of", "4", "agree"]
wordCount('It’s a well-known fact: 3 of 4 agree.')   # 8
sentences('Dr. Lee arrived at 9 a.m. The talk was short. Any questions?')
# ["Dr. Lee arrived at 9 a.m.", "The talk was short.", "Any questions?"]
lines(text)                                      # one text for each line, also for line ends of Windows
readingTime(text)                                # minutes at 200 words a minute, rounded up
readingTime(text, 250)                           # at 250 words a minute
truncateWords('Crème brûlée is a custard with a hard top.', 6)   # Crème brûlée is a custard with...
truncateWords(text, 20, ' [more]')               # another end than ...
countOf(lower('Yes, yes and YES'), 'yes')        # 3
```

A word is a run of letters and digits. An apostrophe or a hyphen between letters is part of the word, and a number such as `9.5` or `1,250` is one word. Each character of Chinese or Japanese is one word, because these languages have no spaces between words.

A sentence ends with `.`, `!`, `?` or `…` before a space, with the full stop of Chinese and Japanese, or at an empty line. A full stop after a short form such as `Dr.` or `e.g.`, after one capital letter (`J. Smith`), inside a number (`3.5`) or before a small letter does not end a sentence. kdeps knows the common short forms of English, Dutch, German and French. For a text with many others, let a model cut the sentences.

`truncateWords` cuts after a whole word. [`truncate(text, 80)`](/reference/expression-functions#truncate-text-length) cuts after 80 characters.

To do something with each line, combine `lines` with the functions for lists:

```yaml
filter(lines(get('csv')), !isBlank(#))           # the lines that have text
map(lines(get('names')), titleCase(squish(#)))   # each line tidy
```

## Padding, wrapping and indenting

`padLeft(text, width)`, `padRight(text, width)` and `center(text, width)` make a text `width` characters long, with spaces. A third value gives another character. A text that is long enough stays as it is: these functions never cut.

```yaml
padLeft(42, 6, '0')                        # 000042
padRight('Total', 10, '.') + ' 12.50'      # Total..... 12.50
center('MENU', 12, '=')                    # ====MENU====
```

`wrap(text, width)` breaks lines between words, so that no line is longer than `width` characters. A word that is longer, such as a web address, stays whole. The line ends and the empty lines of the text stay.

```yaml
wrap('Thank you for your order. We send it tomorrow morning.', 28)
# Thank you for your order. We
# send it tomorrow morning.
```

`indent(text)` puts two spaces before each line that is not empty. `indent(text, 4)` puts four, and `indent(text, '> ')` puts a text, as a reply to an email does. `dedent(text)` takes away the spaces that every line starts with, and the empty lines at the start and the end. It is for a text that is indented in a YAML file.

The width counts characters. A character of Chinese, and most emoji, take the room of two in a terminal, so a column with them is wider.

## When something goes wrong

| Message | What to do |
|---|---|
| `an expression calls slugify(), which is not a function of kdeps; write slug(text)` | `kdeps validate` knows the names of other languages, such as `slugify`, `padStart`, `zfill`, `wordwrap`, `deburr` and `underscore`. Write the function that it gives. |
| `invalid arguments for padLeft: write padLeft(text, 8), or padLeft(text, 8, '0') ...` | The call has too few or too many values. |
| `the width is a whole number of 0 or more, not -1` | Give a whole number. A number that a request sends as a text, such as `'8'`, is fine. |
| `the separator is a text in quotes, not 1` | Write `slug(text, '_')`. |
| A slug is empty | The text had no letters and no digits. Test it with `isBlank(slug(text))` and use another id. |
| Two sentences come as one, or one as two | The text has a short form that kdeps does not know, or a sentence that starts with a small letter. See [Words, sentences and lines](#words-sentences-and-lines). |

## See also

- [Email addresses, phone numbers and names](/workflow/contact-details): `titleCase`, `capitalize`, `initials`
- [Get values out of a text](/workflow/extract-text): `match`, `regexReplace`, `extract`
- [Web addresses](/workflow/web-addresses): `urlBuild`, `urlJoin`
- [Expression functions reference](/reference/expression-functions#text-forms)
