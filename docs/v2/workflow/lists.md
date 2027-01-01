# Lists of records

Most data that an agent works with is a list: the rows of a CSV file, the orders from an API, the results of a search. An agent has to cut a list into batches, get one field of each record, count how many records each city has, or say what the usual order is worth. kdeps does this in an expression, with no model and no script.

| You want | Write | Result |
|---|---|---|
| The numbers 1 to 5, or pages 0 to 100 in steps | [`range(5)`](#numbers-in-a-row), `range(0, 100, 25)` | `[1, 2, 3, 4, 5]`, `[0, 25, 50, 75, 100]` |
| Batches of 10 for an API with a limit | [`chunk(list, 10)`](#parts-of-a-list) | A list of lists |
| Each item with the one after it | [`window(list, 2)`](#parts-of-a-list) | `[[1, 2], [2, 3]]` |
| A list without its first items, or one item | [`drop(list, 2)`](#parts-of-a-list), `nth(list, -1)` | The other items, the last item |
| Two lists side by side | [`zip(names, prices)`](#lists-side-by-side), `transpose(rows)` | `[['tea', 3], ['milk', 2]]` |
| One field of each record | [`pluck(orders, 'total')`](#fields-of-records) | `[30, 12.5, 7.5]` |
| Records with only some fields | [`pick(orders, 'id', 'city')`](#fields-of-records), `omit(user, 'password')` | Smaller records |
| A record to look up by id | [`keyBy(orders, 'id')`](#fields-of-records) | `{'1': {...}, '2': {...}}` |
| How many of each | [`countBy(orders, 'city')`](#group-and-count) | `{Bergen: 1, Oslo: 2}` |
| The rows of each city, the rows in order | [`groupBy(orders, 'city')`](#group-and-count), `sortBy(orders, 'total', 'desc')` | An object of lists, a list |
| The record with the highest total | [`maxBy(orders, 'total')`](#group-and-count), `minBy` | One record |
| Each value one time | [`unique(list)`](#sets), `uniqBy(orders, 'city')` | A shorter list |
| No empty items | [`compact(list)`](#sets) | The list without `null`, `''` and `[]` |
| What two lists share, or not | [`intersection(a, b)`](#sets), `difference(a, b)`, `union(a, b)`, `without(list, value)` | A list |
| To know that a list has a value | [`includes(list, value)`](#sets) | `true` or `false` |
| A list with one more item | [`append(list, value)`](#sets), `prepend(list, value)` | A new list |
| Sum, highest, lowest, mean, median | [`sum(orders, 'total')`](#statistics), `max`, `min`, `mean`, `median` | A number |
| How far the numbers are apart | [`stddev(list)`](#statistics), `variance(list)`, `percentile(list, 90)` | A number |
| All the usual numbers at one time | [`stats(list)`](#statistics) | `{count, sum, min, max, mean, median, stddev}` |
| The value that is there the most | [`mode(list)`](#statistics) | A list of values |
| A total after each row, all numbers multiplied | [`runningTotal(list)`](#statistics), `product(list)` | `[1, 3, 6]`, `6` |

The name of a field is a text in quotes. It can have dots for a field in a field: `'customer.country'`. A list that is not there counts as an empty list, so a request without the field does not stop the run.

A value can go to one function after another with `|`: `get('orders') | pluck('city') | unique | len` is the number of cities.

## An example

This step takes the orders of a day as CSV and answers with a summary.

<div v-pre>

```yaml
# resources/summary.yaml
actionId: summary
before:
  - set('orders', fromCSV(get('csv')))
  - set('totals', pluck(orders, 'total'))
apiResponse:
  response:
    orders: "{{ count(orders) }}"
    revenue: "{{ sum(orders, 'total') }}"
    cities: "{{ countBy(orders, 'city') }}"
    best: "{{ maxBy(orders, 'total').id }}"
    usual: "{{ stats(totals).median }}"
    batches: "{{ chunk(pluck(orders, 'id'), 2) }}"
```

</div>

::: code-group

```bash [macOS or Linux]
curl -s localhost:16395/api/v1/summary -H "Authorization: Bearer $(kdeps config --token)" -H 'Content-Type: application/json' \
  -d '{"csv": "id,city,total\n1,Oslo,30\n2,Bergen,12.5\n3,Oslo,7.5"}'
```

```powershell [Windows (PowerShell)]
'{"csv": "id,city,total\n1,Oslo,30\n2,Bergen,12.5\n3,Oslo,7.5"}' | curl.exe -s localhost:16395/api/v1/summary `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

```json
{
  "batches": [[1, 2], [3]],
  "best": 1,
  "cities": {"Bergen": 1, "Oslo": 2},
  "orders": 3,
  "revenue": 50,
  "usual": 12.5
}
```

The functions that calculate read a number in a text, so a field of a form with the text `'12.5'` counts as 12.5.

## Numbers in a row

`range()` makes a list of numbers. The end is a part of the list.

```yaml
range(5)              # [1, 2, 3, 4, 5]
range(2, 6)           # [2, 3, 4, 5, 6]
range(0, 100, 25)     # [0, 25, 50, 75, 100]
range(3, 1)           # [3, 2, 1]
range(0, 1, 0.25)     # [0, 0.25, 0.5, 0.75, 1]
```

`1..5` is another way to write `range(1, 5)`. A step with `flow.items` runs one time for each number:

<div v-pre>

```yaml
actionId: pages
flow:
  items: ["{{ range(1, get('pages', 3)) }}"]
apiResponse:
  response:
    page: "{{ item }}"
```

</div>

A list of more than 100000 numbers is an error.

## Parts of a list

```yaml
chunk([1, 2, 3, 4, 5], 2)      # [[1, 2], [3, 4], [5]]
window([1, 2, 3, 4], 2)        # [[1, 2], [2, 3], [3, 4]]
window([1, 2, 3, 4], 2, 2)     # [[1, 2], [3, 4]]: each one starts 2 further
first([1, 2, 3], 2)            # [1, 2]
last([1, 2, 3], 2)             # [2, 3]
drop([1, 2, 3], 1)             # [2, 3]
nth([1, 2, 3], 0)              # 1
nth([1, 2, 3], -1)             # 3
nth([1, 2, 3], 7)              # null
```

`list[1:3]` gives the items at the places 1 and 2, and `list[-1]` the last item. `nth()` does not stop the run when the list is too short.

## Lists side by side

`zip()` puts item 1 of each list together, then item 2 of each. A list that is shorter than the longest gives `null`. `transpose()` does the same for a list of rows: the columns become rows.

```yaml
zip(['tea', 'milk'], [3, 2])               # [['tea', 3], ['milk', 2]]
fromPairs(zip(['tea', 'milk'], [3, 2]))    # {tea: 3, milk: 2}
transpose([[1, 2], [3, 4]])                # [[1, 3], [2, 4]]
```

## Fields of records

```yaml
pluck(orders, 'city')              # ['Oslo', 'Bergen', 'Oslo']
pluck(orders, 'customer.name')     # null for a record without the field
pick(orders, 'id', 'city')         # each record with only id and city
pick(user, ['name', 'email'])      # one record, the fields as a list
omit(user, 'password', 'token')    # the record without these fields
keyBy(orders, 'id')                # {'1': {...}, '2': {...}, '3': {...}}
keyBy(orders, 'id')['2'].city      # Bergen, also with the number 2
```

`pick()` and `omit()` take one record or a list of records. With `keyBy()`, the last record stays when two have the same value.

## Group and count

```yaml
countBy(['a', 'b', 'a'])            # {a: 2, b: 1}
countBy(orders, 'city')             # {Bergen: 1, Oslo: 2}
groupBy(orders, 'city')             # {Bergen: [...], Oslo: [...]}
sortBy(orders, 'total')             # the lowest total first
sortBy(orders, 'total', 'desc')     # the highest total first
sortBy(orders, ['city', 'total'])   # by city, and in one city by total
first(sortBy(orders, 'total', 'desc'), 3)   # the top 3
maxBy(orders, 'total')              # the record with the highest total
minBy(orders, 'total')              # the record with the lowest total
where(orders, 'city', 'Oslo')       # the records of Oslo
count(orders)                       # 3
count(orders, .total > 10)          # 2
```

`maxBy()` and `minBy()` give the record, and `max(orders, 'total')` and `min(orders, 'total')` the number. A record without a number in the field does not count. For a condition or a calculation, write a dot before the field: `filter(orders, .total > 10 && .city == 'Oslo')`, `sortBy(orders, .price * .qty)`.

## Sets

```yaml
unique([1, 1, 2, '1'])                  # [1, 2, '1']
uniqBy(orders, 'city')                  # the first record of each city
compact([1, null, '', 0, false, []])    # [1, 0, false]
without([1, 2, 3, 2], 2)                # [1, 3]
difference([1, 2, 3], [2, 5])           # [1, 3]
intersection([1, 2, 3], [2, 3, 5])      # [2, 3]
union([1, 2], [2, 3])                   # [1, 2, 3]
includes([1, 2, 3], 2)                  # true
append([1, 2], 3)                       # [1, 2, 3]
prepend([1, 2], 0)                      # [0, 1, 2]
```

The number 1 and 1.0 are the same value. The text `'1'` and the number 1 are not. Two records are the same when all their fields are. `compact()` keeps `0` and `false`, because they are values.

`includes()` also takes a text and a part of it, and a record and the name of a field. `list contains value` does the same in a condition.

No function changes the list that it gets: `append()` gives a new list, so store it: `set('seen', append(get('seen'), get('id')))`.

## Statistics

`sum`, `max`, `min`, `mean` and `median` take a list of numbers, or a list of records and the name of a field:

```yaml
sum([30, '12.5', 7.5])           # 50
sum(orders, 'total')             # 50
mean(orders, 'total')            # 16.6666666666667
median(orders, 'total')          # 12.5
max(orders, 'total')             # 30
```

The other functions take a list of numbers, so use `pluck()` for a field:

```yaml
stddev([2, 4, 4, 4, 5, 5, 7, 9])                  # 2.1380899352994
stddev([2, 4, 4, 4, 5, 5, 7, 9], 'population')    # 2
variance([1, 2, 3, 4])                            # 1.66666666666667
percentile([1, 2, 3, 4], 90)                      # 3.7
percentile(pluck(orders, 'total'), 50)            # 12.5, the median
mode([1, 2, 2, 3])                                # [2]
product([2, 3, 4])                                # 24
runningTotal([1, 2, 3.5])                         # [1, 3, 6.5]
stats(pluck(orders, 'total'))
# {count: 3, sum: 50, min: 7.5, max: 30, mean: 16.6666666666667, median: 12.5, stddev: 11.8145390656315}
```

- `stddev()` and `variance()` divide by the count less one, as for a sample of a larger group. This is what a spreadsheet does with `STDEV`. With `'population'` they divide by the count.
- `percentile()` takes a percentage from 0 to 100. A value between two numbers is on the line between them.
- `mode()` gives a list, because two values can be there as many times.
- An item without a value (`null`) does not count, and for `sum`, `max`, `min`, `mean` and `median` an empty text does not count too. A text that holds no number stops the run with an error that names the text.
- A list with no numbers gives 0 for `stddev`, `variance` and `percentile`, and `null` for the fields of `stats` other than `count` and `sum`.

## Names from other tools

`kdeps validate` gives the function of kdeps for about 400 names of other languages and libraries:

```text
an expression calls array_chunk(), which is not a function of kdeps; write chunk(list, 10)
an expression calls value_counts(), which is not a function of kdeps; write countBy(list), or countBy(list, 'field')
an expression calls partition(), which is not a function of kdeps; write filter(list, .paid) for the items that match, and filter(list, !.paid) for the others
```

## What is not there

- A function that changes a list in its place. Store the new list with `set()`.
- A function that takes a rule for each item, other than the ones of the [function reference](/reference/expression-functions#array-operations): `filter`, `map`, `find`, `count`, `sum`, `sortBy`, `groupBy`, `any`, `all`, `none` and `reduce`.
- Statistics for more than one list, such as a correlation. Use a [Python step](/workflow/resources/python) for these.

## See also

- [Combine and clean tables](/workflow/tables) for two lists that belong together, duplicates and totals
- [Make a report](/workflow/reports) for CSV text and tables
- [Expression functions reference](/reference/expression-functions#lists)
