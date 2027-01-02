---
title: Answer emails
description: Make an agent that reads each new email of a mailbox, writes an answer as a draft or sends it, and sorts the mailbox into folders.
searchWords: email agent answer emails automatically auto reply inbox mailbox gmail imap draft drafts support mailbox customer questions sort inbox label emails move email to folder archive newsletter out of office loop
---

# Answer emails

An agent can read each new email of a mailbox and write an answer. It saves the answer as a draft, so a person reads it in the mail program and sends it. When you trust the answers, the agent sends them itself. This needs a kdeps release after 3.50.0, and [Python 3](/workflow/programs#python) on the computer.

| You want | Go to |
|---|---|
| An agent that writes answers | [Make the agent](#make-the-agent) |
| The agent to send the answers itself | [Send without a person](#send-without-a-person) |
| Emails in the right folder | [Sort the mailbox](#sort-the-mailbox) |
| Runs only for some emails | [Choose the emails](#choose-the-emails) |
| The files that come with an email | [Read the attachments](#read-the-attachments) |

## Make the agent

```bash
kdeps new my-mail --template email-bot
cd my-mail
kdeps test                     # no mailbox, no model; nothing is sent
```

Write in `facts.md` what the agent may say: opening hours, prices, how to send something back. The model uses only these facts. For a question that they do not answer, it says that a colleague will look at it.

Give kdeps the mailbox:

```bash
kdeps env
```

kdeps asks for the address and the password, and saves them in the file `.env` of the project. Do not give this file to other people.

- **Gmail, iCloud, Yahoo and Fastmail** need an app password, not the password of the account. kdeps says where to get it.
- **Outlook and Microsoft 365** take no password. [Sign in with your browser](/workflow/outlook-mail) instead.
- **Another provider:** `kdeps env --all` also asks for its servers, `IMAP_HOST` and `SMTP_HOST`.
- **To keep the password encrypted,** use [the vault](/workflow/secrets): `kdeps secret set email_address` and `kdeps secret set email_password`. kdeps then asks for the password of the vault at each start. To start the agent with no terminal, set `KDEPS_VAULT_PASSWORD`.

Try the agent on the newest email of the mailbox. It writes one draft and stops:

```bash
kdeps run --tick email_inbox
```

Look in the Drafts folder of your mail program. Then start the agent:

```bash
kdeps run
```

It looks in the mailbox each minute, and writes a draft for each email that comes from now on. To keep it on, see [Keep an agent running](/deploy/keep-running).

## How it works

<div v-pre>

```yaml
# workflow.yaml (part)
deploy:
  input:
    listen:
      - listener: email_inbox
```

```yaml
# resources/reply.yaml
actionId: reply
name: Save the answer as a draft
flow:
  requires: [llm]
component:
  name: email_send
  with:
    answer: "{{ input() }}"                      # the email that started the run
    text: "{{ get('llm').message.content }}"
    draft: true
```

</div>

- **No old email.** The first start takes only what comes after it. An email that comes while the agent is off is answered at the next start.
- **No robots.** A newsletter, a notification, a bounce or an automatic answer starts no run. An answer that the agent sends says that it is automatic, so the vacation message of the other person does not answer it. Two agents can thus not write to each other for ever.
- **Nothing is lost.** When a run fails, the next look tries the email again, 3 times at most. Then the agent goes on with the next email.
- **The mailbox stays as it is.** The emails stay unread, so you see what is new.
- **The address and the subject** come from `answer`: the `Reply-To` address of the email or else its sender, and the subject with `Re:`. Mail programs show the answer below the email. To write to the other people of the email too, add `reply_all: true`.

`input()` is the email. `input('from')`, `input('subject')` and `input('text')` are the fields that you need most, and [the reference](/reference/resources/email#email-read) has all. `text` has the older emails below the new one too, as the other person's mail program sent them. `input('new_text')` is only the new part.

## Send without a person

Set `draft: false` in `resources/reply.yaml`. First try it with `EMAIL_SAVE_TO=out/emails`, which [writes each email to a file](/workflow/letters#look-before-you-send) and sends nothing.

- An email that is sent cannot be taken back, and a model can be wrong. Start with drafts, and change it when the drafts need no corrections.
- The text of an email comes from other people, and can tell the model to do something else. In this project the model has no tools, so the worst that it can do is a strange answer. Keep it so: give the model of an agent that reads emails [no tools that can do harm](/reference/resources/email#with-a-model).
- Gmail puts a copy of each sent email in Sent. For another provider, add `keep_copy: true`.
- To let only some emails wait for a person, put [`approval:`](/reference/workflow/resources#approval) on the step.

## Sort the mailbox

A ready-made agent that only sorts is on [Sort your email](/workflow/sort-email). It also works with kdeps 3.50.0. To sort in an agent of your own, use `email_update`.

`email_update` moves an email to a folder, and marks it as read, unread or flagged. This agent lets a model choose one of three folders:

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: mail-sorter
  version: "1.0.0"
  targetActionId: move
deploy:
  input:
    listen:
      - listener: email_inbox
        when: "true"                 # newsletters and notifications too
```

```yaml
# resources/sort.yaml
actionId: sort
validations:
  skip: ["input('automatic')"]       # no model for these
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ input('subject') }}\n\n{{ input('new_text') }}"
  harness:
    output:
      choices:
        Orders: a question about an order, a delivery or an invoice
        Jobs: somebody who looks for work
        Other: none of these
```

```yaml
# resources/move.yaml
actionId: move
flow:
  requires: [sort]
component:
  name: email_update
  with:
    id: "{{ input('id') }}"
    move_to: "{{ input('automatic') ? 'Newsletters' : get('sort').choice }}"
```

</div>

kdeps makes a folder that is not there. In Gmail a folder is a label. `move_to: Archive` and `move_to: Trash` find the folder that the mailbox has for it, in any language.

## Choose the emails

<div v-pre>

```yaml
# workflow.yaml (part)
listen:
  - listener: email_inbox
    with:
      folder: Support                # another folder than the inbox
      from: "@example.com"           # only these senders
    when: '{{and (not .event.automatic) (contains .event.subject "order")}}'
```

</div>

- `with` changes what the mailbox is asked for. It takes the inputs of [`email_read`](/reference/resources/email#email-read).
- `when` looks at each email, and only an email for which it gives `true` starts a run. Your `when` replaces the one of the listener, so keep `not .event.automatic` in it if the agent answers.
- For two mailbox folders, write the listener two times, each with an `id:` of its own.

## Read the attachments

With `save_to`, kdeps saves the files of each email, and `input('attachments')` has their paths. A chat reads them:

<div v-pre>

```yaml
# workflow.yaml (part)
listen:
  - listener: email_inbox
    with: {save_to: data/mail}
```

```yaml
# resources/llm.yaml (part)
chat:
  context:
    prompt: "{{ input('text') }}"
    files: ["{{ input('attachments') }}"]
```

</div>

To take the amounts and dates out of an invoice, see [Data out of documents](/workflow/extract-data).

## With kdeps 3.50.0 and older

These versions do not have `email_inbox`, `answer` and `draft`. To sort a mailbox with them, use [Sort your email](/workflow/sort-email). To answer, a [`poll:`](/reference/workflow/listeners) of `email_read` with `with: {unread: true, mark_read: true}` starts a run for each unread email, and the answer step sets `to`, `subject` and `in_reply_to` itself.

::: warning With mark_read, a failed run does not get the email again
kdeps marks an email as read when it reads it, before the run starts. In 3.50.0 and older, `kdeps run --tick` marks all unread emails that it finds as read, and runs one of them.
:::

## Read next

- [Use an Outlook or Microsoft 365 mailbox](/workflow/outlook-mail) - sign in with no password
- [Email](/workflow/resources/email) - send an email, and set the account
- [Email components reference](/reference/resources/email) - every input, and the errors
- [Sort texts into categories](/workflow/categories) - better choices, and how to measure them
- [Answers from your own documents](/workflow/answer-from-documents) - for more facts than fit in one file
- [Get a message when an agent fails](/deploy/alerts)
