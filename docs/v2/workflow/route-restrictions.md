---
searchWords: two routes several routes more than one endpoint second route many jobs one project cannot fetch data from nil
---

# Route and method restrictions

`methods:` and `routes:` under `validations:` set which requests run a step. For a request that does not match, kdeps skips the step: it does not run, it gives no error, and `output()` of the step gives nothing. `get('id')` gives nothing also: it does not read the request for the name of a step. A value that such a step stores with `set()` needs `get('name', 'memory')`, and `kdeps validate` [warns about a plain `get('name')`](/reference/troubleshooting#get-reads-a-value-that-a-skipped-step-stores).

The two lists have different jobs. `deploy.apiServer.routes` in `workflow.yaml` sets the addresses and methods that the server accepts. `validations:` sets which steps run for an accepted request.

## Find it on this page

| You want to | Go to |
|---|---|
| Run a step only for POST, or only for GET | [HTTP method restrictions](#http-method-restrictions) |
| Run a step only for some addresses | [Route restrictions](#route-restrictions) |
| Know what `/users/*` matches | [Route patterns](#route-patterns) |
| Read a part of the address, such as an id | [Path parameters](#path-parameters) |
| Give each route its own answer | [One answer for each route](#one-answer-for-each-route) |
| Copy a complete API with five routes | [RESTful API example](#restful-api-example) |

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
    query: "INSERT INTO users (name, email) VALUES (?, ?)"
    params:
      - "{{ get('name') }}"
      - "{{ get('email') }}"
```

When a step has `methods:`:
- The step runs only for a request with one of these methods.
- For another method, kdeps skips the step.
- If no route of `workflow.yaml` takes the method, the caller gets a `METHOD_NOT_ALLOWED` error, and no step runs.

[RESTful API example](#restful-api-example) has a step for each method: GET, POST, PUT and DELETE.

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
    query: "SELECT * FROM admin_stats"
```

### Route patterns

| Pattern | Matches | Does Not Match |
|---------|---------|----------------|
| `/users` | `/users` | `/users/123` |
| `/users/*` | `/users`, `/users/123`, `/users/a/b` | `/user` |
| `/api/*` | `/api`, `/api/v1`, `/api/users/123` | `/users` |
| `/api/v1/*` | `/api/v1`, `/api/v1/users` | `/api/v2/users` |
| `/users/:id` | `/users/123`, and `get('id')` gives `123` | `/users`, `/users/a/b` |

A pattern with `/*` matches the address before the `/*` too, and each address below it. If more than one step matches a request, each of them runs.

### Examples

**Version-specific API:**

<div v-pre>

```yaml
# resources/api-v1-handler.yaml
# V1 API handler
actionId: apiV1Handler
validations:
  routes: [/api/v1/*]
chat:
  model:
    name: llama3.2
  context:
    prompt: "{{ get('q') }}"

---
# resources/api-v2-handler.yaml
# V2 API handler (different model)
actionId: apiV2Handler
validations:
  routes: [/api/v2/*]
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ get('q') }}"
```

</div>

**Admin vs Public routes:**

```yaml
# resources/public-content.yaml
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
    query: "SELECT * FROM content WHERE is_public = true"

---
# resources/admin-content.yaml
# Admin content (requires a header)
actionId: adminContent
validations:
  routes: [/admin/*]
  check:
    - get('X-Team', 'header') != ''
  error:
    code: 401
    message: "The X-Team header is required"
component:
  name: sql
  with:
    connectionName: main
    query: "SELECT * FROM content"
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
    query: "INSERT INTO users (name, email) VALUES (?, ?)"
    params:
      - "{{ get('name') }}"
      - "{{ get('email') }}"

---
# resources/user-get.yaml
actionId: userGet
validations:
  methods: [GET]
  routes: [/api/users/:id]

component:
  name: sql
  with:
    connectionName: main
    query: "SELECT * FROM users WHERE id = ?"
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

## One answer for each route

A project has one last step, the `targetActionId`, also when it has more routes. Let this step require the last step of each route. On each request only the steps of that route run, and the others give nothing. `??` takes the first value that is there:

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: recipes
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
      - {path: /recipes, methods: [GET, POST]}
      - {path: /count, methods: [GET]}
databases:
  main: {setup: db/}
```

```sql
-- db/001-recipes.sql
CREATE TABLE recipes (id INTEGER PRIMARY KEY, title TEXT NOT NULL);
```

```yaml
# resources/add.yaml
actionId: add
validations:
  methods: [POST]
  routes: [/recipes]
  required: [title]
component:
  name: sql
  with:
    connectionName: main
    query: "INSERT INTO recipes (title) VALUES ($1) RETURNING *"
    params: ["{{ get('title') }}"]
    format: row
```

```yaml
# resources/list.yaml
actionId: list
validations:
  methods: [GET]
  routes: [/recipes]
component:
  name: sql
  with:
    connectionName: main
    query: "SELECT * FROM recipes ORDER BY title"
```

```yaml
# resources/count.yaml
actionId: count
validations:
  routes: [/count]
component:
  name: sql
  with:
    connectionName: main
    query: "SELECT COUNT(*) AS recipes FROM recipes"
    format: row
```

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [add, list, count]
apiResponse:
  response: "{{ get('add') ?? get('list')?.data ?? get('count') }}"
```

</div>

- **Write `?.` before a field of a step that may not run:** `get('list')?.data`. With `get('list').data`, each request to a different route fails with `cannot fetch data from <nil>`.
- **A step with `apiResponse:` in the middle** has its values in `data`: `get('shopping')?.data`. See [A step that only calculates](/workflow/resources/api-response#a-step-that-only-calculates).
- **To add a route,** write it in `workflow.yaml`, give its steps `routes:`, and add its last step to `requires:` and to the line with `??`.

## RESTful API example

A complete API for users in a database. Each step runs for one method and one route. The last step returns the result of the step that ran.

**workflow.yaml:**
```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: rest-api
  version: "1.0.0"
  targetActionId: response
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
    query: "SELECT * FROM users LIMIT 100"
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
    query: "INSERT INTO users (name, email) VALUES (?, ?)"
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
    query: "SELECT * FROM users WHERE id = ?"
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
    query: "UPDATE users SET name = ?, email = ? WHERE id = ?"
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
    query: "DELETE FROM users WHERE id = ?"
    params: ["{{ get('id') }}"]
```

**resources/response.yaml:**
```yaml
# resources/response.yaml
actionId: response
flow:
  requires: [listUsers, createUser, getUser, updateUser, deleteUser]
apiResponse:
  success: true
  response:
    list: "{{ output('listUsers') }}"      # nothing, unless the request was GET /api/users
    created: "{{ output('createUser') }}"
    user: "{{ output('getUser') }}"
    updated: "{{ output('updateUser') }}"
    deleted: "{{ output('deleteUser') }}"
```

`GET /api/users/1` runs only `getUser`. The other four keys of the response are `null`. A step that did not run gives `null`, and a caller cannot fill its key with a request field of that name:

```json
{"success": true, "data": {"user": {"columns": ["id", "name", "email"], "data": [{"id": 1, "name": "Ann", "email": "ann@example.com"}], "rowsAffected": 1}, "list": null, "created": null, "updated": null, "deleted": null}}
```

`db` is a connection in `sql_connections` of `~/.kdeps/config.yaml`. See [SQL connections](/reference/advanced-config#sql-connections).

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
