---
searchWords: database databases sql sqlite postgres postgresql mysql store save persist table
---

# Store data

An agent can keep orders, notes or to-dos in a database of its own. You need no database server and no connection string: kdeps makes a SQLite file in the project.

## An order API

Make a folder with these files.

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: orders
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /orders
        methods: [GET, POST]
      - path: /orders/:id
        methods: [GET]
databases:
  main:               # the connectionName of the sql steps
    setup: db/        # the SQL files that make the tables
evals:
  - name: an order is there after it is added
    request: {method: POST, path: /orders, body: {item: pen, quantity: 2}}
    assert: {status: 200, body: {contains: pen}}
    then:
      - request: {path: /orders/1}
        assert: {status: 200, body: {contains: pen}}
      - request: {path: /orders/99}
        assert: {status: 404}
```

```sql
-- db/001-orders.sql
CREATE TABLE orders (
  id INTEGER PRIMARY KEY,
  item TEXT NOT NULL,
  quantity INTEGER NOT NULL DEFAULT 1,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

<div v-pre>

```yaml
# resources/add.yaml
actionId: add
validations:
  methods: [POST]
  routes: [/orders]
  required: [item]
component:
  name: sql
  with:
    connectionName: main
    query: "INSERT INTO orders (item, quantity) VALUES ($1, $2) RETURNING *"
    params: ["{{ get('item') }}", "{{ get('quantity', 1) }}"]
    format: row
```

```yaml
# resources/orders.yaml
actionId: orders
validations:
  methods: [GET]
  routes: [/orders]
component:
  name: sql
  with:
    connectionName: main
    query: "SELECT * FROM orders ORDER BY id DESC LIMIT 50"
```

```yaml
# resources/order.yaml
actionId: order
validations:
  methods: [GET]
  routes: ["/orders/:id"]
component:
  name: sql
  with:
    connectionName: main
    query: "SELECT * FROM orders WHERE id = $1"
    params: ["{{ get('id') }}"]
    format: row          # the row, or null when there is none
```

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [add, orders, order]
validations:
  check:
    - output('add') != nil || output('orders') != nil || output('order') != nil
  error:
    code: 404
    message: No such order
apiResponse:
  response: "{{ output('add') ?? output('order') ?? output('orders').data }}"
```

</div>

```bash
kdeps validate   # also tries the SQL of the setup files and of the steps
kdeps test       # on a new, empty database: your data stays as it is
kdeps run --dev  # makes data/main.db
```

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/orders \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" -d '{"item": "pen", "quantity": 2}'
```

```powershell [Windows (PowerShell)]
'{"item": "pen", "quantity": 2}' | curl.exe -X POST http://localhost:16395/orders `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

The orders are still there after a restart.

The last step gives the answer of the step that ran. To add a route of your own, see [One answer for each route](/workflow/route-restrictions#one-answer-for-each-route).

A step that reads rows has them in `data`, as in `output('orders').data`. With `format: row`, the step gives the row itself. [Results](/reference/resources/sql#results) lists the other fields.

A step with a `connectionName` that is not under `databases:` needs a connection string. `kdeps validate` then prints the variable to set, and the `databases:` line for a SQLite file in the project.

## Change a part of a row

A field that is not in the request is `null`, and `SET quantity = $1` would erase the value. `COALESCE` keeps the old value:

<div v-pre>

```yaml
# resources/change.yaml
actionId: change
validations:
  methods: [PATCH]
  routes: ["/orders/:id"]     # add PATCH to the route in workflow.yaml
component:
  name: sql
  with:
    connectionName: main
    query: |
      UPDATE orders SET item = COALESCE($1, item), quantity = COALESCE($2, quantity)
      WHERE id = $3 RETURNING *
    params: ["{{ get('item') }}", "{{ get('quantity') }}", "{{ get('id') }}"]
    format: row
```

</div>

To keep a list or an object in a column, write it with `toJSON(...)` and read it with `fromJSON(...)`.

## Change the tables later

Each setup file runs once for a database. To change a table, add a file:

```sql
-- db/002-paid.sql
ALTER TABLE orders ADD COLUMN paid BOOLEAN DEFAULT 0;
```

kdeps runs the new file at the next start, and the data stays. A change in a file that ran before has no effect, and kdeps says so. During development you can also delete `data/main.db` and start again.

## Let a model use the data

`sql_read` reads the same database. It cannot change it.

<div v-pre>

```yaml
# resources/ask.yaml
actionId: ask
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ get('question') }}"
  loop:
    tools: [sql_read]
```

</div>

Keep a model that calls tools, such as `ministral3` or `qwen3.5:4b`. With no model set, PyBot answers, and it calls no tools.

To let the model add an order, give it a step with a fixed statement as a tool, not SQL of its own. See [the project's own steps as tools](/reference/resources/llm).

## Use a database server in production

SQLite is right for one machine. For more machines, set a connection string in the environment. It takes the place of `databases.main`, and the steps stay as they are:

::: code-group

```bash [macOS or Linux]
export KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION="postgres://user:password@db.example.com/orders"
psql "$KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION" -f db/001-orders.sql
```

```powershell [Windows (PowerShell)]
$env:KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION = "postgres://user:password@db.example.com/orders"
psql "$env:KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION" -f db/001-orders.sql
```

:::

kdeps does not run the setup files there. Write them for that database: in PostgreSQL, the `id` of the example is `SERIAL PRIMARY KEY` and `created_at` is `TIMESTAMP`. The steps of this page also work in MariaDB. MySQL has no `RETURNING`: see [Results](/reference/resources/sql#results).

## Keep the data when you deploy

The database is not in a package or an image, because it has the data of your computer. `kdeps build --to package` leaves it out and says so. kdeps makes a new one where the agent runs.

- **Docker.** The `docker-compose.yml` of `kdeps build --to package` has a volume for `data/`, so the data stays when you replace the container. With `docker run`, use the command that `kdeps build` prints: `-v orders-data:/app/data`. Keep the database in a folder. A volume cannot hold a file that is right in the project folder.
- **A `.kdeps` package or a binary.** The data is in `data/` of the folder where you start it.
- **Kubernetes.** The file goes away when the pod stops, and an agent with an API stops when it is idle. Use a database server there (see above). `kdeps build --to k8s` prints the command for the secret.
- **An installed agent.** `kdeps upgrade` keeps the database. `kdeps uninstall` stops when the agent has data. Add `--delete-data` to delete the data too.
- **Git.** The `.gitignore` of `kdeps new` has `data/*.db`. `kdeps publish --check` warns when a release would publish a SQLite file. (`publish --check` is new after 3.50.0. In 3.50.0 and older, the command is `verify`.)

To give the package data to start with, such as a list of products, put it in a setup file as `INSERT` statements.

## Make a copy of the data

A copy of the file while the agent writes can be broken. `VACUUM INTO` makes a good one. The file must not exist yet:

<div v-pre>

```yaml
# resources/backup.yaml
actionId: backup
component:
  name: sql
  with:
    connectionName: main
    query: "VACUUM INTO $1"
    params: ["data/backup-{{ formatDate(now(), 'YYYY-MM-DD') }}.db"]
```

</div>

## Read next

- [`databases` reference](/reference/workflow/configuration#databases) - every key and rule
- [SQL component reference](/reference/resources/sql) - transactions, lists, duplicates and results
- [Test a workflow](/workflow/testing) - more about `evals`
