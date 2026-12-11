# Docker deployment

`kdeps bundle build` packages your workflow into a Docker image that starts an API server when run. kdeps generates the Dockerfile from your `workflow.yaml`.

```text
workflow.yaml -> kdeps bundle package -> .kdeps archive -> kdeps bundle build -> Docker image
```

```bash
kdeps bundle package path/to/workflow.yaml     # creates myagent-1.0.0.kdeps
kdeps bundle build myagent-1.0.0.kdeps         # creates image myagent:1.0.0
docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN myagent:1.0.0
```

`docker logs` shows the kdeps output: `Server ready!`, the "Try it" command and errors. Without `KDEPS_API_AUTH_TOKEN`, the container stops with exit code 1.

## Read next

- [Docker deployment reference](/reference/deploy/docker) - every key, option and detail
- [Workflow configuration](/workflow/configuration) - agent settings
- [Web server mode](/deploy/webserver) - serve frontends
