---
searchWords: online internet public share other people website domain name vps server hosting host caddy https put live go live publish page strangers password production checklist before production go to production webhook
---

# Put your agent online

This page puts an agent on a server of your own, at an address such as `https://agent.example.com`. Other people open its page with a token that you give them.

```text
browser -> https://agent.example.com -> Caddy (HTTPS) -> kdeps (this server only)
```

[Caddy](https://caddyserver.com/) is a small web server. It gets the HTTPS certificate and renews it. kdeps listens on the server itself only, so nobody can go around the HTTPS.

## Is a server the best way for you? {#choose}

| The agent runs on | You need | The model |
| :--- | :--- | :--- |
| **Your own computer**, the easiest way: [read this page](/deploy/own-computer) | A computer that stays on, and a free account for the address | The one that you use now, on your computer |
| **A Linux server**: this page | To have worked on a Linux server before, a domain name, and a server that you pay each month | A small one, if the server has the memory. If not, a cloud model. |
| **A container host**, a company that runs your image: [Docker](/deploy/docker#on-a-container-host) | To know Docker, and an account there | In the image, if the host gives it the memory. If not, a cloud model. |

- **To show the agent for an hour**, send [a link](/workflow/share). That needs no account.
- **A pipeline** is not one more place. It repeats the steps of a server or a container host for each change: see [A CI pipeline](/reference/deploy/). Start with no pipeline.
- **A coding assistant** can do the steps of this page with you: see [Build an agent with an AI assistant](/workflow/ai-assistant#_5-change-it).

## What you need

- **An agent that works on your computer**, for example the one of the [Quickstart](/workflow/quickstart).
- **A Linux server** that you rent from a hosting provider, with Ubuntu 24.04 or Debian 12, or newer. 1 GB of memory is sufficient for the built-in chatbot. A local model needs about 2 GB more than its size: 4 GB for `llama3.2`. A [cloud model](/workflow/resources/llm-backends) needs no more than the chatbot: put its key in the `.env` file of the project, and step 2 copies it too.
- **A domain name.** At the provider of the name, add an `A` record for `agent.example.com` with the IP address of the server.
- **Ports 80 and 443 open**, if your provider has a firewall. Do not open 16395.

In the commands, replace `agent.example.com` with your name, and `203.0.113.10` with the address of your server. For a project with another name, replace `my-agent` too.

## 1. Check who can use it

The pages in `public/` are open to everyone. The API needs a token. Some lines in the project open more, so look for them in the project folder:

```bash
grep -rnE "public: true|serverType: app|webhook:|mcp:|a2a:|loop:|tools:" workflow.yaml resources/
```

In PowerShell on Windows:

```powershell
Get-ChildItem workflow.yaml, resources -Recurse -File | Select-String "public: true|serverType: app|webhook:|mcp:|a2a:|loop:|tools:"
```

A new project prints two lines, `loop:` and `tools: none`. They open nothing: the model remembers the conversation and gets no tools. If the command prints only these, or nothing, go to [Set two limits](#set-two-limits). Find each other line here:

| Line | What it opens | Do this |
| :--- | :--- | :--- |
| `public: true` | Strangers can use your agent, and your model, with no token. Agents that you install, such as `chatgpt-clone`, have such routes. | Remove the line, or [put a password on the site](#a-password-for-the-whole-site). |
| `serverType: app` | Strangers can use the app, such as a Streamlit page. kdeps asks for no token there. | [Put a password on the site](#a-password-for-the-whole-site). |
| `webhook:` | Everyone who knows the address can start a run. | Add [`verify:`](/reference/workflow/listeners#the-keys). Caddy [sends the calls to it](#a-webhook). |
| `mcp:`, `a2a:` | Programs with a token can call each route. | Nothing, if each person with a token can use each route. If not, remove the line. |
| `loop:`, `tools:` | The model can act for each person who writes to it, for example run a command. | Name only the tools that it needs, not `loop: true`. In step 4, add `KDEPS_PERMISSION_MODE=read-only` to the file `/etc/my-agent.env`, if [no step needs more](/reference/agent-loop/tools#limits-for-the-steps-of-a-workflow). |

### Set two limits

Your `workflow.yaml` has the lines `deploy:` and `apiServer:` already. Do not write them again. Add `limits:` and `tokens:` below `deploy:`, and `trustedProxies:` below `apiServer:`, with the spaces shown here:

```yaml
# workflow.yaml
deploy:
  limits:
    tokens: {day: 200000}            # the model stops at this number: a limit for your costs
  apiServer:
    trustedProxies: ["127.0.0.1"]    # Caddy or a tunnel: kdeps then counts the requests of each visitor apart
```

Without `trustedProxies`, all visitors share one [rate limit](/reference/security#rate-limiting), and one of them can lock out the others.

Keep keys and passwords out of `workflow.yaml` and `public/`: see [Secrets on a server](/workflow/secrets#on-a-server).

## 2. Copy the project to the server

On your computer, in the folder that contains `my-agent`:

```bash
scp -r my-agent root@203.0.113.10:/opt/
```

## 3. Install kdeps and Caddy

Sign in with `ssh root@203.0.113.10`. All the next commands run on the server:

```bash
apt-get update && apt-get install -y caddy curl python3
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh -s -- -b /usr/local/bin
```

If your project has a `python` step, also [install uv for all users](/workflow/resources/python#uv-on-a-server).

If the server has kdeps 3.48.0 or older already, this updates it. Do not go online with those: they leave [a webhook](/reference/upgrade-notes#_3-49-0) and [MCP and A2A](/reference/security#public-routes) open.

## 4. Start the agent

These commands make a user with no other rights, a random token, and a service that starts the agent with the server:

```bash
useradd --create-home agent
chown -R agent: /opt/my-agent

(umask 077; cat > /etc/my-agent.env <<EOF
KDEPS_BIND_HOST=127.0.0.1
KDEPS_BIND_PORT=16395
KDEPS_API_AUTH_TOKEN=$(openssl rand -hex 32)
EOF
)

cat > /etc/systemd/system/my-agent.service <<EOF
[Unit]
Description=my-agent (kdeps)
After=network-online.target
Wants=network-online.target

[Service]
User=agent
WorkingDirectory=/opt/my-agent
EnvironmentFile=/etc/my-agent.env
ExecStart=/usr/local/bin/kdeps run workflow.yaml
Restart=on-failure
RestartSec=5
KillMode=mixed
TimeoutStopSec=75

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now my-agent
```

The first start downloads the model. Look at the log until it says `Server ready!`, then press Ctrl+C:

```bash
journalctl -u my-agent -f
```

`KDEPS_BIND_HOST=127.0.0.1` closes the port of kdeps to the internet, and the port of a webhook.

## 5. Open it to the internet

Tell Caddy your domain name:

```bash
cat > /etc/caddy/Caddyfile <<EOF
agent.example.com {
	reverse_proxy 127.0.0.1:16395
}
EOF
systemctl reload caddy
```

Open `https://agent.example.com` in a browser. The first time, the certificate can take a minute.

### If the agent has a webhook {#a-webhook}

A service such as GitHub calls a [`webhook:`](/workflow/input-sources#a-webhook) on a second port, 16396. Send its path to that port. Use this Caddyfile in place of the one above, with the `path:` of your webhook, then run `systemctl reload caddy`:

```text
agent.example.com {
	handle /hooks/* {
		reverse_proxy 127.0.0.1:16396
	}
	handle {
		reverse_proxy 127.0.0.1:16395
	}
}
```

Give the service the address `https://agent.example.com/hooks/github`. A call without the signature gets `401`.

## 6. Give each person a token

Make one token for each person, and restart the agent:

```bash
su - agent -c "kdeps config --add-client alice"
systemctl restart my-agent
```

The command prints the token. Send it to the person with the address of the page. The page asks for it once.

To stop one person, remove the line with the name from `/home/agent/.kdeps/config.yaml`, and restart the agent. Keep the token in `/etc/my-agent.env` for yourself.

## Check it from outside

On your computer, not on the server. In PowerShell, write `curl.exe` in place of `curl`:

```bash
curl https://agent.example.com/health
curl -i -X POST https://agent.example.com/api/v1/chat -d '{}'
curl -m 5 http://203.0.113.10:16395/health
```

| Command | Correct answer |
| :--- | :--- |
| The first | `{"status":"ok",...}` |
| The second | `401`: a call with no token is refused |
| The third | No connection: nobody can go around the HTTPS |

## A password for the whole site

Use this for an agent with `public: true` routes, or when strangers must not see the page. Caddy then asks for a name and a password before it shows something.

```bash
caddy hash-password     # asks for the password, and prints its hash
```

Put the name and the hash in `/etc/caddy/Caddyfile`, then run `systemctl reload caddy`:

```text
agent.example.com {
	basicauth {
		alice PASTE-THE-HASH-HERE
	}
	reverse_proxy 127.0.0.1:16395 {
		header_up -Authorization
	}
}
```

This is for pages that need no token. With it, a page that sends a token, such as the one of `kdeps new`, does not work.

## Change the agent later

Copy the project again with the `scp` command of step 2. Then, on the server:

```bash
chown -R agent: /opt/my-agent
systemctl restart my-agent
```

## When it does not work

| You see | Do this |
| :--- | :--- |
| The browser finds no server | Wait for the `A` record: a new one can take an hour. `ping agent.example.com` must show the address of your server. |
| A warning about the certificate | Open ports 80 and 443 in the firewall of your provider. `journalctl -u caddy -n 20` shows the reason. |
| `502` | The agent is not ready, or it stopped. Read `journalctl -u my-agent -n 30`. |
| The page does not accept the token | Restart the agent after you add a person: `systemctl restart my-agent`. |

## Read next

- [Look after a running agent](/deploy/operate) - limits for requests and for the cost of a model, and the log
- [Secrets on a server](/workflow/secrets#on-a-server) - the keys of cloud models
- [A token for each client](/reference/security#a-token-for-each-client)
- [Docker](/deploy/docker#on-a-server) - the same with a container
- [A CI pipeline](/reference/deploy/) - put each new version online with GitHub Actions or GitLab CI
