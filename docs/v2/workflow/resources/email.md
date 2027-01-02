---
searchWords: send email mail smtp imap gmail outlook inbox
---

# Email components

Three kdeps components work with a mailbox. `email_send` sends an email, or saves it as a draft. `email_read` reads emails as a list. `email_update` moves an email to a folder, or marks it as read (after 3.50.0). They sign in with one address and its password.

**Needs:** [Python 3](/workflow/programs#python) on the computer that runs kdeps.

## Set the account

Give kdeps the address and the password one time. Use the vault, or a `.env` file in the project folder:

```bash
kdeps secret set email_address      # the address that sends, such as you@gmail.com
kdeps secret set email_password     # Gmail, iCloud, Yahoo, Fastmail: an app password
```

```bash
# .env
EMAIL_ADDRESS=you@gmail.com
EMAIL_PASSWORD=abcd efgh ijkl mnop
```

kdeps knows the mail servers of Gmail, iCloud, Yahoo and Fastmail. For an address of a different provider, add the servers that the provider names:

```bash
# .env
SMTP_HOST=mail.example.com:465      # the server that sends
IMAP_HOST=mail.example.com          # the server that has the mailbox
```

Outlook, Hotmail and Microsoft 365 take no password. Sign in one time with your browser (after 3.50.0): [Use an Outlook or Microsoft 365 mailbox](/workflow/outlook-mail).

## Send an email

```bash
kdeps add email_send mail
```

The command writes `resources/mail.yaml` with each input as a line to fill in. It also adds `mail` to the `requires:` list of the last step, so the email goes out before the reply. Fill in `to`, `subject`, and `text` or `html`:

<div v-pre>

```yaml
# resources/mail.yaml
actionId: mail
name: Send the report
flow:
  requires: [llm]               # the step that this email reads
component:
  name: email_send
  with:
    to: ann@example.com, bob@example.com
    subject: "Report for {{ get('name') }}"
    text: "{{ get('llm').message.content }}"
```

</div>

An email that is sent cannot be taken back. While you try the project, send to your own address, or let kdeps write the emails to a folder and send nothing:

::: code-group

```bash [macOS or Linux]
EMAIL_SAVE_TO=out/emails kdeps run
```

```powershell [Windows (PowerShell)]
$env:EMAIL_SAVE_TO = "out/emails"
kdeps run
```

:::

Each email is an `.eml` file that a mail program opens. kdeps still asks for the account at the start. While nothing is sent, any address and password are good, such as `EMAIL_ADDRESS=me@example.com` and `EMAIL_PASSWORD=none` in `.env`. To send an email to each person in a list, see [Letters and emails to a list](/workflow/letters).

## Read the result

The step returns the id of the email and the addresses that it went to. A later step reads them:

```yaml
# resources/response.yaml
flow:
  requires: [mail]
apiResponse:
  response:
    sent: get('mail').to               # ["ann@example.com", "bob@example.com"]
    id: get('mail').message_id         # <1798...@gmail.com>
    refused: get('mail').refused       # the addresses that the server refused: {} if none
```

If the account is not set, the sign-in fails or the server refuses each address, the step fails and the error says why. [Errors](/reference/resources/email#errors) has each message and what to do.

## Sort or answer each new email {#answer-each-new-email}

To move each new email to a folder, use the ready-made agent of [Sort your email](/workflow/sort-email). The project below answers each one.

`kdeps new my-mail --template email-bot` makes an agent that writes a draft for each new email. Its listener is `email_inbox`, and the answer step needs two inputs:

<div v-pre>

```yaml
# resources/reply.yaml
actionId: reply
flow:
  requires: [answer]
component:
  name: email_send
  with:
    answer: "{{ input() }}"                         # to, subject and the conversation come from this email
    text: "{{ get('answer').message.content }}"
    draft: true                                     # in the Drafts folder; nothing is sent
```

</div>

[Answer emails](/workflow/answer-emails) makes this agent step by step, and also sorts a mailbox into folders with `email_update`. All this needs a kdeps release after 3.50.0. That page also says what to do in 3.50.0.

## Read next

- [Answer emails](/workflow/answer-emails) - an agent for a mailbox
- [Use an Outlook or Microsoft 365 mailbox](/workflow/outlook-mail) - sign in with no password
- [Email components reference](/reference/resources/email) - every input, the mail servers, attachments and errors
- [Input sources](/workflow/input-sources) - run a workflow for each event, or on a schedule
- [Secrets](/workflow/secrets) - keep the password in the vault
