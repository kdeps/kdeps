# Advanced SQL Operations Example

This example demonstrates advanced SQL features in kdeps:

## Features Demonstrated

### 🔄 Batch Operations (`paramsBatch`)
- Execute the same query multiple times with different parameter sets
- Atomic transactions for batch updates

### 📊 Result Formatting
- CSV output format for analytics data
- JSON format (default) for structured data

### 🏗️ Named Connections
- The steps name the database (`analytics`), and `databases:` in `workflow.yaml` makes it

### 🛡️ Transaction Support
- Multi-query atomic operations
- Rollback on any failure

## API Endpoints

### GET /api/v1/sql-demo
Returns the report as CSV text in `analytics`. The batch step does not run for a GET, so `batch_results` is `null`:
```json
{
  "success": true,
  "data": {
    "analytics": "date,total_users,unique_emails,avg_age\n2024-06-02,1,1,35\n2024-06-01,2,2,27.5\n",
    "batch_results": null,
    "timestamp": "2026-01-15T10:30:00Z"
  }
}
```

### POST /api/v1/sql-demo
Performs batch user updates:

Request body:
```json
{
  "user_updates": [
    ["active", 1],
    ["inactive", 2]
  ]
}
```

Response (one result for each pair in `user_updates`; the report does not run for a POST, so `analytics` is `null`):
```json
{
  "success": true,
  "data": {
    "analytics": null,
    "batch_results": [
      [{"rowsAffected": 1, "lastInsertID": 0}, {"rowsAffected": 1, "lastInsertID": 0}]
    ],
    "timestamp": "2026-01-15T10:30:00Z"
  }
}
```

## Running the example

There is no database to install. kdeps makes the SQLite file
`data/analytics.db` at the first start and runs `db/users.sql` on it.

```bash
cd examples/sql-advanced
kdeps test          # two evals on a new, empty database
kdeps run --dev
```

```bash
# Get the report (CSV)
curl http://localhost:16395/api/v1/sql-demo \
  -H "Authorization: Bearer $(kdeps config --token)"

# Update two users
curl -X POST http://localhost:16395/api/v1/sql-demo \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"user_updates": [["active", 1], ["inactive", 2]]}'
```

## Use a database server

Make the `users` table there, and set the address. The steps stay as they are:

```bash
export KDEPS_SQL_CONNECTIONS_ANALYTICS_CONNECTION="postgres://user:password@localhost:5432/analytics"
```

In PostgreSQL, `id` is `SERIAL PRIMARY KEY` and `DATETIME` is `TIMESTAMP`.
See https://kdeps.com/workflow/databases for more.
