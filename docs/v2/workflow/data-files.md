# JSON, XML, YAML and other data files

Programs send data as files: an invoice as XML, the export of an app as JSON, a log as JSON lines, settings as YAML or TOML. A step can read such a file into values, take from it what it needs, and write values back as such a file. A model has [tools](#tools-for-a-model) to look into a large file and to write one. You need no Python for this.

| File | Read it with | Write it with |
|---|---|---|
| JSON (`.json`) | `fromJSON(text)` | `json(value)`, or `json(value, 2)` with line breaks |
| JSON lines (`.jsonl`, `.ndjson`): a JSON value on each line | `fromJSONL(text)` | `toJSONL(rows)` |
| XML (`.xml`) | `fromXML(text)` | `toXML(value)` |
| YAML (`.yaml`, `.yml`) | `fromYAML(text)` | `toYAML(value)` |
| TOML (`.toml`) | `fromTOML(text)` | `toTOML(value)` |
| CSV (`.csv`) | `fromCSV(text)` | `toCSV(rows)`: see [Make a report](/workflow/reports) |

The text comes from where your agent gets it: `input('fileContent')` for `kdeps run --file`, the body of a request, or the answer of a service. A model that gets the file in `files:` reads the text as it is, and needs none of this.

## Take values from an XML file

This agent reads an invoice in XML and gives its number, its lines and its total.

```xml
<Invoice xmlns="urn:invoice" xmlns:cbc="urn:cbc">
  <cbc:ID>INV-12</cbc:ID>
  <InvoiceLine>
    <Amount currency="EUR">79.00</Amount>
    <Item><Name>Helmet</Name></Item>
  </InvoiceLine>
  <InvoiceLine>
    <Amount currency="EUR">12.00</Amount>
    <Item><Name>Lamp</Name></Item>
  </InvoiceLine>
</Invoice>
```

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: invoice-total
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - |
        set('invoice', fromXML(input('fileContent'), {lists: ['InvoiceLine'], attributes: false}).Invoice)
    apiResponse:
      response:
        number: "{{ get('invoice').ID }}"
        lines: "{{ len(get('invoice').InvoiceLine) }}"
        total: "{{ sum(get('invoice').InvoiceLine, float(.Amount)) }}"
        names: "{{ safe(get('invoice'), 'InvoiceLine[*].Item.Name') }}"
```

</div>

```bash
kdeps run workflow.yaml --file invoice.xml
```

```json
{
  "lines": 2,
  "names": ["Helmet", "Lamp"],
  "number": "INV-12",
  "total": 91
}
```

`fromXML` gives an object with the root element as its one field. The rules are:

| In the XML | In the value |
|---|---|
| An element with only text: `<ID>INV-12</ID>` | The text: `"INV-12"` |
| An element with elements in it | An object with a field for each element |
| An element that is there more than once | A list |
| An attribute: `currency="EUR"` | A field whose name starts with `@`: `"@currency": "EUR"` |
| The text of an element that also has attributes | The field `#text`: `{"@currency": "EUR", "#text": "79.00"}` |
| A prefix: `cbc:ID` | Left out: `ID`. The `xmlns` attributes are left out too. |

Two options make the value easier to use:

- **`lists`** names the elements that are always a list. Without it, an invoice with one line gives an object for `InvoiceLine`, and an invoice with two lines gives a list. With `lists: ['InvoiceLine']` you get a list each time.
- **`attributes: false`** leaves the attributes out. Then `Amount` is the text `"79.00"` and not an object. With the attributes, write `.Amount['#text']` and `.Amount['@currency']`.

Every value in XML is a text. Write `float(.Amount)` or `int(.Quantity)` to calculate with one.

## Read a path that may not be there

`safe(value, path)` gives the value at a path, or nothing when a part of the path is missing. A step does not fail on a file that lacks a field.

```yaml
safe(get('data'), 'orders[0].customer.name')    # the first order
safe(get('data'), 'orders[-1].customer.name')   # the last order
safe(get('data'), 'orders[*].total')            # the total of every order, as a list
safe(get('data'), '["full.name"]')              # a name with a dot in it
```

## Read a log in JSON lines

A file in JSON lines has a JSON value on each line. `fromJSON` does not read it, because the file as a whole is not JSON. `fromJSONL` gives a list with a value for each line.

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: log-errors
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('errors', filter(fromJSONL(input('fileContent')), .level == 'error'))
    apiResponse:
      response:
        count: "{{ len(get('errors')) }}"
        table: "{{ toTable(get('errors'), ['ts', 'host', 'msg']) }}"
```

</div>

```bash
kdeps run workflow.yaml --file events.jsonl
```

## Write a file

Each `to` function gives text. Write it to a file, send it in an answer or give it to a service.

<div v-pre>

```yaml
# resources/save.yaml
actionId: save
component:
  name: write_file
  with:
    file_path: out/orders.yaml
    content: "{{ toYAML(get('orders')) }}"
```

</div>

To answer a request with XML, set the `Content-Type`. Then kdeps sends the text as it is. This API takes an order in XML and answers in XML. The body of the request is in `request.rawBody`:

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: xml-orders
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
      - {path: /order, methods: [POST]}
resources:
  - actionId: answer
    before:
      - |
        set('order', fromXML(request.rawBody, {lists: ['item'], attributes: false}).order)
    apiResponse:
      headers:
        Content-Type: application/xml
      response: "{{ toXML({reply: {'@id': get('order').id, status: 'received', items: len(get('order').item)}}, {declaration: true}) }}"
```

</div>

::: code-group

```bash [macOS or Linux]
curl -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/xml" \
  --data '<order><id>12</id><item>Helmet</item><item>Lamp</item></order>' http://localhost:16395/order
```

```powershell [Windows (PowerShell)]
curl.exe -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/xml" `
  --data '<order><id>12</id><item>Helmet</item><item>Lamp</item></order>' http://localhost:16395/order
```

:::

```xml
<?xml version="1.0" encoding="UTF-8"?>
<reply id="12">
  <items>2</items>
  <status>received</status>
</reply>
```

`toXML` reads a value by the rules of `fromXML`: a field that starts with `@` is an attribute, `#text` is the text, and a list writes its element once for each item. The elements of an object come in alphabetical order. Where the order counts, name the elements that come first: `toXML(value, {order: ['ID', 'IssueDate', 'InvoiceLine']})`. An order holds for every element with those names in it.

## Change the format of a file

Read with one function and write with another:

```bash
kdeps run workflow.yaml --file settings.toml
```

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
apiResponse:
  response:
    yaml: "{{ toYAML(fromTOML(input('fileContent'))) }}"
```

</div>

## A document for each record

For a search over the records of a data file, [`load_document`](/workflow/resources/loader) gives one document for each record. Each one can go into an [embedding index](/workflow/resources/embedding) or a chat on its own, as the rows of a CSV file or an Excel sheet do.

A file in JSON lines (`.jsonl`, `.ndjson`) gives a document for each line. For a JSON, XML, YAML or TOML file, `records` says where the records are:

<div v-pre>

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    source: data/orders.json
    records: orders
```

</div>

With this file:

```json
{"shop": "Bike Parts", "orders": [
  {"id": 1, "customer": {"name": "Ann"}, "lines": [{"sku": "H1", "qty": 2}]},
  {"id": 2, "customer": {"name": "Bob"}, "lines": []}
]}
```

the step gives two documents. The first one is:

```text
customer.name: Ann
id: 1
lines[0].qty: 2
lines[0].sku: H1
```

`metadata.row` has the number of the record. `columns: [id, customer]` keeps only those fields of each record.

`records` is a path as in `safe()`: `orders`, `data.items`, or `Invoice.InvoiceLine` for the lines of an XML invoice. For XML, the text of an element has the name of the element, and an attribute is a field of it: `Amount: 79.00` and `Amount.currency: EUR`. For a file whose top is the list, write `records: .`

Without `records`, a JSON, XML, YAML or TOML file is one document with the text of the file, as before.

## Tools for a model

In an [agent loop](/workflow/agent-loop/), the model has two tools for data files. They are always on.

**`data_read`** reads a JSON, JSON lines, XML, YAML or TOML file as data. A model that reads a large file as text fills its context with it. With `data_read` it looks first and then takes the part that it needs:

1. Without a `path`, the tool gives the file, or for a large file an outline: the fields at the top, how many items each list has, and what the first item looks like.
2. With a `path`, such as `orders[0].customer` or `orders[*].total`, it gives the value at that place.
3. A list comes 20 items at a time. `offset` gives the next ones, and `limit` changes how many.

```json
{
  "format": "json",
  "type": "object",
  "outline": {
    "shop": "Bike Parts",
    "orders": {"list of": 12000, "first item": "object with 4 fields: customer, id, lines, total"}
  },
  "note": "The value is too large for one answer, so this is an outline of it. Read a part with path, such as path: orders"
}
```

**`data_write`** writes a value as a JSON, JSON lines, XML, YAML or TOML file. The end of the file name chooses the format, and the file is always valid in that format. With `append`, rows go at the end of a `.jsonl` file.

A step can call both as components:

<div v-pre>

```yaml
# resources/first-order.yaml
actionId: firstOrder
component:
  name: data_read
  with:
    file_path: data/orders.json
    path: orders[0]
```

</div>

<div v-pre>

```yaml
# resources/save.yaml
actionId: save
component:
  name: data_write
  with:
    file_path: out/settings.toml
    data:
      server:
        port: 8080
```

</div>

The value of the first step is in `get('firstOrder').value`. In a step, the functions on this page do the same with less to write. The tools are for a model, and for a file that is too large to keep in a value.

## What to know

- A file that the function cannot read stops the step with an error that names the line: `fromJSONL: line 3 is not JSON`. Only `fromJSON` gives nothing for a text that is not JSON.
- A date in YAML or TOML is a text, as it is written in the file: `2026-12-01`.
- A YAML file with more than one document, with `---` between them, gives a list of the documents.
- TOML has no value for "nothing", so `toTOML` leaves out a field without a value.
- Comments and the order of the fields of a file are not kept when you read it and write it again.

## See also

- [Expression functions](/reference/expression-functions#data-files) - every function and option
- [`load_document` reference](/reference/resources/loader) - every input and type
- [Compare two versions](/workflow/compare) - the fields that changed between two data files
- [Make a report](/workflow/reports) - CSV files and tables
- [Excel, Word and PowerPoint files](/workflow/office-files)
