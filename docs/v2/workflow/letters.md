# Letters and emails to a list

A reminder for each open invoice. A certificate for each student. An invitation to all members. The text is the same for everybody, and the name, the amount and the date differ. An agent can write one text for each row of a list, make it a PDF or a Word file, and send it.

| You want | Use |
|---|---|
| Read the list from a CSV or an Excel file | [`sheet_read`](#read-the-list) |
| Put the values of a person in a text | [`fill(text, person)`](#fill-in-a-text) |
| A PDF or a Word file for each person | [`pdf_write`](#a-file-for-each-person), [`word_write`](#a-file-for-each-person) |
| An email to each person | [`email_send`](#an-email-to-each-person) |
| See the emails before they go out | [`EMAIL_SAVE_TO=out/emails`](#look-before-you-send) |
| Send no email two times | [A saved value for each address](#send-each-email-one-time) |

## Read the list

```csv
Name,Email,Amount,Due
Ann de Vries,ann@example.com,1200.5,2027-01-15
"Bob, Jr.",bob@example.com,80,2027-01-20
```

`sheet_read` reads a CSV file, an Excel file and an OpenDocument file. Each row becomes a record, and the first row has the names. The `after:` line writes the amount and the date as a person reads them:

<div v-pre>

```yaml
# resources/people.yaml
actionId: people
component:
  name: sheet_read
  with:
    file_path: data/people.csv
after:
  - "set('people', map(output('people').rows, merge(#, {Amount: formatMoney(.Amount, 'EUR'), Due: formatDate(.Due, 'D MMMM YYYY')})))"
```

</div>

A list from a [database](/workflow/databases) or an API works in the same way: it is also a list of records.

## Fill in a text

Write the letter in a file of its own, here `templates/letter.md`, with a name in double braces where a value must come:

<div v-pre>

```markdown
Dear {{Name}},

You have an open invoice of **{{Amount}}**. Please pay before {{Due}}.
```

`fill(file('templates/letter.md'), item)` gives the text for one person.

| In the text | Gets |
|---|---|
| `{{Name}}`, `{{First name}}` | The value with that name |
| `{{client.city}}` | The value `city` in `client` |
| `{{items.price}}` | The line again for each item of the list `items`, for the rows of a table |

</div>

- A name without a value is an error that lists the names that there are. No letter goes out with an empty name. An empty cell of the list is a value: it gives an empty place.
- The rules are those of a [Word template](/workflow/office-files#fill-in-a-word-template), so you can start with a text and go to Word later.
- For a text that a model writes for each person, use `chat:` in the step with `items:`.

## A file for each person

[`items:`](/workflow/items) runs a step one time for each record of the list, and `item` is the record:

<div v-pre>

```yaml
# resources/letter.yaml
actionId: letter
flow:
  requires: [people]
  items: ["{{ get('people') }}"]
component:
  name: pdf_write
  with:
    file_path: "out/{{ get('index') + 1 }}-{{ slug(item.Name) }}.pdf"
    content: "{{ fill(file('templates/letter.md'), item) }}"
```

</div>

Keep `get('index')` in the name of the file. Two people can have the same name, and the second letter would replace the first one. kdeps gives a warning when two items write to the same file.

For a letter with your own logo and fonts, make a [Word template](/workflow/office-files#fill-in-a-word-template):

<div v-pre>

```yaml
# resources/letter.yaml, with Word
component:
  name: word_write
  with:
    template: templates/letter.docx
    file_path: "out/{{ get('index') + 1 }}-{{ slug(item.Name) }}.docx"
    values: "{{ item }}"
```

</div>

To print all PDF files at one time, join them with [`pdf_pages`](/workflow/pdf). To download them as one file, use [`archive_write`](/workflow/zip-and-email).

## An email to each person

<div v-pre>

```yaml
# resources/mail.yaml
actionId: mail
flow:
  requires: [letter]
  items: ["{{ get('people') }}"]
validations:
  skip:
    - "!parseEmail(item.Email).valid"
    - get('sent-' + item.Email, 'saved') == true
component:
  name: email_send
  with:
    to: "{{ item.Email }}"
    subject: Your open invoice
    text: "{{ fill(file('templates/letter.md'), item) }}"
    attachments: ["out/{{ get('index') + 1 }}-{{ slug(item.Name) }}.pdf"]
after:
  - set('sent-' + item.Email, output('mail').saved == nil, 'saved')
```

</div>

[Email](/workflow/resources/email) says how to set your account.

- The first line of `skip:` leaves out a row with no address or a wrong one. Without it, the step stops at that row, and the people before it have their email already.
- The log says which rows were left out: `Items left out by validations.skip ... count: 1 of: 3 items: "3"`.
- Do not put more than one person in `to`: each one sees the addresses of the others.
- A mail provider has a limit for each day. Gmail stops at some hundreds of emails. For a newsletter, use a mail service.

### Send each email one time

The second line of `skip:` and the `after:` line keep a saved value for each address. When a run stops halfway, start it again: it sends only the emails that did not go out. For another letter to the same people, put the name of the letter in the key: `'sent-january-' + item.Email`.

### Look before you send

Set `EMAIL_SAVE_TO` to a folder. `email_send` then writes each email to a file in that folder and sends nothing:

::: code-group

```bash [macOS or Linux]
EMAIL_SAVE_TO=out/emails kdeps run
```

```powershell [Windows (PowerShell)]
$env:EMAIL_SAVE_TO = "out/emails"
kdeps run
```

:::

Open an `.eml` file in your mail program to see the email as the reader gets it, with its attachments. The result of the step has the path in `saved`, so the `after:` line above does not count the email as sent. `EMAIL_SAVE_TO` works for each agent that sends email, also for one in [staging](/workflow/teams).

## A report at the end

<div v-pre>

```yaml
# resources/report.yaml
actionId: report
flow:
  requires: [mail]
apiResponse:
  response:
    sent: "{{ len(get('mail')) }}"
    noAddress: "{{ pluck(filter(get('people'), !parseEmail(.Email).valid), 'Name') }}"
```

</div>

## See also

- [Answer emails](/workflow/answer-emails) - when people write back
- [Items iteration](/workflow/items): more on `items:`, also for items at the same time
- [Money, units and durations](/workflow/amounts) and [Deadlines](/workflow/deadlines): amounts and dates in a letter
- [Contact details](/workflow/contact-details): `parseEmail` and the lines of an address
- [Approvals](/workflow/approvals): ask a person before the emails go out
