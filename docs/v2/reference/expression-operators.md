# Expression operators

All comparison and logical operators available in `validations.check`, `validations.skip`, and any boolean expression context.

## Comparison operators

| Operator | Description | Example |
|---|---|---|
| `==` | Equal to | `get('status') == 'active'` |
| `!=` | Not equal to | `get('role') != 'admin'` |
| `>` | Greater than | `get('age') > 18` |
| `>=` | Greater than or equal | `get('score') >= 70` |
| `<` | Less than | `get('price') < 100` |
| `<=` | Less than or equal | `get('count') <= 10` |

### Text that holds a number

A URL and a form hold only text, so with `?age=20`, `get('age')` is `"20"`. These rules make it
work as a number:

| Expression | Result |
|---|---|
| `get('age') >= 18`, and `<`, `<=`, `>` | compares as numbers when one side is a number |
| `get('price') * get('qty')`, and `/`, `-`, `%` | reads each side as a number |
| `get('age') == 20`, `get('active') == true` | true when the text holds the number, `true` or `false` that you wrote |
| `get('a') < get('b')`, both text | alphabetical order: `"10"` is less than `"9"`. Use `int()` or `float()` |
| `'Total: ' + get('a')` | joins the number to the text, because one side is written as text |
| `get('a') + 1` | an error, because `+` also joins text. Write `int(get('a')) + 1` |

## String operators

| Operator | Description | Example |
|---|---|---|
| `contains` | String contains substring | `get('text') contains 'urgent'` |
| `startsWith` | String starts with prefix | `get('url') startsWith 'https://'` |
| `endsWith` | String ends with suffix | `get('file') endsWith '.pdf'` |
| `matches` | Regex match: true or false. For the text that matched, see [`match()`](/workflow/extract-text) | `get('email') matches '^[^@]+@[^@]+$'` |

## Array operators

| Operator | Description | Example |
|---|---|---|
| `in` | Value is in array | `get('role') in ['admin', 'mod']` |
| `not in` | Value is not in array | `get('role') not in ['banned']` |
| `contains` | Array contains value | `get('tags') contains 'featured'` |
| `len` | Array or string length | `len(get('items')) > 0` |
| `+` | Join two lists. One side is written as a list; a missing value counts as an empty list | `get('cart', 'session') + [get('item')]` |

## Logical operators

| Operator | Description | Example |
|---|---|---|
| `&&` / `and` | Logical AND | `get('age') >= 18 && get('verified')` |
| `\|\|` / `or` | Logical OR | `get('role') == 'admin' \|\| get('role') == 'mod'` |
| `!` / `not` | Logical NOT | `!get('isBanned')` |

A side can be any value. No value, an empty text, `0` and `false` count as false:

- With a comparison on one side, the result is `true` or `false`: `get('amount') > 1000 || get('isNewUser')`.
- With no comparison, the result is one of the sides, as in Python and JavaScript. `get('lang') || 'en'` is the language, or `'en'` when there is none. `get('user') && get('user').city` is the city, or nothing when there is no user.
- `0` and `false` give the other side too. To keep them, write [`??`](#membership-null) or [`default()`](/reference/expression-functions#default-value-fallback).

## Membership & null

| Operator | Description | Example |
|---|---|---|
| `??` | Null coalescing (return right if left is nil). For an empty text too, use [`default()`](/reference/expression-functions#default-value-fallback) | `get('name') ?? 'Anonymous'` |
| `? :` | Ternary conditional. The condition can be any value: no value, an empty text, `0` and `false` give the second part | `get('score') >= 70 ? 'pass' : 'fail'`, `get('name') ? 'Hi ' + get('name') : 'Hi'` |
| `nil` / `null` | Check for a missing value | `get('optional') != nil` |

## Operator precedence

Highest to lowest:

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

## Usage contexts

### In validations.check (all must pass)

```yaml
# resources/example.yaml
validations:
  check:
    - get('email') != nil
    - get('email') contains '@'
    - len(get('password')) >= 8
  error:
    code: 400
    message: Invalid email or password too short
```

### In validations.skip (any triggers skip)

```yaml
# resources/example.yaml
validations:
  skip:
    - get('q') == ''
    - get('q') == nil
```

### In before:/after: blocks

```yaml
# resources/example.yaml
before:
  - set('isAdmin', get('role') in ['admin', 'superadmin'])
  - set('needsReview', get('amount') > 1000 || get('isNewUser'))
  - set('displayName', get('name') ?? 'Guest')
```

### In template interpolation

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: |
      User is {{ get('age') >= 18 ? 'adult' : 'minor' }}.
      Role: {{ get('role') ?? 'user' }}.
```

</div>

## See also

- [Expression functions reference](/reference/expression-functions) - all functions (get, set, file, info, and more)
- [Expressions guide](/workflow/expressions) - where to use expressions, and basic syntax
- [Expression blocks](/reference/expr-blocks) - `before:` and `after:` usage
- [Validation & control flow](/workflow/validation) - skip vs check logic
