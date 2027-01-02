# Make a report

Turn rows from a CSV file, an API or a database into a table, a CSV download or an email. You write no Python for this.

## A table from a CSV file

This workflow reads orders and gives the total for each city.

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: sales-report
  version: "1.0.0"
  targetActionId: report
deploy:
  input:
    sources: [file]
  runtime:
    timezone: Europe/Amsterdam
resources:
  - actionId: orders
    after:
      - set('orders', fromCSV(input('fileContent')))
      - |
        set('cities', map(toPairs(groupBy(get('orders'), .city)),
          {city: #[0], orders: len(#[1]), total: sum(#[1], .total)}))
    apiResponse:
      response: {}
  - actionId: report
    flow:
      requires: [orders]
    apiResponse:
      response:
        title: "Sales of {{ formatDate(now(), 'D MMMM YYYY') }}"
        total: "EUR {{ formatNumber(sum(get('orders'), .total), 2) }}"
        table: "{{ toTable(sortBy(get('cities'), .total, 'desc'), ['city', 'orders', 'total']) }}"
```

</div>

```bash
printf 'customer,city,total\nAnn,Delft,1250.5\nBob,Ede,700\nCy,Delft,3000\n' > orders.csv
kdeps run workflow.yaml --file orders.csv
```

The output has the title, `EUR 4,950.50` and this table:

```text
| city | orders | total |
|---|---|---|
| Delft | 2 | 4250.5 |
| Ede | 1 | 700 |
```

1. `fromCSV()` makes a list with an object for each row.
2. `groupBy()` puts the rows of each city together, and `map()` makes one row of each group.
   The expression is on the line below `- |`, because YAML gives `: ` and ` #` a meaning of their own.
3. `sortBy()` puts the largest total first, and `toTable()` writes the table.

`fromCSV()` does not complain about a broken row. A cell that is missing is `null`, so `filter(get('orders'), .total == nil)` finds these rows. A cell too many is left out: in a file with commas between the cells, `1,250.50` without quotes is read as `1`. If other people make the file, compare the totals with theirs, or check the rows with a [`python`](/workflow/resources/python) step.

`--file orders.xlsx` works too: kdeps gives the first sheet as CSV. See [Excel, Word and PowerPoint files](/workflow/office-files).

## Rows from an API or a database

Read them with a component, and use its output in place of `fromCSV(...)`:

| Source | The rows |
|---|---|
| [`http_request`](/workflow/resources/http-client) | `get('orders').data`, or the field that has the list |
| [`sql`](/workflow/resources/sql) | `get('orders')` |

## A CSV download

In a workflow with an `apiServer`, send the text with its own type:

<div v-pre>

```yaml
# resources/report.yaml
actionId: report
apiResponse:
  headers:
    Content-Type: text/csv; charset=utf-8
    Content-Disposition: attachment; filename="sales.csv"
  response: "{{ toCSV(get('cities'), ['city', 'total']) }}"
```

</div>

## An Excel file

`sheet_write` puts the rows in an `.xlsx` file. See [Make an Excel file](/workflow/office-files#make-an-excel-file). For a report in Word, see [Make a Word file](/workflow/office-files#make-a-word-file). For a PDF, see [Make a PDF](/workflow/pdf#make-a-pdf).

## An email

<div v-pre>

```yaml
# resources/mail.yaml
actionId: mail
component:
  name: email_send
  with:
    to: ann@example.com
    subject: "Sales of {{ formatDate(now(), 'D MMMM YYYY') }}"
    html: "{{ toTable(get('cities'), ['city', 'total'], 'html') }}"
```

</div>

To send it each morning, add a [schedule](/reference/workflow/listeners).

## Read next

- [Expression functions reference](/reference/expression-functions) - dates, numbers, lists, CSV and tables
- [Email](/workflow/resources/email) - the settings of your mail account
- [Items](/workflow/items) - ask a model something about each row
