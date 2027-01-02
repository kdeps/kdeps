---
title: Use an Outlook or Microsoft 365 mailbox
description: Sign in to an Outlook.com, Hotmail or Microsoft 365 mailbox one time, so that an agent can read, answer and sort its emails.
searchWords: outlook hotmail live msn microsoft 365 office 365 exchange online mailbox oauth sign in login modern authentication xoauth2 app registration entra azure client id device code smtp auth disabled shared mailbox basic authentication
---

# Use an Outlook or Microsoft 365 mailbox

Microsoft takes no password for a mailbox: a program must sign in with your browser. You do that one time, and kdeps keeps the sign-in in the [vault](/workflow/secrets). Then `email_read`, `email_send`, `email_update` and the listener `email_inbox` work as with any other mailbox. This needs a kdeps release after 3.50.0.

| You have | Do this |
|---|---|
| Your own mailbox, at Outlook.com or at work | [Register the app](#register-the-app), then [sign in](#sign-in) |
| An agent on a server with no browser | The same. kdeps shows [a code for your phone](#on-a-server) |
| An agent of a company that must not depend on one person | [Sign in as the app](#sign-in-as-the-app) |
| An error | [When it does not work](#when-it-does-not-work) |

## Register the app

Microsoft wants to know which app signs in. kdeps has no registration of its own yet, so you make one. It costs nothing, and you do it one time for all your mailboxes.

1. Open [entra.microsoft.com](https://entra.microsoft.com) and sign in. Go to **Entra ID** > **App registrations** > **New registration**.
2. Give it a name, such as `My mail agent`.
3. At **Supported account types**, choose the option with **personal Microsoft accounts** in it. For one company only, choose the option for a single tenant.
4. At **Redirect URI**, choose the platform **Public client/native (mobile & desktop)** and write `http://localhost`.
5. Press **Register**, and copy the **Application (client) ID**.
6. To sign in with a code, go to **Authentication** and turn on **Allow public client flows**.

The ID is not a secret. If Microsoft says that an app cannot be made outside a directory, your personal account has none. An [Azure account](https://azure.microsoft.com/free) gives it one. Azure can ask for a bank card.

## Sign in

```bash
kdeps secret sign-in me@outlook.com --client-id YOUR-CLIENT-ID
```

```text
Sign in to Microsoft in your browser. If it did not open, open this address:

  https://login.microsoftonline.com/consumers/oauth2/v2.0/authorize?...

Signed in. Saved email_address and email_sign_in in secrets.age
Checked: kdeps can read the mailbox.
Checked: kdeps can send from it.
```

Before the browser opens, kdeps asks for the password of the vault. The first time, think of a new one and type it two times. `kdeps run` asks for it at each start. To start an agent with no terminal, set it in `KDEPS_VAULT_PASSWORD`.

Now use the mailbox, for example with [an agent that answers emails](/workflow/answer-emails):

```bash
kdeps new my-mail --template email-bot
cd my-mail
kdeps run --tick email_inbox       # a draft for the newest email
```

- In a project folder, the sign-in is in the vault of the project. In another folder, or with `--global`, it is in `~/.kdeps/secrets.age`, for all projects. One vault keeps one mailbox.
- kdeps needs no servers in `SMTP_HOST` and `IMAP_HOST`.
- If you were using a password before, remove `EMAIL_PASSWORD` from `.env`. The command tells you when it is there.
- To sign in again, leave out `--client-id`: kdeps knows it.
- For a company app with a single tenant, add `--tenant example.com`.
- **A shared mailbox:** give its address, and sign in with your own account. Your account must be allowed to open the mailbox.

kdeps asks Microsoft for three permissions: read and change the mailbox, send from it, and keep the access while you are away. It does not get your password.

### On a server

On a computer with no browser, or in an SSH session, kdeps shows an address and a code. Open the address on your phone or your own computer, and type the code. `--device` does that on any computer.

Some companies block a sign-in with a code. Then sign in on your own computer in the project folder, and copy `secrets.age` to the server.

## Keep it working

A sign-in ends 90 days after its last renewal. kdeps renews it in the vault each week that an agent uses the mailbox, so an agent that runs does not need you. It also ends when you change your password or take the access away.

In a container, the renewal is lost when you start the image again. Do one of these:

- Keep `secrets.age` on a volume.
- Sign in again and build the image again, in less than 90 days.
- [Sign in as the app](#sign-in-as-the-app).

Without a vault, give the value of `email_sign_in` in the variable `EMAIL_SIGN_IN`. kdeps does not renew that.

## Sign in as the app

In Microsoft 365, an app can open a mailbox with no person. An administrator does this part:

1. In the app registration, go to **API permissions** > **Add a permission** > **APIs my organization uses** > **Office 365 Exchange Online** > **Application permissions**. Add `IMAP.AccessAsApp` and `SMTP.SendAsApp`, and press **Grant admin consent**.
2. Go to **Certificates & secrets**, and make a client secret. Copy its value.
3. Give the app the mailbox, in Exchange Online PowerShell. The object ID is the one under **Enterprise applications**, not the one under **App registrations**:

   ```powershell
   Connect-ExchangeOnline
   New-ServicePrincipal -AppId YOUR-CLIENT-ID -ObjectId YOUR-OBJECT-ID
   Add-MailboxPermission -Identity info@example.com -User YOUR-OBJECT-ID -AccessRights FullAccess
   Add-RecipientPermission -Identity info@example.com -Trustee YOUR-OBJECT-ID -AccessRights SendAs
   ```

Then give kdeps the secret. It asks for the value:

```bash
kdeps secret sign-in info@example.com --client-id YOUR-CLIENT-ID --tenant example.com --app
```

This sign-in works until the end date of the client secret. Microsoft's own page is [Authenticate with OAuth](https://learn.microsoft.com/en-us/exchange/client-developer/legacy-protocols/how-to-authenticate-an-imap-pop-smtp-application-by-using-oauth).

## When it does not work

| kdeps says | What to do |
|---|---|
| `Microsoft takes no password for outlook.com mail` | [Sign in](#sign-in) |
| `cannot open the mailbox yet`, or `the mailbox did not open` | Outlook.com: in **Settings** > **Mail** > **Forwarding and IMAP**, turn on **Let devices and apps use IMAP**. Microsoft 365: an administrator runs `Set-CASMailbox -Identity me@example.com -ImapEnabled $true`. Also check that you signed in with the account of this mailbox |
| `SmtpClientAuthentication is disabled` | The mailbox may not send from apps, which is usual at a company. An administrator runs `Set-CASMailbox -Identity me@example.com -SmtpClientAuthenticationDisabled $false`. Until then, use `draft: true` |
| `AADSTS7000218` | Turn on **Allow public client flows** in the app registration |
| `AADSTS65001`, `AADSTS90094` | An administrator presses **Grant admin consent** in the app registration |
| `AADSTS53003` | Your company blocks this way to sign in. Leave out `--device` |
| `AADSTS50194`, `AADSTS700016` | Check the client ID. An app for one company needs `--tenant` |
| The browser shows `AADSTS50011` | The redirect URI must be `http://localhost`, on the platform **Mobile and desktop applications** |
| `the sign-in of me@outlook.com has ended` | Sign in again, and start the agent again |
| `the sign-in in the vault is for Microsoft` | The address is of another provider: set `EMAIL_PASSWORD` for it |

## Read next

- [Answer emails](/workflow/answer-emails) - an agent for a mailbox
- [Email components reference](/reference/resources/email) - every input, and the errors
- [Secrets](/workflow/secrets) - the vault
