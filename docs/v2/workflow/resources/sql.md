# SQL component

The `sql` component runs SQL against a named connection - PostgreSQL, MySQL/MariaDB, SQLite, SQL Server or Oracle - and returns the rows or a change summary.

<div v-pre>

```yaml
# resources/user.yaml
actionId: user
name: Load User
component:
  name: sql
  with:
    connectionName: main  # a name in ~/.kdeps/config.yaml
    query: "SELECT id, name, email FROM users WHERE id = $1"
    params:
      - "{{ get('user_id') }}"   # a number stays a number
```

</div>

In a chat loop, give the model `sql_read` to answer questions from the same connection without being able to change it: `loop: {tools: [sql_read]}`. See [Data and SQL tools](/reference/agent-loop/tool-reference#data-and-sql).

To keep data in the project itself, with no database server and no connection string, see [Store data](/workflow/databases).

## Add it to a project

```bash
kdeps add sql user
```

The command writes `resources/user.yaml` with each input as a line to fill in. It also adds `user` to the `requires:` list of the last step, so the new step runs first.

The connection is a name and an address in `~/.kdeps/config.yaml`:

```yaml
sql_connections:
  main:
    connection: "sqlite:///var/data/app.db"   # three slashes: the file /var/data/app.db
```

The address can also start with `postgres://`, `mysql://`, `sqlserver://` or `oracle://`.

## Read the result

A `SELECT` gives the rows as a list under `data`, also when there is one row:

```yaml
# resources/response.yaml
flow:
  requires: [user]
apiResponse:
  response:
    email: get('user').data[0].email   # first row
    rows: get('user').data             # all rows
    count: get('user').rowsAffected    # how many
```

Set `format: row` to get the first row as an object: `get('user').email`. An `INSERT`, `UPDATE` or `DELETE` gives `{rowsAffected, lastInsertID, success}`.

## Read next

- [SQL component reference](/reference/resources/sql) - every key, option and detail
- [Python resource](/workflow/resources/python) - data processing scripts
- [Components](/agencies/components) - how shipped components load
