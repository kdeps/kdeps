# Sort your email

Looks in your inbox each minute, and moves each new email to a folder: Bills, Newsletters or Travel. Each other email stays in the inbox. A model on your computer reads the emails. The agent deletes and sends nothing.

![The two tests of the agent pass: it moves a bill to its folder, and leaves a personal email in the inbox](./screenshot.png)

## You need

- [Python 3](https://kdeps.com/workflow/programs#python).
- 3.2 GB of disk space for the model, and a computer with 8 GB of memory. The model downloads at the first start.
- A mailbox at Gmail, iCloud, Yahoo or Fastmail, or one with an IMAP server and a password. Outlook, Hotmail and Microsoft 365 take no password. A kdeps release after 3.50.0 signs in with your browser: https://kdeps.com/workflow/outlook-mail

Without a graphics card, sorting an email takes 2 to 8 seconds.

## Run

```bash
kdeps install sort-email
cp -r ~/.kdeps/agents/sort-email my-email
cd my-email
```

Make an app password for your mailbox (for Gmail: https://myaccount.google.com/apppasswords), and write it in a file `.env` in this folder:

```bash
EMAIL_ADDRESS=you@gmail.com
EMAIL_PASSWORD=abcd efgh ijkl mnop
```

Sort one email, then look in your mailbox:

```bash
kdeps run --tick inbox
```

Sort the newest 20 emails, and then each new one, until you press `Ctrl+C`:

```bash
kdeps run
```

Each step is explained on https://kdeps.com/workflow/sort-email.

## Your own folders

The folders and what belongs in them are in `resources/sort.yaml`. The agent makes a folder that is not there. Keep `Inbox`: these emails stay where they are. After a change, stop the agent and start it again.

The agent looks at each email one time. To sort the inbox again with new folders, or to go back after a change, see https://kdeps.com/workflow/sort-email#folders.

## Test

This needs no mailbox and no model, and moves nothing. In a clone of this repository:

```bash
kdeps test examples/sort-email
```

## How it works

```text
each new email -> sort (the model chooses a folder) -> move (email_move) -> result (a line in the terminal)
```

## Files

```text
sort-email/
├── workflow.yaml                    # looks in the inbox each minute
├── resources/
│   ├── sort.yaml                    # your folders
│   ├── move.yaml                    # moves the email
│   └── result.yaml                  # the line in the terminal
└── components/email_move/tool.yaml  # the IMAP commands that move an email
```
