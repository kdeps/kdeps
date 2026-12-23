# Session configuration

A session keeps values across requests from the same caller: `set('key', val, 'session')`.

```yaml
# workflow.yaml
session:
  type: sqlite    # or memory
  ttl: 30m
```

`renewSession()` at a login gives the caller a new session ID, and `clearSession()` at a logout deletes the values.

## Read next

- [Session configuration reference](/reference/workflow/sessions) - every key, option and detail
- [Workflow configuration](/workflow/configuration) - Full settings reference
- [Data access](/workflow/data-access) - get() and set() usage
