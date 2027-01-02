---
title: Put your agent online from your own computer
description: Give the agent on your own computer an internet address that stays, with HTTPS, and with no server and no domain name.
searchWords: home computer mac mini old laptop pc raspberry pi without server no server no domain name free hosting tunnel tailscale funnel ngrok cloudflare permanent address fixed stable url expose localhost always on self host
---

# Put your agent online from your own computer

Your computer runs the agent, and a tunnel gives it an address on the internet, such as `https://my-computer.tail1234.ts.net`. You need no server and no domain name. The model stays where it is now.

```text
browser -> https://my-computer.tail1234.ts.net -> tunnel -> kdeps (your computer)
```

This page uses [Tailscale Funnel](https://tailscale.com/docs/features/tailscale-funnel). It is part of the free plan of Tailscale, and the address stays the same after a restart. To show the agent for one hour only, [a link](/workflow/share) is faster.

## What you need

- **An agent that works on your computer**, for example the one of the [Quickstart](/workflow/quickstart).
- **A computer that stays on**, with the rights of an administrator. When it is off or asleep, or the internet connection fails, nobody can use the agent.
- **An account of Tailscale.** You can sign in with a Google, Microsoft, GitHub or Apple account.

## 1. Prepare the project

Do [Check who can use it](/deploy/online#_1-check-who-can-use-it), with its two limits. A stranger can find the address.

Then make the file `.env` in the project folder, or add these lines to it. With the first line, the agent answers this computer and the tunnel only. Write a long random text of your own as the token:

```ini
# .env
KDEPS_BIND_HOST=127.0.0.1
KDEPS_BIND_PORT=16395
KDEPS_API_AUTH_TOKEN=PASTE-YOUR-TOKEN-HERE
```

## 2. Start the agent with the computer

Stop the agent if it runs. Then do the steps for your system: [macOS](/deploy/keep-running#macos-launchd), [Windows](/deploy/keep-running#windows-task-scheduler) or [Linux](/deploy/keep-running#linux-systemd).

In the power settings of the computer, turn off sleep. Only the screen can go off. A laptop also sleeps when you close it. After a restart, a Mac with FileVault starts nothing until someone signs in.

## 3. Get the address

Install Tailscale and sign in. The last command prints a link: open it in the browser.

::: code-group

```bash [macOS]
brew install --formula tailscale
sudo brew services start tailscale
sudo tailscale up
```

```powershell [Windows (PowerShell as administrator)]
winget install Tailscale.Tailscale
& "$env:ProgramFiles\Tailscale\tailscale.exe" up --unattended
```

```bash [Linux]
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up
```

:::

Now open the tunnel. On Windows, open a new PowerShell as administrator first, and leave out `sudo`:

```bash
sudo tailscale funnel --bg 16395
```

The first time, the command prints a link where you turn Funnel on. Then it prints your address. The address can need 10 minutes before it works.

`--bg` keeps the tunnel open, also after a restart of the computer. Two things remain on the [Machines page](https://login.tailscale.com/admin/machines) of Tailscale, in the menu `...` of your computer:

- **Disable key expiry.** If you do not, the address stops after 180 days, until you run `tailscale up` again.
- **Edit machine name**, before you give the address to someone. The address contains this name, and everybody can see it.

## 4. Give each person a token

```bash
kdeps config --add-client alice
```

Restart the agent with the command of your system in [Keep an agent running](/deploy/keep-running). Then send the token and the address to the person. The page asks for the token once. To stop one person, remove the line with the name from `~/.kdeps/config.yaml`, and restart the agent.

## Check it

1. On a phone with the Wi-Fi off, open the address. The page opens, and it answers with the token.
2. Restart the computer, and try the phone again after three minutes.

## Close it

```bash
sudo tailscale funnel reset
```

The address stops at once. The agent goes on for you, on this computer.

## When it does not work

| You see | Do this |
| :--- | :--- |
| The browser finds no server | Wait 10 minutes after the first time. Your network can remember for some minutes that the address did not exist: try a phone with the Wi-Fi off. Then see if the computer is on, and run `tailscale status`. |
| `502` | The tunnel works, and the agent does not run. Open `http://localhost:16395/health` on the computer, and read the log of the agent. |
| The page does not accept the token | Restart the agent after you add a person. |
| The answers are slow | One computer answers a few people at the same time. See [how many people it can serve](/workflow/how-many-people). |

## With a domain name of your own

A [Cloudflare Tunnel](https://developers.cloudflare.com/tunnel/setup/) gives the agent an address of your own domain, such as `https://agent.example.com`. The domain must be on Cloudflare. Do steps 1 and 2. Then make the tunnel on the website of Cloudflare, with `http://localhost:16395` as the address of the service. Cloudflare can read what people send, and Tailscale cannot.

## Read next

- [Look after a running agent](/deploy/operate) - the health check, the log of a failed request, the limits
- [Get a message when an agent fails](/deploy/alerts) - also when the computer is off
- [Put your agent online on a server](/deploy/online) - when your computer cannot stay on
