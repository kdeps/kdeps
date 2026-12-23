# Inline resource blocks (before / after)

`before:` and `after:` are expression lists that run around the main action of a resource. `before:` prepares data before the action runs. `after:` processes the output after the action completes.

- `before:` runs before the main action (chat, component, or a different action)
- `after:` runs after the main action

Both accept bare scalar expressions. Each item executes in sequence and can call `set()` to store values, perform calculations, or read from memory and session.

## Basic usage

<div v-pre>

```yaml

actionId: preProcessor
name: Pre-Processor
before:
  - set('normalized_input', lower(get('q')))   # runs before the chat; later resources can read it too
  - set('timestamp', info('timestamp'))
  - set('user_id', get('userId', 'session'))   # second argument: read from session storage

chat:
  context:
    prompt: "Process: {{ get('normalized_input') }}"
```

</div>

`after:` can read what the action returned, with `get()` and the `actionId` of the same resource:

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
chat:
  context:
    prompt: "{{ get('q') }}"
after:
  - set('last_answer', get('answer').message.content, 'session')
```

</div>

A resource with only an `apiResponse` returns that response, so its `after:` runs once the response is complete. Set the values that the response shows in `before:`.

## When to use expr blocks

### 1. Data transformation

Transform data before you use it:

```yaml
# resources/example.yaml
before:
  - set('cleaned_data', trim(get('rawData')))
  - set('request_time', info('timestamp'))

component:
  name: http_request
  with:
    url: "https://api.example.com/process"
    data:
      input: get('cleaned_data')
      timestamp: get('request_time')
```

### 2. Memory/Session operations

Store values for later use:

<div v-pre>

```yaml
# resources/example.yaml
before:
  - set('last_query', get('q'), 'memory')
  - set('query_count', (get('query_count', 'session') ?? 0) + 1, 'session')
  - set('user_preferences', get('prefs'), 'session')

chat:
  context:
    prompt: "User asked {{ get('query_count') }} times. Query: {{ get('q') }}"
```

</div>

### 3. Calculations

Perform calculations before execution:

```yaml
# resources/example.yaml
before:
  - set('total', get('price') * get('quantity'))
  - set('discount', get('total') * 0.1)
  - set('final_price', get('total') - get('discount'))

apiResponse:
  response:
    total: get('total')
    discount: get('discount')
    final_price: get('final_price')
```

### 4. Conditional logic

Set values based on conditions:

<div v-pre>

```yaml
# resources/example.yaml
before:
  - set('mode', get('env') == 'production' ? 'strict' : 'debug')
  - set('cache_ttl', get('mode') == 'strict' ? '1h' : '5m')

component:
  name: http_request
  with:
    url: "https://api.example.com/data"
    cache:
      ttl: "{{ get('cache_ttl') }}"
```

</div>

## Execution order

Expressions in each block run top to bottom. The full per-resource order is:

```d2
direction: down

A: Request {shape: oval}
B: "before:\nexpressions run in order\nvalues stored via set()"
C: "Main Action\nchat, component, agent, apiResponse"
D: "after:\nexpressions run in order\noutput accessible via get()"
E: response {shape: oval}

A -> B -> C -> D -> E
```

## Common patterns

### Pattern 1: data normalization

```yaml
# resources/example.yaml
before:
  - set('normalized_email', lower(trim(get('email'))))
  - set('normalized_name', trim(get('name')))

component:
  name: sql
  with:
    query: |
      INSERT INTO users (email, name) 
      VALUES ($1, $2)
    params:
      - "{{ get('normalized_email') }}"
      - "{{ get('normalized_name') }}"
```

### Pattern 2: Counter/State management

<div v-pre>

```yaml
# resources/example.yaml
before:
  - set('request_id', info('ID'))
  - set('request_count', (get('request_count', 'session') ?? 0) + 1, 'session')
  - set('last_request_time', info('timestamp'), 'session')

chat:
  context:
    prompt: "Request #{{ get('request_count') }}: {{ get('q') }}"
```

</div>

### Pattern 3: data aggregation

```yaml
# resources/example.yaml
before:
  - set('items', get('previousResource'))
  - set('total_items', len(get('items')))
  - set('total_value', sum(map(get('items'), .price)))

