---
title: Google Sheets
description: Read, add and change rows of a Google Sheet, start a run for each new answer of a Google Form, and read Google Docs and Slides by their link.
searchWords: google sheets spreadsheet gsheet google form forms responses answers new row append row update row service account key credentials google docs google slides google drive gspread zapier
---

# Google Sheets

An agent can read a Google Sheet, add and change rows, and start a run for each new row. This needs a kdeps release after 3.50.0.

| You want to | You need |
|---|---|
| Read a sheet that anyone with the link can open | The link |
| Read a private sheet | [A Google key](#get-a-key) |
| Add or change rows | [A Google key](#get-a-key) |

## Read a sheet

Copy the address of the sheet from your browser:

```yaml
# resources/orders.yaml
actionId: orders
component:
  name: google_sheet_read
  with:
    url: https://docs.google.com/spreadsheets/d/YOUR-SHEET/edit#gid=0
    columns: [customer, total, date]   # without it, all columns
```

`get('orders').rows` is the list, such as `[{"customer": "Ann", "total": 1250.5, "date": "2026-12-01"}]`. `columns`, `sheets` and `total` are there too.

- kdeps reads the sheet that is open in the address. To read another one, write its name: `sheet: Orders`.
- The first row with a value has the names of the columns. If they are in another row, set `headerRow: 3`.
- A date is text, such as `2026-12-01`. A formula gives its result.

For a public sheet, press **Share** in Google and choose **Anyone with the link**.

## Get a key

Google gives a program an account of its own, a service account. You share a sheet with its address, as you do with a person. The agent can open only the sheets that you share. This costs nothing, and you do it one time.

1. Open [console.cloud.google.com](https://console.cloud.google.com) and make a project.
2. Turn on the [Google Sheets API](https://console.cloud.google.com/apis/library/sheets.googleapis.com) for the project.
3. Go to **IAM & Admin** > **Service Accounts** > **Create service account**. Give it a name and press **Done**. It needs no role.
4. Click the address of the account. Go to **Keys** > **Add key** > **Create new key** > **JSON**. Your browser downloads a file.
5. Save the file in the [vault](/workflow/secrets). Run this in the folder of your project:

   ::: code-group

   ```bash [macOS or Linux]
   export KDEPS_VAULT_PASSWORD=...    # the password of the vault, or a new one
   kdeps secret set google_service_account < ~/Downloads/my-project-123abc.json
   ```

   ```powershell [Windows (PowerShell)]
   $env:KDEPS_VAULT_PASSWORD = "..."  # the password of the vault, or a new one
   Get-Content -Raw ~\Downloads\my-project-123abc.json | kdeps secret set google_service_account
   ```

   :::

6. kdeps prints an address such as `my-agent@my-project.iam.gserviceaccount.com`. In the sheet, press **Share** and add this address as an editor. If the agent only reads, a viewer is sufficient.

Then delete the file that you downloaded: who has it can open the same sheets.

In another terminal, `kdeps run` asks for the password of the vault. To start the agent in the background, set `KDEPS_VAULT_PASSWORD` first, as in step 5.

Without a vault, set `GOOGLE_SERVICE_ACCOUNT` to the path of the file or to its text. kdeps also reads the path in `GOOGLE_APPLICATION_CREDENTIALS`.

## Add or change rows

<div v-pre>

```yaml
# resources/save.yaml
actionId: save
component:
  name: google_sheet_write
  with:
    url: https://docs.google.com/spreadsheets/d/YOUR-SHEET/edit#gid=0
    rows:
      - customer: "{{ get('name') }}"
        total: "{{ get('total') }}"
        date: "2026-12-26"
```

</div>

| To do this | Write |
|---|---|
| Add rows at the end | `rows` |
| Change the row of invoice 12, or add it | `rows: [{invoice: 12, paid: true}]` and `key: invoice` |
| Replace all rows | `rows` and `replace: true`. Write all columns: a column that the new rows do not have goes away |
| Fill in single cells | `cells: {B2: Ann, B3: 4}` |
| Use another sheet, or add one | `sheet: Totals` |
| Write a formula | `{formula: "SUM(B2:B9)"}` as the value |

- The result has `sheet`, and the numbers `added` and `changed`.
- A text such as `2026-12-26` becomes a date. Text that starts with `=` stays text, so input from a visitor cannot become a formula.
- A new row gets the number formats of the row above it, and not its formulas.
- Google makes all changes of a step or none. To see who changed what, use **File** > **Version history** in the sheet.
- A name that is not a column is an error. To add a column, write its name in the first row of the sheet.
- kdeps does not make a new file. Make it in Google, share it, and give its address.

## Answer a Google Form

In the form, go to **Responses** and press **Link to Sheets** or **View in Sheets**. Share that sheet with the address of your key. This agent writes an answer next to each new question. Add a column with the name `Answer` to the sheet first.

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: form-answers
  version: "1.0.0"
  targetActionId: save
deploy:
  input:
    listen:
      - listener: google_sheet_rows
        with:
          url: https://docs.google.com/spreadsheets/d/YOUR-SHEET/edit#gid=0
```

```yaml
# resources/reply.yaml
actionId: reply
chat:
  model:
    name: ministral3
  context:
    prompt: "Answer this question of a customer in two sentences: {{ input('Your question') }}"
```

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [reply]
component:
  name: google_sheet_write
  with:
    url: https://docs.google.com/spreadsheets/d/YOUR-SHEET/edit#gid=0
    key: rowNumber
    rows:
      - rowNumber: "{{ input('rowNumber') }}"
        Answer: "{{ get('reply').message.content }}"
```

</div>

```bash
kdeps run --tick google_sheet_rows   # one run now, for the first row
kdeps run                            # a run for each new row
```

- The input of a run is the row: `input('Your question')` is the value in that column. `input('rowNumber')` is the number of the row in the sheet.
- kdeps looks each minute. The rows that are there at the first start do not run. A row that comes when the agent is off runs at the next start.
- kdeps knows a row by its number. If you sort the sheet or delete rows, a new row can have a number that kdeps knows, and it does not run. Add new rows at the end, as a form does.
- To write in the row of the run, use `key: rowNumber`. The step fails if the row is empty.

### Rows that people type

A person fills in a row cell by cell, and a run can start before the row is complete. Add a column `Ready` with a checkbox, and start a run when somebody checks it:

<div v-pre>

```yaml
# workflow.yaml (part)
deploy:
  input:
    listen:
      - id: ready
        when: "{{ .event.Ready }}"     # only rows with the check
        poll:
          tool: google_sheet_read
          every: 1m
          with:
            url: https://docs.google.com/spreadsheets/d/YOUR-SHEET/edit#gid=0
            rowNumber: true
          items: rows
          watch:
            id: rowNumber
            value: Ready
```

</div>

## Ask questions about a sheet

To let a model answer questions with SQL, save the rows in a file first. Then use the file as in [Ask questions about your tables](/workflow/ask-tables):

<div v-pre>

```yaml
# resources/copy.yaml
actionId: copy
flow:
  requires: [orders]                 # the step with google_sheet_read
component:
  name: sheet_write
  with:
    file_path: data/orders.xlsx
    rows: "{{ get('orders').rows }}"
```

</div>

A chat with a [`loop:`](/workflow/loop) has `google_sheet_read` and `google_sheet_write` as tools. Write the address of the sheet in its prompt.

## Read Google Docs and Slides

`load_document` takes the link of a Google Doc, a Slides file, a sheet or a file in Google Drive. Anyone with the link must have access: it does not use your key.

```yaml
# resources/plan.yaml
actionId: plan
component:
  name: load_document
  with:
    source: https://docs.google.com/document/d/YOUR-DOCUMENT/edit
```

## When it does not work

| kdeps says | What to do |
|---|---|
| `this Google Sheet is private` | Share it with **Anyone with the link**, or [get a key](#get-a-key) |
| `the key may not do this` | Share the sheet with the address in the message. To write, the address must be an editor |
| `turn on the Google Sheets API` | Open the link in the message, press **Enable**, and wait some minutes |
| `google refused the key` | The key is deleted or has ended. Make a new one |
| `this is an Excel file in Google Drive` | In the sheet, choose **File** > **Save as Google Sheets**, and use the new address |
| `google takes only some calls in a minute` | Write all rows in one step, and not one step for each row |
| Google does not let you create a key | A company can turn off keys for service accounts. Ask your administrator |
| Google does not let you share with the address | A company can block people from outside. Ask your administrator to let the address in |

## Read next

- [Combine and clean tables](/workflow/tables) - two tables together, duplicates, totals
- [Excel, Word and PowerPoint files](/workflow/office-files) - the same for files on your computer
- [Watch for changes](/workflow/watch) - the other ways to start a run
- [Keep an agent running](/deploy/keep-running) - start the agent with the computer
