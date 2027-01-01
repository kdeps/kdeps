# Docker production reference

Overview: [Docker deployment](/deploy/docker).


Production best practices, troubleshooting, and security hardening for kdeps Docker deployments. See [Docker deployment](/deploy/docker) for the core packaging and build workflow.

## Production best practices

### Use specific tags

```bash
# Good
kdeps build app.kdeps --tag myregistry/myagent:1.0.0

# Avoid
kdeps build app.kdeps --tag myregistry/myagent:latest
```

### Set resource limits

```yaml
# docker-compose.yml
services:
  myagent:
    deploy:
      resources:
        limits:
          cpus: '2'
          memory: 4G
        reservations:
          cpus: '1'
          memory: 2G
```

### Use secrets

`secret('NAME')` reads the environment variable `KDEPS_SECRET_<NAME>` first (see [Secrets](/reference/workflow/secrets#where-secret-name-looks)), so a container needs no vault. The `docker-compose.yml` that `kdeps build --to package` writes passes each one the workflow reads, and each token, API key and `env('NAME')` of the steps. It stops with a message when one is not set:

```bash
KDEPS_SECRET_SHOP_KEY=... docker compose up -d
```

### Docker Swarm

The same file runs on a swarm. In the folder of the project, with each value in your shell:

```bash
kdeps build --to package . --output dist/
kdeps build dist/my-agent-1.0.0.kdeps
docker stack deploy --detach=false -c dist/docker-compose.yml my-agent
```

- `docker stack deploy` does not read `.env`. When a value is not set, it stops and names the variable.
- With more than one server, each server pulls the image from a registry: see [Docker compose](/reference/deploy/docker#docker-compose) to use the tag that you pushed, and add `--with-registry-auth` when the registry has a login.
- On the server itself, call `http://127.0.0.1:16395`. A swarm gives no answer on `localhost` when that name is an IPv6 address first.
- kdeps does not read the files that Swarm puts in `/run/secrets`.

### Enable logging

```yaml
# docker-compose.yml
services:
  myagent:
    logging:
      driver: "json-file"
      options:
        max-size: "100m"
        max-file: "5"
```

### Network security

```yaml
# docker-compose.yml
services:
  myagent:
    ports:
      - "127.0.0.1:16395:16395"  # only this computer can call the agent
```

Do not put the agent on a network with `internal: true` only. Docker publishes no port of such a container, and the agent cannot call a cloud model or an API.

## Security hardening

Generated images run as the unprivileged `kdeps` user, including Ollama-backed images. kdeps stores Ollama models under `/app/.ollama/models`.

Do not put `KDEPS_API_AUTH_TOKEN`, `KDEPS_MANAGEMENT_TOKEN`, or other secret-like keys in `runtime.env` - Docker build fails if you try. Pass auth tokens at container runtime with `-e` or secrets mounts.

Before you expose a container externally, add these fields to `workflow.yaml`:

```yaml
# workflow.yaml
deploy:
  certFile: "/run/secrets/server.crt"  # mount cert into container; enables HTTPS
  keyFile:  "/run/secrets/server.key"
  apiServer:
    # auth token (required): KDEPS_API_AUTH_TOKEN env var or api_auth_token in ~/.kdeps/config.yaml
    rateLimit:
      requestsPerMinute: 60            # sustained rate of each caller
      burst: 10                        # burst allowance above the sustained rate
    maxBodyBytes: 1048576              # 1 MB cap on request body size
    maxConcurrent: 50                  # excess requests get 503 immediately
```

See [Security](/reference/advanced-config#security) for the full reference.

## Troubleshooting

### Build fails

```bash
# Show the Dockerfile, with no build
kdeps build app.kdeps --show-dockerfile

# Check Docker daemon
docker info
```

Behind the proxy of a company, see [Docker images](/workflow/company-network#docker-images).

### Image too large

1. Use `alpine` base OS
2. Remove unnecessary packages
3. Use optimized templates (automatic)
4. Use a smaller model: the llamafiles that your chat steps name are in the image

### Model download slow

```bash
# Llamafiles are cached in ~/.kdeps/models/ and baked into the image at build
# time automatically. For the ollama backend, pre-pull models before build:
ollama pull llama3.2:1b
```

### Check workflow status

```bash
curl -H "Authorization: Bearer $KDEPS_MANAGEMENT_TOKEN" \
  http://localhost:16395/_kdeps/status
```

```json
{
  "status": "ok",
  "workflow": {
    "name": "my-agent",
    "version": "1.0.0",
    "description": "AI agent powered by kdeps",
    "targetActionId": "response",
    "resources": 2
  }
}
```

### Docker compose with management API

```yaml
# docker-compose.yml
services:
  myagent:
    image: myregistry/myagent:latest
    ports:
      - "16395:16395"
    environment:
      - KDEPS_API_AUTH_TOKEN=${KDEPS_API_AUTH_TOKEN}
      - KDEPS_MANAGEMENT_TOKEN=${KDEPS_MANAGEMENT_TOKEN}
    restart: unless-stopped
```

Set tokens in your `.env` file (never commit this file):

```bash
# .env
KDEPS_API_AUTH_TOKEN=<a long random text: openssl rand -hex 32>
KDEPS_MANAGEMENT_TOKEN=<a different long random text>
```

For the full management API reference see [Management API](/reference/management-api).

## Let's Encrypt

For custom domains without mounting PEM secrets, set `domain:` under `deploy:` `letsEncrypt:` and publish ports 80/443. See [TLS and HTTPS (custom domains)](/deploy/tls-https) and [Security - TLS](/reference/security#tls).

## See also

- [Docker deployment](/deploy/docker) - core packaging and build workflow
- [Kubernetes deployment](/deploy/kubernetes) - cluster deployment
- [Management API](/reference/management-api) - live workflow updates with no rebuild
