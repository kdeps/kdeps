# Expressions

An expression is a small piece of code in a YAML field. It reads data, compares values and makes text. kdeps uses [expr-lang](https://expr-lang.org/) for expressions.

## The three places

| Place | How you write it | Example |
| :--- | :--- | :--- |
| In a text | Inside <span v-pre>`{{ }}`</span> | <span v-pre>`prompt: "Summarize {{ get('text') }}"`</span> |
| As a value or a statement | With no braces | `answer: get('llm').message.content` |
| As a condition | With no braces, true or false | `- get('q') != ''` |

<div v-pre>

```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [prepare]
validations:
  check:
    - get('age') >= 18                   # a condition
before:
  - set('clean', trim(get('name')))      # a statement
apiResponse:
  success: true
  response:
    greeting: "Hello {{ get('clean') }}" # in a text
    adult: get('age') >= 18              # a value
```

</div>

## What you can write

| You want | Write |
| :--- | :--- |
| Compare | `get('age') >= 18`, `get('role') == 'admin'` |
| Join conditions | `get('a') != '' && get('b') != ''`, `get('x') == 1 \|\| get('y') == 1` |
| Use a default for a missing value | `default(get('lang'), 'en')` |
| Select one of two values | `len(get('q')) > 100 ? 'long' : 'short'` |
| Change a text | `trim(get('q'))`, `lower(get('q'))`, `upper(get('q'))` |
| Look in a text | `get('email') contains '@'`, `get('path') startsWith '/api'` |
| Count | `len(get('items'))` |
| Read a field of an output | `get('llm').message.content` |

Put an expression that has a `:` in quotes, as YAML needs: `kind: "len(get('q')) > 100 ? 'long' : 'short'"`.

## Common mistakes

| Mistake | Correction |
| :--- | :--- |
| `q != ''` | Read the value with `get()`: `get('q') != ''`. |
| <span v-pre>`- "{{ set('a', 1) }}"`</span> in `before:` | Write the statement with no braces: `- set('a', 1)`. |
| A text with no braces: `prompt: get('q')` | A `prompt:` is a text: <span v-pre>`prompt: "{{ get('q') }}"`</span>. |

`kdeps validate` finds an expression that cannot run. It names the file and the line.

## Read next

- [Data access](/workflow/data-access) - `get()`, `set()` and where the data comes from
- [Expression helpers](/workflow/expression-helpers) - `default()`, `Json()`, `Safe()` and more
- [Expression functions](/reference/expression-functions) - every function
- [Expressions reference](/reference/workflow/expressions) - every place and the standard library
