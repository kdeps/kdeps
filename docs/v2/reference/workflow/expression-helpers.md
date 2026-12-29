# Expression helper functions reference

This page lists every field and option. The [overview](/workflow/expression-helpers) shows what it does and a first example.


Expression helpers add safe nested-property access, null coalescing, JSON serialization, URL encoding and conditionals beyond `get()` and `set()`. They are available wherever an expression runs.

## Overview

| Function | Purpose |
|----------|---------|
| `json(data, indent?)` | Convert data to JSON string |
| `toJSON(data)` | Alias for `json()` |
| `safe(obj, path)` | Safely access nested properties |
| `toHTML(markdown)`, `toMarkdown(html)`, `fromMarkdown(text)` | Change Markdown into HTML and back, and read the parts of a Markdown text: see [Markdown and web pages](/workflow/markdown-html) |
| `chart({type, labels, series})`, `chart({type, rows, x, y})` | Draw a bar, line, area, pie or scatter chart from numbers, as SVG text: see [Charts and graphs](/workflow/charts) |
| `debug(obj)` | Format data for debugging |
| `default(value, fallback)` | Null coalescing |
| `urlencode(str)` | URL-encode a string |
| `ternary(cond, trueVal, falseVal)` | Conditional expression |
| `input(key)` | Access request input |
| `output(resourceId)` | Access resource output |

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
  # Result: '{"name":"Alice","age":30}'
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
  #   "model": "llama3.2:1b",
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
      get('API_KEY', 'env'),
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
      "model": default(get('model'), 'llama3.2:1b')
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
```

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

Alternative way to access resource outputs. Equivalent to `get(resourceId)`.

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
