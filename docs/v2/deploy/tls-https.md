# TLS and HTTPS (custom domains)

kdeps serves the API server and web server over HTTPS for a custom domain, with your certificate files.

```yaml
# workflow.yaml
deploy:
  certFile: "/etc/certs/server.crt"   # static certificates mode
  keyFile: "/etc/certs/server.key"
  apiServer:
    portNum: 443
```

`certFile` and `keyFile` go directly under `deploy:`, not under `apiServer:`. If `KDEPS_BIND_PORT` is set (as in the [systemd unit](/deploy/keep-running)), it replaces `portNum`: set it to 443 too. The API and the [web server](/deploy/webserver) use the same certificate.

## Which way to choose

| You have | Use |
| :--- | :--- |
| A public domain, and you want no certificate files | `letsEncrypt:` with your domain. kdeps gets the certificate and renews it. |
| Certificate files from your company or your provider | `certFile` and `keyFile`, as above. |
| Caddy, Nginx, Traefik or a Kubernetes Ingress in front | No TLS in kdeps. The proxy does HTTPS, and kdeps stays on HTTP behind it. Name the proxy in [`trustedProxies`](/reference/security#trusted-proxies), or the rate limit counts all callers as one. |

```yaml
# workflow.yaml
deploy:
  letsEncrypt:
    domain: api.example.com
    email: ops@example.com
  apiServer:
    portNum: 443
```

## Try HTTPS on your computer

Make a certificate for `localhost`, name the two files in `workflow.yaml`, and start the agent:

```bash
openssl req -x509 -newkey rsa:2048 -nodes -days 30 -subj /CN=localhost \
  -keyout server.key -out server.crt
kdeps run --dev
curl -k https://localhost:16395/health    # -k: accept your own certificate
```

`kdeps run` now prints its "Try it" command with `https://`. A call with `http://` gets status 400. Restart kdeps after you replace the files.

## Read next

- [TLS and HTTPS (custom domains) reference](/reference/deploy/tls-https) - every key, option and detail
- [Workflow configuration](/workflow/configuration)
- [Docker deployment](/deploy/docker)
