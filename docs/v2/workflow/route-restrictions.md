# Route and method restrictions

`methods:` and `routes:` under `validations:` set which requests run a step. For a request that does not match, kdeps skips the step: it does not run, and it gives no error.

```yaml
# resources/create-user.yaml
validations:
  methods: [POST]              # only POST requests
  routes: [/api/v1/users]      # only this address
```

| Route | Matches |
| :--- | :--- |
| `/api/v1/users` | that address only |
| `/api/v1/users/*` | that address and each address below it |
| `/api/v1/users/:id` | one part after `users`; `get('id')` gives its value |

The server accepts only the addresses in `deploy.apiServer.routes` of `workflow.yaml`, so the address must match a route there too.

## Read next

- [Route and method restrictions reference](/reference/workflow/route-restrictions) - every key, option and detail
- [Validation and control flow](/workflow/validation) - Full `validations:` block reference
- [Workflow configuration](/workflow/configuration) - Route configuration
