# TLS and HTTPS (custom domains) reference

This page lists every field and option. The [overview](/deploy/tls-https) shows what it does and a first example.


Serve the kdeps API server and web server over HTTPS for a custom domain. Two modes:

1. **Static certificates** - you supply PEM `certFile` / `keyFile`
2. **Let's Encrypt** - kdeps gets and renews certificates with ACME for your domain

HTTPS applies to a workflow that serves HTTP.

## Choose a mode

```d2
direction: down

A: DNS {shape: oval}
B: "kdeps host" {shape: rectangle}
C: "TLS mode" {shape: diamond}
D: StaticPEM {shape: rectangle}
E: LetsEncrypt {shape: rectangle}
F: ReverseProxy {shape: rectangle}
G: port80 {shape: rectangle}
H: port443 {shape: rectangle}

A -> B
B -> C
C -> D: certs
C -> E: acme
C -> F: proxy
E -> G
E -> H
```

| Mode | When to use |
|------|-------------|
| Static PEM | Corporate CA, existing cert pipeline, secrets already mounted |
| Let's Encrypt | Public custom domain, automatic renew, no PEM files to manage |
| Reverse proxy (Caddy/Traefik/Nginx) | Multi-service mesh, K8s Ingress - kdeps stays HTTP internally |

**Priority:** if you set static PEM and `letsEncrypt`, static PEM has priority.

## Static certificates

```yaml
# workflow.yaml
deploy:
  certFile: "/etc/certs/server.crt"
  keyFile: "/etc/certs/server.key"
  apiServer:
    hostIp: "0.0.0.0"
    portNum: 443
    routes:
      - path: /api/v1/chat
        methods: [POST]
```

Paths are top-level under `deploy` (not under `apiServer`). Same certs apply to `webServer` when enabled. A relative path is in the working directory, or in the folder of `workflow.yaml`.

`certFile` and `keyFile` go together: `kdeps validate` refuses one without the other, and a pair that does not match. It warns about a file that is not on this computer, and about a certificate that expired. Restart kdeps after you replace the files.

To try HTTPS on your own computer, make a certificate for `localhost`:

```bash
openssl req -x509 -newkey rsa:2048 -nodes -days 30 -subj /CN=localhost \
  -keyout server.key -out server.crt
curl -k https://localhost:16395/api/v1/chat   # -k: accept your own certificate
```

The session cookie is `Secure` over HTTPS, so a browser never sends it over plain HTTP.

## Let's encrypt (custom domain)

kdeps uses Go `autocert` (ACME) against Let's Encrypt production or staging.

## Minimal config

```yaml
# workflow.yaml
deploy:
  letsEncrypt:
    domain: api.example.com    # required primary hostname
    email: ops@example.com     # recommended for LE expiry notices
  apiServer:
    hostIp: "0.0.0.0"
    portNum: 443
    routes:
      - path: /api/v1/chat
        methods: [POST]
```

## Full field reference

```yaml
deploy:
  letsEncrypt:
    domain: api.example.com           # primary host (required unless domains[] only)
    domains:                          # optional additional SANs
      - www.example.com
      - app.example.com
    email: ops@example.com            # ACME account contact
    cacheDir: /var/lib/kdeps/letsencrypt   # default: ~/.kdeps/letsencrypt
    staging: false                    # true = staging CA (untrusted by browsers; no prod rate limits)
    # httpChallengeAddr: ":80"        # default; set "" to disable HTTP-01 listener
  apiServer:
    hostIp: "0.0.0.0"
    portNum: 443
  # webServer also uses the same TLS settings when present
  # webServer:
  #   hostIp: "0.0.0.0"
  #   portNum: 443
```

| Field | Default | Purpose |
|-------|---------|---------|
| `domain` | - | Primary hostname on the cert |
| `domains` | `[]` | Extra hostnames (SANs); if only these are set, first becomes primary |
| `email` | `""` | Let's Encrypt registration email |
| `cacheDir` | `~/.kdeps/letsencrypt` | ACME account keys + issued certs (must be writable) |
| `staging` | `false` | Use LE staging directory |
| `httpChallengeAddr` | `":80"` | Bind address for HTTP-01; empty string disables it |

## DNS and ports

1. Create A/AAAA records for every hostname in `domain` / `domains` pointing at this machine (or load balancer that forwards 80/443).
2. Open TCP 80 (HTTP-01 challenge) and TCP 443 (HTTPS app + TLS-ALPN-01).
3. Prefer listening on port 443 for production HTTPS.
4. Make sure that the process can write to `cacheDir`. In Docker/K8s, keep this volume, so that renewals continue to operate.

## What kdeps starts

