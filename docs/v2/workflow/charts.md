# Charts and graphs

Numbers are easier to see than to read. kdeps draws a chart from the numbers of a step: a bar, line, area, pie or scatter chart, with a title, a legend and axes. You need no Python and no other program for this.

The function `chart({...})` gives the chart as SVG text, which a browser shows as a picture.

![A bar chart of sales and cost for three months](/charts/chart-bar.svg)

## A chart as the answer of a route

This agent reads a CSV file and answers with a chart.

```
month,sales,cost
Jan,1200,800
Feb,1500,950
Mar,900,700
```

<div v-pre>

```yaml
# resources/chart.yaml
actionId: chart
before:
  - set('rows', fromCSV(file('data/sales.csv')))
apiResponse:
  headers:
    Content-Type: image/svg+xml
  response: "{{ chart({type: 'bar', title: 'Sales and cost', rows: get('rows'), x: 'month', y: ['sales', 'cost']}) }}"
```

</div>

`rows` is a list of rows, such as the rows of `fromCSV`, of a SQL step or of `sheet_read`. `x` names the column of the labels, and `y` names the columns of the numbers. With no `y`, the chart shows every other column that has numbers. A number can be text, such as `"1,200"`, `"$5"` or `"40%"`.

A browser that opens the route shows the chart. A run in the terminal prints it, so this writes the chart to a file:

```bash
kdeps run workflow.yaml > sales.svg
```

### Show the chart in a web page

A page shows the chart with an `<img>` element that names the route:

```html
<img src="/api/v1/chart" alt="Sales and cost for each month">
```

A browser sends no token for a picture. So the route of the chart must be open to all, with `public: true`:

```yaml
# workflow.yaml
deploy:
  apiServer:
    routes:
      - path: /api/v1/chart
        methods: [GET]
        public: true     # a browser loads a picture with no token
```

Do this only for a chart that everyone may see. See [public routes](/reference/security#public-routes).

## The numbers

There are two ways to give the numbers. The first is `rows` with `x` and `y`, as above. The second is `labels` with `series`, when you have the numbers as lists:

<div v-pre>

```yaml
response: "{{ chart({type: 'line', title: 'Visitors', show_values: true,
  labels: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'],
  series: [{name: 'Web', values: [310, 420, 380, 510, 470, 220, 190]},
           {name: 'App', values: [120, 150, 170, 160, 210, 260, 240]}]}) }}"
```

</div>

![A line chart of visitors for each day of a week](/charts/chart-line.svg)

Each series needs one value for each label. A value that is missing is `nil`: a line has a gap there, and a bar is left out. For one row of numbers, `values: [3, 5, 8]` is shorter than `series`.

## The types of chart

| `type` | Use it for | Notes |
|---|---|---|
| `bar` (default) | Amounts next to each other: sales for each month | `stacked: true` puts the series on top of each other. `horizontal: true` lays the bars down, which has room for long names |
| `line` | A value over time | A line with many points shows one label in a few |
| `area` | A value over time, with the area below the line filled | `stacked: true` shows the total of the series |
| `pie` | The parts of a total | One series, with no negative values. The names show the share of each part. With more than 12 parts, the smallest go into one part with the name Other |
| `scatter` | Two numbers for each point: height and weight | Each series has `points: [[150, 50], [172, 70]]`. With `rows`, `x` names a column of numbers |

![Lying bars with the names of four customers](/charts/chart-across.svg)

![A pie chart of orders in four regions](/charts/chart-pie.svg)

## The settings

| Setting | What it does |
|---|---|
| `type` | `bar`, `line`, `area`, `pie` or `scatter` |
| `title` | The title above the chart |
| `labels`, `series`, `values` | The numbers as lists. See [The numbers](#the-numbers) |
| `rows`, `x`, `y` | The numbers as rows, and the names of the columns |
| `x_label`, `y_label` | The text under the horizontal axis and next to the vertical axis, such as the unit |
| `stacked` | For `bar` and `area`: the series on top of each other |
| `horizontal` | For `bar`: bars that lie, with the labels at the left |
| `show_values` | Write the number at each bar, point or part |
| `width`, `height` | The size in pixels, from 200 to 4000. Default: 800 by 450 |
| `colors` | A colour for each series or part, such as `['#2563eb', '#f59e0b']` |
| `min`, `max` | The lowest and highest number of the value axis. Without them, kdeps chooses round numbers, and bars start at 0 |

The value axis has round numbers. Large numbers are short: `1.5M` for 1,500,000 and `2B` for 2,000,000,000.

## What to know

- A title, a label or a name can be text from a model or a user. `chart` writes it as text, so it cannot add an element or a script to the SVG.
- A setting with a wrong name is an error that lists the settings. So is a series with too few values, and a column that the rows do not have.
- The most is 24 series and 20,000 values.
- An SVG chart uses the font of the device that shows it. The widths are for a common sans-serif font, so a long label can be a little wider or narrower than its room.
- `kdeps validate` knows `plot()`, `barChart()` and other names from other languages, and names `chart()` for them.
