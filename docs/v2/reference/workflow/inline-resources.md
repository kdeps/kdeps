# Inline resources reference

This page lists every field and option. The [overview](/workflow/inline-resources) shows what it does and a first example.


Inline resources are full resource actions (chat, component, file) placed directly inside a resource's `before:` or `after:` block. They run as part of that resource instead of requiring separate files.

They are a workflow feature.

## Basic syntax

```yaml
# resources/example.yaml
actionId: example
name: Example Resource
# Inline resources to run BEFORE the main resource
before:
  - component:                     # HTTP steps go through the http_request component
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/config"
  - component:                     # shell steps go through the exec component
      name: exec
      with:
        command: "echo 'Preparing environment...'"

# Main resource (chat, component, or file)
chat:
  context:
    role: user
    prompt: "Process this data"

# Inline resources to run AFTER the main resource
after:
  - component:
      name: sql
      with:
        connectionName: main  # DSN defined in ~/.kdeps/config.yaml sql_connections.main.connection
        query: "INSERT INTO logs VALUES (?)"
  - component:
      name: python
      with:
        script: "print('Post-processing complete')"
```

## Supported resource types

Each inline resource can be any supported execution block, including `chat`, `agent`, `component`, or `apiResponse`. Every execution type works as either the resource primary block or as an inline step in `before:`/`after:`.

`exec:`, `python:`, `embedding:`, `httpClient:`, `loader:` and `vectorStore:` are not available inline. Call the component instead, as anywhere else in a workflow:

| Step | Component |
|---|---|
| shell | `exec` (`component: {name: exec, with: {command: ...}}`) |
| script | `python` |
| embedding | `embedding` |
| HTTP | `http_request` |
| document loading | `load_document` |
| vector store | `vector_store` |

If `apiResponse` is the only primary block and the resource has `before:` or `after:` steps, kdeps evaluates the response one time. It does this after all `before:` steps. As a result, API clients get one response object.

## Execution order

```d2
direction: down

A: "expressions in before:\nset() / get() statements"
B: "inline resources in before:\ncomponent, chat, etc."
C: "main action\nchat, sql, component..."
D: "inline resources in after:\ncomponent, file, etc."
E: "expressions in after:\nset() / get() statements"

A -> B -> C -> D -> E
```

## Read the result

`get('_output')` is the result of the action that ran just before, in the same step:

| Where | What it returns |
|---|---|
| the main action, or a later `before:` line | the result of the last `before:` action |
| the first `after:` line | the result of the main action |
| a later `after:` line | the result of the `after:` action before it, if there is one |

To keep the results of more than one action, store each one: `set('user', get('_output'))`.

## Common use cases

### 1. Data enrichment

Get more data before the main step:

```yaml
# resources/example.yaml
before:
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/user/{{get('user_id')}}"
        timeout: 5s

chat:
  context:
    prompt: "Analyze user: {{get('_output')}}"
```

### 2. Logging and auditing

Record operations in a database:

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{get('prompt')}}"

after:
  - component:
      name: sql
      with:
        connectionName: logs_db  # DSN defined in ~/.kdeps/config.yaml sql_connections.logs_db.connection
        query: "INSERT INTO audit_log (action, timestamp) VALUES (?, NOW())"
        params: ["chat_completion"]
```

### 3. Notifications

Send alerts after completion:

```yaml
# resources/example.yaml
component:
  name: python
  with:
    script: "process_data.py"

after:
  - component:
      name: http_request
      with:
        method: POST
        url: "https://api.example.com/notify"
        data:
          status: "completed"
          timestamp: "{{now()}}"
```

### 4. Environment setup

Prepare files or environment before execution:

```yaml
# resources/example.yaml
before:
  - component:                     # the exec component runs each shell step
      name: exec
      with:
        command: "mkdir -p /tmp/workspace"
  - component:
      name: exec
      with:
        command: "cp config.json /tmp/workspace/"

component:
  name: python
  with:
    script: "process_with_config.py"

after:
  - component:
      name: exec
      with:
        command: "rm -rf /tmp/workspace"
```

### 5. Caching

Store results for future use:

```yaml
# resources/example.yaml
chat:
  context:
    prompt: "{{get('query')}}"

after:
  - component:
      name: sql
      with:
        connectionName: cache_db  # DSN defined in ~/.kdeps/config.yaml sql_connections.cache_db.connection
        query: "INSERT INTO response_cache (query_hash, response) VALUES (?, ?) ON CONFLICT (query_hash) DO UPDATE SET response = excluded.response"
        params: ["{{get('query_hash')}}", "{{get('_output')}}"]
```

## Multiple inline resources

You can have multiple inline resources of the same or different types:

```yaml
# resources/example.yaml
before:
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/config"
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/user"
  - component:
      name: exec
      with:
        command: "echo 'Starting...'"

chat:
  context:
    prompt: "{{get('prompt')}}"

