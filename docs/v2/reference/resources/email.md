# Email components reference

This page lists every input and error. The [overview](/workflow/resources/email) shows a first example.

`email_send` sends over SMTP. `email_read` and `email_update` use IMAP, and so does `email_send` for a draft. They run on the Python standard library: they need [Python 3](/workflow/programs#python) and no packages.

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
| `EMAIL_PASSWORD` | `email_password` | The password, or the app password. Required without a sign-in |
| `EMAIL_SIGN_IN` | `email_sign_in` | The sign-in for Outlook and Microsoft 365. `kdeps secret sign-in` makes it (after 3.50.0) |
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
| `@outlook.com`, `@hotmail.com`, `@live.com`, `@msn.com` and those of other countries | `smtp-mail.outlook.com:587`, `outlook.office365.com` | None: [sign in](/workflow/outlook-mail) |
| A company at Microsoft 365 | `smtp.office365.com:587`, `outlook.office365.com` | None: [sign in](/workflow/outlook-mail) |
| Any other address | Set `SMTP_HOST` and `IMAP_HOST` | What your provider gives you |

For your own domain at Google, set `SMTP_HOST=smtp.gmail.com:465` and `IMAP_HOST=imap.gmail.com`.

Outlook.com and Microsoft 365 take no password for a mailbox. `kdeps secret sign-in me@outlook.com` signs in with your browser: [Use an Outlook or Microsoft 365 mailbox](/workflow/outlook-mail). kdeps 3.50.0 and older cannot open these mailboxes. `EMAIL_PASSWORD` and `email_password` win over a sign-in.

The connection is always encrypted: TLS on port 465 (SMTP) and 993 (IMAP), STARTTLS on any other port. kdeps does not send the password to a server that offers neither, unless it is on `localhost`.

## `email_send`

| Input | Type | Default | Description |
|---|---|---|---|
| `to` | string | required without `answer` | The address, or more than one with commas. `Ann <ann@example.com>` works too |
| `subject` | string | required without `answer` | The subject line |
| `text` | string | | The message as plain text |
| `html` | string | | The message as HTML. Give `text`, `html` or both |
| `cc`, `bcc` | string | | More addresses. The others do not see `bcc` |
| `reply_to` | string | | Where answers go, when it is not the sender |
| `from_name` | string | | The name next to the sender's address |
| `in_reply_to` | string | | The `message_id` of the email that this one answers |
| `answer` | object | | The email of `email_read` that this one answers, such as <span v-pre>`{{ input() }}`</span> in a run of `email_inbox`. It gives `to` (its `Reply-To` address, or else the sender), `subject` (with `Re:`) and `in_reply_to`. The inputs that you set win |
| `reply_all` | boolean | `false` | With `answer`: a copy goes to the other people of that email too |
| `draft` | boolean | `false` | Save the email in the Drafts folder of the mailbox and send nothing |
| `keep_copy` | boolean | `false` | Put a copy in the Sent folder. Gmail does that by itself |
| `attachments` | array | | Paths of files. An invitation of [`calendar_write`](/workflow/calendar#take-bookings-and-send-invitations) gets buttons to accept |

The output is `{message_id, to, refused}`. `refused` has each address that the server did not take, with its reason. The step fails when the server takes none. With `EMAIL_SAVE_TO` set, `saved` has the path of the file and nothing is sent. With `draft`, `draft` has the name of the folder. With `keep_copy`, `copy` has the name of the folder, or the error: the email is out then, so the step does not fail.

`answer`, `reply_all`, `draft` and `keep_copy` need a kdeps release after 3.50.0. In that release an email with `answer` or `in_reply_to` has the header `Auto-Submitted: auto-replied`, so that no program answers it. A draft does not have it, because a person sends it.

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
| `after` | string | | Only emails that came after this one, the oldest first: the `cursor` of an email, or a time (`2026-12-01T09:00:00Z`). After 3.50.0 |
| `folder` | string | `INBOX` | The folder. A wrong name is an error that lists the folders |
| `limit` | integer | `10` | How many emails at most, the newest first |
| `mark_read` | boolean | `false` | Mark the returned emails as read, at the time of the read. A step that fails later does not make them unread again. Without it, the mailbox does not change |
| `save_to` | string | | A folder for the attachments. Without it, you get their names only |
| `max_chars` | integer | `10000` | Cut each text after this many characters |

The output is a list. Each email has `id`, `from`, `from_name`, `to`, `cc`, `subject`, `date`, `text`, `message_id`, `in_reply_to`, `attachments` and `unread`. An email that is only HTML gives its text without the tags. With `save_to`, `attachments` has the paths of the files.

A kdeps release after 3.50.0 also gives these fields:

| Field | Meaning |
|---|---|
| `new_text` | The text without the older emails that a mail program puts below an answer |
| `automatic` | `true` for a newsletter, a notification, a bounce and an automatic answer. An email from a `no-reply` address with a person in `Reply-To`, such as the form of a website sends, is not automatic |
| `conversation` | The `message_id` of the first email of the conversation: the same for each email in it, so it is good for `loop.session` |
| `reply_to`, `references` | The addresses in `Reply-To`, and the ids of the emails before this one |
| `folder`, `cursor` | Where the email is, and its place for `after` |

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

## `email_update`

Needs a kdeps release after 3.50.0.

| Input | Type | Default | Description |
|---|---|---|---|
| `id` | string | required | The `id` of an email of `email_read`, or more than one with commas |
| `move_to` | string | | The folder to move the emails to. kdeps makes it when it is not there. `Archive`, `Trash`, `Junk`, `Drafts` and `Sent` find the folder that the mailbox has for it |
| `read` | boolean | | `true` marks the emails as read, `false` as unread |
| `flagged` | boolean | | `true` gives a flag (a star in Gmail), `false` takes it away |
| `folder` | string | `INBOX` | The folder that the emails are in now |

The output is `{ids, folder, changed}`. An email gets another `id` in its new folder. `email_update` deletes nothing.

<div v-pre>

```yaml
# resources/done.yaml
actionId: done
name: Put the email in the archive
component:
  name: email_update
  with:
    id: "{{ input('id') }}"
    move_to: Archive
    read: true
```

</div>

## The listener `email_inbox`

`listener: email_inbox` runs the workflow for each new email. It is a `poll:` of `email_read` each minute, and the event has the fields of `email_read`. It starts at the time of the first `kdeps run`, leaves out automatic emails, tries a failed run 3 times, and does not change the mailbox. [Answer emails](/workflow/answer-emails) shows it, and how to choose another folder or other emails. Needs a kdeps release after 3.50.0.

## With a model

A `chat:` gets the two as tools with `tools: {components: [email_read, email_send]}`, and an agent loop with `loop: {tools: [email_read, email_send]}`.

- A person approves each `email_send` of a model (tier T2). `kdeps approve` lists the calls that wait. A step that names the component sends without approval, in each mode but `read-only`, which refuses the step. To make a step wait for a person, give it [`approval:`](/reference/workflow/resources#approval).
- `email_read` is on tier T1, because the emails are private and the call can mark them as read. `email_update` is on tier T1 too: what it does can be undone.
- The text of an email comes from other people, and it can hold instructions for your model. Do not let one chat read emails and also use tools that can do harm.
- A model can attach any file that kdeps can read. Read the attachments in the question before you approve a call.

## Errors

| Error | What to do |
|---|---|
| `required environment variables are not set: set EMAIL_ADDRESS or the vault secret email_address` | Set the account |
| `refused the sign-in as you@gmail.com: ... (Gmail takes an app password ...)` | Make an app password, and set it as `EMAIL_PASSWORD` |
| `set SMTP_HOST to the SMTP server of example.com` | kdeps does not know the server of this address |
| `Microsoft takes no password for outlook.com mail` | [Sign in](/workflow/outlook-mail). 3.50.0 and older say `accepts no password`, and cannot do it |
| `offers no encryption, so kdeps does not send the password to it` | Use port 465 or 587 (SMTP), or 993 (IMAP) |
| `there is no folder Archive; the folders are: ...` | Use a name from the list |
| `no email with the id 12 in INBOX` | The email was moved or deleted. Or it is in another folder: set `folder` to its `folder` |
| `answer is not an email of email_read` | Give the whole email: <span v-pre>`{{ input() }}`</span>, or <span v-pre>`{{ get('mail')[0] }}`</span> after a step `mail` with `email_read` |

## See also

- [Answer emails](/workflow/answer-emails) - an agent for a mailbox
- [Use an Outlook or Microsoft 365 mailbox](/workflow/outlook-mail) - the sign-in, and its errors
- [Connectors](/reference/resources/connectors) - Slack, Telegram and other services
- [Input sources](/reference/workflow/input-sources) - the fields of `poll:` and `schedule:`
- [Approvals](/reference/workflow/resources) - ask a person before a step runs