apiResponse:
  response:
    summary:
      count: get('total_items')
      total: get('total_value')
```

### Pattern 4: error handling preparation

```yaml
# resources/example.yaml
before:
  - set('fallback_value', get('default', 'memory') ?? 'N/A')
  - set('retry_count', get('retry_count', 'memory') ?? 0)

component:
  name: http_request
  with:
    url: "https://api.example.com/data"
    retry:
      maxAttempts: 3
```

## Expression-only resources

You can create resources that only execute expressions (no main action):

```yaml

actionId: setupContext
name: Setup Context
before:
  - set('session_id', info('ID'))
  - set('start_time', info('timestamp'))
  - set('environment', get('ENV', 'env') ?? 'development')   # ?? gives a fallback when ENV is unset
  - set('user_context', get('user', 'session') ?? {})
```

This resource returns `{"status": "expressions_executed"}`. Other resources can use it as a dependency.

## Accessing expr results

`get()` can read values from `expr` blocks immediately:

<div v-pre>

```yaml
# resources/example.yaml
before:
  - set('processed_data', lower(trim(get('raw_data'))))

# Use the processed data
chat:
  context:
    prompt: "Analyze: {{ get('processed_data') }}"
```

</div>

## Best practices

### 1. Keep expressions simple

```yaml
# Good: Simple, clear expressions
before:
  - set('normalized', trim(get('input')))
  - set('count', len(get('items')))

# Avoid: Complex logic (use Python resource instead)
# before:
#   - set('result', get('a') * get('b') / get('c') + get('d') - ...)
```

### 2. Use for side effects

```yaml
# Good: Storing state
before:
  - set('last_action', get('action'), 'memory')
  - set('timestamp', info('timestamp'), 'session')

# Avoid: Complex data processing (use Python)
```

### 3. Order matters

Expressions execute in sequence:

```yaml
# Correct order
before:
  - set('step1', trim(get('input')))
  - set('step2', lower(get('step1')))
  - set('final', replace(get('step2'), ' ', '_'))

# Wrong: step2 depends on step1, must come after
```

## Limitations

- **No return values**: Expressions do not return values (use `set()` to store results)
- **Sequential execution**: Expressions run one after another
- **Error handling**: If an expression fails, the resource fails
- **Complex logic**: For complex operations, use Python resources

## Examples

### Example 1: request logging

<div v-pre>

```yaml

actionId: loggedRequest
name: Logged Request
before:
  - set('request_id', info('ID'))
  - set('request_time', info('timestamp'))
  - set('request_log', {
      'id': get('request_id'),
      'time': get('request_time'),
      'query': get('q')
    }, 'memory')                                 # third argument: memory (this request only)

chat:
  context:
    prompt: "{{ get('q') }}"
```

</div>

### Example 2: data validation and transformation

<div v-pre>

```yaml

actionId: validatedInput
name: Validated Input
validations:
  check:                              # checks run before before:, on the request as it came
    - get('email') contains '@'
    - get('age') >= 18
  error:
    code: 400
    message: Invalid email or age
before:
  - set('email', lower(trim(get('email'))))
  - set('age', int(get('age')))

chat:
  context:
    prompt: "Process user: {{ get('email') }}, age {{ get('age') }}"
```

</div>

### Example 3: session management

<div v-pre>

```yaml

actionId: sessionHandler
name: Session Handler
before:
  - set('session_id', get('session_id', 'session') ?? info('sessionId'), 'session')
  - set('visit_count', (get('visit_count', 'session') ?? 0) + 1, 'session')   # persists across requests in the session
  - set('last_visit', info('timestamp'), 'session')

apiResponse:
  response:
    session_id: get('session_id')
    visit_count: get('visit_count')
    last_visit: get('last_visit')
```

</div>

## See also

- [Expressions](/workflow/expressions) - Expression syntax and operators
- [Unified API](/workflow/data-access) - Using `get()` and `set()`
- [Resources overview](/workflow/resources) - Resource structure
- [Validation and control flow](/workflow/validation) - Preflight checks
