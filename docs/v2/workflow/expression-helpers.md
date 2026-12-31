# Expression helper functions

Expression helpers are small functions for the values in a workflow: make JSON text, read a nested field that is possibly not there, give a default, or select one of two values. They work in each place where an expression runs.

## Find a helper

| You want to | Use |
|----------|---------|
| Change a value into JSON text | [`json(data)`](#json) or [`toJSON(data)`](#tojson) |
| Read a nested field that is possibly not there | [`safe(obj, path)`](#safe) |
| Use a fallback when a value is empty | [`default(value, fallback)`](#default) |
| Select one of two values | [`ternary(cond, trueVal, falseVal)`](#ternary) |
| Put a value in a URL | [`urlencode(str)`](#urlencode) |
| Print a value while you find a problem | [`debug(obj)`](#debug) |
| Read a field of the request | [`input(key)`](#input) |
| Read the output of a step | [`get(resourceId)`](/workflow/data-access), or [`output(resourceId)`](#output) |
| Change Markdown into HTML and back | `toHTML(markdown)`, `toMarkdown(html)`, `fromMarkdown(text)`: see [Markdown and web pages](/workflow/markdown-html) |
| Draw a chart from numbers | `chart({...})`: see [Charts and graphs](/workflow/charts) |
| Make a QR code or a barcode | `qr(text)`, `qr({wifi: {...}})`, `barcode(text, {type})`: see [QR codes and barcodes](/workflow/qr-codes) |
| Say what changed between two texts, tables or records | `diff(old, new)`, `changes(old, new, {key})`, `similarity(a, b)`: see [Compare two versions](/workflow/compare) |
| Get an order number, the email addresses or the amounts out of a text | `match(text, pattern)`, `matchAll(text, pattern)`, `regexReplace(text, pattern, with)`, `extract(text, 'email')`: see [Get values out of a text](/workflow/extract-text) |
| Take a web address apart, build one, or make the links of a page whole | `urlParse(address)`, `urlBuild(address, {query})`, `urlJoin(page, link)`, `urlClean(address)`: see [Web addresses](/workflow/web-addresses) |
| Write money, a percentage, a file size or a length of time | `formatMoney(amount, 'EUR')`, `formatPercent(ratio)`, `formatBytes(size)`, `formatDuration(length)`, `timeAgo(date)`, `convert(5, 'mi', 'km')`, `plural(3, 'file')`: see [Money, units and durations](/workflow/amounts) |
| Check or tidy an email address, a phone number, an IBAN or a name | `isEmail(text)`, `parseEmail(text).address`, `parsePhone(text, 'US').number`, `isIban(text)`, `parseCard(text).brand`, `titleCase(name)`: see [Email addresses, phone numbers and names](/workflow/contact-details) |
| Work out a distance, find the nearest places, or read a country, a postal code or an address | `distance(from, to)`, `nearest(place, list, 3)`, `parseCoordinates(text).lat`, `mapLink(place)`, `country(text).code`, `parsePostcode(text, 'GB').postcode`, `checkAddress(record).valid`, `formatAddress(record)`: see [Places, distances and addresses](/workflow/places) |
| Make a slug or a file name, change the style of a name, tidy a pasted text, count words, pad or wrap | `slug(text)`, `fileName(text)`, `snakeCase(text)`, `sentenceCase(text)`, `squish(text)`, `cleanText(text)`, `wordCount(text)`, `truncateWords(text, 20)`, `padLeft(text, 8, '0')`, `wrap(text, 72)`: see [Slugs, file names and tidy text](/workflow/text-forms) |
| Put the values of a record in a text, such as a letter | `fill(file('templates/letter.md'), person)`: see [Letters and emails to a list](/workflow/letters) |
| Say when something is due, count working days, or check opening hours | `dateAdd(date, 1, 'month')`, `addWorkingDays(date, 3, 'NL')`, `addWorkingHours(date, 8, 'Mon-Fri 09:00-17:00')`, `workingDays(from, to)`, `startOf(now(), 'month')`, `weekday(date)`, `isOpen('Mon-Fri 09:00-17:00')`, `nextOpen(hours)`, `date('tomorrow')`: see [Deadlines, working days and opening hours](/workflow/deadlines) |
| Cut a list into batches, get one field of each record, count how many of each, or get statistics | `chunk(list, 10)`, `range(5)`, `pluck(orders, 'total')`, `countBy(orders, 'city')`, `keyBy(orders, 'id')`, `unique(list)`, `compact(list)`, `difference(a, b)`, `stddev(list)`, `percentile(list, 90)`, `stats(list)`: see [Lists of records](/workflow/lists) |
| Put two tables together, find rows that are there twice, add up the rows of each group | `joinTables(orders, customers, {customer_id: 'id'})`, `duplicates(people, 'email')`, `totals(orders, 'city', 'amount')`, `pivot(orders, 'product', 'month', 'amount')`, `rename(rows, {old: 'new'})`: see [Combine and clean tables](/workflow/tables) |
| See how many labels of a model are right | `accuracy(rows, 'label', 'choice')`: see [Sort messages into categories](/workflow/categories) |
| Find what a translated file lacks | `checkTranslation(source, translation)`: see [Translate texts and files](/workflow/translations) |
| Check the length and the words of a text | `checkText(text, {max: '160 characters', avoid: ['best']})`: see [Write texts to your rules](/workflow/write-texts) |
| Read a transcript or a subtitle file, write subtitles | `transcript(file('meeting.vtt'))`, `transcriptText(segments)`, `subtitles(segments, 'srt')`: see [Recordings, transcripts and subtitles](/workflow/recordings) |
| Make a new id, a random code, a hash, a signature or a token | `uuid()`, `randomText(6, 'digits')`, `hash(text)`, `hmac(key, data)`, `jwt(claims, key)`, `jwtVerify(token, key)`: see [Ids, hashes, signatures and tokens](/workflow/ids-and-signatures) |

## Json()

Converts any data structure to a JSON string. Useful for logging, debugging, or preparing data for external APIs.

### Syntax

```yaml
json(data)
```

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `data` | any | Data to convert to JSON |

### Examples

**Basic usage:**
```yaml
# resources/example.yaml
actionId: formatData
before:
  - |
    set('user', {"name": "Alice", "age": 30})
  - set('userJson', json(get('user')))
  # Result: '{"age":30,"name":"Alice"}' (the keys are in alphabetical order)
```

**Preparing API payload:**
<div v-pre>

```yaml
# resources/example.yaml
before:
  - |
    set('payload', json({
      "query": get('q'),
      "timestamp": info('timestamp'),
      "metadata": get('sessionData')
    }))
component:
  name: http_request
  with:
    url: "https://api.example.com/data"
    method: POST
    data: "{{ get('payload') }}"
```

</div>

**Logging complex objects:**
```yaml
# resources/example.yaml
before:
  - |
    set('debugLog', json({
      "request": get('q'),
      "response": get('llmResource'),
      "duration": info('timestamp')
    }))
```

## Safe()

Safely accesses nested properties with no errors. Returns `nil` if any part of the path is missing.

### Syntax

```yaml
safe(object, path)
```

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `object` | object | The object to traverse |
| `path` | string | Dot-separated path to the property. A list takes a number, as `orders[0]` or `orders.0`; `-1` is the last item, and `orders[*].total` gives the total of every item. |

### Examples

**Basic nested access:**
```yaml
# resources/example.yaml
before:
  # If user is {"profile": {"address": {"city": "NYC"}}}
  - set('city', safe(get('user'), 'profile.address.city'))
  # Result: "NYC"

  # If path doesn't exist, returns nil instead of error
  - set('country', safe(get('user'), 'profile.address.country'))
  # Result: nil (no error thrown)
```

**With fallback using default():**
```yaml
# resources/example.yaml
before:
  - set('city', default(safe(get('user'), 'profile.address.city'), 'Unknown'))
```

**Accessing API response data:**
```yaml
# resources/example.yaml
before:
  - set('errorMessage', safe(get('apiResponse'), 'error.details.message'))
  - set('items', safe(get('apiResponse'), 'data.items'))
```

**Handling optional configuration:**
```yaml
# resources/example.yaml
before:
  - set('timeout', default(safe(get('config'), 'http.timeout'), 30))
  - set('retries', default(safe(get('config'), 'http.retries'), 3))
```

## Debug()

Returns a formatted, indented JSON string representation of any data. Useful for development and troubleshooting.

### Syntax

```yaml
debug(data)
```

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `data` | any | Data to format for debugging |

### Examples

**Debug LLM response:**
```yaml
# resources/example.yaml
before:
  - set('debugInfo', debug(get('llmResource')))
  # Result (formatted with indentation):
  # {
  #   "response": "...",
  #   "model": "llama3.2",
  #   "tokens": 150
  # }
```

**Debug request context:**
```yaml
# resources/example.yaml
before:
  - |
    set('requestDebug', debug({
      "query": get('q'),
      "headers": get('Authorization'),
      "session": get('userId', 'session')
    }))
```

**Include in API response to debug:**
<div v-pre>

```yaml
# resources/example.yaml
apiResponse:
  success: true
  response:
    data: get('result')
    _debug: "{{ get('debugInfo') }}"  # Remove in production
```

</div>

## Default()

Null coalescing operator. Returns the fallback value if the primary value is `nil` or an empty string.

### Syntax

```yaml
default(value, fallback)
```

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `value` | any | Primary value to check |
| `fallback` | any | Value to return if primary is nil/empty |

### Examples

**Basic fallback:**
```yaml
# resources/example.yaml
before:
  - set('name', default(get('userName'), 'Guest'))
  - set('limit', default(get('pageSize'), 10))
```

**Chained defaults:**
```yaml
# resources/example.yaml
before:
  # Try multiple sources in order
  - set('apiKey', default(
      env('API_KEY'),
      default(
        get('apiKey', 'session'),
        'default-key'
      )
    ))
```

**With safe() for nested access:**
```yaml
# resources/example.yaml
before:
  - set('email', default(safe(get('user'), 'contact.email'), 'no-email@example.com'))
```

**Configuration defaults:**
```yaml
# resources/example.yaml
before:
  - |
    set('config', {
      "timeout": default(get('timeout'), 30),
      "retries": default(get('retries'), 3),
      "model": default(get('model'), 'llama3.2')
    })
```

## toJSON()

Alias for `json()`. Converts any data structure to a JSON string.

### Syntax

```yaml
toJSON(data)
```

## Urlencode()

URL-encodes a string. Use it to build query parameters or form-encoded values.

### Syntax

```yaml
urlencode(str)
urlencode(str, 'path')
```

`urlencode(str, 'path')` encodes the text for one part of a path. To build a whole address from values, use [`urlBuild`](/workflow/web-addresses#build-an-address), which encodes each value.

### Examples

<div v-pre>

```yaml
# resources/example.yaml
component:
  name: web_scraper
  with:
    url: "https://www.example.com/search?q={{ urlencode(get('query')) }}"
```

</div>

```yaml
# resources/example.yaml
before:
  - set('encoded', urlencode(get('searchTerm')))
  # "hello world" -> "hello+world"
```

## Ternary()

Returns `trueVal` if `cond` is `true`, otherwise returns `falseVal`. Equivalent to a conditional expression.

### Syntax

```yaml
ternary(condition, trueVal, falseVal)
```

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `condition` | bool | Boolean condition to test |
| `trueVal` | any | Value returned when condition is true |
| `falseVal` | any | Value returned when condition is false |

### Examples

<div v-pre>

```yaml
# resources/example.yaml
component:
  name: web_scraper
  with:
    url: "https://example.com/jobs?remote={{ ternary(get('remote_only') == 'true', '2', '') }}"
```

</div>

```yaml
# resources/example.yaml
before:
  - set('label', ternary(get('isAdmin'), 'Admin', 'User'))
```

## Input()

Alternative way to access request input parameters. Equivalent to `get(key)` for request data.

### Syntax

```yaml
input(key)
# or
input.property
```

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `key` | string | The input parameter name |

### Examples

**Function style:**
```yaml
# resources/example.yaml
before:
  - set('query', input('q'))
  - set('limit', input('limit'))
```

**Property access style:**
```yaml
# resources/example.yaml
before:
  - set('items', input.items)
  - set('userId', input.userId)
```

**Equivalent to get():**
```yaml
# resources/example.yaml
before:
  # These are equivalent:
  - set('query1', get('q'))
  - set('query2', input('q'))
```

## Output()

`output(resourceId)` reads the output of a step, the same as `get(resourceId)`. Use `get()` in new workflows: it is the function that the guides teach. `output()` reads only step outputs, so it is useful when a value in memory or in the session has the same name as a step.

### Syntax

```yaml
output(resourceId)
```

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `resourceId` | string | The actionId of the resource |

### Examples

**Basic usage:**
```yaml
# resources/example.yaml
before:
  - set('llmResult', output('llmResource'))
  - set('sqlData', output('databaseQuery'))
```

**Equivalent to get():**
```yaml
# resources/example.yaml
before:
  # These are equivalent:
  - set('result1', get('llmResource'))
  - set('result2', output('llmResource'))
```

## See also

- [Unified API](/workflow/data-access) - Core get() and set() functions
- [Expressions](/workflow/expressions) - Expression syntax and operators
- [Expression functions reference](/reference/expression-functions) - Complete function reference with array, string, and type operations
- [Items iteration](/workflow/items) - Processing multiple items
