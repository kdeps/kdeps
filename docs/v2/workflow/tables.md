# Combine and clean tables

The orders are in one file and the customers in another one. A list of contacts has the same person two times. The boss asks for the revenue of each product in each month. In a spreadsheet, these are a lookup, a filter for duplicates and a pivot table. In kdeps, each one is an expression, with no model and no script.

| You want | Write |
|---|---|
| The name of the customer in each order | [`joinTables(orders, customers, {customer_id: 'id'})`](#put-two-tables-together) |
| The orders without a customer | [`joinTables(..., {keep: 'unmatched'})`](#rows-without-a-match) |
| The customer of an order when the name is written in another way | [Match two lists](/workflow/match-lists) |
| The rows that are there more than one time | [`duplicates(people, 'email')`](#find-duplicates) |
| Each person one time | [`uniqBy(people, 'email')`](#find-duplicates) |
| The total of each product | [`totals(orders, 'product', 'amount')`](#totals-of-each-group) |
| Products down, months across | [`pivot(orders, 'product', 'month', 'amount')`](#a-pivot-table) |
| An answer in words to a question in words | [Ask questions about your tables](/workflow/ask-tables) |
| An answer over files of many rows, also in a chat | [`table_query`](#ask-a-question-with-sql) |
| Other names for the columns | [`rename(rows, {old: 'new'})`](#other-names-for-the-columns) |

A table is a list of records. It comes from `fromCSV(file('data/orders.csv'))`, from [`sheet_read`](/workflow/office-files) for an Excel file, from a [database](/workflow/databases) or from an API.

## An example

Two files:

```csv
order,customer_id,product,month,amount
A1,1,Tea,Jan,10.5
A2,1,Pen,Feb,2
A3,3,Tea,Jan,
A4,9,Cup,Feb,5
```

```csv
id,name,city
1,Ann,Utrecht
3,Cy,Seoul
```

One step puts them together and writes a report:

<div v-pre>

```yaml
# resources/report.yaml
actionId: report
before:
  - set('customers', fromCSV(file('data/customers.csv')))
  - set('orders', fromCSV(file('data/orders.csv')))
  - "set('rows', joinTables(orders, customers, {customer_id: 'id'}))"
apiResponse:
  response:
    table: "{{ toTable(rows, ['order', 'name', 'product', 'amount']) }}"
    products: "{{ totals(rows, 'product', 'amount') }}"
    unknown: "{{ joinTables(orders, customers, {customer_id: 'id'}, {keep: 'unmatched'}) | pluck('order') }}"
```

</div>

The table:

```markdown
| order | name | product | amount |
|---|---|---|---|
| A1 | Ann | Tea | 10.5 |
| A2 | Ann | Pen | 2 |
| A3 | Cy | Tea |  |
| A4 |  | Cup | 5 |
```

In `before:`, put quotes around an expression with `: ` in it, because YAML gives it a meaning of its own.

## Put two tables together

`joinTables(first, second, on)` gives each row of the first table with the fields of the row of the second table that has the same value.

```yaml
joinTables(orders, customers, 'customer_id')                      # the field has the same name in both
joinTables(orders, customers, {customer_id: 'id'})                # customer_id here is id there
joinTables(sales, prices, ['product', 'year'])                    # two fields must be the same
```

- The rows and their order are the ones of the first table. An order without a customer is there too, with `null` in the fields of the customer.
- A row with two matches is there two times, as in a database. With `{first: true}` it is there one time, with the first match.
- The field that you join by is not added a second time.
- When both tables have a field `name`, the one of the first table keeps its name and the other one becomes `name_2`. Give `prefix` for better names.
- The number 7 and the text `'7'` are the same value, and spaces around a value do not count. An empty value has no match.
- A field name that no row has is an error that lists the fields of that table.

The last argument is a record with settings:

| Setting | Meaning |
|---|---|
| `keep: 'left'` | Every row of the first table. This is the default |
| `keep: 'matched'` | Only the rows that have a match |
| `keep: 'unmatched'` | Only the rows of the first table that have no match, as they are |
| `keep: 'all'` | Every row of both tables |
| `fields: ['name', 'city']` | Add only these fields of the second table |
| `prefix: 'customer_'` | Start the name of each added field with this text |
| `first: true` | Add only the first match |
| `ignore_case: true` | `ANN@x.nl` and `ann@x.nl` are the same value |

### Rows without a match

```yaml
joinTables(orders, customers, {customer_id: 'id'}, {keep: 'unmatched'})    # orders of an unknown customer
joinTables(customers, orders, {id: 'customer_id'}, {keep: 'unmatched'})    # customers who ordered nothing
```

### Names that are not the same

`joinTables` needs the same value. For `Jansen BV` in one table and `Jansen & Zonen` in the other one, use [`closest()` or `harness.output.match`](/workflow/match-lists).

### Look up one value

For one value, a record by id is enough. A number finds its field too:

```yaml
set('byId', keyBy(customers, 'id'))
byId[1].name                # Ann
byId[9]?.name               # null
```

## Find duplicates

```yaml
duplicates(['a', 'b', 'a'])                       # ['a']
duplicates(people, 'email')                       # a list of groups: the rows with the same email
duplicates(people, 'email', {ignore_case: true})  # ANN@x.nl and ann@x.nl are the same
duplicates(people, ['name', 'city'])              # the same name in the same city
duplicates(people, 'name', {similar: 0.85})       # Ann Smith and Anne Smith
uniqBy(people, 'email', {ignore_case: true})      # the first row of each email address
```

`similar` is how much of two texts must be the same, from 0 to 1, as [`similarity()`](/workflow/compare) counts it. A row goes to the first group whose first row is alike. It compares each row with the ones before it, so it takes up to 2000 rows. Look at the groups before you delete a row: two people can have almost the same name.

`duplicates()` does not count rows with an empty value as the same. With `ignore_case`, `similar` or a list of fields, `uniqBy()` also keeps every row with an empty value.

## Totals of each group

```yaml
totals(orders, 'product')                         # [{product: 'Tea', count: 2}, ...]
totals(orders, 'product', 'amount')               # [{product: 'Tea', count: 2, amount: 10.5}, ...]
totals(orders, ['product', 'month'], 'amount')    # a row for each product in each month
```

For other totals, or other names, write a record. Each value is the kind of total and the field:

```yaml
totals(orders, 'product', {orders: 'count', revenue: 'sum amount', best: 'max amount'})
# [{product: 'Tea', orders: 2, revenue: 10.5, best: 10.5}, ...]
totals(orders, null, {revenue: 'sum amount'})     # one row for the whole table
```

The kinds are `sum`, `mean`, `median`, `min`, `max`, `count`, `first`, `last` and `list`. An empty cell does not count: `count amount` is the number of rows with an amount.

## A pivot table

`pivot(rows, row, column, value)` gives a row for each value of the first field and a column for each value of the second one. The cells are the sum of the third field:

```yaml
pivot(orders, 'product', 'month', 'amount')
# [{product: 'Tea', Jan: 10.5, Feb: 0}, {product: 'Pen', Jan: 0, Feb: 2}, {product: 'Cup', Jan: 0, Feb: 5}]
pivot(orders, 'product', 'month')                      # how many rows
pivot(orders, 'product', 'month', 'amount', 'mean')    # another kind of total
```

A record has no order of its fields, so name the columns when you write the table: `toTable(pivot(orders, 'product', 'month', 'amount'), ['product', 'Jan', 'Feb'])`. Rows without a value in the second field are in the column `(empty)`.

## Other names for the columns

```yaml
rename(rows, {'Order No': 'order', 'Cust.': 'customer_id'})
```

The other fields stay, and a name that is not there changes nothing. Two fields can change places: `{a: 'b', b: 'a'}`.

## Ask a question with SQL

`table_query` runs one `SELECT` over files. Each file is a table, so a query can join two of them. It needs no database and no Python:

<div v-pre>

```yaml
# resources/best.yaml
actionId: best
component:
  name: table_query
  with:
    files: [data/orders.csv, data/customers.csv]
    query: |
      SELECT c.name, SUM(o.amount) AS total
      FROM orders o JOIN customers c ON c.id = o.customer_id
      GROUP BY c.name ORDER BY total DESC
```

</div>

`output('best').rows` is `[{name: 'Ann', total: 12.5}, {name: 'Cy', total: null}]`, and `output('best').columns` has the names in their order, for `toTable(output('best').rows, output('best').columns)`.

- It reads `.csv`, `.tsv`, `.xlsx` and `.ods` files, and `.json`, `.jsonl`, `.yaml`, `.toml` and `.xml` files with a list of records.
- A table has the name of its file and a column the name in the first row, in small letters and with `_` for other signs: `Order No.` in `Orders 2026.xlsx` is `order_no` in `orders_2026`. The first sheet of a workbook has the name of the file, and each other sheet its own name.
- Without `query`, the answer shows the tables, their columns and their first three rows.
- An empty cell is `NULL`. An amount such as `1,200.00` is a text: write `SUM(to_number(amount))`. `notes` in the answer names such columns.
- The answer has up to 100 rows, or `limit`. `more` is `true` when there are more.
- Only a `SELECT` runs, in the SQL of SQLite, and the files stay as they are. To keep the rows, give them to [`sheet_write`](/workflow/office-files).

For an agent that only answers questions about tables, use [`harness.output.query`](/workflow/ask-tables): kdeps then checks the query and the numbers.

A chat with other tools can use `table_query` as one of them. The model writes the query, and the rows of the file do not go through the model, so a file of 50,000 rows gives an exact total:

<div v-pre>

```yaml
# resources/assistant.yaml
actionId: assistant
chat:
  model:
    name: ministral3               # a model that calls tools
  context:
    prompt: "{{ get('message') }}"
    scenario:
      - role: system
        prompt: The orders are in data/orders.csv and the customers in data/customers.xlsx.
  loop:
    tools: [table_query]
```

</div>

## Amounts and empty cells

`totals`, `pivot`, `sum` and `mean` read a number in a text. A text such as `1,200.00` or `€ 5` is an error that names it. Read it as people write it before you add it up:

```yaml
- "set('orders', map(orders, merge(#, {amount: parseNumber(.amount)})))"
```

`sortBy(orders, 'amount')` puts the rows without an amount last, and `sortBy(orders, ['city', 'amount'])` sorts by two fields.

## See also

- [Lists of records](/workflow/lists) for the other functions of a list
- [Compare two versions](/workflow/compare) for what changed between two tables
- [Make a report](/workflow/reports) for CSV text and tables
- [Office files](/workflow/office-files) for reading and writing Excel files
