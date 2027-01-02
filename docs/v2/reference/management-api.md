# Management API

The management API updates a running kdeps server's workflow. You do not rebuild or redeploy the container. Every kdeps server exposes eight endpoints under `/_kdeps/` alongside your normal agent routes. The [kdeps API](/reference/glossary#kdeps-api) is a different listener.

These routes belong to a running workflow server.

## Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/_kdeps/status` | ✓ | Workflow name, version, description, resource count |
| `GET` | `/_kdeps/usage` | ✓ | [Tokens and cost](#usage) of the model calls |
| `GET` | `/_kdeps/feedback` | ✓ | What people said about the answers, as `kdeps feedback --format json`. Needs a kdeps release after 3.49.0. See [Hear when an answer is wrong](/workflow/feedback) |
| `GET` | `/_kdeps/openapi` | ✓ | OpenAPI spec generated from the loaded workflow's routes. [`kdeps export openapi`](/reference/deploy/cli#kdeps-export-openapi) writes the same file with no server |
| `GET` | `/_kdeps/schema` | ✓ | JSON Schema generated from the loaded workflow |
| `PUT` | `/_kdeps/workflow` | ✓ | Replace the workflow with one YAML file that holds every resource inline, hot-reload |
| `PUT` | `/_kdeps/package` | ✓ | Replace the project with a `.kdeps` file of `kdeps build --to package` (with `resources/`, `data/`, `scripts/`), hot-reload |
| `POST` | `/_kdeps/reload` | ✓ | Reload the workflow from the current on-disk file |

## Authentication

All management endpoints require a bearer token separate from workflow API auth. When you configure `apiServer`, the server also needs `KDEPS_API_AUTH_TOKEN` (or `api_auth_token` in `~/.kdeps/config.yaml`) before it starts.

```bash
export KDEPS_API_AUTH_TOKEN=api-secret
export KDEPS_MANAGEMENT_TOKEN=mysecret
kdeps run workflow.yaml
```

Workflow routes (`/api/*` and the other workflow routes) use `KDEPS_API_AUTH_TOKEN`. Management routes (`/_kdeps/*`) use `KDEPS_MANAGEMENT_TOKEN`.

Clients send the token in the `Authorization` header:

```
Authorization: Bearer mysecret
```

| Token state | Response |
|-------------|----------|
| `KDEPS_MANAGEMENT_TOKEN` unset | `503 Service Unavailable` |
| Token wrong or header missing | `401 Unauthorized` |
| Token correct | Handler runs |

## Size limits

| Endpoint | Limit | Over-limit response |
|----------|-------|---------------------|
| `PUT /_kdeps/workflow` | 5 MB | `413 Payload Too Large` |
| `PUT /_kdeps/package` | 200 MB | `413 Payload Too Large` |

kdeps rejects uploads that are too large before it writes data to disk.

## Usage

`GET /_kdeps/usage` gives what [`kdeps usage`](/workflow/usage#over-time) shows, for this agent. `since` and `by` are the same as the flags:

In PowerShell on Windows, the `curl` commands of this page have a different form: see [PowerShell on Windows](/workflow/call-your-agent#powershell).

```bash
curl -H "Authorization: Bearer mysecret" \
  "http://localhost:16395/_kdeps/usage?since=today&by=client"
```

```json
{
  "since": "2026-12-25T00:00:00Z",
  "by": ["client"],
  "rows": [
    {"client": "web", "calls": 12, "promptTokens": 24000, "cachedTokens": 9000,
     "completionTokens": 3100, "totalTokens": 27100, "cost": 0.010175}
  ],
  "total": {"calls": 12, "promptTokens": 24000, "cachedTokens": 9000,
            "completionTokens": 3100, "totalTokens": 27100, "cost": 0.010175}
}
```

`cost` is null when a model has no [price](/workflow/usage#prices). The answer is `404` when `KDEPS_USAGE_DIR` is `off`.

## Status response

```json
{
  "status": "ok",
  "workflow": {
    "name": "my-agent",
    "version": "2.0.0",
    "description": "My AI agent",
    "targetActionId": "respond",
    "resources": 3
  }
}
```

If no workflow is loaded, the response has no `workflow` field.

## Examples

```bash
# Check status
curl -H "Authorization: Bearer $KDEPS_MANAGEMENT_TOKEN" \
  http://localhost:16395/_kdeps/status

# Push a workflow YAML that holds its resources inline
curl -X PUT \
  -H "Authorization: Bearer $KDEPS_MANAGEMENT_TOKEN" \
  -H "Content-Type: application/yaml" \
  --data-binary @workflow.yaml \
  http://localhost:16395/_kdeps/workflow

# Push a project that has a resources/ folder
kdeps build --to package .          # writes myagent-2.0.0.kdeps
curl -X PUT \
  -H "Authorization: Bearer $KDEPS_MANAGEMENT_TOKEN" \
  -H "Content-Type: application/octet-stream" \
  --data-binary @myagent-2.0.0.kdeps \
  http://localhost:16395/_kdeps/package

# Reload from current on-disk file
curl -X POST \
  -H "Authorization: Bearer $KDEPS_MANAGEMENT_TOKEN" \
  http://localhost:16395/_kdeps/reload
```

## Restart persistence

When you push a new workflow, kdeps writes it to the same path that you gave at startup (or `/app/workflow.yaml` in Docker). A push never changes the workflow path. It changes only the file contents. On the next restart, kdeps reads the updated file automatically.

Which push to use:

| Your project | Push |
|---|---|
| One `workflow.yaml` with a `resources:` list | `PUT /_kdeps/workflow` |
| A `workflow.yaml` and a `resources/` folder (what `kdeps new` makes) | `kdeps build --to package .`, then `PUT /_kdeps/package` |

A YAML push removes the `.yaml`/`.yml` files of the `resources/` folder, because the pushed file replaces the whole workflow. A package push replaces the files that the package has, and removes the resource files that it does not have. Other files, such as `data/` files the package does not name and `.env`, stay.

## A push that fails

A push runs the checks of `kdeps validate`. When a check fails, the response is `422` with the error, every file is put back as it was, and the last good workflow keeps answering. A restart then also starts the last good workflow.

`POST /_kdeps/reload` runs the same checks, but it changes no files: it reads what is on disk.

## Security

- kdeps rejects path-traversal entries in `.kdeps` archives with `422 Unprocessable Entity`.
- Per-file decompression cap of 500 MB guards against zip-bomb payloads.
- The maximum size of a response body is 1 MB.

## See also

- [Configuration reference](/workflow/configuration) - Full workflow.yaml settings
- [Deployment guide](/deploy/) - CI/CD pipeline walkthrough
- [Security](/reference/advanced-config) - Auth, rate limiting, TLS
