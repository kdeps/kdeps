# Expression functions reference

Every function available in kdeps expressions - usable in any field that supports <span v-pre>`{{ }}`</span> interpolation or in `expr` blocks.

The [function list](/reference/function-list) has one line and an example for each of them. In a terminal, `kdeps explain functions` prints the names, `kdeps explain functions WORD` finds a function by what it does, and `kdeps eval "slug('Hello World')"` tries one. (`explain functions` is new after 3.50.0. In 3.50.0 and older, the command is `functions`.)

## Find a function

| You want to | Go to |
|---|---|
| Read or save a value, or read an uploaded file | [Core functions](#core-functions) |
| Read the request, a secret, or the output of a step | [Input/Output functions](#input-output-functions) |
| Make or read JSON, or give a default | [Data handling functions](#data-handling-functions) |
| Filter, sort, count or sum a list | [Array operations](#array-operations) |
| Cut a list into parts, get the fields of records, compare lists, or get statistics | [Lists](#lists) |
| Read or write CSV, XML, YAML, TOML or JSONL | [CSV and tables](#csv-and-tables) and [Data files](#data-files) |
| Change Markdown and HTML, or draw a chart | [Markdown and HTML](#markdown-and-html) and [Charts](#charts) |
| Say what changed between two texts, tables or records | [Compare](#compare) |
| Get values out of a text with a pattern, or its email addresses and amounts | [Patterns](#patterns) |
| Make a new id, a random value, a hash, a signature or a token | [Ids, hashes and signatures](#ids-hashes-and-signatures) |
| Take a web address apart, build one, or make a link of a page whole | [Web addresses](#web-addresses) |
| Change, split or match text | [String operations](#string-operations) |
| Round or format a number | [Numbers](#numbers) |
| Write money, a percentage, a file size or a length of time, or change a unit | [Amounts](#amounts) |
| Check or tidy an email address, a phone number, an IBAN, a card number or a name | [Contact details](#contact-details) |
| Work out a distance, or read coordinates, a country, a postal code or a postal address | [Places](#places) |
| Work with dates, times and durations | [Date & time](#date-time) |
| Select one of two values | [Conditional logic](#conditional-logic) |
| Use the current item of `items:` | [Iteration functions](#iteration-functions) |
| Keep or clear the data of one caller | [Session functions](#session-functions) |
| Keep a fact from one run to the next | [Memory functions](#memory-functions) |

## Core functions

The four functions used in almost every resource: read data, write data, access uploaded files, and read request metadata.

### Get(key, typeHint?)
Retrieves data from any source. With no `typeHint`, it looks in this order: the current item, values that `set()` stored, the session, the outputs of steps, and then the request (query, body, headers). For the name of a step, it stops before the request: a step that did not run gives `nil`, unless a `validations` block declares the name as a request field. For a value that a step that can be skipped stores with `set()`, use `get('name', 'memory')`. A default, as in `get('limit', 10)`, comes only after the request: see [get() reads a value that a skipped step stores](/reference/troubleshooting#get-reads-a-value-that-a-skipped-step-stores).

- **key**: The key to look up.
- **typeHint** (optional): Force a specific source (`param`, `query`, `body`, `header`, `session`, `saved`, `memory`, `output`, `item`, `file`, `filepath`, `filetype`).

**Examples:**
```yaml
get('q')                     # Auto-detect source
get('Authorization', 'header') # Get from headers
get('user_id', 'session')    # Get from session
get('code', 'memory')        # Only what set() stored in this run
get('last', 'saved', 0)      # What an earlier run saved, or 0
get('limit', 10)             # 10 when there is no limit: a default of any type
get('limit', 'param', 10)    # The source, and then the default
```

### Set(key, value, storage?)
Stores data for this run, for a visitor, or for every next run.

- **key**: The key to store.
- **value**: The value to store.
- **storage** (optional): `memory` (default: this run), `session` (the next requests of the same visitor) or `saved` (every next run of the workflow).

**Examples:**
```yaml
set('count', 1)              # Store in memory (request-scoped)
set('user', data, 'session') # Store for the same visitor
set('last', 20, 'saved')     # Store until the workflow changes it
set('last', nil, 'saved')    # Remove it
```

Another storage name stops the run, and so does a value that kdeps cannot store, such as the result of a division by zero: test the divisor first, as in `total > 0 ? part / total : 0`. See [Keep a value for the next run](/reference/workflow/data-access#keep-a-value-for-the-next-run).

### File(pattern, selector?)
Gives the text of a file of the project by its path: `file('templates/letter.md')`. It does not read uploaded files: use `get('file')` with the name of the form field.

- **pattern**: Glob pattern or file name.
- **selector** (optional): `first`, `last`, `count`, `all`, `mime:<type>`.

**Examples:**
```yaml
file('notes/*.md')           # Get the content of all Markdown files, as a list
file('notes/*.md', 'first')  # Get the content of the first one
file('notes/*', 'count')     # Get the number of files
```

### FilePaths(pattern)
Gives the paths of the files in a folder of the project, sorted by name. Use it to run a step for each file: `items: ["{{ filePaths('invoices/*.pdf') }}"]`.

- **pattern**: A folder, or a pattern: `*` is a part of a name, `**` is folders at any depth, and `{pdf,docx}` is one of these. Capitals do not matter: `*.pdf` also finds `SCAN.PDF`.

**Examples:**
```yaml
filePaths('invoices')              # all files in the folder
filePaths('invoices/*.{pdf,docx}') # PDF and Word files
filePaths('invoices/**/*.pdf')     # also the folders in it
```

The list is empty when no file matches. A folder that does not exist is an error. Hidden files are left out.

The function looks in the folder where kdeps runs and then in the project, like `file()`. Release 3.48.0 looks only in the folder where kdeps runs: with it, start `kdeps run` and `kdeps test` in the folder of the project.

### Info(field)
Retrieves request metadata.

- **field**: One of `ID`, `IP`, `timestamp`, `path`, `method`, `sessionId`, `filecount`, `files`, `filetypes`.

**Examples:**
```yaml
info('ID')                   # Get request ID
info('IP')                   # Get client IP
info('client')               # Name of the API client (api_clients), or ''
```

## Data handling functions

Utilities to convert, inspect, and safely go through data structures.

### Json(data, indent?)
Converts data to a JSON string. `toJSON` is another name for it.

- **data**: The data to stringify.
- **indent**: The number of spaces for each level. Without it the JSON is on one line.

**Examples:**
```yaml
json(get('userData'))        # Convert object to JSON string
json(get('userData'), 2)     # The same with line breaks, for a file that people read
```

### FromJSON(text)
Reads JSON text into a value. A text that is not JSON gives nothing. A value that is already an object or a list stays as it is.

```yaml
fromJSON(get('load')).documents[0].content
```

### Safe(obj, path)
Safely accesses nested properties without panicking on nil values.

- **obj**: The object or list to access.
- **path**: The names on the way, with dots between them. A list takes a number, as `[0]` or `.0`; `-1` is the last item. `[*]` takes every item of a list. A name with a dot in it is written `["full.name"]`.

**Examples:**
```yaml
safe(user, "profile.address.city")       # Returns city or nil if path invalid
safe(data, "orders[0].customer.name")    # The first order
safe(data, "orders[-1].lines[0].sku")    # The last order
safe(data, "orders[*].total")            # The total of every order, as a list
```

### Debug(obj)
Returns a pretty-printed JSON string representation of an object for debugging.

- **obj**: The object to inspect.

**Examples:**
```yaml
debug(get('httpResponse'))   # Inspect complex object structure
```

### Default(value, fallback)
Returns a fallback value if the primary value is nil or empty.

- **value**: The value to check.
- **fallback**: The value to return if primary is nil/empty.

**Examples:**
```yaml
default(get('limit'), 10)    # Return 10 if limit is missing
```

## Input/Output functions

Explicit accessors for request inputs and resource outputs - use these when `get()` auto-detection is ambiguous.

### Input(name, type?)
Accesses input data (similar to `get` but strictly for inputs).

- **name**: Input name.
- **type** (optional): `param`, `header`, `body`.

**Examples:**
```yaml
input('q')                   # Get query param
input('amount')              # Get the amount field (query, header or body)
request.body                 # The whole request body
input()                      # The same: the whole body, or the whole event of a listener
```

### Output(resourceId)
Reads the output of a step, and nothing else. For a step that did not run, the result is `nil`.

- **resourceId**: The actionId of the resource.

**Examples:**
```yaml
output('llmResource')     # the output of the step llmResource, or nil
get('llmResource')        # the same when the step ran
```

`get('llmResource')` looks at the current item, stored values and the session first. When the step did not run, both give `nil`: `get()` does not read the request for the name of a step. In 3.47.0 and older it did, so a project that must run on those releases reads a step that can be skipped with `output()`.

### Usage(actionId?)
Gives the tokens that the model calls of this run took so far: of one step, or of all steps.

**Examples:**
```yaml
usage('summarize')             # one step
usage().totalTokens            # all steps so far
```

The result has `calls`, `promptTokens`, `cachedTokens` (the part of `promptTokens` that the provider read from its cache), `completionTokens`, `totalTokens` and `cost` (USD, null without a price for the model). See [Usage and cost](/workflow/usage).

### Env(name, default?)
Returns an environment variable. A variable that is not set gives an empty text, or the default when you give one.

- **name**: The name of the variable.
- **default** (optional): The value when the variable is not set.

**Examples:**
```yaml
env('API_URL')                       # the value of API_URL
env('APP_ENV', 'development')        # "development" when APP_ENV is not set
```

`get('API_URL', 'env')` does not read the environment. It gives the text `env`.

### Secret(name)
Returns a secret from the vault: `secrets.age` next to the workflow, then `~/.kdeps/secrets.age`. An unknown name or a locked vault fails the expression. See [Secrets](/reference/workflow/secrets).

- **name**: Secret name, as stored with `kdeps secret set`.

**Examples:**
```yaml
"Bearer {{ secret('github_token') }}"   # an Authorization header value
```

### FileExists(path)
Tells if a file or directory exists on the machine that runs the workflow. Typical use is a `validations.skip` that avoids repeating a download.

- **path**: Filesystem path (an empty path is false).

**Examples:**
```yaml
fileExists('/data/models/model.bin')                                   # true once downloaded
fileExists(env('KDEPS_MODELS_DIR', env('HOME') + '/.kdeps/models') + '/ggml-base.en.bin')
```

### ComponentDir()
Returns the full path of the folder of the component that the resource is in. Use it for a command that needs a file of the component. Outside a component it is an error. See [Files of a component](/reference/agencies/component-reference#files-of-a-component).

**Examples:**
```yaml
componentDir() + '/data/rates.csv'        # /srv/shop/components/price/data/rates.csv
```

### htmlText(html, selector)
Returns the text of every element matching a CSS selector, one per line. The text of an element with more in it, such as `main` or a table, has a line for each heading, paragraph, list item and row, and a space between the cells of a row. A script or a style inside the element is left out. An empty selector returns `html` unchanged. Use it on the body of an HTTP response to pull fields out of a page. For the page with its headings, tables and links, use [`toMarkdown`](#tomarkdown-html-selector-page).

- **html**: An HTML document or fragment.
- **selector**: A CSS selector (`article.body`, `h1, h2`, `ul > li`).

**Examples:**
```yaml
htmlText(get('fetchPage').body, 'h1.title')    # "Integration Test"
htmlText(get('fetchPage').body, '')            # the whole body
```

### htmlFind(html, selector, page?)
Returns one map per element matching a CSS selector: its trimmed text under `text`, plus each attribute (`href`, `class`, `data-*`). With the address of the page as the third value, `href`, `src` and `action` are whole addresses: `/about` becomes `https://example.com/about`.

- **html**: An HTML document or fragment.
- **selector**: A CSS selector.
- **page**: The whole address of the page, such as `https://example.com/docs/`.

**Examples:**
```yaml
htmlFind(get('page').body, 'a.result')            # [{text: "Go", href: "https://go.dev", class: "result"}]
map(htmlFind(get('page').body, 'a'), #.href)      # every link target
map(htmlFind(get('page').body, 'a', 'https://go.dev/doc/'), #.href)   # every link as a whole address
```

### hmacSHA256(key, data)
Returns the hex HMAC-SHA256 of `data` keyed with `key`. For SHA-1, SHA-512 or a signature in base64, use [`hmac()`](#hmac-key-data-algorithm-encoding). Webhook providers sign the raw body this way. Compare against their signature header in a `validations.check`. A [webhook listener](/reference/workflow/listeners) checks the signature with `verify:` instead.

- **key**: The shared secret.
- **data**: The signed text, usually `request.rawBody`.

**Examples:**
```yaml
validations:
  check:
    - "request.headers['X-Hub-Signature-256'] == 'sha256=' + hmacSHA256(env('APP_SECRET'), request.rawBody)"
  error: {code: 403, message: invalid signature}
```

## Iteration functions

Available inside `items:` blocks to access the state of the current loop iteration.

### Item object
`item` alone is the current item value. Its methods read the iteration state.

**Methods:**
```yaml
item             # Current item value
item.name        # Field of the current item, when it is an object
item.current()   # Current item value
item.prev()      # Previous item (nil on first iteration)
item.next()      # Next item (nil on last iteration)
item.index()     # Current index (0-based)
item.count()     # Total items count
get('all')       # All items as an array
item.values('id')  # The items of the step id
```

## Session functions

Access session-scoped data set with `set('key', val, 'session')` in any resource.

### Session()
Returns the entire session data object.

**Examples:**
```yaml
session()                    # Get all session data
```

### ClearSession()
Deletes every value of the session. Use it for a logout.

### RenewSession()
Gives the session a new ID and keeps its values. Use it for a login, before the first `set()`. See [Log in and log out](/workflow/sessions#log-in-and-log-out).

```yaml
# resources/logout.yaml (part)
before:
  - clearSession()
```

### ForgetChat(id)
Deletes the conversation that a chat of this workflow keeps for this `loop.session` id. It is `true` when there was one. See [Personal data](/workflow/personal-data#delete-what-is-kept-about-one-person).

```yaml
# resources/forget-me.yaml (part)
before:
  - set('deleted', forgetChat(info('sessionId')))
```

## Memory functions

A workflow can keep facts from one run to the next. These functions work in each expression, in `before:`, `after:` and in a prompt. No flag is necessary:

| Function | Description |
|---|---|
| `memory_save(key, value)` | Save a value. A value that is not a text is saved as JSON. Returns `true`, or `false` when the note cannot be written |
| `memory_search(query)` | The entries that match, best first |
| `memory_list()` | All entries |
| `memory_delete(key)` | Delete one entry |

An entry has the fields `key`, `value`, `type`, `createdAt` and `updatedAt`. For example, `memory_search('color')[0].value` is the best match, and `map(memory_list(), .key)` lists the keys.

Each entry is a note in the knowledge vault: `~/.kdeps/notes/projects/<project>/memory/`. The project is the folder that you start kdeps in. All callers of the workflow share one memory. For values of one caller, use [`set(..., 'session')`](/workflow/sessions).

<div v-pre>

```yaml
# resources/llm.yaml
actionId: llm
before:
  - memory_save('last_query', get('q'))
chat:
  model:
    name: llama3.2
  context:
    prompt: |
      Previous questions: {{ map(memory_search('last_query'), .value) }}
      Answer: {{ get('q') }}
```

</div>

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [llm]
before:
  - memory_save('last_response', get('llm').message.content)
apiResponse:
  success: true
  response:
    answer: get('llm').message.content
```

To give a chat with `loop:` this memory, set [`loop.memory: true`](/workflow/agent-loop/memory), or start any workflow with `kdeps run --memory`.

## Array operations

### Filter(array, predicate)
Filters an array by a predicate expression. Use `.` to reference the current element.

```yaml
# resources/example.yaml
before:
  - set('activeUsers', filter(get('users'), .status == 'active'))
  - set('premiumActive', filter(get('users'), .status == 'active' && .tier == 'premium'))
  - set('expensiveItems', filter(get('products'), .price > 100))
```

### Map(array, expression)
Transforms each element in an array.

```yaml
# resources/example.yaml
before:
  - set('userNames', map(get('users'), .name))
  - set('emails', map(get('users'), .email))
  - set('pricesWithTax', map(get('items'), .price * 1.1))
```

To give each element another shape, write an object. `#index` is the place in the list, from 0:

```yaml
map(get('orders'), {name: .customer, total: .price * .qty, row: #index + 1})
```

### Sorting, grouping & selecting

| Function | Result |
|---|---|
| `sortBy(orders, 'total')`, `sortBy(orders, 'total', 'desc')` | The rows in the order of a field. `sort(orders, 'total')` does the same |
| `sortBy(orders, ['city', 'total'])` | The rows by city, and the rows of one city by total |
| `sortBy(orders, .price * .qty)` | The rows in the order of a calculation |
| `sort(list)`, `sort(list, 'desc')`, `reverse(list)` | A list of values in order, or the other way round |
| `sortText(list)`, `sortText(rows, {by: 'name', language: 'sv'})` | Texts in the order of a dictionary. See [SortText](#sorttext-list-options) |
| `take(orders, 3)`, `first(orders, 3)`, `orders[:3]` | The first 3 rows |
| `last(orders, 3)`, `orders[-1]` | The last 3 rows, the last row |
| `1..5` | The list 1, 2, 3, 4, 5 |
| `groupBy(orders, 'city')` | An object: each city with its rows |
| `keys(object)`, `values(object)`, `toPairs(object)` | The keys, the values, or `[key, value]` pairs, in the order of the keys |
| `where(orders, 'city', 'Oslo')` | The rows where a field has that value. With a number, the rows where the field is that number or more: `where(results, 'score', 0.8)` |
| `find(orders, .id == 7)`, `filter(orders, .total > 20)` | The first row that matches, all rows that match |
| `count(orders)`, `count(orders, .paid)` | The number of rows, the number of rows that match |
| `indexOf(list, value)`, `lastIndexOf(list, value)` | The place of a value in a list, from 0. `-1` when the list does not have it |
| `any(orders, .paid)`, `all(orders, .paid)`, `none(orders, .paid)` | `true` or `false` |
| `uniq(list)`, `concat(a, b)`, `flatten(lists)` | Each value one time, two lists as one, lists in a list as one |

A field name in quotes can have dots: `groupBy(orders, 'customer.country')`. A field that is a number
in a text, as in a CSV file, sorts as a number. A row without a value in the field comes last, also
with `'desc'`.

The total for each city. In `before:` and `after:`, put an expression with `: ` or ` #` in it on the
line below `- |`, because YAML gives these a meaning of their own:

```yaml
- |
  set('cities', map(toPairs(groupBy(get('orders'), 'city')), {city: #[0], total: sum(#[1], 'total')}))
```

### Aggregation

```yaml
# resources/example.yaml
before:
  - set('total', sum(get('prices')))
  - set('minPrice', min(get('prices')))
  - set('maxPrice', max(get('prices')))
  - set('avgPrice', sum(get('prices')) / len(get('prices')))
```

`mean()` and `median()` are there too. Each of the five also takes a list of records and the name
of a field:

```yaml
sum(get('orders'), 'total')       # also sum(get('orders'), .price * .qty)
max(get('orders'), 'total')       # the highest total; a row without the field does not count
mean(get('orders'), 'customer.age')
```

A number in a text counts as a number, so the column of a CSV file or the fields of a form add up:
`sum(['1', '2.5'])` is 3.5. An empty cell and `null` do not count. A text that holds no number stops the run with an error that names it.

### First(array) / last(array)
Returns the first or last element of an array. With a number, they return that many elements as a
list: `first(get('items'), 3)`, `last(get('items'), 3)`.

```yaml
# resources/example.yaml
before:
  - set('firstItem', first(get('items')))
  - set('lastItem', last(get('items')))
```

### Len(value)
Returns the length of an array or string.

```yaml
# resources/example.yaml
before:
  - set('itemCount', len(get('items')))
  - set('textLength', len(get('text')))
```

## CSV and tables

### FromCSV(text, options?)
Reads CSV into a list of objects. The first row has the names. A column becomes numbers when all of its cells are plain numbers, so `007` stays text, and an empty cell in such a column has no value.

- **delimiter**: The character between cells. Default: the one that the first row uses, out of `,`, `;`, tab and `|`.
- **numbers**: `false` keeps every cell as text.

```yaml
fromCSV(input('fileContent'))
fromCSV(get('text'), {delimiter: ';', numbers: false})
sum(fromCSV(get('text')), 'qty')      # an empty cell does not count
```

### ToCSV(rows, columns?, options?)
Writes rows as CSV text. A row is an object or a list.

- **columns**: The fields to write, in this order. Default: every field, in alphabetical order.
- **bom**: `true` starts the text with a byte order mark. Excel needs it to read `é`.
- **delimiter**: The character between cells. Default `,`. Excel expects `;` in countries that write a decimal comma.

```yaml
toCSV(get('orders'), ['id', 'customer', 'total'])
toCSV(get('orders'), {bom: true, delimiter: ';'})         # for Excel
```

### ToTable(rows, columns?, 'html'?)
Writes rows as a table in Markdown, or in HTML for an email or a web page. The text of a cell is escaped.

```yaml
toTable(get('orders'), ['customer', 'total'])
toTable(get('orders'), ['customer', 'total'], 'html')
```

See [Make a report](/workflow/reports) for a full example.

## Data files

These functions read the text of a data file into a value, and write a value as such a text. A text that a function cannot read stops the step with an error that names the line. See [JSON, XML, YAML and other data files](/workflow/data-files) for full examples.

### FromXML(text, options?)
Reads XML into an object with the root element as its one field. An element with only text is that text. An element with attributes or elements in it is an object: an attribute is under `@name` and the text under `#text`. An element that is there more than once is a list. A prefix such as `cbc:` is left out of the names. Every value is a text.

- **lists**: The names of the elements that are always a list, also when there is one.
- **attributes**: `false` leaves the attributes out.

```yaml
fromXML(input('fileContent')).Invoice.ID
fromXML(get('xml'), {lists: ['InvoiceLine'], attributes: false}).Invoice.InvoiceLine
sum(fromXML(get('xml'), {lists: ['Line'], attributes: false}).Order.Line, float(.Amount))
```

### ToXML(value, options?)
Writes a value as XML, by the rules of `fromXML`. The value is an object with one field, which is the root element.

- **root**: The name of the root element, for a value that has none.
- **indent**: The number of spaces for each level. Default 2; `0` writes one line.
- **declaration**: `true` starts the text with `<?xml version="1.0" encoding="UTF-8"?>`.
- **order**: The names of the elements that come first in their parent, in this order. The other elements follow in alphabetical order.

```yaml
toXML({order: {'@id': 12, item: ['Helmet', 'Lamp']}})
toXML(get('invoice'), {root: 'Invoice', declaration: true, order: ['ID', 'IssueDate']})
```

### FromYAML(text) / toYAML(value)
Reads YAML, and writes a value as YAML. A date is a text. A file with more than one document gives a list of them.

```yaml
fromYAML(input('fileContent')).open.sat
toYAML(get('settings'))
```

### FromTOML(text) / toTOML(value)
Reads TOML, and writes an object as TOML. A date is a text. `toTOML` leaves out a field without a value.

```yaml
fromTOML(input('fileContent')).server.port
toTOML({server: {port: 8080}})
```

### FromJSONL(text) / toJSONL(rows)
Reads JSON lines (`.jsonl`, `.ndjson`) into a list with a value for each line, and writes a list as JSON lines. Empty lines are left out.

```yaml
filter(fromJSONL(input('fileContent')), .level == 'error')
toJSONL(get('orders'))
```

## Markdown and HTML

These functions change Markdown into HTML and HTML into Markdown, and read the parts of a Markdown text. See [Markdown and web pages](/workflow/markdown-html) for full examples.

### ToHTML(markdown, options?)
Writes Markdown as HTML: headings, lists, tables, links, pictures, code, task lists and footnotes. Front matter at the top is left out. HTML in the text that can run code or change the page (`<script>`, `<style>`, `<iframe>`, forms, `onclick`, `javascript:` links) is left out.

- **page**: `true` gives a whole page, with a title and a style, and not only the HTML of the text.
- **title**: The title of the page. It asks for a page. Default: `title` of the front matter, or the first heading.
- **lang**: The language of the page, such as `en`.
- **raw**: `true` keeps all HTML in the text, also a script. Only for a text that you wrote yourself.

```yaml
toHTML(get('answer'))
toHTML(get('answer'), {page: true})
toHTML(get('answer'), {title: 'Sales in March', lang: 'en'})
```

### ToMarkdown(html, selector?, page?)
Writes HTML as Markdown: headings, paragraphs, lists, tables, links, pictures, quotes and code. Scripts, styles, forms and hidden elements are left out. With a CSS selector, only the elements that match it are in the Markdown. With the address of the page as the third value, each link and picture has its whole address, so a model can open it.

```yaml
toMarkdown(get('fetch').body)
toMarkdown(get('fetch').body, 'main')
toMarkdown(get('fetch').body, '', 'https://example.com/docs/')    # [About](https://example.com/about)
toMarkdown(input('fileContent'), '#content, .comments')
```

### FromMarkdown(text)
Reads a Markdown text into an object with these fields:

- **meta**: The values of the front matter (YAML between `---` lines or TOML between `+++` lines).
- **body**: The Markdown without the front matter.
- **title**: `title` of the front matter, or the first heading.
- **text**: The text without marks.
- **headings**: A list of `{level, text}`.
- **sections**: A list of `{level, title, text}`, one for each heading.
- **links**, **images**: Lists of `{text, url}` and `{alt, url}`.
- **tables**: A list of `{columns, rows}`. A row is an object with a text for each column.
- **tasks**: A list of `{text, done}`.
- **code**: A list of `{language, text}`.

```yaml
fromMarkdown(input('fileContent')).meta.author
fromMarkdown(get('answer')).tables[0].rows
filter(fromMarkdown(get('notes')).tasks, !.done)
fromMarkdown(get('answer')).text
```


## Charts

### Chart(settings)
Draws a chart from numbers and gives it as the text of an SVG picture. See [Charts and graphs](/workflow/charts) for full examples and for every setting.

- **type**: `bar` (default), `line`, `area`, `pie` or `scatter`.
- **labels**, **series**: The names along the axis, and a list of `{name, values}` with one value for each label. **values** is one row of numbers with no name.
- **rows**, **x**, **y**: In place of labels and series: a list of rows, the column of the labels, and the columns of the numbers.
- **title**, **x_label**, **y_label**: The texts of the chart.
- **stacked**, **horizontal**, **show_values**: `true` or `false`.
- **width**, **height**, **colors**, **min**, **max**: The size in pixels, a colour for each series, and the ends of the value axis.

```yaml
chart({type: 'bar', labels: ['Jan', 'Feb'], values: [3, 5]})
chart({type: 'line', title: 'Sales', rows: get('rows'), x: 'month', y: ['sales', 'cost']})
chart({type: 'pie', labels: ['North', 'South'], values: [420, 310], show_values: true})
```

## QR codes and barcodes

### Qr(text, settings)
Makes a QR code and gives it as the text of an SVG picture. See [QR codes and barcodes](/workflow/qr-codes) for full examples and for every setting.

- **text**: What a scanner reads. In its place, the first argument can be `{url: ...}`, `{wifi: {ssid, password}}`, `{contact: {name, phone, email}}`, `{email: ...}`, `{phone: ...}`, `{sms: ...}` or `{geo: {latitude, longitude}}`, also with the settings next to it.
- **size**: The pixels of each side. Default 300.
- **level**: `L`, `M` (default), `Q` or `H`: how much of the code can be hidden.
- **margin**, **color**, **background**: The white border in squares, and colours as `#1e40af`.

```yaml
qr('https://example.com')
qr('https://example.com', {size: 200, level: 'H'})
qr({wifi: {ssid: 'Cafe Guests', password: 'espresso'}, size: 240})
```

### Barcode(text, settings)
Draws a barcode as the text of an SVG picture, with the text under the bars.

- **type**: `code128` (default), `ean13`, `ean8`, `upca`, `upce`, `code39`, `code93`, `itf`, `codabar` or `datamatrix`.
- **width**, **height**: The size in pixels. Without `width`, as wide as the bars need.
- **label**: The text under the bars, or `false` for none.

```yaml
barcode('Order-12345')
barcode('590123412345', {type: 'ean13'})
```

## Compare

See [Compare two versions](/workflow/compare) for full examples and for every setting.

### Diff(old, new, settings?)
Says what changed between two texts, as one text. Without settings it gives the changed lines with `-` and `+`, as `diff -u` does, and an empty text when nothing changed. Two records or lists give one line for each field that changed.

- **format**: `unified` (default), or the new text with the changed words marked: `markdown` (`~~old~~**new**`), `html` (`<del>old</del><ins>new</ins>`) or `inline` (`[-old-]{+new+}`).
- **by**: `line`, `word`, `sentence` or `char`.
- **context**: The lines around each change in `unified`. Default 3.
- **ignore_case**, **ignore_space**: `true` to count `A` and `a`, or one space and two, as the same.

```yaml
diff(get('old'), get('new'))
diff(get('old'), get('new'), {format: 'markdown'})
diff(fromJSON(get('oldSettings')), fromJSON(get('newSettings')))
```

### Changes(old, new, settings?)
Compares as `diff` does and gives a record: `same` (true or false), the counts `added`, `removed` and `changed`, and the list `changes`. For texts each change has `change`, `old`, `new`, `old_line` and `new_line`, and the record has `similarity`. For records and lists each change has `change`, `path`, `old` and `new`.

- **key**: For two lists of records: the field that names a row, such as `id`. The rows are then compared whatever their order, each change has `key` and `field`, and `rows` counts the rows that are new, gone, changed and the same.
- **ignore**: The fields that are not compared.
- **limit**: The most entries in `changes`. `more` counts the rest.
- **by**, **ignore_case**, **ignore_space**: As for `diff`.

```yaml
changes(get('old'), get('new')).same
changes(fromCSV(get('oldCSV')), fromCSV(get('newCSV')), {key: 'sku'})
changes(get('oldRows'), get('newRows'), {key: 'id', ignore: ['updated_at']})
```

### Similarity(a, b, settings?)
How much two texts are alike, from 0 (nothing in common) to 1 (the same). It counts the letters that both have in the same order, and the words for texts of more than 2000 letters.

```yaml
similarity('kitten', 'sitting')                               # 0.6154
similarity(get('name'), get('other'), {ignore_case: true}) > 0.8
```

## Patterns

See [Get values out of a text](/workflow/extract-text) for full examples, and for how to write a backslash in YAML.

### Match(text, pattern, settings?)
The first place in a text that a regular expression matches, or nothing. A pattern without `( )` gives the text that matched, one `( )` gives the text of that part, several give a list, and parts with a name, `(?P<name>...)`, give a record.

- **ignore_case**: `true` to count `A` and `a` as the same.

```yaml
match(get('mail'), '[A-Z]-\d+')                         # 'A-10293'
match(get('mail'), 'order (\w+)', {ignore_case: true})  # the part in ( )
match(get('mail'), '(?P<series>[A-Z])-(?P<no>\d+)').no  # '10293'
match(get('mail'), 'invoice (\d+)') ?? 'none'
```

### MatchAll(text, pattern, settings?)
A list with every match, each in the shape that `match` gives. The list is empty when nothing matches.

```yaml
matchAll(get('mail'), '[A-Z]-\d+')                      # ['A-10293', 'B-553']
len(matchAll(get('log'), 'ERROR'))
```

### RegexReplace(text, pattern, with, settings?)
The text with every match replaced. In `with`, `$1` is the first `( )` part of the match and `${name}` a part with a name. `replace()` looks for a text as it is written, and this function for a pattern.

```yaml
regexReplace(get('text'), '\s+', ' ')
regexReplace('Lee, Ann', '(\w+), (\w+)', '$2 $1')       # 'Ann Lee'
```

### RegexSplit(text, pattern, settings?)
The parts of a text between the matches of a pattern.

```yaml
regexSplit('a, b;c', '\s*[,;]\s*')                       # ['a', 'b', 'c']
```

### Extract(text, kind)
A list of the values of one kind in a text, in the order they stand there: `email`, `link`, `phone`, `number`, `amount`, `date`, `hashtag`, `mention`, `ip`, `iban` or `card`. `number` gives numbers, `amount` gives records with `text`, `value` and `currency`, and the other kinds give texts.

```yaml
extract(get('mail'), 'email')                            # ['ann@example.com']
first(extract(get('mail'), 'link')) ?? 'no link'
sum(map(extract(get('invoice'), 'amount'), .value))
```

## Ids, hashes and signatures

See [Ids, hashes, signatures and tokens](/workflow/ids-and-signatures) for full examples.

### Uuid(version?)
A new id that no other call gives. `uuid(7)` starts with the time, so such ids sort in the order they were made.

```yaml
uuid()                                   # '7c121da1-5241-4e18-be67-636fb02d92b0'
uuid(7)                                  # '01a2c451-cac2-7f30-ab60-67644312ac35'
```

### Random(low?, high?)
Without arguments, a number from 0 up to 1. With two whole numbers, a whole number from `low` to `high`, both included. The numbers come from the random source of the operating system.

```yaml
random()                                 # 0.4172
random(1, 6)                             # 4
```

### RandomText(length, signs?)
A text of random signs: letters and digits, or the signs you name. The names `digits`, `letters`, `lower`, `upper` and `hex` stand for those signs. Any other text is a list of signs of your own. Safe for a login code or a password.

```yaml
randomText(8)                            # 'zvhV1Orx'
randomText(6, 'digits')                  # '043601'
randomText(4, 'ACDEFHJK')                # 'HKAC'
```

### Shuffle(list) / sample(list, count?)
`shuffle` gives the list in a random order. `sample(list)` gives one random item, and `sample(list, 3)` a list of three different items.

```yaml
shuffle(get('questions'))
sample(['ann', 'bob', 'cy'])             # 'bob'
sample(get('questions'), 3)
```

### Hash(text, algorithm?, encoding?)
The hash of a text: the same text always gives the same hash.

- **algorithm**: `sha256` (the default), `sha1`, `sha384`, `sha512` or `md5`.
- **encoding**: `hex` (the default), `base64` or `base64url`.

```yaml
hash(get('email'))                       # 64 hex signs
hash(get('email'), 'md5')
hash(get('body'), 'sha256', 'base64')
```

### Hmac(key, data, algorithm?, encoding?)
The signature of `data` with a shared secret (HMAC). The algorithm and the encoding are the ones of `hash`. An empty key is an error. `hmacSHA256(key, data)` is the same as `hmac(key, data)`.

```yaml
'sha256=' + hmac(env('APP_SECRET'), request.rawBody)
hmac(secret('SHOP_SECRET'), request.rawBody, 'sha256', 'base64')
```

### SecureEqual(a, b)
`true` when two texts are the same and not empty. It takes the same time for any two texts, so use it and not `==` to compare a signature or a token with the one you expect.

```yaml
secureEqual(request.headers['X-Hub-Signature-256'], 'sha256=' + hmac(env('APP_SECRET'), request.rawBody))
```

### Jwt(claims, key, settings?)
A signed token (JWT) with the claims. A key that is a text signs with HS256. The text of a private key file signs with RS256 (RSA) or ES256 (EC). kdeps adds the claim `iat`.

- **expires**: How long the token counts: `'15m'`, `'1h'`, `'7d'` or a number of seconds.
- **algorithm**: `HS256`, `HS384`, `HS512`, `RS256`, `RS384`, `RS512`, `ES256` or `ES384`.
- **kid**, **header**: The id of the key, and more fields for the header.

```yaml
jwt({sub: get('user')}, secret('JWT_SECRET'), {expires: '1h'})
jwt({iss: env('GITHUB_APP_ID')}, secret('GITHUB_APP_KEY'), {expires: '9m'})
```

### JwtVerify(token, key, settings?)
Checks the signature and the time of a token. Gives a record with `valid` (true or false), `reason` (why not), `claims` and `header`. The claims are empty when the token is not valid. The key is the shared secret, a public key file, a certificate, or a JWKS document. A token whose algorithm is of another kind than the key is never valid.

- **issuer**, **audience**: What the claims `iss` and `aud` have to be.
- **algorithm**: The only algorithm that counts.
- **leeway**: How far the clock of the signer may differ, such as `'30s'`.

```yaml
jwtVerify(request.headers['X-User-Token'], secret('JWT_SECRET')).valid
jwtVerify(get('token'), get('keys').body, {issuer: 'https://login.example.com/', audience: 'my-api'}).claims.sub
```

### JwtDecode(token)
The `header` and the `claims` of a token, read without any check. Anyone can write such a token: to decide who the caller is, use `jwtVerify`.

### ToHex(text) / fromHex(text)
A text as hex signs, and back.

```yaml
toHex('abc')                             # '616263'
fromHex('616263')                        # 'abc'
```

### ToBase64Url(text) / fromBase64Url(text)
Base64 with `-` and `_` and no `=` at the end, for a link or a file name. `fromBase64Url` reads both forms of base64. `toBase64(text)` and `fromBase64(text)` are the plain form.

```yaml
toBase64Url('a?b>c')                     # 'YT9iPmM'
fromBase64Url('YT9iPmM')                 # 'a?b>c'
```

### Urldecode(text)
The text that `urlencode(text)` made: `%20` and `+` are a space again.

```yaml
urldecode('a+b%26c')                     # 'a b&c'
```

## Web addresses

See [Web addresses](/workflow/web-addresses) for full examples.

### UrlParse(address)
The parts of an address as a record: `valid`, `reason`, `scheme`, `host`, `port`, `domain`, `subdomain`, `origin`, `path`, `file`, `extension`, `query`, `queryText`, `fragment`, `user`, `password` and `url`. A text that is not a whole address gives `valid: false` and the reason, and no error. A query name that is given more than once has a list.

```yaml
urlParse('https://shop.example.co.uk/a/b.pdf?page=2').host      # 'shop.example.co.uk'
urlParse('https://shop.example.co.uk/a/b.pdf?page=2').domain    # 'example.co.uk'
urlParse('https://shop.example.co.uk/a/b.pdf?page=2').query.page   # '2'
urlParse('not an address').valid                                # false
```

### IsUrl(text)
`true` for a whole web address: `http://` or `https://`, a host, and no space.

```yaml
isUrl('https://example.com/a')           # true
isUrl('example.com')                     # false
```

### UrlBuild(address, parts?)
The address with the parts of the record: `query`, `path`, `fragment`, `scheme`, `host`, `port`. Every value is encoded. The values of `query` go into the query of the address, and `nil` removes a name. A list for `path` adds parts to the path. With one record and no address, the address is made from the parts.

```yaml
urlBuild('https://api.example.com/search', {query: {q: 'red shoes', page: 2}})
# 'https://api.example.com/search?page=2&q=red%20shoes'
urlBuild('https://api.example.com/v1', {path: ['files', 'my file.pdf']})
# 'https://api.example.com/v1/files/my%20file.pdf'
urlBuild({host: 'example.com', path: '/search', query: {q: 'tea'}})
# 'https://example.com/search?q=tea'
```

### UrlJoin(page, link)
The whole address of a link that stands on a page. A list of links gives a list of addresses. A link that is a whole address stays as it is.

```yaml
urlJoin('https://example.com/docs/a.html', '../up')            # 'https://example.com/up'
urlJoin('https://example.com/docs/a.html', ['next.html', '/about'])
```

### UrlClean(address, settings?)
The address in one form, so that two addresses of the same page are the same text: scheme and host in small letters, no port of the scheme, no `.` and `..` in the path, no part after `#`, and no query values that track a visitor (`utm_*`, `fbclid`, `gclid` and others). Settings: `remove` and `keep` (names, which may end with `*`), `query: false`, `sort: true`, `fragment: true`.

```yaml
urlClean('HTTPS://Example.com:443/a/../b?utm_source=mail&id=7#part')    # 'https://example.com/b?id=7'
urlClean(get('link'), {remove: ['ref', 'session*'], sort: true})
```

### QueryString(record) / parseQuery(text)
`queryString` writes a record as a query with no `?` in front. `parseQuery` reads a query, the body of a form, or the query of a whole address.

```yaml
queryString({q: 'red shoes', page: 2})   # 'page=2&q=red%20shoes'
parseQuery('a=1&b=two+words').b          # 'two words'
```

### Urlencode(text, kind?)
The text as one value of a query, with `+` for a space. With `'path'`, the text as one part of a path, with `%20` for a space and `%2F` for `/`. A record gives the same as `queryString(record)`.

```yaml
urlencode('my file.pdf')                 # 'my+file.pdf'
urlencode('my file.pdf', 'path')         # 'my%20file.pdf'
```

## Amounts

Functions that write a number for a person to read, and read one that a person wrote. Each one that writes a text takes the code of a language. See [Money, units and durations](/workflow/amounts) for a guide.

### FormatMoney(amount, currency, settings?)
Writes an amount with the sign and the digits of its currency.

- **currency**: A code of three letters such as `EUR`, `USD` or `JPY`.
- **settings**: The code of a language, or a record: `language`, `symbol` (`'symbol'`, `'narrow'`, `'code'` or `'none'`) and `digits`.

```yaml
formatMoney(1234.5, 'EUR')                  # €1,234.50
formatMoney(1234.5, 'EUR', 'de')            # 1.234,50 €
formatMoney(1234.5, 'JPY')                  # ¥1,235
formatMoney(19.9, 'CAD', {symbol: 'narrow', digits: 0})   # $20
```

### FormatPercent(ratio, digits?, language?)
Writes a part of a whole as a percentage, with at most two digits after the decimal point.

```yaml
formatPercent(0.256)            # 25.6%
formatPercent(1 / 3, 0)         # 33%
formatPercent(0.256, 1, 'de')   # 25,6 %
```

### FormatBytes(size, digits?, 'binary'?)
Writes a number of bytes with the unit that fits. With `'binary'` the units are steps of 1024. The settings can be a record: `digits`, `binary` and `language`.

```yaml
formatBytes(1536000)                # 1.5 MB
formatBytes(1536000, 2, 'binary')   # 1.46 MiB
```

### ParseBytes(text)
Reads a size such as `1.5 MB`, `10G` or `512 KiB` as a number of bytes. A text that is not a size gives no value.

```yaml
parseBytes('1.5 MB')            # 1500000
parseBytes(get('limit')) ?? 0
```

### FormatDuration(length, style?, language?)
Writes a length of time in words. The length is a duration, a number of seconds, or a text that `duration()` reads.

- **style**: `'long'` (default), `'short'`, `'narrow'` or `'clock'`.
- A number is the most units to write. The settings can be a record: `style`, `parts` and `language`.

```yaml
formatDuration(duration('90m'))                   # 1 hour, 30 minutes
formatDuration(3725, 'narrow')                    # 1h 2m 5s
formatDuration(3725, 'clock')                     # 1:02:05
formatDuration(now() - date(get('started')), 2)   # 5 days, 4 hours
```

### TimeAgo(date, language?)
Says how long before or after now a time is. The second value can be a record: `language`, and `now` for another time to count from.

```yaml
timeAgo(get('created'))              # 3 hours ago
timeAgo(now() + duration('49h'))     # in 2 days
timeAgo('2026-12-25', 'es')          # hace 5 días
```

### DateDiff(from, to, unit?)
Counts the days from one date to another, on the calendar. The unit can be `seconds`, `minutes`, `hours`, `days`, `weeks`, `months` or `years`.

```yaml
dateDiff(now(), get('deadline'))            # 6
dateDiff(get('born'), now(), 'years')       # 41
```

### Convert(value, from, to)
Writes a measure in another unit of the same kind: length, weight, temperature, volume, area, speed, time, data, energy, pressure or power. The [guide](/workflow/amounts#units) lists the units.

```yaml
convert(5, 'mi', 'km')      # 8.04672
convert(100, 'f', 'c')      # 37.7777777777778
```

### Plural(count, word, plural?)
Writes a count with its word. kdeps makes the plural of an English word; for another language, give a record of forms and the code of the language. `#` is the place of the number.

```yaml
plural(3, 'file')                                              # 3 files
plural(2, 'cactus', 'cacti')                                   # 2 cacti
plural(get('n'), {one: '# Datei', other: '# Dateien'}, 'de')   # 1.234 Dateien
```

### Ordinal(number)
Writes a place in a row, in English: `ordinal(3)` is `3rd` and `ordinal(22)` is `22nd`.

### ParseNumber(text, language?)
Reads a number as people write it. A text that is not one number gives no value.

```yaml
parseNumber('€ 1.234,50')      # 1234.5
parseNumber('12 %')            # 12
parseNumber('1.234', 'de')     # 1234
parseNumber(get('qty')) ?? 0
```

## Contact details

Functions that check and tidy what a person typed. The ones that start with `parse` give a record with `valid` and `reason`, and never fail. See [Email addresses, phone numbers and names](/workflow/contact-details) for a guide.

### ParseEmail(text)
The parts of an email address: `valid`, `reason`, `address` (no spaces around it, the domain in small letters), `local`, `domain`, `name` and `suggestion`. It reads `Ann Lee <ann@example.com>` and `mailto:ann@example.com` too.

```yaml
parseEmail(' Ann Lee <Ann@Example.COM> ').address     # Ann@example.com
parseEmail('ann@gmial.com').suggestion                # ann@gmail.com
parseEmail('ann@example').reason                      # the domain example has no ending such as .com
```

### IsEmail(text)
True for a text that is an email address and nothing more: no name and no spaces around it.

```yaml
isEmail('ann@example.com')              # true
isEmail('ann@example')                  # false
```

### ParsePhone(text, country?)
A phone number: `valid`, `reason`, `number` (`+14155552671`), `international`, `national`, `link` (`tel:`), `country`, `countryCode`, `kind` and `extension`.

- **country**: The code of two letters or the name of the country of a number that has no country code, such as `US`, `NL` or `Netherlands`. A country code in the number wins.

```yaml
parsePhone('(415) 555-2671', 'US').number             # +14155552671
parsePhone('+31 6 12345678').international            # +31 6 12345678
parsePhone('+31 6 12345678').kind                     # mobile
parsePhone('06 12345678').reason                      # it has no country code: ...
```

### IsPhone(text, country?)
True for a phone number that a country gives out.

```yaml
isPhone('+31 6 12345678')               # true
isPhone('06 12345678', 'NL')            # true
isPhone('06 12345678')                  # false
```

### ParseIban(text) / isIban(text)
`parseIban` gives `valid`, `reason`, `iban` (no spaces, capital letters), `formatted` (a space after every four characters), `country` and `account`. `isIban` is true when the length fits the country and the check digits fit the rest.

```yaml
parseIban('nl91abna0417164300').formatted             # NL91 ABNA 0417 1643 00
isIban('NL91 ABNA 0417 1643 01')                      # false
```

### ParseCard(text) / isCard(text)
`parseCard` gives `valid`, `reason`, `number` (digits only), `brand`, `last4` and `masked`. `isCard` is true when the check digit fits.

```yaml
parseCard('4242-4242-4242-4242').brand                # visa
parseCard('4242 4242 4242 4242').masked               # **** **** **** 4242
isCard('4242 4242 4242 4241')                         # false
```

### TitleCase(text) / capitalize(text) / initials(name)
`titleCase` gives each word a capital first letter and removes spaces that are too many; a word with small and capital letters stays as it is. `capitalize` changes the first letter only. `initials` gives the first letter of each word.

```yaml
titleCase('  ann  DE VRIES ')           # Ann De Vries
capitalize('thank you')                 # Thank you
initials('Ann de Vries')                # ADV
```

## Places

Functions for coordinates, distances, countries, postal codes and postal addresses. They use data that kdeps has inside it, and call no service. See [Places, distances and addresses](/workflow/places) for a guide.

A place is a text (`'52.52, 13.405'`, `'52°31′12″N 13°24′18″E'`, a map link), a list (`[52.52, 13.405]`) or a record with `lat` and `lon` (or `latitude`, `lng`, `long`, `longitude`). A record with the place under `location`, `coordinates`, `position`, `geo` or `point`, and a GeoJSON `Point` or `Feature`, count too.

### ParseCoordinates(text)
A pair of coordinates as a record: `valid`, `reason`, `lat`, `lon`, `text` (`52.52, 13.405`) and `dms` (`52°31′12″N 13°24′18″E`). It reads decimal degrees, degrees with minutes and seconds, the letters N, S, E and W, `geo:52.52,13.405` and the address of a page of Google Maps, OpenStreetMap or Apple Maps. It never fails: a text that is not a pair gives `valid: false` and the reason.

```yaml
parseCoordinates('N 52 31.2 E 13 24.3').text    # 52.52, 13.405
parseCoordinates('151.2, -33.8').reason         # the latitude 151.2 is over 90: ...
```

### IsCoordinates(value)
True for a text, a list or a record that is a place.

### Distance(from, to, unit?)
The distance between two places as the crow flies, in kilometres, or in the unit: `'km'`, `'m'`, `'mi'`, `'nmi'` or `'ft'`. Four numbers work too: `distance(lat1, lon1, lat2, lon2)`. A value that is not a place is an error.

```yaml
distance('52.52, 13.405', '48.8566, 2.3522')          # 877.465
distance(get('shop'), get('customer'), 'mi')
```

### Bearing(from, to) / compass(degrees)
`bearing` gives the direction from one place to another in degrees: 0 is north and 90 east. `compass` writes degrees as `N`, `NE`, `E`, `SE`, `S`, `SW`, `W` or `NW`.

```yaml
compass(bearing('52.52, 13.405', '48.8566, 2.3522'))  # SW
```

### Nearest(place, list, settings?)
The records of a list that have a place, the closest first, each with a `distance`. The third value is a number of records, or settings: `count`, `within` (a distance) and `unit`. A record without a place is left out.

```yaml
nearest(get('where'), get('shops'), 3)
nearest(get('where'), get('shops'), {within: 30, unit: 'mi', count: 5})
```

### Bounds(place, radius, unit?)
The box on the map around a place: `minLat`, `maxLat`, `minLon` and `maxLon`, for two `BETWEEN` conditions of a database query.

### MapLink(place, settings?)
The address of a map page that shows a place. The place is a pair of coordinates, or a name or an address that the map searches. The second value is a service (`'osm'`, `'google'`, `'apple'` or `'geo'`) or settings: `service`, `zoom` (1 to 19) and `from` (a place to start from, for a route).

```yaml
mapLink('52.52, 13.405')                        # https://www.openstreetmap.org/?mlat=52.52&mlon=13.405#map=16/52.52/13.405
mapLink('Brandenburg Gate, Berlin', 'google')   # https://www.google.com/maps/search/?api=1&query=Brandenburg+Gate%2C+Berlin
```

### Country(text, language?)
A country from its code of two or three letters or its name in any language: `valid`, `reason`, `code` (`NL`), `code3` (`NLD`), `number` (528), `name` (in the language, or in English), `english`, `flag`, `currency` (`EUR`), `callingCode` (31), `continent`, `timezone` (the main one) and `timezones`. It never fails: a text that is not a country gives `valid: false`.

```yaml
country('Deutschland').code       # DE
country('DE', 'fr').name          # Allemagne
country('JP').timezone            # Asia/Tokyo
```

### Countries(language?)
Every country as `{code, name, flag}`, in the order of the alphabet of the language.

### ParsePostcode(text, country) / isPostcode(text, country)
`parsePostcode` checks the shape of a postal code of a country and gives `valid`, `reason`, `postcode` (as the country writes it), `country` and `label` (`Postal code`, `ZIP code`, `Eircode`, `PIN code`). `isPostcode` gives true or false. The country is a code or a name; one that does not exist is an error.

```yaml
parsePostcode('sw1a1aa', 'GB').postcode   # SW1A 1AA
isPostcode('1234', 'US')                  # false
```

### CheckAddress(record)
Whether a postal address has the parts that its country needs, a state that the country has and a postal code of the right shape: `valid`, `reason`, `missing` (a list of parts), `address` (the record to store, with the country and the state as codes) and `text` (the address in lines). The parts are `name`, `organization`, `street`, `district`, `city`, `state`, `postcode` and `country`; the usual other names (`zip`, `postalCode`, `town`, `province`, `company`, `address1`) count too.

```yaml
checkAddress({city: 'Berlin', country: 'DE'}).reason   # an address in DE needs a street and a postal code
```

### FormatAddress(record, settings?)
A postal address in the order of its country, one part on each line. Settings: `from` (the country of the sender: the address is written for an envelope), `language` (of the name of the country), `country: false` (no line with the country), `html: true` and `latin: true`.

```yaml
formatAddress({street: 'Damrak 1', city: 'Amsterdam', postcode: '1012lg', country: 'NL'})
# Damrak 1
# 1012 LG Amsterdam
# Netherlands
```

### AddressFields(country, language?)
What a form for an address of a country asks: `fields` (in the order of the country), `required`, `labels`, `states` (each `{code, name}`) and `postcodePattern`.

### Sin(angle), cos, tan, asin, acos, atan, atan2(y, x)
Trigonometry, with the angle in radians. `radians(degrees)` and `degrees(radians)` change the unit, and `pi()` is 3.14159... `log(number)` is the natural logarithm, `log10(number)` the one of base 10, and `exp(number)` is e to a power. A value without a result, such as `log(0)`, is an error.

```yaml
sin(radians(30))        # 0.5
degrees(atan2(1, 1))    # 45
```

## Tables

Functions for lists of records that belong together. See [Combine and clean tables](/workflow/tables) for a guide.

| Function | Result |
|---|---|
| `joinTables(orders, customers, 'customer_id')`, `joinTables(orders, customers, {customer_id: 'id'})` | Each order with the fields of its customer. The settings are `keep` (`'left'`, `'matched'`, `'unmatched'`, `'all'`), `fields`, `prefix`, `first` and `ignore_case` |
| `closest(text, customers, 'name')`, `closest(text, names)` | The entry that is written most like the text, or `null`. The settings are `least`, a number from 0 to 1 for how alike it must be, and `most`, for a list of `{match, alike}`. See [Match two lists](/workflow/match-lists#without-a-model) |
| `duplicates(list)`, `duplicates(people, 'email')` | The values that are there more than one time, or the groups of records with the same value. The settings are `ignore_case` and `similar` |
| `totals(orders, 'city', 'amount')`, `totals(orders, 'city', {best: 'max amount'})` | A row for each city, with the count of its rows and the totals |
| `pivot(orders, 'product', 'month', 'amount')` | A row for each product and a column for each month, with the sum of the amount. The fifth argument is another total, such as `'mean'` |
| `accuracy(rows, 'label', 'choice')` | How many rows have the right label: `right`, `total`, `share`, `labels`, `mistakes` and `wrong`. The second argument is the field with the right label, the third one the field to check. See [Sort messages into categories](/workflow/categories#how-many-are-right) |
| `rename(record, {old: 'new'})` | The record with other names for some fields. Also for a list of records |

## Translations

| Function | Result |
|---|---|
| `checkTranslation(source, translation)`, `checkTranslation(source, translation, {format: 'json', keep: ['Acme']})` | What a translated file lacks: `ok`, `texts`, `missing`, `broken`, `same` and `extra`. For a `.po` file, give only that file. See [Translate texts and files](/workflow/translations#check-the-result) |

## Check a text

| Function | Result |
|---|---|
| `checkText(text, {max: '160 characters', avoid: ['best']})` | Which rules a text does not keep to: `ok`, `check`, `characters` and `words`. The rules are `max`, `min`, `use`, `avoid`, `sentenceWords`, `language` and `from`. See [Write texts to your rules](/workflow/write-texts#check-a-text-that-is-there) |

## Transcripts and subtitles

A segment is a record with `start` and `end` in seconds, `text` and sometimes `speaker`. Each function takes a list of segments, or the text of an `.srt` or `.vtt` file. See [Recordings, transcripts and subtitles](/workflow/recordings) for a guide.

| Function | Result |
|---|---|
| `transcript(file('meeting.vtt'))` | The list of segments. It also reads the JSON that a speech service gives with times |
| `transcriptText(segments)`, `transcriptText(segments, {times: false})` | A text to read: `[12:40] Ann: Hello.` |
| `subtitles(segments)`, `subtitles(segments, 'vtt', {width: 32, lines: 1, shift: -2.5})` | A subtitle file. `width` is the most characters on a line (42), `lines` the most lines at one time (2), and `shift` moves the times by a number of seconds |

## Lists

Functions for parts of a list, the fields of records, sets and statistics. The name of a field is a text in quotes and can have dots (`'customer.country'`). A list that is not there counts as an empty list. See [Lists of records](/workflow/lists) for a guide.

| Function | Result |
|---|---|
| `range(5)`, `range(2, 6)`, `range(0, 100, 25)` | A list of numbers, the end included. A start after the end counts down |
| `chunk(list, 10)` | Lists of 10 items. The last one can be shorter |
| `window(list, 2)`, `window(list, 2, 2)` | Each run of 2 items that follow each other. The third argument is how far the next run starts |
| `drop(list, 2)` | The list without its first 2 items |
| `nth(list, 0)`, `nth(list, -1)` | The item at a place, from 0, or from the end. `null` when the list is too short |
| `zip(a, b, ...)` | Item 1 of each list, then item 2 of each. A shorter list gives `null` |
| `transpose(rows)` | The columns of a list of rows as rows |
| `pluck(list, 'field')` | The field of each record. `null` for a record without it |
| `pick(record, 'a', 'b')`, `omit(record, 'a')` | A record with only these fields, or without them. Also for a list of records, and with the fields as one list |
| `keyBy(list, 'field')` | A record with each item under the value of its field. A number finds it too: `byId[order.customer_id]` |
| `countBy(list)`, `countBy(list, 'field')` | A record: each value with how many times it is there |
| `minBy(list, 'field')`, `maxBy(list, 'field')` | The record with the lowest or the highest number in the field |
| `unique(list)`, `uniqBy(list, 'field')` | Each value one time, or the first record for each value of a field, or of a list of fields |
| `compact(list)` | The list without `null`, empty texts, empty lists and empty records. `0` and `false` stay |
| `without(list, value, ...)` | The list without these values |
| `difference(list, other, ...)` | The items of the first list that no other list has |
| `intersection(list, other, ...)` | The items that all lists have, each one time |
| `union(list, other, ...)` | The items of all lists, each one time |
| `includes(list, value)` | `true` when the list has the value. Also for a text and a part of it, and a record and the name of a field |
| `append(list, value, ...)`, `prepend(list, value, ...)` | A new list with the values at the end or at the start |
| `product(list)`, `runningTotal(list)` | All numbers multiplied; the sum up to each place |
| `variance(list)`, `stddev(list)` | How far the numbers are from their mean, for a sample. With `'population'` as the second argument, for a whole group |
| `percentile(list, 90)` | The value below which 90 percent of the numbers are. 50 is the median |
| `mode(list)` | The values that are there the most times, as a list |
| `stats(list)` | `{count, sum, min, max, mean, median, stddev}` |

```yaml
chunk(range(1, 5), 2)                      # [[1, 2], [3, 4], [5]]
fromPairs(zip(['tea', 'milk'], [3, 2]))    # {tea: 3, milk: 2}
countBy(get('orders'), 'city')             # {Bergen: 1, Oslo: 2}
stddev(pluck(get('orders'), 'total'))      # a number in a text counts as a number
```

The number 1 and 1.0 are the same value for these functions, and the text `'1'` is another one. The statistics leave out an item without a value (`null`). A text that holds no number stops the run with an error that names it.

## Text forms

Functions that give a text another form. A number or another value counts as its text, and a value that is not there as an empty text. See [Slugs, file names and tidy text](/workflow/text-forms) for a guide.

### Slug(text, separator?)
A text as a part of a web address or an id: small letters and digits, with `-` between the words. Accents go, and an apostrophe goes without a gap. Letters of other alphabets stay.

```yaml
slug('Crème Brûlée & Co.')          # creme-brulee-co
slug('Hello big world', '_')        # hello_big_world
```

### FileName(text)
A name that every system takes for a file. It has no `/ \ : * ? " < > |` and no control characters, no spaces or dots at the ends, and at most 255 bytes. Such a character between two words becomes `-`. The extension stays, a name that Windows keeps (`CON`, `NUL`, `COM1`) gets `_` in front, and a text with nothing left gives `file`.

```yaml
fileName('Report: Q3/Q4 results?.pdf')   # Report Q3-Q4 results.pdf
fileName('../../etc/passwd')             # etc-passwd
```

### StripAccents(text)
The letters without their accents: `Zoë Müller, São Paulo` gives `Zoe Muller, Sao Paulo`. `ß`, `æ`, `œ`, `ø`, `đ`, `ł` and `þ` become `ss`, `ae`, `oe`, `o`, `d`, `l` and `th`.

### CamelCase(text) / pascalCase(text) / snakeCase(text) / kebabCase(text) / constantCase(text) / sentenceCase(text)
A name in another style. Each reads words with spaces, `snake_case`, `kebab-case`, `camelCase` and `PascalCase`.

```yaml
camelCase('shipping_address')       # shippingAddress
pascalCase('shipping address')      # ShippingAddress
snakeCase('shippingAddress')        # shipping_address
kebabCase('Shipping Address')       # shipping-address
constantCase('apiKey')              # API_KEY
sentenceCase('shipping_address')    # Shipping address
```

### Squish(text) / cleanText(text)
`squish` makes every run of spaces, tabs and line ends one space and takes the ones at the ends away. `cleanText` keeps the lines: it gives every line the same line end, takes away characters that cannot be seen and spaces at the end of a line, makes every kind of space a plain space, and makes more than one empty line one.

```yaml
squish('  a \n  b ')                # a b
cleanText(get('email'))             # the same paragraphs, tidy
```

### IsBlank(value)
True for a value that is not there, for a text with only spaces, line ends or characters that cannot be seen, and for a list or a record with nothing in it. `0` and `false` are not blank.

### Words(text) / wordCount(text) / sentences(text) / lines(text)
The words, the sentences or the lines of a text as a list, and the number of words. A word is a run of letters and digits, with the apostrophes and hyphens inside it. Each character of Chinese or Japanese is a word. A full stop after a short form (`Dr.`, `e.g.`), after one capital letter or inside a number does not end a sentence.

```yaml
words('Don’t stop, well-known!')    # ["Don’t", "stop", "well-known"]
wordCount('one two  three')         # 3
sentences('Dr. Lee came. He left.') # ["Dr. Lee came.", "He left."]
lines('a\r\nb')                     # ["a", "b"]
```

### ReadingTime(text, wordsPerMinute?)
The minutes that it takes to read a text, as a whole number that is rounded up. The speed is 200 words a minute unless you give another.

### TruncateWords(text, count, end?)
The first `count` words of a text, then `...` when it cut something off. A third value gives another end.

```yaml
truncateWords('The quick brown fox, jumps over', 4)    # The quick brown fox...
```

### CountOf(text, part)
How many times `part` is in `text`. Places do not overlap, and capital letters count: use `lower()` on both to ignore them.

### PadLeft(text, width, character?) / padRight(text, width, character?) / center(text, width, character?)
A text of `width` characters, with spaces or another character before it, after it, or on both sides. A text that is long enough stays as it is.

```yaml
padLeft(42, 6, '0')                 # 000042
padRight('Total', 10, '.')          # Total.....
center('MENU', 12, '=')             # ====MENU====
```

### Wrap(text, width)
A text with line ends between words, so that no line is longer than `width` characters. A longer word stays whole. The line ends and empty lines of the text stay.

### Indent(text, by?) / dedent(text)
`indent` puts two spaces before each line that is not empty, or `by` spaces when `by` is a number, or `by` itself when it is a text (`indent(text, '> ')`). `dedent` takes away the spaces and tabs that every line starts with, and the empty lines at the start and the end.

## String operations

### Case conversion

```yaml
# resources/example.yaml
before:
  - set('lowercase', lower(get('text')))
  - set('uppercase', upper(get('text')))
  - set('trimmed', trim(get('text')))
```

`titleCase(text)` and `capitalize(text)` write capital first letters: see [Contact details](#contact-details).

### Joining with +

`+` joins a number, a date, `true` or `false` to a text that you write in the expression:
`'Total: ' + sum(get('prices'))`. A value that is missing is an error, and so is a list or an
object. When neither side is written as text, both must be text or both must be numbers.

### Splitting & joining

```yaml
# resources/example.yaml
before:
  - set('words', split(get('csv'), ','))
  - set('lines', split(get('text'), '\n'))
  - set('commaSeparated', join(get('items'), ', '))
```

`join()` takes numbers, dates and objects too, and writes them as `string()` does.

### Replacing

```yaml
# resources/example.yaml
before:
  - set('replaced', replace(get('text'), 'old', 'new'))
```

### Fill(text, values)
Puts values in the places of a text. A place is a name in double braces.

- **text**: The text with the places, often `file('templates/letter.md')`.
- **values**: A record. A path such as `client.city` reads a value inside a value. A path into a list, such as `items.price`, writes the line again for each item.

A place without a value is an error that lists the names in `values`.

<div v-pre>

```yaml
fill('Dear {{Name}}, you owe {{Amount}}.', {Name: 'Ann', Amount: 80})   # Dear Ann, you owe 80.
fill(file('templates/letter.md'), item)                               # a letter for each item
```

</div>

See [Letters and emails to a list](/workflow/letters).

### Truncate(text, length)
Returns the first `length` characters, then `...` when the text was longer.

```yaml
# resources/example.yaml
before:
  - set('preview', truncate(input('fileContent'), 200))
```

A function can also follow a `|`, which passes the value on its left as the first argument: `input('fileContent') | truncate(200)`.

### String matching

`contains`, `startsWith`, `endsWith`, and `matches` are infix operators, not functions. `matches` gives true or false: for the text that matched, use [`match()`](#match-text-pattern-settings).

```yaml
# resources/example.yaml
before:
  - set('hasKeyword', get('text') contains 'important')
  - set('isUrl', get('url') startsWith 'https://')
  - set('isImage', get('filename') endsWith '.jpg')
  - set('isEmail', get('email') matches '^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$')
```

## Numbers

### Round(number, digits?)
Rounds half away from zero. Without `digits`, the result is a whole number.

```yaml
round(16.58333, 2)           # 16.58
round(2.675, 2)              # 2.68
round(16.58333)              # 17
```

`floor()`, `ceil()` and `abs()` are there too. `sqrt(16)` is `4`, `2 ** 10` is `1024`, and `clamp(number, low, high)` keeps a number between two limits.

A calculation has no float noise: `0.1 + 0.2` is `0.3` and `1.15 * 100` is `115`. An expression that divides by zero stops with an error. `//` starts a comment, so write `int(a / b)` for a division without a fraction.

### FormatNumber(number, digits?, thousands?, decimal?)
Writes a number for a person to read. The result is text, so calculate first.

- **digits**: Digits after the decimal point. Without it, the number keeps the ones it has.
- **thousands**: Text between groups of three digits. Default `,`. Write `''` for none.
- **decimal**: The decimal point. Default `.`.
- **language**: A code such as `'de'` or `'en-IN'`, in the place of thousands and decimal. It writes both signs as that language does.

```yaml
formatNumber(2500000.5, 2)             # 2,500,000.50
formatNumber(2500000.5, 2, '.', ',')   # 2.500.000,50
formatNumber(2500000.5, 2, 'de')       # 2.500.000,50
formatNumber(12.5, 2, '')              # 12.50
formatNumber(1234567, 'compact')       # 1.2M
formatNumber(1234567, 'compact', 'de') # 1,2 Mio.
'EUR ' + formatNumber(sum(get('prices')), 2)
```

### SortText(list, options?)
Sorts texts in the order of a dictionary: `é` stands next to `e`, and `item 2` before `item 10`. `sort()` compares the codes of the letters, so it puts `Äpfel` after `zebra`.

- **by**: The field to sort by, for a list of objects.
- **language**: A language code. Some languages have their own order: in Swedish, `ä` comes after `z`.
- **order**: `'desc'` for the other way round.

```yaml
sortText(['zebra', 'été', 'Äpfel'])                       # Äpfel, été, zebra
sortText(get('clients'), {by: 'name', language: 'sv'})
```

### Mask(text, kind...)
Replaces personal data in a text by the name of its kind. The values cannot be put back. With no kind, it hides all of them: `email`, `iban`, `card`, `ssn`, `ip` and `phone`.

```yaml
mask('Mail ann@example.com or call +31 6 1234 5678')            # Mail [EMAIL] or call [PHONE]
mask(get('q'), 'email')                                         # only email addresses
```

To hide personal data from a model and have it in the answer, use [`guardrails.mask`](/reference/resources/llm#hide-personal-data).

### Parts of a text
`text[0:10]`, `len(text)`, `indexOf(text, 'part')` and `lastIndexOf(text, 'part')` count characters, in every script. A negative number counts from the end. `indexOf(list, value)` gives the place of a value in a list.

```yaml
'Hélène'[0:3]             # Hél
'東京都'[-1:]              # 都
indexOf('東京都', '都')     # 2
```

## Type conversion

### Type(value)
Returns the type as a string: `"string"`, `"int"`, `"float"`, `"bool"`, `"array"`, `"map"`, `"nil"`.

```yaml
# resources/example.yaml
before:
  - set('valueType', type(get('value')))
```

### Casting functions

```yaml
# resources/example.yaml
before:
  - set('age', int(get('ageString')))       # "123" -> 123
  - set('price', float(get('priceString'))) # "3.14" -> 3.14
  - set('idString', string(get('id')))      # 42 -> "42"
```

`string()` writes a value the way <span v-pre>`{{ }}`</span> writes it into a text: a number without an exponent
(`12345678`), a date as `2026-12-25T10:30:00Z`, a list or an object as JSON.

## Date & time

### Info('timestamp')
Returns the current time as an RFC3339 string (e.g. `2024-12-25T14:30:00Z`). Use this for timestamps in responses, logging, and audit fields.

```yaml
# resources/example.yaml
before:
  - set('ts', info('timestamp'))
```

### Now()
Returns the current time. Its fields and methods are those of a Go `time.Time`: `now().Year()`, `now().Weekday()`, `now().Unix()`, `now().AddDate(0, 1, 0)` for one month later.

### FormatDate(date, format?, zone?, language?)
Writes a date for a person to read.

- **date**: `now()`, `date(...)`, or a text or Unix time that `date()` can read.
- **format**: Default `YYYY-MM-DD`. The parts are in the table below. Write other words in `[brackets]`. `long` and `short` are the usual formats of the language.
- **zone**: A time zone such as `Europe/Amsterdam`. Default: the time zone of the workflow.
- **language**: A code such as `'fr'` or `'pt-BR'`, for the names of months and days. Default: English. You can leave out the zone. See [Work in any language](/workflow/languages#dates-numbers-and-order).

```yaml
formatDate(now())                                        # 2026-12-25
formatDate(now(), 'dddd D MMMM YYYY')                    # Friday 25 December 2026
formatDate('2026-12-25T10:30:00Z', 'DD/MM/YYYY HH:mm')   # 25/12/2026 10:30
formatDate(now(), 'HH:mm [in Tokyo]', 'Asia/Tokyo')      # 19:30 in Tokyo
formatDate(now(), 'dddd D MMMM YYYY', 'fr')              # vendredi 25 décembre 2026
formatDate(now(), 'long', 'Asia/Tokyo', 'ja')            # 2026年12月25日
```

| Part | Meaning | Part | Meaning |
|---|---|---|---|
| `YYYY`, `YY` | Year: 2026, 26 | `HH`, `H` | Hour, 0 to 23: 09, 9 |
| `MM`, `M` | Month: 01, 1 | `hh`, `h` | Hour, 1 to 12: 09, 9 |
| `MMMM`, `MMM` | Month: January, Jan | `A`, `a` | AM or PM, am or pm |
| `DD`, `D` | Day: 05, 5 | `mm`, `m` | Minute: 07, 7 |
| `dddd`, `ddd` | Weekday: Monday, Mon | `ss`, `s`, `SSS` | Second, and milliseconds |
| | | `Z`, `ZZ` | Zone: +01:00 (Z for UTC), +0100 |

### Date(value, format?, zone?, language?)
Reads a date, to compare it or to calculate with it.

- **value**: A text such as `2026-12-25`, `2026-12-25 10:30`, `2026-12-25T10:30:00Z`, `25 December 2026` or `Dec 25, 2026`, or a Unix time in seconds or milliseconds.
- **format**: The format of another text, with the parts above: `date('25/12/2026', 'DD/MM/YYYY')`. A layout of Go (`02/01/2006`) works too. With `''`, kdeps reads the text by itself, in the zone that follows: `date('2026-12-25 10:30', '', 'Asia/Tokyo')`.
- **zone**: The time zone of a text that names none. Default: the time zone of the workflow.
- **language**: The language of the month and day names: `date('25 décembre 2026', 'D MMMM YYYY', 'fr')`.

```yaml
date(get('due')) < now()                                  # is it late?
filter(get('orders'), date(.date) >= date('2026-12-01'))  # the orders of December
(date('2026-12-25') - date('2026-12-01')).Hours() / 24    # 24 days
```

### Duration(text)
Reads a length of time: `90m`, `24h`, `7d` (days), `1w` (weeks) or `1d12h`, and words such as `2 hours` or `1 hour 30 minutes`. A day is 24 hours. To write a length of time for a person, use [`formatDuration`](#formatduration-length-style-language).

```yaml
formatDate(now() + duration('7d'))                        # the date one week from now
filter(get('orders'), date(.date) > now() - duration('30d'))
```

### DateAdd(date, amount, unit?)
The date that is `amount` days later, or another unit: `seconds`, `minutes`, `hours`, `days`, `weeks`, `months`, `quarters`, `years`. An amount below zero gives an earlier date. A month keeps the day of the month, or takes the last day of a month that is too short.

```yaml
dateAdd(now(), 3)                        # three days from now
dateAdd('2026-01-31', 1, 'month')        # 2026-02-28
```

### StartOf(date, unit), EndOf(date, unit)
The first moment, and the last second, of the `hour`, `day`, `week`, `month`, `quarter` or `year` of a date. A week starts on Monday.

```yaml
filter(get('orders'), date(.date) >= startOf(now(), 'month'))   # the orders of this month
endOf(now(), 'quarter')                                         # 2026-12-31T23:59:59
```

### Weekday(date), WeekNumber(date), Quarter(date)
The day of the week from 1 (Monday) to 7 (Sunday), the ISO week of the year, and the quarter from 1 to 4.

### AddWorkingDays(date, days, holidays?, weekend?)
The date that many working days later, at the same time of day. The weekend and the holidays are not working days. `holidays` is a [country](/workflow/deadlines#the-holidays-of-a-country) such as `'NL'` or `'DE-BY'`, a date, or a list of these. `weekend` is a list of days for another weekend: `['fri', 'sat']`.

```yaml
addWorkingDays('2026-12-30', 3)                      # 2027-01-04
addWorkingDays('2026-12-30', 3, 'NL')                # 2027-01-05
addWorkingDays('2026-12-30', 3, ['2027-01-01'])      # 2027-01-05
```

### WorkingDays(from, to, holidays?, weekend?)
The working days after the day of `from`, up to and with the day of `to`. Below zero when `to` comes first.

### IsWorkingDay(date, holidays?, weekend?)
True when the date is not in the weekend and not a holiday.

### IsOpen(hours, date?, zone?, holidays?)
True when a place with these opening hours is open at the date, or now. The hours are a text such as `'Mon-Fri 09:00-17:00, Sat 10:00-14:00'`. The zone is the time zone of the place. See [Opening hours](/workflow/deadlines#opening-hours) for what the text can have.

```yaml
isOpen('Mon-Fri 09:00-17:00')
isOpen(get('hours'), now(), 'Europe/Amsterdam', get('holidays'))
```

### NextOpen(hours, date?, zone?, holidays?)
The date itself when the place is open at it, else the next moment that the place opens.

### ClosesAt(hours, date?, zone?, holidays?)
The moment that the place closes, or nothing when it is closed at the date.

### WorkingHours(from, to, hours, zone?, holidays?)
How many hours a place with these opening hours is open between two moments. Below zero when `to` comes first.

```yaml
workingHours('2026-12-30 16:00', '2026-12-31 10:30', 'Mon-Fri 09:00-17:00')   # 2.5
```

### AddWorkingHours(date, amount, hours, zone?, holidays?)
The moment at which a place with these opening hours has been open for that many hours.

```yaml
addWorkingHours('2026-12-31 16:00', 4, 'Mon-Fri 09:00-17:00', '', 'NL')       # 2027-01-04T12:00:00
```

### PublicHolidays(country, year?)
The public holidays of a country or region in a year, as a list of records with `date` and `name`. Without a year, those of this year. See [The holidays of a country](/workflow/deadlines#the-holidays-of-a-country).

### HolidayName(date, country)
The name of the public holiday on a date, or nothing when it is not one.

```yaml
holidayName('2027-04-27', 'NL')                      # King's Day
```

### Dates in words
`date()`, and each function that takes a date, reads `now`, `today`, `tomorrow`, `yesterday`, `friday`, `next friday`, `last friday`, `in 3 days`, `2 weeks ago`, `9:00` and `tomorrow at 5pm`, counted from now. See [Dates in words](/workflow/deadlines#dates-in-words).

### Time zone
`deploy.runtime.timezone` in `workflow.yaml` sets the time zone of the workflow. Without it, the workflow has the time zone of the computer. See [Runtime](/reference/workflow/configuration#runtime).

## Conditional logic

### Ternary operator

```yaml
# resources/example.yaml
before:
  # a line with ": " in it needs quotes
  - "set('status', get('score') >= 70 ? 'pass' : 'fail')"
  - "set('discount', get('isPremium') ? 0.2 : 0.1)"
```

### Null coalescing

The `??` operator returns the right-hand value when the left-hand is nil. For an empty text too, use `default()`.

```yaml
# resources/example.yaml
before:
  - set('name', get('name') ?? 'Anonymous')
  - set('limit', get('limit') ?? 10)
```

## Operator precedence

Expressions evaluate left-to-right with this precedence (highest to lowest):

1. Parentheses: `(a + b) * c`
2. Unary: `!`, `-`
3. Multiplicative: `*`, `/`, `%`
4. Additive: `+`, `-`
5. Comparison: `<`, `<=`, `>`, `>=`
6. Equality: `==`, `!=`
7. Logical AND: `&&`
8. Logical OR: `||`
9. Ternary: `? :`
10. Null coalescing: `??`

## Best practices

- **Use parentheses for clarity** - `(a + b) * c` is clearer than relying on precedence
- **Break complex expressions** into multiple statements for readability
- **Validate first** - check types and null values before operations
- **Keep expressions simple** - complex logic belongs in Python resources

## See also

- [Expressions guide](/workflow/expressions) - where to use expressions, and basic syntax
- [Validation & control flow](/workflow/validation) - skip, check, and error handling
- [Inline resource blocks](/reference/expr-blocks) - `before:` and `after:` expression blocks