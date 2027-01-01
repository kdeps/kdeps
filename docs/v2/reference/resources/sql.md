# SQL component reference

This page lists every field and option. The [overview](/workflow/resources/sql) shows what it does and a first example.


The `sql` component runs SQL against a named connection - PostgreSQL, MySQL/MariaDB, SQLite, SQL Server or Oracle - and returns the rows or a change summary. One statement, or several in a transaction. It is a YAML component from the `components` asset set. Call it with a `component:` resource, no install step.

## Where it runs

The workflow runs this resource as a step.

## Requirements

The SQL drivers are part of kdeps. You do not need Python, uv, or a driver install on the first call. SQLite needs nothing more. The other databases need only a server that kdeps can connect to. Each call opens its own connection. There is no pool between calls.

## Basic usage

<div v-pre>

```yaml
# resources/user.yaml
actionId: user
name: Load User
component:
  name: sql
  with:
    connectionName: main                       # sql_connections.main in ~/.kdeps/config.yaml
    query: "SELECT id, name, email FROM users WHERE id = $1"
    params:
      - "{{ get('user_id') }}"                 # a lone {{ }} keeps its type: a number stays a number
```

</div>

```json
{"id": 7, "name": "Ann", "email": "ann@example.com"}
```

## Connections

A project can have a SQLite database of its own, with no connection string: see [`databases`](/reference/workflow/configuration#databases). For any other database, add a connection.

Connection strings live in `~/.kdeps/config.yaml`, never in `workflow.yaml`. The component gives the name of the connection. The kdeps API reads its string from `config.yaml` in the process. As a result, the password is never in the request or on a command line.

```yaml
# ~/.kdeps/config.yaml
sql_connections:
  main:
    connection: "postgres://user:pass@localhost:5432/myapp"
  local:
    connection: "sqlite:///var/data/app.db"   # three slashes: the file /var/data/app.db
```

| Database | Connection string |
|---|---|
| PostgreSQL | `postgres://user:pass@host:5432/db` |
| MySQL / MariaDB | `mysql://user:pass@host:3306/db` |
| SQLite | `sqlite:///path/to/file.db`, `sqlite://:memory:` |
| SQL Server | `sqlserver://user:pass@host:1433?database=db` |
| Oracle | `oracle://user:pass@host:1521/service` |

A PostgreSQL server on another host must accept TLS. If it does not, the step fails with `SSL is not enabled on the server`: add `?sslmode=disable` to the connection string. On `localhost`, kdeps connects with or without TLS.

`sqlite:///var/data/app.db` is the absolute path `/var/data/app.db`. When its folder is not there, the step fails with `the folder /var/data does not exist`. A relative SQLite path starts at the directory you run kdeps from. SQLite makes a new empty database when the file is not there, so a wrong path fails with `no such table`, and the error names the file.

If a connection is not in `config.yaml`, `kdeps run` asks for it (only in interactive terminals). You can also give it with `KDEPS_SQL_CONNECTIONS_<NAME>_CONNECTION`. See Interactive setup on first run.

## Placeholders

Write placeholders the way you know them - `$1`, `?`, `@p1` or `:1` - and pass the values in `params`, in order. The component rewrites them into the driver's own style, skipping text inside quotes and comments and Postgres `::` casts. `$N`, `@pN` and `:N` refer to the Nth param. Each bare `?` takes the next one.

### A list of values

Give a list to `IN ($1)`. kdeps writes one placeholder for each item, for every database. An empty list matches nothing:

<div v-pre>

```yaml
query: "SELECT * FROM users WHERE id IN ($1) AND status = $2"
params:
  - "{{ get('ids') }}"       # [3, 7, 9]
  - active
```

</div>

An object as a value is written as JSON text, for a JSON column.

### Named placeholders

Make `params` an object to name the placeholders:

<div v-pre>

```yaml
query: "SELECT * FROM users WHERE age >= :min AND city = :city"
params:
  min: 30
  city: "{{ get('city') }}"
```

</div>

## Results

| Statement | Result |
|---|---|
| `SELECT`, and a change with `RETURNING` or `OUTPUT` | `{rowsAffected: n, data: [rows], columns: [names]}`, also for 0 or 1 row. Read one row as `get('x').data[0]`. |
| `SELECT` with `format: row` | The first row as an object: `get('x').email`. `null` when there is none |
| `SELECT` with `format: json` | The rows as a JSON string |
| `SELECT` with `format: csv` | CSV text, header first |
| `INSERT` / `UPDATE` / `DELETE` | `{rowsAffected, lastInsertID, success: true}` |
| `queries`, or `transaction: true` | A list: each statement's rows, or its `{rowsAffected, lastInsertID}` |

`kdeps validate` finds a wrong name such as `output('orders').rows`. Columns are in the order of the query. Dates come back as ISO 8601 strings and decimals as strings.

Some results are different for each database:

- **`lastInsertID`** has the new id only in SQLite, MySQL and MariaDB. PostgreSQL, SQL Server and Oracle give 0. In PostgreSQL, read the id with `RETURNING id`. In SQL Server, use `OUTPUT`.
- **`RETURNING`** works in PostgreSQL, SQLite and MariaDB. MySQL does not have it: read `lastInsertID`, then the row.
- **`OUTPUT`** is the SQL Server form, before `VALUES`: `INSERT INTO users (email) OUTPUT INSERTED.id VALUES ($1)`. kdeps 3.48.0 and older run it, but do not give the row.
- **Oracle** gives the names of the columns in capitals (`ITEM`) and each number as text (`"2"`).

A `SELECT` returns at most `maxRows` rows (1000 when you do not set it). When the query has more, the result also has `truncated: true` and the log has a warning.

### One row, or a 404

`format: row` gives the row itself. The step that answers can check that there is one:

<div v-pre>

```yaml
# resources/find-order.yaml
actionId: findOrder
component:
  name: sql
  with:
    connectionName: main
    query: "SELECT * FROM orders WHERE id = $1"
    params: ["{{ get('id') }}"]
    format: row

---
# resources/order.yaml
actionId: order
flow:
  requires: [findOrder]
validations:
  check:
    - output('findOrder') != nil   # nil when the step did not run
  error:
    code: 404
    message: No such order
apiResponse:
  response: "{{ output('findOrder') }}"
```

</div>

### A value that is there already

When a statement breaks a `UNIQUE` or `PRIMARY KEY` rule, `error.type` is `CONFLICT` on every database. Catch it and answer with a 409:

<div v-pre>

```yaml
# resources/add-user.yaml
actionId: addUser
flow:
  onError:
    action: continue
    when: ["error.type == 'CONFLICT'"]
    fallback: {duplicate: true}
component:
  name: sql
  with:
    connectionName: main
    query: "INSERT INTO users (email) VALUES ($1) RETURNING id"
    params: ["{{ get('email') }}"]

---
# resources/response.yaml
actionId: response
flow:
  requires: [addUser]
apiResponse:
  success: "{{ get('addUser').duplicate != true }}"
  statusCode: "{{ get('addUser').duplicate == true ? 409 : 201 }}"
  response: "{{ get('addUser') }}"
```

</div>

`error.type` is `VALIDATION_ERROR` when the database refuses a value: an empty `NOT NULL` column, a `CHECK`, a foreign key, or a value of the wrong type. Any other failure is `TIMEOUT` or `execution_error`.

If kdeps cannot connect, the step fails with `sql: cannot connect to 'main': ...`. If a statement fails, the step fails with `sql: query execution failed: ...` and kdeps rolls back. [`onError:`](/workflow/error-handling) can retry or give another value.

## Transactions and batches

<div v-pre>

```yaml
# resources/transfer.yaml
actionId: transfer
name: Transfer Funds
component:
  name: sql
  with:
    connectionName: main
    transaction: true                  # all statements commit together, or none do (queries: always do)
    queries:
      - query: "UPDATE accounts SET balance = balance - $1 WHERE id = $2"
        params: ["{{ get('amount') }}", "{{ get('from') }}"]
      - query: "UPDATE accounts SET balance = balance + $1 WHERE id = $2"
        params: ["{{ get('amount') }}", "{{ get('to') }}"]
      - query: "INSERT INTO audit (note) VALUES ($1)"
        paramsBatch: "{{ get('notes') }}"   # a list of param lists: the statement runs once per entry
```

</div>

Statements in `queries` always run in one transaction. In SQLite, a transaction that changes data waits for its turn, up to `timeout`, so many requests at the same time do not fail with `database is locked`. The rows of another `sql` step can be a `paramsBatch` too. Name the placeholders after the columns:

<div v-pre>

```yaml
queries:
  - query: "INSERT INTO products (id, name) VALUES (:id, :name)"
    paramsBatch: "{{ get('fetchSource') }}"   # the output of a sql step
```

</div>

The copy has only the rows that the first step returned: at most `maxRows`, 1000 when you do not set it. When the table has more, the first step's output has `truncated: true` and the log has a warning, but the copy does not fail. For a larger table, set `maxRows` on the step that reads, or copy in the database with one `INSERT ... SELECT` statement.

## Inputs

| Input | Default | Description |
|---|---|---|
| `connectionName` | - | Name under `sql_connections` (required) |
| `query` | | The statement |
| `params` | `[]` | Placeholder values, in order, or an object for named placeholders |
| `transaction` | `false` | Run the one `query` in a transaction |
| `queries` | `[]` | Statements of one transaction: `[{query, params}]` or `[{query, paramsBatch}]`. Not with `query` |
| `format` | `''` | `''`/`table` (rows), `row` (the first row, or `null`), `json`, `csv`. Not `row` with `queries` or `transaction` |
| `timeout` | `KDEPS_SQL_TIMEOUT`, else `30s` | Statement timeout |
| `maxRows` | `KDEPS_SQL_MAX_ROWS`, else `1000` | Rows a `SELECT` returns at most |

`config.yaml` `resource_defaults.sql.timeout` and `max_rows` set the two environment variables.

## Security

Pass user input in `params`, never inside the query text:

<div v-pre>

```yaml
query: "SELECT * FROM users WHERE id = $1"     # good: the value never touches the SQL
params: ["{{ get('user_id') }}"]
```

```yaml
query: "SELECT * FROM users WHERE id = {{ get('user_id') }}"   # bad: SQL injection
```

</div>

`kdeps validate` warns when a `query` (or a `queries[].query`) has a `{{ }}` template in it.

## How it is built

```text
component: sql -> POST /apis/tools.kdeps.io/v1/tools/sql_ops/call -> rows or change summary
```

One `httpClient` POST carrying the eight inputs to the `sql_ops` tool, then an `interface.output` that decodes the tool's JSON body. The tool reads the named connection from `config.yaml` and runs the statements with `database/sql`. The PostgreSQL, MySQL, SQLite, SQL Server, and Oracle drivers are part of the binary. Placeholder rewriting, result shapes, transactions and the error texts live in the tool. Copy `components/sql/` into your project to change an input default. The SQL itself runs in the kdeps API.

## See also

- [Python resource](/workflow/resources/python) - data processing scripts
- [Components](/agencies/components) - how shipped components load
