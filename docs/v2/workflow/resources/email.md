# Email components

Two kdeps components work with a mailbox. `email_send` sends an email. `email_read` reads emails as a list. Both use the account in `EMAIL_ADDRESS` and `EMAIL_PASSWORD`.

```bash
kdeps secret set email_address      # or EMAIL_ADDRESS and EMAIL_PASSWORD in .env
kdeps secret set email_password     # Gmail, iCloud, Yahoo, Fastmail: an app password
```

<div v-pre>

```yaml
# resources/mail.yaml
actionId: mail
name: Send the report
component:
  name: email_send
  with:
    to: ann@example.com, bob@example.com
    subject: "Report for {{ get('name') }}"
    text: "{{ get('q') }}"
```

</div>

## Answer each new email

A [listener](/workflow/input-sources) that calls `email_read` runs the workflow for each new email:

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: inbox
  version: 1.0.0
  targetActionId: reply
deploy:
  input:
    listen:
      - id: inbox
        poll:
          tool: email_read
          with: { unread: true, mark_read: true }   # each email one time
          every: 60s
```

```yaml
# resources/answer.yaml
actionId: answer
name: Write the answer
chat:
  context:
    prompt: "Answer this email. Subject: {{ input('subject') }}. Text: {{ input('text') }}"
```

```yaml
# resources/reply.yaml
actionId: reply
name: Send the answer
flow:
  requires: [answer]
component:
  name: email_send
  with:
    to: "{{ input('from') }}"
    subject: "Re: {{ input('subject') }}"
    text: "{{ get('answer').message.content }}"
    in_reply_to: "{{ input('message_id') }}"
```

</div>

## Read next

- [Email components reference](/reference/resources/email) - every input, the mail servers, attachments and errors
- [Input sources](/workflow/input-sources) - run a workflow for each event, or on a schedule
- [Secrets](/workflow/secrets) - keep the password in the vault
