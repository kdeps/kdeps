---
title: Sort your email
description: An agent on your own computer that reads each new email in your inbox and moves it to a folder, such as Bills or Travel. For Gmail, iCloud, Yahoo, Fastmail and other IMAP mailboxes.
searchWords: sort my email inbox folders labels gmail icloud yahoo outlook hotmail organize clean up mailbox move emails automatically filter rules triage newsletters bills imap app password
---

# Sort your email

This ready-made agent looks in your inbox each minute. A model on your computer reads each new email and chooses a folder, and the agent moves the email there: `Bills`, `Newsletters` or `Travel`. Each other email stays in the inbox. The agent deletes and sends nothing.

**You need:**

- [kdeps](/start/installation), [Python 3](/workflow/programs#python), and 3.2 GB of free disk for the model.
- A mailbox at Gmail, iCloud, Yahoo or Fastmail, or at a provider that gives you an IMAP server and a password.
- **Outlook, Hotmail and Microsoft 365** take no password. A kdeps release after 3.50.0 [signs in with your browser](/workflow/outlook-mail).

## 1. Get the agent

::: code-group

```bash [macOS or Linux]
kdeps install sort-email
cp -r ~/.kdeps/agents/sort-email my-email
cd my-email
```

```powershell [Windows (PowerShell)]
kdeps install sort-email
Copy-Item -Recurse $HOME\.kdeps\agents\sort-email my-email
cd my-email
```

:::

## 2. Connect your mailbox {#connect}

Gmail, iCloud, Yahoo and Fastmail want an **app password**: a second password, for one program, that you can take back at any time.

| Mailbox | Make the app password |
| :--- | :--- |
| Gmail | Turn on 2-step verification, then open [App passwords](https://myaccount.google.com/apppasswords) |
| iCloud | [account.apple.com](https://account.apple.com), **App-Specific Passwords** |
| Yahoo, Fastmail | The security settings of your account |

Make the file `.env` in the folder `my-email`:

::: code-group

```bash [macOS]
touch .env
open -e .env
```

```bash [Linux]
nano .env
```

```powershell [Windows (PowerShell)]
notepad .env
```

:::

Write your address and the app password in it, and save it:

```bash
# .env
EMAIL_ADDRESS=you@gmail.com
EMAIL_PASSWORD=abcd efgh ijkl mnop
```

For a provider that is not in the table, add its server: `IMAP_HOST=mail.example.com`. Do not give `.env` to other people. To keep the password encrypted, use [the vault](/workflow/secrets).

## 3. Try it with one email

```bash
kdeps run --tick inbox
```

The agent sorts the newest email of your inbox and stops. The first run downloads the model. The last line names the folder:

```text
Bills <- service@vattenfall.example: Your invoice for December
```

Look in your mailbox: the email is in that folder. In Gmail, a folder is a label.

## 4. Let it run

```bash
kdeps run
```

It sorts the newest 20 emails, then each new one, as long as this terminal is open. `Ctrl+C` stops it. To keep it running, see [Keep an agent running](/deploy/keep-running).

## Use your own folders {#folders}

The folders are in `resources/sort.yaml`. Write the name of a folder, then what belongs in it. The agent makes a folder that is not there:

```yaml
# resources/sort.yaml (part)
      choices:
        Bills: an invoice, a bill, a receipt or a payment that is late
        School: a message of the school or about the football club
        Inbox: a message for me from a person or an office, or anything else
```

Save the file, then stop the agent with `Ctrl+C` and start it again. Keep the line `Inbox`: these emails stay where they are. The meaning after the name helps the model most. Keep the model `ministral3`: in a test it sorted 39 of 40 emails correctly, and the smaller `llama3.2` 12 of 40.

The agent looks at each email one time. To sort the newest 20 emails in the inbox again with your new folders, stop the agent, and let it forget what it saw:

```bash
kdeps clean listeners --dry-run
kdeps clean listeners/my-email-65d044eae7b1 --yes
kdeps run
```

The first command shows the name for the second one: it starts with the name of your folder. Emails that are in a folder stay there.

For a second mailbox, make a second copy of the agent, with its own `.env`. To go back after a change, see [Change a ready-made agent](/registry/ready-made#go-back).

## If it does not work

| You see | Do this |
| :--- | :--- |
| `refused the sign-in` | Use an app password, not the password of your account |
| `set IMAP_HOST` | Write the server of your provider in `.env`, as in [step 2](#connect) |
| `Microsoft takes no password`, `Microsoft accepts no password` | [Sign in to Outlook or Microsoft 365](/workflow/outlook-mail). This needs a kdeps release after 3.50.0 |
| An email in the wrong folder | Move it back. Then make the [meaning](#folders) of the two folders clearer |

## Read next

- [Sort messages into categories](/workflow/categories) - count how many are right, and show the model examples
- [Answer emails](/workflow/answer-emails) - an agent that writes a draft for each new email
- [Reports](/workflow/reports) - get a summary by email