When `letsEncrypt` is active (and no static PEM):

- **HTTPS** on the configured API/web listen address
- **HTTP on `httpChallengeAddr`** (default `:80`) serving `/.well-known/acme-challenge/...`. Other paths return a short plain-text hint (no open redirect)

Certificates renew automatically when the process runs and the cache directory stays.

## Staging checklist

Before production, validate the path with staging:

```yaml
deploy:
  letsEncrypt:
    domain: api.example.com          # cert hostname; its A/AAAA record must point here
    email: ops@example.com           # Let's Encrypt registration email
    staging: true                    # staging CA: untrusted certs, no production rate limits
  apiServer:
    hostIp: "0.0.0.0"                # listen on every interface
    portNum: 443                     # HTTPS + TLS-ALPN-01; also open port 80 for HTTP-01
```

Browsers show a warning, because they do not trust the staging CA. When the test is successful, set `staging: false`. Then clear `cacheDir` or use a separate `cacheDir`, so that production does not use staging material.

## Docker

Publish 80 and 443. Mount a volume for the LE cache:

```bash
kdeps build myagent-1.0.0.kdeps --tag myregistry/myagent:latest

docker run --rm -p 80:80 -p 443:443 \
  -v kdeps-le:/var/lib/kdeps/letsencrypt \
  -e KDEPS_API_AUTH_TOKEN=... \
  myregistry/myagent:latest
```

`kdeps build` makes the folder of `cacheDir` in the image, so that the agent can write in the volume (after 3.49.0).

```yaml
# workflow.yaml (inside the package)
deploy:
  letsEncrypt:
    domain: api.example.com
    email: ops@example.com
    cacheDir: /var/lib/kdeps/letsencrypt
  apiServer:
    hostIp: "0.0.0.0"
    portNum: 443
```

You can also mount the files of `certFile` and `keyFile`. The user of the container must be able to read them: see [Certificate files](/reference/deploy/docker-reference#certificate-files).

## Kubernetes

Expose Service ports 80 and 443, use a persistent volume for `cacheDir`, and set `hostIp`/`port` so the pod listens on 443.

```yaml
deploy:
  letsEncrypt:
    domain: api.example.com          # cert hostname; its A/AAAA record must point here
    email: ops@example.com           # Let's Encrypt registration email
    cacheDir: /var/lib/kdeps/letsencrypt   # ACME keys + certs; persist it so renewals survive restarts
  apiServer:
    hostIp: "0.0.0.0"                # listen on every interface
    portNum: 443                     # HTTPS + TLS-ALPN-01; also open port 80 for HTTP-01
```

Many clusters prefer Ingress TLS (cert-manager) and keep kdeps on plain HTTP inside the cluster. That remains fully supported - omit `letsEncrypt` and terminate TLS at the Ingress.

```bash
kdeps build --to k8s myagent-1.0.0.kdeps --image REG/myagent:1 -o k8s.yaml
# Edit Service/Ingress to publish 80/443 and attach a PVC to cacheDir when using in-pod LE
kubectl apply -f k8s.yaml
```

## Reverse proxy (optional)

If you already run Caddy, Traefik, or Nginx for TLS:

- Leave kdeps on HTTP (`hostIp: 127.0.0.1`, default port)
- Do not set `letsEncrypt` or PEM paths on kdeps
- Proxy `https://api.example.com` -> `http://127.0.0.1:16395`

## LLM server appliances

`kdeps model-server` appliances expose OpenAI-compatible `/v1`. For a custom domain HTTPS front-end, either:

- Put Caddy/Traefik/Nginx with Let's Encrypt in front of the appliance port (8000), or
- Run a kdeps agent/API package with `letsEncrypt` that proxies to the appliance

The appliance recipes themselves do not embed ACME today.

## Troubleshooting

| Symptom | Check |
|---------|--------|
| Challenge fails | DNS points here? Port 80 open to the internet? |
| Rate limited by LE | Use `staging: true` while iterating; then production with clean cache |
| Permission denied writing certs | `cacheDir` writable by the kdeps user |
| Wrong certificate host | Hostname in request must match `domain` / `domains` whitelist |
| Still HTTP | `kdeps run` prints `https://` addresses when it has a certificate. If it prints `http://`, set both `certFile` and `keyFile`, or `letsEncrypt` |
| `is not a host name` | Write `domain: api.example.com`, with no `https://`, port or path |

## See also

- [Security reference - TLS](/reference/security#tls)
- [Workflow configuration](/workflow/configuration)
- [Docker deployment](/deploy/docker)
- [Kubernetes deployment](/deploy/kubernetes)
- [Docker reference](/reference/deploy/docker-reference)
