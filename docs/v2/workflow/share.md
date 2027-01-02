---
title: Show your agent to other people
description: Open your agent on a phone, or let a colleague try it, with a link and a QR code from your own computer.
searchWords: phone mobile iphone android tablet share link qr code colleague friend demo show try test another computer device same network wifi wi-fi lan local network ip address hostIp tunnel cloudflare ngrok guest token invite preview
---

# Show your agent to other people

`kdeps run --share` prints a link and a QR code. With them, you open your agent on a phone, or a colleague tries it. The agent stays on your computer. This page needs a kdeps release after 3.49.0.

```bash
kdeps run --share
```

```text
For other people, and for your phone:
  http://192.168.1.20:16395/#code=9838f32236a97e6569ba9fee207af63f

  Or scan this with the camera of a phone:
  (the QR code)

  Each person who opens it gets a token of their own. Link and tokens end when you stop kdeps.
  Do this in a network that you trust: there is no HTTPS, so others in it can read what people send.
```

If the agent runs already, stop it first with Ctrl+C. If not, the new one gets a different port. If kdeps answers `unknown flag: --share`, do it [by hand](#by-hand).

1. Connect the phone to the same Wi-Fi as your computer.
2. Scan the code, or send the link to a colleague.
3. To end the access, stop kdeps with Ctrl+C.

The log shows each person who opens the link, and the requests of each:

```text
[ INFO] A guest opened the link
  client: "guest-1"  device: "iPhone"  address: "192.168.1.34"
[ INFO] Run completed
  route: "POST /api/v1/chat"  client: "guest-1"  duration_ms: 574
```

While you build, use `kdeps run --dev --share`. Each save then also changes what the other people see. With `--dev`, the answer to a failed request shows its cause to them too.

## With kdeps 3.49.0 or older {#by-hand}

These versions have no `--share`. Give the address and a token by hand:

1. In a second terminal, make a token for the person, for example `anna`. The command prints it:

   ```bash
   kdeps config --add-client anna
   ```

2. Stop the agent with Ctrl+C, and start it again with `kdeps run --dev`.
3. Find the address of your computer in the network:

   ::: code-group

   ```bash [macOS]
   ipconfig getifaddr en0
   ```

   ```bash [Linux]
   hostname -I
   ```

   ```powershell [Windows (PowerShell)]
   ipconfig | Select-String IPv4
   ```

   :::

4. Send the person the token and the address with the port, for example `http://192.168.1.20:16395`. The page asks for the token one time.

Do this only in a network that you trust: there is no HTTPS.

To stop the access of a person, delete the line with the name from `~/.kdeps/config.yaml`, and start the agent again.

## What a guest can do

| Action | Allowed |
|---|---|
| Call the routes | Yes, with a token of their own. It is not your token, and it has its own [rate limit](/reference/security#rate-limiting). |
| Use the [management API](/reference/management-api) | No. It has another token. |
| Use the agent after you stop kdeps | No. The next start has a new link. |

A step reads the name of the guest with `info('client')`.

Some parts of a project need no token: a route with `public: true`, and an app of `webServer`. Everybody in the network can use these parts, also without the link. kdeps lists them below the link.

## Which page opens

| Your project | What kdeps prints |
|---|---|
| Has a page from `kdeps new` or [`kdeps add page`](/workflow/web-page) | A link that opens the page with no question |
| Has a page that you wrote | The address of the page, and a token to enter there |
| Has no page | A `curl` command with a token. For a page, run `kdeps add page`. |

To open a page of your own with no question, let it send the code of the link. The answer has the token:

```js
// a script in public/index.html
const code = new URLSearchParams(location.hash.slice(1)).get('code')
const answer = await fetch('/_kdeps/sign-in', {
  method: 'POST',
  body: JSON.stringify({ code }),
})
const { token } = await answer.json()
```

kdeps puts the code in the link when `index.html` has the text `/_kdeps/sign-in`.

## People in another place

A tunnel gives your computer an address on the internet, with HTTPS. For example, a [Cloudflare quick tunnel](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/) needs no account.

1. Install the program of the tunnel: `brew install cloudflared` on a Mac, `winget install Cloudflare.cloudflared` on Windows, or a [download](https://developers.cloudflare.com/tunnel/downloads/) for Linux. Then open a new terminal.
2. Start the tunnel. It prints an address that ends with `trycloudflare.com`. Keep the terminal open.

   ```bash
   cloudflared tunnel --url http://localhost:16395
   ```

3. In a second terminal, go to the project, and start the agent with that address:

   ```bash
   kdeps run --share=https://your-words.trycloudflare.com
   ```

   With kdeps 3.49.0 or older, start it with `kdeps run --dev`, and send the address and a token [by hand](#by-hand).

The company of the tunnel can see what people send. Everybody on the internet who knows the address can open the page, and the parts that need no token. For an agent that stays online, see [Put your agent online](/deploy/online).

A browser gives the microphone and the camera only to a page with HTTPS. For such a page, use a tunnel.

## When the link does not open

| What you see | What to do |
|---|---|
| The browser on the phone waits, then gives an error | Connect the phone to the same Wi-Fi, not to a guest network, and not to mobile data. |
| The same, in the same Wi-Fi | Let kdeps through the firewall of your computer. |
| The same, in a company or hotel network | Such a network can keep devices apart. Use a tunnel, or the hotspot of the phone. |
| `this computer is not in a network` | Connect the computer to Wi-Fi, and start kdeps again. |
| The link has the wrong address | Give the right one: `kdeps run --share=192.168.1.20`. kdeps lists the other addresses of the computer. |
| A note about WSL or a container, below the link | Open the port to the computer first, for example with `docker run -p 16395:16395`. Then give the address of the computer: `--share=192.168.1.20`. |
| The page does not accept the token | kdeps started again since that person opened the link. Send the new link. |

## Read next

- [Make a web page for your agent](/workflow/web-page) - a form for each route
- [Hear when an answer is wrong](/workflow/feedback) - let the people who try it rate the answers
- [Put your agent online](/deploy/online) - an address that stays, with HTTPS
