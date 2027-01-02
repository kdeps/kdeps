# Email components reference

This page lists every input and error. The [overview](/workflow/resources/email) shows a first example.

`email_send` sends over SMTP, and `email_read` reads over IMAP. Both run on the Python standard library: they need [Python 3](/workflow/programs#python) and no packages.

```d2
direction: right
read: "email_read" {shape: oval}
send: "email_send" {shape: oval}
env: "EMAIL_ADDRESS\nEMAIL_PASSWORD"
imap: "IMAP server"
smtp: "SMTP server"
env -> read
env -> send
imap -> read: "a list of emails"
send -> smtp: "one email"
```

## The account

| Variable | Vault secret | Meaning |
|---|---|---|
| `EMAIL_ADDRESS` | `email_address` | The address of the mailbox. It is the sender of each email. Required |
| `EMAIL_PASSWORD` | `email_password` | The password, or the app password. Required |
| `EMAIL_USERNAME` | | The name to sign in with, when it is not the address (`apikey` for some mail services) |
| `SMTP_HOST`, `SMTP_PORT` | | The server that sends. The host can hold the port: `mail.example.com:465` |
| `IMAP_HOST`, `IMAP_PORT` | | The server that has the mailbox |
| `EMAIL_SAVE_TO` | | A folder. `email_send` writes each email there as an `.eml` file and sends nothing: [look before you send](/workflow/letters#look-before-you-send) |

kdeps knows the servers of these addresses:

| Address | Servers | Password |
|---|---|---|
| `@gmail.com` | `smtp.gmail.com:465`, `imap.gmail.com` | An [app password](https://myaccount.google.com/apppasswords). The account needs 2-step verification |
| `@icloud.com`, `@me.com`, `@mac.com` | `smtp.mail.me.com:587`, `imap.mail.me.com` | An app-specific password, from [account.apple.com](https://account.apple.com) |
| `@yahoo.com` | `smtp.mail.yahoo.com:465`, `imap.mail.yahoo.com` | An app password |
| `@fastmail.com` | `smtp.fastmail.com:465`, `imap.fastmail.com` | An app password |
| Any other address | Set `SMTP_HOST` and `IMAP_HOST` | What your provider gives you |

For your own domain at Google, set `SMTP_HOST=smtp.gmail.com:465` and `IMAP_HOST=imap.gmail.com`.

Outlook.com and Microsoft 365 take no password for a mailbox, only OAuth sign-in, which these components do not have.

The connection is always encrypted: TLS on port 465 (SMTP) and 993 (IMAP), STARTTLS on any other port. kdeps does not send the password to a server that offers neither, unless it is on `localhost`.

## `email_send`

| Input | Type | Default | Description |
|---|---|---|---|
| `to` | string | required | The address, or more than one with commas. `Ann <ann@example.com>` works too |
| `subject` | string | required | The subject line |
| `text` | string | | The message as plain text |
| `html` | string | | The message as HTML. Give `text`, `html` or both |
| `cc`, `bcc` | string | | More addresses. The others do not see `bcc` |
| `reply_to` | string | | Where answers go, when it is not the sender |
| `from_name` | string | | The name next to the sender's address |
| `in_reply_to` | string | | The `message_id` of the email that this one answers |
| `attachments` | array | | Paths of files. An invitation of [`calendar_write`](/workflow/calendar#take-bookings-and-send-invitations) gets buttons to accept |

The output is `{message_id, to, refused}`. `refused` has each address that the server did not take, with its reason. The step fails when the server takes none. With `EMAIL_SAVE_TO` set, `saved` has the path of the file and nothing is sent.

<div v-pre>

```yaml
# resources/invoice.yaml
actionId: invoice
name: Send the invoice
component:
  name: email_send
  with:
    to: "{{ get('email') }}"
    subject: Your invoice
    html: "<p>Thank you for your order.</p>"
    attachments: [data/invoice.pdf]
```

</div>

## `email_read`

| Input | Type | Default | Description |
|---|---|---|---|
| `unread` | boolean | `false` | Only emails that nobody has read |
| `from`, `subject` | string | | Only emails with this text in the sender or the subject |
| `since` | string | | A date (`2026-12-01`) or a number of days (`7d`) |
| `folder` | string | `INBOX` | The folder. A wrong name is an error that lists the folders |
| `limit` | integer | `10` | How many emails at most, the newest first |
| `mark_read` | boolean | `false` | Mark the returned emails as read, at the time of the read. A step that fails later does not make them unread again. Without it, the mailbox does not change |
| `save_to` | string | | A folder for the attachments. Without it, you get their names only |
| `max_chars` | integer | `10000` | Cut each text after this many characters |

The output is a list. Each email has `id`, `from`, `from_name`, `to`, `cc`, `subject`, `date`, `text`, `message_id`, `in_reply_to`, `attachments` and `unread`. An email that is only HTML gives its text without the tags. With `save_to`, `attachments` has the paths of the files.

<div v-pre>

```yaml
# resources/invoices.yaml
actionId: invoices
name: Invoices of this week
component:
  name: email_read
  with:
    subject: invoice
    since: 7d
    save_to: data/invoices
```

</div>

## With a model

A `chat:` gets the two as tools with `tools: {components: [email_read, email_send]}`, and an agent loop with `loop: {tools: [email_read, email_send]}`.

- A person approves each `email_send` of a model (tier T2). `kdeps approve` lists the calls that wait. A step that names the component sends without approval, in each mode but `read-only`, which refuses the step. To make a step wait for a person, give it [`approval:`](/reference/workflow/resources#approval).
- `email_read` is on tier T1, because the emails are private and the call can mark them as read.
- The text of an email comes from other people, and it can hold instructions for your model. Do not let one chat read emails and also use tools that can do harm.
- A model can attach any file that kdeps can read. Read the attachments in the question before you approve a call.

## Errors

| Error | What to do |
|---|---|
| `required environment variables are not set: set EMAIL_ADDRESS or the vault secret email_address` | Set the account |
| `refused the sign-in as you@gmail.com: ... (Gmail takes an app password ...)` | Make an app password, and set it as `EMAIL_PASSWORD` |
| `set SMTP_HOST to the SMTP server of example.com` | kdeps does not know the server of this address |
| `Microsoft accepts no password for outlook.com mail` | Use an address of a different provider |
| `offers no encryption, so kdeps does not send the password to it` | Use port 465 or 587 (SMTP), or 993 (IMAP) |
| `there is no folder Archive; the folders are: ...` | Use a name from the list |

## See also

- [Connectors](/reference/resources/connectors) - Slack, Telegram and other services
- [Input sources](/reference/workflow/input-sources) - the fields of `poll:` and `schedule:`
- [Approvals](/reference/workflow/resources) - ask a person before a step runs
