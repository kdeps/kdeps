# Route and method restrictions reference

This page lists every field and option. The [overview](/workflow/route-restrictions) shows what it does and a first example.


`validations:` gates which HTTP methods and routes trigger a resource. A request that does not match skips the resource silently.

## HTTP method restrictions

Limit a resource to specific HTTP methods using `methods:` inside the `validations:` block:

```yaml
# resources/create-user.yaml
actionId: createUser
validations:
  methods: [POST]

component:
  name: sql
  with:
    connectionName: primary
    queries:
      - query: "INSERT INTO users (name, email) VALUES (?, ?)"
        params:
          - "{{ get('name') }}"
          - "{{ get('email') }}"
```

When you set `methods:` in `validations:`:
- The resource runs only for matching HTTP methods
- Mismatched methods skip the resource silently
- You can give more than one method

### Common patterns

**CRUD Operations:**

```yaml
# Create - POST only
actionId: createItem
validations:
  methods: [POST]
component:
  name: sql
  with:
    connectionName: main
    queries:
      - query: "INSERT INTO items (name) VALUES (?)"
        params: ["{{ get('name') }}"]

---
# Read - GET only
actionId: getItem
validations:
  methods: [GET]
component:
  name: sql
  with:
    connectionName: main
    queries:
      - query: "SELECT * FROM items WHERE id = ?"
        params: ["{{ get('id') }}"]

---
# Update - PUT/PATCH
actionId: updateItem
validations:
  methods: [PUT, PATCH]
component:
  name: sql
  with:
    connectionName: main
    queries:
      - query: "UPDATE items SET name = ? WHERE id = ?"
        params:
          - "{{ get('name') }}"
          - "{{ get('id') }}"

---
# Delete - DELETE only
actionId: deleteItem
validations:
  methods: [DELETE]
component:
  name: sql
  with:
    connectionName: main
    queries:
      - query: "DELETE FROM items WHERE id = ?"
        params: ["{{ get('id') }}"]
```

## Route restrictions

Limit a resource to specific URL routes using `routes:` inside the `validations:` block:

```yaml
# resources/admin-dashboard.yaml
actionId: adminDashboard
validations:
  routes:
    - /admin
    - /admin/*

component:
  name: sql
  with:
    connectionName: main
    queries:
      - query: "SELECT * FROM admin_stats"
```

### Route patterns

| Pattern | Matches | Does Not Match |
|---------|---------|----------------|
| `/users` | `/users` | `/users/123` |
| `/users/*` | `/users/123`, `/users/abc` | `/users` |
| `/api/*` | `/api/v1`, `/api/users/123` | `/api` |
| `/api/v1/*` | `/api/v1/users` | `/api/v2/users` |

### Examples

**Version-specific API:**

<div v-pre>

```yaml
# V1 API handler
actionId: apiV1Handler
validations:
  routes: [/api/v1/*]
chat:
  context:
    prompt: "V1 API: {{ get('q') }}"

---
# V2 API handler (different model)
actionId: apiV2Handler
validations:
  routes: [/api/v2/*]
chat:
  context:
    prompt: "V2 API with enhanced model: {{ get('q') }}"
```

</div>

**Admin vs Public routes:**

```yaml
# Public content
actionId: publicContent
validations:
  routes:
    - /public/*
    - /
component:
  name: sql
  with:
    connectionName: main
    queries:
      - query: "SELECT * FROM content WHERE is_public = true"

---
# Admin content (requires auth)
actionId: adminContent
validations:
  routes: [/admin/*]
  check:
    - get('Authorization') != ''
  error:
    code: 401
    message: "Authentication required"
component:
  name: sql
  with:
    connectionName: main
    queries:
      - query: "SELECT * FROM content"
```

## Combining restrictions

Combine method and route restrictions for precise control:

