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

With the image in a registry, and `KDEPS_API_AUTH_TOKEN` and the other values in your shell:

```bash
docker service create --name my-agent --publish 16395:16395 \
  --env KDEPS_API_AUTH_TOKEN --with-registry-auth \
  myregistry/my-agent:1.0.0
```

- Add one `--env NAME` for each other value, such as `--env KDEPS_SECRET_SHOP_KEY`. kdeps does not read the files that Swarm puts in `/run/secrets`.
- On the server itself, call `http://127.0.0.1:16395`. A swarm gives no answer on `localhost` when that name is an IPv6 address first.

::: warning Do not use `docker stack deploy` with a file from kdeps 3.48.0 or older
With the `docker-compose.yml` that `kdeps build --to package` wrote, the API token becomes the text `hex 32 makes one)`, which everyone can know. In kdeps 3.49.0 and newer, `docker stack deploy -c docker-compose.yml my-agent` uses your token. If you deployed a stack with an older file, write the file again and deploy it again.
:::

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

### Certificate files

The container does not run as root. Its user has the number `101` on Alpine and `999` on Ubuntu, and must be able to read the key. Without that, the container stops with `open /run/secrets/server.key: permission denied`. Give the key to this user, and mount both files:

```bash
sudo chown 101 server.key      # 999 with baseOS: ubuntu or --gpu
docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN \
  -v "$PWD/server.crt:/run/secrets/server.crt:ro" \
  -v "$PWD/server.key:/run/secrets/server.key:ro" \
  my-agent:1.0.0
```

The same user must be able to read each other file that you mount.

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
# Ollama: put the models in the image (after 3.49.0)
KDEPS_OFFLINE_MODE=true kdeps build .
```

Llamafiles are in the image already: `kdeps build` downloads them.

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
