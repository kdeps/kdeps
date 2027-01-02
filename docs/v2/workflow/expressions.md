# Expressions

An expression is a small piece of code in a YAML field. It reads data, compares values and makes text. kdeps uses [expr-lang](https://expr-lang.org/) for expressions.

## Where you write one

| Place | How you write it | Example |
| :--- | :--- | :--- |
| In a text | Inside <span v-pre>`{{ }}`</span> | <span v-pre>`prompt: "Summarize {{ get('text') }}"`</span> |
| As a value | With no braces, or inside braces | `answer: get('llm').message.content` |
| As a statement in `before:` or `after:` | With no braces | `- set('clean', trim(get('q')))` |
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
| Calculate | `min(a, b)`, `max(a, b)`, `abs(n)`, `ceil(n)`, `floor(n)` |
| Work with a list | `filter()`, `map()`, `first()`, `last()`, `join()`, `split()` |
| Give a value to one function after another | `get('title') \| squish \| slug`, the same as `slug(squish(get('title')))`. A function with more values gets them in brackets: `get('q') \| truncate(80)` |
| Change a type | `int()`, `float()`, `string()` |
| Read a field of an output | `get('llm').message.content` |

Put an expression that has a `:` in quotes, as YAML needs: `kind: "len(get('q')) > 100 ? 'long' : 'short'"`.

## Try an expression

`kdeps eval` prints the result of an expression. It needs no project:

```bash
kdeps eval "len('hello') > 3 ? 'long' : 'short'"       # long
kdeps eval --set q='  Hello World ' "q | squish | slug"  # hello-world
```

`--set` gives a value a name, as `set()` does in a step. See [`kdeps eval`](/reference/cli-dev#kdeps-eval).

A stored value can have the name of a function: after `set('totals', ...)`, `sum(totals)` reads the value and `totals(rows, 'city')` calls the function.

`kdeps explain functions` lists the functions, and `kdeps explain functions WORD` finds one by what it does: `kdeps explain functions distinct` gives `uniq(list)` and `unique(list)`. See the [function list](/reference/function-list). (`explain functions` is new after 3.50.0. In 3.50.0 and older, the command is `functions`.)

## A value with no braces

In a value field, such as a field of `apiResponse`, kdeps must decide if a text is an expression or plain text. It reads the text as an expression when it has `get(`, `set(`, `info(`, `env(`, `len(` or `file(`, an operator such as `==` or `&&`, or a field access such as `input.name`. It keeps other text as it is.

<div v-pre>

```yaml
response:
  a: get('q')                      # an expression: the value of q
  b: input('q')                    # plain text: the reply has "input('q')"
  c: "{{ input('q') }}"            # an expression: braces always work
  d: "{{ secret('shop_key') }}"    # an expression
  n: "{{ len(get('q')) }}"         # a number stays a number
```

</div>

A `prompt:` and each value below `with:` are text. Only the part in braces is an expression there, so `get('q')` with no braces also stays as it is.

If you are not sure, use braces. `before:`, `after:`, `check:` and `skip:` are always expressions and need no braces.

`kdeps validate` gives a warning when a value is one function call with no braces and kdeps keeps it as text. The warning names the file, the line and the correction:

<div v-pre>

```text
warning: resources/response.yaml:8:8: the value "input('q')" has no {{ }}, so the caller gets this text. To send its result, write "{{ input('q') }}"
```

</div>

The check reads `apiResponse` values, `prompt:`, `with:` values, `onError.fallback` and `items`. It does not read the code of a `python` script or an `exec` command.

## Common mistakes

| Mistake | Correction |
| :--- | :--- |
| `q != ''` for a field of the request | Read the value with `get()`: `get('q') != ''`. A name alone is for a value that a step stores with `set('q', ...)`. |
| <span v-pre>`- "{{ set('a', 1) }}"`</span> in `before:` | Write the statement with no braces: `- set('a', 1)`. |
| A text with no braces: `prompt: get('q')` | A `prompt:` is a text: <span v-pre>`prompt: "{{ get('q') }}"`</span>. |

`kdeps validate` finds an expression that cannot run, and a function call that has no braces. It names the file and the line.

## Read next

- [Data access](/workflow/data-access) - `get()`, `set()` and where the data comes from
- [Expression helpers](/workflow/expression-helpers) - `default()`, `Json()`, `Safe()` and more
- [Expression functions](/reference/expression-functions) - every function
- [Expression operators](/reference/expression-operators) - the comparison and logic operators
- [Expression blocks](/reference/expr-blocks) - `before:` and `after:` statements
