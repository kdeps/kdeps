# Expressions reference

This page lists every field and option. The [overview](/workflow/expressions) shows what it does and a first example.


Expressions pass data between resources, validate inputs, and run conditional logic, using [expr-lang](https://expr-lang.org/). They run across workflow resources.

## Where expressions are used

**String interpolation** - embed an expression inside any string field using <span v-pre>`{{ }}`</span>:

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "Hello {{ get('name') }}, today is {{ info('timestamp') }}"
```

</div>

**before:/after: blocks** - a list of statements executed sequentially. Each statement is a bare expression, not wrapped in <span v-pre>`{{ }}`</span>:

```yaml
# resources/example.yaml
before:
  - set('normalized', lower(trim(get('q'))))   # stores a value
  - set('is_admin', get('role') == 'admin')    # boolean
  - set('total', get('price') * get('quantity'))
```

**validations.skip / validations.check / onError.when** - a list of boolean expressions. For `skip` and `when`, one true line is enough. For `check`, every line must be true:

```yaml
# resources/example.yaml
validations:
  skip:
    - get('q') == ''           # bare expression, evaluated as bool
  check:
    - len(get('password')) >= 8
```

`kdeps validate` reports an expression that can't run: one that does not parse, that calls an unknown
function, or that reads a bare name, such as `q != ''` in place of `get('q') != ''`. It also warns
about a `before:` or `after:` line that has no effect.

## Standard library

Expressions have access to the full [expr-lang standard library](https://expr-lang.org/docs/language-definition):

- **String**: `trim()`, `lower()`, `upper()`, `split()`, `replace()`, `join()`
- **Math**: `min()`, `max()`, `abs()`, `ceil()`, `floor()`
- **List**: `len()`, `filter()`, `map()`, `first()`, `last()`
- **String matching** (infix operators): `contains`, `startsWith`, `endsWith`, `matches`
- **Type casting**: `int()`, `float()`, `string()`

kdeps adds workflow-specific helpers on top. See the [Expression Functions Reference](/reference/expression-functions) for the full list.

## See also

- [Expression functions reference](/reference/expression-functions) - All kdeps-specific functions
- [Expression operators](/reference/expression-operators) - Comparison and logic operators
- [Expression blocks](/reference/expr-blocks) - `before:` / `after:` statement blocks