```yaml
# resources/user-create.yaml
actionId: userCreate
validations:
  methods: [POST]
  routes: [/api/users]

component:
  name: sql
  with:
    connectionName: main
    queries:
      - query: "INSERT INTO users (name, email) VALUES (?, ?)"
        params:
          - "{{ get('name') }}"
          - "{{ get('email') }}"

---
actionId: userGet
validations:
  methods: [GET]
  routes: [/api/users/*]

component:
  name: sql
  with:
    connectionName: main
    queries:
      - query: "SELECT * FROM users WHERE id = ?"
        params: ["{{ get('id') }}"]
```

## Path parameters

A part of a route path that starts with a colon is a parameter. It matches any one part of the address, and `get()` returns the value:

```yaml
# workflow.yaml
deploy:
  apiServer:
    routes:
      - path: /api/users/:id
        methods: [GET]
      - path: /api/users/:id/posts/:post
        methods: [GET]
```

```yaml
# resources/get-user.yaml
actionId: getUser
validations:
  routes: [/api/users/:id]
  rules:
    - field: id
      type: integer
apiResponse:
  response:
    user: "{{ get('id') }}"
```

`GET /api/users/7` gives `get('id')` the value `7`. `?id=8` in the address does not change it.

- `validations.rules`, `required` and `params` treat a path parameter as a query parameter.
- When two routes match, the more exact one answers: `/api/users/new` before `/api/users/:id`, and `/api/users/:id` before `/api/users/*`. That route also decides if `public: true` applies.
- Write `:id`, not `{id}`. `kdeps validate` finds the difference.

## RESTful API example

Complete RESTful API using restrictions:

**workflow.yaml:**
```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
name: rest-api
version: "1.0.0"
targetActionId: responseHandler
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /api/users
        methods: [GET, POST]
      - path: /api/users/:id
        methods: [GET, PUT, DELETE]
```

**resources/list-users.yaml:**
```yaml
# resources/list-users.yaml
actionId: listUsers
validations:
  methods: [GET]
  routes: [/api/users]
component:
  name: sql
  with:
    connectionName: db
    queries:
      - query: "SELECT * FROM users LIMIT 100"
```

**resources/create-user.yaml:**
```yaml
# resources/create-user.yaml
actionId: createUser
validations:
  methods: [POST]
  routes: [/api/users]
  required: [name, email]
component:
  name: sql
  with:
    connectionName: db
    queries:
      - query: "INSERT INTO users (name, email) VALUES (?, ?)"
        params:
          - "{{ get('name') }}"
          - "{{ get('email') }}"
```

**resources/get-user.yaml:**
```yaml
# resources/get-user.yaml
actionId: getUser
validations:
  methods: [GET]
  routes: [/api/users/:id]
component:
  name: sql
  with:
    connectionName: db
    queries:
      - query: "SELECT * FROM users WHERE id = ?"
        params: ["{{ get('id') }}"]
```

**resources/update-user.yaml:**
```yaml
# resources/update-user.yaml
actionId: updateUser
validations:
  methods: [PUT]
  routes: [/api/users/:id]
component:
  name: sql
  with:
    connectionName: db
    queries:
      - query: "UPDATE users SET name = ?, email = ? WHERE id = ?"
        params:
          - "{{ get('name') }}"
          - "{{ get('email') }}"
          - "{{ get('id') }}"
```

**resources/delete-user.yaml:**
```yaml
# resources/delete-user.yaml
actionId: deleteUser
validations:
  methods: [DELETE]
  routes: [/api/users/:id]
component:
  name: sql
  with:
    connectionName: db
    queries:
      - query: "DELETE FROM users WHERE id = ?"
        params: ["{{ get('id') }}"]
```

## Best practices

1. **Be Specific**: Use exact routes when possible, not wildcards
2. **Combine with [`check`](/reference/glossary#check)**: Add preflight validation for secure endpoints
3. **Handle All Methods**: Make sure that each expected method has a resource
4. **Use [`skip`](/reference/glossary#skip) as Fallback**: For complex routing logic, combine with `skip` conditions

## See also

- [Validation and control flow](/workflow/validation) - Full `validations:` block reference
- [Data access](/reference/workflow/data-access#the-request-object) - the `request` object
- [Workflow configuration](/workflow/configuration) - Route configuration
- [Resources overview](/workflow/resources) - Resource basics
