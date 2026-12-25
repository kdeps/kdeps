# Build a SQL-backed API

Build an API with two endpoints over a SQLite database:
`GET /report` runs an analytics query and returns CSV. `POST /update` applies a
batch of updates in a transaction.

The database is in the project. kdeps makes the file and runs the SQL files that make its tables:

```yaml
# workflow.yaml
databases:
  demo:
    setup: users.sql   # runs once, on data/demo.db
```

## Read next

- [Full walkthrough](/reference/examples/sql-api) - every step, file and command
- [SQL resource](/workflow/resources/sql) - all connection types, formats, transactions
- [Validation and control flow](/workflow/validation) - route and method scoping