after:
  - component:
      name: sql
      with:
        connectionName: main  # DSN defined in ~/.kdeps/config.yaml sql_connections.main.connection
        query: "INSERT INTO results VALUES (?)"
  - component:
      name: python
      with:
        script: "send_metrics.py"
  - component:
      name: http_request
      with:
        method: POST
        url: "https://api.example.com/complete"
```

## Resources without main type

You can have a resource with only inline resources and no main resource type:

```yaml
# resources/example.yaml
before:
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/data"

after:
  - component:
      name: sql
      with:
        connectionName: main  # DSN defined in ~/.kdeps/config.yaml sql_connections.main.connection
        query: "INSERT INTO cache VALUES (?)"
```

This is useful for orchestration tasks where you need to coordinate multiple operations.

## Error handling

If an inline resource fails:
- Execution stops immediately
- The error goes up to the resource level
- The inline resources after it do not run
- The main resource is not executed (if the failure occurred in `before`)

You can use the resource's `onError` configuration to handle errors:

```yaml
# resources/example.yaml
before:
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/config"

chat:
  context:
    prompt: "{{get('prompt')}}"

flow:
  onError:
    action: continue
    fallback:
      error: true
      message: "Processing failed"
```

## Accessing context

Inline resources have access to the full execution context:

```yaml
# resources/example.yaml
before:
  - set('user_id', get('input.user_id'))

before:
  # Access variables set in before
  - component:
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/user/{{get('user_id')}}"

chat:
  context:
    # Access results from previous steps
    prompt: "User data: {{get('_output')}}"
```

## Configuration options

Each inline resource supports the same configuration options as the standalone resource:

### HTTP request (component)
```yaml
# resources/example.yaml
- component:
    name: http_request
    with:
      method: POST
      url: "https://api.example.com"
      headers:
        Authorization: "Bearer {{get('token')}}"
      data:
        key: "value"
      timeout: 10s
      retry:
        maxAttempts: 3
        backoff: 1s
```

### SQL
```yaml
# resources/example.yaml
- component:
    name: sql
    with:
      connectionName: main  # DSN defined in ~/.kdeps/config.yaml sql_connections.main.connection
      query: "SELECT * FROM users WHERE id = ?"
      params:
        - "{{get('user_id')}}"
      timeout: 5s
```

### Python (component)
```yaml
# resources/example.yaml
- component:
    name: python
    with:
      script: |
        import json
        result = process_data()
        print(json.dumps(result))
      timeout: 30s
      venvName: "myenv"
```

### Exec (component)
```yaml
# resources/example.yaml
- component:
    name: exec
    with:
      command: "process_file.sh"
      args:
        - "{{get('filename')}}"
      timeout: 60s
```

### Chat (LLM)
```yaml
# resources/example.yaml
- chat:
    role: user
    prompt: "{{get('prompt')}}"
    timeout: 30s
```

## Best practices

1. **Keep inline resources focused**: Give each one a single, clear task
2. **Use descriptive configurations**: Make it clear what each inline resource does
3. **Handle errors appropriately**: Consider using `onError` for critical workflows
4. **Set appropriate timeouts**: Prevent hanging on slow operations
5. **Order matters**: Inline resources execute sequentially in the order defined
6. **Use expressions**: Access context data with <span v-pre>`{{get('variable')}}`</span>
7. **Consider alternatives**: For complex workflows, separate resources can be clearer

## Comparison with separate resources

### Traditional approach (separate resources)
```yaml
# 5 separate resource files
- fetch-config.yaml
- prepare-env.yaml
- main-processing.yaml
- store-results.yaml
- send-notification.yaml
```

### With inline resources
```yaml
# Single resource file
before:
  - component: { name: http_request, with: { ... } }  # Fetch config
  - component: { name: exec, with: { ... } }          # Prepare env
chat: { ... }                                         # Main processing
after:
  - component: { name: sql, with: { ... } }           # Store results
  - component: { name: http_request, with: { ... } }  # Send notification
```

**Benefits:**
- Fewer files to manage
- Related operations grouped together
- Clearer execution flow
- Reduced boilerplate
- Easier to understand and maintain

## Advanced patterns

### Conditional inline resources

Use expressions with inline resources:

```yaml
# resources/example.yaml
before:
  - set('should_notify', get('input.notify') == true)

chat:
  context:
    prompt: "{{get('prompt')}}"

after:
  - set('notification_sent', get('should_notify') == true)
```

### Combining with items

Inline resources work with the `items` feature:

```yaml
flow:
  # resources/example.yaml
  items:
    - item1
    - item2

before:
  - component:
      name: http_request
      with:
        url: "https://api.example.com/prepare/{{item.current()}}"

chat:
  context:
    prompt: "Process {{item.current()}}"

after:
  - component:
      name: sql
      with:
        query: "INSERT INTO results VALUES (?)"
        params: ["{{item.current()}}"]
```

## See also

- [Expression blocks](/reference/expr-blocks) - Using `before` and `after`
- [Error handling](/workflow/error-handling) - Handling errors in resources
- [Items](/workflow/items) - Iterating over collections
- [Examples](https://github.com/kdeps/kdeps/tree/main/examples/inline-resources) - Complete example with inline resources
